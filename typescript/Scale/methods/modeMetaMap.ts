import { isNotNil } from "es-toolkit/predicate"
import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"
import {
  SCALE_MODE_ALIAS_MAP,
  SCALE_MODE_META_MAP,
  SCALE_PROFILE_MAP,
} from "@scale-mode/static/scale-mode-data"
import {
  SCALE_PROFILE_IDS,
  type T_ScaleModeAlias,
} from "@scale-mode/static/types"

/** 调式元数据条目 */
export interface I_ModeMetaEntry {
  name: string
  type: string
  intervalList: ([T_IntervalType, number] | null)[]
}

/**
 * 调式元数据缓存（按 63 个档案 ID 全称索引，零 Scale 实例开销）
 */
const buildModeMetaMap = (): Record<string, I_ModeMetaEntry> => {
  const map: Record<string, I_ModeMetaEntry> = {}
  for (const profileId of SCALE_PROFILE_IDS) {
    const profile = SCALE_PROFILE_MAP[profileId]
    const mode = SCALE_MODE_META_MAP[profile.canonicalModeId]
    map[profileId] = {
      name: profile.cnName,
      type: mode.tonicQuality,
      intervalList: mode.degreeIntervals
        .slice(1)
        .map(item => (isNotNil(item) ? ([item[0], item[1]] as [T_IntervalType, number]) : null)),
    }
  }
  return map
}

export const MODE_META_MAP = buildModeMetaMap()

/** 缩写与古典上下行便利别名 */
const ABBR_ALIAS: Record<string, string> = {
  MAJ: "NATURAL_MAJOR",
  ION: "IONIAN",
  DOR: "DORIAN",
  PHR: "PHRYGIAN",
  LYD: "LYDIAN",
  MLY: "MIXOLYDIAN",
  MIN: "NATURAL_MINOR",
  AEO: "AEOLIAN",
  LOC: "LOCRIAN",
  HMAJ: "HARMONIC_MAJOR",
  MMAJ: "MELODIC_MAJOR_DESCENDING",
  HMIN: "HARMONIC_MINOR",
  MMIN: "MELODIC_MINOR_ASCENDING",
  CG: "GONG",
  CS: "SHANG",
  CJ: "JUE",
  CZ: "ZHI",
  CY: "YU",
}

/**
 * 解析 modeKey：支持 45 唯一结构 ID、63 档案 ID、上下行便利别名与缩写
 */
export const resolveModeKey = (modeKey: string): string => {
  if (isNotNil(MODE_META_MAP[modeKey])) return modeKey
  const melodicAlias = (SCALE_MODE_ALIAS_MAP as Record<string, string>)[
    modeKey as T_ScaleModeAlias
  ]
  if (isNotNil(melodicAlias)) return melodicAlias
  const full = ABBR_ALIAS[modeKey]
  if (isNotNil(full)) return full
  throw new Error(`Invalid modeKey: "${modeKey}".`)
}
