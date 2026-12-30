/**
 * music12 v6.0.0 — Global Sandbox API Reference for `scripts/eval.mjs`
 *
 * ALL symbols below (plus `m12` namespace and `INPUT` from `--input`) are
 * pre-injected into the top-level scope of `node scripts/eval.mjs` — do NOT write `import`.
 *
 * Conventions:
 * - `pianoKeyId`: integer `0..11` (`0=C, 1=P(C#/Db), 2=D, 3=Q(D#/Eb), 4=E, 5=F, 6=X(F#/Gb), 7=G, 8=Y(G#/Ab), 9=A, 10=Z(A#/Bb), 11=B`).
 * - Logical octave MIDI `pitchValue`: `octave * 12 + semitoneWithinOctave` (`C4 = 48`, `C5 = 60`, `Cb0 = -1`).
 * - Mirrored 3-Layer Architecture:
 *     Layer 1 (Templates): 18 `T_SkeletonId` / 97 `ChordFormula` | 45 `ScaleMode` / 63 `ScaleProfile`
 *     Layer 2 (12-TET Keys): `Chord` (`keyMask`, `pianoKeyIds`)  | `Scale` (`keyMask`, `pianoKeyIds`)
 *     Layer 3 (Staff Spelling): `ChordSpelling` (`getSpellings`) | `ScaleSpelling` (`getSpellings`)
 */

export type T_NoteStep = "C" | "D" | "E" | "F" | "G" | "A" | "B"
export type T_AlterValue = -2 | -1 | 0 | 1 | 2
export type T_IntervalType = "p" | "maj" | "min" | "aug" | "dim" | "double_aug" | "double_dim"
export type T_PianoKeySymbol = "C" | "P" | "D" | "Q" | "E" | "F" | "X" | "G" | "Y" | "A" | "Z" | "B"
export type T_PianoKeyInput = number | T_PianoKeySymbol | Lowercase<T_PianoKeySymbol>

// ==================== 1. Note / PianoKey / Interval ====================

export declare class PianoKey {
  static readonly SYMBOLS: readonly T_PianoKeySymbol[]
  readonly pianoKeyId: number // 0..11
  readonly octave: number
  readonly pitchValue: number
  readonly isBlack: boolean
  constructor(pianoKeyId: number, octave?: number)
  static fromPitchInt(pitchValue: number): PianoKey
}

export declare class Note {
  step: T_NoteStep
  alter: T_AlterValue
  octave: number
  artName: string
  mathName: string
  fifthValue: number
  isNormal: boolean
  isBlack: boolean
  pianoKeyId: number
  readonly pitchValue: number
  readonly simpleDescription: string
  readonly pianoKey: PianoKey
  constructor(step?: T_NoteStep, alter?: T_AlterValue, octave?: number)
  getNoteByInterval(interval: Interval, options?: { isAscending?: boolean }): Note
  getNoteByIntervalString(notation: string, options?: { isAscending?: boolean }): Note
  getSamePitchNotes(options?: { isSelfIncluded?: boolean; alterAbsLte?: 0 | 1 | 2 }): Note[]
  semitoneMove(moveStep: number): Note
  get251as(noteAs: number): Note[]
}

export declare class Interval {
  type: T_IntervalType
  num: number
  numWithinOctave: number
  semitoneGap: number
  isNatural: boolean
  readonly simpleDescription: string
  constructor(intervalType?: T_IntervalType, intervalNum?: number)
  getEqualInterval(options?: {
    isSelfTypeExcluded?: boolean
    isAugDimExcluded?: boolean
    isDoubleAugDimExcluded?: boolean
  }): Interval[]
}

export declare function getNote(step: T_NoteStep, alter?: T_AlterValue, octave?: number): Note
export declare function getInterval(type: T_IntervalType, num: number): Interval
export declare function getNoteByPianoKeyId(
  pianoKeyId: number,
  options?: { octave?: number; isComplexIncluded?: boolean },
): Record<string, Note | null>
export declare function getUpwardPianoKeyGap(basePianoKeyId: number, targetPianoKeyId: number): number
export declare function getIntervalByComparingNotes(n1: Note, n2: Note): Interval
export declare function getIntervalBySemitoneGap(semitoneGap: number): Interval[]

