/**
 * generatePortData — 移植数据生成器（v6.0 零实例巨表架构）
 *
 * 从 static-data/*.json 生成 Go (go/data/gen_*.go) 与 Rust (rust/src/data/gen_*.rs) 的原生数据表：
 *   notes / intervals / chord-formulas (97, 含骨架双射与 baseKeyMask) /
 *   scale-modes (45, 7 槽对齐) / scale-profiles (63 张 1:N 文化/角色档案) /
 *   special-sets (117) / fifth (42) / chord-hash-{3..7} / scale-hash (126 键集精简索引) / pcset-names
 *
 * 已彻底废除：gen_scale_instances.* 与 gen_nearest_chords.*
 *
 * 运行：npx tsx ts-dev/port/generatePortData.ts
 * 幂等：重跑输出逐字节一致。
 */
import { readFileSync, writeFileSync, mkdirSync } from "node:fs"
import { join } from "node:path"
import { fileURLToPath } from "node:url"

const ROOT = fileURLToPath(new URL("../../", import.meta.url))
const SD = join(ROOT, "static-data")
const GO_DIR = join(ROOT, "go", "data")
const RS_DIR = join(ROOT, "rust", "src", "data")

const read = (name: string): any =>
  JSON.parse(readFileSync(join(SD, name + ".json"), "utf8"))
const asArray = (v: any): any[] => (Array.isArray(v) ? v : Object.values(v))
const asEntries = (v: any): [string, any][] =>
  Array.isArray(v) ? v.map((x, i) => [String(i), x]) : Object.entries(v)

const SYM2ID: Record<string, number> = {
  C: 0,
  P: 1,
  D: 2,
  Q: 3,
  E: 4,
  F: 5,
  X: 6,
  G: 7,
  Y: 8,
  A: 9,
  Z: 10,
  B: 11,
}
const maskOf = (key: string): number =>
  [...key].reduce((m, ch) => m | (1 << SYM2ID[ch]), 0)

const numLit = (v: any): string =>
  Number.isInteger(Number(v)) ? String(v) + ".0" : String(v)
const hexMask = (m: number): string =>
  "0x" + m.toString(16).toUpperCase().padStart(3, "0")

// ---- Go emission helpers ----
const goStr = (s: any): string => JSON.stringify(s ?? "")
const goInt = (n: any): string => String(n ?? 0)
const goBool = (b: any): string => (b ? "true" : "false")
const goStrs = (a: any): string =>
  "[]string{" + (a ?? []).map(goStr).join(", ") + "}"
const goInts = (a: any): string =>
  "[]int{" + (a ?? []).map(goInt).join(", ") + "}"
const goIRef = (r: any): string =>
  r === null
    ? '{Type: "", Num: 0}'
    : "{Type: " + goStr(r[0]) + ", Num: " + goInt(r[1]) + "}"
const goIRefs = (a: any): string =>
  "[]IntervalRef{" + (a ?? []).map(goIRef).join(", ") + "}"
const goIRefs7 = (a: any): string =>
  "[7]IntervalRef{" + (a ?? []).map(goIRef).join(", ") + "}"
const goPairs = (o: any): string =>
  "{" +
  Object.keys(o ?? {})
    .sort((a, b) => Number(a) - Number(b))
    .map(k => goInt(k) + ": " + goStr(o[k]))
    .join(", ") +
  "}"
const goSd = (sd: any): string => {
  if (typeof sd === "string")
    return "ScoreDisplay{IsObject: false, Text: " + goStr(sd) + ", Degrees: nil}"
  const degs = Object.entries(sd)
    .map(
      ([k, v]) =>
        "{Degree: " +
        goInt(k) +
        ", Alters: []int{" +
        (Array.isArray(v) ? v : [v]).map(goInt).join(", ") +
        "}}",
    )
    .join(", ")
  return 'ScoreDisplay{IsObject: true, Text: "", Degrees: []DegreeAlter{' + degs + "}}"
}
const goTransform = (t: any): string => {
  if (!t || Object.keys(t).length === 0) return "nil"
  const parts = Object.entries(t)
    .map(
      ([k, v]) =>
        "{Key: " +
        goStr(k) +
        ", Value: " +
        (Array.isArray(v) ? goInts(v) : "[]int{" + goInt(v) + "}") +
        "}",
    )
    .join(", ")
  return "[]TransformKV{" + parts + "}"
}
const GO_ROLE_MAP: Record<string, string> = {
  tonic: "RoleTonic",
  characteristic: "RoleCharacteristic",
  leading: "RoleLeading",
  pillar: "RolePillar",
  normal: "RoleNormal",
  passing: "RolePassing",
}

