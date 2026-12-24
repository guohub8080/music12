import { isNil, isNotNil } from "es-toolkit/predicate"
import { CHORD_FORMULA_META_MAP } from "@chord-formula/static/CHORD_FORMULA_META_MAP"
import {
  isSkeletonId,
  SKELETON_TO_TRIAD_MAP,
  type T_SkeletonId,
  type T_TriadSkeletonId,
} from "@chord-formula/static/deriveSkeleton"
import { ChordError } from "@common/processError/errorTypes"
import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"

export type I_ChordInitMeta = {
  skeletonId: T_SkeletonId
  triadSkeletonId: T_TriadSkeletonId
  cnName: string
  baseSymbol: string
  baseIntervalList: [T_IntervalType, number][]
  degreeToIntervalMap: { [degree: number]: T_IntervalType }
  semitonesList: number[]
}

/**
 * 校验并加载 18 原子骨架元数据（对使用端隐藏其余 79 条预置词典项）
 */
export const cls_initChord = (skeletonId: string): I_ChordInitMeta => {
  if (!isSkeletonId(skeletonId)) {
    const presetHit = CHORD_FORMULA_META_MAP[skeletonId]
    if (isNotNil(presetHit)) {
      throw new ChordError(
        `"${skeletonId}" is not one of the 18 atomic chord skeletons. Construct from skeleton "${presetHit.skeletonId}" with .set()/.ext(), or use Chord.fromSymbol().`,
      )
    }
    throw new ChordError(`Invalid chord skeleton id: "${skeletonId}"`)
  }

  const formulaMeta = CHORD_FORMULA_META_MAP[skeletonId]
  if (isNil(formulaMeta)) {
    throw new ChordError(`Chord skeleton metadata not found: "${skeletonId}"`)
  }

  return {
    skeletonId,
    triadSkeletonId: SKELETON_TO_TRIAD_MAP[skeletonId],
    cnName: formulaMeta.cnName,
    baseSymbol: formulaMeta.scoreDisplay,
    baseIntervalList: formulaMeta.intervalList,
    degreeToIntervalMap: formulaMeta.degreeToIntervalMap,
    semitonesList: formulaMeta.semitonesList,
  }
}

export default cls_initChord
