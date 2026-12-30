//! 输出层格式化、简化档与级数记谱（spec/06 §9 + 全链路零胶水直通）。
//!
//! 镜像 typescript/Find/findChord/methods/{formatChordSymbol,simplifyChord,formatChordDegree}.ts。

use std::cmp::Ordering;

use crate::chord::{
    Chord, ChordError, HashTransform, ParsedChordKind, ParsedChordSymbol, TransformPanel,
    default_chord_degree_interval, dynamic_score_symbol,
};
use crate::chordformula::{CHORD_DEGREES, SkeletonId, match_chord_formula_by_skeleton};
use crate::chroma::ChromaChordCandidate;
use crate::data::{self, ChordFormulaData, HashEntry};
use crate::error::Music12Error;
use crate::find::{ChordReading, get_bass_piano_key_id};
use crate::notes::NotesInChordResult;

/// 黑键拼写偏好（spec/06 §9.1，默认 `Mixed`）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Default)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum AccidentalPreference {
    Sharp,
    Flat,
    #[default]
    Mixed,
    PianoKeySymbol,
}

impl AccidentalPreference {
    pub fn parse(s: &str) -> Option<AccidentalPreference> {
        match s {
            "sharp" => Some(AccidentalPreference::Sharp),
            "flat" => Some(AccidentalPreference::Flat),
            "mixed" => Some(AccidentalPreference::Mixed),
            "pianoKeySymbol" => Some(AccidentalPreference::PianoKeySymbol),
            _ => None,
        }
    }
}

/// 谱面字符风格（`Score` 使用 `♯/♭/°/ø`；`Ascii` 使用 `#/b/dim/m7b5`）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Default)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ChordSymbolStyle {
    #[default]
    Score,
    Ascii,
}

impl ChordSymbolStyle {
    pub fn parse(s: &str) -> Option<ChordSymbolStyle> {
        match s {
            "score" => Some(ChordSymbolStyle::Score),
            "ascii" => Some(ChordSymbolStyle::Ascii),
            _ => None,
        }
    }
}

/// 大七家族质量风格：`Standard` (`maj7`), `Short` (`M7`), `Jazz` (`Δ7`)。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Default)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ChordQualityStyle {
    #[default]
    Standard,
    Short,
    Jazz,
}

impl ChordQualityStyle {
    pub fn parse(s: &str) -> Option<ChordQualityStyle> {
        match s {
            "standard" => Some(ChordQualityStyle::Standard),
            "short" => Some(ChordQualityStyle::Short),
            "jazz" => Some(ChordQualityStyle::Jazz),
            _ => None,
        }
    }
}

/// 调性上下文的大/小调家族。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum KeyMode {
    Major,
    Minor,
}

impl KeyMode {
    pub fn as_str(self) -> &'static str {
        match self {
            KeyMode::Major => "major",
            KeyMode::Minor => "minor",
        }
    }

    pub fn parse(s: &str) -> Option<KeyMode> {
        match s {
            "major" => Some(KeyMode::Major),
            "minor" => Some(KeyMode::Minor),
            _ => None,
        }
    }
}

/// 调性上下文（spec/06 §9.1）。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct KeyContext {
    pub tonic_piano_key_id: u8,
    pub mode: KeyMode,
    pub stave_alters: Option<i8>,
}

/// 通用和弦展示入参（spec/06 §9.1）。
#[derive(Debug, Clone, Default, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct FormatChordInput {
    pub root_piano_key_id: u8,
    pub skeleton_id: Option<SkeletonId>,
    pub decorations: Option<TransformPanel>,
    pub formula_id: Option<String>,
    pub is_chord_formula: Option<bool>,
    pub cn_name: Option<String>,
    pub transform: Option<HashTransform>,
    pub bass_piano_key_id: Option<u8>,
    pub midi_pitch_list: Option<Vec<i32>>,
}

/// 全链路零胶水直通输入枚举（spec/06 §9.1）：
/// 兼容 `Chord`、`FormatChordInput`、`ParsedChordSymbol` 以及 `&ChordReading` /
/// `&HashEntry` / `&NotesInChordResult` / `&ChromaChordCandidate` / `&SimplifiedChord`。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ChordDisplayTarget {
    Chord(Chord),
    Input(FormatChordInput),
    Parsed(ParsedChordSymbol),
}

impl From<Chord> for ChordDisplayTarget {
    fn from(c: Chord) -> Self {
        ChordDisplayTarget::Chord(c)
    }
}

impl From<&Chord> for ChordDisplayTarget {
    fn from(c: &Chord) -> Self {
        ChordDisplayTarget::Chord(c.clone())
    }
}

impl From<FormatChordInput> for ChordDisplayTarget {
    fn from(input: FormatChordInput) -> Self {
        ChordDisplayTarget::Input(input)
    }
}

impl From<&FormatChordInput> for ChordDisplayTarget {
    fn from(input: &FormatChordInput) -> Self {
        ChordDisplayTarget::Input(input.clone())
    }
}

impl From<ParsedChordSymbol> for ChordDisplayTarget {
    fn from(parsed: ParsedChordSymbol) -> Self {
        ChordDisplayTarget::Parsed(parsed)
    }
}

impl From<&ParsedChordSymbol> for ChordDisplayTarget {
    fn from(parsed: &ParsedChordSymbol) -> Self {
        ChordDisplayTarget::Parsed(parsed.clone())
    }
}

