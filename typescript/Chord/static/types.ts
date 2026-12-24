import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"
import { Note } from "@note/cls/NoteClass"
import type { T_ChordIntervalNum } from "@chord-formula/static/deriveSkeleton"

export type { T_ChordIntervalNum }

export type T_ChordDegreeInput =
  | T_ChordIntervalNum
  | `${number}`
  | `#${number}`
  | `b${number}`
  | `${number}#`
  | `${number}b`

// 装饰/变换面板类型（记录各度数相对 18 骨架的装饰、变音或省略状态）
export type I_TransformPanel = {
  2: T_IntervalType | "omit" | undefined
  3: T_IntervalType | "omit" | undefined
  4: T_IntervalType | "omit" | undefined
  5: T_IntervalType | "omit" | undefined
  6: T_IntervalType | "omit" | undefined
  7: T_IntervalType | "omit" | undefined
  9: T_IntervalType | "omit" | undefined
  11: T_IntervalType | "omit" | undefined
  13: T_IntervalType | "omit" | undefined
}

/** 空的变换面板常量 */
export const EMPTY_TRANSFORM_PANEL: I_TransformPanel = {
  2: void 0,
  3: void 0,
  4: void 0,
  5: void 0,
  6: void 0,
  7: void 0,
  9: void 0,
  11: void 0,
  13: void 0,
} as const

export type I_InputTransformPanel = Partial<I_TransformPanel> | undefined

// 有效音程面板类型（记录各度数的最终音程类型）
export type I_ChordIntervalPanel = {
  2: T_IntervalType | undefined
  3: T_IntervalType | undefined
  4: T_IntervalType | undefined
  5: T_IntervalType | undefined
  6: T_IntervalType | undefined
  7: T_IntervalType | undefined
  9: T_IntervalType | undefined
  11: T_IntervalType | undefined
  13: T_IntervalType | undefined
}

/** 空的音程面板常量 */
export const EMPTY_INTERVAL_PANEL: I_ChordIntervalPanel = {
  2: void 0,
  3: void 0,
  4: void 0,
  5: void 0,
  6: void 0,
  7: void 0,
  9: void 0,
  11: void 0,
  13: void 0,
} as const

export type I_ChordNotesPanel = {
  1: InstanceType<typeof Note>
  2: InstanceType<typeof Note> | undefined
  3: InstanceType<typeof Note> | undefined
  4: InstanceType<typeof Note> | undefined
  5: InstanceType<typeof Note> | undefined
  6: InstanceType<typeof Note> | undefined
  7: InstanceType<typeof Note> | undefined
  9: InstanceType<typeof Note> | undefined
  11: InstanceType<typeof Note> | undefined
  13: InstanceType<typeof Note> | undefined
}

export type I_OctaveConfig = {
  n1?: number[] | number
  2?: number[] | number
  3?: number[] | number
  4?: number[] | number
  5?: number[] | number
  6?: number[] | number
  7?: number[] | number
  9?: number[] | number
  11?: number[] | number
  13?: number[] | number
}

export type I_ChordVoicing = {
  octaveConfigs: I_OctaveConfig
  additionalNotes: [] | InstanceType<typeof Note>[]
}

export type I_ChordIntervalObj = {
  intervalType: T_IntervalType | string
  intervalNum: number
}

export type I_PianoKeyIdToInterval = {
  [key: number]: I_ChordIntervalObj
}

export type I_IntervalToPianoKeyObj = {
  intervalType: T_IntervalType | string
  pianoKeyId: number
}

export type I_IntervalToPianoKeyId = {
  [degree: number]: I_IntervalToPianoKeyObj
}

export type I_ChordNoteMeta = {
  step: string
  alter: number
  octaveGapToRoot: number
}

export type I_ChordRootVariantMeta = {
  rootNoteStep: string
  rootNoteAlter: number
  isRootNoteNormal: boolean
  isValid: boolean
  notesMap: Record<number, I_ChordNoteMeta>
}

export type I_ChordInstanceMeta = {
  pianoKeyIdRoot: number
  chordFormulaId: string
  notes: I_ChordRootVariantMeta[]
  pianoKeyIds: number[]
  pianoKeyIdsSorted: number[]
  notesNum: number
  pianoKeyIdToInterval: I_PianoKeyIdToInterval
  intervalToPianoKeyId: I_IntervalToPianoKeyId
}