// ==================== 2. Chord (3-Layer) & 4-Stage Symbol Parser ====================

export type T_TriadSkeletonId = "maj3" | "min3" | "dim3" | "aug3" | "sus2" | "sus4"
export type T_SkeletonId =
  | T_TriadSkeletonId
  | "maj6" | "min6"
  | "maj7" | "dom7" | "min7" | "halfdim7" | "dim7" | "minmaj7"
  | "dom7sus2" | "dom7sus4" | "maj7sus2" | "maj7sus4"

export type T_ChordIntervalNum = 2 | 3 | 4 | 5 | 6 | 7 | 9 | 11 | 13
export type T_ChordDegreeInput =
  | T_ChordIntervalNum
  | `${"#" | "b" | "♯" | "♭" | ""}${T_ChordIntervalNum}`
  | [T_IntervalType, T_ChordIntervalNum]

export interface I_ChordDegreeNote {
  degree: 1 | T_ChordIntervalNum
  step: T_NoteStep
  alter: T_AlterValue
  octaveOffset: number // integer floor((rootStepIndex + degree - 1) / 7)
  pianoKeyId: number
}

export interface I_ChordSpelling {
  rootStep: T_NoteStep
  rootAlter: T_AlterValue
  notes: readonly I_ChordDegreeNote[]
  degreeNotes: Partial<Record<1 | T_ChordIntervalNum, I_ChordDegreeNote>>
  naturalNotesNum: number
  alteredNotesNum: number
  singleAlteredNum: number
  doubleAlteredNum: number
  alterSum: number
  absAlterSum: number
  isTheoretical: boolean
  enharmonicRoot: readonly [T_NoteStep, T_AlterValue] | null
}

export declare class Chord {
  readonly rootPianoKeyId: number
  readonly skeletonId: T_SkeletonId
  readonly triadSkeletonId: T_TriadSkeletonId
  readonly isSkeleton: boolean
  readonly hasDecorations: boolean
  readonly decorations: Partial<Record<T_ChordIntervalNum, T_IntervalType | "omit">>
  readonly matchedFormulaId: string | null // hits 97 dictionary or null for off-menu chords
  readonly scoreSymbol: string
  readonly cnName: string
  readonly intervalPanel: Partial<Record<T_ChordIntervalNum, T_IntervalType>>
  readonly intervalList: [T_IntervalType, number][]
  readonly pianoKeyIds: number[]
  readonly pianoKeyIdsSorted: number[]
  readonly notesNum: number
  readonly keyMask: number // 12-bit bitmask
  readonly degreeToPianoKeyId: Partial<Record<1 | T_ChordIntervalNum, number>>

  /** Strictly accepts ONLY the 18 atomic T_SkeletonId values */
  constructor(rootPianoKeyId: number, skeletonId: T_SkeletonId)
  static fromSymbol(symbol: string): Chord
  static fromParsed(parsed: I_ParsedChordSymbol): Chord | null

  set(...inputs: T_ChordDegreeInput[]): this
  ext(extension: 9 | 11 | 13): this
  setSus(susNum: 2 | 4): this
  setOmit(...degrees: T_ChordIntervalNum[]): this
  unset(...degrees: T_ChordIntervalNum[]): this
  clearDecorations(): this
  toSkeleton(): Chord
  toTriadSkeleton(): Chord
  find(config?: I_FindChordConfig): I_FindResult[]

  /** Layer 3: 17 standard isNormal roots sorted simplest-first */
  getSpellings(): readonly I_ChordSpelling[]
  getPreferredSpelling(prefer?: "flat" | "sharp"): I_ChordSpelling
  /** Layer 3: accepts all 35 |rootAlter| <= 2 roots; throws ChordError on |alter| >= 3 */
  getSpelling(step: T_NoteStep, alter?: T_AlterValue): I_ChordSpelling
}

