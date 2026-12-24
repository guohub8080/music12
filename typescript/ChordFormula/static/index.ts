export { default as CHORD_FORMULA_ID } from "./CHORD_FORMULA_ID"
export type { T_ChordFormulaId, I_ChordFormulaMeta } from "./types"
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
} from "./deriveSkeleton"
export type {
  T_SkeletonId,
  T_TriadSkeletonId,
  T_ChordIntervalNum,
  T_DecorationValue,
  T_CompactDecorations,
  I_SkeletonDecomposition,
} from "./deriveSkeleton"
