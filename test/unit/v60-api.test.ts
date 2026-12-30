import { describe, expect, it } from "vitest"
import {
  CHORD_FORMULA_ID,
  Chord,
  SKELETON_IDS,
  TRIAD_SKELETON_IDS,
  findChordWeighted,
  formatChordDegree,
  formatChordSymbol,
  getAllChordFormulaMetaList,
  getChord,
  getChordFormulaByTags,
  isSkeletonId,
  isTriadSkeletonId,
  parseChordSymbol,
  parsedChordToChord,
  scoreChroma,
  simplifyChord,
  type I_KeyContext,
  type T_SkeletonId,
} from "../../typescript"
import { unpackFormulaToChord } from "@chord/cls/unpackFormulaToChord"
import { ChordError } from "@common/processError/errorTypes"

describe("v6.0 18 原子骨架 + 97 词典逆向双射模型", () => {
  it("SKELETON_IDS 精确 18 项、TRIAD_SKELETON_IDS 精确 6 项", () => {
    expect(SKELETON_IDS).toHaveLength(18)
    expect(TRIAD_SKELETON_IDS).toHaveLength(6)
    for (const id of TRIAD_SKELETON_IDS) {
      expect(isTriadSkeletonId(id)).toBe(true)
      expect(isSkeletonId(id)).toBe(true)
    }
  })

  it("新建入口 new Chord / getChord 仅接受 18 骨架，其余 79 条预置词典项一律拒绝", () => {
    const allMetas = getAllChordFormulaMetaList()
    expect(allMetas).toHaveLength(97)

    let skeletonCount = 0
    let hiddenCount = 0
    for (const meta of allMetas) {
      if (isSkeletonId(meta.chordFormulaId)) {
        skeletonCount++
        const c = new Chord(0, meta.chordFormulaId)
        expect(c.isSkeleton).toBe(true)
        expect(c.matchedFormulaId).toBe(meta.chordFormulaId)
      } else {
        hiddenCount++
        expect(() => new Chord(0, meta.chordFormulaId as never)).toThrow(
          ChordError,
        )
        expect(() => getChord("C", 0, meta.chordFormulaId as never)).toThrow(
          ChordError,
        )
      }
    }
    expect(skeletonCount).toBe(18)
    expect(hiddenCount).toBe(79)
  })

  it("全部 97 条内部词典项 (skeletonId, decorations) 100% 双射闭环与两级剥离", () => {
    const allMetas = getAllChordFormulaMetaList()
    for (const meta of allMetas) {
      const chord = unpackFormulaToChord(0, meta.chordFormulaId)
      expect(chord.skeletonId).toBe(meta.skeletonId)
      expect(chord.triadSkeletonId).toBe(meta.triadSkeletonId)
      expect(chord.isSkeleton).toBe(meta.isSkeleton)
      expect(chord.matchedFormulaId).toBe(meta.chordFormulaId)
      expect(chord.scoreSymbol).toBe(meta.scoreDisplay)
      expect(chord.cnName).toBe(meta.cnName)

      const skel = chord.toSkeleton()
      expect(skel.skeletonId).toBe(meta.skeletonId)
      expect(skel.isSkeleton).toBe(true)
      expect(skel.hasDecorations).toBe(false)
      expect(skel.matchedFormulaId).toBe(meta.skeletonId)

      const triad = chord.toTriadSkeleton()
      expect(triad.skeletonId).toBe(meta.triadSkeletonId)
      expect(triad.isSkeleton).toBe(true)
      expect(triad.matchedFormulaId).toBe(meta.triadSkeletonId)
    }
  })

  it("12 处规范化公式 ID 与 maj3b5/maj7 scoreDisplay 已生效，deriveTags 覆盖 maj3add2/min3add2", () => {
    expect(CHORD_FORMULA_ID.maj6).toBe("maj6")
    expect(CHORD_FORMULA_ID.min6).toBe("min6")
    expect(CHORD_FORMULA_ID.maj6add9).toBe("maj6add9")
    expect(CHORD_FORMULA_ID.min6add9).toBe("min6add9")
    expect(CHORD_FORMULA_ID.maj3add2).toBe("maj3add2")
    expect(CHORD_FORMULA_ID.min3add2).toBe("min3add2")
    expect(CHORD_FORMULA_ID["maj3add#11"]).toBe("maj3add#11")
    expect(CHORD_FORMULA_ID["min3add#11"]).toBe("min3add#11")
    expect(CHORD_FORMULA_ID.sus2add6).toBe("sus2add6")
    expect(CHORD_FORMULA_ID.sus4add6).toBe("sus4add6")
    expect(CHORD_FORMULA_ID.dom7add13).toBe("dom7add13")
    expect(CHORD_FORMULA_ID["maj7#5"]).toBe("maj7#5")

    const cb5 = new Chord(0, "maj3").set("b5")
    expect(cb5.matchedFormulaId).toBe("maj3b5")
    expect(cb5.scoreSymbol).toBe("(b5)")
    expect(cb5.toSkeleton().matchedFormulaId).toBe("maj3")

    const cmaj7 = new Chord(0, "maj7")
    expect(cmaj7.scoreSymbol).toBe("maj7")

    const addTagged = getChordFormulaByTags(["add"]).map((m) => m.chordFormulaId)
    expect(addTagged).toContain("maj3add2")
    expect(addTagged).toContain("min3add2")
  })

  it(".set / .ext / .unset / 表外和弦动态记谱（修复 b9/b13 动态括号后缀）", () => {
    // 顺序无关：.set("#11", 9) === .ext(9).set("#11")
    const a = new Chord(0, "maj7").set("#11", 9)
    const b = new Chord(0, "maj7").ext(9).set("#11")
    expect(a.matchedFormulaId).toBe("maj9#11")
    expect(b.matchedFormulaId).toBe("maj9#11")
    expect(a.pianoKeyIdsSorted).toEqual(b.pianoKeyIdsSorted)

    // .ext(13) 在 sus4 自动跳过 11 度，在 sus2 自动跳过 9 与 11 度
    const dom13sus4 = new Chord(0, "dom7sus4").ext(13)
    expect(dom13sus4.matchedFormulaId).toBe("dom13sus4")
    const maj13sus2 = new Chord(0, "maj7sus2").ext(13)
    expect(maj13sus2.matchedFormulaId).toBe("maj13sus2")

    // 三和弦调用 .ext() 报错
    expect(() => new Chord(0, "maj3").ext(9)).toThrow(ChordError)

    // 单次 .set() 同度数冲突报错
    expect(() => new Chord(0, "dom7").set("b9", "#9")).toThrow(ChordError)

    // 表外组合：min7 + 9 + b13（不在 97 词典内），动态记谱必须正确输出 b13 而非 add13
    const offMenu = new Chord(0, "min7").set(9, "b13")
    expect(offMenu.matchedFormulaId).toBeNull()
    expect(offMenu.skeletonId).toBe("min7")
    expect(offMenu.scoreSymbol).toBe("m7(add9;b13)")

    // unset 卸载 b13 后自动认亲回 min9
    offMenu.unset(13)
    expect(offMenu.matchedFormulaId).toBe("min9")
    expect(offMenu.scoreSymbol).toBe("m9")
  })
})

