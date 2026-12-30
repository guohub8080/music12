import { fromPairs } from "es-toolkit/compat"
import {
  SCALE_MODE_IDS,
  SCALE_PROFILE_IDS,
  type T_ScaleModeId,
  type T_ScaleProfileId,
} from "@scale-mode/static/types"

export { SCALE_MODE_IDS, SCALE_PROFILE_IDS }
export type { T_ScaleModeId, T_ScaleProfileId }

/** 45 个唯一调式结构 ID 对象映射 */
export const SCALE_MODE = fromPairs(
  SCALE_MODE_IDS.map(id => [id, id]),
) as Record<T_ScaleModeId, T_ScaleModeId>

/**
 * 按调式族分组的 45 个唯一调式结构 ID 列表（零重复，并集恰为全部 45 个唯一结构）
 */
export const SCALE_MODE_GROUPS = {
  // 自然七调式 (7)
  DIATONIC: [
    "NATURAL_MAJOR",
    "DORIAN",
    "PHRYGIAN",
    "LYDIAN",
    "MIXOLYDIAN",
    "NATURAL_MINOR",
    "LOCRIAN",
  ] as const,

  // 和声大调族 (7)
  HARMONIC_MAJOR: [
    "HARMONIC_MAJOR",
    "DORIAN_FLAT5",
    "PHRYGIAN_FLAT4",
    "LYDIAN_FLAT3",
    "MIXOLYDIAN_FLAT2",
    "LYDIAN_AUGMENTED_SHARP2",
    "LOCRIAN_DOUBLE_FLAT7",
  ] as const,

  // 旋律大调 (1；同时为旋律小调 V 级 Mixolydian ♭6 的唯一底层结构)
  MELODIC_MAJOR: ["MELODIC_MAJOR_DESCENDING"] as const,

  // 和声小调族 (7)
  HARMONIC_MINOR: [
    "HARMONIC_MINOR",
    "LOCRIAN_SHARP6",
    "IONIAN_SHARP5",
    "DORIAN_SHARP4",
    "PHRYGIAN_DOMINANT",
    "LYDIAN_SHARP2",
    "ULTRA_LOCRIAN",
  ] as const,

  // 旋律小调族其余 6 个独有结构 (6)
  MELODIC_MINOR: [
    "MELODIC_MINOR_ASCENDING",
    "DORIAN_FLAT2",
    "LYDIAN_AUGMENTED",
    "LYDIAN_DOMINANT",
    "LOCRIAN_SHARP2",
    "ALTERED",
  ] as const,

  // 双重和声调式族 (6)
  DOUBLE_HARMONIC: [
    "DOUBLE_HARMONIC_MAJOR",
    "HUNGARIAN_MINOR",
    "ORIENTAL",
    "IONIAN_SHARP2_SHARP5",
    "LYDIAN_SHARP2_SHARP6",
    "ULTRAPHRYGIAN",
  ] as const,

  // 中国传统五声调式 (5)
  CHINESE_PENTATONIC: ["GONG", "SHANG", "JUE", "ZHI", "YU"] as const,

  // 其他常用系 (3)
  NEAPOLITAN: ["NEAPOLITAN_MAJOR", "NEAPOLITAN_MINOR"] as const,
  HUNGARIAN: ["HUNGARIAN_MAJOR"] as const,

  // 对称/特构六声 (3)
  SYMMETRIC_HEXATONIC: ["WHOLE_TONE", "PROMETHEUS", "AUGMENTED"] as const,
} as const

/** 调式族类型 */
export type T_ScaleModeGroup = keyof typeof SCALE_MODE_GROUPS
