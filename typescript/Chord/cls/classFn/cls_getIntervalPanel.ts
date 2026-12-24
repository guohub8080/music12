import { isNotNil } from "es-toolkit/predicate"
import {
  CHORD_DEGREES,
  SKELETON_DEGREE_MAP,
  type T_SkeletonId,
} from "@chord-formula/static/deriveSkeleton"
import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"
import {
  EMPTY_INTERVAL_PANEL,
  type I_ChordIntervalPanel,
  type I_TransformPanel,
} from "../../static/types"

/**
 * 合成当前骨架 + 装饰面板的有效音程面板
 */
export const cls_getIntervalPanel = (
  skeletonId: T_SkeletonId,
  decorations: I_TransformPanel,
): I_ChordIntervalPanel => {
  const panel: I_ChordIntervalPanel = { ...EMPTY_INTERVAL_PANEL }
  const baseMap = SKELETON_DEGREE_MAP[skeletonId]

  for (const deg of CHORD_DEGREES) {
    const baseType = baseMap[deg]
    if (isNotNil(baseType)) {
      panel[deg] = baseType
    }
    const dec = decorations[deg]
    if (dec === "omit") {
      panel[deg] = void 0
    } else if (isNotNil(dec)) {
      panel[deg] = dec as T_IntervalType
    }
  }

  return panel
}

export default cls_getIntervalPanel
