// @ts-nocheck
/**
 * 哈希表 restore 安全校验（后置独立脚本，v6.0）
 *
 * 1. special-sets 语义防线：scoreDisplay 度数原子换算半音与 offsets 多重集相等
 * 2. scale-hash 校验：126 键集 × 540 唯一读法（45 唯一结构 × 12 根音）+ 63 档案全覆盖
 *    + 第三层 Scale.getSpellings() 拼写语义防线全量 round-trip
 * 3. chord-hash-{3..7} 校验：restoreChord / restoreSet 真实 round-trip
 *
 * 运行: npx tsx ts-dev/decompose/verify-hash.ts [K ...]（默认 3..7）
 */
import { readFileSync } from "fs"
import { resolve, dirname } from "path"
import { fileURLToPath } from "url"
import { isNil } from "es-toolkit/predicate"
import { restoreChord } from "../../typescript/Find/findChord/methods/restoreChord"
import { restoreSet } from "../../typescript/Find/findChord/methods/restoreSet"
import { Scale } from "../../typescript/Scale"

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = resolve(__dirname, "../..")
const SYMBOLS = ["C", "P", "D", "Q", "E", "F", "X", "G", "Y", "A", "Z", "B"]

/** 度数原子的自然半音基数（2度=2半音…7度=11半音；9/11/13 为翻八度） */
const DEG_SEMI: Record<number, number> = { 2: 2, 3: 4, 4: 5, 5: 7, 6: 9, 7: 11, 9: 14, 11: 17, 13: 21 }

const BASE_SEMI: Record<string, number> = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 }
const spelledPairToKeyId = (step: string, alter: number): number | null => {
  if (isNil(BASE_SEMI[step]) || Math.abs(alter) > 2) return null
  return ((BASE_SEMI[step] + alter) % 12 + 12) % 12
}

/**
 * scale-hash 校验：精简第二层身份索引（126 键集 / 540 唯一读法 / 63 档案覆盖）
 * + 第三层 Scale.getSpellings() 拼写语义防线。
 */
const verifyScaleHash = (): void => {
  const table: Record<string, Array<{ rootPianoKeyId: number; rootPianoKeySymbol: string; scaleModeId: string }>> =
    JSON.parse(readFileSync(resolve(ROOT, "static-data", "scale-hash.json"), "utf-8"))
  const modes: Record<string, any> = JSON.parse(
    readFileSync(resolve(ROOT, "static-data", "scale-modes.json"), "utf-8"),
  )
  const profiles: Record<string, any> = JSON.parse(
    readFileSync(resolve(ROOT, "static-data", "scale-profiles.json"), "utf-8"),
  )

  const keysetCount = Object.keys(table).length
  if (keysetCount !== 126) {
    throw new Error(`scale-hash 键集数应为 126，实际 ${keysetCount}`)
  }

  let readings = 0
  let totalSpellings = 0
  const coveredModes = new Set<string>()
  const coveredProfiles = new Set<string>()

  for (const [key, entries] of Object.entries(table)) {
    const ids = key.split("").map(ch => SYMBOLS.indexOf(ch)).sort((a, b) => a - b).join(",")
    readings += entries.length

    for (const e of entries) {
      const mode = modes[e.scaleModeId]
      if (isNil(mode)) {
        throw new Error(`scale-hash 未知 scaleModeId: ${e.scaleModeId}`)
      }
      if (SYMBOLS[e.rootPianoKeyId] !== e.rootPianoKeySymbol) {
        throw new Error(`scale-hash 根音符号不符 [${key}] ${e.rootPianoKeyId} vs ${e.rootPianoKeySymbol}`)
      }
      coveredModes.add(e.scaleModeId)
      for (const pid of mode.profileIds) coveredProfiles.add(pid)

      // 1) 第二层 round-trip：Scale 合成音集排序等于键集
      const scale = new Scale(e.rootPianoKeyId, e.scaleModeId as never)
      if (scale.pianoKeyIdsSorted.join(",") !== ids) {
        throw new Error(`scale-hash round-trip 不一致 [${key}] ${e.rootPianoKeySymbol}·${e.scaleModeId}`)
      }
      if (scale.pianoKeyIdToDegree[e.rootPianoKeyId] !== 1) {
        throw new Error(`scale-hash 根音非 1 度 [${key}] ${e.scaleModeId}`)
      }

      // 2) 第三层拼写语义防线：getSpellings() 全部合法变体与键集完全一致
      const spellings = scale.getSpellings()
      if (spellings.length === 0) {
        throw new Error(`scale-hash 第三层无合法拼写 [${key}] ${e.rootPianoKeySymbol}·${e.scaleModeId}`)
      }
      for (const sp of spellings) {
        totalSpellings++
        const got = sp.notes.map(n => spelledPairToKeyId(n.step, n.alter)).sort((a, b) => a - b).join(",")
        if (sp.notes.some(n => spelledPairToKeyId(n.step, n.alter) === null) || got !== ids) {
          throw new Error(
            `scale-hash 第三层拼写语义防线 [${key}] ${sp.rootStep}${sp.rootAlter}·${e.scaleModeId}`,
          )
        }
        if (spelledPairToKeyId(sp.rootStep, sp.rootAlter) !== e.rootPianoKeyId) {
          throw new Error(
            `scale-hash 根音拼写不符 [${key}] ${sp.rootStep}${sp.rootAlter} vs id=${e.rootPianoKeyId}`,
          )
        }
        for (const [accStep, accAlter] of sp.accidentals) {
          const accKey = spelledPairToKeyId(accStep, accAlter)
          if (accKey === null || !ids.split(",").includes(String(accKey))) {
            throw new Error(`scale-hash 偏离音不在键集 [${key}] ${accStep}${accAlter}`)
          }
        }
      }
    }
  }

  const expectedReadings = Object.keys(modes).length * 12
  if (readings !== expectedReadings) {
    throw new Error(`scale-hash 读法覆盖不完整: ${readings}/${expectedReadings}`)
  }
  if (coveredModes.size !== 45 || coveredProfiles.size !== Object.keys(profiles).length) {
    throw new Error(
      `scale-hash 覆盖不完整: modes=${coveredModes.size}/45 profiles=${coveredProfiles.size}/${Object.keys(profiles).length}`,
    )
  }
  console.log(
    `scale-hash 校验通过: ${keysetCount} 键集 ${readings} 读法 (45 结构 / ${coveredProfiles.size} 档案 / ${totalSpellings} 第三层拼写), round-trip 全一致`,
  )
}

