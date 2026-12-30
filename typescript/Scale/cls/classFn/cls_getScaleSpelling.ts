import { defaultTo } from "es-toolkit/compat"
import { isNil, isNotNil } from "es-toolkit/predicate"
import { ScaleError } from "@common/processError/errorTypes"
import type { T_AlterValue, T_NoteStep } from "@common/static/NOTE_TYPES"
import type {
  I_ScaleModeMeta,
  T_ScaleDegreeNum,
} from "@scale-mode/static/types"

export interface I_ScaleDegreeNote {
  degree: T_ScaleDegreeNum
  step: T_NoteStep
  alter: T_AlterValue
  pianoKeyId: number
}

export interface I_ScaleSpelling {
  rootStep: T_NoteStep
  rootAlter: T_AlterValue
  /** 1–7 度具体五线谱音名（缺度为 null） */
  degreeNotes: Record<T_ScaleDegreeNum, I_ScaleDegreeNote | null>
  /** 非空度按度数升序的音名列表 */
  notes: readonly I_ScaleDegreeNote[]
  /** 自然音个数（alter === 0） */
  naturalNotesNum: number
  /** 变化音个数（alter !== 0） */
  alteredNotesNum: number
  /** 单升/单降音个数（|alter| === 1） */
  singleAlteredNum: number
  /** 重升/重降音个数（|alter| === 2） */
  doubleAlteredNum: number
  /** 全调变音半音有符号代数和（∑ alter） */
  alterSum: number
  /** 全调变音方向计数（升号音记 +1、降号音记 -1 累加，不计重数） */
  alterDirectionSum: number
  /** 全调变音半音绝对值总和（∑ |alter|） */
  absAlterSum: number
  /** 最佳吻合实用调号（-7..+7） */
  keySignature: number
  /** 相对最佳实用调号的偏离音列表 */
  accidentals: ReadonlyArray<readonly [T_NoteStep, T_AlterValue]>
  /** 理论调标记：含重升降（doubleAlteredNum > 0）或全部音均带变音（naturalNotesNum === 0）时为 true */
  isTheoretical: boolean
  /** 等音替换根音建议：当 isTheoretical 为 true 且同键存在更简合法拼写时指向该首选等音根音，否则为 null */
  enharmonicRoot: readonly [T_NoteStep, T_AlterValue] | null
}

const LETTERS: readonly T_NoteStep[] = ["C", "D", "E", "F", "G", "A", "B"]
const SEMI_OF_STEP: Record<T_NoteStep, number> = {
  C: 0,
  D: 2,
  E: 4,
  F: 5,
  G: 7,
  A: 9,
  B: 11,
}
const FIFTHS_POS: Record<T_NoteStep, number> = {
  F: -1,
  C: 0,
  G: 1,
  D: 2,
  A: 3,
  E: 4,
  B: 5,
}
const SHARP_ORDER: readonly T_NoteStep[] = ["F", "C", "G", "D", "A", "E", "B"]
const FLAT_ORDER: readonly T_NoteStep[] = ["B", "E", "A", "D", "G", "C", "F"]
const WHITE_KEYS = new Set<number>([0, 2, 4, 5, 7, 9, 11])

/** 21 个 |rootAlter| <= 1 候选根音（17 常规根音 + 4 白键异名根音 B♯/C♭/E♯/F♭） */
const SCALE_ROOT_CANDIDATES: Record<
  number,
  ReadonlyArray<readonly [T_NoteStep, T_AlterValue]>
> = {
  0: [
    ["C", 0],
    ["B", 1],
  ],
  1: [
    ["C", 1],
    ["D", -1],
  ],
  2: [["D", 0]],
  3: [
    ["D", 1],
    ["E", -1],
  ],
  4: [
    ["E", 0],
    ["F", -1],
  ],
  5: [
    ["F", 0],
    ["E", 1],
  ],
  6: [
    ["F", 1],
    ["G", -1],
  ],
  7: [["G", 0]],
  8: [
    ["G", 1],
    ["A", -1],
  ],
  9: [["A", 0]],
  10: [
    ["A", 1],
    ["B", -1],
  ],
  11: [
    ["B", 0],
    ["C", -1],
  ],
}

