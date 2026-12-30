import { defaultTo } from "es-toolkit/compat"
import { isNotNil } from "es-toolkit/predicate"
import { SKELETON_TO_TRIAD_MAP } from "@chord-formula/static/deriveSkeleton"
import { ChordError } from "@common/processError/errorTypes"
import {
  applyQualityStyleToMajorPrefix,
  resolveChordFormattingTarget,
  validateKeyContext,
  type I_KeyContext,
  type T_ChordDisplayTarget,
  type T_ChordQualityStyle,
  type T_ChordSymbolStyle,
} from "./formatChordSymbol"

export type T_DegreeNotationSystem = "roman" | "nashville"

export interface I_FormatDegreeOptions {
  system?: T_DegreeNotationSystem
  style?: T_ChordSymbolStyle
  qualityStyle?: T_ChordQualityStyle
  includeBass?: boolean
}

interface I_DegreePair {
  roman: string
  nashville: string
}

const MAJOR_DEGREE_TABLE: readonly (I_DegreePair | null)[] = [
  { roman: "I", nashville: "1" },
  { roman: "♭II", nashville: "b2" },
  { roman: "II", nashville: "2" },
  { roman: "♭III", nashville: "b3" },
  { roman: "III", nashville: "3" },
  { roman: "IV", nashville: "4" },
  null, // delta = 6 tritone split
  { roman: "V", nashville: "5" },
  { roman: "♭VI", nashville: "b6" },
  { roman: "VI", nashville: "6" },
  { roman: "♭VII", nashville: "b7" },
  { roman: "VII", nashville: "7" },
]

const MINOR_DEGREE_TABLE: readonly (I_DegreePair | null)[] = [
  { roman: "I", nashville: "1" },
  { roman: "♭II", nashville: "b2" },
  { roman: "II", nashville: "2" },
  { roman: "III", nashville: "3" },
  { roman: "♯III", nashville: "#3" },
  { roman: "IV", nashville: "4" },
  null, // delta = 6 tritone split
  { roman: "V", nashville: "5" },
  { roman: "VI", nashville: "6" },
  { roman: "♯VI", nashville: "#6" },
  { roman: "VII", nashville: "7" },
  { roman: "♯VII", nashville: "#7" },
]

const TRITONE_SHARP_FOUR: I_DegreePair = { roman: "♯IV", nashville: "#4" }
const TRITONE_FLAT_FIVE: I_DegreePair = { roman: "♭V", nashville: "b5" }

const lookupRelativeDegree = (
  delta: number,
  mode: "major" | "minor",
  isMinorFamily: boolean,
): I_DegreePair => {
  if (delta === 6) {
    return isMinorFamily ? TRITONE_SHARP_FOUR : TRITONE_FLAT_FIVE
  }
  const table = mode === "major" ? MAJOR_DEGREE_TABLE : MINOR_DEGREE_TABLE
  return table[delta] as I_DegreePair
}

const toAsciiDegree = (text: string): string =>
  text
    .replace(/°7/g, "dim7")
    .replace(/°/g, "dim")
    .replace(/ø/g, "m7b5")
    .replace(/♯/g, "#")
    .replace(/♭/g, "b")

/**
 * 罗马数字 / Nashville 相对级数格式化（spec/06 §9.3，支持 T_ChordDisplayTarget 零胶水直通）
 */
export const formatChordDegree = (
  input: T_ChordDisplayTarget,
  keyContext: I_KeyContext,
  options?: I_FormatDegreeOptions,
): string => {
  validateKeyContext(keyContext)

  const system: T_DegreeNotationSystem = defaultTo(options?.system, "roman")
  if (system !== "roman" && system !== "nashville") {
    throw new ChordError(`Invalid degree notation system: "${String(system)}".`)
  }
  const style: T_ChordSymbolStyle = defaultTo(options?.style, "score")
  const qualityStyle: T_ChordQualityStyle = defaultTo(
    options?.qualityStyle,
    "standard",
  )
  const includeBass: boolean = defaultTo(options?.includeBass, true)

  const target = resolveChordFormattingTarget(input)
  if (target.kind === "no_chord") return "N.C."
  if (target.kind === "unknown") return "X"

  let isMinorFamily = false
  if (target.kind === "chord" && isNotNil(target.skeletonId)) {
    if (isNotNil(target.matchedMeta)) {
      const tags = target.matchedMeta.tags
      isMinorFamily =
        tags.includes("min") || tags.includes("dim") || tags.includes("halfdim")
    } else {
      const triad = SKELETON_TO_TRIAD_MAP[target.skeletonId]
      isMinorFamily = triad === "min3" || triad === "dim3"
    }
  }

  const delta =
    (((target.rootPianoKeyId - keyContext.tonicPianoKeyId) % 12) + 12) % 12
  const degPair = lookupRelativeDegree(delta, keyContext.mode, isMinorFamily)

  let body: string
  if (system === "roman") {
    let romanPrefix = isMinorFamily
      ? degPair.roman.toLowerCase()
      : degPair.roman
    if (style === "ascii") {
      romanPrefix = toAsciiDegree(romanPrefix)
    }

    if (target.kind === "special_set") {
      body = `${romanPrefix}·${target.cnName}`
    } else if (target.kind === "power5") {
      body = `${romanPrefix}5`
    } else {
      let suffix = target.rawQualitySymbol
      if (style === "ascii") {
        suffix = toAsciiDegree(suffix)
      }
      if (isMinorFamily) {
        suffix = suffix.replace(/^m(?!aj)/, "")
        if (/^M(?:7|9|11|13)/.test(suffix)) {
          const effectiveQuality =
            qualityStyle === "jazz" && style === "ascii"
              ? "short"
              : qualityStyle
          const majToken =
            effectiveQuality === "standard"
              ? "maj"
              : effectiveQuality === "jazz"
                ? "Δ"
                : "M"
          suffix = suffix.replace(/^M(?=(?:7|9|11|13))/, majToken)
        }
      } else {
        suffix = applyQualityStyleToMajorPrefix(suffix, qualityStyle, style)
      }
      body = `${romanPrefix}${suffix}`
    }
  } else {
    const nashvillePrefix = degPair.nashville
    if (target.kind === "special_set") {
      body = `${nashvillePrefix}·${target.cnName}`
    } else if (target.kind === "power5") {
      body = `${nashvillePrefix}5`
    } else {
      let suffix = applyQualityStyleToMajorPrefix(
        target.rawQualitySymbol,
        qualityStyle,
        style,
      )
      if (style === "ascii") {
        suffix = toAsciiDegree(suffix)
      }
      body = `${nashvillePrefix}${suffix}`
    }
  }

  if (
    includeBass &&
    isNotNil(target.bassPianoKeyId) &&
    target.bassPianoKeyId !== target.rootPianoKeyId
  ) {
    const bassDelta =
      (((target.bassPianoKeyId - keyContext.tonicPianoKeyId) % 12) + 12) % 12
    const bassPair = lookupRelativeDegree(
      bassDelta,
      keyContext.mode,
      isMinorFamily,
    )
    body = `${body}/${bassPair.nashville}`
  }

  return body
}

export default formatChordDegree
