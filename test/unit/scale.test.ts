import { describe, it, expect } from "vitest"
import {
  Scale,
  SCALE_MODE_GROUPS,
  SCALE_MODE_IDS,
  SCALE_PROFILE_IDS,
  type T_ScaleModeId,
} from "@scale"
import { ScaleError } from "@common/processError/errorTypes"
import { getScale } from "@factory/getScale"

const C_MAJOR = () => new Scale(0, "NATURAL_MAJOR")
const A_MINOR = () => new Scale(9, "NATURAL_MINOR")

describe("Scale 构造与第二层基础 getter", () => {
  it("C 大调音高集合、位掩码与档案挂载", () => {
    const c = C_MAJOR()
    expect(c.scaleModeId).toBe("NATURAL_MAJOR")
    expect(c.profileId).toBe("NATURAL_MAJOR")
    expect(c.pianoKeyIds).toEqual([0, 2, 4, 5, 7, 9, 11])
    expect(c.pianoKeyIdsSorted).toEqual([0, 2, 4, 5, 7, 9, 11])
    expect(c.keyMask).toBe(0xab5)
    expect(c.modeName).toBe("自然大调")
    expect(c.tonicQuality).toBe("major")
    expect(c.profiles.map(p => p.profileId)).toEqual([
      "NATURAL_MAJOR",
      "IONIAN",
      "YA_YUE_ZHI",
      "QING_YUE_GONG",
    ])
  })

  it("支持 63 档案 ID 与上下行便利别名构造", () => {
    const ion = new Scale(0, "IONIAN")
    expect(ion.scaleModeId).toBe("NATURAL_MAJOR")
    expect(ion.profileId).toBe("IONIAN")
    expect(ion.modeName).toBe("Ionian")

    const qyg = new Scale(0, "QING_YUE_GONG")
    expect(qyg.scaleModeId).toBe("NATURAL_MAJOR")
    expect(qyg.profileId).toBe("QING_YUE_GONG")
    expect(qyg.profile.degrees[4]).toEqual({
      role: "passing",
      label: "清角",
      tendencyTo: 3,
    })

    const mm = new Scale(0, "MELODIC_MINOR")
    expect(mm.scaleModeId).toBe("MELODIC_MINOR_ASCENDING")
  })

  it("degreeToPianoKeyId / pianoKeyIdToDegree / degreeAlterations", () => {
    const c = C_MAJOR()
    expect(c.degreeToPianoKeyId[1]).toBe(0)
    expect(c.degreeToPianoKeyId[3]).toBe(4)
    expect(c.degreeToPianoKeyId[7]).toBe(11)
    expect(c.pianoKeyIdToDegree[0]).toBe(1)
    expect(c.pianoKeyIdToDegree[1]).toBeNull()
    expect(c.pianoKeyIdToDegree[11]).toBe(7)
    expect(c.degreeAlterations).toEqual([0, 0, 0, 0, 0, 0, 0])
  })

  it("A 自然小调", () => {
    const a = A_MINOR()
    expect(a.pianoKeyIds).toEqual([9, 11, 0, 2, 4, 5, 7])
    expect(a.tonicQuality).toBe("minor")
  })
})

describe("Scale 第三层 ScaleSpelling 统计与拼写", () => {
  it("C 大调第三层全部自然音", () => {
    const sp = C_MAJOR().getPreferredSpelling()
    expect(sp.naturalNotesNum).toBe(7)
    expect(sp.alteredNotesNum).toBe(0)
    expect(sp.alterSum).toBe(0)
    expect(sp.isTheoretical).toBe(false)
  })

  it("A 和声小调有升 7 度 G♯", () => {
    const sp = new Scale(9, "HARMONIC_MINOR").getPreferredSpelling()
    expect(sp.alteredNotesNum).toBe(1)
    expect(sp.singleAlteredNum).toBe(1)
    expect(sp.degreeNotes[7]).toMatchObject({ step: "G", alter: 1 })
  })

  it("G♯ LYDIAN 合法理论调不抛错；A♯ WHOLE_TONE 与 G𝄪 LYDIAN 超 |alter|>=3 抛 ScaleError", () => {
    const gsLyd = new Scale(8, "LYDIAN").getSpelling("G", 1)
    expect(gsLyd.doubleAlteredNum).toBe(2)
    expect(gsLyd.alterSum).toBe(9)
    expect(gsLyd.isTheoretical).toBe(true)
    expect(gsLyd.enharmonicRoot).toEqual(["A", -1])

    expect(() => new Scale(10, "WHOLE_TONE").getSpelling("A", 1)).toThrow(ScaleError)
    expect(() => new Scale(9, "LYDIAN").getSpelling("G", 2)).toThrow(ScaleError)
  })
})