describe("v6.0 parseChordSymbol / parsedChordToChord / Chord.fromSymbol", () => {
  it("支持哨兵 N.C. / X 与 2 音强力和弦 C5 / Bb5", () => {
    const nc = parseChordSymbol("N.C.")
    expect(nc.kind).toBe("no_chord")
    expect(nc.dialect).toBe("sentinel")
    expect(parsedChordToChord(nc)).toBeNull()

    const unk = parseChordSymbol("X")
    expect(unk.kind).toBe("unknown")
    expect(parsedChordToChord(unk)).toBeNull()

    const bb5 = parseChordSymbol("Bb5")
    expect(bb5.kind).toBe("power")
    expect(bb5.rootStep).toBe("B")
    expect(bb5.rootAlter).toBe(-1)
    expect(bb5.rootPianoKeyId).toBe(10)
    expect(bb5.pianoKeyIds).toEqual([10, 5])
    expect(parsedChordToChord(bb5)).toBeNull()
    expect(() => Chord.fromSymbol("Bb5")).toThrow(ChordError)

    const bFlatFive = Chord.fromSymbol("B(b5)")
    expect(bFlatFive.rootPianoKeyId).toBe(11)
    expect(bFlatFive.matchedFormulaId).toBe("maj3b5")
  })

  it("支持 Harte / MIREX 方言与斜杠低音", () => {
    const h1 = parseChordSymbol("F#:min7/C#")
    expect(h1.dialect).toBe("harte")
    expect(h1.rootPianoKeyId).toBe(6)
    expect(h1.bassPianoKeyId).toBe(1)
    expect(h1.skeletonId).toBe("min7")
    expect(h1.formulaId).toBe("min7")

    const h2 = parseChordSymbol("G:maj(6)/5")
    expect(h2.rootPianoKeyId).toBe(7)
    expect(h2.bassPianoKeyId).toBe(2) // G 的纯五度 D = 2
    expect(h2.skeletonId).toBe("maj6")
    expect(h2.formulaId).toBe("maj6")

    const hPower = parseChordSymbol("A:(1,5)")
    expect(hPower.kind).toBe("power")
    expect(hPower.pianoKeyIds).toEqual([9, 4])
  })

  it("支持流行/爵士复杂写法、6/9 与 m/maj7 斜杠保护、表外括号修饰", () => {
    const c69 = Chord.fromSymbol("C6/9/G")
    expect(c69.matchedFormulaId).toBe("maj6add9")
    const p69 = parseChordSymbol("C6/9/G")
    expect(p69.bassPianoKeyId).toBe(7)

    const cmmaj7 = Chord.fromSymbol("Cm/maj7")
    expect(cmmaj7.matchedFormulaId).toBe("minmaj7")

    const off = parseChordSymbol("C7(b9,#11,omit5)")
    expect(off.skeletonId).toBe("dom7")
    expect(off.formulaId).toBeNull()
    expect(off.pianoKeyIds).toEqual([0, 4, 10, 1, 6])
  })

  it("全部 97 条内部词典 ID 与 scoreDisplay 均可由 Chord.fromSymbol 精确还原同一音集", () => {
    for (const meta of getAllChordFormulaMetaList()) {
      const expected = unpackFormulaToChord(0, meta.chordFormulaId)
      const byId = Chord.fromSymbol(`C${meta.chordFormulaId}`)
      expect(byId.pianoKeyIdsSorted, `ID C${meta.chordFormulaId}`).toEqual(
        expected.pianoKeyIdsSorted,
      )

      const byScore = Chord.fromSymbol(`C${meta.scoreDisplay}`)
      expect(
        byScore.pianoKeyIdsSorted,
        `scoreDisplay C${meta.scoreDisplay} (${meta.chordFormulaId})`,
      ).toEqual(expected.pianoKeyIdsSorted)
    }
  })

  it("模糊 alt 与非法输入显式抛 ChordError", () => {
    expect(() => parseChordSymbol("")).toThrow(ChordError)
    expect(() => parseChordSymbol("C7alt")).toThrow(ChordError)
    expect(() => parseChordSymbol("C:7(alt)")).toThrow(ChordError)
    expect(() => parseChordSymbol("Hmaj7")).toThrow(ChordError)
    expect(() => parseChordSymbol("C###")).toThrow(ChordError)
    expect(() => parseChordSymbol("C7(b9,#9)")).toThrow(ChordError)
  })
})

