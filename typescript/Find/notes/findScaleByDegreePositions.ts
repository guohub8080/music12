import { isEmpty, toPairs } from "es-toolkit/compat"
import { isNotNil } from "es-toolkit/predicate"
import type { T_ScaleModeId, T_ScaleProfileId } from "@scale-mode/static/types"
import {
  SCALE_POOL,
  resolveScaleFilter,
  type T_ScaleScope,
} from "./scaleScopePool"

export type I_DegreePositionConstraint = {
  pianoKeyId: number
  as: number
}

export interface I_FindScaleByDegreePositionsOptions {
  /** 可选 7 档冷热范围预设（单值或数组并集；默认 "all"） */
  scope?: T_ScaleScope | readonly T_ScaleScope[]
  /** 可选精确限定调式/档案 ID 列表（兼容 45 结构 ID 与 63 档案 ID） */
  scaleModeIds?: readonly string[]
}

/**
 * 调式匹配结果结构（v6.0 正名 rootPianoKeyId + profileIds，spec/06 §6.4）
 */
export type I_ScaleData = {
  rootPianoKeyId: number
  scaleModeId: T_ScaleModeId
  profileIds: readonly T_ScaleProfileId[]
  pianoKeyIds: number[]
  pianoKeyIdsSorted: number[]
}

const normalizeDegree = (degree: number): number => {
  if (degree === 0 || degree === 1) {
    return 1
  }
  if (degree >= 8 && degree <= 14) {
    return degree - 7
  }
  return degree
}

/**
 * 根据度数位置约束查找调式（复用 540 条轻量索引池，支持 7 档 scope 过滤，spec/06 §6.4）
 */
export const findScaleByDegreePositions = (
  constraints: I_DegreePositionConstraint[],
  options?: I_FindScaleByDegreePositionsOptions,
): I_ScaleData[] => {
  if (isEmpty(constraints)) {
    return []
  }

  const filter = resolveScaleFilter(options, "all")

  const constraintMap: Record<number, number> = {}
  for (const constraint of constraints) {
    const degree = normalizeDegree(constraint.as)
    if (degree >= 1 && degree <= 7) {
      constraintMap[degree] = constraint.pianoKeyId
    }
  }

  const pairs = toPairs(constraintMap).map(([deg, pk]) => [
    Number(deg),
    pk,
  ] as const)
  if (pairs.length === 0) return []

  const start = isNotNil(filter.contiguousSlice) ? filter.contiguousSlice[0] : 0
  const end = isNotNil(filter.contiguousSlice)
    ? filter.contiguousSlice[1]
    : SCALE_POOL.length

  const results: I_ScaleData[] = []

  for (let i = start; i < end; i++) {
    const entry = SCALE_POOL[i]
    if (
      isNotNil(filter.allowedModes) &&
      !filter.allowedModes.has(entry.scaleModeId)
    ) {
      continue
    }

    let isMatch = true
    for (const [degreeNum, expectedPianoKeyId] of pairs) {
      const actualPianoKeyId = entry.degreeToPianoKeyId[degreeNum - 1]
      if (actualPianoKeyId !== expectedPianoKeyId) {
        isMatch = false
        break
      }
    }

    if (isMatch) {
      results.push({
        rootPianoKeyId: entry.rootPianoKeyId,
        scaleModeId: entry.scaleModeId,
        profileIds: entry.meta.profileIds,
        pianoKeyIds: [...entry.pianoKeyIds],
        pianoKeyIdsSorted: [...entry.pianoKeyIdsSorted],
      })
    }
  }

  return results
}

export default findScaleByDegreePositions
