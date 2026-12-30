import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"

/** 全部 45 个唯一客观调式结构 ID（与 static-data/scale-modes.json 1:1 对齐） */
export const SCALE_MODE_IDS = [
  // 自然音系 (7)
  "NATURAL_MAJOR",
  "LYDIAN",
  "MIXOLYDIAN",
  "NATURAL_MINOR",
  "DORIAN",
  "PHRYGIAN",
  "LOCRIAN",
  // 和声大调系 (7)
  "HARMONIC_MAJOR",
  "DORIAN_FLAT5",
  "PHRYGIAN_FLAT4",
  "LYDIAN_FLAT3",
  "MIXOLYDIAN_FLAT2",
  "LYDIAN_AUGMENTED_SHARP2",
  "LOCRIAN_DOUBLE_FLAT7",
  // 和声小调系 (7)
  "HARMONIC_MINOR",
  "PHRYGIAN_DOMINANT",
  "LOCRIAN_SHARP6",
  "IONIAN_SHARP5",
  "DORIAN_SHARP4",
  "LYDIAN_SHARP2",
  "ULTRA_LOCRIAN",
  // 旋律大调系 (1)
  "MELODIC_MAJOR_DESCENDING",
  // 旋律小调系 (6)
  "MELODIC_MINOR_ASCENDING",
  "LYDIAN_DOMINANT",
  "DORIAN_FLAT2",
  "LYDIAN_AUGMENTED",
  "LOCRIAN_SHARP2",
  "ALTERED",
  // 双重和声系 (6)
  "DOUBLE_HARMONIC_MAJOR",
  "HUNGARIAN_MINOR",
  "ORIENTAL",
  "IONIAN_SHARP2_SHARP5",
  "LYDIAN_SHARP2_SHARP6",
  "ULTRAPHRYGIAN",
  // 其他常用系 (3)
  "NEAPOLITAN_MAJOR",
  "NEAPOLITAN_MINOR",
  "HUNGARIAN_MAJOR",
  // 对称/特构六声 (3)
  "WHOLE_TONE",
  "PROMETHEUS",
  "AUGMENTED",
  // 中国传统五声 (5)
  "GONG",
  "SHANG",
  "JUE",
  "ZHI",
  "YU",
] as const

/** 全部 63 张 1:N 文化与音级角色档案 ID（与 static-data/scale-profiles.json 1:1 对齐） */
export const SCALE_PROFILE_IDS = [
  "NATURAL_MAJOR",
  "IONIAN",
  "LYDIAN",
  "MIXOLYDIAN",
  "NATURAL_MINOR",
  "AEOLIAN",
  "DORIAN",
  "PHRYGIAN",
  "LOCRIAN",
  "HARMONIC_MAJOR",
  "DORIAN_FLAT5",
  "PHRYGIAN_FLAT4",
  "LYDIAN_FLAT3",
  "MIXOLYDIAN_FLAT2",
  "LYDIAN_AUGMENTED_SHARP2",
  "LOCRIAN_DOUBLE_FLAT7",
  "HARMONIC_MINOR",
  "PHRYGIAN_DOMINANT",
  "LOCRIAN_SHARP6",
  "IONIAN_SHARP5",
  "DORIAN_SHARP4",
  "LYDIAN_SHARP2",
  "ULTRA_LOCRIAN",
  "MELODIC_MAJOR_DESCENDING",
  "MELODIC_MINOR_ASCENDING",
  "LYDIAN_DOMINANT",
  "DORIAN_FLAT2",
  "LYDIAN_AUGMENTED",
  "LOCRIAN_SHARP2",
  "MIXOLYDIAN_FLAT6",
  "ALTERED",
  "DOUBLE_HARMONIC_MAJOR",
  "HUNGARIAN_MINOR",
  "ORIENTAL",
  "IONIAN_SHARP2_SHARP5",
  "LYDIAN_SHARP2_SHARP6",
  "ULTRAPHRYGIAN",
  "NEAPOLITAN_MAJOR",
  "NEAPOLITAN_MINOR",
  "HUNGARIAN_MAJOR",
  "WHOLE_TONE",
  "PROMETHEUS",
  "AUGMENTED",
  "GONG",
  "SHANG",
  "JUE",
  "ZHI",
  "YU",
  "YA_YUE_GONG",
  "YA_YUE_SHANG",
  "YA_YUE_JUE",
  "YA_YUE_ZHI",
  "YA_YUE_YU",
  "QING_YUE_GONG",
  "QING_YUE_SHANG",
  "QING_YUE_JUE",
  "QING_YUE_ZHI",
  "QING_YUE_YU",
  "YAN_YUE_GONG",
  "YAN_YUE_SHANG",
  "YAN_YUE_JUE",
  "YAN_YUE_ZHI",
  "YAN_YUE_YU",
] as const

