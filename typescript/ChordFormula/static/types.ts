import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"
import type { T_ChordFormulaId } from "./CHORD_FORMULA_ID"
import type { T_ChordTag } from "./deriveTags"
import type {
  T_SkeletonId,
  T_TriadSkeletonId,
  T_CompactDecorations,
} from "./deriveSkeleton"

export type { T_ChordFormulaId }

export interface I_ChordFormulaMeta {
  chordFormulaId: T_ChordFormulaId
  skeletonId: T_SkeletonId
  triadSkeletonId: T_TriadSkeletonId
  isSkeleton: boolean
  decorations: T_CompactDecorations
  cnName: string
  scoreDisplay: string
  intervalList: [T_IntervalType, number][]
  degreeToIntervalMap: { [degree: number]: T_IntervalType }
  notesNum: number
  semitonesList: number[]
  /** 以 0 为根的 12-bit 键位掩码（u16） */
  baseKeyMask: number
  name: string
  description?: string
  tags: T_ChordTag[]
}