describe("v6.0 formatChordSymbol / simplifyChord / formatChordDegree", () => {
  it("formatChordSymbol 支持 mixed/sharp/flat/pianoKeySymbol、keyContext、qualityStyle 与 style", () => {
    const ebMaj7 = new Chord(3, "maj7")
    expect(formatChordSymbol(ebMaj7)).toBe("E♭maj7")
    expect(formatChordSymbol(ebMaj7, { prefer: "sharp" })).toBe("D♯maj7")
    expect(formatChordSymbol(ebMaj7, { qualityStyle: "short" })).toBe("E♭M7")
    expect(formatChordSymbol(ebMaj7, { qualityStyle: "jazz" })).toBe("E♭Δ7")
    expect(
      formatChordSymbol(ebMaj7, { qualityStyle: "jazz", style: "ascii" }),
    ).toBe("EbM7")

    // keyContext 调内拼写：F 大调键 10 -> B♭；G 大调键 6 -> F♯
    const fMaj: I_KeyContext = { tonicPianoKeyId: 5, mode: "major" }
    const gMaj: I_KeyContext = { tonicPianoKeyId: 7, mode: "major" }
    expect(formatChordSymbol(new Chord(10, "maj3"), { keyContext: fMaj })).toBe(
      "B♭",
    )
    expect(
      formatChordSymbol(new Chord(6, "halfdim7"), { keyContext: gMaj }),
    ).toBe("F♯ø")
    expect(
      formatChordSymbol(new Chord(6, "halfdim7"), {
        keyContext: gMaj,
        style: "ascii",
      }),
    ).toBe("F#m7b5")

    // 转位、transform、power5、special-set
    expect(
      formatChordSymbol({
        rootPianoKeyId: 0,
        formulaId: "maj7",
        transform: { omit: 5 },
        bassPianoKeyId: 4,
      }),
    ).toBe("Cmaj7(omit5)/E")
    expect(
      formatChordSymbol({ rootPianoKeyId: 10, formulaId: "power5" }),
    ).toBe("B♭5")
    expect(
      formatChordSymbol({
        rootPianoKeyId: 0,
        isChordFormula: false,
        cnName: "分叉三和弦",
      }),
    ).toBe("C·分叉三和弦")
  })

  it("simplifyChord 四档投影与 18 功能骨架 / 6 根基骨架严格对齐", () => {
    const input = {
      rootPianoKeyId: 0,
      formulaId: "maj13#11",
      transform: { omit: 5 },
      bassPianoKeyId: 4,
    }
    expect(simplifyChord(input, 0)).toEqual({
      rootPianoKeyId: 0,
      skeletonId: "maj7",
      formulaId: "maj13#11",
      transform: { omit: 5 },
      bassPianoKeyId: 4,
    })
    expect(simplifyChord(input, 1)).toEqual({
      rootPianoKeyId: 0,
      skeletonId: "maj7",
      formulaId: "maj7",
      transform: {},
      bassPianoKeyId: null,
    })
    expect(simplifyChord(input, 2)).toEqual({
      rootPianoKeyId: 0,
      skeletonId: "maj7",
      formulaId: "maj7",
      transform: {},
      bassPianoKeyId: null,
    })
    expect(simplifyChord(input, 3)).toEqual({
      rootPianoKeyId: 0,
      skeletonId: "maj3",
      formulaId: "maj3",
      transform: {},
      bassPianoKeyId: null,
    })

    // Level 1 保留五度变音与六和弦退化
    expect(simplifyChord({ rootPianoKeyId: 0, formulaId: "maj9#5" }, 1).formulaId).toBe("maj7#5")
    expect(simplifyChord({ rootPianoKeyId: 0, formulaId: "min9b5" }, 1).formulaId).toBe("halfdim7")
    expect(simplifyChord({ rootPianoKeyId: 0, formulaId: "maj6add9" }, 1).formulaId).toBe("maj6")
    expect(simplifyChord({ rootPianoKeyId: 0, formulaId: "min6add9" }, 1).formulaId).toBe("min6")
    expect(simplifyChord({ rootPianoKeyId: 0, formulaId: "dom9sus4" }, 1).formulaId).toBe("dom7sus4")
    expect(simplifyChord({ rootPianoKeyId: 0, formulaId: "maj3b5" }, 1).formulaId).toBe("maj3b5")
    expect(simplifyChord({ rootPianoKeyId: 0, formulaId: "maj3b5" }, 2).formulaId).toBe("maj3")
  })

  it("formatChordDegree 支持 Roman 与 Nashville、delta=6 三全音按性质分流、转位级数", () => {
    const cMaj: I_KeyContext = { tonicPianoKeyId: 0, mode: "major" }
    expect(
      formatChordDegree({ rootPianoKeyId: 0, formulaId: "maj3", bassPianoKeyId: 4 }, cMaj),
    ).toBe("I/3")
    expect(
      formatChordDegree(
        { rootPianoKeyId: 0, formulaId: "maj3", bassPianoKeyId: 4 },
        cMaj,
        { system: "nashville" },
      ),
    ).toBe("1/3")
    expect(formatChordDegree(new Chord(2, "min7"), cMaj)).toBe("ii7")
    expect(
      formatChordDegree(new Chord(2, "min7"), cMaj, { system: "nashville" }),
    ).toBe("2m7")
    expect(formatChordDegree(new Chord(2, "minmaj7"), cMaj)).toBe("iimaj7")
    expect(
      formatChordDegree(new Chord(2, "minmaj7"), cMaj, { qualityStyle: "short" }),
    ).toBe("iiM7")

    // delta = 6 三全音分流：F#ø -> ♯ivø，Gb7 -> ♭V7
    expect(formatChordDegree(new Chord(6, "halfdim7"), cMaj)).toBe("♯ivø")
    expect(formatChordDegree(new Chord(6, "dom7"), cMaj)).toBe("♭V7")
    expect(
      formatChordDegree(new Chord(6, "dom7"), cMaj, { system: "nashville" }),
    ).toBe("b57")
  })
})

