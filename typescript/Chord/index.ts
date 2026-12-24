// ==================== 类 ====================
export { Chord } from "./cls/ChordClass"

// ==================== 方法 ====================
export { getChordTransformByPianoKeyIds } from "./methods/getChordTransformByLocationList"
export { parseChordSymbol } from "./methods/parseChordSymbol"
export { parsedChordToChord } from "./methods/parsedChordToChord"
export type {
  T_ParsedChordKind,
  T_ParsedHashTransform,
  I_ParsedChordSymbol,
} from "./methods/parseChordSymbol"
export type {
  T_ChordIntervalNum,
  T_ChordDegreeInput,
  I_TransformPanel,
  I_ChordIntervalPanel,
  I_ChordNotesPanel,
  I_ChordInstanceMeta,
} from "./static/types"