impl From<&ChordReading> for ChordDisplayTarget {
    fn from(reading: &ChordReading) -> Self {
        ChordDisplayTarget::Input(FormatChordInput {
            root_piano_key_id: reading.root_piano_key_id,
            skeleton_id: None,
            decorations: None,
            formula_id: Some(reading.entry.formula_id.to_string()),
            is_chord_formula: Some(reading.entry.is_chord_formula),
            cn_name: if reading.entry.cn_name.is_empty() {
                None
            } else {
                Some(reading.entry.cn_name.to_string())
            },
            transform: Some(HashTransform::from_kv(reading.entry.transform)),
            bass_piano_key_id: Some(reading.bass_piano_key_id),
            midi_pitch_list: None,
        })
    }
}

impl From<&HashEntry> for ChordDisplayTarget {
    fn from(entry: &HashEntry) -> Self {
        ChordDisplayTarget::Input(FormatChordInput {
            root_piano_key_id: entry.root_piano_key_id,
            skeleton_id: None,
            decorations: None,
            formula_id: Some(entry.formula_id.to_string()),
            is_chord_formula: Some(entry.is_chord_formula),
            cn_name: if entry.cn_name.is_empty() {
                None
            } else {
                Some(entry.cn_name.to_string())
            },
            transform: Some(HashTransform::from_kv(entry.transform)),
            bass_piano_key_id: None,
            midi_pitch_list: None,
        })
    }
}

impl From<&NotesInChordResult> for ChordDisplayTarget {
    fn from(hit: &NotesInChordResult) -> Self {
        ChordDisplayTarget::Input(FormatChordInput {
            root_piano_key_id: hit.root_piano_key_id,
            skeleton_id: hit.skeleton_id,
            decorations: None,
            formula_id: Some(hit.formula_id.clone()),
            is_chord_formula: Some(true),
            cn_name: None,
            transform: None,
            bass_piano_key_id: None,
            midi_pitch_list: None,
        })
    }
}

impl From<&ChromaChordCandidate> for ChordDisplayTarget {
    fn from(cand: &ChromaChordCandidate) -> Self {
        ChordDisplayTarget::Input(FormatChordInput {
            root_piano_key_id: cand.root_piano_key_id,
            skeleton_id: cand.skeleton_id,
            decorations: None,
            formula_id: Some(cand.formula_id.clone()),
            is_chord_formula: Some(true),
            cn_name: None,
            transform: None,
            bass_piano_key_id: cand.bass_piano_key_id,
            midi_pitch_list: None,
        })
    }
}

impl From<&SimplifiedChord> for ChordDisplayTarget {
    fn from(s: &SimplifiedChord) -> Self {
        ChordDisplayTarget::Input(FormatChordInput {
            root_piano_key_id: s.root_piano_key_id,
            skeleton_id: s.skeleton_id,
            decorations: None,
            formula_id: Some(s.formula_id.clone()),
            is_chord_formula: Some(!s.formula_id.starts_with("spset-")),
            cn_name: None,
            transform: Some(s.transform.clone()),
            bass_piano_key_id: s.bass_piano_key_id,
            midi_pitch_list: None,
        })
    }
}

/// `format_chord_symbol` 选项。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct FormatChordOptions {
    pub prefer: AccidentalPreference,
    pub key_context: Option<KeyContext>,
    pub style: ChordSymbolStyle,
    pub quality_style: ChordQualityStyle,
    pub include_transform: bool,
    pub include_bass: bool,
}

impl Default for FormatChordOptions {
    fn default() -> Self {
        FormatChordOptions {
            prefer: AccidentalPreference::Mixed,
            key_context: None,
            style: ChordSymbolStyle::Score,
            quality_style: ChordQualityStyle::Standard,
            include_transform: true,
            include_bass: true,
        }
    }
}

const LETTERS: [&str; 7] = ["C", "D", "E", "F", "G", "A", "B"];

fn step_semitone(step: &str) -> i32 {
    match step {
        "C" => 0,
        "D" => 2,
        "E" => 4,
        "F" => 5,
        "G" => 7,
        "A" => 9,
        "B" => 11,
        _ => 0,
    }
}

const SPELLING_MIXED: [&str; 12] = [
    "C", "C♯", "D", "E♭", "E", "F", "F♯", "G", "A♭", "A", "B♭", "B",
];
const SPELLING_SHARP: [&str; 12] = [
    "C", "C♯", "D", "D♯", "E", "F", "F♯", "G", "G♯", "A", "A♯", "B",
];
const SPELLING_FLAT: [&str; 12] = [
    "C", "D♭", "D", "E♭", "E", "F", "G♭", "G", "A♭", "A", "B♭", "B",
];
const SPELLING_SYMBOL: [&str; 12] = ["C", "P", "D", "Q", "E", "F", "X", "G", "Y", "A", "Z", "B"];

fn fixed_spelling(prefer: AccidentalPreference, pk: u8) -> &'static str {
    let idx = pk as usize;
    match prefer {
        AccidentalPreference::Mixed => SPELLING_MIXED[idx],
        AccidentalPreference::Sharp => SPELLING_SHARP[idx],
        AccidentalPreference::Flat => SPELLING_FLAT[idx],
        AccidentalPreference::PianoKeySymbol => SPELLING_SYMBOL[idx],
    }
}

