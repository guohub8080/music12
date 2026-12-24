import { mkdirSync, writeFileSync } from "fs"
import { dirname, resolve } from "path"
import { fileURLToPath } from "url"
import {
  Chord,
  Interval,
  Note,
  SKELETON_IDS,
  Scale,
  findChord,
  findChordWeighted,
  formatChordDegree,
  formatChordSymbol,
  getAllChordFormulaMetaList,
  getAlterStepListByNum,
  getStaveAlterByNote,
  parseChordSymbol,
  scoreChroma,
  simplifyChord,
  type I_ChromaScoreConfig,
  type I_FormatChordInput,
  type I_FormatChordOptions,
  type I_FormatDegreeOptions,
  type I_KeyContext,
  type I_WeightedMidiNote,
  type T_ChordDegreeInput,
  type T_ChordIntervalNum,
  type T_SimplifyLevel,
  type T_SkeletonId,
} from "../typescript"
import { unpackFormulaToChord } from "../typescript/Chord/cls/unpackFormulaToChord"
import { getFifthCircleByAlter } from "../typescript/CircleOfFifths"
import { PianoKey } from "../typescript/PianoKey"
import { SCALE_MODE_META_MAP } from "../typescript/ScaleMode/static/SCALE_MODE_META_MAP"

const __dirname = dirname(fileURLToPath(import.meta.url))
const OUT_DIR = resolve(__dirname, "../test/vectors")
mkdirSync(OUT_DIR, { recursive: true })

export type T_ChordSkeletonVectorOp =
  | { op: "set"; args: (string | number)[] }
  | { op: "ext"; arg: 9 | 11 | 13 }
  | { op: "setSus"; arg?: 2 | 4 }
  | { op: "setOmit"; args: number[] }
  | { op: "unset"; args: number[] }
  | { op: "clearDecorations" }
  | { op: "toSkeleton" }
  | { op: "toTriadSkeleton" }

export interface I_ApiV60Vector {
  id: string
  module: "Chord" | "Find"
  fn:
    | "chordSkeleton"
    | "parseChordSymbol"
    | "formatChordSymbol"
    | "simplifyChord"
    | "formatChordDegree"
    | "scoreChroma"
    | "findChordWeighted"
  input: Record<string, unknown>
  output?: unknown
  expectError: boolean
  errorContains?: string
  tolerance?: number
}

export const executeChordSkeletonOps = (
  rootPianoKeyId: number,
  skeletonId: string,
  ops: readonly T_ChordSkeletonVectorOp[] = [],
) => {
  let chord = new Chord(rootPianoKeyId, skeletonId as T_SkeletonId)
  for (const step of ops) {
    if (step.op === "set") {
      chord.set(...(step.args as T_ChordDegreeInput[]))
    } else if (step.op === "ext") {
      chord.ext(step.arg)
    } else if (step.op === "setSus") {
      chord.setSus(step.arg)
    } else if (step.op === "setOmit") {
      chord.setOmit(...(step.args as T_ChordIntervalNum[]))
    } else if (step.op === "unset") {
      chord.unset(...(step.args as T_ChordIntervalNum[]))
    } else if (step.op === "clearDecorations") {
      chord.clearDecorations()
    } else if (step.op === "toSkeleton") {
      chord = chord.toSkeleton()
    } else if (step.op === "toTriadSkeleton") {
      chord = chord.toTriadSkeleton()
    }
  }
  return {
    rootPianoKeyId: chord.rootPianoKeyId,
    skeletonId: chord.skeletonId,
    triadSkeletonId: chord.triadSkeletonId,
    isSkeleton: chord.isSkeleton,
    hasDecorations: chord.hasDecorations,
    matchedFormulaId: chord.matchedFormulaId,
    scoreSymbol: chord.scoreSymbol,
    pianoKeyIds: chord.pianoKeyIds,
    pianoKeyIdsSorted: chord.pianoKeyIdsSorted,
    notesNum: chord.notesNum,
  }
}

