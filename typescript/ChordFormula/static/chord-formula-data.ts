import { defaultTo, values } from "es-toolkit/compat"
import chordFormulasJson from "@static-data/chord-formulas.json"
import type { I_ChordFormulaMeta, T_ChordFormulaId } from "./types"
import {
  serializeSkeletonDecorationKey,
  type T_DecorationValue,
  type T_SkeletonId,
} from "./deriveSkeleton"

export const CHORD_FORMULA_META_MAP = chordFormulasJson as unknown as Record<
  string,
  I_ChordFormulaMeta
>

/**
 * (skeletonId, decorations) → 内部 97 词典 chordFormulaId 的 O(1) 逆向双射表
 */
export const SKELETON_DECORATION_TO_FORMULA_ID: Record<
  string,
  T_ChordFormulaId
> = (() => {
  const table: Record<string, T_ChordFormulaId> = {}
  for (const meta of values(CHORD_FORMULA_META_MAP)) {
    const key = serializeSkeletonDecorationKey(
      meta.skeletonId,
      defaultTo(meta.decorations, {}),
    )
    table[key] = meta.chordFormulaId
  }
  return table
})()

/**
 * 根据 (skeletonId, decorations) O(1) 逆查内部 97 词典，未命中返回 null
 */
export const matchChordFormulaBySkeleton = (
  skeletonId: T_SkeletonId,
  decorations: Partial<Record<number | string, T_DecorationValue | undefined>>,
): I_ChordFormulaMeta | null => {
  const key = serializeSkeletonDecorationKey(skeletonId, decorations)
  const id = SKELETON_DECORATION_TO_FORMULA_ID[key]
  return defaultTo(CHORD_FORMULA_META_MAP[id], null)
}
