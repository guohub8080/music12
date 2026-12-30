/**
 * ScaleMode 模块静态数据加载器（45 唯一结构 + 63 档案卡）
 */
import scaleModesJson from "@static-data/scale-modes.json"
import scaleProfilesJson from "@static-data/scale-profiles.json"
import type {
  I_ScaleModeMeta,
  I_ScaleProfile,
  T_ScaleModeAlias,
  T_ScaleModeId,
  T_ScaleProfileId,
} from "./types"

export const SCALE_MODE_META_MAP = scaleModesJson as unknown as Record<
  T_ScaleModeId,
  I_ScaleModeMeta
>

export const SCALE_PROFILE_MAP = scaleProfilesJson as unknown as Record<
  T_ScaleProfileId,
  I_ScaleProfile
>

/** 45 唯一结构 ID → 1:N 档案卡列表（主档案排首） */
export const SCALE_MODE_PROFILES: Record<
  T_ScaleModeId,
  readonly I_ScaleProfile[]
> = (() => {
  const map = {} as Record<T_ScaleModeId, readonly I_ScaleProfile[]>
  for (const mode of Object.values(SCALE_MODE_META_MAP)) {
    map[mode.scaleModeId] = mode.profileIds.map(pid => SCALE_PROFILE_MAP[pid])
  }
  return map
})()

/** 古典上下行便利别名 → 唯一结构 ID */
export const SCALE_MODE_ALIAS_MAP: Record<T_ScaleModeAlias, T_ScaleModeId> = {
  MELODIC_MINOR: "MELODIC_MINOR_ASCENDING",
  MELODIC_MINOR_DESCENDING: "NATURAL_MINOR",
  MELODIC_MAJOR_ASCENDING: "NATURAL_MAJOR",
}
