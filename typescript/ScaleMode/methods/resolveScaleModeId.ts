import { isNotNil } from "es-toolkit/predicate"
import { values } from "es-toolkit/compat"
import { ScaleError } from "@common/processError/errorTypes"
import {
  SCALE_MODE_ALIAS_MAP,
  SCALE_MODE_META_MAP,
  SCALE_MODE_PROFILES,
  SCALE_PROFILE_MAP,
} from "../static/scale-mode-data"
import type {
  I_ScaleProfile,
  T_ScaleModeAlias,
  T_ScaleModeId,
  T_ScaleProfileId,
} from "../static/types"

/**
 * 将 45 唯一结构 ID、63 档案 ID 或古典上下行便利别名 O(1) 归一到唯一 T_ScaleModeId
 */
export const resolveScaleModeId = (input: string): T_ScaleModeId => {
  const mode = (SCALE_MODE_META_MAP as Record<string, unknown>)[input]
  if (isNotNil(mode)) {
    return input as T_ScaleModeId
  }
  const profile = (SCALE_PROFILE_MAP as Record<string, I_ScaleProfile>)[input]
  if (isNotNil(profile)) {
    return profile.canonicalModeId
  }
  const aliasTarget = (SCALE_MODE_ALIAS_MAP as Record<string, T_ScaleModeId>)[
    input as T_ScaleModeAlias
  ]
  if (isNotNil(aliasTarget)) {
    return aliasTarget
  }
  throw new ScaleError(`ScaleMode not found: ${input}`)
}

/**
 * 将 45 唯一结构 ID、63 档案 ID 或古典上下行便利别名 O(1) 解析为激活的 T_ScaleProfileId
 */
export const resolveScaleProfileId = (input: string): T_ScaleProfileId => {
  const profile = (SCALE_PROFILE_MAP as Record<string, I_ScaleProfile>)[input]
  if (isNotNil(profile)) {
    return profile.profileId
  }
  const aliasTarget = (SCALE_MODE_ALIAS_MAP as Record<string, T_ScaleModeId>)[
    input as T_ScaleModeAlias
  ]
  if (isNotNil(aliasTarget)) {
    return aliasTarget
  }
  throw new ScaleError(`ScaleMode not found: ${input}`)
}

/**
 * 获取某调式结构名下的全部 1:N 文化与音级角色档案卡（支持传 45 结构 ID、63 档案 ID 或别名）
 */
export const getScaleProfiles = (
  modeOrProfileId: string,
): readonly I_ScaleProfile[] => {
  const canonical = resolveScaleModeId(modeOrProfileId)
  return SCALE_MODE_PROFILES[canonical]
}

/**
 * 按 63 档案 ID 精确读取单张 I_ScaleProfile 档案卡
 */
export const getScaleProfileById = (profileId: string): I_ScaleProfile => {
  const profile = (SCALE_PROFILE_MAP as Record<string, I_ScaleProfile>)[
    profileId
  ]
  if (isNotNil(profile)) {
    return profile
  }
  throw new ScaleError(`ScaleProfile not found: ${profileId}`)
}

/**
 * 获取全部 63 张档案卡列表
 */
export const getAllScaleProfileList = (): I_ScaleProfile[] => {
  return values(SCALE_PROFILE_MAP)
}