// ---- Rust emission helpers ----
const rsStr = (s: any): string => JSON.stringify(s ?? "")
const rsOptStr = (s: any): string => (s ? "Some(" + rsStr(s) + ")" : "None")
const rsI8 = (n: any): string => String(n ?? 0)
const rsBool = goBool
const rsStrs = (a: any): string => "&[" + (a ?? []).map(rsStr).join(", ") + "]"
const rsI8s = (a: any): string => "&[" + (a ?? []).map(rsI8).join(", ") + "]"
const rsIRef = (r: any): string =>
  r === null
    ? "None"
    : "Some(IntervalRef { itype: " + rsStr(r[0]) + ", num: " + rsI8(r[1]) + " })"
const rsIRefs = (a: any): string =>
  "&[" + (a ?? []).map(rsIRef).join(", ") + "]"
const rsIRefs7 = (a: any): string =>
  "[" + (a ?? []).map(rsIRef).join(", ") + "]"
const rsOptNums7 = (a: any): string =>
  "[" +
  (a ?? []).map((v: any) => (v === null ? "None" : "Some(" + rsI8(v) + ")")).join(", ") +
  "]"
const rsPairs = (o: any): string =>
  "&[" +
  Object.keys(o ?? {})
    .sort((a, b) => Number(a) - Number(b))
    .map(k => "(" + rsI8(k) + ", " + rsStr(o[k]) + ")")
    .join(", ") +
  "]"
const rsSd = (sd: any): string => {
  if (typeof sd === "string") return "ScoreDisplay::Text(" + rsStr(sd) + ")"
  const degs = Object.entries(sd)
    .map(
      ([k, v]) =>
        "(" +
        rsI8(k) +
        ", &[" +
        (Array.isArray(v) ? v : [v]).map(rsI8).join(", ") +
        "])",
    )
    .join(", ")
  return "ScoreDisplay::Degrees(&[" + degs + "])"
}
const rsTransform = (t: any): string => {
  if (!t || Object.keys(t).length === 0) return "&[]"
  const parts = Object.entries(t)
    .map(
      ([k, v]) =>
        "(" +
        rsStr(k) +
        ", &[" +
        (Array.isArray(v) ? v : [v]).map(rsI8).join(", ") +
        "])",
    )
    .join(", ")
  return "&[" + parts + "]"
}
const RS_ROLE_MAP: Record<string, string> = {
  tonic: "ScaleDegreeRole::Tonic",
  characteristic: "ScaleDegreeRole::Characteristic",
  leading: "ScaleDegreeRole::Leading",
  pillar: "ScaleDegreeRole::Pillar",
  normal: "ScaleDegreeRole::Normal",
  passing: "ScaleDegreeRole::Passing",
}

