import { isNil } from "es-toolkit/predicate"
import { ScaleError } from "@common/processError/errorTypes"
import { findChord, type I_ChordFindResult } from "@find/findChord"
import type { T_ScaleDegreeNum } from "@scale-mode/static/types"
import type { Scale } from "../ScaleClass"

/**
 * 获取指定音级的顺阶七和弦（以该级音 rootKey 为最低音向上单调递增合成 MIDI 调用 findChord）
 */
export default function cls_getScaleDegreeChord7(
  scale: Scale,
  scaleDegree: number,
): I_ChordFindResult[] {
  if (!Number.isInteger(scaleDegree) || scaleDegree < 1 || scaleDegree > 7) {
    throw new RangeError("scaleDegree must be between 1 and 7")
  }

  const rootKey = scale.degreeToPianoKeyId[scaleDegree as T_ScaleDegreeNum]
  if (isNil(rootKey)) {
    throw new ScaleError(`Degree ${scaleDegree} not found in scale`)
  }

  const ids = scale.pianoKeyIds
  const startIdx = ids.indexOf(rootKey)
  const keyIds = [
    ids[startIdx],
    ids[(startIdx + 2) % ids.length],
    ids[(startIdx + 4) % ids.length],
    ids[(startIdx + 6) % ids.length],
  ]

  const midiList = keyIds.map(pk => rootKey + 48 + ((pk - rootKey + 12) % 12))
  const results = findChord(midiList).filter(
    (x): x is I_ChordFindResult => x.type === "chord",
  )

  return results.sort((a, b) => {
    const aIsRoot = a.isRootPosition ? 0 : 1
    const bIsRoot = b.isRootPosition ? 0 : 1
    return aIsRoot - bIsRoot
  })
}
