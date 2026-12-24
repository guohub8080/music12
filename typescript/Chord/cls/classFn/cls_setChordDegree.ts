import { isNil, isNumber, isString } from "es-toolkit/predicate"
import { ChordError } from "@common/processError/errorTypes"
import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"
import {
  CHORD_DEGREES,
  type T_ChordIntervalNum,
} from "@chord-formula/static/deriveSkeleton"
import type { I_TransformPanel, T_ChordDegreeInput } from "../../static/types"

/** 各和弦度数的自然基准音程类型 */
export const DEFAULT_CHORD_DEGREE_INTERVAL: Record<
  T_ChordIntervalNum,
  T_IntervalType
> = {
  2: "maj",
  3: "maj",
  4: "p",
  5: "p",
  6: "maj",
  7: "maj",
  9: "maj",
  11: "p",
  13: "maj",
}

const ALTERED_INTERVAL: Record<
  string,
  Record<"aug" | "dim", T_IntervalType>
> = {
  maj: { aug: "aug", dim: "min" },
  p: { aug: "aug", dim: "dim" },
}

const VALID_DEGREE_SET = new Set<number>(CHORD_DEGREES)

export interface I_ParsedDegreeInput {
  degree: T_ChordIntervalNum
  intervalType: T_IntervalType
}

/**
 * 解析单个度数写入参数（如 9, "b5", "#11", "2B"）
 */
export const parseChordDegreeInput = (
  input: T_ChordDegreeInput | string | number,
): I_ParsedDegreeInput => {
  if (isNumber(input)) {
    if (!VALID_DEGREE_SET.has(input)) {
      throw new ChordError(`Invalid chord degree: ${input}`)
    }
    const degree = input as T_ChordIntervalNum
    return { degree, intervalType: DEFAULT_CHORD_DEGREE_INTERVAL[degree] }
  }

  if (!isString(input)) {
    throw new ChordError(`Invalid chord degree input: "${String(input)}"`)
  }

  const normalized = input
    .trim()
    .replace(/♯/g, "#")
    .replace(/♭/g, "b")
    .toUpperCase()
    .replace(/B/g, "b")
  const match = normalized.match(/^([#b]?)(\d+)([#b]?)$/)
  if (isNil(match)) {
    throw new ChordError(`Invalid degree input: "${input}"`)
  }

  const [, prefix, degreeStr, suffix] = match
  if (prefix.length > 0 && suffix.length > 0) {
    throw new ChordError(`Invalid degree input with dual accidentals: "${input}"`)
  }

  const degreeNum = Number(degreeStr)
  if (!VALID_DEGREE_SET.has(degreeNum)) {
    throw new ChordError(`Invalid degree: ${degreeNum}`)
  }

  const degree = degreeNum as T_ChordIntervalNum
  const defaultType = DEFAULT_CHORD_DEGREE_INTERVAL[degree]
  const hasSharp = prefix === "#" || suffix === "#"
  const hasFlat = prefix === "b" || suffix === "b"

  let intervalType: T_IntervalType = defaultType
  if (hasSharp) {
    intervalType = ALTERED_INTERVAL[defaultType].aug
  } else if (hasFlat) {
    intervalType = ALTERED_INTERVAL[defaultType].dim
  }

  return { degree, intervalType }
}

export const cls_setChordDegree = (
  transformPanel: I_TransformPanel,
  input: T_ChordDegreeInput,
): I_TransformPanel => {
  const { degree, intervalType } = parseChordDegreeInput(input)
  return {
    ...transformPanel,
    [degree]: intervalType,
  }
}

export default cls_setChordDegree