fn assert_valid_pk(pk: u8, label: &str) -> Result<(), Music12Error> {
    if pk > 11 {
        return Err(Music12Error::InvalidInput(format!(
            "{} must be an integer between 0 and 11.",
            label
        )));
    }
    Ok(())
}

fn validate_key_context(ctx: &KeyContext) -> Result<(), Music12Error> {
    assert_valid_pk(ctx.tonic_piano_key_id, "keyContext.tonicPianoKeyId")?;
    if let Some(sa) = ctx.stave_alters
        && sa.abs() > 7
    {
        return Err(Music12Error::InvalidInput(
            "keyContext.staveAlters must be an integer between -7 and 7.".to_string(),
        ));
    }
    Ok(())
}

fn format_step_alter(step: &str, alter: i8) -> String {
    if alter == 0 {
        step.to_string()
    } else if alter > 0 {
        format!("{}{}", step, "♯".repeat(alter as usize))
    } else {
        format!("{}{}", step, "♭".repeat(alter.unsigned_abs() as usize))
    }
}

fn to_ascii_style(text: &str) -> String {
    text.replace("°7", "dim7")
        .replace('°', "dim")
        .replace('ø', "m7b5")
        .replace('♯', "#")
        .replace('♭', "b")
}

fn starts_with_major_extension_digits(rest: &str) -> bool {
    rest.starts_with('7')
        || rest.starts_with('9')
        || rest.starts_with("11")
        || rest.starts_with("13")
}

fn apply_quality_style_to_major_prefix(
    quality: &str,
    quality_style: ChordQualityStyle,
    style: ChordSymbolStyle,
) -> String {
    let effective = if quality_style == ChordQualityStyle::Jazz && style == ChordSymbolStyle::Ascii
    {
        ChordQualityStyle::Short
    } else {
        quality_style
    };
    if effective == ChordQualityStyle::Standard {
        return quality.to_string();
    }
    let prefix = if effective == ChordQualityStyle::Jazz {
        "Δ"
    } else {
        "M"
    };
    if let Some(rest) = quality.strip_prefix("maj")
        && starts_with_major_extension_digits(rest)
    {
        return format!("{}{}", prefix, rest);
    }
    quality.to_string()
}

struct ResolvedKeySig {
    stave_alters: i8,
    tonic_step: Option<&'static str>,
    tonic_alter: Option<i8>,
}

fn prefers_flat_on_enharmonic_tie(tonic_pk: u8, prefer: AccidentalPreference) -> bool {
    match prefer {
        AccidentalPreference::Flat => true,
        AccidentalPreference::Sharp => false,
        _ => SPELLING_MIXED[tonic_pk as usize].contains('♭'),
    }
}

fn resolve_practical_key_signature(
    ctx: &KeyContext,
    prefer: AccidentalPreference,
) -> ResolvedKeySig {
    let mode_str = ctx.mode.as_str();
    let mut candidates: Vec<&'static data::FifthData> = data::FIFTH
        .iter()
        .filter(|entry| {
            if entry.mode != mode_str {
                return false;
            }
            if entry.circle_id < 0 || entry.circle_id > 12 {
                return false;
            }
            if entry.raw_stave_alters.abs() > 7 {
                return false;
            }
            let pk = (((step_semitone(entry.raw_note_step) + entry.raw_note_alter as i32) % 12)
                + 12)
                % 12;
            pk == ctx.tonic_piano_key_id as i32
        })
        .collect();

    if let Some(sa) = ctx.stave_alters
        && let Some(exact) = candidates.iter().find(|c| c.raw_stave_alters == sa)
    {
        return ResolvedKeySig {
            stave_alters: exact.raw_stave_alters,
            tonic_step: Some(exact.raw_note_step),
            tonic_alter: Some(exact.raw_note_alter),
        };
    }

    if candidates.is_empty() {
        return ResolvedKeySig {
            stave_alters: ctx.stave_alters.unwrap_or(0),
            tonic_step: None,
            tonic_alter: None,
        };
    }

    let prefer_flat = prefers_flat_on_enharmonic_tie(ctx.tonic_piano_key_id, prefer);
    candidates.sort_by(|a, b| {
        let abs_cmp = a.raw_stave_alters.abs().cmp(&b.raw_stave_alters.abs());
        if abs_cmp != Ordering::Equal {
            return abs_cmp;
        }
        if prefer_flat {
            a.raw_stave_alters.cmp(&b.raw_stave_alters)
        } else {
            b.raw_stave_alters.cmp(&a.raw_stave_alters)
        }
    });

    let best = candidates[0];
    ResolvedKeySig {
        stave_alters: ctx.stave_alters.unwrap_or(best.raw_stave_alters),
        tonic_step: Some(best.raw_note_step),
        tonic_alter: Some(best.raw_note_alter),
    }
}

