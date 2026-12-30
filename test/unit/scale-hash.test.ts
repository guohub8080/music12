import { describe, it, expect } from "vitest"
import { findByScaleHash } from "@find/notes/findByScaleHash"

/**
 * scale-hash 测试（v6.0 精简第二层身份索引 + 1:N profileIds + 第三层惰性 spellings）
 */
describe("findByScaleHash", () => {
  it("C 大调音集 → 7 条唯一结构读法, 挂载全部 1:N profileIds 而不重复展开", () => {
    const r = findByScaleHash([0, 2, 4, 5, 7, 9, 11])
    expect(r).toHaveLength(7)
    const cmaj = r.find(x => x.scaleModeId === "NATURAL_MAJOR")
    expect(cmaj).toBeDefined()
    expect(cmaj!.profileIds).toEqual([
      "NATURAL_MAJOR",
      "IONIAN",
      "YA_YUE_ZHI",
      "QING_YUE_GONG",
    ])
    expect(cmaj!.profiles).toHaveLength(4)
  })

  it("黑键根音:同一读法第三层 spellings 给 D♭(5♭) 优先与 C♯(7♯) 并列", () => {
    const r = findByScaleHash([0, 1, 3, 5, 6, 8, 10])
    const maj = r.find(x => x.scaleModeId === "NATURAL_MAJOR")!
    expect(maj.spellings).toHaveLength(2)
    const [db, cs] = maj.spellings
    expect(db.rootStep).toBe("D")
    expect(db.rootAlter).toBe(-1)
    expect(db.keySignature).toBe(-5)
    expect(db.isTheoretical).toBe(false)
    expect(db.notes.map(n => [n.step, n.alter])).toEqual([
      ["D", -1],
      ["E", -1],
      ["F", 0],
      ["G", -1],
      ["A", -1],
      ["B", -1],
      ["C", 0],
    ])
    expect(cs.rootStep).toBe("C")
    expect(cs.rootAlter).toBe(1)
    expect(cs.keySignature).toBe(7)
    expect(cs.isTheoretical).toBe(true)
    expect(cs.enharmonicRoot).toEqual(["D", -1])
  })

  it("读法级理论调:C♯ Lydian 的 F𝄪 标记理论并建议 D♭", () => {
    const r = findByScaleHash([0, 1, 3, 5, 7, 8, 10])
    const lyd = r.find(x => x.scaleModeId === "LYDIAN")!
    const cs = lyd.spellings.find(s => s.rootStep === "C" && s.rootAlter === 1)!
    expect(cs.isTheoretical).toBe(true)
    expect(cs.notes.some(n => n.step === "F" && n.alter === 2)).toBe(true)
    expect(cs.enharmonicRoot).toEqual(["D", -1])
    const db = lyd.spellings.find(s => s.rootStep === "D" && s.rootAlter === -1)!
    expect(db.isTheoretical).toBe(false)
    expect(db.keySignature).toBe(-4)
  })

  it("C 和声小调:调号 -3 且 B♮ 为临时记号", () => {
    const r = findByScaleHash([0, 2, 3, 5, 7, 8, 11])
    const hm = r.find(x => x.scaleModeId === "HARMONIC_MINOR")!
    const [s] = hm.spellings
    expect(s.keySignature).toBe(-3)
    expect(s.accidentals).toEqual([["B", 0]])
    expect(s.notes.map(n => [n.step, n.alter])).toEqual([
      ["C", 0],
      ["D", 0],
      ["E", -1],
      ["F", 0],
      ["G", 0],
      ["A", -1],
      ["B", 0],
    ])
  })

  it("五声音集 → 5 条读法 (宫商角徵羽)", () => {
    const r = findByScaleHash([0, 2, 4, 7, 9])
    expect(r).toHaveLength(5)
    expect(r.map(x => x.scaleModeId)).toEqual(
      expect.arrayContaining(["GONG", "SHANG", "JUE", "ZHI", "YU"]),
    )
  })

  it("scaleModeIds 支持档案 ID 命中并切换 activeProfileId (IONIAN → NATURAL_MAJOR)", () => {
    const r = findByScaleHash([0, 2, 4, 5, 7, 9, 11], { scaleModeIds: ["IONIAN"] })
    expect(r).toHaveLength(1)
    expect(r[0].scaleModeId).toBe("NATURAL_MAJOR")
    expect(r[0].activeProfileId).toBe("IONIAN")
    expect(r[0].cnName).toBe("Ionian")
  })

  it("支持 7 档 scope 过滤与 excludeAsRoot", () => {
    const mm = findByScaleHash([0, 2, 4, 5, 7, 9, 11], { scope: "majorMinor" })
    expect(mm).toHaveLength(2)
    const noC = findByScaleHash([0, 2, 4, 5, 7, 9, 11], { excludeAsRoot: 0 })
    expect(noC.some(x => x.rootPianoKeyId === 0)).toBe(false)
    expect(noC).toHaveLength(6)
  })

  it("非调式键集返回空数组(乱序等价)", () => {
    expect(findByScaleHash([0, 1, 2])).toEqual([])
    const a = findByScaleHash([7, 0, 4, 2, 9, 5, 11])
    const b = findByScaleHash([0, 2, 4, 5, 7, 9, 11])
    expect(a.map(x => x.scaleName)).toEqual(b.map(x => x.scaleName))
  })

  it("惰性 scale getter:实例音集与读法一致", () => {
    const [dorian] = findByScaleHash([0, 2, 4, 5, 7, 9, 11]).filter(
      x => x.scaleModeId === "DORIAN",
    )
    const scale = dorian.scale
    expect(scale.pianoKeyIds).toEqual(dorian.pianoKeyIds)
    expect(scale.pianoKeyIds[0]).toBe(2)
  })
})
