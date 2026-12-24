// ==================== 类 ====================
export { Note } from "@note"
export { Interval } from "@interval"
export { Scale } from "@scale"
export { Chord } from "@chord"

// ==================== Note 模块 ====================
export {
  getBlackRandomNote,
  getNormalRandomNote,
  getCasualRandomNote,
  getWhiteRandomNote,
  getNoteByPianoKeyId,
  normalizeOctave,
  getUpwardPianoKeyGap,
} from "@note"

// ==================== Interval 模块 ====================
export type { I_IntervalObj, I_GetEqualIntervalOptions } from "@interval"
export {
  getIntervalByComparingNotes,
  getIntervalBySemitoneGap,
  getIntervalDegreeByStep,
  isPureInterval,
  intervalSlide_145,
  intervalSlide_2367,
} from "@interval"

// ==================== Scale 模块 ====================
export type {
  T_ScaleMode,
  I_ScaleModeObj,
  I_ScaleIntervalPanel,
  I_ScaleNotesPanel,
  I_ModeMetaObj,
  I_NotesListItem,
  T_ScaleModeId,
  T_ScaleModeGroup,
} from "@scale"
export {
  SCALE_MODE,
  SCALE_MODE_ID,
  SCALE_MODE_IDS,
  SCALE_MODE_GROUPS,
  getModeNameByModeKey,
  getModeTypeByModeKey,
  getIntervalListByModeKey,
} from "@scale"

// ==================== Chord 模块 ====================
export {
  getChordTransformByPianoKeyIds,
  parseChordSymbol,
  parsedChordToChord,
} from "@chord"
export type {
  T_ChordIntervalNum,
  T_ChordDegreeInput,
  I_TransformPanel,
  I_ChordIntervalPanel,
  I_ChordNotesPanel,
  I_ChordInstanceMeta,
  T_ParsedChordKind,
  T_ParsedHashTransform,
  I_ParsedChordSymbol,
} from "@chord"

// ==================== ChordFormula 模块 ====================
export {
  CHORD_FORMULA_ID,
  SKELETON_IDS,
  TRIAD_SKELETON_IDS,
  SKELETON_TO_TRIAD_MAP,
  SKELETON_DEGREE_MAP,
  CHORD_DEGREES,
  isSkeletonId,
  isTriadSkeletonId,
  getChordFormulaMetaById,
  getAllChordFormulaMetaList,
  getChordFormulaByTags,
  deriveTags,
} from "@chord-formula"
export type {
  T_ChordFormulaId,
  I_ChordFormulaMeta,
  T_SkeletonId,
  T_TriadSkeletonId,
  T_DecorationValue,
  T_CompactDecorations,
  I_SkeletonDecomposition,
  T_ChordTag,
} from "@chord-formula"

// ==================== Find 模块 ====================
export {
  findChord,
  findScaleByDegreePositions,
  findByHash,
  findByScaleHash,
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
  findNotesInScales,
  areNotesInScale,
  findNoteDegreeInAllScales,
  findNoteDegreeInScale,
} from "@find"
export type {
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
  I_FormatChordOptions,
  T_SimplifyLevel,
  I_SimplifiedChord,
  T_DegreeNotationSystem,
  I_FormatDegreeOptions,
  T_ChromaPreset,
  I_ChromaScoreConfig,
  I_ChromaChordCandidate,
  I_WeightedMidiNote,
  I_ScaleHashEntry,
  I_ScaleHashResult,
  I_ScaleSpelling,
  I_DegreePositionConstraint,
  I_ScaleData,
  I_NotesInScale,
  I_NoteDegree,
  I_NoteDegreeInScale,
} from "@find"

// ==================== KeySignature 模块 ====================
export {
  getScaleByStaveAlters,
  getStaveAlterByNote,
  getAlterStepListByNum,
  getRelativeMinor,
  getRelativeMajor,
  getEnharmonicKey,
  getNeighborKeys,
  getKeySignatureDistance,
} from "@key-signature"
export type { I_KeyTonic } from "@key-signature"

// ==================== Factory 模块 ====================
export { getNote, getInterval, getChord, getScale } from "@factory"

// ==================== 五度圈 ====================
export * as circleOfFifths from "@circle-of-fifths"
export type { I_FifthCircle } from "@circle-of-fifths"

// ==================== 数学工具 ====================
export {
  Radix,
  Base7Radix,
  Base12Radix,
  StepRadix,
  IntervalRadix,
  ScaleRadix,
  SemitoneRadix,
} from "@common/radix"
