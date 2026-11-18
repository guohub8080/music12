/**
 * generatePortData — 移植数据生成器
 *
 * 从 static-data/*.json 生成 Go(go/data) 与 Rust(rust/src/data) 的
 * 原生数据表。零第三方依赖契约(spec/README)：运行时不读 JSON，数据即代码。
 *
 * 运行：npx tsx ts-dev/port/generatePortData.ts
 * 幂等：重跑输出逐字节一致（map 键排序后发射，条目序=烘焙序）。
 *
 * 哈希表键：12 位掩码（bit i = pianoKeyId i）。符号字母→id：
 *   C0 P1 D2 Q3 E4 F5 X6 G7 Y8 A9 Z10 B11
 * intervalList 槽位 null 用 {Type:"",Num:0} 哨兵表示（缺度）。
 */
import { readFileSync, writeFileSync, mkdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = fileURLToPath(new URL("../../", import.meta.url));
const SD = join(ROOT, "static-data");
const GO_DIR = join(ROOT, "go", "data");
const RS_DIR = join(ROOT, "rust", "src", "data");

const read = (name: string): any => JSON.parse(readFileSync(join(SD, name + ".json"), "utf8"));
const asArray = (v: any): any[] => (Array.isArray(v) ? v : Object.values(v));
const asEntries = (v: any): [string, any][] => (Array.isArray(v) ? v.map((x, i) => [String(i), x]) : Object.entries(v));

const SYM2ID: Record<string, number> = { C: 0, P: 1, D: 2, Q: 3, E: 4, F: 5, X: 6, G: 7, Y: 8, A: 9, Z: 10, B: 11 };
const maskOf = (key: string): number => [...key].reduce((m, ch) => m | (1 << SYM2ID[ch]), 0);

// ---- shared emission helpers ----
const numLit = (v: any): string => (Number.isInteger(Number(v)) ? String(v) + ".0" : String(v));

// ---- Go emission helpers ----
const goStr = (s: any): string => JSON.stringify(s ?? "");
const goInt = (n: any): string => String(n ?? 0);
const goBool = (b: any): string => (b ? "true" : "false");
const goStrs = (a: any): string => "[]string{" + (a ?? []).map(goStr).join(", ") + "}";
const goInts = (a: any): string => "[]int{" + (a ?? []).map(goInt).join(", ") + "}";
const goIRef = (r: any): string => (r === null ? '{Type: "", Num: 0}' : "{Type: " + goStr(r[0]) + ", Num: " + goInt(r[1]) + "}");
const goIRefs = (a: any): string => "[]IntervalRef{" + (a ?? []).map(goIRef).join(", ") + "}";
const goPairs = (o: any): string => "{" + Object.keys(o ?? {}).sort((a, b) => Number(a) - Number(b)).map(k => goInt(k) + ": " + goStr(o[k])).join(", ") + "}";
const goIntsRaw = (a: any): string => "{" + (a ?? []).map(goInt).join(", ") + "}";
const goSd = (sd: any): string => {
  if (typeof sd === "string") return "ScoreDisplay{IsObject: false, Text: " + goStr(sd) + ", Degrees: nil}";
  const degs = Object.entries(sd).map(([k, v]) => "{Degree: " + goInt(k) + ", Alters: []int{" + (Array.isArray(v) ? v : [v]).map(goInt).join(", ") + "}}").join(", ");
  return "ScoreDisplay{IsObject: true, Text: \"\", Degrees: []DegreeAlter{" + degs + "}}";
};
const goTransform = (t: any): string => {
  if (!t || Object.keys(t).length === 0) return "nil";
  const parts = Object.entries(t).map(([k, v]) => "{Key: " + goStr(k) + ", Value: " + (Array.isArray(v) ? goInts(v) : "[]int{" + goInt(v) + "}") + "}").join(", ");
  return "[]TransformKV{" + parts + "}";
};

// ---- Rust emission helpers ----
const rsStr = (s: any): string => JSON.stringify(s ?? "");
const rsI8 = (n: any): string => String(n ?? 0);
const rsBool = goBool;
const rsStrs = (a: any): string => "&[" + (a ?? []).map(rsStr).join(", ") + "]";
const rsI8s = (a: any): string => "&[" + (a ?? []).map(rsI8).join(", ") + "]";
const rsIRef = (r: any): string => (r === null ? "None" : "Some(IntervalRef { itype: " + rsStr(r[0]) + ", num: " + rsI8(r[1]) + " })");
const rsIRefs = (a: any): string => "&[" + (a ?? []).map(rsIRef).join(", ") + "]";
const rsPairs = (o: any): string => "&[" + Object.keys(o ?? {}).sort((a, b) => Number(a) - Number(b)).map(k => "(" + rsI8(k) + ", " + rsStr(o[k]) + ")").join(", ") + "]";
const rsSd = (sd: any): string => {
  if (typeof sd === "string") return "ScoreDisplay::Text(" + rsStr(sd) + ")";
  const degs = Object.entries(sd).map(([k, v]) => "(" + rsI8(k) + ", &[" + (Array.isArray(v) ? v : [v]).map(rsI8).join(", ") + "])").join(", ");
  return "ScoreDisplay::Degrees(&[" + degs + "])";
};
const rsTransform = (t: any): string => {
  if (!t || Object.keys(t).length === 0) return "&[]";
  const parts = Object.entries(t).map(([k, v]) => "(" + rsStr(k) + ", &[" + (Array.isArray(v) ? v : [v]).map(rsI8).join(", ") + "])").join(", ");
  return "&[" + parts + "]";
};

function genNotes() {
  const arr = asArray(read("notes"));
  const go = arr.map(n => "  {ArtName: " + goStr(n.artName) + ", Step: " + goStr(n.step) + ", Alter: " + goInt(n.alter) + ", Semitone: " + goInt(n.semitone) + ", StepId: " + goInt(n.stepId) + ", FifthValue: " + goInt(n.fifthValue) + ", PianoKeyId: " + goInt(n.pianoKeyId) + ", PianoKeySymbol: " + goStr(n.pianoKeySymbol) + ", IsNormal: " + goBool(n.isNormal) + ", IsBlack: " + goBool(n.isBlack) + ", MathName: " + goStr(n.mathName) + "},").join("\n");
  const rs = arr.map(n => "  NoteData { art_name: " + rsStr(n.artName) + ", step: " + rsStr(n.step) + ", alter: " + rsI8(n.alter) + ", semitone: " + rsI8(n.semitone) + ", step_id: " + rsI8(n.stepId) + ", fifth_value: " + rsI8(n.fifthValue) + ", piano_key_id: " + rsI8(n.pianoKeyId) + ", piano_key_symbol: " + rsStr(n.pianoKeySymbol) + ", is_normal: " + rsBool(n.isNormal) + ", is_black: " + rsBool(n.isBlack) + ", math_name: " + rsStr(n.mathName) + " },").join("\n");
  return { go, rs, count: arr.length };
}

function genIntervals() {
  const arr = asArray(read("intervals"));
  const go = arr.map(n => "  {Type: " + goStr(n.type) + ", Num: " + goInt(n.num) + ", CnPrefix: " + goStr(n.cnPrefix) + ", IsNatural: " + goBool(n.isNatural) + ", Alter: " + goInt(n.alter) + ", SemitoneGap: " + goInt(n.semitoneGap) + ", SemitoneClockPosition: " + goInt(n.semitoneClockPosition) + ", OctaveGap: " + goInt(n.octaveGap) + "},").join("\n");
  const rs = arr.map(n => "  IntervalData { itype: " + rsStr(n.type) + ", num: " + rsI8(n.num) + ", cn_prefix: " + rsStr(n.cnPrefix) + ", is_natural: " + rsBool(n.isNatural) + ", alter: " + rsI8(n.alter) + ", semitone_gap: " + rsI8(n.semitoneGap) + ", semitone_clock_position: " + rsI8(n.semitoneClockPosition) + ", octave_gap: " + rsI8(n.octaveGap) + " },").join("\n");
  return { go, rs, count: arr.length };
}

function genFormulas() {
  const ents = asEntries(read("chord-formulas"));
  const go = ents.map(([, f]) => "  {Id: " + goStr(f.chordFormulaId) + ", CnName: " + goStr(f.cnName) + ", Name: " + goStr(f.name) + ", ScoreDisplay: " + goStr(typeof f.scoreDisplay === "string" ? f.scoreDisplay : "") + ", IntervalList: " + goIRefs(f.intervalList) + ", Tags: " + goStrs(f.tags) + ", SemitonesList: " + goInts(f.semitonesList) + ", NotesNum: " + goInt(f.notesNum) + ", DegreeToInterval: map[int]string" + goPairs(f.degreeToIntervalMap) + "},").join("\n");
  const rs = ents.map(([, f]) => "  ChordFormulaData { id: " + rsStr(f.chordFormulaId) + ", cn_name: " + rsStr(f.cnName) + ", name: " + rsStr(f.name) + ", score_display: " + rsStr(typeof f.scoreDisplay === "string" ? f.scoreDisplay : "") + ", interval_list: " + rsIRefs(f.intervalList) + ", tags: " + rsStrs(f.tags) + ", semitones_list: " + rsI8s(f.semitonesList) + ", notes_num: " + rsI8(f.notesNum) + ", degree_to_interval: " + rsPairs(f.degreeToIntervalMap) + " },").join("\n");
  return { go, rs, count: ents.length };
}

function genModes() {
  const ents = asEntries(read("scale-modes"));
  const go = ents.map(([, m]) => "  {Id: " + goStr(m.scaleModeId) + ", Type: " + goStr(m.type) + ", CnName: " + goStr(m.name) + ", Forte: " + goStr(m.forte ?? "") + ", SameShapeAs: " + goStr(m.sameShapeAs ?? "") + ", IntervalList: " + goIRefs(m.intervalList) + ", SemitonesList: " + goInts(m.semitonesList) + ", DegreeAlterations: " + goInts(m.degreeAlterationsList) + ", Tags: " + goStrs(m.tags) + "},").join("\n");
  const rs = ents.map(([, m]) => "  ScaleModeData { id: " + rsStr(m.scaleModeId) + ", itype: " + rsStr(m.type) + ", cn_name: " + rsStr(m.name) + ", forte: " + rsStr(m.forte ?? "") + ", same_shape_as: " + rsStr(m.sameShapeAs ?? "") + ", interval_list: " + rsIRefs(m.intervalList) + ", semitones_list: " + rsI8s(m.semitonesList) + ", degree_alterations: " + rsI8s(m.degreeAlterationsList) + ", tags: " + rsStrs(m.tags) + " },").join("\n");
  return { go, rs, count: ents.length };
}

function genSpecialSets() {
  const ents = asEntries(read("special-sets"));
  const go = ents.map(([k, s]) => "  {Id: " + goStr(k) + ", Forte: " + goStr(s.forte) + ", CnName: " + goStr(s.cnName) + ", Name: " + goStr(s.name) + ", ScoreDisplay: " + goSd(s.scoreDisplay) + ", Offsets: " + goInts(s.offsets) + ", Tags: " + goStrs(s.tags) + "},").join("\n");
  const rs = ents.map(([k, s]) => "  SpecialSetData { id: " + rsStr(k) + ", forte: " + rsStr(s.forte) + ", cn_name: " + rsStr(s.cnName) + ", name: " + rsStr(s.name) + ", score_display: " + rsSd(s.scoreDisplay) + ", offsets: " + rsI8s(s.offsets) + ", tags: " + rsStrs(s.tags) + " },").join("\n");
  return { go, rs, count: ents.length };
}

function genFifth() {
  const arr = asArray(read("fifth"));
  const go = arr.map(f => "  {RawNoteStep: " + goStr(f.rawNoteStep) + ", RawNoteAlter: " + goInt(f.rawNoteAlter) + ", Mode: " + goStr(f.mode) + ", ActualNoteStep: " + goStr(f.actualNoteStep) + ", ActualNoteAlter: " + goInt(f.actualNoteAlter) + ", IsTonicReplaced: " + goBool(f.isTonicReplaced) + ", IsTonicNormal: " + goBool(f.isTonicNormal) + ", IsDoubleAlterIncluded: " + goBool(f.isDoubleAlterIncluded) + ", RawStaveAlters: " + goInt(f.rawStaveAlters) + ", CircleId: " + goInt(f.circleID) + "},").join("\n");
  const rs = arr.map(f => "  FifthData { raw_note_step: " + rsStr(f.rawNoteStep) + ", raw_note_alter: " + rsI8(f.rawNoteAlter) + ", mode: " + rsStr(f.mode) + ", actual_note_step: " + rsStr(f.actualNoteStep) + ", actual_note_alter: " + rsI8(f.actualNoteAlter) + ", is_tonic_replaced: " + rsBool(f.isTonicReplaced) + ", is_tonic_normal: " + rsBool(f.isTonicNormal) + ", is_double_alter_included: " + rsBool(f.isDoubleAlterIncluded) + ", raw_stave_alters: " + rsI8(f.rawStaveAlters) + ", circle_id: " + rsI8(f.circleID) + " },").join("\n");
  return { go, rs, count: arr.length };
}

function genChordHash() {
  const parts: string[] = [];
  const rsParts: string[] = [];
  let total = 0;
  for (const k of [3, 4, 5, 6, 7]) {
    const table = read("chord-hash-" + k);
    const keys = Object.keys(table).sort((a, b) => maskOf(a) - maskOf(b));
    let goEntries = "";
    let rsEntries = "";
    for (const key of keys) {
      const mask = maskOf(key);
      const ents = asEntries(table[key]).sort((a, b) => Number(a[0]) - Number(b[0]));
      total += ents.length;
      const one = ents.map(([, e]) => "{PianoKeyIdRoot: " + goInt(e.pianoKeyIdRoot) + ", PianoKeySymbolRoot: " + goStr(e.pianoKeySymbolRoot) + ", FormulaId: " + goStr(e.formulaId) + ", ScoreDisplay: " + goSd(e.scoreDisplay) + ", Transform: " + goTransform(e.transform) + ", Cost: " + String(e.cost) + ", Tier: " + goInt(e.tier) + ", IsChordFormula: " + goBool(e.isChordFormula) + ", CnName: " + goStr(e.cnName) + "},").join("");
      goEntries += "  {Mask: 0x" + mask.toString(16).toUpperCase() + ", Entries: []HashEntry{" + one + "}},\n";
      const oneRs = ents.map(([, e]) => "HashEntry { piano_key_id_root: " + rsI8(e.pianoKeyIdRoot) + ", piano_key_symbol_root: " + rsStr(e.pianoKeySymbolRoot) + ", formula_id: " + rsStr(e.formulaId) + ", score_display: " + rsSd(e.scoreDisplay) + ", transform: " + rsTransform(e.transform) + ", cost: " + numLit(e.cost) + ", tier: " + rsI8(e.tier) + ", is_chord_formula: " + rsBool(e.isChordFormula) + ", cn_name: " + rsStr(e.cnName) + " },").join("");
      rsEntries += "  MaskedChordEntries { mask: 0x" + mask.toString(16).toUpperCase() + ", entries: &[" + oneRs + "] },\n";
    }
    parts.push("var ChordHash" + k + " = []MaskedChordEntries{\n" + goEntries + "}");
    rsParts.push("pub static CHORD_HASH_" + k + ": &[MaskedChordEntries] = &[\n" + rsEntries + "];");
  }
  return { go: parts.join("\n\n"), rs: rsParts.join("\n\n"), count: total };
}

function genScaleHash() {
  const table = read("scale-hash");
  const keys = Object.keys(table).sort((a, b) => maskOf(a) - maskOf(b));
  let goEntries = "";
  let rsEntries = "";
  let total = 0;
  for (const key of keys) {
    const mask = maskOf(key);
    const ents: any[] = table[key];
    total += ents.length;
    const one = ents.map(e => {
      const spellings = (e.spellings ?? []).map((sp: any) => {
        const notes = (sp.notes ?? []).map((n: any) => "{Step: " + goStr(n[0]) + ", Alter: " + goInt(n[1]) + "}").join(", ");
        const enh = Array.isArray(sp.enharmonicRoot) ? sp.enharmonicRoot : null;
        const goEnhFields = "HasEnharmonicRoot: " + goBool(enh !== null) + ", EnharmonicRootStep: " + goStr(enh ? enh[0] : "") + ", EnharmonicRootAlter: " + goInt(enh ? enh[1] : 0);
        const acc = (sp.accidentals ?? []).map((p: any) => "{Step: " + goStr(p[0]) + ", Count: " + goInt(p[1]) + "}").join(", ");
        return "{RootStep: " + goStr(sp.rootStep) + ", RootAlter: " + goInt(sp.rootAlter) + ", Notes: []SpellingNote{" + notes + "}, KeySignature: " + goInt(sp.keySignature) + ", Accidentals: []AlterCount{" + acc + "}, IsTheoretical: " + goBool(sp.isTheoretical) + ", " + goEnhFields + "}";
      }).join(", ");
      const k2d = Object.entries(e.pianoKeyIdToDegree ?? {}).map(([k, v]) => goInt(k) + ": " + goInt(v)).join(", ");
      const da = Object.entries(e.degreeAlterationsMap ?? {}).sort((a, b) => Number(a[0]) - Number(b[0])).map(([k, v]) => goInt(k) + ": " + goInt(v)).join(", ");
      return "{RootPianoKeyId: " + goInt(e.rootPianoKeyId) + ", RootPianoKeySymbol: " + goStr(e.rootPianoKeySymbol) + ", ScaleModeId: " + goStr(e.scaleModeId) + ", CnName: " + goStr(e.cnName) + ", Type: " + goStr(e.type) + ", Forte: " + goStr(e.forte) + ", Tags: " + goStrs(e.tags) + ", AliasModeIds: " + goStrs(e.aliasModeIds) + ", PianoKeyIds: " + goInts(e.pianoKeyIds) + ", PianoKeyIdToDegree: map[int]int{" + k2d + "}, DegreeAlterations: map[int]int{" + da + "}, Spellings: []Spelling{" + spellings + "}},";
    }).join("");
    goEntries += "  {Mask: 0x" + mask.toString(16).toUpperCase() + ", Entries: []ScaleHashEntry{" + one + "}},\n";
    const oneRs = ents.map(e => {
      const spellings = (e.spellings ?? []).map((sp: any) => {
        const notes = (sp.notes ?? []).map((n: any) => "SpellingNote { step: " + rsStr(n[0]) + ", alter: " + rsI8(n[1]) + " }").join(", ");
        const enhRs = Array.isArray(sp.enharmonicRoot) ? "Some((" + rsStr(sp.enharmonicRoot[0]) + ", " + rsI8(sp.enharmonicRoot[1]) + "))" : "None";
        const accRs = (sp.accidentals ?? []).map((p: any) => "(" + rsStr(p[0]) + ", " + rsI8(p[1]) + ")").join(", ");
        return "Spelling { root_step: " + rsStr(sp.rootStep) + ", root_alter: " + rsI8(sp.rootAlter) + ", notes: &[" + notes + "], key_signature: " + rsI8(sp.keySignature) + ", accidentals: &[" + accRs + "], is_theoretical: " + rsBool(sp.isTheoretical) + ", enharmonic_root: " + enhRs + " }";
      }).join(", ");
      const k2d = Object.entries(e.pianoKeyIdToDegree ?? {}).sort((a, b) => Number(a[0]) - Number(b[0])).map(([k, v]) => "(" + rsI8(k) + ", " + rsI8(v) + ")").join(", ");
      const da = Object.entries(e.degreeAlterationsMap ?? {}).sort((a, b) => Number(a[0]) - Number(b[0])).map(([k, v]) => "(" + rsI8(k) + ", " + rsI8(v) + ")").join(", ");
      return "ScaleHashEntry { root_piano_key_id: " + rsI8(e.rootPianoKeyId) + ", root_piano_key_symbol: " + rsStr(e.rootPianoKeySymbol) + ", scale_mode_id: " + rsStr(e.scaleModeId) + ", cn_name: " + rsStr(e.cnName) + ", itype: " + rsStr(e.type) + ", forte: " + rsStr(e.forte) + ", tags: " + rsStrs(e.tags) + ", alias_mode_ids: " + rsStrs(e.aliasModeIds) + ", piano_key_ids: " + rsI8s(e.pianoKeyIds) + ", piano_key_id_to_degree: &[" + k2d + "], degree_alterations: &[" + da + "], spellings: &[" + spellings + "] },";
    }).join("");
    rsEntries += "  MaskedScaleEntries { mask: 0x" + mask.toString(16).toUpperCase() + ", entries: &[" + oneRs + "] },\n";
  }
  return { go: "var ScaleHash = []MaskedScaleEntries{\n" + goEntries + "}", rs: "pub static SCALE_HASH: &[MaskedScaleEntries] = &[\n" + rsEntries + "];", count: total };
}

function genPcsetNames() {
  const ents = asEntries(read("pcset-formulas"));
  const keys = ents.map(([k]) => k).sort();
  const one = ([k, v]: [string, any]) => goStr(k) + ": {Forte: " + goStr(v.forte) + ", CnName: " + goStr(v.cnName) + ", Name: " + goStr(v.name) + ", Description: " + goStr(v.description) + ", Tags: " + goStrs(v.tags) + "}";
  const go = "var PcsetNameTable = map[string]PcsetNameEntry{\n" + keys.map((k, i) => "  " + one(ents.find(([kk]) => kk === k)!)).join(",\n") + ",\n}";
  const oneRs = ([k, v]: [string, any]) => "(" + rsStr(k) + ", PcsetNameEntry { forte: " + rsStr(v.forte) + ", cn_name: " + rsStr(v.cnName) + ", name: " + rsStr(v.name) + ", description: " + rsStr(v.description) + ", tags: " + rsStrs(v.tags) + " })";
  const rs = "pub static PCSET_NAMES: &[(&str, PcsetNameEntry)] = &[\n" + keys.map((k) => "  " + oneRs(ents.find(([kk]) => kk === k)!)).join(",\n") + ",\n];";
  return { go, rs, count: keys.length };
}

function genNearestChords() {
  const ents = asEntries(read("chord-formulas"));
  const goRows: string[] = [];
  const rsRows: string[] = [];
  for (const [, f] of ents) {
    for (let root = 0; root < 12; root++) {
      const ids = [0, ...(f.semitonesList ?? []).map((s: number) => s % 12)].map((s: number) => (s + root) % 12);
      const sorted = [...new Set(ids)].sort((a, b) => a - b);
      const degs = Object.keys(f.degreeToIntervalMap ?? {}).map(Number).sort((a, b) => a - b);
      const pk2deg: Record<number, number> = { [root % 12]: 1 };
      (f.semitonesList ?? []).forEach((s: number, i: number) => { pk2deg[(s + root) % 12] = degs[i]; });
      const pairs = Object.keys(pk2deg).map(Number).sort((a, b) => a - b).map(k => goInt(k) + ": " + goInt(pk2deg[k])).join(", ");
      goRows.push("  {FormulaId: " + goStr(f.chordFormulaId) + ", Root: " + goInt(root) + ", SortedIds: " + goInts(sorted) + ", PkToDegree: map[int]int{" + pairs + "}},");
      const pairsRs = Object.keys(pk2deg).map(Number).sort((a, b) => a - b).map(k => "(" + rsI8(k) + ", " + rsI8(pk2deg[k]) + ")").join(", ");
      rsRows.push("  NearestChordData { formula_id: " + rsStr(f.chordFormulaId) + ", root: " + rsI8(root) + ", sorted_ids: " + rsI8s(sorted) + ", pk_to_degree: &[" + pairsRs + "] },");
    }
  }
  return { go: "var NearestChords = []NearestChordData{\n" + goRows.join("\n") + "\n}", rs: "pub static NEAREST_CHORDS: &[NearestChordData] = &[\n" + rsRows.join("\n") + "\n];", count: goRows.length };
}

function genScaleInstances() {
  const modes = asEntries(read("scale-modes"));
  const modeIdx: Record<string, number> = {};
  modes.forEach(([, m]: any, i: number) => { modeIdx[m.scaleModeId] = i; });
  const rows = asArray(read("scale-instances"));
  const goRows: string[] = [];
  const rsRows: string[] = [];
  for (const r of rows) {
    const d2pk: number[] = [];
    const d2pkRs: string[] = [];
    for (let d = 1; d <= 7; d++) {
      const v = r.degreeToPianoKeyId[String(d)];
      d2pk.push(v === null || v === undefined ? -1 : v);
      d2pkRs.push(rsI8(v === null || v === undefined ? -1 : v));
    }
    const pk2d: number[] = [];
    const pk2dRs: string[] = [];
    for (let pk = 0; pk < 12; pk++) {
      const v = r.pianoKeyIdToDegree[String(pk)];
      pk2d.push(v === null || v === undefined ? -1 : v);
      pk2dRs.push(rsI8(v === null || v === undefined ? -1 : v));
    }
    const alters: number[] = [0];
    const altersRs: string[] = ["0"];
    for (let d = 2; d <= 7; d++) {
      const v = r.degreeAlterationsMap[String(d)];
      alters.push(v === null || v === undefined ? -1 : v);
      altersRs.push(rsI8(v === null || v === undefined ? -1 : v));
    }
    const scalesGo = r.scales.map((s: any) => {
      const nm: string[] = [];
      for (let d = 1; d <= 7; d++) {
        const n = s.notesMap[String(d)];
        nm.push(n === null || n === undefined ? '{Step: "", Alter: 0, IsNull: true}' : '{Step: ' + goStr(n.step) + ', Alter: ' + goInt(n.alter) + ', IsNull: false}');
      }
      return 'ScaleSpellingRow{TonicStep: ' + goStr(s.tonicStep) + ', TonicAlter: ' + goInt(s.tonicAlter) + ', IsTonicNormal: ' + goBool(s.isTonicNormal) + ', IsTonicEnharmonic: ' + goBool(s.isTonicEnharmonic) + ', AlterNoteCount: ' + goInt(s.alterNoteCount) + ', AlterSum: ' + goInt(s.alterSum) + ', NotesMap: [7]ScaleDegreeSpelling{' + nm.join(', ') + '}}';
    }).join(', ');
    const scalesRs = r.scales.map((s: any) => {
      const nm: string[] = [];
      for (let d = 1; d <= 7; d++) {
        const n = s.notesMap[String(d)];
        nm.push(n === null || n === undefined ? 'None' : 'Some(ScaleDegreeSpelling { step: ' + rsStr(n.step) + ', alter: ' + rsI8(n.alter) + ' })');
      }
      return 'ScaleSpellingRow { tonic_step: ' + rsStr(s.tonicStep) + ', tonic_alter: ' + rsI8(s.tonicAlter) + ', is_tonic_normal: ' + rsBool(s.isTonicNormal) + ', is_tonic_enharmonic: ' + rsBool(s.isTonicEnharmonic) + ', alter_note_count: ' + rsI8(s.alterNoteCount) + ', alter_sum: ' + rsI8(s.alterSum) + ', notes_map: [' + nm.join(', ') + '] }';
    }).join(', ');
    goRows.push('  {PianoKeyIdRoot: ' + goInt(r.pianoKeyIdRoot) + ', ModeIdx: ' + goInt(modeIdx[r.scaleModeId]) + ', PianoKeyIds: ' + goInts(r.pianoKeyIds) + ', PianoKeyIdsSorted: ' + goInts(r.pianoKeyIdsSorted) + ', DegreeToPianoKeyId: [7]int{' + d2pk.join(', ') + '}, PianoKeyIdToDegree: [12]int{' + pk2d.join(', ') + '}, DegreeAlterations: [7]int{' + alters.join(', ') + '}, Scales: []ScaleSpellingRow{' + scalesGo + '}},');
    rsRows.push('  ScaleInstance { piano_key_id_root: ' + rsI8(r.pianoKeyIdRoot) + ', mode_idx: ' + modeIdx[r.scaleModeId] + ', piano_key_ids: ' + rsI8s(r.pianoKeyIds) + ', piano_key_ids_sorted: ' + rsI8s(r.pianoKeyIdsSorted) + ', degree_to_piano_key_id: [' + d2pkRs.join(', ') + '], piano_key_id_to_degree: [' + pk2dRs.join(', ') + '], degree_alterations: [' + altersRs.join(', ') + '], scales: &[' + scalesRs + '] },');
  }
  return { go: "var ScaleInstances = []ScaleInstance{\n" + goRows.join("\n") + "\n}", rs: "pub static SCALE_INSTANCES: &[ScaleInstance] = &[\n" + rsRows.join("\n") + "\n];", count: rows.length };
}

function main() {
  mkdirSync(GO_DIR, { recursive: true });
  mkdirSync(RS_DIR, { recursive: true });
  const banner = "// Code generated by ts-dev/port/generatePortData.ts from static-data/. DO NOT EDIT.";

  const notes = genNotes();
  const intervals = genIntervals();
  const formulas = genFormulas();
  const modes = genModes();
  const sets = genSpecialSets();
  const fifth = genFifth();
  const chordHash = genChordHash();
  const scaleHash = genScaleHash();
  const pcsetNames = genPcsetNames();
  const nearest = genNearestChords();
  const scaleInst = genScaleInstances();

  writeFileSync(join(GO_DIR, "gen_notes.go"), banner + "\n\npackage data\n\nvar Notes = []NoteData{\n" + notes.go + "\n}\n");
  writeFileSync(join(GO_DIR, "gen_intervals.go"), banner + "\n\npackage data\n\nvar Intervals = []IntervalData{\n" + intervals.go + "\n}\n");
  writeFileSync(join(GO_DIR, "gen_chord_formulas.go"), banner + "\n\npackage data\n\nvar ChordFormulas = []ChordFormulaData{\n" + formulas.go + "\n}\n");
  writeFileSync(join(GO_DIR, "gen_scale_modes.go"), banner + "\n\npackage data\n\nvar ScaleModes = []ScaleModeData{\n" + modes.go + "\n}\n");
  writeFileSync(join(GO_DIR, "gen_special_sets.go"), banner + "\n\npackage data\n\nvar SpecialSets = []SpecialSetData{\n" + sets.go + "\n}\n");
  writeFileSync(join(GO_DIR, "gen_fifth.go"), banner + "\n\npackage data\n\nvar Fifth = []FifthData{\n" + fifth.go + "\n}\n");
  writeFileSync(join(GO_DIR, "gen_chord_hash.go"), banner + "\n\npackage data\n\n" + chordHash.go + "\n");
  writeFileSync(join(GO_DIR, "gen_scale_hash.go"), banner + "\n\npackage data\n\n" + scaleHash.go + "\n");
  writeFileSync(join(GO_DIR, "gen_pcset_names.go"), banner + "\n\npackage data\n\n" + pcsetNames.go + "\n");
  writeFileSync(join(GO_DIR, "gen_nearest_chords.go"), banner + "\n\npackage data\n\n" + nearest.go + "\n");
  writeFileSync(join(GO_DIR, "gen_scale_instances.go"), banner + "\n\npackage data\n\n" + scaleInst.go + "\n");

  writeFileSync(join(RS_DIR, "gen_notes.rs"), banner + "\nuse crate::data::types::*;\n\npub static NOTES: &[NoteData] = &[\n" + notes.rs + "\n];\n");
  writeFileSync(join(RS_DIR, "gen_intervals.rs"), banner + "\nuse crate::data::types::*;\n\npub static INTERVALS: &[IntervalData] = &[\n" + intervals.rs + "\n];\n");
  writeFileSync(join(RS_DIR, "gen_chord_formulas.rs"), banner + "\nuse crate::data::types::*;\n\npub static CHORD_FORMULAS: &[ChordFormulaData] = &[\n" + formulas.rs + "\n];\n");
  writeFileSync(join(RS_DIR, "gen_scale_modes.rs"), banner + "\nuse crate::data::types::*;\n\npub static SCALE_MODES: &[ScaleModeData] = &[\n" + modes.rs + "\n];\n");
  writeFileSync(join(RS_DIR, "gen_special_sets.rs"), banner + "\nuse crate::data::types::*;\n\npub static SPECIAL_SETS: &[SpecialSetData] = &[\n" + sets.rs + "\n];\n");
  writeFileSync(join(RS_DIR, "gen_fifth.rs"), banner + "\nuse crate::data::types::*;\n\npub static FIFTH: &[FifthData] = &[\n" + fifth.rs + "\n];\n");
  writeFileSync(join(RS_DIR, "gen_chord_hash.rs"), banner + "\nuse crate::data::types::*;\n\n" + chordHash.rs + "\n");
  writeFileSync(join(RS_DIR, "gen_scale_hash.rs"), banner + "\nuse crate::data::types::*;\n\n" + scaleHash.rs + "\n");
  writeFileSync(join(RS_DIR, "gen_pcset_names.rs"), banner + "\nuse crate::data::types::*;\n\n" + pcsetNames.rs + "\n");
  writeFileSync(join(RS_DIR, "gen_nearest_chords.rs"), banner + "\nuse crate::data::types::*;\n\n" + nearest.rs + "\n");
  writeFileSync(join(RS_DIR, "gen_scale_instances.rs"), banner + "\nuse crate::data::types::*;\n\n" + scaleInst.rs + "\n");

  console.log("notes", notes.count, "| intervals", intervals.count, "| formulas", formulas.count, "| modes", modes.count, "| sets", sets.count, "| fifth", fifth.count, "| chordHash entries", chordHash.count, "| scaleHash entries", scaleHash.count, "| pcsetNames", pcsetNames.count, "| nearestChords", nearest.count, "| scaleInstances", scaleInst.count);
}

main();
