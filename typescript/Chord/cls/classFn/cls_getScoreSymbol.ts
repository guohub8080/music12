import { isString } from "es-toolkit/predicate"
import { CHORD_DEGREES } from "@chord-formula/static/deriveSkeleton"
import type { I_TransformPanel } from "../../static/types"
import { DEFAULT_CHORD_DEGREE_INTERVAL } from "./cls_setChordDegree"

/**
 * 动态拼装表外组合的乐谱后缀（表内 97 词典命中由 ChordClass 优先直出紧凑 scoreDisplay）
 *
 * 严格对比各度数自然基准音程（DEFAULT_CHORD_DEGREE_INTERVAL）：
 * - 自然音程（如 9:"maj", 11:"p", 13:"maj", 2:"maj", 4:"p", 6:"maj"）→ addN
 * - 升高半音（"aug"）→ #N
 * - 降低半音（大音程变 "min" 如 b9/b13，或纯音程变 "dim" 如 b5）→ bN
 * - 大音程变 "dim"（如 bb7）→ bbN
 * - 省略（"omit"）→ omitN
 */
export const cls_getScoreSymbol = (
  baseSymbol: string,
  decorations: I_TransformPanel,
): string => {
  const adds: number[] = []
  const omits: number[] = []
  const sharps: string[] = []
  const flats: string[] = []
  let hasDecoration = false

  for (const degree of CHORD_DEGREES) {
    const value = decorations[degree]
    if (!isString(value)) continue
    hasDecoration = true

    if (value === "omit") {
      omits.push(degree)
      continue
    }

    const std = DEFAULT_CHORD_DEGREE_INTERVAL[degree]
    if (value === std) {
      adds.push(degree)
    } else if (value === "aug") {
      sharps.push(`#${degree}`)
    } else if (value === "aug+") {
      sharps.push(`##${degree}`)
    } else if (
      (std === "maj" && value === "min") ||
      (std === "p" && value === "dim")
    ) {
      flats.push(`b${degree}`)
    } else if (
      (std === "maj" && value === "dim") ||
      (std === "p" && value === "dim-")
    ) {
      flats.push(`bb${degree}`)
    } else {
      adds.push(degree)
    }
  }

  if (!hasDecoration) return baseSymbol

  const groups: string[] = []
  if (adds.length > 0) groups.push(`add${adds.join(",")}`)
  if (sharps.length > 0) groups.push(sharps.join(","))
  if (flats.length > 0) groups.push(flats.join(","))
  if (omits.length > 0) groups.push(`omit${omits.join(",")}`)

  if (groups.length === 0) return baseSymbol
  return `${baseSymbol}(${groups.join(";")})`
}

export default cls_getScoreSymbol
