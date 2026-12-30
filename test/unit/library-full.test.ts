import { describe, it, expect } from "vitest"
import {
  getChordFormulaByTags,
  getChordFormulaMetaById,
  getAllChordFormulaMetaList,
  CHORD_FORMULA_ID,
} from "@chord-formula/index"
import {
  getScaleModeByTags,
  getScaleModeMetaById,
  getAllScaleModeMetaList,
  getAllScaleProfileList,
  getScaleProfiles,
  getScaleProfileById,
  resolveScaleModeId,
  SCALE_MODE_META_MAP,
} from "@scale-mode/index"
import {
  getIntervalDegreeByStep,
  isPureInterval,
  intervalSlide_145,
  intervalSlide_2367,
} from "@interval/index"
import { getUpwardPianoKeyGap, Note } from "@note/index"
import { findScaleByDegreePositions } from "@find/index"
import {
  getModeNameByModeKey,
  getModeTypeByModeKey,
  getIntervalListByModeKey,
  Scale,
} from "@scale/index"
import { getChordTransformByPianoKeyIds } from "@chord/index"
import { SemitoneRadix } from "@common/radix"
import { getNote, getChord, getScale, getInterval } from "@factory/index"
import { ScaleError } from "@common/processError/errorTypes"

describe("ChordFormula 模块 (97 公式 + baseKeyMask)", () => {
  it("getChordFormulaByTags 交集语义与全量 97 公式", () => {
    const altered = getChordFormulaByTags(["dom", "altered"])
    expect(altered.length).toBeGreaterThan(0)
    expect(altered.every(m => m.tags.includes("dom") && m.tags.includes("altered"))).toBe(true)
    expect(altered.map(m => m.chordFormulaId)).toContain("dom7b9")
    expect(getChordFormulaByTags(["dim"]).map(m => m.chordFormulaId)).toEqual(
      expect.arrayContaining(["dim3", "dim7"]),
    )
    expect(getChordFormulaByTags([])).toHaveLength(97)
  })

  it("getChordFormulaMetaById / getAllChordFormulaMetaList / CHORD_FORMULA_ID", () => {
    const maj3 = getChordFormulaMetaById("maj3")
    expect(maj3.semitonesList).toEqual([4, 7])
    expect(maj3.baseKeyMask).toBe(0x091)
    expect(maj3.notesNum).toBe(3)

    const all = getAllChordFormulaMetaList()
    expect(all).toHaveLength(97)
    expect(all.every(m => Array.isArray(m.tags) && m.tags.length > 0 && m.baseKeyMask > 0)).toBe(true)

    const ids = CHORD_FORMULA_ID as Record<string, string>
    expect(ids["maj3"]).toBe("maj3")
    expect(ids["maj3b5"]).toBe("maj3b5")
    expect(Object.keys(ids)).toHaveLength(97)
  })
})

describe("ScaleMode 模块 (45 唯一结构 + 63 文化角色档案)", () => {
  it("getScaleModeByTags: melodic-minor 7 成员与五声缺度标签", () => {
    const mm = getScaleModeByTags(["melodic-minor"])
    expect(mm).toHaveLength(7)
    expect(mm.map(m => m.scaleModeId)).toContain("ALTERED")
    expect(mm.map(m => m.scaleModeId)).toContain("MELODIC_MAJOR_DESCENDING")

    const sharp4 = getScaleModeByTags(["#4", "heptatonic"])
    expect(sharp4.map(m => m.scaleModeId)).toContain("LYDIAN")
    expect(sharp4.every(m => m.tags.includes("#4"))).toBe(true)

    expect(getScaleModeByTags(["pentatonic", "no4", "no7"]).map(m => m.scaleModeId)).toEqual(["GONG"])
    expect(getScaleModeByTags(["pentatonic", "no3", "no6"]).map(m => m.scaleModeId)).toEqual(["SHANG"])
    expect(getScaleModeByTags(["pentatonic", "no2", "no5"]).map(m => m.scaleModeId)).toEqual(["JUE"])
    expect(getScaleModeByTags(["pentatonic", "no3", "no7"]).map(m => m.scaleModeId)).toEqual(["ZHI"])
    expect(getScaleModeByTags(["pentatonic", "no2", "no6"]).map(m => m.scaleModeId)).toEqual(["YU"])
    expect(getScaleModeByTags(["pentatonic"])).toHaveLength(5)
  })

  it("getScaleModeMetaById: ALTERED 7 槽结构 + PROMETHEUS Forte 6-34A", () => {
    const altered = getScaleModeMetaById("ALTERED")
    expect(altered.tonicQuality).toBe("halfdim7")
    expect(altered.degreeSemitones).toEqual([0, 1, 3, 4, 6, 8, 10])
    expect(altered.forte).toBe("7-34")

    const prom = getScaleModeMetaById("PROMETHEUS")
    expect(prom.forte).toBe("6-34A")
    expect(prom.notesNum).toBe(6)
    expect(prom.degreeSemitones).toEqual([0, 2, 4, 6, null, 9, 10])
  })

  it("45 唯一结构 + 63 档案卡 1:N 映射与 resolveScaleModeId", () => {
    const allModes = getAllScaleModeMetaList()
    expect(allModes).toHaveLength(45)
    expect(getAllScaleProfileList()).toHaveLength(63)

    expect(resolveScaleModeId("IONIAN")).toBe("NATURAL_MAJOR")
    expect(resolveScaleModeId("YA_YUE_YU")).toBe("DORIAN")
    expect(resolveScaleModeId("MIXOLYDIAN_FLAT6")).toBe("MELODIC_MAJOR_DESCENDING")
    expect(resolveScaleModeId("MELODIC_MINOR")).toBe("MELODIC_MINOR_ASCENDING")

    expect(SCALE_MODE_META_MAP.NATURAL_MAJOR.profileIds).toEqual([
      "NATURAL_MAJOR",
      "IONIAN",
      "YA_YUE_ZHI",
      "QING_YUE_GONG",
    ])
    expect(getScaleProfiles("DORIAN").map(p => p.profileId)).toEqual([
      "DORIAN",
      "YA_YUE_YU",
      "QING_YUE_SHANG",
      "YAN_YUE_ZHI",
    ])
    expect(getScaleProfileById("QING_YUE_GONG").degrees[4]).toEqual({
      role: "passing",
      label: "清角",
      tendencyTo: 3,
    })
  })
})

