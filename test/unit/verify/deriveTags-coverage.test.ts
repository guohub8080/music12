import { describe, it, expect } from "vitest"
import { deriveTags } from "@chord-formula/static/deriveTags"
import { CHORD_FORMULA_META_MAP } from "@chord-formula/static/CHORD_FORMULA_META_MAP"

/**
 * 全量覆盖率验证：对 88 个公式跑 deriveTags，确保 0 遗漏、0 异常
 */
describe("deriveTags 全量覆盖率", () => {
  const allFormulas = Object.entries(CHORD_FORMULA_META_MAP)

  it("所有公式都能算出至少一个标签（0 遗漏）", () => {
    const noTags: string[] = []
    for (const [id, meta] of allFormulas) {
      const tags = deriveTags(meta.intervalList)
      if (tags.length === 0) noTags.push(id)
    }
    expect(noTags).toEqual([])
  })

  it("所有公式都有家族标签（chordN 或 sus）", () => {
    const validFamilies = ["chord3", "chord7", "chord9", "chord11", "chord13", "sus"]
    const missing: string[] = []
    for (const [id, meta] of allFormulas) {
      const tags = deriveTags(meta.intervalList)
      if (!tags.some(t => validFamilies.includes(t))) missing.push(id)
    }
    expect(missing).toEqual([])
  })

  it("家族分布符合预期（6 个家族，chord11 最少 11 个，chord9 最多 21 个）", () => {
    const families: Record<string, number> = {}
    for (const [, meta] of allFormulas) {
      const tags = deriveTags(meta.intervalList)
      const family = tags[0]
      families[family] = (families[family] || 0) + 1
    }
    // 总数必须是 97(7 P2 批次:88 + 9 新公式)
    // 分布:chord3 17 / chord7 20 / sus 14 / chord9 21 / chord11 11 / chord13 14
    const total = Object.values(families).reduce((a, b) => a + b, 0)
    expect(total).toBe(97)
    expect(families["chord3"]).toBe(17)
    expect(families["chord7"]).toBe(20)
    expect(families["sus"]).toBe(14)
    expect(families["chord9"]).toBe(21)
    expect(families["chord11"]).toBe(11)
    expect(families["chord13"]).toBe(14)
    // 应该正好 6 个家族
    expect(Object.keys(families).sort()).toEqual(
      ["chord11", "chord13", "chord3", "chord7", "chord9", "sus"],
    )
  })
})
