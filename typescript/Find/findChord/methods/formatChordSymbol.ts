import { defaultTo, isArray } from "es-toolkit/compat"
import {
  isBoolean,
  isNil,
  isNotNil,
  isNumber,
  isString,
} from "es-toolkit/predicate"
import { Chord } from "@chord"
import { cls_getScoreSymbol } from "@chord/cls/classFn/cls_getScoreSymbol"
import type { I_ParsedChordSymbol } from "@chord/methods/parseChordSymbol"
import {
  EMPTY_TRANSFORM_PANEL,
  type I_TransformPanel,
} from "@chord/static/types"
import {
  CHORD_FORMULA_META_MAP,
  matchChordFormulaBySkeleton,
} from "@chord-formula/static/chord-formula-data"
import {
  CHORD_DEGREES,
  isSkeletonId,
  type T_SkeletonId,
} from "@chord-formula/static/deriveSkeleton"
import type { I_ChordFormulaMeta } from "@chord-formula/static/types"
import FIFTH_META from "@circle-of-fifths/static/FIFTH_META"
import { ChordError } from "@common/processError/errorTypes"
import { SCALE_MODE_META_MAP } from "@scale-mode/static/scale-mode-data"
import { getBassPianoKeyId } from "./bassUtils"
import { renderTransform, type I_HashTransform } from "./restoreChord"

export type T_AccidentalPreference =
  | "sharp"
  | "flat"
  | "mixed"
  | "pianoKeySymbol"
export type T_ChordSymbolStyle = "score" | "ascii"
export type T_ChordQualityStyle = "standard" | "short" | "jazz"

export interface I_KeyContext {
  /** 主音键位 0–11 */
  tonicPianoKeyId: number
  /** 调式家族（决定调号方向与大小调级数表） */
  mode: "major" | "minor"
  /** 可选调号值（-7..+7）；缺省时由 (tonicPianoKeyId, mode) 查实用调号推导 */
  staveAlters?: number
}

export interface I_FormatChordInput {
  rootPianoKeyId: number
  /** 支持直接传 18 骨架 id（配 decorations / transform），power5/special-set 时可为 null */
  skeletonId?: T_SkeletonId | null
  decorations?: I_TransformPanel
  formulaId?: string | null
  /** false = special-set 条目 */
  isChordFormula?: boolean
  cnName?: string
  transform?: I_HashTransform
  /** 显式低音键位 0–11（优先于 midiPitchList） */
  bassPianoKeyId?: number | null
  /** 可选 MIDI 列表，当 bassPianoKeyId 未提供时用 getBassPianoKeyId 计算 */
  midiPitchList?: number[]
}

/**
 * 全链路零胶水直通输入类型（spec/06 §9.1）：
 * 兼容 Chord 实例、I_FormatChordInput（含 I_ChordFindResult / I_HashResult /
 * I_NotesInChordResult / I_ChromaChordCandidate / I_SimplifiedChord）与 I_ParsedChordSymbol。
 */
export type T_ChordDisplayTarget =
  | Chord
  | I_FormatChordInput
  | I_ParsedChordSymbol

export interface I_FormatChordOptions {
  /** 黑键拼写偏好（当 keyContext 未提供或未命中调内拼写时使用，默认 "mixed"） */
  prefer?: T_AccidentalPreference
  /** 调性上下文：优先使用该调实用调号方向与调内拼写 */
  keyContext?: I_KeyContext
  /** "score" 使用 ♯/♭/°/ø；"ascii" 使用 #/b/dim/m7b5（默认 "score"） */
  style?: T_ChordSymbolStyle
  /** 大七家族质量风格："standard"→maj7/maj9（默认），"short"→M7/M9，"jazz"→Δ7/Δ9 */
  qualityStyle?: T_ChordQualityStyle
  /** 是否输出 transform 括号后缀（默认 true） */
  includeTransform?: boolean
  /** 当 bassPianoKeyId !== rootPianoKeyId 时是否拼 /低音（默认 true） */
  includeBass?: boolean
}

const LETTERS = ["C", "D", "E", "F", "G", "A", "B"] as const
const STEP_SEMITONES: Record<string, number> = {
  C: 0,
  D: 2,
  E: 4,
  F: 5,
  G: 7,
  A: 9,
  B: 11,
}

const FIXED_SPELLING_TABLES: Record<
  T_AccidentalPreference,
  readonly string[]