describe("Interval 模块补全", () => {
  it("getIntervalDegreeByStep / isPureInterval / intervalSlide", () => {
    expect(getIntervalDegreeByStep("C", "G")).toBe(5)
    expect(getIntervalDegreeByStep("A", "C")).toBe(3)
    expect(getIntervalDegreeByStep("C", "C")).toBe(1)

    for (const d of [1, 4, 5, 8, 11, 15]) expect(isPureInterval(d), `度${d}`).toBe(true)
    for (const d of [2, 3, 6, 7, 9, 13]) expect(isPureInterval(d), `度${d}`).toBe(false)
    expect(() => isPureInterval(0)).toThrow()

    expect(intervalSlide_145("p", 1)).toBe("aug")
    expect(intervalSlide_145("p", -1)).toBe("dim")
    expect(() => intervalSlide_145("aug+", 1)).toThrow()
    expect(() => intervalSlide_145("dim-", -1)).toThrow()

    expect(intervalSlide_2367("maj", 1)).toBe("aug")
    expect(intervalSlide_2367("maj", -1)).toBe("min")
    expect(intervalSlide_2367("min", -1)).toBe("dim")
    expect(() => intervalSlide_2367("aug+", 1)).toThrow()
  })
})

describe("Note 模块补全", () => {
  it("getUpwardPianoKeyGap", () => {
    expect(getUpwardPianoKeyGap(0, 4)).toBe(4)
    expect(getUpwardPianoKeyGap(0, 11)).toBe(11)
    expect(getUpwardPianoKeyGap(5, 0)).toBe(7)
    expect(getUpwardPianoKeyGap(3, 3)).toBe(0)
  })
})

describe("Find 模块补全 (度位约束 + rootPianoKeyId 正名)", () => {
  it("findScaleByDegreePositions 返回正名 rootPianoKeyId 与 profileIds", () => {
    const r = findScaleByDegreePositions([
      { pianoKeyId: 0, as: 1 },
      { pianoKeyId: 4, as: 3 },
    ])
    expect(r.length).toBeGreaterThan(0)
    expect(r.some(x => x.scaleModeId === "NATURAL_MAJOR" && x.rootPianoKeyId === 0)).toBe(true)
    expect(r.some(x => x.scaleModeId === "LYDIAN" && x.rootPianoKeyId === 0)).toBe(true)

    const minorOnly = findScaleByDegreePositions([
      { pianoKeyId: 0, as: 1 },
      { pianoKeyId: 3, as: 3 },
    ])
    expect(minorOnly.some(x => x.scaleModeId === "NATURAL_MINOR")).toBe(true)
    expect(minorOnly.some(x => x.scaleModeId === "NATURAL_MAJOR")).toBe(false)

    const compound = findScaleByDegreePositions([
      { pianoKeyId: 0, as: 1 },
      { pianoKeyId: 4, as: 10 },
    ])
    expect(compound.some(x => x.scaleModeId === "NATURAL_MAJOR")).toBe(true)
  })
})

