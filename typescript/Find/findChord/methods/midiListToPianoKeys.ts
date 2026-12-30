import { isArray, min, sortBy, uniq } from "es-toolkit/compat"

export type I_MidiListToPianoKeysResult = {
  /** 实际最低音的非负正模 pianoKeyId (0–11) */
  bassPianoKeyId: number
  /** 兼容字段：等价于 bassPianoKeyId */
  lowestPianoKeyId: number
  /** 去重升序后的 pianoKeyId 列表 (0–11) */
  sortedPianoKeyIdList: number[]
}

const posMod12 = (x: number): number => ((x % 12) + 12) % 12

/**
 * 将 MIDI 列表转换为非负正模 PianoKeyId 列表并提取实际最低音 bassPianoKeyId（spec/06 §1.2）
 */
export const midiListToPianoKeys = (
  midiPitchList: number[],
): I_MidiListToPianoKeysResult => {
  if (!isArray(midiPitchList)) {
    throw new Error("Input must be an array.")
  }

  if (midiPitchList.length < 3) {
    throw new Error("Input must contain at least 3 notes.")
  }

  const bassPianoKeyId = posMod12(min(midiPitchList) as number)
  const sortedPianoKeyIdList = sortBy(uniq(midiPitchList.map(posMod12)))

  if (sortedPianoKeyIdList.length < 3) {
    throw new Error("Input must contain at least 3 unique notes.")
  }

  return {
    bassPianoKeyId,
    lowestPianoKeyId: bassPianoKeyId,
    sortedPianoKeyIdList,
  }
}
