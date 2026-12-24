import { isNil, isNotNil, isString } from "es-toolkit/predicate"
import { defaultTo, uniq } from "es-toolkit/compat"
import { ChordError } from "@common/processError/errorTypes"
import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"
import { Interval } from "@interval/cls/IntervalClass"
import { getNote } from "@factory/getNote"
import {
  CHORD_DEGREES,
  decomposeIntervalPanel,
  type T_ChordIntervalNum,
  type T_SkeletonId,
} from "@chord-formula/static/deriveSkeleton"
import {
  CHORD_FORMULA_META_MAP,
  matchChordFormulaBySkeleton,
} from "@chord-formula/static/chord-formula-data"
import {
  EMPTY_INTERVAL_PANEL,
  EMPTY_TRANSFORM_PANEL,
  type I_ChordIntervalPanel,
  type I_TransformPanel,
} from "../static/types"
import { DEFAULT_CHORD_DEGREE_INTERVAL } from "../cls/classFn/cls_setChordDegree"

export type T_ParsedChordKind = "chord" | "power" | "no_chord" | "unknown"

export type T_ParsedHashTransform = Partial<
  Record<"add" | "omit" | "sharp" | "flat", number | number[]>
>

export interface I_ParsedChordSymbol {
  raw: string
  kind: T_ParsedChordKind
  rootStep: string | null
  rootAlter: number | null
  rootPianoKeyId: number | null
  bassStep: string | null
  bassAlter: number | null
  bassPianoKeyId: number | null
  skeletonId: T_SkeletonId | null
  decorations: I_TransformPanel
  formulaId: string | null
  transforms: T_ParsedHashTransform
  intervalPanel: I_ChordIntervalPanel
  pianoKeyIds: number[]
  dialect: "harte" | "pop" | "sentinel"
}

const VALID_DEGREE_SET = new Set<number>(CHORD_DEGREES)

const NATURAL_DEGREE_SEMITONES: Record<number, number> = {
  1: 0,
  2: 2,
  3: 4,
  4: 5,
  5: 7,
  6: 9,
  7: 11,
  8: 0,
  9: 2,
  10: 4,
  11: 5,
  12: 7,
  13: 9,
}

const HARTE_SHORTHANDS: Record<
  string,
  Partial<Record<T_ChordIntervalNum, T_IntervalType>>
> = {
  maj: { 3: "maj", 5: "p" },
  min: { 3: "min", 5: "p" },
  dim: { 3: "min", 5: "dim" },
  aug: { 3: "maj", 5: "aug" },
  sus2: { 2: "maj", 5: "p" },
  sus4: { 4: "p", 5: "p" },
  sus: { 4: "p", 5: "p" },
  maj6: { 3: "maj", 5: "p", 6: "maj" },
  min6: { 3: "min", 5: "p", 6: "maj" },
  "7": { 3: "maj", 5: "p", 7: "min" },
  maj7: { 3: "maj", 5: "p", 7: "maj" },
  min7: { 3: "min", 5: "p", 7: "min" },
  dim7: { 3: "min", 5: "dim", 7: "dim" },
  hdim7: { 3: "min", 5: "dim", 7: "min" },
  halfdim7: { 3: "min", 5: "dim", 7: "min" },
  minmaj7: { 3: "min", 5: "p", 7: "maj" },
  aug7: { 3: "maj", 5: "aug", 7: "min" },
  "9": { 3: "maj", 5: "p", 7: "min", 9: "maj" },
  maj9: { 3: "maj", 5: "p", 7: "maj", 9: "maj" },
  min9: { 3: "min", 5: "p", 7: "min", 9: "maj" },
  minmaj9: { 3: "min", 5: "p", 7: "maj", 9: "maj" },
  "11": { 3: "maj", 5: "p", 7: "min", 9: "maj", 11: "p" },
  maj11: { 3: "maj", 5: "p", 7: "maj", 9: "maj", 11: "p" },
  min11: { 3: "min", 5: "p", 7: "min", 9: "maj", 11: "p" },
  minmaj11: { 3: "min", 5: "p", 7: "maj", 9: "maj", 11: "p" },
  "13": { 3: "maj", 5: "p", 7: "min", 9: "maj", 11: "p", 13: "maj" },
  maj13: { 3: "maj", 5: "p", 7: "maj", 9: "maj", 11: "p", 13: "maj" },
  min13: { 3: "min", 5: "p", 7: "min", 9: "maj", 11: "p", 13: "maj" },
  minmaj13: { 3: "min", 5: "p", 7: "maj", 9: "maj", 11: "p", 13: "maj" },
}

const mapDegreeAlterToInterval = (
  degree: T_ChordIntervalNum,
  alterDelta: number,
): T_IntervalType => {
  const std = DEFAULT_CHORD_DEGREE_INTERVAL[degree]
  if (alterDelta === 0) return std
  if (std === "maj") {
    if (alterDelta === 1) return "aug"
    if (alterDelta === 2) return "aug+"
    if (alterDelta === -1) return "min"
    if (alterDelta === -2) return "dim"
  } else {
    if (alterDelta === 1) return "aug"
    if (alterDelta === 2) return "aug+"
    if (alterDelta === -1) return "dim"
    if (alterDelta === -2) return "dim-"
  }
  throw new ChordError(
    `Unsupported interval alteration (${alterDelta}) on degree ${degree}.`,
  )
}

