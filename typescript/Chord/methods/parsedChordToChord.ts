import { Chord } from "../cls/ChordClass"
import type { I_ParsedChordSymbol } from "./parseChordSymbol"

/**
 * 将 parseChordSymbol 的解析结果还原为 Chord 实例（power / no_chord / unknown 返回 null）
 */
export const parsedChordToChord = (
  parsed: I_ParsedChordSymbol,
): Chord | null => Chord.fromParsed(parsed)

export default parsedChordToChord