function genNotes() {
  const arr = asArray(read("notes"))
  const go = arr
    .map(
      n =>
        "\t{ArtName: " +
        goStr(n.artName) +
        ", Step: " +
        goStr(n.step) +
        ", Alter: " +
        goInt(n.alter) +
        ", Semitone: " +
        goInt(n.semitone) +
        ", StepId: " +
        goInt(n.stepId) +
        ", FifthValue: " +
        goInt(n.fifthValue) +
        ", PianoKeyId: " +
        goInt(n.pianoKeyId) +
        ", PianoKeySymbol: " +
        goStr(n.pianoKeySymbol) +
        ", IsNormal: " +
        goBool(n.isNormal) +
        ", IsBlack: " +
        goBool(n.isBlack) +
        ", MathName: " +
        goStr(n.mathName) +
        "},",
    )
    .join("\n")
  const rs = arr
    .map(
      n =>
        "    NoteData { art_name: " +
        rsStr(n.artName) +
        ", step: " +
        rsStr(n.step) +
        ", alter: " +
        rsI8(n.alter) +
        ", semitone: " +
        rsI8(n.semitone) +
        ", step_id: " +
        rsI8(n.stepId) +
        ", fifth_value: " +
        rsI8(n.fifthValue) +
        ", piano_key_id: " +
        rsI8(n.pianoKeyId) +
        ", piano_key_symbol: " +
        rsStr(n.pianoKeySymbol) +
        ", is_normal: " +
        rsBool(n.isNormal) +
        ", is_black: " +
        rsBool(n.isBlack) +
        ", math_name: " +
        rsStr(n.mathName) +
        " },",
    )
    .join("\n")
  return { go, rs, count: arr.length }
}

function genIntervals() {
  const arr = asArray(read("intervals"))
  const go = arr
    .map(
      n =>
        "\t{Type: " +
        goStr(n.type) +
        ", Num: " +
        goInt(n.num) +
        ", CnPrefix: " +
        goStr(n.cnPrefix) +
        ", IsNatural: " +
        goBool(n.isNatural) +
        ", Alter: " +
        goInt(n.alter) +
        ", SemitoneGap: " +
        goInt(n.semitoneGap) +
        ", SemitoneClockPosition: " +
        goInt(n.semitoneClockPosition) +
        ", OctaveGap: " +
        goInt(n.octaveGap) +
        "},",
    )
    .join("\n")
  const rs = arr
    .map(
      n =>
        "    IntervalData { itype: " +
        rsStr(n.type) +
        ", num: " +
        rsI8(n.num) +
        ", cn_prefix: " +
        rsStr(n.cnPrefix) +
        ", is_natural: " +
        rsBool(n.isNatural) +
        ", alter: " +
        rsI8(n.alter) +
        ", semitone_gap: " +
        rsI8(n.semitoneGap) +
        ", semitone_clock_position: " +
        rsI8(n.semitoneClockPosition) +
        ", octave_gap: " +
        rsI8(n.octaveGap) +
        " },",
    )
    .join("\n")
  return { go, rs, count: arr.length }
}

function genFormulas() {
  const ents = asEntries(read("chord-formulas"))
  const go = ents
    .map(
      ([, f]) =>
        "\t{Id: " +
        goStr(f.chordFormulaId) +
        ", SkeletonId: " +
        goStr(f.skeletonId) +
        ", TriadSkeletonId: " +
        goStr(f.triadSkeletonId) +
        ", IsSkeleton: " +
        goBool(f.isSkeleton) +
        ", Decorations: map[int]string" +
        goPairs(f.decorations) +
        ", CnName: " +
        goStr(f.cnName) +
        ", Name: " +
        goStr(f.name) +
        ", ScoreDisplay: " +
        goStr(typeof f.scoreDisplay === "string" ? f.scoreDisplay : "") +
        ", IntervalList: " +
        goIRefs(f.intervalList) +
        ", Tags: " +
        goStrs(f.tags) +
        ", SemitonesList: " +
        goInts(f.semitonesList) +
        ", BaseKeyMask: " +
        hexMask(f.baseKeyMask) +
        ", NotesNum: " +
        goInt(f.notesNum) +
        ", DegreeToInterval: map[int]string" +
        goPairs(f.degreeToIntervalMap) +
        "},",
    )
    .join("\n")
  const rs = ents
    .map(
      ([, f]) =>
        "    ChordFormulaData { id: " +
        rsStr(f.chordFormulaId) +
        ", skeleton_id: " +
        rsStr(f.skeletonId) +
        ", triad_skeleton_id: " +
        rsStr(f.triadSkeletonId) +
        ", is_skeleton: " +
        rsBool(f.isSkeleton) +
        ", decorations: " +
        rsPairs(f.decorations) +
        ", cn_name: " +
        rsStr(f.cnName) +
        ", name: " +
        rsStr(f.name) +
        ", score_display: " +
        rsStr(typeof f.scoreDisplay === "string" ? f.scoreDisplay : "") +
        ", interval_list: " +
        rsIRefs(f.intervalList) +
        ", tags: " +
        rsStrs(f.tags) +
        ", semitones_list: " +
        rsI8s(f.semitonesList) +
        ", base_key_mask: " +
        hexMask(f.baseKeyMask) +
        ", notes_num: " +
        rsI8(f.notesNum) +
        ", degree_to_interval: " +
        rsPairs(f.degreeToIntervalMap) +
        " },",
    )
    .join("\n")
  return { go, rs, count: ents.length }
}