export declare function getChord(step: T_NoteStep, alter: T_AlterValue, skeletonId: T_SkeletonId): Chord
export declare function spellingToNotes(spelling: I_ChordSpelling, rootOctave?: number): Note[]
export declare const SKELETON_IDS: readonly T_SkeletonId[]
export declare const TRIAD_SKELETON_IDS: readonly T_TriadSkeletonId[]
export declare function getChordFormulaMetaById(id: string): Record<string, unknown>
export declare function getChordFormulaByTags(tags: string[]): Record<string, unknown>[]

export interface I_ParsedChordSymbol {
  raw: string
  kind: "chord" | "power" | "no_chord" | "unknown"
  rootStep: T_NoteStep | null
  rootAlter: T_AlterValue | null
  rootPianoKeyId: number | null
  bassStep: T_NoteStep | null
  bassAlter: T_AlterValue | null
  bassPianoKeyId: number | null
  skeletonId: T_SkeletonId | null
  decorations: Partial<Record<T_ChordIntervalNum, T_IntervalType | "omit">>
  formulaId: string | null
  pianoKeyIds: number[]
  dialect: "pop" | "harte" | "canonical" | "sentinel"
}
export declare function parseChordSymbol(symbol: string): I_ParsedChordSymbol
export declare function parsedChordToChord(parsed: I_ParsedChordSymbol): Chord | null

// ==================== 3. Scale (3-Layer: 45 ScaleMode × 63 ScaleProfile) ====================

export type T_ScaleDegreeNum = 1 | 2 | 3 | 4 | 5 | 6 | 7
export type T_ScaleDegreeRole = "tonic" | "characteristic" | "leading" | "pillar" | "normal" | "passing"
export type T_ScaleSystem =
  | "western_tonal" | "western_modal" | "western_symmetric" | "world_other"
  | "chinese_pentatonic" | "chinese_yayue" | "chinese_qingyue" | "chinese_yanyue"

export interface I_ScaleProfile {
  profileId: string
  canonicalModeId: string
  cnName: string
  system: T_ScaleSystem
  description?: string
  ascendingModeId?: string
  descendingModeId?: string
  degrees: Partial<Record<T_ScaleDegreeNum, {
    role: T_ScaleDegreeRole
    label?: string // e.g. "宫" | "商" | "角" | "徵" | "羽" | "清角" | "变徵" | "变宫" | "闰"
    tendencyTo?: T_ScaleDegreeNum
  }>>
}

export interface I_ScaleSpelling {
  rootStep: T_NoteStep
  rootAlter: T_AlterValue
  degreeNotes: Record<T_ScaleDegreeNum, { degree: T_ScaleDegreeNum; step: T_NoteStep; alter: T_AlterValue; pianoKeyId: number } | null>
  notes: readonly { degree: T_ScaleDegreeNum; step: T_NoteStep; alter: T_AlterValue; pianoKeyId: number }[]
  naturalNotesNum: number
  alteredNotesNum: number
  singleAlteredNum: number
  doubleAlteredNum: number
  alterSum: number
  alterDirectionSum: number
  absAlterSum: number
  keySignature: number // -7..+7
  accidentals: ReadonlyArray<readonly [T_NoteStep, T_AlterValue]>
  isTheoretical: boolean
  enharmonicRoot: readonly [T_NoteStep, T_AlterValue] | null
}

export declare class Scale {
  readonly rootPianoKeyId: number
  readonly scaleModeId: string // 45 canonical IDs
  readonly profileId: string   // 63 profile IDs
  readonly modeName: string
  readonly tonicQuality: "major" | "minor" | "halfdim7" | "dim7"
  readonly mode: Record<string, unknown>
  readonly profile: I_ScaleProfile
  readonly profiles: readonly I_ScaleProfile[]
  readonly pianoKeyIds: readonly number[]
  readonly pianoKeyIdsSorted: readonly number[]
  readonly keyMask: number
  readonly degreeToPianoKeyId: Record<T_ScaleDegreeNum, number | null>
  readonly pianoKeyIdToDegree: Record<number, T_ScaleDegreeNum | null>
  readonly degreeAlterations: readonly (number | null)[]
  readonly chord3OfDegreesList: string[]
  readonly chord7OfDegreesList: string[]

