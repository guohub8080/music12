// ==================== 类 ====================
export { Chord } from "./cls/ChordClass"

// ==================== 第三层拼写 ====================
export { spellingToNotes } from "./cls/classFn/cls_getChordSpelling"
export type {
  I_ChordDegreeNote,
  I_ChordSpelling,
} from "./cls/classFn/cls_getChordSpelling"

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
} from "./static/types"