const isNormalScaleRoot = (
  rootPianoKeyId: number,
  rootAlter: number,
): boolean => !(WHITE_KEYS.has(rootPianoKeyId) && rootAlter !== 0) && Math.abs(rootAlter) <= 1

const formatStepAlterText = (step: string, alter: number): string => {
  if (alter === 0) return step
  if (alter > 0) return `${step}${"♯".repeat(alter)}`
  return `${step}${"♭".repeat(Math.abs(alter))}`
}

const sigLetterAlters = (sig: number): Partial<Record<T_NoteStep, number>> => {
  const m: Partial<Record<T_NoteStep, number>> = {}
  if (sig > 0) {
    for (let i = 0; i < sig; i++) m[SHARP_ORDER[i]] = 1
  } else if (sig < 0) {
    for (let i = 0; i < -sig; i++) m[FLAT_ORDER[i]] = -1
  }
  return m
}

interface I_ScaleSpellingCore extends Omit<I_ScaleSpelling, "enharmonicRoot"> {
  enharmonicRoot: readonly [T_NoteStep, T_AlterValue] | null
}

/**
 * 单一候选根音推导第三层 ScaleSpelling；若任一度需 |alter| >= 3 返回 null（第三层不存在）
 */
const deriveScaleSpellingCore = (
  mode: I_ScaleModeMeta,
  rootPianoKeyId: number,
  rootStep: T_NoteStep,
  rootAlter: T_AlterValue,
): I_ScaleSpellingCore | null => {
  const rootStepIdx = LETTERS.indexOf(rootStep)
  const degreeNotes: Record<T_ScaleDegreeNum, I_ScaleDegreeNote | null> = {
    1: null,
    2: null,
    3: null,
    4: null,
    5: null,
    6: null,
    7: null,
  }
  const notes: I_ScaleDegreeNote[] = []
  const letterAlters: Array<readonly [T_NoteStep, T_AlterValue]> = []

  let naturalNotesNum = 0
  let alteredNotesNum = 0
  let singleAlteredNum = 0
  let doubleAlteredNum = 0
  let alterSum = 0
  let alterDirectionSum = 0
  let absAlterSum = 0

  for (let d = 1; d <= 7; d++) {
    const deg = d as T_ScaleDegreeNum
    const semi = mode.degreeSemitones[d - 1]
    if (isNil(semi)) {
      degreeNotes[deg] = null
      continue
    }
    const step = LETTERS[(rootStepIdx + d - 1) % 7]
    const naturalDist = (SEMI_OF_STEP[step] - SEMI_OF_STEP[rootStep] + 12) % 12
    const rawAlter = rootAlter + semi - naturalDist
    if (Math.abs(rawAlter) >= 3) {
      return null
    }
    const alter = rawAlter as T_AlterValue
    const pianoKeyId = (rootPianoKeyId + semi) % 12
    const noteObj: I_ScaleDegreeNote = { degree: deg, step, alter, pianoKeyId }
    degreeNotes[deg] = noteObj
    notes.push(noteObj)
    letterAlters.push([step, alter])

    if (alter === 0) {
      naturalNotesNum++
    } else {
      alteredNotesNum++
      const absA = Math.abs(alter)
      if (absA === 1) singleAlteredNum++
      else if (absA === 2) doubleAlteredNum++
      alterSum += alter
      alterDirectionSum += alter > 0 ? 1 : -1
      absAlterSum += absA
    }
  }

  // 在 [-7, +7] 实用调号中找字母变音吻合度最高者（平手先取根音自身大调调号，再取偏离更少）
  const parentSig = FIFTHS_POS[rootStep] + 7 * rootAlter
  let bestSig = 0
  let bestAgree = -1
  let bestDev = Infinity
  let bestIsParent = false

  for (let sig = -7; sig <= 7; sig++) {
    const sigAlt = sigLetterAlters(sig)
    let agree = 0
    let dev = 0
    for (const [letter, a] of letterAlters) {
      if (defaultTo(sigAlt[letter], 0) === a) agree++
      else dev++
    }
    const isParent = sig === parentSig
    if (
      agree > bestAgree ||
      (agree === bestAgree && isParent && !bestIsParent) ||
      (agree === bestAgree && isParent === bestIsParent && dev < bestDev)
    ) {
      bestSig = sig
      bestAgree = agree
      bestDev = dev
      bestIsParent = isParent
    }
  }

  const finalSigAlt = sigLetterAlters(bestSig)
  const accidentals: Array<readonly [T_NoteStep, T_AlterValue]> = []
  for (const [letter, a] of letterAlters) {
    if (defaultTo(finalSigAlt[letter], 0) !== a) {
      accidentals.push([letter, a])
    }
  }

  const isTheoretical = doubleAlteredNum > 0 || naturalNotesNum === 0

  return {
    rootStep,
    rootAlter,
    degreeNotes,
    notes,
    naturalNotesNum,
    alteredNotesNum,
    singleAlteredNum,
    doubleAlteredNum,
    alterSum,
    alterDirectionSum,
    absAlterSum,
    keySignature: bestSig,
    accidentals,
    isTheoretical,
    enharmonicRoot: null,
  }
}