fn spell_piano_key_id(
    pk: u8,
    prefer: AccidentalPreference,
    style: ChordSymbolStyle,
    key_context: Option<&KeyContext>,
) -> String {
    let mut raw_spelling: Option<String> = None;

    if let Some(ctx) = key_context {
        let resolved_key = resolve_practical_key_signature(ctx, prefer);
        let scale_mode_id = match ctx.mode {
            KeyMode::Major => "NATURAL_MAJOR",
            KeyMode::Minor => "NATURAL_MINOR",
        };
        if let Some(mode_meta) = data::SCALE_MODES.iter().find(|m| m.id == scale_mode_id)
            && let (Some(tonic_step), Some(tonic_alter)) =
                (resolved_key.tonic_step, resolved_key.tonic_alter)
            && let Some(tonic_idx) = LETTERS.iter().position(|&l| l == tonic_step)
        {
            for d in 1usize..=7 {
                let Some(semi) = mode_meta.degree_semitones[d - 1] else {
                    continue;
                };
                if (ctx.tonic_piano_key_id + semi) % 12 == pk {
                    let step = LETTERS[(tonic_idx + d - 1) % 7];
                    let natural_dist = (step_semitone(step) - step_semitone(tonic_step) + 12) % 12;
                    let alter = (tonic_alter as i32 + semi as i32 - natural_dist) as i8;
                    raw_spelling = Some(format_step_alter(step, alter));
                    break;
                }
            }
        }

        if raw_spelling.is_none() {
            let chosen = if resolved_key.stave_alters > 0 {
                fixed_spelling(AccidentalPreference::Sharp, pk)
            } else if resolved_key.stave_alters < 0 {
                fixed_spelling(AccidentalPreference::Flat, pk)
            } else {
                fixed_spelling(prefer, pk)
            };
            raw_spelling = Some(chosen.to_string());
        }
    } else {
        raw_spelling = Some(fixed_spelling(prefer, pk).to_string());
    }

    let raw = raw_spelling.unwrap_or_else(|| fixed_spelling(prefer, pk).to_string());
    if style == ChordSymbolStyle::Ascii {
        to_ascii_style(&raw)
    } else {
        raw
    }
}

#[derive(Clone, Copy, PartialEq, Eq)]
enum ResolvedTargetKind {
    Chord,
    Power5,
    SpecialSet,
    NoChord,
    Unknown,
}

struct ResolvedChordTarget {
    kind: ResolvedTargetKind,
    root_piano_key_id: u8,
    bass_piano_key_id: Option<u8>,
    skeleton_id: Option<SkeletonId>,
    decorations: TransformPanel,
    matched_meta: Option<&'static ChordFormulaData>,
    formula_id: String,
    raw_quality_symbol: String,
    cn_name: String,
    transform: HashTransform,
}

fn clone_decorations_from_meta(meta: &ChordFormulaData) -> TransformPanel {
    let mut panel = TransformPanel::new();
    for &(deg, val) in meta.decorations {
        panel.insert(deg, val.to_string());
    }
    panel
}

