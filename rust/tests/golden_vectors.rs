//! 全量跨语言黄金向量对拍测试（零第三方依赖 JSON 解析器）：
//! - `../test/vectors/golden-vectors.json`（2,040 条）
//! - `../test/vectors/api-v60-vectors.json`（252 条）
//! - 全链路零胶水直通流水线与 `prelude::*` 人体工学验证。

use std::collections::BTreeMap;
use std::path::PathBuf;

use music12::chord::{ChordDegreeInput, TransformPanel, default_chord_degree_interval};
use music12::chordformula;
use music12::find::score_chroma_slice;
use music12::keysig::{alter_step_list_by_num, stave_alter_by_note};
use music12::pianokey;
use music12::prelude::*;

// ==================== 零依赖微型 JSON 解析器 ====================

#[derive(Debug, Clone, PartialEq)]
enum JsonVal {
    Null,
    Bool(bool),
    Num(f64),
    Str(String),
    Arr(Vec<JsonVal>),
    Obj(BTreeMap<String, JsonVal>),
}

impl JsonVal {
    fn as_obj(&self) -> &BTreeMap<String, JsonVal> {
        match self {
            JsonVal::Obj(m) => m,
            other => panic!("expected JSON object, got {:?}", other),
        }
    }
    fn as_arr(&self) -> &[JsonVal] {
        match self {
            JsonVal::Arr(v) => v,
            other => panic!("expected JSON array, got {:?}", other),
        }
    }
    fn as_str(&self) -> &str {
        match self {
            JsonVal::Str(s) => s,
            other => panic!("expected JSON string, got {:?}", other),
        }
    }
    fn as_opt_str(&self) -> Option<&str> {
        match self {
            JsonVal::Null => None,
            JsonVal::Str(s) => Some(s),
            other => panic!("expected JSON string or null, got {:?}", other),
        }
    }
    fn as_bool(&self) -> bool {
        match self {
            JsonVal::Bool(b) => *b,
            other => panic!("expected JSON bool, got {:?}", other),
        }
    }
    fn as_f64(&self) -> f64 {
        match self {
            JsonVal::Num(n) => *n,
            other => panic!("expected JSON number, got {:?}", other),
        }
    }
    fn as_i64(&self) -> i64 {
        self.as_f64().round() as i64
    }
    fn as_opt_i64(&self) -> Option<i64> {
        match self {
            JsonVal::Null => None,
            JsonVal::Num(n) => Some(n.round() as i64),
            other => panic!("expected JSON number or null, got {:?}", other),
        }
    }
    fn get(&self, key: &str) -> Option<&JsonVal> {
        self.as_obj().get(key)
    }
    fn req(&self, key: &str) -> &JsonVal {
        self.get(key)
            .unwrap_or_else(|| panic!("missing key {:?} in {:?}", key, self))
    }
}

struct JsonParser<'a> {
    bytes: &'a [u8],
    pos: usize,
}

impl<'a> JsonParser<'a> {
    fn new(src: &'a str) -> Self {
        Self {
            bytes: src.as_bytes(),
            pos: 0,
        }
    }

    fn skip_ws(&mut self) {
        while self.pos < self.bytes.len() {
            match self.bytes[self.pos] {
                b' ' | b'\t' | b'\r' | b'\n' => self.pos += 1,
                _ => break,
            }
        }
    }

    fn peek(&self) -> Option<u8> {
        self.bytes.get(self.pos).copied()
    }

    fn parse_val(&mut self) -> JsonVal {
        self.skip_ws();
        match self.peek().expect("unexpected EOF in JSON") {
            b'{' => self.parse_obj(),
            b'[' => self.parse_arr(),
            b'"' => JsonVal::Str(self.parse_str()),
            b't' => {
                assert_eq!(&self.bytes[self.pos..self.pos + 4], b"true");
                self.pos += 4;
                JsonVal::Bool(true)
            }
            b'f' => {
                assert_eq!(&self.bytes[self.pos..self.pos + 5], b"false");
                self.pos += 5;
                JsonVal::Bool(false)
            }
            b'n' => {
                assert_eq!(&self.bytes[self.pos..self.pos + 4], b"null");
                self.pos += 4;
                JsonVal::Null
            }
            b'-' | b'0'..=b'9' => self.parse_num(),
            other => panic!("unexpected JSON byte {} at {}", other as char, self.pos),
        }
    }

    fn parse_obj(&mut self) -> JsonVal {
        self.pos += 1; // '{'
        let mut map = BTreeMap::new();
        self.skip_ws();
        if self.peek() == Some(b'}') {
            self.pos += 1;
            return JsonVal::Obj(map);
        }
        loop {
            self.skip_ws();
            let k = self.parse_str();
            self.skip_ws();
            assert_eq!(self.bytes[self.pos], b':');
            self.pos += 1;
            let v = self.parse_val();
            map.insert(k, v);
            self.skip_ws();
            match self.bytes[self.pos] {
                b',' => self.pos += 1,
                b'}' => {
                    self.pos += 1;
                    break;
                }
                other => panic!("expected ',' or '}}' in object, got {}", other as char),
            }
        }
        JsonVal::Obj(map)
    }

    fn parse_arr(&mut self) -> JsonVal {
        self.pos += 1; // '['
        let mut arr = Vec::new();
        self.skip_ws();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return JsonVal::Arr(arr);
        }
        loop {
            let v = self.parse_val();
            arr.push(v);
            self.skip_ws();
            match self.bytes[self.pos] {
                b',' => self.pos += 1,
                b']' => {
                    self.pos += 1;
                    break;
                }
                other => panic!("expected ',' or ']' in array, got {}", other as char),
            }
        }
        JsonVal::Arr(arr)
    }

    fn parse_hex4(&mut self) -> u16 {
        let hex = std::str::from_utf8(&self.bytes[self.pos..self.pos + 4]).expect("utf8 hex");
        self.pos += 4;
        u16::from_str_radix(hex, 16).expect("valid hex4")
    }

    fn parse_str(&mut self) -> String {
        assert_eq!(self.bytes[self.pos], b'"');
        self.pos += 1;
        let mut out = String::new();
        let src = std::str::from_utf8(self.bytes).expect("valid utf8 json");
        while self.pos < self.bytes.len() {
            let b = self.bytes[self.pos];
            if b == b'"' {
                self.pos += 1;
                return out;
            }
            if b == b'\\' {
                self.pos += 1;
                let esc = self.bytes[self.pos];
                self.pos += 1;
                match esc {
                    b'"' => out.push('"'),
                    b'\\' => out.push('\\'),
                    b'/' => out.push('/'),
                    b'b' => out.push('\u{0008}'),
                    b'f' => out.push('\u{000C}'),
                    b'n' => out.push('\n'),
                    b'r' => out.push('\r'),
                    b't' => out.push('\t'),
                    b'u' => {
                        let code = self.parse_hex4();
                        if (0xD800..=0xDBFF).contains(&code) {
                            assert_eq!(&self.bytes[self.pos..self.pos + 2], b"\\u");
                            self.pos += 2;
                            let low = self.parse_hex4();
                            let cp =
                                0x10000 + (((code as u32 - 0xD800) << 10) | (low as u32 - 0xDC00));
                            out.push(char::from_u32(cp).expect("valid surrogate pair"));
                        } else {
                            out.push(char::from_u32(code as u32).expect("valid unicode scalar"));
                        }
                    }
                    other => panic!("unknown escape \\{}", other as char),
                }
            } else {
                let ch = src[self.pos..].chars().next().expect("valid char");
                out.push(ch);
                self.pos += ch.len_utf8();
            }
        }
        panic!("unterminated JSON string");
    }

    fn parse_num(&mut self) -> JsonVal {
        let start = self.pos;
        if self.peek() == Some(b'-') {
            self.pos += 1;
        }
        while self.pos < self.bytes.len()
            && matches!(
                self.bytes[self.pos],
                b'0'..=b'9' | b'.' | b'e' | b'E' | b'+' | b'-'
            )
        {
            self.pos += 1;
        }
        let s = std::str::from_utf8(&self.bytes[start..self.pos]).expect("utf8 num");
        JsonVal::Num(s.parse::<f64>().expect("valid f64"))
    }
}