> = {
  mixed: ["C", "C♯", "D", "E♭", "E", "F", "F♯", "G", "A♭", "A", "B♭", "B"],
  sharp: ["C", "C♯", "D", "D♯", "E", "F", "F♯", "G", "G♯", "A", "A♯", "B"],
  flat: ["C", "D♭", "D", "E♭", "E", "F", "G♭", "G", "A♭", "A", "B♭", "B"],
  pianoKeySymbol: [
    "C",
    "P",
    "D",
    "Q",
    "E",
    "F",
    "X",
    "G",
    "Y",
    "A",
    "Z",
    "B",
  ],
}

export interface I_ResolvedChordTarget {
  kind: "chord" | "power5" | "special_set" | "no_chord" | "unknown"
  rootPianoKeyId: number
  bassPianoKeyId: number | null
  skeletonId: T_SkeletonId | null
  decorations: I_TransformPanel
  matchedMeta: I_ChordFormulaMeta | null
  formulaId: string
  rawQualitySymbol: string
  cnName: string
  transform: I_HashTransform
}

export const assertValidPianoKeyId = (pk: number, label: string): void => {
  if (!isNumber(pk) || !Number.isInteger(pk) || pk < 0 || pk > 11) {
    throw new RangeError(`${label} must be an integer between 0 and 11.`)
  }
}

export const validateKeyContext = (keyContext: I_KeyContext): void => {
  assertValidPianoKeyId(
    keyContext.tonicPianoKeyId,
    "keyContext.tonicPianoKeyId",
  )
  if (keyContext.mode !== "major" && keyContext.mode !== "minor") {
    throw new ChordError(
      `Invalid keyContext.mode: "${String(keyContext.mode)}".`,
    )
  }
  if (isNotNil(keyContext.staveAlters)) {
    if (
      !isNumber(keyContext.staveAlters) ||
      !Number.isInteger(keyContext.staveAlters) ||
      Math.abs(keyContext.staveAlters) > 7
    ) {
      throw new RangeError(
        "keyContext.staveAlters must be an integer between -7 and 7.",
      )
    }
  }
}

const formatStepAlter = (step: string, alter: number): string => {
  if (alter === 0) return step
  if (alter > 0) return `${step}${"♯".repeat(alter)}`
  return `${step}${"♭".repeat(Math.abs(alter))}`
}

const toAsciiStyle = (text: string): string =>
  text
    .replace(/°7/g, "dim7")
    .replace(/°/g, "dim")
    .replace(/ø/g, "m7b5")
    .replace(/♯/g, "#")
    .replace(/♭/g, "b")

/**
 * 将大七家族前导 maj7/maj9/maj11/maj13 按 qualityStyle 映射
 */
export const applyQualityStyleToMajorPrefix = (
  quality: string,
  qualityStyle: T_ChordQualityStyle,
  style: T_ChordSymbolStyle,
): string => {
  const effectiveQuality =
    qualityStyle === "jazz" && style === "ascii" ? "short" : qualityStyle
  if (effectiveQuality === "standard") return quality
  const prefix = effectiveQuality === "jazz" ? "Δ" : "M"
  return quality.replace(/^maj(?=(?:7|9|11|13))/, prefix)
}

interface I_ResolvedKeySignature {
  staveAlters: number
  tonicStep: string | null
  tonicAlter: number | null
}

const prefersFlatOnEnharmonicTie = (
  tonicPianoKeyId: number,
  prefer: T_AccidentalPreference,
): boolean => {
  if (prefer === "flat") return true
  if (prefer === "sharp") return false
  return FIXED_SPELLING_TABLES.mixed[tonicPianoKeyId].includes("♭")
}

const resolvePracticalKeySignature = (
  keyContext: I_KeyContext,
  prefer: T_AccidentalPreference,
): I_ResolvedKeySignature => {
  const candidates = FIFTH_META.filter(entry => {
    if (entry.mode !== keyContext.mode) return false
    if (entry.circleID < 0 || entry.circleID > 12) return false
    if (Math.abs(entry.rawStaveAlters) > 7) return false
    const pk =
      (((STEP_SEMITONES[entry.rawNoteStep] + entry.rawNoteAlter) % 12) + 12) %
      12
    return pk === keyContext.tonicPianoKeyId
  })

  if (isNotNil(keyContext.staveAlters)) {
    const exact = candidates.find(
      c => c.rawStaveAlters === keyContext.staveAlters,
    )
    if (isNotNil(exact)) {
      return {
        staveAlters: exact.rawStaveAlters,
        tonicStep: exact.rawNoteStep,
        tonicAlter: exact.rawNoteAlter,
      }
    }
  }

  if (candidates.length === 0) {
    return {
      staveAlters: defaultTo(keyContext.staveAlters, 0),
      tonicStep: null,
      tonicAlter: null,
    }
  }

  const preferFlat = prefersFlatOnEnharmonicTie(
    keyContext.tonicPianoKeyId,
    prefer,
  )
  const sorted = [...candidates].sort((a, b) => {
    const absDiff = Math.abs(a.rawStaveAlters) - Math.abs(b.rawStaveAlters)
    if (absDiff !== 0) return absDiff
    if (preferFlat) return a.rawStaveAlters - b.rawStaveAlters
    return b.rawStaveAlters - a.rawStaveAlters
  })
  const best = sorted[0]
  return {
    staveAlters: isNotNil(keyContext.staveAlters)
      ? keyContext.staveAlters
      : best.rawStaveAlters,
    tonicStep: best.rawNoteStep,
    tonicAlter: best.rawNoteAlter,
  }
}

