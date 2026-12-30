// 类型与常量导出
export { SCALE_MODE_IDS, SCALE_PROFILE_IDS } from "./static/types"
export type {
  T_ScaleModeId,
  T_ScaleProfileId,
  T_ScaleModeAlias,
  T_ScaleModeInput,
  T_ScaleTonicQuality,
  T_ScaleDegreeNum,
  T_ScaleDegreeRole,
  T_ScaleSystem,
  I_ScaleModeMeta,
  I_ScaleDegreeProfile,
  I_ScaleProfile,
} from "./static/types"

// 元数据与档案映射表
export { SCALE_MODE_META_MAP } from "./static/SCALE_MODE_META_MAP"
export {
  SCALE_PROFILE_MAP,
  SCALE_MODE_PROFILES,
  SCALE_MODE_ALIAS_MAP,
} from "./static/scale-mode-data"
export { default as SCALE_MODE_ID } from "./static/SCALE_MODE_ID"

// 方法函数
export {
  resolveScaleModeId,
  resolveScaleProfileId,
  getScaleProfiles,
  getScaleProfileById,
  getAllScaleProfileList,
} from "./methods/resolveScaleModeId"
export {
  getScaleModeMetaById,
  getAllScaleModeMetaList,
} from "./methods/getScaleModeMetaById"
export { getScaleModeByTags } from "./methods/getScaleModeByTags"