fn load_vectors(filename: &str) -> Vec<JsonVal> {
    let path = PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("../test/vectors")
        .join(filename);
    let content = std::fs::read_to_string(&path)
        .unwrap_or_else(|e| panic!("failed to read {}: {}", path.display(), e));
    let mut parser = JsonParser::new(&content);
    let root = parser.parse_val();
    match root {
        JsonVal::Arr(v) => v,
        _ => panic!("vector file must be a JSON array"),
    }
}

fn json_u8_vec(v: &JsonVal) -> Vec<u8> {
    v.as_arr().iter().map(|x| x.as_i64() as u8).collect()
}

fn json_i32_vec(v: &JsonVal) -> Vec<i32> {
    v.as_arr().iter().map(|x| x.as_i64() as i32).collect()
}

fn json_str_vec(v: &JsonVal) -> Vec<String> {
    v.as_arr().iter().map(|x| x.as_str().to_string()).collect()
}

fn assert_close(actual: f64, expected: f64, tol: f64, ctx: &str) {
    assert!(
        (actual - expected).abs() <= tol,
        "{}: actual={} expected={} tol={}",
        ctx,
        actual,
        expected,
        tol
    );
}

// ==================== 1. golden-vectors.json 全量 2,040 条对拍 ====================

#[test]
fn golden_vectors_2040_parity() {
    let vectors = load_vectors("golden-vectors.json");
    assert_eq!(vectors.len(), 2040, "expected 2040 golden vectors");

    for v in &vectors {
        let id = v.req("id").as_str();
        let module = v.req("module").as_str();
        let func = v.req("fn").as_str();
        let input = v.req("input");
        let output = v.req("output");

        match (module, func) {
            ("Note", "constructor") => {
                let n = Note::new(
                    input.req("step").as_str(),
                    input.req("alter").as_i64() as i8,
                    input.req("octave").as_i64() as i32,
                )
                .unwrap_or_else(|e| panic!("{}: {}", id, e));
                assert_eq!(
                    n.pitch_value(),
                    output.req("pitchValue").as_i64() as i32,
                    "{}",
                    id
                );
                assert_eq!(
                    n.piano_key_id(),
                    output.req("pianoKeyId").as_i64() as u8,
                    "{}",
                    id
                );
                assert_eq!(n.art_name(), output.req("artName").as_str(), "{}", id);
                assert_eq!(n.is_normal(), output.req("isNormal").as_bool(), "{}", id);
                assert_eq!(n.is_black(), output.req("isBlack").as_bool(), "{}", id);
            }
            ("Note", "semitoneMove") => {
                let n = Note::new(
                    input.req("step").as_str(),
                    input.req("alter").as_i64() as i8,
                    input.req("octave").as_i64() as i32,
                )
                .unwrap();
                let res = n
                    .semitone_move(input.req("move").as_i64() as i32)
                    .unwrap_or_else(|e| panic!("{}: {}", id, e));
                assert_eq!(res.step(), output.req("step").as_str(), "{}", id);
                assert_eq!(res.alter(), output.req("alter").as_i64() as i8, "{}", id);
                assert_eq!(res.octave, output.req("octave").as_i64() as i32, "{}", id);
            }
            ("Note", "getNoteByInterval") => {
                let n = Note::new(
                    input.req("step").as_str(),
                    input.req("alter").as_i64() as i8,
                    input.req("octave").as_i64() as i32,
                )
                .unwrap();
                let itype = IntervalType::parse(input.req("intervalType").as_str()).unwrap();
                let iv = Interval::new(itype, input.req("intervalNum").as_i64() as i32).unwrap();
                let res = n.get_note_by_interval(&iv, true).unwrap();
                assert_eq!(res.step(), output.req("step").as_str(), "{}", id);
                assert_eq!(res.alter(), output.req("alter").as_i64() as i8, "{}", id);
                assert_eq!(res.octave, output.req("octave").as_i64() as i32, "{}", id);
            }
            ("Interval", "constructor") => {
                let itype = IntervalType::parse(input.req("type").as_str()).unwrap();
                let iv = Interval::new(itype, input.req("num").as_i64() as i32).unwrap();
                assert_eq!(
                    iv.semitone_gap,
                    output.req("semitoneGap").as_i64() as i32,
                    "{}",
                    id
                );
                assert_eq!(
                    iv.semitone_gap_within_octave,
                    output.req("semitoneGapWithinOctave").as_i64() as i32,
                    "{}",
                    id
                );
                assert_eq!(iv.is_natural, output.req("isNatural").as_bool(), "{}", id);
                assert_eq!(iv.cn_prefix, output.req("cnPrefix").as_str(), "{}", id);
            }
            ("Scale", "constructor") => {
                let sc = Scale::new(
                    input.req("rootPianoKeyId").as_i64() as u8,
                    input.req("scaleModeId").as_str(),
                )
                .unwrap();
                assert_eq!(
                    sc.scale_mode_id(),
                    output.req("scaleModeId").as_str(),
                    "{}",
                    id
                );
                assert_eq!(sc.profile_id(), output.req("profileId").as_str(), "{}", id);
                assert_eq!(
                    sc.piano_key_ids(),
                    json_u8_vec(output.req("pianoKeyIds")),
                    "{}",
                    id
                );
                assert_eq!(
                    sc.piano_key_ids_sorted(),
                    json_u8_vec(output.req("pianoKeyIdsSorted")),
                    "{}",
                    id
                );
                assert_eq!(
                    sc.key_mask(),
                    output.req("keyMask").as_i64() as u16,
                    "{}",
                    id
                );
                assert_eq!(sc.mode_name(), output.req("modeName").as_str(), "{}", id);
                assert_eq!(
                    sc.tonic_quality(),
                    output.req("tonicQuality").as_str(),
                    "{}",
                    id
                );
            }
            ("Chord", "constructor") => {
                let skel = SkeletonId::parse(input.req("skeletonId").as_str()).unwrap();
                let ch = Chord::new(input.req("rootPianoKeyId").as_i64() as u8, skel).unwrap();
                assert_eq!(
                    ch.skeleton_id().as_str(),
                    output.req("skeletonId").as_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.triad_skeleton_id().as_str(),
                    output.req("triadSkeletonId").as_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.is_skeleton(),
                    output.req("isSkeleton").as_bool(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.matched_formula_id(),
                    output.req("matchedFormulaId").as_opt_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.piano_key_ids(),
                    json_u8_vec(output.req("pianoKeyIds")),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.piano_key_ids_sorted(),
                    json_u8_vec(output.req("pianoKeyIdsSorted")),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.key_mask(),
                    output.req("keyMask").as_i64() as u16,
                    "{}",
                    id
                );
                assert_eq!(
                    ch.notes_num(),
                    output.req("notesNum").as_i64() as usize,
                    "{}",
                    id
                );
                assert_eq!(
                    ch.base_symbol(),
                    output.req("baseSymbol").as_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.score_symbol(),
                    output.req("scoreSymbol").as_str(),
                    "{}",
                    id
                );
            }
            ("ChordFormula", "bijection") => {
                // 使用公开 API：从第一层词典元数据取 (skeletonId, decorations) 经 Chord::new + set 验证 97/97 双射不变量
                let root = input.req("rootPianoKeyId").as_i64() as u8;
                let fid = input.req("chordFormulaId").as_str();
                let meta = chordformula::meta_by_id(fid).unwrap();
                let skel = SkeletonId::parse(meta.skeleton_id).unwrap();
                let mut ch = Chord::new(root, skel).unwrap();
                for &(deg, val) in meta.decorations {
                    if val == "omit" {
                        ch.set_omit(deg).unwrap();
                    } else {
                        let std = default_chord_degree_interval(deg).unwrap();
                        if val == std {
                            ch.set(deg).unwrap();
                        } else if val == "aug" {
                            ch.set(format!("#{}", deg).as_str()).unwrap();
                        } else if (std == "maj" && val == "min") || (std == "p" && val == "dim") {
                            ch.set(format!("b{}", deg).as_str()).unwrap();
                        } else {
                            panic!("{}: unexpected decoration {}:{}", id, deg, val);
                        }
                    }
                }
                assert_eq!(
                    ch.skeleton_id().as_str(),
                    output.req("skeletonId").as_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.triad_skeleton_id().as_str(),
                    output.req("triadSkeletonId").as_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.is_skeleton(),
                    output.req("isSkeleton").as_bool(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.matched_formula_id(),
                    output.req("matchedFormulaId").as_opt_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.piano_key_ids(),
                    json_u8_vec(output.req("pianoKeyIds")),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.piano_key_ids_sorted(),
                    json_u8_vec(output.req("pianoKeyIdsSorted")),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.key_mask(),
                    output.req("keyMask").as_i64() as u16,
                    "{}",
                    id
                );
                assert_eq!(
                    ch.notes_num(),
                    output.req("notesNum").as_i64() as usize,
                    "{}",
                    id
                );
                assert_eq!(
                    ch.score_symbol(),
                    output.req("scoreSymbol").as_str(),
                    "{}",
                    id
                );
            }
            ("Chord", "set7") => {
                let skel = SkeletonId::parse(input.req("skeletonId").as_str()).unwrap();
                let mut ch = Chord::new(input.req("rootPianoKeyId").as_i64() as u8, skel).unwrap();
                ch.set(input.req("set").as_i64() as u8).unwrap();
                assert_eq!(
                    ch.skeleton_id().as_str(),
                    output.req("skeletonId").as_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.matched_formula_id(),
                    output.req("matchedFormulaId").as_opt_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.piano_key_ids(),
                    json_u8_vec(output.req("pianoKeyIds")),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.notes_num(),
                    output.req("notesNum").as_i64() as usize,
                    "{}",
                    id
                );
            }
            ("Chord", "setSus4") => {
                let skel = SkeletonId::parse(input.req("skeletonId").as_str()).unwrap();
                let mut ch = Chord::new(input.req("rootPianoKeyId").as_i64() as u8, skel).unwrap();
                ch.set_sus(input.req("sus").as_i64() as u8).unwrap();
                assert_eq!(
                    ch.skeleton_id().as_str(),
                    output.req("skeletonId").as_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.matched_formula_id(),
                    output.req("matchedFormulaId").as_opt_str(),
                    "{}",
                    id
                );
                assert_eq!(
                    ch.piano_key_ids(),
                    json_u8_vec(output.req("pianoKeyIds")),
                    "{}",
                    id
                );
            }
            ("Find", "findChord") => {
                let midi = json_i32_vec(input.req("midiPitchList"));
                let got = find_chord(&midi, &FindConfig::default()).unwrap();
                let want_arr = output.as_arr();
                assert_eq!(got.len().min(3), want_arr.len(), "{}", id);
                for (r, exp) in got.iter().take(3).zip(want_arr.iter()) {
                    match r {
                        FindResult::Chord(c) => {
                            assert_eq!(
                                c.root_piano_key_id,
                                exp.req("rootPianoKeyId").as_i64() as u8,
                                "{}",
                                id
                            );
                            assert_eq!(
                                c.bass_piano_key_id,
                                exp.req("bassPianoKeyId").as_i64() as u8,
                                "{}",
                                id
                            );
                            assert_eq!(
                                c.is_root_position,
                                exp.req("isRootPosition").as_bool(),
                                "{}",
                                id
                            );
                            assert_eq!(c.is_inversion, exp.req("isInversion").as_bool(), "{}", id);
                            assert_eq!(c.entry.formula_id, exp.req("formulaId").as_str(), "{}", id);
                            assert_eq!(c.is_exact, exp.req("isExact").as_bool(), "{}", id);
                            assert_close(c.entry.cost, exp.req("cost").as_f64(), 1e-9, id);
                            assert_eq!(c.entry.tier, exp.req("tier").as_i64() as u8, "{}", id);
                        }
                        FindResult::Pcset(_) => {
                            assert_eq!(exp.req("type").as_str(), "pcset", "{}", id);
                        }
                    }
                }
            }
            ("KeySignature", "getAlterStepListByNum") => {
                let got = alter_step_list_by_num(input.req("num").as_i64() as i32).unwrap();
                assert_eq!(
                    got.into_iter().map(str::to_string).collect::<Vec<_>>(),
                    json_str_vec(output),
                    "{}",
                    id
                );
            }
            ("KeySignature", "getStaveAlterByNote") => {
                let got = stave_alter_by_note(
                    input.req("step").as_str(),
                    input.req("alter").as_i64() as i32,
                )
                .unwrap();
                let want = output.as_arr();
                assert_eq!(got.len(), want.len(), "{}", id);
                for (row, exp) in got.iter().zip(want.iter()) {
                    assert_eq!(row.raw_note_step, exp.req("rawNoteStep").as_str(), "{}", id);
                    assert_eq!(
                        row.raw_note_alter,
                        exp.req("rawNoteAlter").as_i64() as i8,
                        "{}",
                        id
                    );
                    assert_eq!(row.mode, exp.req("mode").as_str(), "{}", id);
                    assert_eq!(
                        row.raw_stave_alters,
                        exp.req("rawStaveAlters").as_i64() as i8,
                        "{}",
                        id
                    );
                    assert_eq!(row.circle_id, exp.req("circleID").as_i64() as i8, "{}", id);
                }
            }
            ("CircleOfFifths", "getFifthCircleByAlter") => {
                let c = music12::fifth::fifth_circle_by_alter(input.req("alter").as_i64() as i32)
                    .unwrap();
                assert_eq!(
                    c.radix_base(),
                    output.req("radixBase").as_i64() as i32,
                    "{}",
                    id
                );
            }
            ("PianoKey", "fromPitchInt") => {
                let pitch = input.req("pitchInt").as_i64() as i32;
                let (oct, pk) = pianokey::from_pitch_int(pitch);
                assert_eq!(
                    pianokey::is_black(pk),
                    output.req("isBlack").as_bool(),
                    "{}",
                    id
                );
                assert_eq!(
                    oct * 12 + pk as i32,
                    output.req("pitchValue").as_i64() as i32,
                    "{}",
                    id
                );
            }
            other => panic!(
                "unhandled golden vector ({}, {}) id={}",
                other.0, other.1, id
            ),
        }
    }
}

// ==================== 2. api-v60-vectors.json 全量 252 条对拍 ====================

fn apply_chord_ops(
    root: u8,
    skeleton_str: &str,
    ops: Option<&JsonVal>,
) -> Result<Chord, Music12Error> {
    let mut chord = Chord::from_skeleton_str(root, skeleton_str)?;
    if let Some(arr) = ops {
        for step in arr.as_arr() {
            match step.req("op").as_str() {
                "set" => {
                    let args: Vec<ChordDegreeInput<'_>> = step
                        .req("args")
                        .as_arr()
                        .iter()
                        .map(|a| match a {
                            JsonVal::Num(n) => ChordDegreeInput::Num(n.round() as u8),
                            JsonVal::Str(s) => ChordDegreeInput::Str(s.as_str()),
                            _ => panic!("unexpected set arg"),
                        })
                        .collect();
                    chord.set(args)?;
                }
                "ext" => {
                    chord.ext(step.req("arg").as_i64() as u8)?;
                }
                "setSus" => {
                    let arg = step.get("arg").map(|x| x.as_i64() as u8).unwrap_or(2);
                    chord.set_sus(arg)?;
                }
                "setOmit" => {
                    let args = json_u8_vec(step.req("args"));
                    chord.set_omit(args)?;
                }
                "unset" => {
                    let args = json_u8_vec(step.req("args"));
                    chord.unset(args)?;
                }
                "clearDecorations" => {
                    chord.clear_decorations();
                }
                "toSkeleton" => {
                    chord = chord.to_skeleton();
                }
                "toTriadSkeleton" => {
                    chord = chord.to_triad_skeleton();
                }
                other => panic!("unknown chord op {}", other),
            }
        }
    }
    Ok(chord)
}

fn parse_pk_inputs_json(v: &JsonVal) -> Vec<PianoKeyInput> {
    let one = |item: &JsonVal| match item {
        JsonVal::Num(n) => PianoKeyInput::Id(n.round() as i32),
        JsonVal::Str(s) => PianoKeyInput::Symbol(s.clone()),
        _ => panic!("unexpected pk input"),
    };
    match v {
        JsonVal::Arr(arr) => arr.iter().map(one).collect(),
        other => vec![one(other)],
    }
}

fn parse_hash_transform_json(v: &JsonVal) -> HashTransform {
    let mut t = HashTransform::default();
    let collect = |field: &JsonVal| -> Vec<u8> {
        match field {
            JsonVal::Num(n) => vec![n.round() as u8],
            JsonVal::Arr(arr) => arr.iter().map(|x| x.as_i64() as u8).collect(),
            _ => Vec::new(),
        }
    };
    if let Some(f) = v.get("omit") {
        t.omit = collect(f);
    }
    if let Some(f) = v.get("sharp") {
        t.sharp = collect(f);
    }
    if let Some(f) = v.get("flat") {
        t.flat = collect(f);
    }
    if let Some(f) = v.get("add") {
        t.add = collect(f);
    }
    t
}

fn parse_format_input_json(v: &JsonVal) -> FormatChordInput {
    let decorations = v.get("decorations").map(|d| {
        let mut map = TransformPanel::new();
        for (k, val) in d.as_obj() {
            if let Ok(deg) = k.parse::<u8>()
                && let JsonVal::Str(s) = val
            {
                map.insert(deg, s.clone());
            }
        }
        map
    });
    FormatChordInput {
        root_piano_key_id: v.req("rootPianoKeyId").as_i64() as u8,
        skeleton_id: v
            .get("skeletonId")
            .and_then(|s| s.as_opt_str())
            .and_then(SkeletonId::parse),
        decorations,
        formula_id: v
            .get("formulaId")
            .and_then(|s| s.as_opt_str())
            .map(str::to_string),
        is_chord_formula: v.get("isChordFormula").map(|b| b.as_bool()),
        cn_name: v
            .get("cnName")
            .and_then(|s| s.as_opt_str())
            .map(str::to_string),
        transform: v.get("transform").map(parse_hash_transform_json),
        bass_piano_key_id: v
            .get("bassPianoKeyId")
            .and_then(|n| n.as_opt_i64())
            .map(|n| n as u8),
        midi_pitch_list: v.get("midiPitchList").map(json_i32_vec),
    }
}

fn parse_key_context_json(v: &JsonVal) -> KeyContext {
    KeyContext {
        tonic_piano_key_id: v.req("tonicPianoKeyId").as_i64() as u8,
        mode: KeyMode::parse(v.req("mode").as_str()).unwrap(),
        stave_alters: v
            .get("staveAlters")
            .and_then(|x| x.as_opt_i64())
            .map(|n| n as i8),
    }
}

fn parse_chroma_config_json(v: Option<&JsonVal>) -> ChromaScoreConfig {
    let mut cfg = ChromaScoreConfig::default();
    let Some(obj) = v else {
        return cfg;
    };
    if let Some(bc) = obj.get("bassChroma") {
        let mut arr = [0.0f32; 12];
        for (i, x) in bc.as_arr().iter().enumerate() {
            arr[i] = x.as_f64() as f32;
        }
        cfg.bass_chroma = Some(arr);
    }
    if let Some(tk) = obj.get("topK") {
        cfg.top_k = tk.as_i64().max(0) as usize;
    }
    if let Some(p) = obj.get("preset") {
        cfg.preset = ChromaPreset::parse(p.as_str()).unwrap();
    }
    if let Some(fids) = obj.get("formulaIds") {
        cfg.formula_ids = Some(json_str_vec(fids));
    }
    if let Some(tags) = obj.get("tags") {
        cfg.tags = json_str_vec(tags);
    }
    if let Some(ip) = obj.get("includePowerChord") {
        cfg.include_power_chord = ip.as_bool();
    }
    if let Some(v) = obj.get("extraTonePenalty") {
        cfg.extra_tone_penalty = v.as_f64();
    }
    if let Some(v) = obj.get("missingTonePenalty") {
        cfg.missing_tone_penalty = v.as_f64();
    }
    if let Some(v) = obj.get("rootBias") {
        cfg.root_bias = v.as_f64();
    }
    if let Some(v) = obj.get("bassWeight") {
        cfg.bass_weight = v.as_f64();
    }
    if let Some(v) = obj.get("complexityPenalty") {
        cfg.complexity_penalty = v.as_f64();
    }
    cfg
}

fn assert_chroma_candidates(got: &[ChromaChordCandidate], want: &JsonVal, tol: f64, id: &str) {
    let want_arr = want.as_arr();
    assert_eq!(got.len(), want_arr.len(), "{}", id);
    for (i, (c, exp)) in got.iter().zip(want_arr.iter()).enumerate() {
        let ctx = format!("{}[{}]", id, i);
        assert_eq!(
            c.root_piano_key_id,
            exp.req("rootPianoKeyId").as_i64() as u8,
            "{}",
            ctx
        );
        assert_eq!(
            c.skeleton_id.map(|s| s.as_str()),
            exp.req("skeletonId").as_opt_str(),
            "{}",
            ctx
        );
        assert_eq!(c.formula_id, exp.req("formulaId").as_str(), "{}", ctx);
        assert_close(c.score, exp.req("score").as_f64(), tol, &ctx);
        assert_close(
            c.matched_energy,
            exp.req("matchedEnergy").as_f64(),
            tol,
            &ctx,
        );
        assert_close(c.extra_energy, exp.req("extraEnergy").as_f64(), tol, &ctx);
        assert_close(c.coverage, exp.req("coverage").as_f64(), tol, &ctx);
        assert_eq!(c.notes_num, exp.req("notesNum").as_i64() as u8, "{}", ctx);
        assert_eq!(
            c.bass_piano_key_id,
            exp.req("bassPianoKeyId").as_opt_i64().map(|n| n as u8),
            "{}",
            ctx
        );
    }
}

fn check_expected_err(res_err: Result<(), Music12Error>, vec: &JsonVal, id: &str) {
    let err = res_err.expect_err(&format!("{} expected error", id));
    if let Some(sub) = vec.get("errorContains").and_then(|s| s.as_opt_str())
        && !sub.is_empty()
    {
        let msg = err.to_string();
        assert!(
            msg.to_lowercase().contains(&sub.to_lowercase()),
            "{}: error {:?} did not contain {:?}",
            id,
            msg,
            sub
        );
    }
}

#[test]
fn api_v60_vectors_252_parity() {
    let vectors = load_vectors("api-v60-vectors.json");
    assert_eq!(vectors.len(), 252, "expected 252 api-v60 vectors");

    for v in &vectors {
        let id = v.req("id").as_str();
        let func = v.req("fn").as_str();
        let input = v.req("input");
        let expect_err = v.req("expectError").as_bool();
        let tol = v.get("tolerance").map(|t| t.as_f64()).unwrap_or(1e-6);

        match func {
            "chordSkeleton" => {
                let res = apply_chord_ops(
                    input.req("rootPianoKeyId").as_i64() as u8,
                    input.req("skeletonId").as_str(),
                    input.get("ops"),
                );
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    let ch = res.unwrap_or_else(|e| panic!("{}: {}", id, e));
                    let out = v.req("output");
                    assert_eq!(
                        ch.root_piano_key_id(),
                        out.req("rootPianoKeyId").as_i64() as u8,
                        "{}",
                        id
                    );
                    assert_eq!(
                        ch.skeleton_id().as_str(),
                        out.req("skeletonId").as_str(),
                        "{}",
                        id
                    );
                    assert_eq!(
                        ch.triad_skeleton_id().as_str(),
                        out.req("triadSkeletonId").as_str(),
                        "{}",
                        id
                    );
                    assert_eq!(ch.is_skeleton(), out.req("isSkeleton").as_bool(), "{}", id);
                    assert_eq!(
                        ch.has_decorations(),
                        out.req("hasDecorations").as_bool(),
                        "{}",
                        id
                    );
                    assert_eq!(
                        ch.matched_formula_id(),
                        out.req("matchedFormulaId").as_opt_str(),
                        "{}",
                        id
                    );
                    assert_eq!(ch.score_symbol(), out.req("scoreSymbol").as_str(), "{}", id);
                    assert_eq!(
                        ch.piano_key_ids(),
                        json_u8_vec(out.req("pianoKeyIds")),
                        "{}",
                        id
                    );
                    assert_eq!(
                        ch.piano_key_ids_sorted(),
                        json_u8_vec(out.req("pianoKeyIdsSorted")),
                        "{}",
                        id
                    );
                    assert_eq!(ch.key_mask(), out.req("keyMask").as_i64() as u16, "{}", id);
                    assert_eq!(
                        ch.notes_num(),
                        out.req("notesNum").as_i64() as usize,
                        "{}",
                        id
                    );
                }
            }
            "chordSpelling" => {
                let res: Result<(ChordSpelling, Vec<i32>), Music12Error> = (|| {
                    let ch = apply_chord_ops(
                        input.req("rootPianoKeyId").as_i64() as u8,
                        input.req("skeletonId").as_str(),
                        input.get("ops"),
                    )?;
                    let sp = if input.req("method").as_str() == "preferred" {
                        ch.get_preferred_spelling(input.get("prefer").and_then(|s| s.as_opt_str()))
                    } else {
                        ch.get_spelling(
                            input.req("step").as_str(),
                            input
                                .get("alter")
                                .and_then(|x| x.as_opt_i64())
                                .map(|n| n as i8),
                        )?
                    };
                    let oct = input
                        .get("rootOctave")
                        .map(|x| x.as_i64() as i8)
                        .unwrap_or(4);
                    let notes = spelling_to_notes(&sp, oct)?;
                    let pvs = notes.into_iter().map(|n| n.pitch_value()).collect();
                    Ok((sp, pvs))
                })();
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    let (sp, pvs) = res.unwrap_or_else(|e| panic!("{}: {}", id, e));
                    let out = v.req("output");
                    assert_eq!(sp.root_step, out.req("rootStep").as_str(), "{}", id);
                    assert_eq!(sp.root_alter, out.req("rootAlter").as_i64() as i8, "{}", id);
                    let want_notes = out.req("notes").as_arr();
                    assert_eq!(sp.notes.len(), want_notes.len(), "{}", id);
                    for (n, wn) in sp.notes.iter().zip(want_notes.iter()) {
                        assert_eq!(n.degree, wn.req("degree").as_i64() as u8, "{}", id);
                        assert_eq!(n.step, wn.req("step").as_str(), "{}", id);
                        assert_eq!(n.alter, wn.req("alter").as_i64() as i8, "{}", id);
                        assert_eq!(
                            n.octave_offset,
                            wn.req("octaveOffset").as_i64() as i8,
                            "{}",
                            id
                        );
                        assert_eq!(
                            n.piano_key_id,
                            wn.req("pianoKeyId").as_i64() as u8,
                            "{}",
                            id
                        );
                    }
                    assert_eq!(
                        sp.natural_notes_num,
                        out.req("naturalNotesNum").as_i64() as usize,
                        "{}",
                        id
                    );
                    assert_eq!(
                        sp.altered_notes_num,
                        out.req("alteredNotesNum").as_i64() as usize,
                        "{}",
                        id
                    );
                    assert_eq!(
                        sp.single_altered_num,
                        out.req("singleAlteredNum").as_i64() as usize,
                        "{}",
                        id
                    );
                    assert_eq!(
                        sp.double_altered_num,
                        out.req("doubleAlteredNum").as_i64() as usize,
                        "{}",
                        id
                    );
                    assert_eq!(sp.alter_sum, out.req("alterSum").as_i64() as i32, "{}", id);
                    assert_eq!(
                        sp.abs_alter_sum,
                        out.req("absAlterSum").as_i64() as i32,
                        "{}",
                        id
                    );
                    assert_eq!(
                        sp.is_theoretical,
                        out.req("isTheoretical").as_bool(),
                        "{}",
                        id
                    );
                    let want_enh = match out.req("enharmonicRoot") {
                        JsonVal::Null => None,
                        JsonVal::Arr(arr) => {
                            Some((arr[0].as_str().to_string(), arr[1].as_i64() as i8))
                        }
                        _ => panic!("unexpected enharmonicRoot"),
                    };
                    assert_eq!(sp.enharmonic_root, want_enh, "{}", id);
                    assert_eq!(pvs, json_i32_vec(out.req("pitchValues")), "{}", id);
                }
            }
            "parseChordSymbol" => {
                let res = parse_chord_symbol(input.req("symbol").as_str());
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    let p = res.unwrap_or_else(|e| panic!("{}: {}", id, e));
                    let out = v.req("output");
                    assert_eq!(p.raw, out.req("raw").as_str(), "{}", id);
                    assert_eq!(p.kind.as_str(), out.req("kind").as_str(), "{}", id);
                    assert_eq!(
                        p.root_step.as_deref(),
                        out.req("rootStep").as_opt_str(),
                        "{}",
                        id
                    );
                    assert_eq!(
                        p.root_alter,
                        out.req("rootAlter").as_opt_i64().map(|n| n as i8),
                        "{}",
                        id
                    );
                    assert_eq!(
                        p.root_piano_key_id,
                        out.req("rootPianoKeyId").as_opt_i64().map(|n| n as u8),
                        "{}",
                        id
                    );
                    assert_eq!(
                        p.bass_step.as_deref(),
                        out.req("bassStep").as_opt_str(),
                        "{}",
                        id
                    );
                    assert_eq!(
                        p.bass_alter,
                        out.req("bassAlter").as_opt_i64().map(|n| n as i8),
                        "{}",
                        id
                    );
                    assert_eq!(
                        p.bass_piano_key_id,
                        out.req("bassPianoKeyId").as_opt_i64().map(|n| n as u8),
                        "{}",
                        id
                    );
                    assert_eq!(
                        p.skeleton_id.map(|s| s.as_str()),
                        out.req("skeletonId").as_opt_str(),
                        "{}",
                        id
                    );
                    assert_eq!(
                        p.formula_id.as_deref(),
                        out.req("formulaId").as_opt_str(),
                        "{}",
                        id
                    );
                    assert_eq!(
                        p.piano_key_ids,
                        json_u8_vec(out.req("pianoKeyIds")),
                        "{}",
                        id
                    );
                    assert_eq!(p.dialect.as_str(), out.req("dialect").as_str(), "{}", id);
                }
            }
            "scaleProfile" => {
                if let Some(alias) = input.get("alias") {
                    let got = resolve_scale_mode_id(alias.as_str()).unwrap();
                    assert_eq!(
                        got,
                        v.req("output").req("resolvedModeId").as_str(),
                        "{}",
                        id
                    );
                } else {
                    let res = get_scale_profile_by_id(input.req("profileId").as_str());
                    if expect_err {
                        check_expected_err(res.map(|_| ()), v, id);
                    } else {
                        let p = res.unwrap();
                        let out = v.req("output");
                        assert_eq!(p.profile_id, out.req("profileId").as_str(), "{}", id);
                        assert_eq!(
                            p.canonical_mode_id,
                            out.req("canonicalModeId").as_str(),
                            "{}",
                            id
                        );
                        assert_eq!(p.cn_name, out.req("cnName").as_str(), "{}", id);
                        assert_eq!(p.system, out.req("system").as_str(), "{}", id);
                        assert_eq!(
                            p.ascending_mode_id,
                            out.req("ascendingModeId").as_opt_str(),
                            "{}",
                            id
                        );
                        assert_eq!(
                            p.descending_mode_id,
                            out.req("descendingModeId").as_opt_str(),
                            "{}",
                            id
                        );
                        let want_degs = out.req("degrees").as_obj();
                        assert_eq!(p.degrees.len(), want_degs.len(), "{}", id);
                        for (k, dv) in want_degs {
                            let d: u8 = k.parse().unwrap();
                            let dp = p.degree_profile(d).expect("degree exists");
                            assert_eq!(dp.role.as_str(), dv.req("role").as_str(), "{}", id);
                            assert_eq!(
                                dp.label,
                                dv.get("label").and_then(|x| x.as_opt_str()),
                                "{}",
                                id
                            );
                            assert_eq!(
                                dp.tendency_to,
                                dv.get("tendencyTo")
                                    .and_then(|x| x.as_opt_i64())
                                    .map(|n| n as u8),
                                "{}",
                                id
                            );
                        }
                        let siblings: Vec<String> = get_scale_profiles(p.canonical_mode_id)
                            .unwrap()
                            .into_iter()
                            .map(|x| x.profile_id.to_string())
                            .collect();
                        assert_eq!(
                            siblings,
                            json_str_vec(out.req("siblingProfileIds")),
                            "{}",
                            id
                        );
                    }
                }
            }
            "scaleSpelling" => {
                let res: Result<ScaleSpelling, Music12Error> = (|| {
                    let sc = Scale::new(
                        input.req("rootPianoKeyId").as_i64() as u8,
                        input.req("modeOrProfileId").as_str(),
                    )?;
                    if input.req("method").as_str() == "preferred" {
                        Ok(sc.get_preferred_spelling(
                            input.get("prefer").and_then(|s| s.as_opt_str()),
                        ))
                    } else {
                        sc.get_spelling(
                            input.req("step").as_str(),
                            input
                                .get("alter")
                                .and_then(|x| x.as_opt_i64())
                                .map(|n| n as i8),
                        )
                    }
                })();
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    let sp = res.unwrap_or_else(|e| panic!("{}: {}", id, e));
                    let out = v.req("output");
                    assert_eq!(sp.root_step, out.req("rootStep").as_str(), "{}", id);
                    assert_eq!(sp.root_alter, out.req("rootAlter").as_i64() as i8, "{}", id);
                    let want_notes = out.req("notes").as_arr();
                    assert_eq!(sp.notes.len(), want_notes.len(), "{}", id);
                    for (n, wn) in sp.notes.iter().zip(want_notes.iter()) {
                        assert_eq!(n.degree, wn.req("degree").as_i64() as u8, "{}", id);
                        assert_eq!(n.step, wn.req("step").as_str(), "{}", id);
                        assert_eq!(n.alter, wn.req("alter").as_i64() as i8, "{}", id);
                        assert_eq!(
                            n.piano_key_id,
                            wn.req("pianoKeyId").as_i64() as u8,
                            "{}",
                            id
                        );
                    }
                    assert_eq!(
                        sp.natural_notes_num,
                        out.req("naturalNotesNum").as_i64() as usize,
                        "{}",
                        id
                    );
                    assert_eq!(
                        sp.altered_notes_num,
                        out.req("alteredNotesNum").as_i64() as usize,
                        "{}",
                        id
                    );
                    assert_eq!(
                        sp.single_altered_num,
                        out.req("singleAlteredNum").as_i64() as usize,
                        "{}",
                        id
                    );
                    assert_eq!(
                        sp.double_altered_num,
                        out.req("doubleAlteredNum").as_i64() as usize,
                        "{}",
                        id
                    );
                    assert_eq!(sp.alter_sum, out.req("alterSum").as_i64() as i32, "{}", id);
                    assert_eq!(
                        sp.alter_direction_sum,
                        out.req("alterDirectionSum").as_i64() as i32,
                        "{}",
                        id
                    );
                    assert_eq!(
                        sp.abs_alter_sum,
                        out.req("absAlterSum").as_i64() as i32,
                        "{}",
                        id
                    );
                    assert_eq!(
                        sp.key_signature,
                        out.req("keySignature").as_i64() as i8,
                        "{}",
                        id
                    );
                    let want_acc: Vec<(String, i8)> = out
                        .req("accidentals")
                        .as_arr()
                        .iter()
                        .map(|pair| {
                            let a = pair.as_arr();
                            (a[0].as_str().to_string(), a[1].as_i64() as i8)
                        })
                        .collect();
                    assert_eq!(sp.accidentals, want_acc, "{}", id);
                    assert_eq!(
                        sp.is_theoretical,
                        out.req("isTheoretical").as_bool(),
                        "{}",
                        id
                    );
                    let want_enh = match out.req("enharmonicRoot") {
                        JsonVal::Null => None,
                        JsonVal::Arr(arr) => {
                            Some((arr[0].as_str().to_string(), arr[1].as_i64() as i8))
                        }
                        _ => panic!("unexpected enharmonicRoot"),
                    };
                    assert_eq!(sp.enharmonic_root, want_enh, "{}", id);
                }
            }
            "findChord" => {
                let midi = json_i32_vec(input.req("midiPitchList"));
                let mut cfg = FindConfig::default();
                if let Some(c) = input.get("config") {
                    if let Some(b) = c.get("isStrict") {
                        cfg.is_strict = b.as_bool();
                    }
                    if let Some(r) = c.get("rootPianoKeyId") {
                        cfg.root_piano_key_id = Some(r.as_i64() as u8);
                    }
                    if let Some(b) = c.get("onlyRootPosition") {
                        cfg.only_root_position = b.as_bool();
                    }
                    if let Some(fb) = c.get("fallback")
                        && fb.as_str() == "pcset"
                    {
                        cfg.fallback = FallbackMode::Pcset;
                    }
                }
                let res = find_chord(&midi, &cfg);
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    let got = res.unwrap();
                    let want = v.req("output").as_arr();
                    assert_eq!(got.len(), want.len(), "{}", id);
                    for (r, exp) in got.iter().zip(want.iter()) {
                        if let FindResult::Chord(c) = r {
                            assert_eq!(
                                c.root_piano_key_id,
                                exp.req("rootPianoKeyId").as_i64() as u8,
                                "{}",
                                id
                            );
                            assert_eq!(
                                c.root_piano_key_symbol,
                                exp.req("rootPianoKeySymbol").as_str(),
                                "{}",
                                id
                            );
                            assert_eq!(
                                c.bass_piano_key_id,
                                exp.req("bassPianoKeyId").as_i64() as u8,
                                "{}",
                                id
                            );
                            assert_eq!(
                                c.is_root_position,
                                exp.req("isRootPosition").as_bool(),
                                "{}",
                                id
                            );
                            assert_eq!(c.is_inversion, exp.req("isInversion").as_bool(), "{}", id);
                            assert_eq!(c.entry.formula_id, exp.req("formulaId").as_str(), "{}", id);
                            assert_eq!(
                                c.entry.is_chord_formula,
                                exp.req("isChordFormula").as_bool(),
                                "{}",
                                id
                            );
                            assert_eq!(c.chord_name, exp.req("chordName").as_str(), "{}", id);
                            assert_eq!(c.is_exact, exp.req("isExact").as_bool(), "{}", id);
                            assert_close(c.entry.cost, exp.req("cost").as_f64(), 1e-9, id);
                            assert_eq!(c.entry.tier, exp.req("tier").as_i64() as u8, "{}", id);
                        }
                    }
                }
            }
            "findNotesInChords" => {
                let notes = parse_pk_inputs_json(input.req("notes"));
                let mut opts = FindNotesInChordsOptions::default();
                if let Some(o) = input.get("options") {
                    if let Some(sc) = o.get("scope") {
                        opts.scope = ChordNotesScope::parse(sc.as_str()).unwrap();
                    }
                    if let Some(fids) = o.get("formulaIds") {
                        opts.formula_ids = Some(json_str_vec(fids));
                    }
                    if let Some(ex) = o.get("excludeRoots") {
                        opts.exclude_roots = parse_pk_inputs_json(ex);
                    }
                    if let Some(inc) = o.get("includeOwnRoot") {
                        opts.include_own_root = inc.as_bool();
                    }
                }
                let res = find_notes_in_chords(notes, Some(&opts));
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    let got = res.unwrap();
                    let want = v.req("output").as_arr();
                    assert_eq!(got.len(), want.len(), "{}", id);
                    for (r, exp) in got.iter().zip(want.iter()) {
                        assert_eq!(
                            r.root_piano_key_id,
                            exp.req("rootPianoKeyId").as_i64() as u8,
                            "{}",
                            id
                        );
                        assert_eq!(
                            r.root_piano_key_symbol,
                            exp.req("rootPianoKeySymbol").as_str(),
                            "{}",
                            id
                        );
                        assert_eq!(r.formula_id, exp.req("formulaId").as_str(), "{}", id);
                        assert_eq!(
                            r.skeleton_id.map(|s| s.as_str()),
                            exp.req("skeletonId").as_opt_str(),
                            "{}",
                            id
                        );
                        assert_eq!(
                            r.triad_skeleton_id.map(|s| s.as_str()),
                            exp.req("triadSkeletonId").as_opt_str(),
                            "{}",
                            id
                        );
                        assert_eq!(r.chord_name, exp.req("chordName").as_str(), "{}", id);
                        let wm = exp.req("matchedNotes").as_arr();
                        assert_eq!(r.matched_notes.len(), wm.len(), "{}", id);
                        for (m, em) in r.matched_notes.iter().zip(wm.iter()) {
                            assert_eq!(
                                m.piano_key_id,
                                em.req("pianoKeyId").as_i64() as u8,
                                "{}",
                                id
                            );
                            assert_eq!(
                                m.piano_key_symbol,
                                em.req("pianoKeySymbol").as_str(),
                                "{}",
                                id
                            );
                            assert_eq!(m.semitones, em.req("semitones").as_i64() as u8, "{}", id);
                            assert_eq!(m.interval_type, em.req("intervalType").as_str(), "{}", id);
                            assert_eq!(
                                m.interval_num,
                                em.req("intervalNum").as_i64() as u8,
                                "{}",
                                id
                            );
                        }
                    }
                }
            }
            "findNotesInScales" => {
                let notes = parse_pk_inputs_json(input.req("notes"));
                let parsed_opts: Result<FindNotesInScalesOptions, Music12Error> = (|| {
                    let mut opts = FindNotesInScalesOptions::default();
                    if let Some(o) = input.get("options") {
                        if let Some(sc) = o.get("scope") {
                            let spec = match sc {
                                JsonVal::Str(s) => {
                                    let parsed = ScaleScope::parse(s).ok_or_else(|| {
                                        Music12Error::InvalidInput(format!(
                                            "Unknown scale scope: {:?}.",
                                            s
                                        ))
                                    })?;
                                    ScaleScopeSpec::Single(parsed)
                                }
                                JsonVal::Arr(arr) => {
                                    let mut list = Vec::new();
                                    for item in arr {
                                        let s = item.as_str();
                                        let parsed = ScaleScope::parse(s).ok_or_else(|| {
                                            Music12Error::InvalidInput(format!(
                                                "Unknown scale scope: {:?}.",
                                                s
                                            ))
                                        })?;
                                        list.push(parsed);
                                    }
                                    ScaleScopeSpec::Union(list)
                                }
                                _ => panic!("unexpected scope type"),
                            };
                            opts.scope = Some(spec);
                        }
                        if let Some(mids) = o.get("scaleModeIds") {
                            opts.scale_mode_ids = Some(json_str_vec(mids));
                        }
                        if let Some(ex) = o.get("excludeRoots") {
                            opts.exclude_roots = parse_pk_inputs_json(ex);
                        }
                        if let Some(inc) = o.get("includeOwnRoot") {
                            opts.include_own_root = inc.as_bool();
                        }
                        if let Some(lim) = o.get("limit") {
                            opts.limit = Some(lim.as_i64() as usize);
                        }
                    }
                    Ok(opts)
                })(
                );
                let res = parsed_opts.and_then(|o| find_notes_in_scales(notes, Some(&o)));
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    let got = res.unwrap();
                    let want = v.req("output").as_arr();
                    assert_eq!(got.len(), want.len(), "{}", id);
                    for (r, exp) in got.iter().zip(want.iter()) {
                        assert_eq!(
                            r.root_piano_key_id,
                            exp.req("rootPianoKeyId").as_i64() as u8,
                            "{}",
                            id
                        );
                        assert_eq!(
                            r.root_piano_key_symbol,
                            exp.req("rootPianoKeySymbol").as_str(),
                            "{}",
                            id
                        );
                        assert_eq!(r.scale_mode_id, exp.req("scaleModeId").as_str(), "{}", id);
                        assert_eq!(
                            r.active_profile_id,
                            exp.req("activeProfileId").as_str(),
                            "{}",
                            id
                        );
                        assert_eq!(r.cn_name, exp.req("cnName").as_str(), "{}", id);
                        assert_eq!(r.scale_name, exp.req("scaleName").as_str(), "{}", id);
                        assert_eq!(r.profile_ids, json_str_vec(exp.req("profileIds")), "{}", id);
                        let wm = exp.req("matchedNotes").as_arr();
                        assert_eq!(r.matched_notes.len(), wm.len(), "{}", id);
                        for (m, em) in r.matched_notes.iter().zip(wm.iter()) {
                            assert_eq!(
                                m.piano_key_id,
                                em.req("pianoKeyId").as_i64() as u8,
                                "{}",
                                id
                            );
                            assert_eq!(
                                m.piano_key_symbol,
                                em.req("pianoKeySymbol").as_str(),
                                "{}",
                                id
                            );
                            assert_eq!(m.semitones, em.req("semitones").as_i64() as u8, "{}", id);
                            assert_eq!(m.degree, em.req("degree").as_i64() as u8, "{}", id);
                            assert_eq!(m.alter, em.req("alter").as_i64() as i8, "{}", id);
                        }
                    }
                }
            }
            "formatChordSymbol" => {
                let chord_in = parse_format_input_json(input.req("chord"));
                let mut opts = FormatChordOptions::default();
                if let Some(o) = input.get("options") {
                    if let Some(p) = o.get("prefer") {
                        opts.prefer = AccidentalPreference::parse(p.as_str()).unwrap();
                    }
                    if let Some(kc) = o.get("keyContext") {
                        opts.key_context = Some(parse_key_context_json(kc));
                    }
                    if let Some(st) = o.get("style") {
                        opts.style = ChordSymbolStyle::parse(st.as_str()).unwrap();
                    }
                    if let Some(qs) = o.get("qualityStyle") {
                        opts.quality_style = ChordQualityStyle::parse(qs.as_str()).unwrap();
                    }
                    if let Some(b) = o.get("includeTransform") {
                        opts.include_transform = b.as_bool();
                    }
                    if let Some(b) = o.get("includeBass") {
                        opts.include_bass = b.as_bool();
                    }
                }
                let res = format_chord_symbol(chord_in, Some(&opts));
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    assert_eq!(res.unwrap(), v.req("output").as_str(), "{}", id);
                }
            }
            "simplifyChord" => {
                let chord_in = parse_format_input_json(input.req("chord"));
                let level = input.req("level").as_i64() as u8;
                let res = simplify_chord(chord_in, level);
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    let got = res.unwrap();
                    let out = v.req("output");
                    assert_eq!(
                        got.root_piano_key_id,
                        out.req("rootPianoKeyId").as_i64() as u8,
                        "{}",
                        id
                    );
                    assert_eq!(
                        got.skeleton_id.map(|s| s.as_str()),
                        out.req("skeletonId").as_opt_str(),
                        "{}",
                        id
                    );
                    assert_eq!(got.formula_id, out.req("formulaId").as_str(), "{}", id);
                    assert_eq!(
                        got.transform,
                        parse_hash_transform_json(out.req("transform")),
                        "{}",
                        id
                    );
                    assert_eq!(
                        got.bass_piano_key_id,
                        out.req("bassPianoKeyId").as_opt_i64().map(|n| n as u8),
                        "{}",
                        id
                    );
                }
            }
            "formatChordDegree" => {
                let chord_in = parse_format_input_json(input.req("chord"));
                let kc = parse_key_context_json(input.req("keyContext"));
                let mut opts = FormatDegreeOptions::default();
                if let Some(o) = input.get("options") {
                    if let Some(sys) = o.get("system") {
                        opts.system = DegreeNotationSystem::parse(sys.as_str()).unwrap();
                    }
                    if let Some(st) = o.get("style") {
                        opts.style = ChordSymbolStyle::parse(st.as_str()).unwrap();
                    }
                    if let Some(qs) = o.get("qualityStyle") {
                        opts.quality_style = ChordQualityStyle::parse(qs.as_str()).unwrap();
                    }
                    if let Some(b) = o.get("includeBass") {
                        opts.include_bass = b.as_bool();
                    }
                }
                let res = format_chord_degree(chord_in, &kc, Some(&opts));
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    assert_eq!(res.unwrap(), v.req("output").as_str(), "{}", id);
                }
            }
            "scoreChroma" => {
                let chroma_slice: Vec<f32> = input
                    .req("chroma")
                    .as_arr()
                    .iter()
                    .map(|x| x.as_f64() as f32)
                    .collect();
                let cfg = parse_chroma_config_json(input.get("config"));
                let res = score_chroma_slice(&chroma_slice, &cfg);
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    let got = res.unwrap();
                    assert_chroma_candidates(&got, v.req("output"), tol, id);
                }
            }
            "findChordWeighted" => {
                let notes_res: Result<Vec<WeightedMidiNote>, Music12Error> = input
                    .req("notes")
                    .as_arr()
                    .iter()
                    .map(|item| {
                        let midi_f = item.req("midi").as_f64();
                        if !midi_f.is_finite() || midi_f.fract() != 0.0 {
                            return Err(Music12Error::Chord(ChordError(
                                "Each weighted note midi must be a finite integer.".to_string(),
                            )));
                        }
                        Ok(WeightedMidiNote {
                            midi: midi_f as i32,
                            weight: item.get("weight").map(|w| w.as_f64()),
                        })
                    })
                    .collect();
                let cfg = parse_chroma_config_json(input.get("config"));
                let res = notes_res.and_then(|notes| find_chord_weighted(&notes, &cfg));
                if expect_err {
                    check_expected_err(res.map(|_| ()), v, id);
                } else {
                    let got = res.unwrap();
                    assert_chroma_candidates(&got, v.req("output"), tol, id);
                }
            }
            other => panic!("unhandled api-v60 vector fn {} (id={})", other, id),
        }
    }
}

