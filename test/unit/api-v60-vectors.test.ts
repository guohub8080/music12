import { describe, expect, it } from "vitest"
import apiV60VectorsJson from "../vectors/api-v60-vectors.json"
import {
  findChordWeighted,
  formatChordDegree,
  formatChordSymbol,
  parseChordSymbol,
  scoreChroma,
  simplifyChord,
  type I_ChromaChordCandidate,
  type I_ChromaScoreConfig,
  type I_FormatChordInput,
  type I_FormatChordOptions,
  type I_FormatDegreeOptions,
  type I_KeyContext,
  type I_WeightedMidiNote,
  type T_SimplifyLevel,
} from "../../typescript"
import {
  executeChordSkeletonOps,
  type I_ApiV60Vector,
  type T_ChordSkeletonVectorOp,
} from "../../ts-dev/gen-vectors"

const vectors = apiV60VectorsJson as unknown as I_ApiV60Vector[]

const runVector = (vec: I_ApiV60Vector): unknown => {
  const inp = vec.input
  switch (vec.fn) {
    case "chordSkeleton":
      return executeChordSkeletonOps(
        inp.rootPianoKeyId as number,
        inp.skeletonId as string,
        (inp.ops as T_ChordSkeletonVectorOp[]) || [],
      )
    case "parseChordSymbol": {
      const p = parseChordSymbol(inp.symbol as string)
      return {
        raw: p.raw,
        kind: p.kind,
        rootStep: p.rootStep,
        rootAlter: p.rootAlter,
        rootPianoKeyId: p.rootPianoKeyId,
        bassStep: p.bassStep,
        bassAlter: p.bassAlter,
        bassPianoKeyId: p.bassPianoKeyId,
        skeletonId: p.skeletonId,
        formulaId: p.formulaId,
        pianoKeyIds: p.pianoKeyIds,
        dialect: p.dialect,
      }
    }
    case "formatChordSymbol":
      return formatChordSymbol(
        inp.chord as I_FormatChordInput,
        inp.options as I_FormatChordOptions | undefined,
      )
    case "simplifyChord":
      return simplifyChord(
        inp.chord as I_FormatChordInput,
        inp.level as T_SimplifyLevel,
      )
    case "formatChordDegree":
      return formatChordDegree(
        inp.chord as I_FormatChordInput,
        inp.keyContext as I_KeyContext,
        inp.options as I_FormatDegreeOptions | undefined,
      )
    case "scoreChroma":
      return scoreChroma(
        inp.chroma as number[],
        inp.config as I_ChromaScoreConfig | undefined,
      )
    case "findChordWeighted":
      return findChordWeighted(
        inp.notes as I_WeightedMidiNote[],
        inp.config as I_ChromaScoreConfig | undefined,
      )
  }
}

describe("api-v60-vectors.json 跨语言黄金测试向量全量回放校验", () => {
  it("向量总数 >= 120 且覆盖全部 7 类 v6.0 契约函数", () => {
    expect(vectors.length).toBeGreaterThanOrEqual(120)
    const fns = new Set(vectors.map((v) => v.fn))
    expect(fns).toEqual(
      new Set([
        "chordSkeleton",
        "parseChordSymbol",
        "formatChordSymbol",
        "simplifyChord",
        "formatChordDegree",
        "scoreChroma",
        "findChordWeighted",
      ]),
    )
  })

  for (const vec of vectors) {
    it(`[${vec.id}] ${vec.module}.${vec.fn}`, () => {
      if (vec.expectError) {
        expect(() => runVector(vec)).toThrow(vec.errorContains || "")
        return
      }

      const actual = runVector(vec)
      if (vec.fn === "scoreChroma" || vec.fn === "findChordWeighted") {
        const tol = vec.tolerance ?? 1e-6
        const actList = actual as I_ChromaChordCandidate[]
        const expList = vec.output as I_ChromaChordCandidate[]
        expect(actList).toHaveLength(expList.length)
        for (let i = 0; i < expList.length; i++) {
          const a = actList[i]
          const e = expList[i]
          expect(a.rootPianoKeyId).toBe(e.rootPianoKeyId)
          expect(a.skeletonId).toBe(e.skeletonId)
          expect(a.formulaId).toBe(e.formulaId)
          expect(a.notesNum).toBe(e.notesNum)
          expect(a.bassPianoKeyId).toBe(e.bassPianoKeyId)
          expect(Math.abs(a.score - e.score)).toBeLessThanOrEqual(tol)
          expect(
            Math.abs(a.matchedEnergy - e.matchedEnergy),
          ).toBeLessThanOrEqual(tol)
          expect(Math.abs(a.extraEnergy - e.extraEnergy)).toBeLessThanOrEqual(
            tol,
          )
          expect(Math.abs(a.coverage - e.coverage)).toBeLessThanOrEqual(tol)
        }
      } else {
        expect(actual).toEqual(vec.output)
      }
    })
  }
})