fn resolve_chord_target(target: ChordDisplayTarget) -> Result<ResolvedChordTarget, Music12Error> {
    match target {
        ChordDisplayTarget::Chord(chord) => {
            let matched_meta =
                match_chord_formula_by_skeleton(chord.skeleton_id(), chord.decorations());
            Ok(ResolvedChordTarget {
                kind: ResolvedTargetKind::Chord,
                root_piano_key_id: chord.root_piano_key_id(),
                bass_piano_key_id: None,
                skeleton_id: Some(chord.skeleton_id()),
                decorations: chord.decorations().clone(),
                matched_meta,
                formula_id: matched_meta
                    .map(|m| m.id.to_string())
                    .unwrap_or_else(|| chord.skeleton_id().as_str().to_string()),
                raw_quality_symbol: chord.score_symbol(),
                cn_name: chord.cn_name(),
                transform: HashTransform::default(),
            })
        }
        ChordDisplayTarget::Parsed(parsed) => match parsed.kind {
            ParsedChordKind::NoChord => Ok(ResolvedChordTarget {
                kind: ResolvedTargetKind::NoChord,
                root_piano_key_id: 0,
                bass_piano_key_id: None,
                skeleton_id: None,
                decorations: TransformPanel::new(),
                matched_meta: None,
                formula_id: String::new(),
                raw_quality_symbol: String::new(),
                cn_name: String::new(),
                transform: HashTransform::default(),
            }),
            ParsedChordKind::Unknown => Ok(ResolvedChordTarget {
                kind: ResolvedTargetKind::Unknown,
                root_piano_key_id: 0,
                bass_piano_key_id: None,
                skeleton_id: None,
                decorations: TransformPanel::new(),
                matched_meta: None,
                formula_id: String::new(),
                raw_quality_symbol: String::new(),
                cn_name: String::new(),
                transform: HashTransform::default(),
            }),
            ParsedChordKind::Power => {
                let root_pk = parsed.root_piano_key_id.ok_or_else(|| {
                    Music12Error::InvalidInput("rootPianoKeyId is required.".to_string())
                })?;
                assert_valid_pk(root_pk, "rootPianoKeyId")?;
                if let Some(b) = parsed.bass_piano_key_id {
                    assert_valid_pk(b, "bassPianoKeyId")?;
                }
                Ok(ResolvedChordTarget {
                    kind: ResolvedTargetKind::Power5,
                    root_piano_key_id: root_pk,
                    bass_piano_key_id: parsed.bass_piano_key_id,
                    skeleton_id: None,
                    decorations: TransformPanel::new(),
                    matched_meta: None,
                    formula_id: "power5".to_string(),
                    raw_quality_symbol: "5".to_string(),
                    cn_name: "五度和弦".to_string(),
                    transform: HashTransform::default(),
                })
            }
            ParsedChordKind::Chord => {
                let root_pk = parsed.root_piano_key_id.ok_or_else(|| {
                    Music12Error::InvalidInput("rootPianoKeyId is required.".to_string())
                })?;
                assert_valid_pk(root_pk, "rootPianoKeyId")?;
                if let Some(b) = parsed.bass_piano_key_id {
                    assert_valid_pk(b, "bassPianoKeyId")?;
                }
                let skel = parsed.skeleton_id.ok_or_else(|| {
                    Music12Error::Chord(ChordError("Invalid skeletonId: None.".to_string()))
                })?;
                let matched_meta = match_chord_formula_by_skeleton(skel, &parsed.decorations);
                let base_display = skel.formula_meta().map(|m| m.score_display).unwrap_or("");
                let skel_cn = skel.formula_meta().map(|m| m.cn_name).unwrap_or("");
                let raw_quality_symbol = match matched_meta {
                    Some(m) => m.score_display.to_string(),
                    None => dynamic_score_symbol(base_display, &parsed.decorations),
                };
                let cn_name = match matched_meta {
                    Some(m) => m.cn_name.to_string(),
                    None => format!(
                        "{}{}",
                        skel_cn,
                        dynamic_score_symbol("", &parsed.decorations)
                    ),
                };
                Ok(ResolvedChordTarget {
                    kind: ResolvedTargetKind::Chord,
                    root_piano_key_id: root_pk,
                    bass_piano_key_id: parsed.bass_piano_key_id,
                    skeleton_id: Some(skel),
                    decorations: parsed.decorations,
                    matched_meta,
                    formula_id: matched_meta
                        .map(|m| m.id.to_string())
                        .unwrap_or_else(|| skel.as_str().to_string()),
                    raw_quality_symbol,
                    cn_name,
                    transform: HashTransform::default(),
                })
            }
        },
        ChordDisplayTarget::Input(input) => {
            assert_valid_pk(input.root_piano_key_id, "rootPianoKeyId")?;
            let resolved_bass = if let Some(b) = input.bass_piano_key_id {
                assert_valid_pk(b, "bassPianoKeyId")?;
                Some(b)
            } else if let Some(ref midi) = input.midi_pitch_list
                && !midi.is_empty()
            {
                Some(get_bass_piano_key_id(midi)?)
            } else {
                None
            };

            let transform = input.transform.unwrap_or_default();

            if input.is_chord_formula == Some(false) {
                let fid = input.formula_id.unwrap_or_default();
                let cn_name = input.cn_name.unwrap_or_else(|| fid.clone());
                return Ok(ResolvedChordTarget {
                    kind: ResolvedTargetKind::SpecialSet,
                    root_piano_key_id: input.root_piano_key_id,
                    bass_piano_key_id: resolved_bass,
                    skeleton_id: None,
                    decorations: TransformPanel::new(),
                    matched_meta: None,
                    formula_id: fid,
                    raw_quality_symbol: String::new(),
                    cn_name,
                    transform,
                });
            }

            if input.formula_id.as_deref() == Some("power5") {
                return Ok(ResolvedChordTarget {
                    kind: ResolvedTargetKind::Power5,
                    root_piano_key_id: input.root_piano_key_id,
                    bass_piano_key_id: resolved_bass,
                    skeleton_id: None,
                    decorations: TransformPanel::new(),
                    matched_meta: None,
                    formula_id: "power5".to_string(),
                    raw_quality_symbol: "5".to_string(),
                    cn_name: input.cn_name.unwrap_or_else(|| "五度和弦".to_string()),
                    transform,
                });
            }

            // 当入参同时携带 skeleton_id 与 formula_id 且未传 decorations 时，优先走 formula_id 保留完整装饰
            let has_nonempty_formula_id = input
                .formula_id
                .as_deref()
                .is_some_and(|fid| !fid.is_empty());
            if let Some(skel) = input.skeleton_id
                && (input.decorations.is_some() || !has_nonempty_formula_id)
            {
                let decorations = input.decorations.unwrap_or_default();
                let matched_meta = match_chord_formula_by_skeleton(skel, &decorations);
                let base_display = skel.formula_meta().map(|m| m.score_display).unwrap_or("");
                let skel_cn = skel.formula_meta().map(|m| m.cn_name).unwrap_or("");
                let raw_quality_symbol = match matched_meta {
                    Some(m) => m.score_display.to_string(),
                    None => dynamic_score_symbol(base_display, &decorations),
                };
                let cn_name = match matched_meta {
                    Some(m) => m.cn_name.to_string(),
                    None => format!("{}{}", skel_cn, dynamic_score_symbol("", &decorations)),
                };
                return Ok(ResolvedChordTarget {
                    kind: ResolvedTargetKind::Chord,
                    root_piano_key_id: input.root_piano_key_id,
                    bass_piano_key_id: resolved_bass,
                    skeleton_id: Some(skel),
                    decorations,
                    matched_meta,
                    formula_id: matched_meta
                        .map(|m| m.id.to_string())
                        .unwrap_or_else(|| skel.as_str().to_string()),
                    raw_quality_symbol,
                    cn_name,
                    transform,
                });
            }

            let fid = input.formula_id.unwrap_or_else(|| "maj3".to_string());
            let meta = data::CHORD_FORMULAS
                .iter()
                .find(|f| f.id == fid)
                .ok_or_else(|| {
                    Music12Error::Chord(ChordError(format!("Unknown chord formulaId: {:?}.", fid)))
                })?;
            let skel = SkeletonId::parse(meta.skeleton_id);
            Ok(ResolvedChordTarget {
                kind: ResolvedTargetKind::Chord,
                root_piano_key_id: input.root_piano_key_id,
                bass_piano_key_id: resolved_bass,
                skeleton_id: skel,
                decorations: clone_decorations_from_meta(meta),
                matched_meta: Some(meta),
                formula_id: meta.id.to_string(),
                raw_quality_symbol: meta.score_display.to_string(),
                cn_name: meta.cn_name.to_string(),
                transform,
            })
        }
    }
}

