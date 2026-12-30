import { describe, it, expect } from "vitest"
import {
  findChord as findChordRaw,
  findByHash,
  findNotesInChords,
  findNotesInScales,
  SCALE_MODE,
} from "@find/index"

const findChord = (midi: number[], config?: Parameters<typeof findChordRaw>[1]) =>
  findChordRaw(midi, config).filter(
    (x): x is Extract<typeof x, { type: "chord" }> => x.type === "chord",
  )

describe("findChord (v6.0 哈希直查 + 客观低音/原位真值)", () => {
  it("C-E-G [60,64,67] 找到 C 大三且原位真值正确", () => {
    const results = findChord([60, 64, 67])
    const full = results.find(r => r.isExact)
    expect(full).toBeDefined()
    expect(full!.rootPianoKeyId).toBe(0)
    expect(full!.rootPianoKeySymbol).toBe("C")
    expect(full!.bassPianoKeyId).toBe(0)
    expect(full!.isRootPosition).toBe(true)
    expect(full!.isInversion).toBe(false)
    expect(full!.formulaId).toBe("maj3")
    expect(full!.chordName).toBe("Cmaj3")
  })

  it("第一转位 [64,67,72] 标注 bassPianoKeyId=4, isRootPosition=false, isInversion=true", () => {
    const [full] = findChord([64, 67, 72]).filter(r => r.isExact)
    expect(full.rootPianoKeyId).toBe(0)
    expect(full.bassPianoKeyId).toBe(4)
    expect(full.isRootPosition).toBe(false)
    expect(full.isInversion).toBe(true)
  })

  it("读法语义层:transform/cost/tier 与惰性 chord 实例", () => {
    const [full] = findChord([60, 64, 67]).filter(r => r.isExact)
    expect(full.transform).toEqual({})
    expect(full.cost).toBe(0)
    expect(full.tier).toBe(1)
    expect(full.chord!.pianoKeyIdsSorted).toEqual([0, 4, 7])
    expect(full.chord!.scoreSymbol).toBeDefined()
  })

  it("等和弦双解:C-E-G-A [60,64,67,69] 同时返回原位 C6 与转位 Am7", () => {
    const results = findChord([60, 64, 67, 69])
    const c6 = results.find(r => r.formulaId === "maj6" && r.rootPianoKeyId === 0)
    const am7 = results.find(r => r.formulaId === "min7" && r.rootPianoKeyId === 9)
    expect(c6).toBeDefined()
    expect(am7).toBeDefined()
    expect(c6!.isRootPosition).toBe(true)
    expect(c6!.isInversion).toBe(false)
    expect(am7!.isRootPosition).toBe(false)
    expect(am7!.isInversion).toBe(true)
  })

  it("rootPianoKeyId 与 onlyRootPosition 过滤", () => {
    const onlyRoot = findChord([60, 64, 67, 69], { onlyRootPosition: true })
    expect(onlyRoot.some(r => r.formulaId === "maj6")).toBe(true)
    expect(onlyRoot.some(r => r.formulaId === "min7")).toBe(false)
    expect(onlyRoot.every(r => r.isRootPosition)).toBe(true)

    const byRootA = findChord([60, 64, 67, 69], { rootPianoKeyId: 9 })
    expect(byRootA.some(r => r.formulaId === "min7")).toBe(true)
    expect(byRootA.every(r => r.rootPianoKeyId === 9 && r.isInversion)).toBe(true)
  })

  it("负 MIDI 非负正模:[-1,3,6] 原位 Bmaj3, [-4,-1,4] 转位 Emaj3", () => {
    const [bmaj] = findChord([-1, 3, 6]).filter(r => r.isExact)
    expect(bmaj.rootPianoKeyId).toBe(11)
    expect(bmaj.bassPianoKeyId).toBe(11)
    expect(bmaj.isRootPosition).toBe(true)

    const [emaj] = findChord([-4, -1, 4]).filter(r => r.isExact)
    expect(emaj.rootPianoKeyId).toBe(4)
    expect(emaj.bassPianoKeyId).toBe(8)
    expect(emaj.isRootPosition).toBe(false)
    expect(emaj.isInversion).toBe(true)
  })

  it("G-B-D-F [67,71,74,65] 四音表路由:G7 与 Ger+6 功能读法并列", () => {
    const results = findChord([67, 71, 74, 65])
    const full = results.find(r => r.isExact && r.isChordFormula)
    expect(full).toBeDefined()
    expect(full!.rootPianoKeyId).toBe(7)
    expect(full!.formulaId).toBe("dom7")
    const ger = results.find(r => r.formulaId === "spset-german_sixth")
    expect(ger).toBeDefined()
    expect(ger!.rootPianoKeyId).toBe(11)
  })
})

describe("findChord 严格模式 (isStrict)", () => {
  it("C-E-G 严格模式只返回 isExact 读法", () => {
    const results = findChord([60, 64, 67], { isStrict: true })
    expect(results.every(r => r.isExact)).toBe(true)
    expect(results.some(r => r.formulaId === "maj3")).toBe(true)
    expect(results.some(r => r.formulaId === "maj7")).toBe(false)
  })
})