interface I_NotePrefixParse {
  step: string
  alter: number
  pianoKeyId: number
  consumed: number
}

/**
 * 解析音名前缀（根音或低音）：必须大写 A-G 开头，同向变音累计 |alter| <= 2
 */
const parseNotePrefix = (
  str: string,
  requireFullConsume: boolean,
): I_NotePrefixParse => {
  if (str.length === 0 || str[0] < "A" || str[0] > "G") {
    throw new ChordError(`Invalid note step in chord symbol: "${str}".`)
  }
  const step = str[0]
  let idx = 1
  let alter = 0
  let dir: 1 | -1 | 0 = 0

  while (idx < str.length) {
    const ch = str[idx]
    if (ch === "𝄪" || ch === "x") {
      if (dir === -1 || alter + 2 > 2) {
        if (!requireFullConsume && dir !== -1 && alter === 2) break
        throw new ChordError(`Note accidental exceeds |alter| <= 2 in "${str}".`)
      }
      dir = 1
      alter += 2
      idx++
    } else if (ch === "𝄫") {
      if (dir === 1 || alter - 2 < -2) {
        if (!requireFullConsume && dir !== 1 && alter === -2) break
        throw new ChordError(`Note accidental exceeds |alter| <= 2 in "${str}".`)
      }
      dir = -1
      alter -= 2
      idx++
    } else if (ch === "#" || ch === "♯") {
      if (dir === -1) break
      if (alter === 2) {
        // 若后接修饰词度数 (如 C###5 = C## + #5)，保留第 3 个 # 给修饰词；否则越界报错
        const after = str.slice(idx + 1)
        if (!requireFullConsume && /^(5|9|11|13)\b/.test(after)) break
        throw new ChordError(`Note accidental exceeds |alter| <= 2 in "${str}".`)
      }
      dir = 1
      alter += 1
      idx++
    } else if (ch === "b" || ch === "♭") {
      if (dir === 1) break
      if (alter === -2) {
        const after = str.slice(idx + 1)
        if (!requireFullConsume && /^(5|9|11|13)\b/.test(after)) break
        throw new ChordError(`Note accidental exceeds |alter| <= 2 in "${str}".`)
      }
      dir = -1
      alter -= 1
      idx++
    } else {
      break
    }
  }

  if (requireFullConsume && idx !== str.length) {
    throw new ChordError(`Invalid slash bass note: "${str}".`)
  }

  const note = getNote(step, alter)
  return {
    step,
    alter,
    pianoKeyId: note.pianoKeyId,
    consumed: idx,
  }
}

/**
 * 切分低音斜杠（保护 6/9 与 m/maj、m/M、min/maj 等内部斜杠）
 */
const splitDescriptorAndBass = (
  rest: string,
  isHarte: boolean,
): { descriptor: string; bassRaw: string | null } => {
  const slashIndices: number[] = []
  for (let i = 0; i < rest.length; i++) {
    if (rest[i] !== "/") continue
    if (!isHarte) {
      const prevChar = i > 0 ? rest[i - 1] : ""
      const after = rest.slice(i + 1)
      if (prevChar === "6" && after.startsWith("9")) continue
      const before = rest.slice(0, i)
      if (
        /^(m|min|-)$/i.test(before) &&
        /^(maj|ma|M|Δ|∆|\^)/.test(after)
      ) {
        continue
      }
    }
    slashIndices.push(i)
  }

  if (slashIndices.length > 1) {
    throw new ChordError(`Multiple slash bass delimiters in "${rest}".`)
  }
  if (slashIndices.length === 0) {
    return { descriptor: rest, bassRaw: null }
  }

  const splitAt = slashIndices[0]
  const descriptor = rest.slice(0, splitAt)
  const bassRaw = rest.slice(splitAt + 1)
  if (bassRaw.length === 0) {
    throw new ChordError("Trailing '/' with empty bass note.")
  }
  return { descriptor, bassRaw }
}

const checkParentheses = (s: string): void => {
  let depth = 0
  for (let i = 0; i < s.length; i++) {
    if (s[i] === "(") {
      if (s[i + 1] === ")") {
        throw new ChordError(`Empty parentheses "()" in chord descriptor "${s}".`)
      }
      depth++
    } else if (s[i] === ")") {
      depth--
      if (depth < 0) {
        throw new ChordError(`Unmatched ")" in chord descriptor "${s}".`)
      }
    }
  }
  if (depth !== 0) {
    throw new ChordError(`Unclosed "(" in chord descriptor "${s}".`)
  }
}

const computePianoKeyIds = (
  rootPianoKeyId: number,
  panel: I_ChordIntervalPanel,
): number[] => {
  const ids: number[] = [rootPianoKeyId]
  for (const deg of CHORD_DEGREES) {
    const itv = panel[deg]
    if (isNotNil(itv)) {
      const interval = new Interval(itv, deg)
      ids.push((rootPianoKeyId + interval.semitoneGap) % 12)
    }
  }
  return uniq(ids)
}