/// 调号与拼写偏好驱动的标准和弦记谱格式化（spec/06 §9.1，支持全链路零胶水直通）。
pub fn format_chord_symbol(
    input: impl Into<ChordDisplayTarget>,
    options: Option<&FormatChordOptions>,
) -> Result<String, Music12Error> {
    let default_opts = FormatChordOptions::default();
    let opts = options.unwrap_or(&default_opts);
    if let Some(ref ctx) = opts.key_context {
        validate_key_context(ctx)?;
    }

    let target = resolve_chord_target(input.into())?;
    if target.kind == ResolvedTargetKind::NoChord {
        return Ok("N.C.".to_string());
    }
    if target.kind == ResolvedTargetKind::Unknown {
        return Ok("X".to_string());
    }

    let root_str = spell_piano_key_id(
        target.root_piano_key_id,
        opts.prefer,
        opts.style,
        opts.key_context.as_ref(),
    );

    let mut body = match target.kind {
        ResolvedTargetKind::SpecialSet => format!("{}·{}", root_str, target.cn_name),
        ResolvedTargetKind::Power5 => format!("{}5", root_str),
        ResolvedTargetKind::Chord => {
            let mut quality = apply_quality_style_to_major_prefix(
                &target.raw_quality_symbol,
                opts.quality_style,
                opts.style,
            );
            if opts.style == ChordSymbolStyle::Ascii {
                quality = to_ascii_style(&quality);
            }
            format!("{}{}", root_str, quality)
        }
        ResolvedTargetKind::NoChord | ResolvedTargetKind::Unknown => unreachable!(),
    };

    if opts.include_transform && target.kind != ResolvedTargetKind::SpecialSet {
        let t_str = target.transform.render();
        if !t_str.is_empty() {
            let formatted_t = if opts.style == ChordSymbolStyle::Ascii {
                to_ascii_style(&t_str)
            } else {
                t_str
            };
            body = format!("{}({})", body, formatted_t);
        }
    }

    if opts.include_bass
        && let Some(bass_pk) = target.bass_piano_key_id
        && bass_pk != target.root_piano_key_id
    {
        let bass_str =
            spell_piano_key_id(bass_pk, opts.prefer, opts.style, opts.key_context.as_ref());
        body = format!("{}/{}", body, bass_str);
    }

    Ok(body)
}

// ==================== simplify_chord（spec/06 §9.2） ====================

/// 和弦四档简化级别（Level 0–3）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum SimplifyLevel {
    Original = 0,
    Practical = 1,
    Skeleton = 2,
    Triad = 3,
}

impl From<SimplifyLevel> for u8 {
    fn from(level: SimplifyLevel) -> u8 {
        level as u8
    }
}

/// `simplify_chord` 投影结果（天然零胶水直通 `format_chord_symbol` / `format_chord_degree`）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct SimplifiedChord {
    pub root_piano_key_id: u8,
    pub skeleton_id: Option<SkeletonId>,
    pub formula_id: String,
    pub transform: HashTransform,
    pub bass_piano_key_id: Option<u8>,
}

const TRIAD_LEVEL1_KEEP_DEGREES: &[u8] = &[2, 4, 5, 6, 9, 11];
const TETRAD_LEVEL1_KEEP_DEGREES: &[u8] = &[5, 6];

fn merge_decorations_into_transform(
    decorations: &TransformPanel,
    extra: &HashTransform,
) -> HashTransform {
    let mut out = extra.clone();
    for &deg in &CHORD_DEGREES {
        let Some(val) = decorations.get(&deg) else {
            continue;
        };
        if val.is_empty() {
            continue;
        }
        if val == "omit" {
            if !out.omit.contains(&deg) {
                out.omit.push(deg);
            }
            continue;
        }
        let std = default_chord_degree_interval(deg).unwrap_or("");
        if val == std {
            if !out.add.contains(&deg) {
                out.add.push(deg);
            }
        } else if val == "aug" || val == "aug+" {
            if !out.sharp.contains(&deg) {
                out.sharp.push(deg);
            }
        } else if (std == "maj" && (val == "min" || val == "dim"))
            || (std == "p" && (val == "dim" || val == "dim-"))
        {
            if !out.flat.contains(&deg) {
                out.flat.push(deg);
            }
        } else if !out.add.contains(&deg) {
            out.add.push(deg);
        }
    }
    out
}

