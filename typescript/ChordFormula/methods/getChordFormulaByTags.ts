import { values } from "es-toolkit/compat"
import { CHORD_FORMULA_META_MAP } from "@chord-formula/static/CHORD_FORMULA_META_MAP"
import type { I_ChordFormulaMeta } from "@chord-formula/static/types"
import type { T_ChordTag } from "@chord-formula/static/deriveTags"

/**
 * 按标签获取内部 97 预置和弦图鉴（支持多标签交集；空数组返回全部 97 条）
 */
export const getChordFormulaByTags = (
  tags: T_ChordTag[],
): I_ChordFormulaMeta[] => {
  return values(CHORD_FORMULA_META_MAP).filter((meta) =>
    tags.every((tag) => meta.tags.includes(tag)),
  )
}
