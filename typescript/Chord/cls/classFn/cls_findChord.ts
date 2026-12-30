import {
  findChord,
  type I_FindChordConfig,
  type I_FindResult,
} from "@find/findChord"
import type { Chord } from "../ChordClass"

/**
 * 以当前和弦 rootPianoKeyId 为最低音向上单调递增合成 MIDI 后调用 findChord，
 * 确保本和弦自身读法的 bassPianoKeyId === rootPianoKeyId 且 isRootPosition === true。
 */
export const cls_findChord = (
  chord: Chord,
  config?: I_FindChordConfig,
): I_FindResult[] => {
  const root = chord.rootPianoKeyId
  const midiList = chord.pianoKeyIds.map(pk => root + 48 + ((pk - root + 12) % 12))
  return findChord(midiList, config)
}

export default cls_findChord
