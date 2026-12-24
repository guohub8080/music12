// ========== 静态骨架与词典导出 ==========
export { default as CHORD_FORMULA_ID } from "./static/CHORD_FORMULA_ID"
export type { T_ChordFormulaId, I_ChordFormulaMeta } from "./static/types"
export {
  SKELETON_IDS,
  TRIAD_SKELETON_IDS,
  SKELETON_TO_TRIAD_MAP,
  SKELETON_DEGREE_MAP,
  CHORD_DEGREES,
  isSkeletonId,
  isTriadSkeletonId,
  deriveSkeleton,
  decomposeIntervalPanel,
  serializeSkeletonDecorationKey,
} from "./static/deriveSkeleton"
export type {
  T_SkeletonId,
  T_TriadSkeletonId,
  T_ChordIntervalNum,
  T_DecorationValue,
  T_CompactDecorations,
  I_SkeletonDecomposition,
} from "./static/deriveSkeleton"

// ========== 工具函数导出 ==========
export { getChordFormulaMetaById } from "./methods/getChordFormulaMetaById"
export { getAllChordFormulaMetaList } from "./methods/getList/getAllChordFormulaMetaList"
export { getChordFormulaByTags } from "./methods/getChordFormulaByTags"
export { deriveTags } from "./static/deriveTags"
export type { T_ChordTag } from "./static/deriveTags"
