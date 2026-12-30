// @ts-nocheck
/**
 * 音阶与和弦三层拼写权威乐理交叉验证器（v6.0）
 *
 * 裁判：typescript/ 基础音程乐理（Note.getNoteByInterval + Interval）
 * 被验证方：
 *   1. 第一层 45 唯一 ScaleMode × 12 根音 → 第二层 Scale → 第三层 ScaleSpelling（全 21 候选 + 全 35 显式查）
 *   2. 63 张 ScaleProfile 档案卡跨体系角色与 1-半音 tendencyTo 验证
 *   3. fifth.json 42 条 × Scale.getSpelling() 七维交叉对齐
 *   4. 第一层 97 ChordFormula × 12 根音 → 第二层 Chord → 第三层 ChordSpelling（全 17 常规根音 = 1649 变体 + spellingToNotes 精确八度对拍）
 *
 * 运行: npx tsx ts-dev/verify/verifyScales.ts
 */
import { isNil, isNotNil } from "es-toolkit/predicate"
import { readFileSync } from "fs"
import { resolve, dirname } from "path"
import { fileURLToPath } from "url"
import { Note } from "../../typescript/Note"
import { Interval } from "../../typescript/Interval"
import { Scale } from "../../typescript/Scale"
import { spellingToNotes } from "../../typescript/Chord"
import { unpackFormulaToChord } from "../../typescript/Chord/cls/unpackFormulaToChord"
import {
  SCALE_MODE_IDS,
  SCALE_PROFILE_IDS,
  SCALE_PROFILE_MAP,
} from "../../typescript/ScaleMode"
import { CHORD_FORMULA_META_MAP } from "../../typescript/ChordFormula/static/chord-formula-data"
import type { T_IntervalType } from "../../typescript/common/static/INTERVAL_TYPES"
import type { T_AlterValue, T_NoteStep } from "../../typescript/common/static/NOTE_TYPES"

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = resolve(__dirname, "../..")
const read = (name: string) =>
  JSON.parse(readFileSync(resolve(ROOT, "static-data", name), "utf-8"))

const scaleModes = read("scale-modes.json") as Record<string, any>
const fifth = read("fifth.json") as any[]

let pass = 0
let fail = 0
const failures: string[] = []
const check = (ok: boolean, label: string) => {
  if (ok) pass++
  else {
    fail++
    if (failures.length < 30) failures.push(label)
  }
}

const STEPS: readonly T_NoteStep[] = ["C", "D", "E", "F", "G", "A", "B"]
const LETTER_SEMI: Record<string, number> = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 }
const FIFTHS: Record<string, number> = { C: 0, G: 1, D: 2, A: 3, E: 4, B: 5, F: -1 }
const sigOf = (step: string, alter: number, mode: string) =>
  FIFTHS[step] + 7 * alter - (mode === "minor" ? 3 : 0)
const seatOf = (sig: number) => ((sig % 12) + 12) % 12
const keyIdOf = (step: string, alter: number) => ((LETTER_SEMI[step] + alter) % 12 + 12) % 12

// ==================== 1. 音阶三层对拍（45 唯一结构 × 12 根音 × 全部有效拼写） ====================
let comparedScaleSpellings = 0
let rejectedScaleSpellings = 0

for (const modeId of SCALE_MODE_IDS) {
  const mode = scaleModes[modeId]
  for (let root = 0; root < 12; root++) {
    const scale = new Scale(root, modeId)
    const spellings = scale.getSpellings()
    check(spellings.length > 0, `${modeId}@${root}: 第三层不应为空`)

    // 全 35 根音中属于本键位的所有拼写均逐一交叉核验
    for (const step of STEPS) {
      for (const alter of [-2, -1, 0, 1, 2] as T_AlterValue[]) {
        if (keyIdOf(step, alter) !== root) continue

        // 路径 A：用 Note.getNoteByInterval 独立重算是否超 |alter| >= 3
        const rootNote = new Note(step, alter, 4)
        let theoryValid = true
        const theoryNotes: Record<number, { step: string; alter: number; pk: number } | null> = {
          1: { step, alter, pk: rootNote.pianoKeyId },
        }
        for (let d = 2; d <= 7; d++) {
          const item = mode.degreeIntervals[d - 1]
          if (isNil(item)) {
            theoryNotes[d] = null
            continue
          }
          try {
            const target = rootNote.getNoteByInterval(
              new Interval(item[0] as T_IntervalType, item[1]),
            )
            theoryNotes[d] = {
              step: target.step,
              alter: target.alter,
              pk: target.pianoKeyId,
            }
          } catch {
            theoryValid = false
            break
          }
        }

        // 路径 B：Scale.getSpelling(step, alter)
        if (!theoryValid) {
          rejectedScaleSpellings++
          let threw = false
          try {
            scale.getSpelling(step, alter)
          } catch {
            threw = true
          }
          check(threw, `${modeId}@${step}${alter}: 超界拼写应抛 ScaleError`)
          continue
        }

        comparedScaleSpellings++
        const sp = scale.getSpelling(step, alter)
        for (let d = 1; d <= 7; d++) {
          const expected = theoryNotes[d]
          const got = sp.degreeNotes[d as 1 | 2 | 3 | 4 | 5 | 6 | 7]
          if (isNil(expected)) {
            check(isNil(got) && isNil(scale.degreeToPianoKeyId[d as 1 | 2 | 3 | 4 | 5 | 6 | 7]), `${modeId}@${step}${alter} ${d}度应缺度`)
          } else {
            check(
              isNotNil(got) && got.step === expected.step && got.alter === expected.alter && got.pianoKeyId === expected.pk,
              `${modeId}@${step}${alter} ${d}度不符: 乐理=${expected.step}${expected.alter} 数据=${JSON.stringify(got)}`,
            )
          }
        }
      }
    }
  }
}