/**
 * 第三层音阶拼写确定性排序比较器（spec/05 §4.3）：
 * ⓪ isNormal 标准根音优先（防止 B♯/C♭/E♯/F♭ 篡夺白键首选）
 * ① doubleAlteredNum 更少优先
 * ② absAlterSum 更小优先
 * ③ alteredNotesNum 更少优先
 * ④ 平手时降号系 alterSum < 0 排前
 */
const compareScaleSpellings = (
  rootPianoKeyId: number,
  a: I_ScaleSpellingCore,
  b: I_ScaleSpellingCore,
): number => {
  const aNorm = isNormalScaleRoot(rootPianoKeyId, a.rootAlter) ? 0 : 1
  const bNorm = isNormalScaleRoot(rootPianoKeyId, b.rootAlter) ? 0 : 1
  if (aNorm !== bNorm) return aNorm - bNorm
  if (a.doubleAlteredNum !== b.doubleAlteredNum) {
    return a.doubleAlteredNum - b.doubleAlteredNum
  }
  if (a.absAlterSum !== b.absAlterSum) {
    return a.absAlterSum - b.absAlterSum
  }
  if (a.alteredNotesNum !== b.alteredNotesNum) {
    return a.alteredNotesNum - b.alteredNotesNum
  }
  const aFlat = a.alterSum < 0 ? 0 : 1
  const bFlat = b.alterSum < 0 ? 0 : 1
  if (aFlat !== bFlat) return aFlat - bFlat
  return LETTERS.indexOf(a.rootStep) - LETTERS.indexOf(b.rootStep)
}

/**
 * 枚举当前 rootPianoKeyId 下全部 21 个 |rootAlter| <= 1 候选根音拼写，
 * 剔除 |alter| >= 3 方案，按确定性最简序排列并填充 enharmonicRoot。
 */
export const computeScaleSpellings = (
  mode: I_ScaleModeMeta,
  rootPianoKeyId: number,
): readonly I_ScaleSpelling[] => {
  const candidates = SCALE_ROOT_CANDIDATES[rootPianoKeyId]
  const valid: I_ScaleSpellingCore[] = []
  for (const [step, alter] of candidates) {
    const sp = deriveScaleSpellingCore(mode, rootPianoKeyId, step, alter)
    if (isNotNil(sp)) valid.push(sp)
  }

  valid.sort((a, b) => compareScaleSpellings(rootPianoKeyId, a, b))

  const preferred = valid[0]
  if (isNotNil(preferred)) {
    for (const sp of valid) {
      if (
        sp.isTheoretical &&
        (preferred.rootStep !== sp.rootStep ||
          preferred.rootAlter !== sp.rootAlter) &&
        (!preferred.isTheoretical ||
          compareScaleSpellings(rootPianoKeyId, preferred, sp) < 0)
      ) {
        sp.enharmonicRoot = [preferred.rootStep, preferred.rootAlter]
      }
    }
  }

  return valid
}