export const generateGoldenVectors = (): number => {
  const vectors: Array<{
    id: string
    module: string
    fn: string
    input: unknown
    output: unknown
  }> = []
  let counter = 0
  const add = (module: string, fn: string, input: unknown, output: unknown) => {
    vectors.push({ id: `${module}-${++counter}`, module, fn, input, output })
  }

  // 1. Note
  for (const [step, alter, octave] of [
    ["C", 0, 4],
    ["D", 0, 4],
    ["E", 0, 4],
    ["F", 0, 4],
    ["G", 0, 4],
    ["A", 0, 4],
    ["B", 0, 4],
    ["C", 1, 4],
    ["D", 1, 4],
    ["F", 1, 4],
    ["G", 1, 4],
    ["A", 1, 4],
    ["C", -1, 4],
    ["D", -1, 4],
    ["E", -1, 4],
    ["B", -1, 4],
    ["C", 0, 3],
    ["C", 0, 5],
    ["A", 0, 4],
  ] as const) {
    const n = new Note(step, alter, octave)
    add(
      "Note",
      "constructor",
      { step, alter, octave },
      {
        pitchValue: n.pitchValue,
        pianoKeyId: n.pianoKeyId,
        artName: n.artName,
        isNormal: n.isNormal,
        isBlack: n.isBlack,
      },
    )
  }

  const c4 = new Note("C", 0, 4)
  for (const move of [1, 2, 3, 5, 7, 12, -1, -2, -5, -12]) {
    const result = c4.semitoneMove(move)
    add(
      "Note",
      "semitoneMove",
      { step: "C", alter: 0, octave: 4, move },
      {
        step: result.step,
        alter: result.alter,
        octave: result.octave,
      },
    )
  }

  const intervals: [string, number][] = [
    ["p", 1],
    ["maj", 2],
    ["maj", 3],
    ["p", 4],
    ["p", 5],
    ["maj", 6],
    ["maj", 7],
    ["p", 8],
    ["min", 3],
    ["aug", 4],
    ["dim", 5],
    ["maj", 9],
  ]
  for (const [type, num] of intervals) {
    const interval = new Interval(type as never, num)
    const result = c4.getNoteByInterval(interval)
    add(
      "Note",
      "getNoteByInterval",
      { step: "C", alter: 0, octave: 4, intervalType: type, intervalNum: num },
      {
        step: result.step,
        alter: result.alter,
        octave: result.octave,
      },
    )
  }

  // 2. Interval
  for (const [type, num] of intervals) {
    const interval = new Interval(type as never, num)
    add(
      "Interval",
      "constructor",
      { type, num },
      {
        semitoneGap: interval.semitoneGap,
        semitoneGapWithinOctave: interval.semitoneGapWithinOctave,
        isNatural: interval.isNatural,
        cnPrefix: interval.cnPrefix,
      },
    )
  }

  // 3. Scale (63 modes × 12 roots)
  const allModeIds = Object.keys(SCALE_MODE_META_MAP)
  for (const rootPianoKeyId of [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11]) {
    for (const modeId of allModeIds) {
      const scale = new Scale(rootPianoKeyId, modeId as never)
      add(
        "Scale",
        "constructor",
        { rootPianoKeyId, scaleModeId: modeId },
        {
          pianoKeyIds: scale.pianoKeyIds,
          pianoKeyIdsSorted: scale.pianoKeyIdsSorted,
          modeName: scale.modeName,
          type: scale.type,
        },
      )
    }
  }

  // 4. Chord (18 atomic skeletons × 12 roots)
  for (const rootPianoKeyId of [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11]) {
    for (const skeletonId of SKELETON_IDS) {
      const chord = new Chord(rootPianoKeyId, skeletonId)
      add(
        "Chord",
        "constructor",
        { rootPianoKeyId, skeletonId },
        {
          skeletonId: chord.skeletonId,
          triadSkeletonId: chord.triadSkeletonId,
          isSkeleton: chord.isSkeleton,
          matchedFormulaId: chord.matchedFormulaId,
          pianoKeyIds: chord.pianoKeyIds,
          pianoKeyIdsSorted: chord.pianoKeyIdsSorted,
          notesNum: chord.notesNum,
          baseSymbol: chord.baseSymbol,
          scoreSymbol: chord.scoreSymbol,
        },
      )
    }
  }

  // 5. ChordFormula (97 formulas × 12 roots bijection)
  const allMetas = getAllChordFormulaMetaList()
  for (const rootPianoKeyId of [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11]) {
    for (const meta of allMetas) {
      const chord = unpackFormulaToChord(rootPianoKeyId, meta.chordFormulaId)
      add(
        "ChordFormula",
        "bijection",
        { rootPianoKeyId, chordFormulaId: meta.chordFormulaId },
        {
          skeletonId: chord.skeletonId,
          triadSkeletonId: chord.triadSkeletonId,
          isSkeleton: chord.isSkeleton,
          matchedFormulaId: chord.matchedFormulaId,
          pianoKeyIds: chord.pianoKeyIds,
          pianoKeyIdsSorted: chord.pianoKeyIdsSorted,
          notesNum: chord.notesNum,
          scoreSymbol: chord.scoreSymbol,
        },
      )
    }
  }

  for (const skeletonId of ["maj3", "maj7", "dom7"] as const) {
    for (const rootPianoKeyId of [0, 5, 7]) {
      const c7 = new Chord(rootPianoKeyId, skeletonId).set(7)
      add(
        "Chord",
        "set7",
        { rootPianoKeyId, skeletonId, set: 7 },
        {
          skeletonId: c7.skeletonId,
          matchedFormulaId: c7.matchedFormulaId,
          pianoKeyIds: c7.pianoKeyIds,
          notesNum: c7.notesNum,
        },
      )
      const cSus = new Chord(rootPianoKeyId, skeletonId).setSus(4)
      add(
        "Chord",
        "setSus4",
        { rootPianoKeyId, skeletonId, sus: 4 },
        {
          skeletonId: cSus.skeletonId,
          matchedFormulaId: cSus.matchedFormulaId,
          pianoKeyIds: cSus.pianoKeyIds,
        },
      )
    }
  }

  // 6. Find
  const chordInputs = [
    [60, 64, 67],
    [60, 63, 67],
    [60, 64, 67, 69],
    [60, 64, 67, 70],
    [60, 64, 67, 71],
    [60, 63, 67, 70],
    [62, 65, 69],
    [57, 60, 64],
    [60, 64, 67, 72],
    [59, 62, 65],
  ]
  for (const midiPitchList of chordInputs) {
    const results = findChord(midiPitchList)
    const top3 = results.slice(0, 3).map((r) =>
      r.type === "chord"
        ? {
            pianoKeyIdRoot: r.pianoKeyIdRoot,
            formulaId: r.formulaId,
            isExact: r.isExact,
            cost: r.cost,
            tier: r.tier,
          }
        : { type: r.type },
    )
    add("Find", "findChord", { midiPitchList }, top3)
  }

  // 7. KeySignature
  for (const num of [-7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7]) {
    add("KeySignature", "getAlterStepListByNum", { num }, getAlterStepListByNum(num))
  }
  for (const [step, alter] of [
    ["C", 0],
    ["F", 1],
    ["B", -1],
    ["G", 0],
  ] as const) {
    add(
      "KeySignature",
      "getStaveAlterByNote",
      { step, alter },
      getStaveAlterByNote(step, alter),
    )
  }

  // 8. CircleOfFifths
  for (const alter of [-7, -5, -3, -1, 0, 1, 3, 5, 7]) {
    const c = getFifthCircleByAlter(alter)
    add("CircleOfFifths", "getFifthCircleByAlter", { alter }, { radixBase: c.radixBase })
  }

  // 9. PianoKey
  for (const pitchInt of [48, 49, 50, 60, 61, 69, 72]) {
    const pk = PianoKey.fromPitchInt(pitchInt)
    add(
      "PianoKey",
      "fromPitchInt",
      { pitchInt },
      {
        isBlack: pk.isBlack,
        pitchValue: pk.pitchValue,
      },
    )
  }

  const outPath = resolve(OUT_DIR, "golden-vectors.json")
  writeFileSync(outPath, JSON.stringify(vectors, null, 2) + "\n", "utf-8")
  return vectors.length
}