  /** Accepts all 45 ScaleMode IDs, 63 ScaleProfile IDs, or aliases ("MELODIC_MINOR", etc.) */
  constructor(rootPianoKeyId: number, modeOrProfileId: string)
  hasPianoKeyId(pianoKeyId: number): boolean
  getDegreeByPianoKeyId(pianoKeyId: number): T_ScaleDegreeNum | null
  getDegreeAndAlter(pianoKeyId: number): { degree: T_ScaleDegreeNum; alter: number } | null
  getPianoKeyIdByDegree(degree: number): number
  getAlterByDegree(degree: number): number
  getNoteByIntervalNum(num: number): { pianoKeyId: number; octave: number } | null
  getScaleDegreeChord3(scaleDegree: number): I_ChordFindResult[]
  getScaleDegreeChord7(scaleDegree: number): I_ChordFindResult[]

  /** Layer 3: 21 |rootAlter| <= 1 roots sorted with isNormal-first priority */
  getSpellings(): readonly I_ScaleSpelling[]
  getPreferredSpelling(prefer?: "flat" | "sharp"): I_ScaleSpelling
  getSpelling(step: T_NoteStep, alter?: T_AlterValue): I_ScaleSpelling
}

export declare function getScale(step: T_NoteStep, alter: T_AlterValue, modeOrProfileId: string): Scale
export declare function resolveScaleModeId(input: string): string
export declare function getScaleProfiles(modeId: string): readonly I_ScaleProfile[]
export declare function getScaleProfileById(profileId: string): I_ScaleProfile
export declare const SCALE_MODE_IDS: readonly string[]
export declare const SCALE_PROFILE_IDS: readonly string[]

// ==================== 4. Find, Membership Duality, Zero-Glue Display & Chroma ====================

export interface I_FindChordConfig {
  isStrict?: boolean
  rootPianoKeyId?: number
  onlyRootPosition?: boolean
  fallback?: "pcset"
}

export interface I_ChordFindResult {
  type: "chord"
  rootPianoKeyId: number
  rootPianoKeySymbol: T_PianoKeySymbol
  bassPianoKeyId: number
  isRootPosition: boolean
  isInversion: boolean
  formulaId: string
  chordName: string
  isChordFormula: boolean
  isExact: boolean
  cost: number
  tier: number
  transform: Partial<Record<"add" | "omit" | "sharp" | "flat", number | number[]>>
  readonly chord: Chord | null
}

export type I_FindResult = I_ChordFindResult | { type: "pcset"; primeFormIds: number[]; forte?: string; cnName?: string; nearestDistance: number }
export declare function findChord(midiPitchList: number[], config?: I_FindChordConfig): I_FindResult[]
export declare function findByHash(pianoKeyIds: number[]): Omit<I_ChordFindResult, "type" | "bassPianoKeyId" | "isRootPosition" | "isInversion">[]

export type T_ScaleScope = "major" | "minor" | "majorMinor" | "diatonic" | "western" | "pentatonic" | "all"

export declare function findNotesInChords(
  notes: T_PianoKeyInput | readonly T_PianoKeyInput[],
  options?: {
    scope?: "skeletons" | "all" // default "skeletons" (18 skeletons + power5 = 228 chords)
    formulaIds?: readonly string[]
    excludeRoots?: readonly T_PianoKeyInput[]
    includeOwnRoot?: boolean // single note excludes own root by default unless true
  },
): Array<{
  rootPianoKeyId: number
  formulaId: string
  chordName: string
  pianoKeyIds: number[]
  matchedNotes: Array<{ pianoKeyId: number; semitones: number; intervalType: T_IntervalType; intervalNum: number }>
  readonly chord: Chord | null
}>

export declare function findNotesInScales(
  notes: T_PianoKeyInput | readonly T_PianoKeyInput[],
  options?: {
    scope?: T_ScaleScope | readonly T_ScaleScope[] // default "majorMinor" (24 keys)
    scaleModeIds?: readonly string[]
    excludeRoots?: readonly T_PianoKeyInput[]
    includeOwnRoot?: boolean
    limit?: number
  },
): Array<{
  rootPianoKeyId: number
  scaleModeId: string
  activeProfileId: string
  scaleName: string
  profileIds: readonly string[]
  pianoKeyIds: number[]
  matchedNotes: Array<{ pianoKeyId: number; semitones: number; degree: T_ScaleDegreeNum; alter: number }>
  readonly scale: Scale
}>

