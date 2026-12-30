// ==================== Chord ====================
export {
  findChord,
  findByHash,
  restoreChord,
  restoreSet,
  renderTransform,
  getBassPianoKeyId,
  isInversion,
  slashDisplay,
  formatChordSymbol,
  simplifyChord,
  formatChordDegree,
  scoreChroma,
  findChordWeighted,
} from "./findChord/index"
export type {
  I_FindChordConfig,
  I_BassReadingInput,
  I_HashEntry,
  I_HashResult,
  I_HashTransform,
  I_SetEntity,
  I_ChordFindResult,
  I_FindResult,
  I_PcsetResult,
  T_AccidentalPreference,
  T_ChordSymbolStyle,
  T_ChordQualityStyle,
  I_KeyContext,
  I_FormatChordInput,
  T_ChordDisplayTarget,
  I_FormatChordOptions,
  T_SimplifyLevel,
  I_SimplifiedChord,
  T_DegreeNotationSystem,
  I_FormatDegreeOptions,
  T_ChromaPreset,
  I_ChromaScoreConfig,
  I_ChromaChordCandidate,
  I_WeightedMidiNote,
} from "./findChord/index"

// 从 Scale 模块重新导出调式常量与类型
export {
  SCALE_MODE,
  SCALE_MODE_IDS,
  SCALE_PROFILE_IDS,
  SCALE_MODE_GROUPS,
} from "@scale/static/scaleModeTypes"
export type {
  T_ScaleModeId,
  T_ScaleProfileId,
  T_ScaleModeGroup,
} from "@scale/static/scaleModeTypes"

// ==================== Notes（对偶包含关系反查 + 度数约束反查） ====================
export { findNotesInChords } from "./notes/findNotesInChords"
export type {
  T_ChordNotesScope,
  I_FindNotesInChordsOptions,
  I_NoteInChordMatch,
  I_NotesInChordResult,
} from "./notes/findNotesInChords"

export { findNotesInScales } from "./notes/findNotesInScales"
export type {
  T_PianoKeySymbol,
  T_PianoKeyInput,
  T_ScaleScope,
  I_FindNotesInScalesOptions,
  I_NoteInScaleMatch,
  I_NotesInScaleResult,
} from "./notes/findNotesInScales"

export { findScaleByDegreePositions } from "./notes/findScaleByDegreePositions"
export type {
  I_DegreePositionConstraint,
  I_FindScaleByDegreePositionsOptions,
  I_ScaleData,
} from "./notes/findScaleByDegreePositions"

// ==================== Scale Hash ====================
export { findByScaleHash } from "./notes/findByScaleHash"
export type {
  I_ScaleHashEntry,
  I_FindByScaleHashOptions,
  I_ScaleHashResult,
  I_ScaleSpelling,
} from "./notes/findByScaleHash"