/// 和弦四档简化投影（Level 0–3，与 18 功能骨架 / 6 根基骨架双层阶梯严格对齐，spec/06 §9.2）。
pub fn simplify_chord(
    input: impl Into<ChordDisplayTarget>,
    level: impl Into<u8>,
) -> Result<SimplifiedChord, Music12Error> {
    let lvl: u8 = level.into();
    if lvl > 3 {
        return Err(Music12Error::InvalidInput(format!(
            "simplifyChord level must be 0, 1, 2, or 3 (got {}).",
            lvl
        )));
    }

    let target = resolve_chord_target(input.into())?;

    if matches!(
        target.kind,
        ResolvedTargetKind::NoChord | ResolvedTargetKind::Unknown
    ) {
        return Err(Music12Error::Chord(ChordError(
            "Cannot simplify non-chord sentinel symbol.".to_string(),
        )));
    }

    if target.kind == ResolvedTargetKind::SpecialSet {
        return Ok(SimplifiedChord {
            root_piano_key_id: target.root_piano_key_id,
            skeleton_id: None,
            formula_id: target.formula_id,
            transform: target.transform,
            bass_piano_key_id: target.bass_piano_key_id,
        });
    }

    if target.kind == ResolvedTargetKind::Power5 {
        return Ok(SimplifiedChord {
            root_piano_key_id: target.root_piano_key_id,
            skeleton_id: None,
            formula_id: "power5".to_string(),
            transform: if lvl == 0 {
                target.transform
            } else {
                HashTransform::default()
            },
            bass_piano_key_id: if lvl == 0 {
                target.bass_piano_key_id
            } else {
                None
            },
        });
    }

    let skeleton_id = target.skeleton_id.ok_or_else(|| {
        Music12Error::Chord(ChordError(
            "Missing skeletonId on chord target.".to_string(),
        ))
    })?;

    if lvl == 0 {
        if let Some(meta) = target.matched_meta {
            return Ok(SimplifiedChord {
                root_piano_key_id: target.root_piano_key_id,
                skeleton_id: Some(skeleton_id),
                formula_id: meta.id.to_string(),
                transform: target.transform,
                bass_piano_key_id: target.bass_piano_key_id,
            });
        }
        return Ok(SimplifiedChord {
            root_piano_key_id: target.root_piano_key_id,
            skeleton_id: Some(skeleton_id),
            formula_id: skeleton_id.as_str().to_string(),
            transform: merge_decorations_into_transform(&target.decorations, &target.transform),
            bass_piano_key_id: target.bass_piano_key_id,
        });
    }

    if lvl == 1 {
        let keep_list = if skeleton_id.is_triad() {
            TRIAD_LEVEL1_KEEP_DEGREES
        } else {
            TETRAD_LEVEL1_KEEP_DEGREES
        };
        let mut kept = TransformPanel::new();
        for &deg in keep_list {
            if let Some(val) = target.decorations.get(&deg)
                && !val.is_empty()
                && val != "omit"
            {
                kept.insert(deg, val.clone());
            }
        }
        let matched = match_chord_formula_by_skeleton(skeleton_id, &kept);
        return Ok(SimplifiedChord {
            root_piano_key_id: target.root_piano_key_id,
            skeleton_id: Some(skeleton_id),
            formula_id: matched
                .map(|m| m.id.to_string())
                .unwrap_or_else(|| skeleton_id.as_str().to_string()),
            transform: HashTransform::default(),
            bass_piano_key_id: None,
        });
    }

    if lvl == 2 {
        return Ok(SimplifiedChord {
            root_piano_key_id: target.root_piano_key_id,
            skeleton_id: Some(skeleton_id),
            formula_id: skeleton_id.as_str().to_string(),
            transform: HashTransform::default(),
            bass_piano_key_id: None,
        });
    }

    let triad = skeleton_id.triad_skeleton_id().to_skeleton_id();
    Ok(SimplifiedChord {
        root_piano_key_id: target.root_piano_key_id,
        skeleton_id: Some(triad),
        formula_id: triad.as_str().to_string(),
        transform: HashTransform::default(),
        bass_piano_key_id: None,
    })
}

// ==================== format_chord_degree（spec/06 §9.3） ====================

/// 级数记谱体系：`Roman`（默认）或 `Nashville`。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Default)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum DegreeNotationSystem {
    #[default]
    Roman,
    Nashville,
}

impl DegreeNotationSystem {
    pub fn parse(s: &str) -> Option<DegreeNotationSystem> {
        match s {
            "roman" => Some(DegreeNotationSystem::Roman),
            "nashville" => Some(DegreeNotationSystem::Nashville),
            _ => None,
        }
    }
}

/// `format_chord_degree` 选项。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct FormatDegreeOptions {
    pub system: DegreeNotationSystem,
    pub style: ChordSymbolStyle,
    pub quality_style: ChordQualityStyle,
    pub include_bass: bool,
}

impl Default for FormatDegreeOptions {
    fn default() -> Self {
        FormatDegreeOptions {
            system: DegreeNotationSystem::Roman,
            style: ChordSymbolStyle::Score,
            quality_style: ChordQualityStyle::Standard,
            include_bass: true,
        }
    }
}

const MAJOR_DEGREE_TABLE: [(&str, &str); 12] = [
    ("I", "1"),
    ("♭II", "b2"),
    ("II", "2"),
    ("♭III", "b3"),
    ("III", "3"),
    ("IV", "4"),
    ("♭V", "b5"), // delta = 6 overridden below
    ("V", "5"),
    ("♭VI", "b6"),
    ("VI", "6"),
    ("♭VII", "b7"),
    ("VII", "7"),
];

const MINOR_DEGREE_TABLE: [(&str, &str); 12] = [
    ("I", "1"),
    ("♭II", "b2"),
    ("II", "2"),
    ("III", "3"),
    ("♯III", "#3"),
    ("IV", "4"),
    ("♭V", "b5"), // delta = 6 overridden below
    ("V", "5"),
    ("VI", "6"),
    ("♯VI", "#6"),
    ("VII", "7"),
    ("♯VII", "#7"),
];

