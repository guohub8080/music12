import { values } from "es-toolkit/compat"
import { SCALE_MODE_META_MAP } from "../static/SCALE_MODE_META_MAP"
import type { I_ScaleModeMeta } from "../static/types"
import { resolveScaleModeId } from "./resolveScaleModeId"

/**
 * 根据调式 ID / 档案 ID / 别名获取底层唯一调式元数据
 */
export const getScaleModeMetaById = (modeOrProfileId: string): I_ScaleModeMeta => {
  const canonicalId = resolveScaleModeId(modeOrProfileId)
  return SCALE_MODE_META_MAP[canonicalId]
}

/**
 * 获取全部 45 个唯一调式元数据列表
 */
export const getAllScaleModeMetaList = (): I_ScaleModeMeta[] => {
  return values(SCALE_MODE_META_MAP)
}