/** 45 个唯一客观调式结构 ID */
export type T_ScaleModeId = (typeof SCALE_MODE_IDS)[number]

/** 63 张文化与音级角色档案 ID */
export type T_ScaleProfileId = (typeof SCALE_PROFILE_IDS)[number]

/** 古典上下行便利别名 */
export type T_ScaleModeAlias =
  | "MELODIC_MINOR"
  | "MELODIC_MINOR_DESCENDING"
  | "MELODIC_MAJOR_ASCENDING"

/** 调式构造入口兼容输入（45 结构 ID / 63 档案 ID / 3 个上下行便利别名） */
export type T_ScaleModeInput = T_ScaleModeId | T_ScaleProfileId | T_ScaleModeAlias

/** 一级主和弦性质 */
export type T_ScaleTonicQuality = "major" | "minor" | "halfdim7" | "dim7"

/** 音阶度数（1–7） */
export type T_ScaleDegreeNum = 1 | 2 | 3 | 4 | 5 | 6 | 7

/**
 * 六种纯客观定性音级角色（spec/05 §8.2）
 */
export type T_ScaleDegreeRole =
  | "tonic"
  | "characteristic"
  | "leading"
  | "pillar"
  | "normal"
  | "passing"

/** 八类调式文化/理论体系枚举 */
export type T_ScaleSystem =
  | "western_tonal"
  | "western_modal"
  | "western_symmetric"
  | "chinese_pentatonic"
  | "chinese_yayue"
  | "chinese_qingyue"
  | "chinese_yanyue"
  | "world_other"

/** 第一层：45 个唯一客观调式半音模板元数据（spec/05 §8.1） */
export interface I_ScaleModeMeta {
  scaleModeId: T_ScaleModeId
  name: string
  tonicQuality: T_ScaleTonicQuality
  /** 1–7 度音程槽（长度恒为 7，索引 0 恒为 ["p", 1]，缺度为 null） */
  degreeIntervals: readonly (readonly [T_IntervalType, number] | null)[]
  /** 1–7 度距主音半音数（长度恒为 7，索引 0 恒为 0，缺度为 null） */
  degreeSemitones: readonly (number | null)[]
  /** 紧凑非空半音偏移序列（根音 0 开头） */
  semitones: readonly number[]
  /** 包含音数（5 / 6 / 7） */
  notesNum: number
  /** 以 0 为根的 12-bit 位掩码（u16） */
  baseKeyMask: number
  /** 1–7 度相对自然大调同度的半音差（长度恒为 7，索引 0 恒为 0，缺度为 null） */
  degreeAlterations: readonly (number | null)[]
  forte: string
  tags: readonly string[]
  /** 关联名下全部 1:N 文化与音级角色档案 ID 列表（首个为主档案） */
  profileIds: readonly T_ScaleProfileId[]
}

/** 单音级文化与倾向描述 */
export interface I_ScaleDegreeProfile {
  role: T_ScaleDegreeRole
  /** 民族/理论专属阶名（如 "宫" / "商" / "角" / "徵" / "羽" / "清角" / "变徵" / "变宫" / "闰"） */
  label?: string
  /** 首要半音吸附解决目标级数（1–7） */
  tendencyTo?: T_ScaleDegreeNum
}

/** 63 张 1:N 文化与音级角色档案卡（spec/05 §8.2） */
export interface I_ScaleProfile {
  profileId: T_ScaleProfileId
  canonicalModeId: T_ScaleModeId
  cnName: string
  system: T_ScaleSystem
  description?: string
  /** 古典上下行异形调式指向 */
  ascendingModeId?: T_ScaleModeId
  descendingModeId?: T_ScaleModeId
  /** 调内实际存在的各度数角色与半音倾向映射 */
  degrees: Partial<Record<T_ScaleDegreeNum, I_ScaleDegreeProfile>>
}
