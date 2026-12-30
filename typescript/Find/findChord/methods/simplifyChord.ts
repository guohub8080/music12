import { isArray } from "es-toolkit/compat"
import { isNotNil, isString } from "es-toolkit/predicate"
import { DEFAULT_CHORD_DEGREE_INTERVAL } from "@chord/cls/classFn/cls_setChordDegree"
import {
  EMPTY_TRANSFORM_PANEL,
  type I_TransformPanel,
} from "@chord/static/types"
import { matchChordFormulaBySkeleton } from "@chord-formula/static/chord-formula-data"
import {
  CHORD_DEGREES,
  SKELETON_TO_TRIAD_MAP,
  isTriadSkeletonId,
  type T_ChordIntervalNum,
  type T_SkeletonId,
} from "@chord-formula/static/deriveSkeleton"
import { ChordError } from "@common/processError/errorTypes"
import {
  resolveChordFormattingTarget,
  type T_ChordDisplayTarget,
} from "./formatChordSymbol"
import type { I_HashTransform } from "./restoreChord"

export type T_SimplifyLevel = 0 | 1 | 2 | 3

export interface I_SimplifiedChord {
  rootPianoKeyId: number
  skeletonId: T_SkeletonId | null
  formulaId: string
  transform: I_HashTransform
  bassPianoKeyId: number | null
}

const TRIAD_LEVEL1_KEEP_DEGREES: readonly T_ChordIntervalNum[] = [
  2, 4, 5, 6, 9, 11,
]
const TETRAD_LEVEL1_KEEP_DEGREES: readonly T_ChordIntervalNum[] = [5, 6]

const packList = (arr: number[]): number | number[] | undefined => {
  if (arr.length === 0) return void 0
  if (arr.length === 1) return arr[0]
  return arr
}

const toDegreeArray = (val: number | number[] | undefined): number[] => {
  if (!isNotNil(val)) return []
  return isArray(val) ? [...val] : [val]
}

const decorationsToHashTransform = (
  decorations: I_TransformPanel,
  extra: I_HashTransform,
): I_HashTransform => {
  const omits = [...toDegreeArray(extra.omit)]
  const sharps = [...toDegreeArray(extra.sharp)]
  const flats = [...toDegreeArray(extra.flat)]
  const adds = [...toDegreeArray(extra.add)]

  for (const deg of CHORD_DEGREES) {
    const val = decorations[deg]
    if (!isString(val)) continue
    if (val === "omit") {
      if (!omits.includes(deg)) omits.push(deg)
      continue
    }
    const std = DEFAULT_CHORD_DEGREE_INTERVAL[deg]
    if (val === std) {
      if (!adds.includes(deg)) adds.push(deg)
    } else if (val === "aug" || val === "aug+") {
      if (!sharps.includes(deg)) sharps.push(deg)
    } else if (
      (std === "maj" && (val === "min" || val === "dim")) ||
      (std === "p" && (val === "dim" || val === "dim-"))
    ) {
      if (!flats.includes(deg)) flats.push(deg)
    } else {
      if (!adds.includes(deg)) adds.push(deg)
    }
  }

  const result: I_HashTransform = {}
  const omitPacked = packList(omits)
  const sharpPacked = packList(sharps)
  const flatPacked = packList(flats)
  const addPacked = packList(adds)
  if (isNotNil(omitPacked)) result.omit = omitPacked
  if (isNotNil(sharpPacked)) result.sharp = sharpPacked
  if (isNotNil(flatPacked)) result.flat = flatPacked
  if (isNotNil(addPacked)) result.add = addPacked
  return result
}

/**
 * 和弦四档简化投影（Level 0–3，与 18 功能骨架 / 6 根基骨架双层阶梯严格对齐，spec/06 §9.2）
 */
export const simplifyChord = (
  input: T_ChordDisplayTarget,
  level: T_SimplifyLevel,
): I_SimplifiedChord => {
  if (level !== 0 && level !== 1 && level !== 2 && level !== 3) {
    throw new RangeError(
      `simplifyChord level must be 0, 1, 2, or 3 (got ${String(level)}).`,
    )
  }

  const target = resolveChordFormattingTarget(input)

  if (target.kind === "no_chord" || target.kind === "unknown") {
    throw new ChordError("Cannot simplify non-chord sentinel symbol.")
  }

  if (target.kind === "special_set") {
    return {
      rootPianoKeyId: target.rootPianoKeyId,
      skeletonId: null,
      formulaId: target.formulaId,
      transform: { ...target.transform },
      bassPianoKeyId: target.bassPianoKeyId,
    }
  }

  if (target.kind === "power5") {
    return {
      rootPianoKeyId: target.rootPianoKeyId,
      skeletonId: null,
      formulaId: "power5",
      transform: level === 0 ? { ...target.transform } : {},
      bassPianoKeyId: level === 0 ? target.bassPianoKeyId : null,
    }
  }

  const skeletonId = target.skeletonId as T_SkeletonId

  if (level === 0) {
    if (isNotNil(target.matchedMeta)) {
      return {
        rootPianoKeyId: target.rootPianoKeyId,
        skeletonId,
        formulaId: target.matchedMeta.chordFormulaId,
        transform: { ...target.transform },
        bassPianoKeyId: target.bassPianoKeyId,
      }
    }
    return {
      rootPianoKeyId: target.rootPianoKeyId,
      skeletonId,
      formulaId: skeletonId,
      transform: decorationsToHashTransform(
        target.decorations,
        target.transform,
      ),
      bassPianoKeyId: target.bassPianoKeyId,
    }
  }

  if (level === 1) {
    const keepList = isTriadSkeletonId(skeletonId)
      ? TRIAD_LEVEL1_KEEP_DEGREES
      : TETRAD_LEVEL1_KEEP_DEGREES
    const keptDecorations: I_TransformPanel = { ...EMPTY_TRANSFORM_PANEL }
    for (const deg of keepList) {
      const val = target.decorations[deg]
      if (isString(val) && val !== "omit") {
        keptDecorations[deg] = val
      }
    }
    const matched = matchChordFormulaBySkeleton(skeletonId, keptDecorations)
    return {
      rootPianoKeyId: target.rootPianoKeyId,
      skeletonId,
      formulaId: isNotNil(matched) ? matched.chordFormulaId : skeletonId,
      transform: {},
      bassPianoKeyId: null,
    }
  }

  if (level === 2) {
    return {
      rootPianoKeyId: target.rootPianoKeyId,
      skeletonId,
      formulaId: skeletonId,
      transform: {},
      bassPianoKeyId: null,
    }
  }

  const triadSkeletonId = SKELETON_TO_TRIAD_MAP[skeletonId]
  return {
    rootPianoKeyId: target.rootPianoKeyId,
    skeletonId: triadSkeletonId,
    formulaId: triadSkeletonId,
    transform: {},
    bassPianoKeyId: null,
  }
}

export default simplifyChord
