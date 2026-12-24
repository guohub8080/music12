import { isNil, isNotNil, isString } from "es-toolkit/predicate"
import type { T_IntervalType } from "../../common/static/INTERVAL_TYPES"

/**
 * 18 原子功能骨架与规范态分解纯函数（spec/04 §1）
 *
 * 注意：使用相对路径导入 INTERVAL_TYPES，使 ts-dev 编译脚本与运行时模块皆可直接导入。
 */

export const CHORD_DEGREES = [2, 3, 4, 5, 6, 7, 9, 11, 13] as const
export type T_ChordIntervalNum = (typeof CHORD_DEGREES)[number]

/** 6 个三音/挂留根基骨架 */
export const TRIAD_SKELETON_IDS = [
  "maj3",
  "min3",
  "dim3",
  "aug3",
  "sus2",
  "sus4",
] as const
export type T_TriadSkeletonId = (typeof TRIAD_SKELETON_IDS)[number]

/** 18 个原子功能骨架（6 三音/挂留 + 2 四音六度 + 6 四音七度 + 4 挂留七度） */
export const SKELETON_IDS = [
  "maj3",
  "min3",
  "dim3",
  "aug3",
  "sus2",
  "sus4",
  "maj6",
  "min6",
  "maj7",
  "dom7",
  "min7",
  "halfdim7",
  "dim7",
  "minmaj7",
  "dom7sus2",
  "dom7sus4",
  "maj7sus2",
  "maj7sus4",
] as const
export type T_SkeletonId = (typeof SKELETON_IDS)[number]

const SKELETON_ID_SET = new Set<string>(SKELETON_IDS)
const TRIAD_SKELETON_ID_SET = new Set<string>(TRIAD_SKELETON_IDS)

export const isSkeletonId = (id: string): id is T_SkeletonId =>
  SKELETON_ID_SET.has(id)

export const isTriadSkeletonId = (id: string): id is T_TriadSkeletonId =>
  TRIAD_SKELETON_ID_SET.has(id)

/** 18 功能骨架 → 6 三音/挂留根基投影映射 */
export const SKELETON_TO_TRIAD_MAP: Record<T_SkeletonId, T_TriadSkeletonId> = {
  maj3: "maj3",
  min3: "min3",
  dim3: "dim3",
  aug3: "aug3",
  sus2: "sus2",
  sus4: "sus4",
  maj6: "maj3",
  min6: "min3",
  maj7: "maj3",
  dom7: "maj3",
  min7: "min3",
  halfdim7: "dim3",
  dim7: "dim3",
  minmaj7: "min3",
  dom7sus2: "sus2",
  dom7sus4: "sus4",
  maj7sus2: "sus2",
  maj7sus4: "sus4",
}

/** 18 骨架各自的固有度数→音程映射 */
export const SKELETON_DEGREE_MAP: Record<
  T_SkeletonId,
  Partial<Record<T_ChordIntervalNum, T_IntervalType>>
> = {
  maj3: { 3: "maj", 5: "p" },
  min3: { 3: "min", 5: "p" },
  dim3: { 3: "min", 5: "dim" },
  aug3: { 3: "maj", 5: "aug" },
  sus2: { 2: "maj", 5: "p" },
  sus4: { 4: "p", 5: "p" },
  maj6: { 3: "maj", 5: "p", 6: "maj" },
  min6: { 3: "min", 5: "p", 6: "maj" },
  maj7: { 3: "maj", 5: "p", 7: "maj" },
  dom7: { 3: "maj", 5: "p", 7: "min" },
  min7: { 3: "min", 5: "p", 7: "min" },
  halfdim7: { 3: "min", 5: "dim", 7: "min" },
  dim7: { 3: "min", 5: "dim", 7: "dim" },
  minmaj7: { 3: "min", 5: "p", 7: "maj" },
  dom7sus2: { 2: "maj", 5: "p", 7: "min" },
  dom7sus4: { 4: "p", 5: "p", 7: "min" },
  maj7sus2: { 2: "maj", 5: "p", 7: "maj" },
  maj7sus4: { 4: "p", 5: "p", 7: "maj" },
}

export type T_DecorationValue = T_IntervalType | "omit"

/** 紧凑装饰字典（JSON 落盘形态：仅含非空度数键，字符串键 "2".."13"） */
export type T_CompactDecorations = Partial<Record<`${T_ChordIntervalNum}`, T_DecorationValue>>

export interface I_SkeletonDecomposition {
  skeletonId: T_SkeletonId
  triadSkeletonId: T_TriadSkeletonId
  isSkeleton: boolean
  /** 紧凑装饰字典（仅包含有变更/新增/省略的度数） */
  decorations: T_CompactDecorations
}

/**
 * 将任意有效音程面板（度数 2..13 → T_IntervalType | void）唯一分解为
 * 规范 (skeletonId, triadSkeletonId, isSkeleton, decorations)。
 *
 * @param panel 有效音程面板
 * @param fallbackSkeletonId 当核心三度/挂留音被显式省略（如 omit3）时保留的参考骨架
 */