describe("Scale 模块补全 (modeKey 查询系)", () => {
  it("getModeNameByModeKey / getModeTypeByModeKey / getIntervalListByModeKey", () => {
    expect(getModeNameByModeKey("NATURAL_MAJOR")).toBe("自然大调")
    expect(getModeNameByModeKey("IONIAN")).toBe("Ionian")
    expect(getModeTypeByModeKey("NATURAL_MAJOR")).toBe("major")
    expect(getModeTypeByModeKey("LOCRIAN")).toBe("halfdim7")
    expect(getModeTypeByModeKey("ULTRA_LOCRIAN")).toBe("dim7")
    expect(getIntervalListByModeKey("NATURAL_MAJOR")).toEqual([
      ["maj", 2],
      ["maj", 3],
      ["p", 4],
      ["p", 5],
      ["maj", 6],
      ["maj", 7],
    ])
    expect(getIntervalListByModeKey("GONG")).toEqual([
      ["maj", 2],
      ["maj", 3],
      null,
      ["p", 5],
      ["maj", 6],
      null,
    ])
  })
})

describe("Chord 模块补全 (变换分析) & factory 四件套", () => {
  it("getChordTransformByPianoKeyIds: C7 缺 5 度 → omit 5", () => {
    const origin = {
      rootNotePianoKeyId: 0,
      notesPanel: {
        1: new Note("C", 0, 4),
        3: new Note("E", 0, 4),
        5: new Note("G", 0, 4),
        7: new Note("B", -1, 4),
      },
    }
    const r = getChordTransformByPianoKeyIds(origin as never, [60, 64, 70])
    expect(r.omit).toContain(5)
  })

  it("getNote / getInterval / getChord / getScale 入口一致", () => {
    const n = getNote("C", 0, 4)
    expect(`${n.step}${n.octave}`).toBe("C4")
    expect(getInterval("maj", 3).semitoneGap).toBe(4)
    expect(getChord("C", 0, "maj7").pianoKeyIds).toEqual([0, 4, 7, 11])
    expect(getScale("C", 0, "NATURAL_MAJOR").pianoKeyIds).toEqual([0, 2, 4, 5, 7, 9, 11])
  })
})

describe("第三层 ScaleSpelling 与 SemitoneRadix 对照验证", () => {
  it("SemitoneRadix 半音位置分解", () => {
    const sr = new SemitoneRadix(26)
    expect(sr.octave).toBe(2)
    expect(sr.location).toBe(2)
    expect(new SemitoneRadix(11).octave).toBe(0)
    expect(new SemitoneRadix(11).location).toBe(11)
  })

  it("第三层 Scale.getSpelling 替代旧 getAlterSum / getAlterTimesSum / getEqualRootNote", () => {
    expect(getScale("C", 0, "NATURAL_MAJOR").getSpelling("C").alterSum).toBe(0)
    expect(getScale("C", 0, "NATURAL_MINOR").getSpelling("C").alterSum).toBe(-3)
    expect(getScale("C", 0, "NATURAL_MINOR").getSpelling("C").alterDirectionSum).toBe(-3)
    expect(getScale("D", -1, "NATURAL_MAJOR").getSpelling("D").alterSum).toBe(-5)
    expect(getScale("E", -1, "NATURAL_MAJOR").getSpelling("E").alterSum).toBe(-3)
    expect(getScale("F", 1, "NATURAL_MAJOR").getSpelling("F").alterSum).toBe(6)

    const k1 = new Scale(1, "NATURAL_MAJOR")
    expect(k1.getSpelling("C").alterSum).toBe(7)
    expect(k1.getSpelling("D").alterSum).toBe(-5)
    expect(k1.getSpelling("C", 1).enharmonicRoot).toEqual(["D", -1])
    expect(k1.getSpelling("D", -1).enharmonicRoot).toBeNull()

    // 超 ≥3 重升降显式抛 ScaleError
    expect(() => new Scale(0, "LYDIAN_SHARP2_SHARP6").getSpelling("B", 1)).toThrow(ScaleError)
  })

  it("chord3/7OfDegreesList: 顺阶和弦全列表，五声缺度跳过", () => {
    const c = getScale("C", 0, "NATURAL_MAJOR")
    expect(c.chord3OfDegreesList).toEqual([
      "Cmaj3",
      "Dmin3",
      "Emin3",
      "Fmaj3",
      "Gmaj3",
      "Amin3",
      "Bdim3",
    ])
    expect(c.chord7OfDegreesList).toEqual([
      "Cmaj7",
      "Dmin7",
      "Emin7",
      "Fmaj7",
      "Gdom7",
      "Amin7",
      "Bhalfdim7",
    ])
    const gong = getScale("G", 0, "GONG")
    expect(gong.chord3OfDegreesList.length).toBeLessThan(7)
    expect(gong.chord3OfDegreesList.length).toBeGreaterThan(0)
  })
})