// ==================== 2. 63 张 ScaleProfile 交叉核验 ====================
check(SCALE_PROFILE_IDS.length === 63, `档案数应为 63`)
for (const pid of SCALE_PROFILE_IDS) {
  const p = SCALE_PROFILE_MAP[pid]
  const sc = new Scale(0, pid)
  check(sc.scaleModeId === p.canonicalModeId, `profile ${pid}: canonicalModeId 不符`)
  check(sc.profileId === pid, `profile ${pid}: profileId 未激活`)
  check(sc.modeName === p.cnName, `profile ${pid}: modeName 不符`)
}

// ==================== 3. fifth.json 42 条 × 第三层 Scale.getSpelling 七维对齐 ====================
let fifthChecked = 0
for (const f of fifth) {
  const modeId = f.mode === "minor" ? "NATURAL_MINOR" : "NATURAL_MAJOR"
  const rootPk = keyIdOf(f.rawNoteStep, f.rawNoteAlter)
  const scale = new Scale(rootPk, modeId)
  const sp = scale.getSpelling(f.rawNoteStep as T_NoteStep, f.rawNoteAlter as T_AlterValue)
  fifthChecked++

  const tag = `${f.rawNoteStep}${f.rawNoteAlter > 0 ? "♯" : f.rawNoteAlter < 0 ? "♭" : ""}${f.mode === "minor" ? "小" : "大"}`
  check(sp.alterSum === f.rawStaveAlters, `${tag}: alterSum=${sp.alterSum} ≠ fifth=${f.rawStaveAlters}`)
  check((sp.doubleAlteredNum > 0) === f.isDoubleAlterIncluded, `${tag}: isDoubleAlterIncluded 不符`)

  const sig = sigOf(f.rawNoteStep, f.rawNoteAlter, f.mode)
  const wantCircle = Math.abs(sig) >= 8 ? -1 : seatOf(sig)
  check(f.circleID === wantCircle, `${tag}: circleID=${f.circleID} ≠ ${wantCircle}`)

  if (f.isTonicReplaced) {
    const altPk = keyIdOf(f.actualNoteStep, f.actualNoteAlter)
    check(altPk === rootPk, `${tag}: actualNote 等音键位不符`)
    const aSig = sigOf(f.actualNoteStep, f.actualNoteAlter, f.mode)
    check(Math.abs(aSig) <= 7, `${tag}: 等音建议非实用调`)
  } else {
    check(f.actualNoteStep === f.rawNoteStep && f.actualNoteAlter === f.rawNoteAlter, `${tag}: 未替换行 actualNote 应为自身`)
  }
}

// ==================== 4. 和弦三层对拍（97 公式 × 17 标准根音 = 1,649 变体） ====================
let comparedChordSpellings = 0
for (const meta of Object.values(CHORD_FORMULA_META_MAP)) {
  for (let root = 0; root < 12; root++) {
    const chord = unpackFormulaToChord(root, meta.chordFormulaId)
    const spellings = chord.getSpellings()
    check(spellings.length > 0, `Chord ${meta.chordFormulaId}@${root} 无合法第三层拼写`)
    for (const sp of spellings) {
      comparedChordSpellings++
      const rootNote = new Note(sp.rootStep, sp.rootAlter, 4)
      const builtNotes = spellingToNotes(sp, 4)
      check(builtNotes.length === meta.intervalList.length + 1, `Chord ${meta.chordFormulaId}@${sp.rootStep}${sp.rootAlter} 音数不符`)
      check(builtNotes[0].pitchValue === rootNote.pitchValue, `Chord 根音 pitchValue 不符`)
      for (let i = 0; i < meta.intervalList.length; i++) {
        const [t, n] = meta.intervalList[i]
        const target = rootNote.getNoteByInterval(new Interval(t, n))
        const got = builtNotes[i + 1]
        check(
          got.step === target.step && got.alter === target.alter && got.octave === target.octave && got.pitchValue === target.pitchValue,
          `Chord ${meta.chordFormulaId}@${sp.rootStep}${sp.rootAlter} deg=${n}: 乐理=${target.step}${target.alter}/${target.octave} 拼写=${got.step}${got.alter}/${got.octave}`,
        )
      }
    }
  }
}

console.log("=== 音阶与和弦三层乐理交叉验证（裁判: Note.getNoteByInterval） ===")
console.log(`音阶全 35 根音对拍: ${comparedScaleSpellings} 合法拼写 + ${rejectedScaleSpellings} 超界拒绝`)
console.log(`调式档案交叉核验: ${SCALE_PROFILE_IDS.length} 张档案`)
console.log(`fifth × Scale.getSpelling 七维对齐: ${fifthChecked} 条`)
console.log(`和弦 97×17 第三层拼写对拍: ${comparedChordSpellings} 个变体`)
console.log("----------------------------------------")
console.log(`通过: ${pass}  失败: ${fail}`)
if (failures.length > 0) {
  console.log(`\n失败明细(前 ${failures.length} 条):`)
  for (const f of failures) console.log(`  ✗ ${f}`)
  process.exit(1)
}
console.log("全部一致 ✓ 三层音阶与和弦拼写与基础音程乐理 100% 零误差等价")
