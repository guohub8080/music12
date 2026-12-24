import type { T_AlterValue, T_NoteStep } from "@common/static/NOTE_TYPES"

export type I_FifthCircle = {
  step: T_NoteStep
  alter: T_AlterValue
  type: "maj" | "min"
  circleId: number
}