describe("findChord 烘焙裁决", () => {
  it("C7 完全命中时不返回省七音的 maj3", () => {
    const results = findChord([60, 64, 67, 70])
    expect(results.some(r => r.isExact && r.formulaId === "dom7")).toBe(true)
    expect(results.some(r => r.formulaId === "maj3")).toBe(false)
  })

  it("C-E-B 匹配 maj7(omit5)", () => {
    const results = findChord([60, 64, 71])
    const maj7 = results.find(r => r.formulaId === "maj7")
    expect(maj7).toBeDefined()
    expect(maj7!.isExact).toBe(false)
    expect(maj7!.transform).toEqual({ omit: 5 })
  })

  it("错音不匹配:C-E-F# 不出现 maj7/min7, C-E-A 不出现 dom7", () => {
    expect(findChord([60, 64, 66]).some(r => r.formulaId === "maj7" || r.formulaId === "min7")).toBe(false)
    expect(findChord([60, 64, 69]).some(r => r.formulaId === "dom7")).toBe(false)
  })

  it("同度双音键集返回 set 读法:C-Eb-E [60,63,64] → 分叉三和弦", () => {
    const results = findChord([60, 63, 64])
    const setEntry = results.find(r => r.isChordFormula === false)
    expect(setEntry).toBeDefined()
    expect(setEntry!.formulaId).toBe("spset-split_third")
    expect(setEntry!.cnName).toBe("分叉三和弦")
    expect(setEntry!.setEntity!.pianoKeyIds).toEqual([0, 3, 4])
    expect(setEntry!.chord).toBeNull()
  })

  it("七音表路由:C 大调音集 → maj13 四重读法", () => {
    const midi = [60, 62, 64, 65, 67, 69, 71]
    const results = findChord(midi)
    const exacts = results.filter(r => r.isExact).map(r => r.chordName)
    expect(exacts).toEqual(expect.arrayContaining(["Cmaj13", "Fmaj13#11", "Gdom13", "Dmin13"]))
  })

  it("乱序输入读法集合等价", () => {
    const a = findChord([71, 60, 67, 64])
    const b = findChord([60, 64, 67, 71].map(x => x + 12))
    expect(a.map(r => r.chordName)).toEqual(b.map(r => r.chordName))
  })
})

describe("findChord 边界", () => {
  it("少于 3 个独立音抛错；非法 rootPianoKeyId 抛 RangeError", () => {
    expect(() => findChord([60, 64])).toThrow()
    expect(() => findChord([60, 60, 60])).toThrow()
    expect(() => findChord([60, 64, 67], { rootPianoKeyId: 12 })).toThrow(RangeError)
  })

  it("8 音(烘焙表域外)返回空;fallback pcset 可降级", () => {
    const midi = [60, 61, 62, 63, 64, 65, 66, 67]
    expect(findChord(midi)).toEqual([])
    const fb = findChordRaw(midi, { fallback: "pcset" })
    expect(fb).toHaveLength(1)
    expect(fb[0].type).toBe("pcset")
  })
})

describe("findByHash (pianoKeyId 输入, K=3~7 路由)", () => {
  it("五张表按音数自动路由；音数 <3 或 >7 返回空数组", () => {
    expect(findByHash([0, 4, 7]).some(r => r.formulaId === "maj3")).toBe(true)
    expect(findByHash([0, 4, 7, 10]).some(r => r.formulaId === "dom7")).toBe(true)
    expect(findByHash([0, 2, 4, 5, 7, 9, 11]).length).toBeGreaterThan(0)
    expect(findByHash([0, 4])).toEqual([])
    expect(findByHash([0, 1, 2, 3, 4, 5, 6, 7])).toEqual([])
  })
})

describe("findNotesInScales & findNotesInChords (v6.0 对偶包含关系反查)", () => {
  it("findNotesInScales 默认 scope=majorMinor: C-E-G 同时属于 C/F/G 大调与 A/D/E 小调", () => {
    const results = findNotesInScales([0, 4, 7])
    expect(results.length).toBe(6)
    expect(results[0].scale).toBeDefined()
    expect(results[0].matchedNotes).toHaveLength(3)
    const majorOnly = findNotesInScales([0, 4, 7], { scaleModeIds: [SCALE_MODE.NATURAL_MAJOR] })
    expect(majorOnly).toHaveLength(3)
    expect(majorOnly.map(r => r.rootPianoKeyId).sort((a, b) => a - b)).toEqual([0, 5, 7])
  })

  it("findNotesInScales 单音自动排除自身根音，多音默认不排除", () => {
    const single = findNotesInScales("C")
    expect(single).toHaveLength(12) // 7 大调 + 7 小调 - 2 个 C 根调 = 12
    expect(single.every(r => r.rootPianoKeyId !== 0)).toBe(true)

    const withOwn = findNotesInScales("C", { includeOwnRoot: true })
    expect(withOwn).toHaveLength(14)

    expect(findNotesInScales([0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11])).toEqual([])
  })

  it("findNotesInChords 单音默认排除自身根音、多音保留，且支持 power5 与惰性 chord", () => {
    const single = findNotesInChords("C")
    expect(single.length).toBeGreaterThan(0)
    expect(single.every(r => r.rootPianoKeyId !== 0)).toBe(true)
    const fPower = single.find(r => r.rootPianoKeyId === 5 && r.formulaId === "power5")
    expect(fPower).toBeDefined()
    expect(fPower!.chord).toBeNull()
    expect(fPower!.matchedNotes[0]).toMatchObject({ semitones: 7, intervalType: "p", intervalNum: 5 })
  })
})