export function decomposeIntervalPanel(
  panel: Partial<Record<number, T_IntervalType | undefined>>,
  fallbackSkeletonId: T_SkeletonId = "maj3",
): I_SkeletonDecomposition {
  const d2 = panel[2]
  const d3 = panel[3]
  const d4 = panel[4]
  const d5 = panel[5]
  const d6 = panel[6]
  const d7 = panel[7]

  const fallbackTriad = SKELETON_TO_TRIAD_MAP[fallbackSkeletonId]
  let core: "maj" | "min" | "sus2" | "sus4" | null = null

  if (d3 === "maj") {
    core = "maj"
  } else if (d3 === "min") {
    core = "min"
  } else if (isNil(d3) && d2 === "maj" && d4 === "p") {
    core = fallbackTriad === "sus4" ? "sus4" : "sus2"
  } else if (isNil(d3) && d2 === "maj") {
    core = "sus2"
  } else if (isNil(d3) && d4 === "p") {
    core = "sus4"
  }

  let skeletonId: T_SkeletonId = fallbackSkeletonId

  if (core === "maj") {
    if (d7 === "maj") {
      skeletonId = "maj7"
    } else if (d7 === "min") {
      skeletonId = "dom7"
    } else if (
      isNil(d7) &&
      d6 === "maj" &&
      (d5 === "p" || (isNil(d5) && fallbackSkeletonId === "maj6"))
    ) {
      skeletonId = "maj6"
    } else if (isNil(d7) && d5 === "aug") {
      skeletonId = "aug3"
    } else {
      skeletonId = "maj3"
    }
  } else if (core === "min") {
    if (d7 === "maj") {
      skeletonId = "minmaj7"
    } else if (d7 === "min") {
      skeletonId = d5 === "dim" ? "halfdim7" : "min7"
    } else if (d7 === "dim") {
      skeletonId = d5 === "dim" ? "dim7" : "min3"
    } else if (
      isNil(d7) &&
      d6 === "maj" &&
      (d5 === "p" || (isNil(d5) && fallbackSkeletonId === "min6"))
    ) {
      skeletonId = "min6"
    } else if (isNil(d7) && d5 === "dim") {
      skeletonId = "dim3"
    } else {
      skeletonId = "min3"
    }
  } else if (core === "sus2") {
    if (d7 === "maj") {
      skeletonId = "maj7sus2"
    } else if (d7 === "min") {
      skeletonId = "dom7sus2"
    } else {
      skeletonId = "sus2"
    }
  } else if (core === "sus4") {
    if (d7 === "maj") {
      skeletonId = "maj7sus4"
    } else if (d7 === "min") {
      skeletonId = "dom7sus4"
    } else {
      skeletonId = "sus4"
    }
  }

  const baseMap = SKELETON_DEGREE_MAP[skeletonId]
  const decorations: T_CompactDecorations = {}
  let hasAnyDecoration = false

  for (const deg of CHORD_DEGREES) {
    const baseVal = baseMap[deg]
    const curVal = panel[deg]
    const key = `${deg}` as `${T_ChordIntervalNum}`

    if (isNotNil(baseVal)) {
      if (isNil(curVal)) {
        decorations[key] = "omit"
        hasAnyDecoration = true
      } else if (curVal !== baseVal) {
        decorations[key] = curVal
        hasAnyDecoration = true
      }
    } else if (isNotNil(curVal)) {
      decorations[key] = curVal
      hasAnyDecoration = true
    }
  }

  return {
    skeletonId,
    triadSkeletonId: SKELETON_TO_TRIAD_MAP[skeletonId],
    isSkeleton: !hasAnyDecoration,
    decorations,
  }
}

/**
 * 从编译展开后的 intervalList 推导骨架与装饰分解（编译期与图鉴共用）
 */
export function deriveSkeleton(
  intervalList: [T_IntervalType, number][],
): I_SkeletonDecomposition {
  const panel: Partial<Record<number, T_IntervalType>> = {}
  for (const [intervalType, degree] of intervalList) {
    panel[degree] = intervalType
  }
  return decomposeIntervalPanel(panel, "maj3")
}

/**
 * 生成 (skeletonId, decorations) 的唯一确定性哈希键，用于 O(1) 逆查内部 97 词典
 */
export function serializeSkeletonDecorationKey(
  skeletonId: T_SkeletonId,
  decorations: Partial<Record<number | string, T_DecorationValue | undefined>>,
): string {
  const parts: string[] = []
  for (const deg of CHORD_DEGREES) {
    const val = decorations[deg]
    const strVal = isString(val) ? val : decorations[`${deg}`]
    if (isString(strVal)) {
      parts.push(`${deg}:${strVal}`)
    }
  }
  return `${skeletonId}|${parts.join(",")}`
}