export declare function findByScaleHash(
  pianoKeyIds: number[],
  options?: { scope?: T_ScaleScope | readonly T_ScaleScope[]; scaleModeIds?: readonly string[]; excludeAsRoot?: number[] },
): Array<{ rootPianoKeyId: number; scaleModeId: string; scaleName: string; readonly scale: Scale; readonly spellings: readonly I_ScaleSpelling[] }>

/** Accepts Chord, findChord result, findNotesInChords result, scoreChroma candidate, simplifyChord result, or parseChordSymbol result directly! */
export type T_ChordDisplayTarget = Chord | I_ParsedChordSymbol | Record<string, unknown>

export declare function formatChordSymbol(
  target: T_ChordDisplayTarget,
  options?: {
    style?: "score" | "ascii"
    qualityStyle?: "standard" | "jazz" | "symbol"
    prefer?: "flat" | "sharp"
    keyContext?: { tonicPianoKeyId: number; mode: "major" | "minor" }
    includeBass?: boolean
  },
): string

export declare function simplifyChord(target: T_ChordDisplayTarget, level?: 0 | 1 | 2 | 3): {
  rootPianoKeyId: number
  bassPianoKeyId?: number | null
  skeletonId: T_SkeletonId | null
  formulaId: string
  pianoKeyIds: number[]
}

export declare function formatChordDegree(
  target: T_ChordDisplayTarget,
  keyContext: { tonicPianoKeyId: number; mode: "major" | "minor" },
  options?: { system?: "roman" | "nashville"; style?: "score" | "ascii"; qualityStyle?: "standard" | "jazz" | "symbol"; includeBass?: boolean },
): string

export declare function scoreChroma(
  chroma12: readonly number[],
  config?: {
    preset?: "skeleton18" | "triad6" | "tetrad12" | "standard51" | "full97" // default "standard51"
    bassChroma?: readonly number[]
    topK?: number
  },
): Array<{ rootPianoKeyId: number; bassPianoKeyId: number | null; skeletonId: T_SkeletonId | null; formulaId: string; score: number }>

export declare function findChordWeighted(
  notes: ReadonlyArray<number | { midi: number; weight?: number }>,
  config?: { preset?: "skeleton18" | "triad6" | "tetrad12" | "standard51" | "full97"; topK?: number },
): Array<{ rootPianoKeyId: number; bassPianoKeyId: number | null; skeletonId: T_SkeletonId | null; formulaId: string; score: number }>

// ==================== 5. KeySignature & CircleOfFifths ====================

export declare function getStaveAlterByNote(step: T_NoteStep, alter?: T_AlterValue): Array<{ alters: number; mode: "MAJOR" | "MINOR"; circleId: number; isTheoretical: boolean }>
export declare function getScaleByStaveAlters(alters: number): { major: { step: T_NoteStep; alter: T_AlterValue }; minor: { step: T_NoteStep; alter: T_AlterValue } }
export declare function getAlterStepListByNum(alters: number): T_NoteStep[]
export declare function getRelativeMinor(step: T_NoteStep, alter?: T_AlterValue): { step: T_NoteStep; alter: T_AlterValue }
export declare function getRelativeMajor(step: T_NoteStep, alter?: T_AlterValue): { step: T_NoteStep; alter: T_AlterValue }
export declare function getEnharmonicKey(step: T_NoteStep, alter?: T_AlterValue): Array<{ step: T_NoteStep; alter: T_AlterValue; alters: number }>
export declare function getNeighborKeys(step: T_NoteStep, alter?: T_AlterValue): { dominant: { step: T_NoteStep; alter: T_AlterValue }; subdominant: { step: T_NoteStep; alter: T_AlterValue } }
export declare function getKeySignatureDistance(a: { step: T_NoteStep; alter?: T_AlterValue }, b: { step: T_NoteStep; alter?: T_AlterValue }): { clockwise: number; counterClockwise: number; minDistance: number }

export declare const INPUT: any
export declare const m12: Record<string, any>