export const spellPianoKeyId = (
  pianoKeyId: number,
  prefer: T_AccidentalPreference,
  style: T_ChordSymbolStyle,
  keyContext?: I_KeyContext,
): string => {
  let rawSpelling: string | null = null

  if (isNotNil(keyContext)) {
    const resolvedKey = resolvePracticalKeySignature(keyContext, prefer)
    const scaleModeId =
      keyContext.mode === "major" ? "NATURAL_MAJOR" : "NATURAL_MINOR"
    const modeMeta = SCALE_MODE_META_MAP[scaleModeId]
    if (isNotNil(resolvedKey.tonicStep) && isNotNil(resolvedKey.tonicAlter)) {
      // 直接从第一层半音模板 + 第三层七进制公式推导调内音名（零大表、零循环依赖）
      const tonicIdx = LETTERS.indexOf(
        resolvedKey.tonicStep as (typeof LETTERS)[number],
      )
      for (let d = 1; d <= 7; d++) {
        const semi = modeMeta.degreeSemitones[d - 1]
        if (isNil(semi)) continue
        if ((keyContext.tonicPianoKeyId + semi) % 12 === pianoKeyId) {
          const step = LETTERS[(tonicIdx + d - 1) % 7]
          const naturalDist =
            (STEP_SEMITONES[step] - STEP_SEMITONES[resolvedKey.tonicStep] + 12) %
            12
          const alter = resolvedKey.tonicAlter + semi - naturalDist
          rawSpelling = formatStepAlter(step, alter)
          break
        }
      }
    }

    if (isNil(rawSpelling)) {
      if (resolvedKey.staveAlters > 0) {
        rawSpelling = FIXED_SPELLING_TABLES.sharp[pianoKeyId]
      } else if (resolvedKey.staveAlters < 0) {
        rawSpelling = FIXED_SPELLING_TABLES.flat[pianoKeyId]
      } else {
        rawSpelling = FIXED_SPELLING_TABLES[prefer][pianoKeyId]
      }
    }
  } else {
    rawSpelling = FIXED_SPELLING_TABLES[prefer][pianoKeyId]
  }

  return style === "ascii" ? toAsciiStyle(rawSpelling) : rawSpelling
}

const cloneDecorationsFromMeta = (
  meta: I_ChordFormulaMeta,
): I_TransformPanel => {
  const panel: I_TransformPanel = { ...EMPTY_TRANSFORM_PANEL }
  const dec = defaultTo(meta.decorations, {})
  for (const deg of CHORD_DEGREES) {
    const val = dec[`${deg}`]
    if (isNotNil(val)) {
      panel[deg] = val
    }
  }
  return panel
}

const isParsedChordSymbol = (
  input: T_ChordDisplayTarget,
): input is I_ParsedChordSymbol =>
  !(input instanceof Chord) &&
  "kind" in input &&
  "dialect" in input &&
  "raw" in input

/**
 * 统一消解 T_ChordDisplayTarget 为内部规范结构，供 formatChordSymbol / simplifyChord / formatChordDegree 共用
 */