const decorationsToHashTransform = (
  decorations: I_TransformPanel,
): T_ParsedHashTransform => {
  const omits: number[] = []
  const sharps: number[] = []
  const flats: number[] = []
  const adds: number[] = []

  for (const deg of CHORD_DEGREES) {
    const val = decorations[deg]
    if (!isString(val)) continue
    if (val === "omit") {
      omits.push(deg)
      continue
    }
    const std = DEFAULT_CHORD_DEGREE_INTERVAL[deg]
    if (val === std) {
      adds.push(deg)
    } else if (val === "aug" || val === "aug+") {
      sharps.push(deg)
    } else {
      flats.push(deg)
    }
  }

  const out: T_ParsedHashTransform = {}
  const pack = (arr: number[]): number | number[] =>
    arr.length === 1 ? arr[0] : arr
  if (omits.length > 0) out.omit = pack(omits)
  if (sharps.length > 0) out.sharp = pack(sharps)
  if (flats.length > 0) out.flat = pack(flats)
  if (adds.length > 0) out.add = pack(adds)
  return out
}

const isPurePowerPanel = (panel: I_ChordIntervalPanel): boolean => {
  if (panel[5] !== "p") return false
  for (const deg of CHORD_DEGREES) {
    if (deg !== 5 && isNotNil(panel[deg])) return false
  }
  return true
}

/**
 * 解析 Harte / MIREX 方言描述符：shorthand? (degList)?
 */