function genModes() {
  const ents = asEntries(read("scale-modes"))
  const go = ents
    .map(([, m]) => {
      const degSemisGo =
        "[7]int{" +
        (m.degreeSemitones as (number | null)[])
          .map(v => (v === null ? "-1" : String(v)))
          .join(", ") +
        "}"
      const degAltersGo =
        "[7]int{" +
        (m.degreeAlterations as (number | null)[])
          .map(v => (v === null ? "0" : String(v)))
          .join(", ") +
        "}"
      return (
        "\t{Id: " +
        goStr(m.scaleModeId) +
        ", CnName: " +
        goStr(m.name) +
        ", TonicQuality: " +
        goStr(m.tonicQuality) +
        ", DegreeIntervals: " +
        goIRefs7(m.degreeIntervals) +
        ", DegreeSemitones: " +
        degSemisGo +
        ", Semitones: " +
        goInts(m.semitones) +
        ", NotesNum: " +
        goInt(m.notesNum) +
        ", BaseKeyMask: " +
        hexMask(m.baseKeyMask) +
        ", DegreeAlterations: " +
        degAltersGo +
        ", Forte: " +
        goStr(m.forte) +
        ", Tags: " +
        goStrs(m.tags) +
        ", ProfileIds: " +
        goStrs(m.profileIds) +
        "},"
      )
    })
    .join("\n")
  const rs = ents
    .map(
      ([, m]) =>
        "    ScaleModeData { id: " +
        rsStr(m.scaleModeId) +
        ", cn_name: " +
        rsStr(m.name) +
        ", tonic_quality: " +
        rsStr(m.tonicQuality) +
        ", degree_intervals: " +
        rsIRefs7(m.degreeIntervals) +
        ", degree_semitones: " +
        rsOptNums7(m.degreeSemitones) +
        ", semitones: " +
        rsI8s(m.semitones) +
        ", notes_num: " +
        rsI8(m.notesNum) +
        ", base_key_mask: " +
        hexMask(m.baseKeyMask) +
        ", degree_alterations: " +
        rsOptNums7(m.degreeAlterations) +
        ", forte: " +
        rsStr(m.forte) +
        ", tags: " +
        rsStrs(m.tags) +
        ", profile_ids: " +
        rsStrs(m.profileIds) +
        " },",
    )
    .join("\n")
  return { go, rs, count: ents.length }
}