export const resolveChordFormattingTarget = (
  input: T_ChordDisplayTarget,
): I_ResolvedChordTarget => {
  if (input instanceof Chord) {
    const matchedMeta = matchChordFormulaBySkeleton(
      input.skeletonId,
      input.decorations,
    )
    return {
      kind: "chord",
      rootPianoKeyId: input.rootPianoKeyId,
      bassPianoKeyId: null,
      skeletonId: input.skeletonId,
      decorations: input.decorations,
      matchedMeta,
      formulaId: isNotNil(matchedMeta)
        ? matchedMeta.chordFormulaId
        : input.skeletonId,
      rawQualitySymbol: input.scoreSymbol,
      cnName: input.cnName,
      transform: {},
    }
  }

  if (isParsedChordSymbol(input)) {
    if (input.kind === "no_chord" || input.kind === "unknown") {
      return {
        kind: input.kind,
        rootPianoKeyId: 0,
        bassPianoKeyId: null,
        skeletonId: null,
        decorations: { ...EMPTY_TRANSFORM_PANEL },
        matchedMeta: null,
        formulaId: "",
        rawQualitySymbol: "",
        cnName: "",
        transform: {},
      }
    }
    if (input.kind === "power") {
      const rootPk = input.rootPianoKeyId as number
      assertValidPianoKeyId(rootPk, "rootPianoKeyId")
      if (isNotNil(input.bassPianoKeyId)) {
        assertValidPianoKeyId(input.bassPianoKeyId, "bassPianoKeyId")
      }
      return {
        kind: "power5",
        rootPianoKeyId: rootPk,
        bassPianoKeyId: input.bassPianoKeyId,
        skeletonId: null,
        decorations: { ...EMPTY_TRANSFORM_PANEL },
        matchedMeta: null,
        formulaId: "power5",
        rawQualitySymbol: "5",
        cnName: "五度和弦",
        transform: {},
      }
    }
    // kind === "chord"
    const rootPk = input.rootPianoKeyId as number
    assertValidPianoKeyId(rootPk, "rootPianoKeyId")
    if (isNotNil(input.bassPianoKeyId)) {
      assertValidPianoKeyId(input.bassPianoKeyId, "bassPianoKeyId")
    }
    const skel = input.skeletonId
    if (isNil(skel) || !isSkeletonId(skel)) {
      throw new ChordError(`Invalid skeletonId: "${String(skel)}".`)
    }
    const decorations: I_TransformPanel = {
      ...EMPTY_TRANSFORM_PANEL,
      ...defaultTo(input.decorations, {}),
    }
    const matchedMeta = matchChordFormulaBySkeleton(skel, decorations)
    const baseDisplay = CHORD_FORMULA_META_MAP[skel].scoreDisplay
    const rawQualitySymbol = isNotNil(matchedMeta)
      ? matchedMeta.scoreDisplay
      : cls_getScoreSymbol(baseDisplay, decorations)
    return {
      kind: "chord",
      rootPianoKeyId: rootPk,
      bassPianoKeyId: input.bassPianoKeyId,
      skeletonId: skel,
      decorations,
      matchedMeta,
      formulaId: isNotNil(matchedMeta) ? matchedMeta.chordFormulaId : skel,
      rawQualitySymbol,
      cnName: isNotNil(matchedMeta)
        ? matchedMeta.cnName
        : `${CHORD_FORMULA_META_MAP[skel].cnName}${cls_getScoreSymbol("", decorations)}`,
      transform: {},
    }
  }

  assertValidPianoKeyId(input.rootPianoKeyId, "rootPianoKeyId")

  let resolvedBass: number | null = null
  if (isNotNil(input.bassPianoKeyId)) {
    assertValidPianoKeyId(input.bassPianoKeyId, "bassPianoKeyId")
    resolvedBass = input.bassPianoKeyId
  } else if (isArray(input.midiPitchList) && input.midiPitchList.length > 0) {
    resolvedBass = getBassPianoKeyId(input.midiPitchList)
  }

  const transform: I_HashTransform = defaultTo(input.transform, {})

  if (isBoolean(input.isChordFormula) && !input.isChordFormula) {
    const fid = defaultTo(input.formulaId, "")
    return {
      kind: "special_set",
      rootPianoKeyId: input.rootPianoKeyId,
      bassPianoKeyId: resolvedBass,
      skeletonId: null,
      decorations: { ...EMPTY_TRANSFORM_PANEL },
      matchedMeta: null,
      formulaId: isString(fid) ? fid : "",
      rawQualitySymbol: "",
      cnName: defaultTo(input.cnName, isString(fid) ? fid : ""),
      transform,
    }
  }

  if (input.formulaId === "power5") {
    return {
      kind: "power5",
      rootPianoKeyId: input.rootPianoKeyId,
      bassPianoKeyId: resolvedBass,
      skeletonId: null,
      decorations: { ...EMPTY_TRANSFORM_PANEL },
      matchedMeta: null,
      formulaId: "power5",
      rawQualitySymbol: "5",
      cnName: defaultTo(input.cnName, "五度和弦"),
      transform,
    }
  }

  // 当入参同时携带 skeletonId 与 formulaId 且未传 decorations（如 I_ChromaChordCandidate /
  // I_NotesInChordResult / I_SimplifiedChord），优先走 formulaId 以保留完整装饰性质
  if (
    isNotNil(input.skeletonId) &&
    (isNotNil(input.decorations) || isNil(input.formulaId) || input.formulaId === "")
  ) {
    if (!isSkeletonId(input.skeletonId)) {
      throw new ChordError(`Invalid skeletonId: "${String(input.skeletonId)}".`)
    }
    const decorations: I_TransformPanel = {
      ...EMPTY_TRANSFORM_PANEL,
      ...defaultTo(input.decorations, {}),
    }
    const matchedMeta = matchChordFormulaBySkeleton(
      input.skeletonId,
      decorations,
    )
    const baseDisplay = CHORD_FORMULA_META_MAP[input.skeletonId].scoreDisplay
    const rawQualitySymbol = isNotNil(matchedMeta)
      ? matchedMeta.scoreDisplay
      : cls_getScoreSymbol(baseDisplay, decorations)
    return {
      kind: "chord",
      rootPianoKeyId: input.rootPianoKeyId,
      bassPianoKeyId: resolvedBass,
      skeletonId: input.skeletonId,
      decorations,
      matchedMeta,
      formulaId: isNotNil(matchedMeta)
        ? matchedMeta.chordFormulaId
        : input.skeletonId,
      rawQualitySymbol,
      cnName: isNotNil(matchedMeta)
        ? matchedMeta.cnName
        : `${CHORD_FORMULA_META_MAP[input.skeletonId].cnName}${cls_getScoreSymbol("", decorations)}`,
      transform,
    }
  }

  const formulaId = defaultTo(input.formulaId, "maj3")
  if (!isString(formulaId) || isNil(CHORD_FORMULA_META_MAP[formulaId])) {
    throw new ChordError(`Unknown chord formulaId: "${String(formulaId)}".`)
  }
  const meta = CHORD_FORMULA_META_MAP[formulaId]
  return {
    kind: "chord",
    rootPianoKeyId: input.rootPianoKeyId,
    bassPianoKeyId: resolvedBass,
    skeletonId: meta.skeletonId,
    decorations: cloneDecorationsFromMeta(meta),
    matchedMeta: meta,
    formulaId: meta.chordFormulaId,
    rawQualitySymbol: meta.scoreDisplay,
    cnName: meta.cnName,
    transform,
  }
}

