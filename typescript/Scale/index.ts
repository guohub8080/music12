// 类
export { Scale } from "./cls/ScaleClass"

// 第三层拼写类型
export type {
  I_ScaleDegreeNote,
  I_ScaleSpelling,
} from "./cls/classFn/cls_getScaleSpelling"

// 类型
export type {
  T_ScaleMode,
  I_ScaleModeObj,
  I_ScaleIntervalPanel,
  I_ScaleNotesPanel,
  I_ModeMetaObj,
  I_NotesListItem,
} from "./static/types"

// 预设常量与一/二层类型转发
export { default as SCALE_MODE_ID } from "@scale-mode/static/SCALE_MODE_ID"
export {
  SCALE_MODE,
  SCALE_MODE_IDS,
  SCALE_PROFILE_IDS,
  SCALE_MODE_GROUPS,
} from "./static/scaleModeTypes"
export type {
  T_ScaleModeId,
  T_ScaleProfileId,
  T_ScaleModeGroup,
} from "./static/scaleModeTypes"
export type {
  T_ScaleModeAlias,
  T_ScaleModeInput,
  T_ScaleTonicQuality,
  T_ScaleDegreeNum,
  T_ScaleDegreeRole,
  T_ScaleSystem,
  I_ScaleModeMeta,
  I_ScaleDegreeProfile,
  I_ScaleProfile,
} from "@scale-mode/static/types"

// 工具函数
export { getModeNameByModeKey } from "./methods/getModeNameByModeKey"
export { getModeTypeByModeKey } from "./methods/getModeTypeByModeKey"
export { getIntervalListByModeKey } from "./methods/getIntervalListByModeKey"
export {
  resolveScaleModeId,
  resolveScaleProfileId,
  getScaleProfiles,
  getScaleProfileById,
  getAllScaleProfileList,
} from "@scale-mode/methods/resolveScaleModeId"
