import { isNil } from "es-toolkit/predicate"
import type { T_ScaleDegreeNum } from "@scale-mode/static/types"
import type { Scale } from "../ScaleClass"

/**
 * 根据音级数（度数，支持跨八度复音程）获取第二层 pianoKeyId 与八度；缺度返回 null
 */
export default function cls_getNoteByIntervalNum(
  scale: Scale,
  num: number,
): { pianoKeyId: number; octave: number } | null {
  const normalizedDegree = (((num - 1) % 7) + 7) % 7 + 1
  const octaveOffset = Math.floor((num - 1) / 7)
  const pianoKeyId = scale.degreeToPianoKeyId[normalizedDegree as T_ScaleDegreeNum]
  if (isNil(pianoKeyId)) return null
  return {
    pianoKeyId,
    octave: octaveOffset,
  }
}