function genScaleProfiles() {
  const ents = asEntries(read("scale-profiles"))
  const go = ents
    .map(([, p]) => {
      const degKeys = Object.keys(p.degrees ?? {}).sort(
        (a, b) => Number(a) - Number(b),
      )
      const degsGo = degKeys
        .map(k => {
          const d = p.degrees[k]
          return (
            "{Degree: " +
            goInt(k) +
            ", Role: " +
            GO_ROLE_MAP[d.role] +
            ", Label: " +
            goStr(d.label ?? "") +
            ", TendencyTo: " +
            goInt(d.tendencyTo ?? 0) +
            "}"
          )
        })
        .join(", ")
      return (
        "\t{ProfileId: " +
        goStr(p.profileId) +
        ", CanonicalModeId: " +
        goStr(p.canonicalModeId) +
        ", CnName: " +
        goStr(p.cnName) +
        ", System: " +
        goStr(p.system) +
        ", Description: " +
        goStr(p.description ?? "") +
        ", AscendingModeId: " +
        goStr(p.ascendingModeId ?? "") +
        ", DescendingModeId: " +
        goStr(p.descendingModeId ?? "") +
        ", Degrees: []ScaleDegreeProfileData{" +
        degsGo +
        "}},"
      )
    })
    .join("\n")

  const rs = ents
    .map(([, p]) => {
      const degKeys = Object.keys(p.degrees ?? {}).sort(
        (a, b) => Number(a) - Number(b),
      )
      const degsRs = degKeys
        .map(k => {
          const d = p.degrees[k]
          return (
            "ScaleDegreeProfileData { degree: " +
            rsI8(k) +
            ", role: " +
            RS_ROLE_MAP[d.role] +
            ", label: " +
            rsOptStr(d.label) +
            ", tendency_to: " +
            (d.tendencyTo ? "Some(" + rsI8(d.tendencyTo) + ")" : "None") +
            " }"
          )
        })
        .join(", ")
      return (
        "    ScaleProfileData { profile_id: " +
        rsStr(p.profileId) +
        ", canonical_mode_id: " +
        rsStr(p.canonicalModeId) +
        ", cn_name: " +
        rsStr(p.cnName) +
        ", system: " +
        rsStr(p.system) +
        ", description: " +
        rsOptStr(p.description) +
        ", ascending_mode_id: " +
        rsOptStr(p.ascendingModeId) +
        ", descending_mode_id: " +
        rsOptStr(p.descendingModeId) +
        ", degrees: &[" +
        degsRs +
        "] },"
      )
    })
    .join("\n")
  return { go, rs, count: ents.length }
}

function genSpecialSets() {
  const ents = asEntries(read("special-sets"))
  const go = ents
    .map(
      ([k, s]) =>
        "\t{Id: " +
        goStr(k) +
        ", Forte: " +
        goStr(s.forte) +
        ", CnName: " +
        goStr(s.cnName) +
        ", Name: " +
        goStr(s.name) +
        ", ScoreDisplay: " +
        goSd(s.scoreDisplay) +
        ", Offsets: " +
        goInts(s.offsets) +
        ", Tags: " +
        goStrs(s.tags) +
        "},",
    )
    .join("\n")
  const rs = ents
    .map(
      ([k, s]) =>
        "    SpecialSetData { id: " +
        rsStr(k) +
        ", forte: " +
        rsStr(s.forte) +
        ", cn_name: " +
        rsStr(s.cnName) +
        ", name: " +
        rsStr(s.name) +
        ", score_display: " +
        rsSd(s.scoreDisplay) +
        ", offsets: " +
        rsI8s(s.offsets) +
        ", tags: " +
        rsStrs(s.tags) +
        " },",
    )
    .join("\n")
  return { go, rs, count: ents.length }
}

function genFifth() {
  const arr = asArray(read("fifth"))
  const go = arr
    .map(
      f =>
        "\t{RawNoteStep: " +
        goStr(f.rawNoteStep) +
        ", RawNoteAlter: " +
        goInt(f.rawNoteAlter) +
        ", Mode: " +
        goStr(f.mode) +
        ", ActualNoteStep: " +
        goStr(f.actualNoteStep) +
        ", ActualNoteAlter: " +
        goInt(f.actualNoteAlter) +
        ", IsTonicReplaced: " +
        goBool(f.isTonicReplaced) +
        ", IsTonicNormal: " +
        goBool(f.isTonicNormal) +
        ", IsDoubleAlterIncluded: " +
        goBool(f.isDoubleAlterIncluded) +
        ", RawStaveAlters: " +
        goInt(f.rawStaveAlters) +
        ", CircleId: " +
        goInt(f.circleID) +
        "},",
    )
    .join("\n")
  const rs = arr
    .map(
      f =>
        "    FifthData { raw_note_step: " +
        rsStr(f.rawNoteStep) +
        ", raw_note_alter: " +
        rsI8(f.rawNoteAlter) +
        ", mode: " +
        rsStr(f.mode) +
        ", actual_note_step: " +
        rsStr(f.actualNoteStep) +
        ", actual_note_alter: " +
        rsI8(f.actualNoteAlter) +
        ", is_tonic_replaced: " +
        rsBool(f.isTonicReplaced) +
        ", is_tonic_normal: " +
        rsBool(f.isTonicNormal) +
        ", is_double_alter_included: " +
        rsBool(f.isDoubleAlterIncluded) +
        ", raw_stave_alters: " +
        rsI8(f.rawStaveAlters) +
        ", circle_id: " +
        rsI8(f.circleID) +
        " },",
    )
    .join("\n")
  return { go, rs, count: arr.length }
}