fn lookup_relative_degree(
    delta: u8,
    mode: KeyMode,
    is_minor_family: bool,
) -> (&'static str, &'static str) {
    if delta == 6 {
        return if is_minor_family {
            ("♯IV", "#4")
        } else {
            ("♭V", "b5")
        };
    }
    match mode {
        KeyMode::Major => MAJOR_DEGREE_TABLE[delta as usize],
        KeyMode::Minor => MINOR_DEGREE_TABLE[delta as usize],
    }
}

/// 罗马数字 / Nashville 相对级数格式化（spec/06 §9.3，支持 `ChordDisplayTarget` 零胶水直通）。
pub fn format_chord_degree(
    input: impl Into<ChordDisplayTarget>,
    key_context: &KeyContext,
    options: Option<&FormatDegreeOptions>,
) -> Result<String, Music12Error> {
    validate_key_context(key_context)?;

    let default_opts = FormatDegreeOptions::default();
    let opts = options.unwrap_or(&default_opts);

    let target = resolve_chord_target(input.into())?;
    if target.kind == ResolvedTargetKind::NoChord {
        return Ok("N.C.".to_string());
    }
    if target.kind == ResolvedTargetKind::Unknown {
        return Ok("X".to_string());
    }

    let mut is_minor_family = false;
    if target.kind == ResolvedTargetKind::Chord
        && let Some(skel) = target.skeleton_id
    {
        if let Some(meta) = target.matched_meta {
            is_minor_family = meta.tags.contains(&"min")
                || meta.tags.contains(&"dim")
                || meta.tags.contains(&"halfdim");
        } else {
            let triad = skel.triad_skeleton_id();
            is_minor_family = matches!(
                triad,
                crate::chordformula::TriadSkeletonId::Min3
                    | crate::chordformula::TriadSkeletonId::Dim3
            );
        }
    }

    let delta = (target.root_piano_key_id + 12 - key_context.tonic_piano_key_id) % 12;
    let (roman_raw, nashville_raw) =
        lookup_relative_degree(delta, key_context.mode, is_minor_family);

    let mut body = match opts.system {
        DegreeNotationSystem::Roman => {
            let mut roman_prefix = if is_minor_family {
                roman_raw.to_lowercase()
            } else {
                roman_raw.to_string()
            };
            if opts.style == ChordSymbolStyle::Ascii {
                roman_prefix = to_ascii_style(&roman_prefix);
            }

            match target.kind {
                ResolvedTargetKind::SpecialSet => format!("{}·{}", roman_prefix, target.cn_name),
                ResolvedTargetKind::Power5 => format!("{}5", roman_prefix),
                ResolvedTargetKind::Chord => {
                    let mut suffix = target.raw_quality_symbol;
                    if opts.style == ChordSymbolStyle::Ascii {
                        suffix = to_ascii_style(&suffix);
                    }
                    if is_minor_family {
                        if let Some(rest) = suffix.strip_prefix('m')
                            && !rest.starts_with("aj")
                        {
                            suffix = rest.to_string();
                        }
                        if let Some(rest) = suffix.strip_prefix('M')
                            && starts_with_major_extension_digits(rest)
                        {
                            let effective = if opts.quality_style == ChordQualityStyle::Jazz
                                && opts.style == ChordSymbolStyle::Ascii
                            {
                                ChordQualityStyle::Short
                            } else {
                                opts.quality_style
                            };
                            let maj_tok = match effective {
                                ChordQualityStyle::Standard => "maj",
                                ChordQualityStyle::Jazz => "Δ",
                                ChordQualityStyle::Short => "M",
                            };
                            suffix = format!("{}{}", maj_tok, rest);
                        }
                    } else {
                        suffix = apply_quality_style_to_major_prefix(
                            &suffix,
                            opts.quality_style,
                            opts.style,
                        );
                    }
                    format!("{}{}", roman_prefix, suffix)
                }
                ResolvedTargetKind::NoChord | ResolvedTargetKind::Unknown => unreachable!(),
            }
        }
        DegreeNotationSystem::Nashville => match target.kind {
            ResolvedTargetKind::SpecialSet => format!("{}·{}", nashville_raw, target.cn_name),
            ResolvedTargetKind::Power5 => format!("{}5", nashville_raw),
            ResolvedTargetKind::Chord => {
                let mut suffix = apply_quality_style_to_major_prefix(
                    &target.raw_quality_symbol,
                    opts.quality_style,
                    opts.style,
                );
                if opts.style == ChordSymbolStyle::Ascii {
                    suffix = to_ascii_style(&suffix);
                }
                format!("{}{}", nashville_raw, suffix)
            }
            ResolvedTargetKind::NoChord | ResolvedTargetKind::Unknown => unreachable!(),
        },
    };

    if opts.include_bass
        && let Some(bass_pk) = target.bass_piano_key_id
        && bass_pk != target.root_piano_key_id
    {
        let bass_delta = (bass_pk + 12 - key_context.tonic_piano_key_id) % 12;
        let (_, bass_nash) = lookup_relative_degree(bass_delta, key_context.mode, is_minor_family);
        body = format!("{}/{}", body, bass_nash);
    }

    Ok(body)
}