/**
 * special-sets 语义防线：scoreDisplay 度数原子换算半音后与 offsets 多重集相等。
 */
const verifySetSemantics = (): number => {
  const defs: Record<string, any> = JSON.parse(
    readFileSync(resolve(ROOT, "static-data", "special-sets.json"), "utf-8"),
  )
  for (const [setId, def] of Object.entries(defs)) {
    const want = [...(def.offsets as number[])].sort((a, b) => a - b).join(",")
    const got = Object.entries(def.scoreDisplay as Record<string, number | number[]>)
      .flatMap(([deg, alt]) => (Array.isArray(alt) ? alt : [alt]).map(a => (DEG_SEMI[Number(deg)] + a) % 12))
      .sort((a, b) => a - b)
      .join(",")
    if (got !== want) {
      throw new Error(`special-sets 语义防线: ${setId} scoreDisplay 原子半音(${got})≠offsets(${want})`)
    }
  }
  console.log(`special-sets 语义防线: ${Object.keys(defs).length} 个 set 度数原子↔offsets 全部一致`)
  return Object.keys(defs).length
}

/** 校验主流程（供 build-all 函数式调用） */
export const runVerify = (ksParam: number[] = [3, 4, 5, 6, 7]): void => {
  verifySetSemantics()
  verifyScaleHash()
  const total = { chord: 0, set: 0 }

  for (const K of ksParam) {
    const tablePath = resolve(ROOT, "static-data", `chord-hash-${K}.json`)
    let table: Record<string, any[]>
    try {
      table = JSON.parse(readFileSync(tablePath, "utf-8"))
    } catch {
      throw new Error(`[K=${K}] 缺少 ${tablePath}（先跑 bake ${K}）`)
    }

    for (const [key, entries] of Object.entries(table)) {
      const ids = key.split("").map(ch => SYMBOLS.indexOf(ch)).sort((a, b) => a - b).join(",")
      for (const e of entries) {
        if (e.isChordFormula === false) {
          const setEntity = restoreSet(e)
          total.set++
          const rebuilt = setEntity?.pianoKeyIds.join(",")
          if (isNil(setEntity) || rebuilt !== ids) {
            throw new Error(`[K=${K}] set restore 不一致 [${key}] ${e.rootPianoKeySymbol}·${e.cnName}`)
          }
          continue
        }
        const chord = restoreChord(e)
        total.chord++
        const rebuilt = [...(chord?.pianoKeyIds ?? [])].sort((a, b) => a - b).join(",")
        if (isNil(chord) || rebuilt !== ids) {
          throw new Error(
            `[K=${K}] chord restore 不一致 [${key}] ${e.rootPianoKeySymbol}${e.formulaId} ${JSON.stringify(e.transform)} → ${rebuilt}`,
          )
        }
      }
    }
    console.log(`[K=${K}] 校验通过: ${Object.keys(table).length} 键集`)
  }

  console.log(`restore 安全校验(全部): ${total.chord} chord + ${total.set} set 全部 round-trip 可达`)
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const args = process.argv.slice(2).map(Number).filter(n => Number.isFinite(n) && n >= 2)
  runVerify(args.length > 0 ? args : [3, 4, 5, 6, 7])
}