/**
 * 调号与拼写偏好驱动的标准和弦记谱格式化（spec/06 §9.1，支持全链路零胶水直通）
 */
export const formatChordSymbol = (
  input: T_ChordDisplayTarget,
  options?: I_FormatChordOptions,
): string => {
  const prefer: T_AccidentalPreference = defaultTo(options?.prefer, "mixed")
  const style: T_ChordSymbolStyle = defaultTo(options?.style, "score")
  const qualityStyle: T_ChordQualityStyle = defaultTo(
    options?.qualityStyle,
    "standard",
  )
  const includeTransform: boolean = defaultTo(options?.includeTransform, true)
  const includeBass: boolean = defaultTo(options?.includeBass, true)
  const keyContext = options?.keyContext

  if (isNotNil(keyContext)) {
    validateKeyContext(keyContext)
  }

  const target = resolveChordFormattingTarget(input)
  if (target.kind === "no_chord") return "N.C."
  if (target.kind === "unknown") return "X"

  const rootStr = spellPianoKeyId(
    target.rootPianoKeyId,
    prefer,
    style,
    keyContext,
  )

  let body: string
  if (target.kind === "special_set") {
    body = `${rootStr}·${target.cnName}`
  } else if (target.kind === "power5") {
    body = `${rootStr}5`
  } else {
    let quality = applyQualityStyleToMajorPrefix(
      target.rawQualitySymbol,
      qualityStyle,
      style,
    )
    if (style === "ascii") {
      quality = toAsciiStyle(quality)
    }
    body = `${rootStr}${quality}`
  }

  if (includeTransform && target.kind !== "special_set") {
    const tStr = renderTransform(target.transform)
    if (tStr.length > 0) {
      const formattedTransform = style === "ascii" ? toAsciiStyle(tStr) : tStr
      body = `${body}(${formattedTransform})`
    }
  }

  if (
    includeBass &&
    isNotNil(target.bassPianoKeyId) &&
    target.bassPianoKeyId !== target.rootPianoKeyId
  ) {
    const bassStr = spellPianoKeyId(
      target.bassPianoKeyId,
      prefer,
      style,
      keyContext,
    )
    body = `${body}/${bassStr}`
  }

  return body
}

export default formatChordSymbol