function genChordHash() {
  const parts: string[] = []
  const rsParts: string[] = []
  let total = 0
  for (const k of [3, 4, 5, 6, 7]) {
    const table = read("chord-hash-" + k)
    const keys = Object.keys(table).sort((a, b) => maskOf(a) - maskOf(b))
    let goEntries = ""
    let rsEntries = ""
    for (const key of keys) {
      const mask = maskOf(key)
      const ents = asEntries(table[key]).sort(
        (a, b) => Number(a[0]) - Number(b[0]),
      )
      total += ents.length
      const one = ents
        .map(
          ([, e]) =>
            "{RootPianoKeyId: " +
            goInt(e.rootPianoKeyId) +
            ", RootPianoKeySymbol: " +
            goStr(e.rootPianoKeySymbol) +
            ", FormulaId: " +
            goStr(e.formulaId) +
            ", ScoreDisplay: " +
            goSd(e.scoreDisplay) +
            ", Transform: " +
            goTransform(e.transform) +
            ", Cost: " +
            String(e.cost) +
            ", Tier: " +
            goInt(e.tier) +
            ", IsChordFormula: " +
            goBool(e.isChordFormula) +
            ", CnName: " +
            goStr(e.cnName) +
            "},",
        )
        .join("")
      goEntries +=
        "\t{Mask: 0x" +
        mask.toString(16).toUpperCase() +
        ", Entries: []HashEntry{" +
        one +
        "}},\n"
      const oneRs = ents
        .map(
          ([, e]) =>
            "HashEntry { root_piano_key_id: " +
            rsI8(e.rootPianoKeyId) +
            ", root_piano_key_symbol: " +
            rsStr(e.rootPianoKeySymbol) +
            ", formula_id: " +
            rsStr(e.formulaId) +
            ", score_display: " +
            rsSd(e.scoreDisplay) +
            ", transform: " +
            rsTransform(e.transform) +
            ", cost: " +
            numLit(e.cost) +
            ", tier: " +
            rsI8(e.tier) +
            ", is_chord_formula: " +
            rsBool(e.isChordFormula) +
            ", cn_name: " +
            rsStr(e.cnName) +
            " },",
        )
        .join("")
      rsEntries +=
        "    MaskedChordEntries { mask: 0x" +
        mask.toString(16).toUpperCase() +
        ", entries: &[" +
        oneRs +
        "] },\n"
    }
    parts.push("var ChordHash" + k + " = []MaskedChordEntries{\n" + goEntries + "}")
    rsParts.push(
      "pub static CHORD_HASH_" +
        k +
        ": &[MaskedChordEntries] = &[\n" +
        rsEntries +
        "];",
    )
  }
  return { go: parts.join("\n\n"), rs: rsParts.join("\n\n"), count: total }
}