export const generateApiV60Vectors = (): number => {
  const vectors: I_ApiV60Vector[] = []
  const seqByFn: Record<string, number> = {}

  const nextId = (fn: I_ApiV60Vector["fn"]): string => {
    seqByFn[fn] = (seqByFn[fn] || 0) + 1
    return `${fn}-${String(seqByFn[fn]).padStart(3, "0")}`
  }

  const addOk = (
    module: "Chord" | "Find",
    fn: I_ApiV60Vector["fn"],
    input: Record<string, unknown>,
    output: unknown,
    tolerance?: number,
  ) => {
    const entry: I_ApiV60Vector = {
      id: nextId(fn),
      module,
      fn,
      input,
      output,
      expectError: false,
    }
    if (tolerance !== undefined) {
      entry.tolerance = tolerance
    }
    vectors.push(entry)
  }

  const addErr = (
    module: "Chord" | "Find",
    fn: I_ApiV60Vector["fn"],
    input: Record<string, unknown>,
    errorContains: string,
  ) => {
    vectors.push({
      id: nextId(fn),
      module,
      fn,
      input,
      expectError: true,
      errorContains,
    })
  }

  // ==================== 1. chordSkeleton (36 vectors) ====================
  for (const [idx, skel] of SKELETON_IDS.entries()) {
    const root = (idx * 7) % 12
    addOk(
      "Chord",
      "chordSkeleton",
      { rootPianoKeyId: root, skeletonId: skel, ops: [] },
      executeChordSkeletonOps(root, skel, []),
    )
  }

  const skeletonOpCases: Array<{
    root: number
    skel: T_SkeletonId
    ops: T_ChordSkeletonVectorOp[]
  }> = [
    { root: 0, skel: "maj3", ops: [{ op: "set", args: ["b5"] }] },
    {
      root: 0,
      skel: "maj3",
      ops: [{ op: "set", args: ["b5"] }, { op: "toSkeleton" }],
    },
    { root: 0, skel: "maj3", ops: [{ op: "set", args: [6, 9] }] },
    {
      root: 0,
      skel: "maj6",
      ops: [{ op: "set", args: [9] }, { op: "toSkeleton" }],
    },
    {
      root: 0,
      skel: "maj6",
      ops: [{ op: "set", args: [9] }, { op: "toTriadSkeleton" }],
    },
    { root: 0, skel: "maj7", ops: [{ op: "set", args: ["#11"] }] },
    {
      root: 0,
      skel: "maj7",
      ops: [{ op: "ext", arg: 13 }, { op: "set", args: ["#11"] }],
    },
    {
      root: 0,
      skel: "maj7",
      ops: [
        { op: "ext", arg: 13 },
        { op: "set", args: ["#11"] },
        { op: "toSkeleton" },
      ],
    },
    {
      root: 0,
      skel: "maj7",
      ops: [
        { op: "ext", arg: 13 },
        { op: "set", args: ["#11"] },
        { op: "toTriadSkeleton" },
      ],
    },
    { root: 7, skel: "dom7sus4", ops: [{ op: "ext", arg: 13 }] },
    { root: 5, skel: "maj7sus2", ops: [{ op: "ext", arg: 13 }] },
    {
      root: 2,
      skel: "halfdim7",
      ops: [{ op: "ext", arg: 9 }, { op: "toTriadSkeleton" }],
    },
    { root: 0, skel: "min7", ops: [{ op: "set", args: [9, "b13"] }] },
    {
      root: 0,
      skel: "min7",
      ops: [{ op: "set", args: [9, "b13"] }, { op: "unset", args: [13] }],
    },
    {
      root: 0,
      skel: "dom7",
      ops: [{ op: "setOmit", args: [5] }, { op: "set", args: ["b9"] }],
    },
  ]

  for (const tc of skeletonOpCases) {
    addOk(
      "Chord",
      "chordSkeleton",
      { rootPianoKeyId: tc.root, skeletonId: tc.skel, ops: tc.ops },
      executeChordSkeletonOps(tc.root, tc.skel, tc.ops),
    )
  }

  addErr(
    "Chord",
    "chordSkeleton",
    { rootPianoKeyId: 0, skeletonId: "maj3b5", ops: [] },
    "18 atomic chord skeletons",
  )
  addErr(
    "Chord",
    "chordSkeleton",
    { rootPianoKeyId: 0, skeletonId: "dom13", ops: [] },
    "18 atomic chord skeletons",
  )
  addErr(
    "Chord",
    "chordSkeleton",
    { rootPianoKeyId: 0, skeletonId: "maj3", ops: [{ op: "ext", arg: 9 }] },
    "6th or 7th skeleton",
  )
  addErr(
    "Chord",
    "chordSkeleton",
    {
      rootPianoKeyId: 0,
      skeletonId: "dom7",
      ops: [{ op: "set", args: ["b9", "#9"] }],
    },
    "Conflicting",
  )

  // ==================== 2. parseChordSymbol (38 vectors) ====================
  const symbolCases = [
    "N.C.",
    "N",
    "X",
    "C5",
    "Bb5",
    "B(b5)",
    "C",
    "Cm",
    "Cdim",
    "C°",
    "Caug",
    "C+",
    "Csus2",
    "Csus4",
    "C6",
    "Cm6",
    "C6/9",
    "Cm6/9",
    "C6sus2",
    "C6sus4",
    "Cadd2",
    "Cmadd2",
    "Cadd9",
    "Cadd#11",
    "Cmaj7",
    "CM7",
    "CΔ7",
    "C7",
    "Cm7",
    "Cm7b5",
    "Cø",
    "Cdim7",
    "C°7",
    "Cm(maj7)",
    "Cm/maj7",
    "Cmaj7#5",
    "C7sus4",
    "C9sus4",
    "C13",
    "Cmaj7#11",
    "C7(b9,#11,omit5)",
    "G7/B",
    "F#:min7/C#",
    "G:maj(6)/5",
    "D:hdim7",
    "A:(1,5)",
  ]

  for (const symbol of symbolCases) {
    const p = parseChordSymbol(symbol)
    addOk(
      "Chord",
      "parseChordSymbol",
      { symbol },
      {
        raw: p.raw,
        kind: p.kind,
        rootStep: p.rootStep,
        rootAlter: p.rootAlter,
        rootPianoKeyId: p.rootPianoKeyId,
        bassStep: p.bassStep,
        bassAlter: p.bassAlter,
        bassPianoKeyId: p.bassPianoKeyId,
        skeletonId: p.skeletonId,
        formulaId: p.formulaId,
        pianoKeyIds: p.pianoKeyIds,
        dialect: p.dialect,
      },
    )
  }

  for (const [badSymbol, errSub] of [
    ["", "Empty"],
    ["C7alt", "alt"],
    ["C:7(alt)", "alt"],
    ["H7", "Invalid note step"],
    ["C###", "alter"],
    ["C7(b9,#9)", "Conflicting"],
  ] as const) {
    addErr("Chord", "parseChordSymbol", { symbol: badSymbol }, errSub)
  }

  // ==================== 3. formatChordSymbol (25 vectors) ====================
  const formatCases: Array<{
    chord: I_FormatChordInput
    options?: I_FormatChordOptions
  }> = [
    { chord: { rootPianoKeyId: 0, formulaId: "maj3" } },
    { chord: { rootPianoKeyId: 0, formulaId: "maj3b5" } },
    { chord: { rootPianoKeyId: 0, formulaId: "maj6" } },
    { chord: { rootPianoKeyId: 0, formulaId: "maj6add9" } },
    { chord: { rootPianoKeyId: 0, formulaId: "maj7" } },
    {
      chord: { rootPianoKeyId: 0, formulaId: "maj7" },
      options: { qualityStyle: "short" },
    },
    {
      chord: { rootPianoKeyId: 0, formulaId: "maj7" },
      options: { qualityStyle: "jazz" },
    },
    {
      chord: { rootPianoKeyId: 0, formulaId: "maj9#11" },
      options: { qualityStyle: "jazz", style: "ascii" },
    },
    { chord: { rootPianoKeyId: 3, formulaId: "min7" } },
    {
      chord: { rootPianoKeyId: 3, formulaId: "min7" },
      options: { prefer: "sharp" },
    },
    {
      chord: { rootPianoKeyId: 6, formulaId: "dom7" },
      options: { prefer: "flat" },
    },
    {
      chord: { rootPianoKeyId: 10, formulaId: "dom7", bassPianoKeyId: 6 },
      options: { prefer: "pianoKeySymbol" },
    },
    {
      chord: { rootPianoKeyId: 10, formulaId: "maj3" },
      options: { keyContext: { tonicPianoKeyId: 5, mode: "major" } },
    },
    {
      chord: { rootPianoKeyId: 6, formulaId: "halfdim7" },
      options: { keyContext: { tonicPianoKeyId: 7, mode: "major" } },
    },
    {
      chord: { rootPianoKeyId: 6, formulaId: "halfdim7" },
      options: {
        keyContext: { tonicPianoKeyId: 7, mode: "major" },
        style: "ascii",
      },
    },
    {
      chord: { rootPianoKeyId: 11, formulaId: "dim7" },
      options: { style: "ascii" },
    },
    {
      chord: { rootPianoKeyId: 6, formulaId: "maj3" },
      options: {
        keyContext: { tonicPianoKeyId: 6, mode: "major" },
        prefer: "flat",
      },
    },
    {
      chord: { rootPianoKeyId: 5, formulaId: "min3" },
      options: {
        keyContext: { tonicPianoKeyId: 6, mode: "major", staveAlters: 6 },
      },
    },
    {
      chord: {
        rootPianoKeyId: 0,
        formulaId: "maj7",
        transform: { omit: 5 },
        bassPianoKeyId: 4,
      },
    },
    {
      chord: {
        rootPianoKeyId: 0,
        formulaId: "maj7",
        transform: { omit: 5 },
        bassPianoKeyId: 4,
      },
      options: { includeTransform: false, includeBass: false },
    },
    { chord: { rootPianoKeyId: 10, formulaId: "power5" } },
    {
      chord: {
        rootPianoKeyId: 0,
        isChordFormula: false,
        cnName: "分叉三和弦",
      },
    },
    {
      chord: {
        rootPianoKeyId: 0,
        skeletonId: "min7",
        decorations: { 9: "maj", 13: "min" } as never,
      },
    },
  ]

  for (const fc of formatCases) {
    addOk(
      "Find",
      "formatChordSymbol",
      { chord: fc.chord, ...(fc.options ? { options: fc.options } : {}) },
      formatChordSymbol(fc.chord, fc.options),
    )
  }

  addErr(
    "Find",
    "formatChordSymbol",
    { chord: { rootPianoKeyId: 0, formulaId: "legacy_unknown" } },
    "Unknown chord formulaId",
  )

  // ==================== 4. simplifyChord (21 vectors) ====================
  const simplifyCases: Array<{
    chord: I_FormatChordInput
    level: T_SimplifyLevel
  }> = [
    {
      chord: {
        rootPianoKeyId: 0,
        formulaId: "maj13#11",
        transform: { omit: 5 },
        bassPianoKeyId: 4,
      },
      level: 0,
    },
    {
      chord: {
        rootPianoKeyId: 0,
        formulaId: "maj13#11",
        transform: { omit: 5 },
        bassPianoKeyId: 4,
      },
      level: 1,
    },
    {
      chord: {
        rootPianoKeyId: 0,
        formulaId: "maj13#11",
        transform: { omit: 5 },
        bassPianoKeyId: 4,
      },
      level: 2,
    },
    {
      chord: {
        rootPianoKeyId: 0,
        formulaId: "maj13#11",
        transform: { omit: 5 },
        bassPianoKeyId: 4,
      },
      level: 3,
    },
    { chord: { rootPianoKeyId: 7, formulaId: "dom13b9" }, level: 1 },
    { chord: { rootPianoKeyId: 7, formulaId: "dom13b9" }, level: 2 },
    { chord: { rootPianoKeyId: 7, formulaId: "dom13b9" }, level: 3 },
    { chord: { rootPianoKeyId: 0, formulaId: "maj6add9" }, level: 1 },
    { chord: { rootPianoKeyId: 0, formulaId: "maj6add9" }, level: 2 },
    { chord: { rootPianoKeyId: 0, formulaId: "maj6add9" }, level: 3 },
    { chord: { rootPianoKeyId: 9, formulaId: "min6add9" }, level: 1 },
    { chord: { rootPianoKeyId: 9, formulaId: "min6add9" }, level: 3 },
    { chord: { rootPianoKeyId: 2, formulaId: "min9b5" }, level: 1 },
    { chord: { rootPianoKeyId: 2, formulaId: "min9b5" }, level: 3 },
    { chord: { rootPianoKeyId: 0, formulaId: "maj9#5" }, level: 1 },
    { chord: { rootPianoKeyId: 0, formulaId: "maj9#5" }, level: 2 },
    { chord: { rootPianoKeyId: 7, formulaId: "dom9sus4" }, level: 1 },
    { chord: { rootPianoKeyId: 7, formulaId: "dom9sus4" }, level: 3 },
    { chord: { rootPianoKeyId: 0, formulaId: "maj3b5" }, level: 1 },
    { chord: { rootPianoKeyId: 0, formulaId: "maj3b5" }, level: 2 },
    {
      chord: { rootPianoKeyId: 0, formulaId: "power5", bassPianoKeyId: 7 },
      level: 3,
    },
  ]

  for (const sc of simplifyCases) {
    addOk(
      "Find",
      "simplifyChord",
      { chord: sc.chord, level: sc.level },
      simplifyChord(sc.chord, sc.level),
    )
  }

  addErr(
    "Find",
    "simplifyChord",
    { chord: { rootPianoKeyId: 0, formulaId: "maj7" }, level: 4 },
    "level",
  )

  // ==================== 5. formatChordDegree (22 vectors) ====================
  const cMaj: I_KeyContext = { tonicPianoKeyId: 0, mode: "major" }
  const aMin: I_KeyContext = { tonicPianoKeyId: 9, mode: "minor" }

  const degreeCases: Array<{
    chord: I_FormatChordInput
    keyContext: I_KeyContext
    options?: I_FormatDegreeOptions
  }> = [
    { chord: { rootPianoKeyId: 0, formulaId: "maj3" }, keyContext: cMaj },
    {
      chord: { rootPianoKeyId: 0, formulaId: "maj3", bassPianoKeyId: 4 },
      keyContext: cMaj,
    },
    {
      chord: { rootPianoKeyId: 0, formulaId: "maj3", bassPianoKeyId: 4 },
      keyContext: cMaj,
      options: { system: "nashville" },
    },
    { chord: { rootPianoKeyId: 2, formulaId: "min7" }, keyContext: cMaj },
    {
      chord: { rootPianoKeyId: 2, formulaId: "min7" },
      keyContext: cMaj,
      options: { system: "nashville" },
    },
    { chord: { rootPianoKeyId: 2, formulaId: "min6" }, keyContext: cMaj },
    { chord: { rootPianoKeyId: 2, formulaId: "minmaj7" }, keyContext: cMaj },
    {
      chord: { rootPianoKeyId: 2, formulaId: "minmaj7" },
      keyContext: cMaj,
      options: { qualityStyle: "short" },
    },
    {
      chord: { rootPianoKeyId: 5, formulaId: "maj7" },
      keyContext: cMaj,
      options: { qualityStyle: "jazz" },
    },
    { chord: { rootPianoKeyId: 7, formulaId: "dom7" }, keyContext: cMaj },
    {
      chord: { rootPianoKeyId: 7, formulaId: "dom7" },
      keyContext: cMaj,
      options: { system: "nashville" },
    },
    { chord: { rootPianoKeyId: 11, formulaId: "halfdim7" }, keyContext: cMaj },
    {
      chord: { rootPianoKeyId: 11, formulaId: "halfdim7" },
      keyContext: cMaj,
      options: { style: "ascii" },
    },
    { chord: { rootPianoKeyId: 6, formulaId: "halfdim7" }, keyContext: cMaj },
    { chord: { rootPianoKeyId: 6, formulaId: "dim7" }, keyContext: cMaj },
    { chord: { rootPianoKeyId: 6, formulaId: "dom7" }, keyContext: cMaj },
    {
      chord: { rootPianoKeyId: 6, formulaId: "dom7" },
      keyContext: cMaj,
      options: { system: "nashville" },
    },
    { chord: { rootPianoKeyId: 10, formulaId: "maj3" }, keyContext: cMaj },
    { chord: { rootPianoKeyId: 9, formulaId: "min3" }, keyContext: aMin },
    { chord: { rootPianoKeyId: 0, formulaId: "maj3" }, keyContext: aMin },
    { chord: { rootPianoKeyId: 4, formulaId: "dom7" }, keyContext: aMin },
    { chord: { rootPianoKeyId: 8, formulaId: "dim7" }, keyContext: aMin },
  ]

  for (const dc of degreeCases) {
    addOk(
      "Find",
      "formatChordDegree",
      {
        chord: dc.chord,
        keyContext: dc.keyContext,
        ...(dc.options ? { options: dc.options } : {}),
      },
      formatChordDegree(dc.chord, dc.keyContext, dc.options),
    )
  }

  // ==================== 6. scoreChroma & findChordWeighted (18 vectors) ====================
  const scoreCases: Array<{
    chroma: number[]
    config?: I_ChromaScoreConfig
  }> = [
    { chroma: [0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0] },
    { chroma: [1, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0], config: { topK: 3 } },
    {
      chroma: [1, 0, 0, 0, 1, 0, 0, 1, 0, 1, 0, 0],
      config: {
        bassChroma: [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0],
        preset: "skeleton18",
        topK: 3,
      },
    },
    {
      chroma: [1, 0, 0, 0, 1, 0, 0, 1, 0, 1, 0, 0],
      config: {
        bassChroma: [0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0],
        preset: "skeleton18",
        topK: 3,
      },
    },
    {
      chroma: [1, 0, 0, 0, 1, 0, 0, 1, 0, 0, 1, 0],
      config: { preset: "pop14", topK: 3 },
    },
    {
      chroma: [1, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 1],
      config: { preset: "triad", includePowerChord: false, topK: 3 },
    },
    {
      chroma: [1, 0.8, 0, 0, 1, 0, 0, 1, 0, 0, 1, 0],
      config: { preset: "all97", tags: ["dom", "altered"], topK: 3 },
    },
  ]

  for (const sc of scoreCases) {
    addOk(
      "Find",
      "scoreChroma",
      { chroma: sc.chroma, ...(sc.config ? { config: sc.config } : {}) },
      scoreChroma(sc.chroma, sc.config),
      1e-6,
    )
  }

  addErr("Find", "scoreChroma", { chroma: [1, 0, 1] }, "length 12")
  addErr(
    "Find",
    "scoreChroma",
    { chroma: [-1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0] },
    "non-negative",
  )
  addErr(
    "Find",
    "scoreChroma",
    {
      chroma: [1, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0],
      config: { topK: 0 },
    },
    "positive integer",
  )
  addErr(
    "Find",
    "scoreChroma",
    {
      chroma: [1, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0],
      config: { formulaIds: ["invalid_formula"] },
    },
    "Unknown chord formulaId",
  )

  const weightedCases: Array<{
    notes: I_WeightedMidiNote[]
    config?: I_ChromaScoreConfig
  }> = [
    { notes: [] },
    {
      notes: [{ midi: 60 }, { midi: 67 }],
      config: { topK: 3 },
    },
    {
      notes: [
        { midi: 60, weight: 1.0 },
        { midi: 64, weight: 1.0 },
        { midi: 67, weight: 1.0 },
        { midi: 62, weight: 0.1 },
        { midi: 65, weight: 0.1 },
        { midi: 69, weight: 0.1 },
        { midi: 71, weight: 0.1 },
        { midi: 61, weight: 0.05 },
      ],
      config: { topK: 3 },
    },
    {
      notes: [
        { midi: 45, weight: 1.5 },
        { midi: 60, weight: 1.0 },
        { midi: 64, weight: 1.0 },
        { midi: 67, weight: 1.0 },
      ],
      config: { topK: 3 },
    },
    {
      notes: [
        { midi: 48, weight: 1.5 },
        { midi: 60, weight: 1.0 },
        { midi: 64, weight: 1.0 },
        { midi: 67, weight: 1.0 },
        { midi: 69, weight: 1.0 },
      ],
      config: { topK: 3 },
    },
  ]

  for (const wc of weightedCases) {
    addOk(
      "Find",
      "findChordWeighted",
      { notes: wc.notes, ...(wc.config ? { config: wc.config } : {}) },
      findChordWeighted(wc.notes, wc.config),
      1e-6,
    )
  }

  addErr(
    "Find",
    "findChordWeighted",
    { notes: [{ midi: 60, weight: -1 }] },
    "positive",
  )
  addErr(
    "Find",
    "findChordWeighted",
    { notes: [{ midi: 60.25, weight: 1 }] },
    "integer",
  )

  const outPath = resolve(OUT_DIR, "api-v60-vectors.json")
  writeFileSync(outPath, JSON.stringify(vectors, null, 2) + "\n", "utf-8")
  return vectors.length
}

const isMain = process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)
if (isMain) {
  const goldenCount = generateGoldenVectors()
  const v60Count = generateApiV60Vectors()
  console.log(`✓ golden-vectors.json: ${goldenCount} 条`)
  console.log(`✓ api-v60-vectors.json: ${v60Count} 条`)
}