const parseHarteDescriptor = (
  descriptor: string,
): {
  kind: "chord" | "power"
  panel: I_ChordIntervalPanel
  fallbackSkeleton: T_SkeletonId
} => {
  checkParentheses(descriptor)
  const trimmed = descriptor.trim()
  const match = trimmed.match(/^([^(]*?)(?:\(([^)]+)\))?$/)
  if (isNil(match)) {
    throw new ChordError(`Invalid Harte chord descriptor: "${descriptor}".`)
  }
  const shorthand = match[1].trim()
  const degListStr = match[2]

  if (shorthand.length === 0 && isNil(degListStr)) {
    throw new ChordError("Empty Harte chord descriptor after ':'.")
  }

  const panel: I_ChordIntervalPanel = { ...EMPTY_INTERVAL_PANEL }
  let isUnisonOnly = false

  if (shorthand === "1") {
    isUnisonOnly = true
  } else if (shorthand === "5") {
    panel[5] = "p"
  } else if (shorthand.length > 0) {
    const base = HARTE_SHORTHANDS[shorthand]
    if (isNil(base)) {
      throw new ChordError(`Unknown Harte shorthand: "${shorthand}".`)
    }
    for (const deg of CHORD_DEGREES) {
      if (isNotNil(base[deg])) panel[deg] = base[deg]
    }
  }

  if (isString(degListStr)) {
    const seen = new Map<number, string>()
    const tokens = degListStr.split(",").map((t) => t.trim())
    for (const tok of tokens) {
      if (tok.length === 0) {
        throw new ChordError(`Empty degree item in Harte "(${degListStr})".`)
      }
      if (tok.startsWith("*")) {
        const omitMatch = tok.slice(1).match(/^[#b♯♭]*(\d+)$/)
        if (isNil(omitMatch)) {
          throw new ChordError(`Invalid Harte omit token: "${tok}".`)
        }
        const d = Number(omitMatch[1])
        if (d === 1) {
          throw new ChordError("Cannot omit root degree 1.")
        }
        if (!VALID_DEGREE_SET.has(d)) {
          throw new ChordError(`Invalid omit degree ${d} in "${tok}".`)
        }
        if (seen.has(d) && seen.get(d) !== "omit") {
          throw new ChordError(`Conflicting degree ${d} in "(${degListStr})".`)
        }
        seen.set(d, "omit")
        panel[d as T_ChordIntervalNum] = void 0
      } else {
        const degMatch = tok.match(/^([#♯b♭]{0,2})(\d+)$/)
        if (isNil(degMatch)) {
          throw new ChordError(`Invalid Harte degree token: "${tok}".`)
        }
        const [, accStr, dStr] = degMatch
        const d = Number(dStr)
        let delta = 0
        for (const ch of accStr) {
          delta += ch === "#" || ch === "♯" ? 1 : -1
        }
        if (d === 1) {
          if (delta !== 0) {
            throw new ChordError(`Root degree 1 cannot be altered: "${tok}".`)
          }
          continue
        }
        if (!VALID_DEGREE_SET.has(d)) {
          throw new ChordError(`Unsupported Harte degree: ${d}.`)
        }
        const deg = d as T_ChordIntervalNum
        const itv = mapDegreeAlterToInterval(deg, delta)
        if (seen.has(deg) && seen.get(deg) !== itv) {
          throw new ChordError(`Conflicting alterations on degree ${deg}.`)
        }
        seen.set(deg, itv)
        panel[deg] = itv
        isUnisonOnly = false
      }
    }
  }

  if (isUnisonOnly) {
    throw new ChordError("Single unison degree '1' is not a chord.")
  }

  if (isPurePowerPanel(panel)) {
    return { kind: "power", panel, fallbackSkeleton: "maj3" }
  }

  const hasAny = CHORD_DEGREES.some((d) => isNotNil(panel[d]))
  if (!hasAny) {
    throw new ChordError(`No intervals remain in Harte descriptor "${descriptor}".`)
  }

  const fallbackSkeleton: T_SkeletonId =
    shorthand === "min" || shorthand.startsWith("min") ? "min3" : "maj3"
  return { kind: "chord", panel, fallbackSkeleton }
}

interface I_BasePrefixRule {
  prefixes: string[]
  panel: Partial<Record<T_ChordIntervalNum, T_IntervalType>>
  fallbackSkeleton: T_SkeletonId
  guard?: (rest: string) => boolean
}

const notFollowedByLetters = (rest: string): boolean =>
  rest.length === 0 || !/^[A-Za-z]/.test(rest)

const POP_BASE_RULES: I_BasePrefixRule[] = [
  // 小大七家族
  {
    prefixes: [
      "minmaj13", "m/maj13", "mmaj13", "mM13", "mΔ13",
    ],
    panel: { 3: "min", 5: "p", 7: "maj", 9: "maj", 11: "p", 13: "maj" },
    fallbackSkeleton: "minmaj7",
  },
  {
    prefixes: [
      "minmaj11", "m/maj11", "mmaj11", "mM11", "mΔ11",
    ],
    panel: { 3: "min", 5: "p", 7: "maj", 9: "maj", 11: "p" },
    fallbackSkeleton: "minmaj7",
  },
  {
    prefixes: [
      "minmaj9", "m/maj9", "mmaj9", "mM9", "mΔ9",
    ],
    panel: { 3: "min", 5: "p", 7: "maj", 9: "maj" },
    fallbackSkeleton: "minmaj7",
  },
  {
    prefixes: [
      "minmaj7", "m/maj7", "m/ma7", "m/M7", "mmaj7", "mM7",
      "-maj7", "-M7", "-Δ7", "mΔ7", "mΔ",
      "min(maj7)", "m(maj7)", "m(M7)", "-(maj7)", "-(M7)",
    ],
    panel: { 3: "min", 5: "p", 7: "maj" },
    fallbackSkeleton: "minmaj7",
  },
  // 半减七与减七
  {
    prefixes: ["halfdim7", "hdim7", "ø7", "Ø7", "ø", "Ø"],
    panel: { 3: "min", 5: "dim", 7: "min" },
    fallbackSkeleton: "halfdim7",
  },
  {
    prefixes: ["dim7", "°7", "º7", "o7"],
    panel: { 3: "min", 5: "dim", 7: "dim" },
    fallbackSkeleton: "dim7",
  },
  // 增大七与增属七
  {
    prefixes: ["augmaj7", "+maj7", "+M7", "+Δ7", "+Δ"],
    panel: { 3: "maj", 5: "aug", 7: "maj" },
    fallbackSkeleton: "maj7",
  },
  {
    prefixes: ["aug7", "+7"],
    panel: { 3: "maj", 5: "aug", 7: "min" },
    fallbackSkeleton: "dom7",
  },
  // 大七/九/十一/十三系
  {
    prefixes: ["maj13", "Maj13", "Ma13", "M13", "Δ13", "^13"],
    panel: { 3: "maj", 5: "p", 7: "maj", 9: "maj", 11: "p", 13: "maj" },
    fallbackSkeleton: "maj7",
  },
  {
    prefixes: ["maj11", "Maj11", "Ma11", "M11", "Δ11", "^11"],
    panel: { 3: "maj", 5: "p", 7: "maj", 9: "maj", 11: "p" },
    fallbackSkeleton: "maj7",
  },
  {
    prefixes: ["maj9", "Maj9", "Ma9", "M9", "Δ9", "^9"],
    panel: { 3: "maj", 5: "p", 7: "maj", 9: "maj" },
    fallbackSkeleton: "maj7",
  },
  {
    prefixes: ["maj7", "Maj7", "Ma7", "M7", "Δ7", "^7", "Δ", "^"],
    panel: { 3: "maj", 5: "p", 7: "maj" },
    fallbackSkeleton: "maj7",
  },
  // 小七/九/十一/十三与小六系
  {
    prefixes: ["min13", "mi13", "m13", "-13"],
    panel: { 3: "min", 5: "p", 7: "min", 9: "maj", 11: "p", 13: "maj" },
    fallbackSkeleton: "min7",
  },
  {
    prefixes: ["min11", "mi11", "m11", "-11"],
    panel: { 3: "min", 5: "p", 7: "min", 9: "maj", 11: "p" },
    fallbackSkeleton: "min7",
  },
  {
    prefixes: ["min9", "mi9", "m9", "-9"],
    panel: { 3: "min", 5: "p", 7: "min", 9: "maj" },
    fallbackSkeleton: "min7",
  },
  {
    prefixes: ["min7", "mi7", "m7", "-7"],
    panel: { 3: "min", 5: "p", 7: "min" },
    fallbackSkeleton: "min7",
  },
  {
    prefixes: [
      "min6/9", "min69", "min6add9", "min3add6add9",
      "m6/9", "m69", "-6/9", "-69",
    ],
    panel: { 3: "min", 5: "p", 6: "maj", 9: "maj" },
    fallbackSkeleton: "min6",
  },
  {
    prefixes: ["min6", "min3add6", "m6", "-6"],
    panel: { 3: "min", 5: "p", 6: "maj" },
    fallbackSkeleton: "min6",
  },
  // 属七/九/十一/十三与大六系
  {
    prefixes: ["dom13", "13"],
    panel: { 3: "maj", 5: "p", 7: "min", 9: "maj", 11: "p", 13: "maj" },
    fallbackSkeleton: "dom7",
  },
  {
    prefixes: ["dom11", "11"],
    panel: { 3: "maj", 5: "p", 7: "min", 9: "maj", 11: "p" },
    fallbackSkeleton: "dom7",
  },
  {
    prefixes: ["dom9", "9"],
    panel: { 3: "maj", 5: "p", 7: "min", 9: "maj" },
    fallbackSkeleton: "dom7",
  },
  {
    prefixes: ["dom7", "7"],
    panel: { 3: "maj", 5: "p", 7: "min" },
    fallbackSkeleton: "dom7",
  },
  {
    prefixes: ["maj6/9", "maj69", "maj6add9", "maj3add6add9", "6/9", "69"],
    panel: { 3: "maj", 5: "p", 6: "maj", 9: "maj" },
    fallbackSkeleton: "maj6",
  },
  {
    prefixes: ["maj6", "maj3add6", "6"],
    panel: { 3: "maj", 5: "p", 6: "maj" },
    fallbackSkeleton: "maj6",
  },
  // 挂留与基础三和弦
  {
    prefixes: ["sus2"],
    panel: { 2: "maj", 5: "p" },
    fallbackSkeleton: "sus2",
  },
  {
    prefixes: ["sus4", "sus"],
    panel: { 4: "p", 5: "p" },
    fallbackSkeleton: "sus4",
    guard: (rest) => !rest.startsWith("2"),
  },
  {
    prefixes: ["dim3", "dim", "°", "º"],
    panel: { 3: "min", 5: "dim" },
    fallbackSkeleton: "dim3",
  },
  {
    prefixes: ["o"],
    panel: { 3: "min", 5: "dim" },
    fallbackSkeleton: "dim3",
    guard: (rest) => !rest.startsWith("mit"),
  },
  {
    prefixes: ["aug3", "aug", "+"],
    panel: { 3: "maj", 5: "aug" },
    fallbackSkeleton: "aug3",
  },
  {
    prefixes: ["maj3", "major", "Major", "Maj", "maj"],
    panel: { 3: "maj", 5: "p" },
    fallbackSkeleton: "maj3",
    guard: (rest) => !/^(7|9|11|13)/.test(rest),
  },
  {
    prefixes: ["Ma", "M"],
    panel: { 3: "maj", 5: "p" },
    fallbackSkeleton: "maj3",
    guard: (rest) => !/^(7|9|11|13|[a-z])/.test(rest),
  },
  {
    prefixes: ["min3", "minor", "Minor", "Min", "min", "mi"],
    panel: { 3: "min", 5: "p" },
    fallbackSkeleton: "min3",
    guard: (rest) => notFollowedByLetters(rest) || /^(add|omit|no|sus)/.test(rest),
  },
  {
    prefixes: ["m"],
    panel: { 3: "min", 5: "p" },
    fallbackSkeleton: "min3",
    guard: (rest) =>
      !rest.startsWith("aj") &&
      !rest.startsWith("in") &&
      (notFollowedByLetters(rest) || /^(add|omit|no|sus)/.test(rest)),
  },
  {
    prefixes: ["-"],
    panel: { 3: "min", 5: "p" },
    fallbackSkeleton: "min3",
    // "-5" / "-9" 在无三度前缀时: "-5" 表示降五度 (B-5)，而 "C-" / "C-(" / "C-add9" 为小三
    guard: (rest) => !/^(5|9|11|13)\b/.test(rest),
  },
]

const applySingleModifierToken = (
  token: string,
  panel: I_ChordIntervalPanel,
  modifiedDegrees: Map<number, string>,
  rawSymbol: string,
): void => {
  if (/^7?alt$/i.test(token)) {
    throw new ChordError(
      "Ambiguous altered chord 'alt': specify explicit alterations such as 7#5#9 or 7b5b9.",
    )
  }

  if (token === "sus2") {
    panel[3] = void 0
    panel[2] = "maj"
    return
  }
  if (token === "sus4" || token === "sus") {
    panel[3] = void 0
    panel[4] = "p"
    return
  }

  if (/^(maj7|Maj7|M7|Ma7|Δ7|Δ|\^7|\^)$/.test(token)) {
    if (modifiedDegrees.has(7) && modifiedDegrees.get(7) !== "maj") {
      throw new ChordError(`Conflicting 7th modifiers in "${rawSymbol}".`)
    }
    modifiedDegrees.set(7, "maj")
    panel[7] = "maj"
    return
  }

  const omitMatch = token.match(/^(?:omit|no)(\d+)$/i)
  if (isNotNil(omitMatch)) {
    const d = Number(omitMatch[1])
    if (d === 1) {
      throw new ChordError("Cannot omit root degree 1.")
    }
    if (!VALID_DEGREE_SET.has(d)) {
      throw new ChordError(`Cannot omit unsupported degree ${d} in "${rawSymbol}".`)
    }
    if (modifiedDegrees.has(d) && modifiedDegrees.get(d) !== "omit") {
      throw new ChordError(`Conflicting modifier and omit on degree ${d} in "${rawSymbol}".`)
    }
    modifiedDegrees.set(d, "omit")
    panel[d as T_ChordIntervalNum] = void 0
    return
  }

  const addMatch = token.match(/^add([#b+-]?)(\d+)$/i)
  if (isNotNil(addMatch)) {
    const [, acc, dStr] = addMatch
    const d = Number(dStr)
    if (!VALID_DEGREE_SET.has(d)) {
      throw new ChordError(`Invalid add degree ${d} in "${rawSymbol}".`)
    }
    const deg = d as T_ChordIntervalNum
    const delta = acc === "#" || acc === "+" ? 1 : acc === "b" || acc === "-" ? -1 : 0
    const itv = mapDegreeAlterToInterval(deg, delta)
    if (deg === 3 && isNotNil(panel[3]) && panel[3] !== itv) {
      throw new ChordError(`Conflicting third quality in "${rawSymbol}".`)
    }
    if (modifiedDegrees.has(deg) && modifiedDegrees.get(deg) !== itv) {
      throw new ChordError(`Conflicting modifiers on degree ${deg} in "${rawSymbol}".`)
    }
    modifiedDegrees.set(deg, itv)
    panel[deg] = itv
    return
  }

  // 后置增号简写: "+" 单独作修饰词时等价 "#5"（如 C7+）
  if (token === "+") {
    if (modifiedDegrees.has(5) && modifiedDegrees.get(5) !== "aug") {
      throw new ChordError(`Conflicting 5th alterations in "${rawSymbol}".`)
    }
    modifiedDegrees.set(5, "aug")
    panel[5] = "aug"
    return
  }

  const altMatch = token.match(/^([#b+-])(\d+)$/)
  if (isNotNil(altMatch)) {
    const [, acc, dStr] = altMatch
    const d = Number(dStr)
    if (!VALID_DEGREE_SET.has(d)) {
      throw new ChordError(`Unsupported altered degree "${token}" in "${rawSymbol}".`)
    }
    const deg = d as T_ChordIntervalNum
    const delta = acc === "#" || acc === "+" ? 1 : -1
    const itv = mapDegreeAlterToInterval(deg, delta)
    if (modifiedDegrees.has(deg) && modifiedDegrees.get(deg) !== itv) {
      throw new ChordError(`Conflicting alterations on degree ${deg} in "${rawSymbol}".`)
    }
    modifiedDegrees.set(deg, itv)
    panel[deg] = itv
    return
  }

  const postAltMatch = token.match(/^(\d+)([#b+-])$/)
  if (isNotNil(postAltMatch)) {
    const [, dStr, acc] = postAltMatch
    const d = Number(dStr)
    if (!VALID_DEGREE_SET.has(d)) {
      throw new ChordError(`Unsupported altered degree "${token}" in "${rawSymbol}".`)
    }
    const deg = d as T_ChordIntervalNum
    const delta = acc === "#" || acc === "+" ? 1 : -1
    const itv = mapDegreeAlterToInterval(deg, delta)
    if (modifiedDegrees.has(deg) && modifiedDegrees.get(deg) !== itv) {
      throw new ChordError(`Conflicting alterations on degree ${deg} in "${rawSymbol}".`)
    }
    modifiedDegrees.set(deg, itv)
    panel[deg] = itv
    return
  }

  const natExtMatch = token.match(/^(2|4|6|9|11|13)$/)
  if (isNotNil(natExtMatch)) {
    const deg = Number(natExtMatch[1]) as T_ChordIntervalNum
    const itv = DEFAULT_CHORD_DEGREE_INTERVAL[deg]
    if (modifiedDegrees.has(deg) && modifiedDegrees.get(deg) !== itv) {
      throw new ChordError(`Conflicting modifiers on degree ${deg} in "${rawSymbol}".`)
    }
    modifiedDegrees.set(deg, itv)
    panel[deg] = itv
    return
  }

  throw new ChordError(`Unrecognized chord modifier "${token}" in "${rawSymbol}".`)
}

const consumeContinuousModifiers = (
  segment: string,
  panel: I_ChordIntervalPanel,
  modifiedDegrees: Map<number, string>,
  rawSymbol: string,
  inheritedVerb: "add" | "omit" | null,
): "add" | "omit" | null => {
  let verb = inheritedVerb
  let pos = 0

  if (/^\d+$/.test(segment) && isNotNil(verb)) {
    applySingleModifierToken(`${verb}${segment}`, panel, modifiedDegrees, rawSymbol)
    return verb
  }
  if (/^[#b+-]\d+$/.test(segment) && verb === "add") {
    applySingleModifierToken(`add${segment}`, panel, modifiedDegrees, rawSymbol)
    return verb
  }

  const TOKEN_RE =
    /^(7?alt\b|sus2|sus4|sus|maj7|Maj7|Ma7|M7|Δ7|Δ|\^7|\^|(?:omit|no)\d+|add[#b+-]?\d+|[#b+-](?:11|13|[2-9])|(?:11|13|[2-9])[#b+-]|11|13|2|4|6|9|\+)/

  while (pos < segment.length) {
    const slice = segment.slice(pos)
    if (/^7?alt(?![a-z])/i.test(slice)) {
      throw new ChordError(
        "Ambiguous altered chord 'alt': specify explicit alterations such as 7#5#9 or 7b5b9.",
      )
    }
    const m = slice.match(TOKEN_RE)
    if (isNil(m)) {
      throw new ChordError(
        `Unrecognized chord modifier "${slice}" at offset ${pos} in "${rawSymbol}".`,
      )
    }
    const tok = m[1]
    if (/^(?:omit|no)\d+$/i.test(tok)) verb = "omit"
    else if (/^add/i.test(tok)) verb = "add"
    else verb = null

    applySingleModifierToken(tok, panel, modifiedDegrees, rawSymbol)
    pos += tok.length
  }

  return verb
}

const parsePopDescriptor = (
  rawDescriptor: string,
  rawSymbol: string,
): {
  kind: "chord" | "power"
  panel: I_ChordIntervalPanel
  fallbackSkeleton: T_SkeletonId
} => {
  checkParentheses(rawDescriptor)

  // Unicode 符号规范化（严格保留 M / m 大小写区分）
  const desc = rawDescriptor
    .trim()
    .replace(/♯/g, "#")
    .replace(/♭/g, "b")
    .replace(/∆/g, "Δ")
    .replace(/[−–]/g, "-")

  if (/^7?alt$/i.test(desc) || /\(alt\)/i.test(desc)) {
    throw new ChordError(
      "Ambiguous altered chord 'alt': specify explicit alterations such as 7#5#9 or 7b5b9.",
    )
  }

  // 纯强力和弦 C5
  if (desc === "5") {
    return {
      kind: "power",
      panel: { ...EMPTY_INTERVAL_PANEL, 5: "p" },
      fallbackSkeleton: "maj3",
    }
  }

  // O(1) 精确命中内部 97 词典 ID（如 "dom7add13"、"maj3add#11"、"sus2add6"）
  const exactFormula = CHORD_FORMULA_META_MAP[desc]
  if (isNotNil(exactFormula)) {
    const panel: I_ChordIntervalPanel = { ...EMPTY_INTERVAL_PANEL }
    for (const [itv, deg] of exactFormula.intervalList) {
      panel[deg as T_ChordIntervalNum] = itv
    }
    return {
      kind: "chord",
      panel,
      fallbackSkeleton: exactFormula.skeletonId,
    }
  }

  // 最长前缀基座切分
  const panel: I_ChordIntervalPanel = { ...EMPTY_INTERVAL_PANEL }
  let fallbackSkeleton: T_SkeletonId = "maj3"
  let cursor = 0
  let matchedBase = false

  // 优先检查 97 词典 ID 最长前缀（支持如 "Cmaj3#5", "Cdom7(omit5)"）
  const formulaIdsDesc = Object.keys(CHORD_FORMULA_META_MAP).sort(
    (a, b) => b.length - a.length,
  )
  for (const fid of formulaIdsDesc) {
    if (desc.startsWith(fid)) {
      const rest = desc.slice(fid.length)
      if (
        rest.length === 0 ||
        /^(?:[#b+-]\d|\(|add|omit|no|sus)/.test(rest)
      ) {
        const meta = CHORD_FORMULA_META_MAP[fid]
        for (const [itv, deg] of meta.intervalList) {
          panel[deg as T_ChordIntervalNum] = itv
        }
        fallbackSkeleton = meta.skeletonId
        cursor = fid.length
        matchedBase = true
        break
      }
    }
  }

  if (!matchedBase) {
    for (const rule of POP_BASE_RULES) {
      let hitPrefix: string | null = null
      for (const p of rule.prefixes) {
        if (desc.startsWith(p)) {
          const rest = desc.slice(p.length)
          if (isNil(rule.guard) || rule.guard(rest)) {
            hitPrefix = p
            break
          }
        }
      }
      if (isString(hitPrefix)) {
        for (const deg of CHORD_DEGREES) {
          if (isNotNil(rule.panel[deg])) panel[deg] = rule.panel[deg]
        }
        fallbackSkeleton = rule.fallbackSkeleton
        cursor = hitPrefix.length
        matchedBase = true
        break
      }
    }
  }

  if (!matchedBase) {
    // 空基座默认为大三和弦（如 C, C(add9), C(b5), C-5, Csus4...）
    panel[3] = "maj"
    panel[5] = "p"
    fallbackSkeleton = "maj3"
  }

  // 循环消费剩余修饰词流（支持括号外连续串与括号内 , ; 空格分隔及动词继承）
  const modifiedDegrees = new Map<number, string>()
  const tail = desc.slice(cursor)
  let i = 0
  while (i < tail.length) {
    if (tail[i] === " ") {
      i++
      continue
    }
    if (tail[i] === "(") {
      const closeIdx = tail.indexOf(")", i + 1)
      const inner = tail.slice(i + 1, closeIdx).trim()
      const parts = inner
        .split(/[,;\s]+/)
        .map((s) => s.trim())
        .filter((s) => s.length > 0)
      let inheritedVerb: "add" | "omit" | null = null
      for (const part of parts) {
        inheritedVerb = consumeContinuousModifiers(
          part,
          panel,
          modifiedDegrees,
          rawSymbol,
          inheritedVerb,
        )
      }
      i = closeIdx + 1
    } else {
      const nextParen = tail.indexOf("(", i)
      const chunk = (nextParen === -1 ? tail.slice(i) : tail.slice(i, nextParen)).trim()
      if (chunk.length > 0) {
        consumeContinuousModifiers(chunk, panel, modifiedDegrees, rawSymbol, null)
      }
      i = nextParen === -1 ? tail.length : nextParen
    }
  }

  if (isPurePowerPanel(panel)) {
    return { kind: "power", panel, fallbackSkeleton: "maj3" }
  }

  const hasAny = CHORD_DEGREES.some((d) => isNotNil(panel[d]))
  if (!hasAny) {
    throw new ChordError(`No intervals remain in chord symbol "${rawSymbol}".`)
  }

  return { kind: "chord", panel, fallbackSkeleton }
}

/**
 * 四阶段组合式和弦符号解析器（spec/04 §9）
 */
export function parseChordSymbol(symbol: string): I_ParsedChordSymbol {
  if (!isString(symbol)) {
    throw new ChordError("Chord symbol must be a string.")
  }
  const raw = symbol.trim()
  if (raw.length === 0) {
    throw new ChordError("Empty chord symbol.")
  }

  // Stage 0: 哨兵分流
  if (/^(N|NC|N\.C\.?)$/i.test(raw)) {
    return {
      raw,
      kind: "no_chord",
      rootStep: null,
      rootAlter: null,
      rootPianoKeyId: null,
      bassStep: null,
      bassAlter: null,
      bassPianoKeyId: null,
      skeletonId: null,
      decorations: { ...EMPTY_TRANSFORM_PANEL },
      formulaId: null,
      transforms: {},
      intervalPanel: { ...EMPTY_INTERVAL_PANEL },
      pianoKeyIds: [],
      dialect: "sentinel",
    }
  }

  if (/^X$/i.test(raw)) {
    return {
      raw,
      kind: "unknown",
      rootStep: null,
      rootAlter: null,
      rootPianoKeyId: null,
      bassStep: null,
      bassAlter: null,
      bassPianoKeyId: null,
      skeletonId: null,
      decorations: { ...EMPTY_TRANSFORM_PANEL },
      formulaId: null,
      transforms: {},
      intervalPanel: { ...EMPTY_INTERVAL_PANEL },
      pianoKeyIds: [],
      dialect: "sentinel",
    }
  }

  // Stage 1: 根音与低音切分
  const rootInfo = parseNotePrefix(raw, false)
  let afterRoot = raw.slice(rootInfo.consumed)
  const isHarte = afterRoot.startsWith(":")
  if (isHarte) {
    afterRoot = afterRoot.slice(1)
  }

  const { descriptor, bassRaw } = splitDescriptorAndBass(afterRoot, isHarte)

  let bassStep: string | null = null
  let bassAlter: number | null = null
  let bassPianoKeyId: number | null = null

  if (isString(bassRaw)) {
    const trimmedBass = bassRaw.trim()
    const harteDegMatch = isHarte
      ? trimmedBass.match(/^([b♭#♯]{0,2})(1[0-3]|[1-9])$/)
      : null
    if (isNotNil(harteDegMatch)) {
      const [, accStr, degStr] = harteDegMatch
      let delta = 0
      for (const ch of accStr) {
        delta += ch === "#" || ch === "♯" ? 1 : -1
      }
      const degNum = Number(degStr)
      const baseSemi = NATURAL_DEGREE_SEMITONES[degNum]
      bassPianoKeyId = (((rootInfo.pianoKeyId + baseSemi + delta) % 12) + 12) % 12
    } else {
      const bassNote = parseNotePrefix(trimmedBass, true)
      bassStep = bassNote.step
      bassAlter = bassNote.alter
      bassPianoKeyId = bassNote.pianoKeyId
    }
  }

  // Stage 2: 词法与度数面板合成
  const stage2 = isHarte
    ? parseHarteDescriptor(descriptor)
    : parsePopDescriptor(descriptor, raw)

  if (stage2.kind === "power") {
    const powerPanel: I_ChordIntervalPanel = { ...EMPTY_INTERVAL_PANEL, 5: "p" }
    return {
      raw,
      kind: "power",
      rootStep: rootInfo.step,
      rootAlter: rootInfo.alter,
      rootPianoKeyId: rootInfo.pianoKeyId,
      bassStep,
      bassAlter,
      bassPianoKeyId,
      skeletonId: null,
      decorations: { ...EMPTY_TRANSFORM_PANEL },
      formulaId: null,
      transforms: {},
      intervalPanel: powerPanel,
      pianoKeyIds: [rootInfo.pianoKeyId, (rootInfo.pianoKeyId + 7) % 12],
      dialect: isHarte ? "harte" : "pop",
    }
  }

  // Stage 3: 18 骨架规范分解与内部 97 词典归约
  const decomp = decomposeIntervalPanel(stage2.panel, stage2.fallbackSkeleton)
  const decorations: I_TransformPanel = { ...EMPTY_TRANSFORM_PANEL }
  for (const deg of CHORD_DEGREES) {
    const val = decomp.decorations[`${deg}`]
    if (isNotNil(val)) {
      decorations[deg] = val
    }
  }

  const matchedFormula = matchChordFormulaBySkeleton(
    decomp.skeletonId,
    decorations,
  )
  const formulaId = isNotNil(matchedFormula)
    ? matchedFormula.chordFormulaId
    : null

  return {
    raw,
    kind: "chord",
    rootStep: rootInfo.step,
    rootAlter: rootInfo.alter,
    rootPianoKeyId: rootInfo.pianoKeyId,
    bassStep,
    bassAlter,
    bassPianoKeyId,
    skeletonId: decomp.skeletonId,
    decorations,
    formulaId,
    transforms: decorationsToHashTransform(decorations),
    intervalPanel: stage2.panel,
    pianoKeyIds: computePianoKeyIds(rootInfo.pianoKeyId, stage2.panel),
    dialect: isHarte ? "harte" : "pop",
  }
}
