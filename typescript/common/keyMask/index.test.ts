import { describe, it, expect } from "vitest"
import { values } from "es-toolkit/compat"
import {
  keyMaskFromIds,
  idsFromKeyMask,
  rotate,
  isSubsetOf,
  popcount,
  canonicalForm,
  maskDistance,
  FORMULA_PATTERNS,
  transposeFamily,
} from "@common/keyMask"
import { CHORD_FORMULA_META_MAP } from "@chord-formula/static/chord-formula-data"

describe("KeyMask 基础位运算", () => {
  it("音集 ↔ mask 往返", () => {
    expect(keyMaskFromIds([0, 4, 7])).toBe(0b10010001)
    expect(idsFromKeyMask(0b10010001)).toEqual([0, 4, 7])
    expect(idsFromKeyMask(keyMaskFromIds([3, 7, 10, 2]))).toEqual([2, 3, 7, 10])
  })

  it("rotate = 移调,{0,4,7}+5 → {5,9,0}", () => {
    expect(
      idsFromKeyMask(rotate(keyMaskFromIds([0, 4, 7]), 5)).sort(
        (a, b) => a - b,
      ),
    ).toEqual([0, 5, 9])
  })

  it("rotate 回卷:12 次回原位", () => {
    const m = keyMaskFromIds([1, 5, 6, 11])
    expect(rotate(m, 12)).toBe(m)
    expect(rotate(rotate(m, 7), 5)).toBe(m)
  })

  it("子集判断", () => {
    expect(
      isSubsetOf(keyMaskFromIds([0, 4]), keyMaskFromIds([0, 4, 7])),
    ).toBe(true)
    expect(
      isSubsetOf(keyMaskFromIds([0, 4, 11]), keyMaskFromIds([0, 4, 7])),
    ).toBe(false)
  })

  it("popcount / maskDistance", () => {
    expect(popcount(0b10010001)).toBe(3)
    expect(
      maskDistance(keyMaskFromIds([0, 4, 7]), keyMaskFromIds([0, 4, 7])),
    ).toBe(0)
    expect(
      maskDistance(keyMaskFromIds([0, 4, 7]), keyMaskFromIds([0, 4, 7, 10])),
    ).toBe(1)
    expect(
      maskDistance(keyMaskFromIds([0, 4, 7]), keyMaskFromIds([0, 4, 6])),
    ).toBe(2)
  })

  it("canonicalForm:移调等价类指纹相同", () => {
    expect(canonicalForm(keyMaskFromIds([0, 4, 7]))).toBe(
      canonicalForm(keyMaskFromIds([5, 9, 0])),
    )
    expect(canonicalForm(keyMaskFromIds([0, 4, 7]))).toBe(
      keyMaskFromIds([0, 4, 7]),
    )
  })
})

describe("公式 pattern 表与转位族", () => {
  it("97 个 pattern 与 baseKeyMask 一致", () => {
    expect(FORMULA_PATTERNS.length).toBe(97)
    const maj3 = FORMULA_PATTERNS.find(p => p.chordFormulaId === "maj3")!
    expect(maj3.mask).toBe(0b10010001)
    for (const p of FORMULA_PATTERNS) {
      expect(p.mask).toBe(CHORD_FORMULA_META_MAP[p.chordFormulaId].baseKeyMask)
    }
  })

  it("transposeFamily:C 大三 → maj3@0", () => {
    const f = transposeFamily([0, 4, 7])
    expect(f).toEqual([{ chordFormulaId: "maj3", root: 0 }])
  })

  it("transposeFamily:C6/Am7 等和弦双命中", () => {
    const f = transposeFamily([0, 4, 7, 9])
    expect(f).toContainEqual({ chordFormulaId: "maj6", root: 0 })
    expect(f).toContainEqual({ chordFormulaId: "min7", root: 9 })
  })

  it("transposeFamily:任意根的大三都归一化命中", () => {
    for (let root = 0; root < 12; root++) {
      const f = transposeFamily([root % 12, (root + 4) % 12, (root + 7) % 12])
      expect(f).toContainEqual({ chordFormulaId: "maj3", root })
    }
  })

  it("与 97×12 baseKeyMask 旋转全量对拍:1164 个实例的音集全部可由 pattern+根 复现", () => {
    const allMetas = values(CHORD_FORMULA_META_MAP)
    const validSet = new Set<string>()
    for (const meta of allMetas) {
      for (let root = 0; root < 12; root++) {
        validSet.add(`${meta.chordFormulaId}@${root}`)
        const keys = idsFromKeyMask(rotate(meta.baseKeyMask, root))
        const family = transposeFamily(keys)
        const hit = family.some(
          m => m.chordFormulaId === meta.chordFormulaId && m.root === root,
        )
        expect(
          hit,
          `${meta.chordFormulaId}@${root} 未被移位查询命中`,
        ).toBe(true)
      }
    }
    for (const meta of allMetas) {
      for (let root = 0; root < 12; root++) {
        const keys = idsFromKeyMask(rotate(meta.baseKeyMask, root))
        for (const m of transposeFamily(keys)) {
          expect(
            validSet.has(`${m.chordFormulaId}@${m.root}`),
            `${m.chordFormulaId}@${m.root} 是幻觉`,
          ).toBe(true)
        }
      }
    }
  })
})
