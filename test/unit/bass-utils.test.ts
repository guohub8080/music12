import { describe, it, expect } from "vitest"
import { findChord as findChordRaw } from "@find/index"
import { getBassPianoKeyId, isInversion, slashDisplay } from "@find/index"

// 与 find.test.ts 同款包装:过滤出 type==="chord" 分支(set 读法也是 type:"chord")
const findChord = (midi: number[]) =>
  findChordRaw(midi).filter((x): x is Extract<typeof x, { type: "chord" }> => x.type === "chord")

/**
 * bass 便利层测试(P4,纯函数输出层——spec/10 P4 / spec/06 §1.5)
 *
 * 语义: bass = 实际发音列表最低音的音高类;转位 = bass ≠ 读法根音。
 * 与 isRootPosition 正交(后者只回声「是否指定 rootNoteLocation」)。
 */
describe("getBassPianoKeyId", () => {
  it("最低音取音高类:[64,67,72] 的 bass 是 E", () => {
    expect(getBassPianoKeyId([64, 67, 72])).toBe(4)
  })

  it("根音位:[60,64,67] 的 bass 是 C", () => {
    expect(getBassPianoKeyId([60, 64, 67])).toBe(0)
  })

  it("跨八度重复音仍取全局最低:[59,60,64,67] 的 bass 是 B(11)", () => {
    expect(getBassPianoKeyId([59, 60, 64, 67])).toBe(11)
  })

  it("纯输出工具不设 3 音门槛:单音也有 bass", () => {
    expect(getBassPianoKeyId([70])).toBe(10)
  })

  it("负 MIDI 非负正模:[-1, 3, 6] 的 bass 是 11 (B)", () => {
    expect(getBassPianoKeyId([-1, 3, 6])).toBe(11)
    expect(getBassPianoKeyId([-13, -10, -7, -4])).toBe(11)
  })

  it("防御:空数组与非数组抛错", () => {
    expect(() => getBassPianoKeyId([])).toThrow()
    // @ts-expect-error 故意传非数组
    expect(() => getBassPianoKeyId("60")).toThrow()
  })
})

describe("isInversion", () => {
  it("E 低音的 C 三和弦是转位", () => {
    const [reading] = findChord([64, 67, 72]).filter(r => r.isExact && r.isChordFormula)
    expect(isInversion(reading, [64, 67, 72])).toBe(true)
    expect(reading.isInversion).toBe(true)
    expect(reading.isRootPosition).toBe(false)
    expect(reading.bassPianoKeyId).toBe(4)
  })

  it("根音位不是转位", () => {
    const [reading] = findChord([60, 64, 67]).filter(r => r.isExact && r.isChordFormula)
    expect(isInversion(reading, [60, 64, 67])).toBe(false)
    expect(reading.isRootPosition).toBe(true)
    expect(reading.isInversion).toBe(false)
  })

  it("同键集不同读法各自判断:C6 读法与 Am7 读法对同一列表", () => {
    // A 低音的 C6/Am7 等和弦:对 Am7 读法是原位,对 C6 读法是转位
    const readings = findChord([69, 72, 76, 79])
    const am7 = readings.find(r => r.formulaId === "min7" && r.rootPianoKeyId === 9)
    const c6 = readings.find(r => r.formulaId === "maj6" && r.rootPianoKeyId === 0)
    expect(isInversion(am7!, [69, 72, 76, 79])).toBe(false)
    expect(am7!.isRootPosition).toBe(true)
    expect(isInversion(c6!, [69, 72, 76, 79])).toBe(true)
    expect(c6!.isRootPosition).toBe(false)
  })
})

describe("slashDisplay", () => {
  it("C/E:转位加「/低音」尾巴(maj3 的 scoreDisplay 为空串)", () => {
    const [reading] = findChord([64, 67, 72]).filter(r => r.isExact && r.isChordFormula)
    expect(slashDisplay(reading, [64, 67, 72])).toBe("C/E")
  })

  it("C7/E:带公式的基底 + 尾巴", () => {
    // E-G-Bb-C = C7 第二转位
    const [reading] = findChord([64, 67, 70, 72]).filter(r => r.isExact && r.isChordFormula && r.formulaId === "dom7")
    expect(slashDisplay(reading, [64, 67, 70, 72])).toBe("C7/E")
  })

  it("根音位原样返回基底,不加尾巴", () => {
    const [reading] = findChord([60, 64, 67]).filter(r => r.isExact && r.isChordFormula)
    expect(slashDisplay(reading, [60, 64, 67])).toBe("C")
  })

  it("黑键低音走单字母体系:Bb 低音的 C7 是 C7/Z", () => {
    // Bb-C-E-G = C7 第三转位(bass pianoKeyId 10 = Z)
    const [reading] = findChord([70, 72, 76, 79]).filter(r => r.isExact && r.isChordFormula && r.formulaId === "dom7")
    expect(slashDisplay(reading, [70, 72, 76, 79])).toBe("C7/Z")
  })

  it("set 条目用 chordName 作基底:[60,63,64] 分叉三和弦", () => {
    const [setReading] = findChord([60, 63, 64]).filter(r => !r.isChordFormula)
    expect(setReading).toBeDefined()
    expect(slashDisplay(setReading, [60, 63, 64])).toBe(setReading.chordName)
  })

  it("自定义基底:传 base 时优先使用(如 chord.scoreSymbol)", () => {
    const [reading] = findChord([64, 67, 72]).filter(r => r.isExact && r.isChordFormula)
    expect(slashDisplay(reading, [64, 67, 72], "CUSTOM")).toBe("CUSTOM/E")
  })
})