function genScaleHash() {
  const table = read("scale-hash")
  const keys = Object.keys(table).sort((a, b) => maskOf(a) - maskOf(b))
  let goEntries = ""
  let rsEntries = ""
  let total = 0
  for (const key of keys) {
    const mask = maskOf(key)
    const ents: any[] = table[key]
    total += ents.length
    const oneGo = ents
      .map(
        e =>
          "{RootPianoKeyId: " +
          goInt(e.rootPianoKeyId) +
          ", RootPianoKeySymbol: " +
          goStr(e.rootPianoKeySymbol) +
          ", ScaleModeId: " +
          goStr(e.scaleModeId) +
          "},",
      )
      .join("")
    goEntries +=
      "\t{Mask: 0x" +
      mask.toString(16).toUpperCase() +
      ", Entries: []ScaleHashEntry{" +
      oneGo +
      "}},\n"
    const oneRs = ents
      .map(
        e =>
          "ScaleHashEntry { root_piano_key_id: " +
          rsI8(e.rootPianoKeyId) +
          ", root_piano_key_symbol: " +
          rsStr(e.rootPianoKeySymbol) +
          ", scale_mode_id: " +
          rsStr(e.scaleModeId) +
          " },",
      )
      .join("")
    rsEntries +=
      "    MaskedScaleEntries { mask: 0x" +
      mask.toString(16).toUpperCase() +
      ", entries: &[" +
      oneRs +
      "] },\n"
  }
  return {
    go: "var ScaleHash = []MaskedScaleEntries{\n" + goEntries + "}",
    rs: "pub static SCALE_HASH: &[MaskedScaleEntries] = &[\n" + rsEntries + "];",
    count: total,
  }
}

function genPcsetNames() {
  const ents = asEntries(read("pcset-formulas"))
  const keys = ents.map(([k]) => k).sort()
  const oneGo = ([k, v]: [string, any]) =>
    goStr(k) +
    ": {Forte: " +
    goStr(v.forte) +
    ", CnName: " +
    goStr(v.cnName) +
    ", Name: " +
    goStr(v.name) +
    ", Description: " +
    goStr(v.description) +
    ", Tags: " +
    goStrs(v.tags) +
    "}"
  const go =
    "var PcsetNameTable = map[string]PcsetNameEntry{\n" +
    keys.map(k => "\t" + oneGo(ents.find(([kk]) => kk === k)!)).join(",\n") +
    ",\n}"
  const oneRs = ([k, v]: [string, any]) =>
    "(" +
    rsStr(k) +
    ", PcsetNameEntry { forte: " +
    rsStr(v.forte) +
    ", cn_name: " +
    rsStr(v.cnName) +
    ", name: " +
    rsStr(v.name) +
    ", description: " +
    rsStr(v.description) +
    ", tags: " +
    rsStrs(v.tags) +
    " })"
  const rs =
    "pub static PCSET_NAMES: &[(&str, PcsetNameEntry)] = &[\n" +
    keys.map(k => "    " + oneRs(ents.find(([kk]) => kk === k)!)).join(",\n") +
    ",\n];"
  return { go, rs, count: keys.length }
}