describe("v6.0 scoreChroma / findChordWeighted 连续权重打分引擎", () => {
  it("2 音强力和弦 [60, 67] 首位命中 C power5", () => {
    const res = findChordWeighted([{ midi: 60 }, { midi: 67 }])
    expect(res.length).toBeGreaterThan(0)
    expect(res[0].rootPianoKeyId).toBe(0)
    expect(res[0].formulaId).toBe("power5")
    expect(res[0].skeletonId).toBeNull()
  })

  it("8 音带轻权重经过音/噪声窗口稳定命中 C maj3", () => {
    const res = findChordWeighted([
      { midi: 60, weight: 1.0 },
      { midi: 64, weight: 1.0 },
      { midi: 67, weight: 1.0 },
      { midi: 62, weight: 0.1 },
      { midi: 65, weight: 0.1 },
      { midi: 69, weight: 0.1 },
      { midi: 71, weight: 0.1 },
      { midi: 61, weight: 0.05 },
    ])
    expect(res[0].rootPianoKeyId).toBe(0)
    expect(res[0].formulaId).toBe("maj3")
    expect(res[0].skeletonId).toBe("maj3")
  })

  it("bassChroma 有效区分等音集 C6 与 Am7", () => {
    const chroma = [1, 0, 0, 0, 1, 0, 0, 1, 0, 1, 0, 0] // C E G A
    const cBass = [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0]
    const aBass = [0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0]

    const hitC = scoreChroma(chroma, { bassChroma: cBass, preset: "skeleton18" })
    expect(hitC[0].rootPianoKeyId).toBe(0)
    expect(hitC[0].formulaId).toBe("maj6")

    const hitA = scoreChroma(chroma, { bassChroma: aBass, preset: "skeleton18" })
    expect(hitA[0].rootPianoKeyId).toBe(9)
    expect(hitA[0].formulaId).toBe("min7")
  })

  it("全零向量与空 notes 返回 []，非法输入按契约抛错", () => {
    expect(scoreChroma(new Array<number>(12).fill(0))).toEqual([])
    expect(findChordWeighted([])).toEqual([])

    expect(() => scoreChroma([1, 2, 3])).toThrow(ChordError)
    expect(() =>
      scoreChroma([-0.1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0]),
    ).toThrow(ChordError)
    expect(() =>
      scoreChroma([1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0], { topK: 0 }),
    ).toThrow(RangeError)
    expect(() =>
      scoreChroma([1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0], {
        formulaIds: ["not_exists"],
      }),
    ).toThrow(ChordError)
    expect(() =>
      findChordWeighted([{ midi: 60, weight: 0 }]),
    ).toThrow(RangeError)
    expect(() =>
      findChordWeighted([{ midi: 60.5, weight: 1 }]),
    ).toThrow(ChordError)
  })

  it("skeleton18 预设仅返回 18 个原子骨架（不含 power5 当 includePowerChord=false）", () => {
    const chroma = [1, 0, 0.4, 0, 1, 0, 0.5, 1, 0, 0, 0, 1]
    const candidates = scoreChroma(chroma, {
      preset: "skeleton18",
      includePowerChord: false,
      topK: 20,
    })
    for (const c of candidates) {
      expect(isSkeletonId(c.formulaId as T_SkeletonId)).toBe(true)
    }
  })
})

