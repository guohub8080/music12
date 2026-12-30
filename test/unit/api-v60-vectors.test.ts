import { describe, expect, it } from "vitest"
import apiV60VectorsJson from "../vectors/api-v60-vectors.json"
import {
  findChord,
  findChordWeighted,
  findNotesInChords,
  findNotesInScales,
  formatChordDegree,
  formatChordSymbol,
  getScaleProfileById,
  getScaleProfiles,
  parseChordSymbol,
  resolveScaleModeId,
  scoreChroma,
  simplifyChord,
  type I_ChromaChordCandidate,
  type I_ChromaScoreConfig,
  type I_FindChordConfig,
  type I_FindNotesInChordsOptions,
  type I_FindNotesInScalesOptions,
  type I_FormatChordInput,
  type I_FormatChordOptions,
  type I_FormatDegreeOptions,
  type I_KeyContext,
  type I_WeightedMidiNote,
  type T_PianoKeyInput,
  type T_SimplifyLevel,
} from "../../typescript"
import {
  executeChordSkeletonOps,
  executeChordSpelling,
  executeScaleSpelling,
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
    case "chordSpelling":
      return executeChordSpelling(inp as Parameters<typeof executeChordSpelling>[0])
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
    case "scaleProfile": {
      if (typeof inp.alias === "string") {
        return { resolvedModeId: resolveScaleModeId(inp.alias) }
      }
      const p = getScaleProfileById(inp.profileId as string)
      return {
        profileId: p.profileId,
        canonicalModeId: p.canonicalModeId,
        cnName: p.cnName,
        system: p.system,
        ascendingModeId: p.ascendingModeId ?? null,
        descendingModeId: p.descendingModeId ?? null,
        degrees: p.degrees,
        siblingProfileIds: getScaleProfiles(p.canonicalModeId).map(x => x.profileId),
      }
    }
    case "scaleSpelling":
      return executeScaleSpelling(inp as Parameters<typeof executeScaleSpelling>[0])
    case "findChord":
      return findChord(
        inp.midiPitchList as number[],
        inp.config as I_FindChordConfig | undefined,
      ).map(r =>
        r.type === "chord"
          ? {
              type: r.type,
              rootPianoKeyId: r.rootPianoKeyId,
              rootPianoKeySymbol: r.rootPianoKeySymbol,
              bassPianoKeyId: r.bassPianoKeyId,
              isRootPosition: r.isRootPosition,
              isInversion: r.isInversion,
              formulaId: r.formulaId,
              isChordFormula: r.isChordFormula,
              chordName: r.chordName,
              isExact: r.isExact,
              cost: r.cost,
              tier: r.tier,
            }
          : r,
      )
    case "findNotesInChords":
      return findNotesInChords(
        inp.notes as T_PianoKeyInput | T_PianoKeyInput[],
        inp.options as I_FindNotesInChordsOptions | undefined,
      ).map(r => ({
        rootPianoKeyId: r.rootPianoKeyId,
        rootPianoKeySymbol: r.rootPianoKeySymbol,
        formulaId: r.formulaId,
        skeletonId: r.skeletonId,
        triadSkeletonId: r.triadSkeletonId,
        chordName: r.chordName,
        matchedNotes: r.matchedNotes,
      }))
    case "findNotesInScales":
      return findNotesInScales(
        inp.notes as T_PianoKeyInput | T_PianoKeyInput[],
        inp.options as I_FindNotesInScalesOptions | undefined,
      ).map(r => ({
        rootPianoKeyId: r.rootPianoKeyId,
        rootPianoKeySymbol: r.rootPianoKeySymbol,
        scaleModeId: r.scaleModeId,
        activeProfileId: r.activeProfileId,
        cnName: r.cnName,
        scaleName: r.scaleName,
        profileIds: r.profileIds,
        matchedNotes: r.matchedNotes,
      }))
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
  it("向量总数 >= 120 且覆盖全部 13 类 v6.0 契约函数", () => {
    expect(vectors.length).toBeGreaterThanOrEqual(120)
    const fns = new Set(vectors.map(v => v.fn))
    expect(fns).toEqual(
      new Set([
        "chordSkeleton",
        "chordSpelling",
        "parseChordSymbol",
        "scaleProfile",
        "scaleSpelling",
        "findChord",
        "findNotesInChords",
        "findNotesInScales",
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
          expect(Math.abs(a.matchedEnergy - e.matchedEnergy)).toBeLessThanOrEqual(tol)
          expect(Math.abs(a.extraEnergy - e.extraEnergy)).toBeLessThanOrEqual(tol)
          expect(Math.abs(a.coverage - e.coverage)).toBeLessThanOrEqual(tol)
        }
      } else {
        expect(actual).toEqual(vec.output)
      }
    })
  }
})