function main() {
  mkdirSync(GO_DIR, { recursive: true })
  mkdirSync(RS_DIR, { recursive: true })
  const banner =
    "// Code generated by ts-dev/port/generatePortData.ts from static-data/. DO NOT EDIT."

  const notes = genNotes()
  const intervals = genIntervals()
  const formulas = genFormulas()
  const modes = genModes()
  const profiles = genScaleProfiles()
  const sets = genSpecialSets()
  const fifth = genFifth()
  const chordHash = genChordHash()
  const scaleHash = genScaleHash()
  const pcsetNames = genPcsetNames()

  writeFileSync(
    join(GO_DIR, "gen_notes.go"),
    banner + "\n\npackage data\n\nvar Notes = []NoteData{\n" + notes.go + "\n}\n",
  )
  writeFileSync(
    join(GO_DIR, "gen_intervals.go"),
    banner +
      "\n\npackage data\n\nvar Intervals = []IntervalData{\n" +
      intervals.go +
      "\n}\n",
  )
  writeFileSync(
    join(GO_DIR, "gen_chord_formulas.go"),
    banner +
      "\n\npackage data\n\nvar ChordFormulas = []ChordFormulaData{\n" +
      formulas.go +
      "\n}\n",
  )
  writeFileSync(
    join(GO_DIR, "gen_scale_modes.go"),
    banner +
      "\n\npackage data\n\nvar ScaleModes = []ScaleModeData{\n" +
      modes.go +
      "\n}\n",
  )
  writeFileSync(
    join(GO_DIR, "gen_scale_profiles.go"),
    banner +
      "\n\npackage data\n\nvar ScaleProfiles = []ScaleProfileData{\n" +
      profiles.go +
      "\n}\n",
  )
  writeFileSync(
    join(GO_DIR, "gen_special_sets.go"),
    banner +
      "\n\npackage data\n\nvar SpecialSets = []SpecialSetData{\n" +
      sets.go +
      "\n}\n",
  )
  writeFileSync(
    join(GO_DIR, "gen_fifth.go"),
    banner + "\n\npackage data\n\nvar Fifth = []FifthData{\n" + fifth.go + "\n}\n",
  )
  writeFileSync(
    join(GO_DIR, "gen_chord_hash.go"),
    banner + "\n\npackage data\n\n" + chordHash.go + "\n",
  )
  writeFileSync(
    join(GO_DIR, "gen_scale_hash.go"),
    banner + "\n\npackage data\n\n" + scaleHash.go + "\n",
  )
  writeFileSync(
    join(GO_DIR, "gen_pcset_names.go"),
    banner + "\n\npackage data\n\n" + pcsetNames.go + "\n",
  )

  writeFileSync(
    join(RS_DIR, "gen_notes.rs"),
    banner +
      "\nuse crate::data::types::*;\n\npub static NOTES: &[NoteData] = &[\n" +
      notes.rs +
      "\n];\n",
  )
  writeFileSync(
    join(RS_DIR, "gen_intervals.rs"),
    banner +
      "\nuse crate::data::types::*;\n\npub static INTERVALS: &[IntervalData] = &[\n" +
      intervals.rs +
      "\n];\n",
  )
  writeFileSync(
    join(RS_DIR, "gen_chord_formulas.rs"),
    banner +
      "\nuse crate::data::types::*;\n\npub static CHORD_FORMULAS: &[ChordFormulaData] = &[\n" +
      formulas.rs +
      "\n];\n",
  )
  writeFileSync(
    join(RS_DIR, "gen_scale_modes.rs"),
    banner +
      "\nuse crate::data::types::*;\n\npub static SCALE_MODES: &[ScaleModeData] = &[\n" +
      modes.rs +
      "\n];\n",
  )
  writeFileSync(
    join(RS_DIR, "gen_scale_profiles.rs"),
    banner +
      "\nuse crate::data::types::*;\n\npub static SCALE_PROFILES: &[ScaleProfileData] = &[\n" +
      profiles.rs +
      "\n];\n",
  )
  writeFileSync(
    join(RS_DIR, "gen_special_sets.rs"),
    banner +
      "\nuse crate::data::types::*;\n\npub static SPECIAL_SETS: &[SpecialSetData] = &[\n" +
      sets.rs +
      "\n];\n",
  )
  writeFileSync(
    join(RS_DIR, "gen_fifth.rs"),
    banner +
      "\nuse crate::data::types::*;\n\npub static FIFTH: &[FifthData] = &[\n" +
      fifth.rs +
      "\n];\n",
  )
  writeFileSync(
    join(RS_DIR, "gen_chord_hash.rs"),
    banner + "\nuse crate::data::types::*;\n\n" + chordHash.rs + "\n",
  )
  writeFileSync(
    join(RS_DIR, "gen_scale_hash.rs"),
    banner + "\nuse crate::data::types::*;\n\n" + scaleHash.rs + "\n",
  )
  writeFileSync(
    join(RS_DIR, "gen_pcset_names.rs"),
    banner + "\nuse crate::data::types::*;\n\n" + pcsetNames.rs + "\n",
  )

  console.log(
    "notes",
    notes.count,
    "| intervals",
    intervals.count,
    "| formulas",
    formulas.count,
    "| modes",
    modes.count,
    "| profiles",
    profiles.count,
    "| sets",
    sets.count,
    "| fifth",
    fifth.count,
    "| chordHash entries",
    chordHash.count,
    "| scaleHash entries",
    scaleHash.count,
    "| pcsetNames",
    pcsetNames.count,
  )
}

main()