describe("v6.0 全链路零胶水直通 (T_ChordDisplayTarget)", () => {
  it("parseChordSymbol / findChord / findNotesInChords / scoreChroma / simplifyChord 零转换直传格式化", async () => {
    const { findChord, findNotesInChords, Scale, spellingToNotes } = await import("../../typescript")

    // parseChordSymbol 直通（含斜杠低音与 N.C./X 哨兵）
    expect(formatChordSymbol(parseChordSymbol("G7/B"))).toBe("G7/B")
    expect(formatChordSymbol(parseChordSymbol("N.C."))).toBe("N.C.")
    expect(formatChordSymbol(parseChordSymbol("X"))).toBe("X")
    expect(formatChordDegree(parseChordSymbol("N.C."), { tonicPianoKeyId: 0, mode: "major" })).toBe("N.C.")
    expect(formatChordDegree(parseChordSymbol("X"), { tonicPianoKeyId: 0, mode: "major" })).toBe("X")
    expect(() => simplifyChord(parseChordSymbol("N.C."), 1)).toThrow(ChordError)
    expect(() => simplifyChord(parseChordSymbol("X"), 1)).toThrow(ChordError)

    // findChord 转位结果直通 formatChordSymbol → C/E
    const [invC] = findChord([64, 67, 72]).filter(
      (r): r is Extract<typeof r, { type: "chord" }> => r.type === "chord" && r.isExact,
    )
    expect(formatChordSymbol(invC)).toBe("C/E")
    expect(formatChordDegree(invC, { tonicPianoKeyId: 0, mode: "major" })).toBe("I/3")

    // findNotesInChords 结果直通 formatChordSymbol（保留完整 formulaId 如 C9 而非退化为 C7）
    const c9Hit = findNotesInChords(["C", "E", "D"], { scope: "all" }).find(
      r => r.rootPianoKeyId === 0 && r.formulaId === "dom9",
    )
    expect(c9Hit).toBeDefined()
    expect(formatChordSymbol(c9Hit!)).toBe("C9")

    // scoreChroma 候选结果直通 formatChordSymbol
    const [cMajHit] = scoreChroma([1, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0])
    expect(formatChordSymbol(cMajHit)).toBe("C")

    // simplifyChord 结果直通 formatChordSymbol（保留 Level 1 变音如 maj7#5）
    const lvl1 = simplifyChord({ rootPianoKeyId: 0, formulaId: "maj9#5" }, 1)
    expect(formatChordSymbol(lvl1)).toBe("Cmaj7#5")

    // 第三层 ChordSpelling 无 -0、spellingToNotes 精确八度
    const fmSp = new Chord(5, "min3").getPreferredSpelling()
    expect(Object.is(fmSp.notes[1].octaveOffset, 0)).toBe(true)
    expect(spellingToNotes(fmSp, 4).map(n => n.pitchValue)).toEqual([53, 56, 60])

    // 第三层 ScaleSpelling 白键 isNormal 防篡夺
    const bLyd = new Scale(11, "LYDIAN").getPreferredSpelling()
    expect(bLyd.rootStep).toBe("B")
    expect(bLyd.rootAlter).toBe(0)
  })
})