describe("Scale 第二层查询方法", () => {
  it("hasPianoKeyId / getDegreeByPianoKeyId / getDegreeAndAlter / getPianoKeyIdByDegree / getAlterByDegree", () => {
    const c = C_MAJOR()
    expect(c.hasPianoKeyId(0)).toBe(true)
    expect(c.hasPianoKeyId(1)).toBe(false)
    expect(c.getDegreeByPianoKeyId(4)).toBe(3)
    expect(c.getDegreeByPianoKeyId(1)).toBeNull()
    expect(c.getDegreeAndAlter(7)).toEqual({ degree: 5, alter: 0 })
    expect(c.getDegreeAndAlter(1)).toBeNull()
    expect(c.getPianoKeyIdByDegree(1)).toBe(0)
    expect(c.getPianoKeyIdByDegree(5)).toBe(7)
    expect(c.getAlterByDegree(3)).toBe(0)
    expect(c.getAlterByDegree(1)).toBe(0)
  })

  it("getNoteByIntervalNum 八度循环与五声缺度返回 null", () => {
    const c = C_MAJOR()
    expect(c.getNoteByIntervalNum(1)).toEqual({ pianoKeyId: 0, octave: 0 })
    expect(c.getNoteByIntervalNum(8)).toEqual({ pianoKeyId: 0, octave: 1 })
    expect(c.getNoteByIntervalNum(2)).toEqual({ pianoKeyId: 2, octave: 0 })
    const gong = new Scale(0, "GONG")
    expect(gong.getNoteByIntervalNum(4)).toBeNull()
  })
})

describe("Scale 顺阶和弦", () => {
  it("C 大调 1/5 级三和弦均为原位且 rootPianoKeyId 准确", () => {
    const c = C_MAJOR()
    const [i] = c.getScaleDegreeChord3(1)
    expect(i.rootPianoKeyId).toBe(0)
    expect(i.isRootPosition).toBe(true)
    const [v] = c.getScaleDegreeChord3(5)
    expect(v.rootPianoKeyId).toBe(7)
    expect(v.isRootPosition).toBe(true)
  })

  it("C 大调 7 级七和弦 = B 半减七（原位优先于转位 Dm6）", () => {
    const c = C_MAJOR()
    const chord = c.getScaleDegreeChord7(7)
    const first = chord[0]
    expect(first.rootPianoKeyId).toBe(11)
    expect(first.isRootPosition).toBe(true)
    expect(first.formulaId).toBe("halfdim7")
    expect(first.chord!.pianoKeyIdsSorted).toEqual([2, 5, 9, 11])
    const dm6 = chord.find(r => r.formulaId === "min6")
    expect(dm6).toBeDefined()
    expect(dm6!.isInversion).toBe(true)
  })

  it("调式和弦级数越界抛 RangeError；缺度抛 ScaleError", () => {
    const c = C_MAJOR()
    expect(() => c.getScaleDegreeChord3(0)).toThrow(RangeError)
    expect(() => c.getScaleDegreeChord3(8)).toThrow(RangeError)
    expect(() => c.getScaleDegreeChord7(0)).toThrow(RangeError)
    const gong = new Scale(0, "GONG")
    expect(() => gong.getScaleDegreeChord3(4)).toThrow(ScaleError)
  })
})

describe("Scale 五声调式", () => {
  it("宫调式只有 5 个音", () => {
    const gong = new Scale(0, "GONG")
    expect(gong.pianoKeyIds).toEqual([0, 2, 4, 7, 9])
    expect(() => gong.getScaleDegreeChord3(1)).not.toThrow()
    expect(() => gong.getScaleDegreeChord3(6)).not.toThrow()
    expect(() => gong.getScaleDegreeChord3(8)).toThrow(RangeError)
  })
})

describe("Scale 错误边界与 getScale 工厂", () => {
  it("rootPianoKeyId 越界抛 RangeError；无效 mode 抛 ScaleError；缺度抛 ScaleError", () => {
    expect(() => new Scale(-1, "NATURAL_MAJOR")).toThrow(RangeError)
    expect(() => new Scale(12, "NATURAL_MAJOR")).toThrow(RangeError)
    expect(() => new Scale(0, "BOGUS_MODE" as T_ScaleModeId)).toThrow(ScaleError)
    expect(() => C_MAJOR().getPianoKeyIdByDegree(0)).toThrow(ScaleError)
  })

  it("getScale 大小写不敏感且支持 63 档案", () => {
    expect(getScale("C", 0, "natural_major").pianoKeyIds).toEqual([0, 2, 4, 5, 7, 9, 11])
    expect(getScale("D", 0, "ya_yue_yu").scaleModeId).toBe("DORIAN")
    expect(() => getScale("H", 0, "NATURAL_MAJOR")).toThrow()
    expect(() => getScale("C", 0, "BOGUS")).toThrow()
  })
})

describe("SCALE_MODE_GROUPS 漂移防线 (45 唯一结构 + 63 档案)", () => {
  it("45 唯一结构与 SCALE_MODE_GROUPS 100% 精确划分且零重复；总档案数 63", () => {
    expect(SCALE_MODE_IDS).toHaveLength(45)
    expect(SCALE_PROFILE_IDS).toHaveLength(63)
    const grouped = Object.values(SCALE_MODE_GROUPS).flat() as string[]
    expect(SCALE_MODE_IDS.filter(id => !grouped.includes(id))).toEqual([])
    expect(grouped.filter(id => !SCALE_MODE_IDS.includes(id as T_ScaleModeId))).toEqual([])
    expect(grouped.filter((x, i) => grouped.indexOf(x) !== i)).toEqual([])
  })
})
