import { isNotNil, isNumber } from "es-toolkit/predicate"
import { midiListToPianoKeys } from "./methods/midiListToPianoKeys"
import { findByHash, type I_HashResult } from "./methods/findByHash"
import { findPcset, type I_PcsetResult } from "./methods/findPcset"

// 导出类型
export type { I_HashEntry, I_HashResult } from "./methods/findByHash"
export type { I_PcsetResult } from "./methods/findPcset"

/** findChord 查找配置（v6.0，spec/06 §1.1） */
export interface I_FindChordConfig {
  /** true = 只返回完全匹配（isExact）；默认 false */
  isStrict?: boolean
  /** 可选：按和弦根音键位（0–11）过滤读法 */
  rootPianoKeyId?: number
  /** true = 仅保留原位读法（isRootPosition === true，即 rootPianoKeyId === bassPianoKeyId）；默认 false */
  onlyRootPosition?: boolean
  /** 无匹配时降级返回集合论身份 */
  fallback?: "pcset"
}

/**
 * 统一查找结果：判别联合（type 字段分流）。
 * 和弦/set 结果携带客观 bassPianoKeyId / isRootPosition / isInversion 真值，且天然是 I_FormatChordInput 子类型。
 */
export type I_ChordFindResult = I_HashResult & {
  type: "chord"
  bassPianoKeyId: number
  isRootPosition: boolean
  isInversion: boolean
}
export type I_FindResult = I_ChordFindResult | I_PcsetResult

/**
 * 根据 MIDI 音符列表查找和弦（哈希直查 O(1) + 客观低音/原位真值，spec/06 §1）
 */
export const findChord = (
  midiPitchList: number[],
  config?: I_FindChordConfig,
): I_FindResult[] => {
  if (isNotNil(config?.rootPianoKeyId)) {
    const r = config.rootPianoKeyId
    if (!isNumber(r) || !Number.isInteger(r) || r < 0 || r > 11) {
      throw new RangeError(
        "rootPianoKeyId must be an integer between 0 and 11.",
      )
    }
  }

  // 步骤 1：MIDI → 非负正模 pianoKeyId 去重排序 + 客观最低音 bassPianoKeyId
  const { bassPianoKeyId, sortedPianoKeyIdList } =
    midiListToPianoKeys(midiPitchList)

  // 步骤 2：哈希直查（3~7 音五张表按音数路由）
  const entries = findByHash(sortedPianoKeyIdList)

  // 步骤 3：选项过滤 + 低音/原位真值注入（保持 chord / setEntity getter 惰性！）
  const hasRootFilter = isNotNil(config?.rootPianoKeyId)
  const results: I_ChordFindResult[] = []

  for (const e of entries) {
    if (hasRootFilter && e.rootPianoKeyId !== config!.rootPianoKeyId) continue
    if (config?.isStrict === true && !e.isExact) continue

    const isRootPosition = e.rootPianoKeyId === bassPianoKeyId
    if (config?.onlyRootPosition === true && !isRootPosition) continue

    const item: I_ChordFindResult = {
      type: "chord",
      rootPianoKeyId: e.rootPianoKeyId,
      rootPianoKeySymbol: e.rootPianoKeySymbol,
      formulaId: e.formulaId,
      scoreDisplay: e.scoreDisplay,
      transform: e.transform,
      cost: e.cost,
      tier: e.tier,
      isChordFormula: e.isChordFormula,
      ...(isNotNil(e.cnName) ? { cnName: e.cnName } : {}),
      chordName: e.chordName,
      isExact: e.isExact,
      bassPianoKeyId,
      isRootPosition,
      isInversion: !isRootPosition,
      get chord() {
        return e.chord
      },
      get setEntity() {
        return e.setEntity
      },
    }
    results.push(item)
  }

  // 步骤 4：降级兜底
  if (
    results.length === 0 &&
    config?.fallback === "pcset" &&
    config?.isStrict !== true
  ) {
    return [findPcset(sortedPianoKeyIdList)]
  }

  return results
}

export { findByHash } from "./methods/findByHash"
export {
  restoreChord,
  renderTransform,
  type I_HashTransform,
} from "./methods/restoreChord"
export { restoreSet, type I_SetEntity } from "./methods/restoreSet"
export {
  getBassPianoKeyId,
  isInversion,
  slashDisplay,
  type I_BassReadingInput,
} from "./methods/bassUtils"
export {
  formatChordSymbol,
  type T_AccidentalPreference,
  type T_ChordSymbolStyle,
  type T_ChordQualityStyle,
  type I_KeyContext,
  type I_FormatChordInput,
  type T_ChordDisplayTarget,
  type I_FormatChordOptions,
} from "./methods/formatChordSymbol"
export {
  simplifyChord,
  type T_SimplifyLevel,
  type I_SimplifiedChord,
} from "./methods/simplifyChord"
export {
  formatChordDegree,
  type T_DegreeNotationSystem,
  type I_FormatDegreeOptions,
} from "./methods/formatChordDegree"
export {
  scoreChroma,
  findChordWeighted,
  type T_ChromaPreset,
  type I_ChromaScoreConfig,
  type I_ChromaChordCandidate,
  type I_WeightedMidiNote,
} from "./methods/scoreChroma"