// ==================== 3. 全链路零胶水直通与 prelude 人体工学验证 ====================

#[test]
fn zero_glue_passthrough_pipelines() {
    // 1. parse_chord_symbol -> format_chord_symbol / simplify_chord / format_chord_degree
    let parsed = parse_chord_symbol("F#:min7/C#").unwrap();
    assert_eq!(
        format_chord_symbol(
            &parsed,
            Some(&FormatChordOptions {
                prefer: AccidentalPreference::Sharp,
                ..Default::default()
            })
        )
        .unwrap(),
        "F♯m7/C♯"
    );
    let simp = simplify_chord(&parsed, SimplifyLevel::Triad).unwrap();
    assert_eq!(format_chord_symbol(&simp, None).unwrap(), "F♯m");

    // 哨兵符号直通
    let nc = parse_chord_symbol("N.C.").unwrap();
    assert_eq!(format_chord_symbol(&nc, None).unwrap(), "N.C.");
    let c_maj_ctx = KeyContext {
        tonic_piano_key_id: 0,
        mode: KeyMode::Major,
        stave_alters: None,
    };
    assert_eq!(format_chord_degree(&nc, &c_maj_ctx, None).unwrap(), "N.C.");
    assert!(simplify_chord(&nc, 1).is_err());

    let unk = parse_chord_symbol("X").unwrap();
    assert_eq!(format_chord_symbol(&unk, None).unwrap(), "X");
    assert_eq!(format_chord_degree(&unk, &c_maj_ctx, None).unwrap(), "X");

    // 2. find_chord -> format_chord_symbol & format_chord_degree
    let found = find_chord(&[64, 67, 72], &FindConfig::default()).unwrap();
    if let FindResult::Chord(reading) = &found[0] {
        assert_eq!(format_chord_symbol(reading, None).unwrap(), "C/E");
        assert_eq!(
            format_chord_degree(reading, &c_maj_ctx, None).unwrap(),
            "I/3"
        );
    } else {
        panic!("expected chord");
    }

    // 3. find_notes_in_chords -> format_chord_symbol
    let hits = find_notes_in_chords(["C", "E"], None).unwrap();
    let cmaj_hit = hits.iter().find(|h| h.chord_name == "Cmaj3").unwrap();
    assert_eq!(format_chord_symbol(cmaj_hit, None).unwrap(), "C");

    // 4. score_chroma -> format_chord_symbol
    let chroma: [f32; 12] = [1.0, 0.0, 0.0, 0.0, 1.0, 0.0, 0.0, 1.0, 0.0, 0.0, 1.0, 0.0];
    let cands = score_chroma(&chroma, &ChromaScoreConfig::default()).unwrap();
    assert_eq!(format_chord_symbol(&cands[0], None).unwrap(), "C7");

    // 5. Chord -> format_chord_symbol / simplify_chord
    let mut chord = Chord::new(0, SkeletonId::Maj7).unwrap();
    chord.ext(13).unwrap().set("#11").unwrap();
    assert_eq!(format_chord_symbol(&chord, None).unwrap(), "Cmaj13#11");
    let lv2 = simplify_chord(&chord, SimplifyLevel::Skeleton).unwrap();
    assert_eq!(format_chord_symbol(&lv2, None).unwrap(), "Cmaj7");
}