/**
 * 选取首选五线谱音阶拼写（同级 isNormal 且 doubleAlteredNum / absAlterSum 打平时按 prefer 决胜）
 */
export const selectPreferredScaleSpelling = (
  rootPianoKeyId: number,
  spellings: readonly I_ScaleSpelling[],
  prefer: "flat" | "sharp" = "flat",
): I_ScaleSpelling => {
  if (spellings.length === 0) {
    throw new ScaleError(
      `No valid Layer-3 spelling exists for scale on pianoKeyId=${rootPianoKeyId}.`,
    )
  }
  const top = spellings[0]
  if (prefer === "sharp") {
    const topNorm = isNormalScaleRoot(rootPianoKeyId, top.rootAlter)
    const sharpTie = spellings.find(
      s =>
        isNormalScaleRoot(rootPianoKeyId, s.rootAlter) === topNorm &&
        s.doubleAlteredNum === top.doubleAlteredNum &&
        s.absAlterSum === top.absAlterSum &&
        s.alteredNotesNum === top.alteredNotesNum &&
        s.alterSum > 0,
    )
    if (isNotNil(sharpTie)) return sharpTie
  }
  return top
}

/**
 * 按指定根音音名 (step, alter?) 推导第三层 ScaleSpelling（接受全部 35 个 |rootAlter| <= 2 根音）
 */
export const computeScaleSpellingForRoot = (
  mode: I_ScaleModeMeta,
  rootPianoKeyId: number,
  spellings: readonly I_ScaleSpelling[],
  step: T_NoteStep,
  alter?: T_AlterValue,
): I_ScaleSpelling => {
  const stepBase = SEMI_OF_STEP[step]
  if (isNil(stepBase)) {
    throw new ScaleError(`Invalid note step: "${String(step)}".`)
  }

  const preferred = spellings[0]
  const suggestText = isNotNil(preferred)
    ? formatStepAlterText(preferred.rootStep, preferred.rootAlter)
    : ""

  let wantedAlter: number
  if (isNil(alter)) {
    const diff = ((rootPianoKeyId - stepBase) % 12 + 12) % 12
    wantedAlter = diff > 6 ? diff - 12 : diff
  } else {
    wantedAlter = alter
  }

  if (!Number.isInteger(wantedAlter) || Math.abs(wantedAlter) > 2) {
    throw new ScaleError(
      `Root spelling ${formatStepAlterText(step, wantedAlter)} exceeds |alter| <= 2 for pianoKeyId=${rootPianoKeyId}` +
        (suggestText ? `; try enharmonic root ${suggestText}.` : "."),
    )
  }

  const derivedKeyId = (((stepBase + wantedAlter) % 12) + 12) % 12
  if (derivedKeyId !== rootPianoKeyId) {
    throw new ScaleError(
      `Root spelling ${formatStepAlterText(step, wantedAlter)} (pianoKeyId=${derivedKeyId}) does not match scale rootPianoKeyId=${rootPianoKeyId}` +
        (suggestText ? `; try enharmonic root ${suggestText}.` : "."),
    )
  }

  // 若已存在于 21 候选缓存中，直接返回
  const cached = spellings.find(
    s => s.rootStep === step && s.rootAlter === wantedAlter,
  )
  if (isNotNil(cached)) {
    return cached
  }

  const derived = deriveScaleSpellingCore(
    mode,
    rootPianoKeyId,
    step,
    wantedAlter as T_AlterValue,
  )
  if (isNil(derived)) {
    throw new ScaleError(
      `Scale spelling ${formatStepAlterText(step, wantedAlter)} ${mode.scaleModeId} does not exist in Layer 3 (requires |alter| >= 3)` +
        (suggestText ? `; try enharmonic root ${suggestText}.` : "."),
    )
  }

  if (
    derived.isTheoretical &&
    isNotNil(preferred) &&
    (preferred.rootStep !== derived.rootStep ||
      preferred.rootAlter !== derived.rootAlter) &&
    (!preferred.isTheoretical ||
      compareScaleSpellings(rootPianoKeyId, preferred, derived) < 0)
  ) {
    derived.enharmonicRoot = [preferred.rootStep, preferred.rootAlter]
  }

  return derived
}
