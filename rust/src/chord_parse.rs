//! 四阶段组合式和弦符号解析器（spec/04 §9，1:1 对齐 typescript/Chord/methods/parseChordSymbol.ts）。

use std::collections::BTreeMap;

use crate::chord::{Chord, ChordError, TransformPanel, default_chord_degree_interval};
use crate::chordformula::{
    CHORD_DEGREES, SkeletonId, decompose_interval_panel, match_chord_formula_by_skeleton,
};
use crate::data::CHORD_FORMULAS;
use crate::error::Music12Error;
use crate::factory::get_note_default_octave;
use crate::interval::{Interval, IntervalType};

/// 和弦符号语义分类（spec/04 §9.2）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ParsedChordKind {
    Chord,
    Power,
    NoChord,
    Unknown,
}

impl ParsedChordKind {
    pub fn as_str(self) -> &'static str {
        match self {
            ParsedChordKind::Chord => "chord",
            ParsedChordKind::Power => "power",
            ParsedChordKind::NoChord => "no_chord",
            ParsedChordKind::Unknown => "unknown",
        }
    }
}

/// 和弦符号解析方言。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ParsedChordDialect {
    Harte,
    Pop,
    Sentinel,
}

impl ParsedChordDialect {
    pub fn as_str(self) -> &'static str {
        match self {
            ParsedChordDialect::Harte => "harte",
            ParsedChordDialect::Pop => "pop",
            ParsedChordDialect::Sentinel => "sentinel",
        }
    }
}

/// 原子变换摘要（omit / sharp / flat / add；拥有所有权版本，对齐 TS `I_HashTransform`）。
#[derive(Debug, Clone, Default, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct HashTransform {
    pub omit: Vec<u8>,
    pub sharp: Vec<u8>,
    pub flat: Vec<u8>,
    pub add: Vec<u8>,
}

impl HashTransform {
    pub fn is_empty(&self) -> bool {
        self.omit.is_empty() && self.sharp.is_empty() && self.flat.is_empty() && self.add.is_empty()
    }

    /// 从静态 `&[TransformKV]` 借用切片构建拥有所有权的 `HashTransform`。
    pub fn from_kv(entries: &[crate::data::TransformKV]) -> Self {
        let mut out = HashTransform::default();
        for &(key, values) in entries {
            for &deg in values {
                if deg > 0 {
                    let d = deg as u8;
                    match key {
                        "omit" => out.omit.push(d),
                        "sharp" => out.sharp.push(d),
                        "flat" => out.flat.push(d),
                        _ => out.add.push(d),
                    }
                }
            }
        }
        out
    }

    /// 渲染为空格连接显示串（omit5 ♭2 ♯7 add2）。
    pub fn render(&self) -> String {
        let mut parts = Vec::new();
        for &d in &self.omit {
            parts.push(format!("omit{}", d));
        }
        for &d in &self.flat {
            parts.push(format!("♭{}", d));
        }
        for &d in &self.sharp {
            parts.push(format!("♯{}", d));
        }
        for &d in &self.add {
            parts.push(format!("add{}", d));
        }
        parts.join(" ")
    }
}

/// 四阶段和弦符号解析结果（spec/04 §9.2）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ParsedChordSymbol {
    pub raw: String,
    pub kind: ParsedChordKind,
    pub root_step: Option<String>,
    pub root_alter: Option<i8>,
    pub root_piano_key_id: Option<u8>,
    pub bass_step: Option<String>,
    pub bass_alter: Option<i8>,
    pub bass_piano_key_id: Option<u8>,
    pub skeleton_id: Option<SkeletonId>,
    pub decorations: TransformPanel,
    pub formula_id: Option<String>,
    pub transforms: HashTransform,
    pub interval_panel: BTreeMap<u8, String>,
    pub piano_key_ids: Vec<u8>,
    pub dialect: ParsedChordDialect,
}

fn parse_err(position: usize, reason: impl Into<String>) -> Music12Error {
    Music12Error::ChordParse {
        position,
        reason: reason.into(),
    }
}

fn natural_degree_semitones(deg: u8) -> Option<i32> {
    match deg {
        1 | 8 => Some(0),
        2 | 9 => Some(2),
        3 | 10 => Some(4),
        4 | 11 => Some(5),
        5 | 12 => Some(7),
        6 | 13 => Some(9),
        7 => Some(11),
        _ => None,
    }
}

fn is_valid_chord_degree(deg: u8) -> bool {
    CHORD_DEGREES.contains(&deg)
}

fn map_degree_alter_to_interval(deg: u8, alter_delta: i8) -> Result<&'static str, Music12Error> {
    let std = default_chord_degree_interval(deg).ok_or_else(|| {
        parse_err(
            0,
            format!("Unsupported chord degree {} in alteration.", deg),
        )
    })?;
    if alter_delta == 0 {
        return Ok(std);
    }
    if std == "maj" {
        match alter_delta {
            1 => Ok("aug"),
            2 => Ok("aug+"),
            -1 => Ok("min"),
            -2 => Ok("dim"),
            _ => Err(parse_err(
                0,
                format!(
                    "Unsupported interval alteration ({}) on degree {}.",
                    alter_delta, deg
                ),
            )),
        }
    } else {
        match alter_delta {
            1 => Ok("aug"),
            2 => Ok("aug+"),
            -1 => Ok("dim"),
            -2 => Ok("dim-"),
            _ => Err(parse_err(
                0,
                format!(
                    "Unsupported interval alteration ({}) on degree {}.",
                    alter_delta, deg
                ),
            )),
        }
    }
}

struct NotePrefixParse {
    step: String,
    alter: i8,
    piano_key_id: u8,
    consumed_bytes: usize,
}

fn is_word_char(ch: char) -> bool {
    ch.is_ascii_alphanumeric() || ch == '_'
}

fn starts_with_alt_degree_boundary(after: &str) -> bool {
    for tok in ["11", "13", "5", "9"] {
        if let Some(rest) = after.strip_prefix(tok)
            && rest.chars().next().is_none_or(|c| !is_word_char(c))
        {
            return true;
        }
    }
    false
}

/// 解析音名前缀（根音或低音）：必须大写 A-G 开头，同向变音累计 |alter| <= 2。
fn parse_note_prefix(s: &str, require_full_consume: bool) -> Result<NotePrefixParse, Music12Error> {
    let mut iter = s.char_indices();
    let Some((_, first)) = iter.next() else {
        return Err(parse_err(
            0,
            format!("Invalid note step in chord symbol: {:?}.", s),
        ));
    };
    if !matches!(first, 'A'..='G') {
        return Err(parse_err(
            0,
            format!("Invalid note step in chord symbol: {:?}.", s),
        ));
    }

    let step = first.to_string();
    let mut consumed = first.len_utf8();
    let mut alter: i8 = 0;
    let mut dir: i8 = 0;

    while consumed < s.len() {
        let rest = &s[consumed..];
        let Some(ch) = rest.chars().next() else {
            break;
        };
        let ch_len = ch.len_utf8();
        if ch == '𝄪' || ch == 'x' {
            if dir == -1 || alter + 2 > 2 {
                if !require_full_consume && dir != -1 && alter == 2 {
                    break;
                }
                return Err(parse_err(
                    consumed,
                    format!("Note accidental exceeds |alter| <= 2 in {:?}.", s),
                ));
            }
            dir = 1;
            alter += 2;
            consumed += ch_len;
        } else if ch == '𝄫' {
            if dir == 1 || alter - 2 < -2 {
                if !require_full_consume && dir != 1 && alter == -2 {
                    break;
                }
                return Err(parse_err(
                    consumed,
                    format!("Note accidental exceeds |alter| <= 2 in {:?}.", s),
                ));
            }
            dir = -1;
            alter -= 2;
            consumed += ch_len;
        } else if ch == '#' || ch == '♯' {
            if dir == -1 {
                break;
            }
            if alter == 2 {
                let after = &s[consumed + ch_len..];
                if !require_full_consume && starts_with_alt_degree_boundary(after) {
                    break;
                }
                return Err(parse_err(
                    consumed,
                    format!("Note accidental exceeds |alter| <= 2 in {:?}.", s),
                ));
            }
            dir = 1;
            alter += 1;
            consumed += ch_len;
        } else if ch == 'b' || ch == '♭' {
            if dir == 1 {
                break;
            }
            if alter == -2 {
                let after = &s[consumed + ch_len..];
                if !require_full_consume && starts_with_alt_degree_boundary(after) {
                    break;
                }
                return Err(parse_err(
                    consumed,
                    format!("Note accidental exceeds |alter| <= 2 in {:?}.", s),
                ));
            }
            dir = -1;
            alter -= 1;
            consumed += ch_len;
        } else {
            break;
        }
    }

    if require_full_consume && consumed != s.len() {
        return Err(parse_err(
            consumed,
            format!("Invalid slash bass note: {:?}.", s),
        ));
    }

    let note = get_note_default_octave(&step, alter as i32)?;
    Ok(NotePrefixParse {
        step,
        alter,
        piano_key_id: note.piano_key_id(),
        consumed_bytes: consumed,
    })
}

/// 切分低音斜杠（保护 6/9 与 m/maj、m/M、min/maj 等内部斜杠）。
fn split_descriptor_and_bass(
    rest: &str,
    is_harte: bool,
) -> Result<(&str, Option<&str>), Music12Error> {
    let mut slash_indices = Vec::new();
    for (byte_idx, ch) in rest.char_indices() {
        if ch != '/' {
            continue;
        }
        if !is_harte {
            let before = &rest[..byte_idx];
            let after = &rest[byte_idx + 1..];
            let prev_char = before.chars().next_back();
            if prev_char == Some('6') && after.starts_with('9') {
                continue;
            }
            let before_lower = before.to_ascii_lowercase();
            let is_minor_before =
                before_lower == "m" || before_lower == "min" || before_lower == "-";
            let is_maj_after = after.starts_with("maj")
                || after.starts_with("ma")
                || after.starts_with('M')
                || after.starts_with('Δ')
                || after.starts_with('∆')
                || after.starts_with('^');
            if is_minor_before && is_maj_after {
                continue;
            }
        }
        slash_indices.push(byte_idx);
    }

    if slash_indices.len() > 1 {
        return Err(parse_err(
            slash_indices[1],
            format!("Multiple slash bass delimiters in {:?}.", rest),
        ));
    }
    let Some(&split_at) = slash_indices.first() else {
        return Ok((rest, None));
    };

    let descriptor = &rest[..split_at];
    let bass_raw = &rest[split_at + 1..];
    if bass_raw.is_empty() {
        return Err(parse_err(split_at, "Trailing '/' with empty bass note."));
    }
    Ok((descriptor, Some(bass_raw)))
}

fn check_parentheses(s: &str) -> Result<(), Music12Error> {
    let mut depth: i32 = 0;
    let chars: Vec<(usize, char)> = s.char_indices().collect();
    for (idx, &(byte_pos, ch)) in chars.iter().enumerate() {
        if ch == '(' {
            if chars.get(idx + 1).is_some_and(|&(_, next)| next == ')') {
                return Err(parse_err(
                    byte_pos,
                    format!("Empty parentheses \"()\" in chord descriptor {:?}.", s),
                ));
            }
            depth += 1;
        } else if ch == ')' {
            depth -= 1;
            if depth < 0 {
                return Err(parse_err(
                    byte_pos,
                    format!("Unmatched \")\" in chord descriptor {:?}.", s),
                ));
            }
        }
    }
    if depth != 0 {
        return Err(parse_err(
            0,
            format!("Unclosed \"(\" in chord descriptor {:?}.", s),
        ));
    }
    Ok(())
}

fn compute_piano_key_ids(
    root_piano_key_id: u8,
    panel: &BTreeMap<u8, String>,
) -> Result<Vec<u8>, Music12Error> {
    let mut ids = vec![root_piano_key_id];
    for &deg in &CHORD_DEGREES {
        if let Some(itv_str) = panel.get(&deg) {
            let itype = IntervalType::parse(itv_str)
                .ok_or_else(|| ChordError(format!("unknown interval type: {}", itv_str)))?;
            let interval = Interval::new(itype, deg as i32)?;
            let pk = (((root_piano_key_id as i32 + interval.semitone_gap) % 12) + 12) % 12;
            let pk_u8 = pk as u8;
            if !ids.contains(&pk_u8) {
                ids.push(pk_u8);
            }
        }
    }
    Ok(ids)
}

pub(crate) fn decorations_to_hash_transform(decorations: &TransformPanel) -> HashTransform {
    let mut out = HashTransform::default();
    for &deg in &CHORD_DEGREES {
        let Some(val) = decorations.get(&deg) else {
            continue;
        };
        if val.is_empty() {
            continue;
        }
        if val == "omit" {
            out.omit.push(deg);
            continue;
        }
        let std = default_chord_degree_interval(deg).unwrap_or("");
        if val == std {
            out.add.push(deg);
        } else if val == "aug" || val == "aug+" {
            out.sharp.push(deg);
        } else {
            out.flat.push(deg);
        }
    }
    out
}

fn is_pure_power_panel(panel: &BTreeMap<u8, String>) -> bool {
    if panel.get(&5).map(String::as_str) != Some("p") {
        return false;
    }
    CHORD_DEGREES
        .iter()
        .all(|&deg| deg == 5 || !panel.contains_key(&deg))
}

fn harte_shorthand_panel(shorthand: &str) -> Option<&'static [(u8, &'static str)]> {
    Some(match shorthand {
        "maj" => &[(3, "maj"), (5, "p")],
        "min" => &[(3, "min"), (5, "p")],
        "dim" => &[(3, "min"), (5, "dim")],
        "aug" => &[(3, "maj"), (5, "aug")],
        "sus2" => &[(2, "maj"), (5, "p")],
        "sus4" | "sus" => &[(4, "p"), (5, "p")],
        "maj6" => &[(3, "maj"), (5, "p"), (6, "maj")],
        "min6" => &[(3, "min"), (5, "p"), (6, "maj")],
        "7" => &[(3, "maj"), (5, "p"), (7, "min")],
        "maj7" => &[(3, "maj"), (5, "p"), (7, "maj")],
        "min7" => &[(3, "min"), (5, "p"), (7, "min")],
        "dim7" => &[(3, "min"), (5, "dim"), (7, "dim")],
        "hdim7" | "halfdim7" => &[(3, "min"), (5, "dim"), (7, "min")],
        "minmaj7" => &[(3, "min"), (5, "p"), (7, "maj")],
        "aug7" => &[(3, "maj"), (5, "aug"), (7, "min")],
        "9" => &[(3, "maj"), (5, "p"), (7, "min"), (9, "maj")],
        "maj9" => &[(3, "maj"), (5, "p"), (7, "maj"), (9, "maj")],
        "min9" => &[(3, "min"), (5, "p"), (7, "min"), (9, "maj")],
        "minmaj9" => &[(3, "min"), (5, "p"), (7, "maj"), (9, "maj")],
        "11" => &[(3, "maj"), (5, "p"), (7, "min"), (9, "maj"), (11, "p")],
        "maj11" => &[(3, "maj"), (5, "p"), (7, "maj"), (9, "maj"), (11, "p")],
        "min11" => &[(3, "min"), (5, "p"), (7, "min"), (9, "maj"), (11, "p")],
        "minmaj11" => &[(3, "min"), (5, "p"), (7, "maj"), (9, "maj"), (11, "p")],
        "13" => &[
            (3, "maj"),
            (5, "p"),
            (7, "min"),
            (9, "maj"),
            (11, "p"),
            (13, "maj"),
        ],
        "maj13" => &[
            (3, "maj"),
            (5, "p"),
            (7, "maj"),
            (9, "maj"),
            (11, "p"),
            (13, "maj"),
        ],
        "min13" => &[
            (3, "min"),
            (5, "p"),
            (7, "min"),
            (9, "maj"),
            (11, "p"),
            (13, "maj"),
        ],
        "minmaj13" => &[
            (3, "min"),
            (5, "p"),
            (7, "maj"),
            (9, "maj"),
            (11, "p"),
            (13, "maj"),
        ],
        _ => return None,
    })
}

struct Stage2Result {
    kind: ParsedChordKind,
    panel: BTreeMap<u8, String>,
    fallback_skeleton: SkeletonId,
}

fn parse_harte_descriptor(descriptor: &str) -> Result<Stage2Result, Music12Error> {
    check_parentheses(descriptor)?;
    let trimmed = descriptor.trim();

    let (shorthand, deg_list_opt) = if let Some(open_idx) = trimmed.find('(') {
        if !trimmed.ends_with(')') {
            return Err(parse_err(
                open_idx,
                format!("Invalid Harte chord descriptor: {:?}.", descriptor),
            ));
        }
        let close_idx = trimmed.len() - 1;
        let inner = &trimmed[open_idx + 1..close_idx];
        if inner.contains('(') || inner.contains(')') {
            return Err(parse_err(
                open_idx,
                format!("Invalid Harte chord descriptor: {:?}.", descriptor),
            ));
        }
        (trimmed[..open_idx].trim(), Some(inner))
    } else {
        (trimmed, None)
    };

    if shorthand.is_empty() && deg_list_opt.is_none() {
        return Err(parse_err(0, "Empty Harte chord descriptor after ':'."));
    }

    let mut panel: BTreeMap<u8, String> = BTreeMap::new();
    let mut is_unison_only = false;

    if shorthand == "1" {
        is_unison_only = true;
    } else if shorthand == "5" {
        panel.insert(5, "p".to_string());
    } else if !shorthand.is_empty() {
        let base = harte_shorthand_panel(shorthand)
            .ok_or_else(|| parse_err(0, format!("Unknown Harte shorthand: {:?}.", shorthand)))?;
        for &(deg, itv) in base {
            panel.insert(deg, itv.to_string());
        }
    }

    if let Some(deg_list_str) = deg_list_opt {
        let mut seen: BTreeMap<u8, String> = BTreeMap::new();
        for raw_tok in deg_list_str.split(',') {
            let tok = raw_tok.trim();
            if tok.is_empty() {
                return Err(parse_err(
                    0,
                    format!("Empty degree item in Harte \"({})\"", deg_list_str),
                ));
            }
            if let Some(after_star) = tok.strip_prefix('*') {
                let mut rest = after_star;
                while let Some(c) = rest.chars().next() {
                    if matches!(c, '#' | 'b' | '♯' | '♭') {
                        rest = &rest[c.len_utf8()..];
                    } else {
                        break;
                    }
                }
                if rest.is_empty() || !rest.chars().all(|c| c.is_ascii_digit()) {
                    return Err(parse_err(
                        0,
                        format!("Invalid Harte omit token: {:?}.", tok),
                    ));
                }
                let d: u8 = rest
                    .parse()
                    .map_err(|_| parse_err(0, format!("Invalid Harte omit token: {:?}.", tok)))?;
                if d == 1 {
                    return Err(parse_err(0, "Cannot omit root degree 1."));
                }
                if !is_valid_chord_degree(d) {
                    return Err(parse_err(
                        0,
                        format!("Invalid omit degree {} in {:?}.", d, tok),
                    ));
                }
                if let Some(prev) = seen.get(&d)
                    && prev != "omit"
                {
                    return Err(parse_err(
                        0,
                        format!("Conflicting degree {} in \"({})\"", d, deg_list_str),
                    ));
                }
                seen.insert(d, "omit".to_string());
                panel.remove(&d);
            } else {
                let mut acc_count = 0usize;
                let mut delta: i8 = 0;
                let mut rest = tok;
                while let Some(c) = rest.chars().next() {
                    if matches!(c, '#' | '♯' | 'b' | '♭') {
                        acc_count += 1;
                        if acc_count > 2 {
                            return Err(parse_err(
                                0,
                                format!("Invalid Harte degree token: {:?}.", tok),
                            ));
                        }
                        delta += if c == '#' || c == '♯' { 1 } else { -1 };
                        rest = &rest[c.len_utf8()..];
                    } else {
                        break;
                    }
                }
                if rest.is_empty() || !rest.chars().all(|c| c.is_ascii_digit()) {
                    return Err(parse_err(
                        0,
                        format!("Invalid Harte degree token: {:?}.", tok),
                    ));
                }
                let d: u8 = rest
                    .parse()
                    .map_err(|_| parse_err(0, format!("Invalid Harte degree token: {:?}.", tok)))?;
                if d == 1 {
                    if delta != 0 {
                        return Err(parse_err(
                            0,
                            format!("Root degree 1 cannot be altered: {:?}.", tok),
                        ));
                    }
                    continue;
                }
                if !is_valid_chord_degree(d) {
                    return Err(parse_err(0, format!("Unsupported Harte degree: {}.", d)));
                }
                let itv = map_degree_alter_to_interval(d, delta)?;
                if let Some(prev) = seen.get(&d)
                    && prev != itv
                {
                    return Err(parse_err(
                        0,
                        format!("Conflicting alterations on degree {}.", d),
                    ));
                }
                seen.insert(d, itv.to_string());
                panel.insert(d, itv.to_string());
                is_unison_only = false;
            }
        }
    }

    if is_unison_only {
        return Err(parse_err(0, "Single unison degree '1' is not a chord."));
    }

    if is_pure_power_panel(&panel) {
        return Ok(Stage2Result {
            kind: ParsedChordKind::Power,
            panel,
            fallback_skeleton: SkeletonId::Maj3,
        });
    }

    if panel.is_empty() {
        return Err(parse_err(
            0,
            format!("No intervals remain in Harte descriptor {:?}.", descriptor),
        ));
    }

    let fallback_skeleton = if shorthand == "min" || shorthand.starts_with("min") {
        SkeletonId::Min3
    } else {
        SkeletonId::Maj3
    };
    Ok(Stage2Result {
        kind: ParsedChordKind::Chord,
        panel,
        fallback_skeleton,
    })
}

#[derive(Clone, Copy)]
enum BaseGuard {
    None,
    NotStartsWith2,
    NotStartsWithMit,
    NotExtDigits,
    NotExtDigitsOrLower,
    MinorWordBoundary,
    SingleMBoundary,
    NotDashAltDigit,
}

impl BaseGuard {
    fn check(self, rest: &str) -> bool {
        let not_followed_by_letters =
            |s: &str| s.chars().next().is_none_or(|c| !c.is_ascii_alphabetic());
        let starts_with_verb = |s: &str| {
            s.starts_with("add")
                || s.starts_with("omit")
                || s.starts_with("no")
                || s.starts_with("sus")
        };
        let starts_with_ext_digits = |s: &str| {
            s.starts_with('7') || s.starts_with('9') || s.starts_with("11") || s.starts_with("13")
        };
        match self {
            BaseGuard::None => true,
            BaseGuard::NotStartsWith2 => !rest.starts_with('2'),
            BaseGuard::NotStartsWithMit => !rest.starts_with("mit"),
            BaseGuard::NotExtDigits => !starts_with_ext_digits(rest),
            BaseGuard::NotExtDigitsOrLower => {
                !starts_with_ext_digits(rest)
                    && rest.chars().next().is_none_or(|c| !c.is_ascii_lowercase())
            }
            BaseGuard::MinorWordBoundary => not_followed_by_letters(rest) || starts_with_verb(rest),
            BaseGuard::SingleMBoundary => {
                !rest.starts_with("aj")
                    && !rest.starts_with("in")
                    && (not_followed_by_letters(rest) || starts_with_verb(rest))
            }
            BaseGuard::NotDashAltDigit => !starts_with_alt_degree_boundary(rest),
        }
    }
}

struct BasePrefixRule {
    prefixes: &'static [&'static str],
    panel: &'static [(u8, &'static str)],
    fallback_skeleton: SkeletonId,
    guard: BaseGuard,
}

const POP_BASE_RULES: &[BasePrefixRule] = &[
    // 小大七家族
    BasePrefixRule {
        prefixes: &["minmaj13", "m/maj13", "mmaj13", "mM13", "mΔ13"],
        panel: &[
            (3, "min"),
            (5, "p"),
            (7, "maj"),
            (9, "maj"),
            (11, "p"),
            (13, "maj"),
        ],
        fallback_skeleton: SkeletonId::MinMaj7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["minmaj11", "m/maj11", "mmaj11", "mM11", "mΔ11"],
        panel: &[(3, "min"), (5, "p"), (7, "maj"), (9, "maj"), (11, "p")],
        fallback_skeleton: SkeletonId::MinMaj7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["minmaj9", "m/maj9", "mmaj9", "mM9", "mΔ9"],
        panel: &[(3, "min"), (5, "p"), (7, "maj"), (9, "maj")],
        fallback_skeleton: SkeletonId::MinMaj7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &[
            "minmaj7",
            "m/maj7",
            "m/ma7",
            "m/M7",
            "mmaj7",
            "mM7",
            "-maj7",
            "-M7",
            "-Δ7",
            "mΔ7",
            "mΔ",
            "min(maj7)",
            "m(maj7)",
            "m(M7)",
            "-(maj7)",
            "-(M7)",
        ],
        panel: &[(3, "min"), (5, "p"), (7, "maj")],
        fallback_skeleton: SkeletonId::MinMaj7,
        guard: BaseGuard::None,
    },
    // 半减七与减七
    BasePrefixRule {
        prefixes: &["halfdim7", "hdim7", "ø7", "Ø7", "ø", "Ø"],
        panel: &[(3, "min"), (5, "dim"), (7, "min")],
        fallback_skeleton: SkeletonId::HalfDim7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["dim7", "°7", "º7", "o7"],
        panel: &[(3, "min"), (5, "dim"), (7, "dim")],
        fallback_skeleton: SkeletonId::Dim7,
        guard: BaseGuard::None,
    },
    // 增大七与增属七
    BasePrefixRule {
        prefixes: &["augmaj7", "+maj7", "+M7", "+Δ7", "+Δ"],
        panel: &[(3, "maj"), (5, "aug"), (7, "maj")],
        fallback_skeleton: SkeletonId::Maj7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["aug7", "+7"],
        panel: &[(3, "maj"), (5, "aug"), (7, "min")],
        fallback_skeleton: SkeletonId::Dom7,
        guard: BaseGuard::None,
    },
    // 大七/九/十一/十三系
    BasePrefixRule {
        prefixes: &["maj13", "Maj13", "Ma13", "M13", "Δ13", "^13"],
        panel: &[
            (3, "maj"),
            (5, "p"),
            (7, "maj"),
            (9, "maj"),
            (11, "p"),
            (13, "maj"),
        ],
        fallback_skeleton: SkeletonId::Maj7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["maj11", "Maj11", "Ma11", "M11", "Δ11", "^11"],
        panel: &[(3, "maj"), (5, "p"), (7, "maj"), (9, "maj"), (11, "p")],
        fallback_skeleton: SkeletonId::Maj7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["maj9", "Maj9", "Ma9", "M9", "Δ9", "^9"],
        panel: &[(3, "maj"), (5, "p"), (7, "maj"), (9, "maj")],
        fallback_skeleton: SkeletonId::Maj7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["maj7", "Maj7", "Ma7", "M7", "Δ7", "^7", "Δ", "^"],
        panel: &[(3, "maj"), (5, "p"), (7, "maj")],
        fallback_skeleton: SkeletonId::Maj7,
        guard: BaseGuard::None,
    },
    // 小七/九/十一/十三与小六系
    BasePrefixRule {
        prefixes: &["min13", "mi13", "m13", "-13"],
        panel: &[
            (3, "min"),
            (5, "p"),
            (7, "min"),
            (9, "maj"),
            (11, "p"),
            (13, "maj"),
        ],
        fallback_skeleton: SkeletonId::Min7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["min11", "mi11", "m11", "-11"],
        panel: &[(3, "min"), (5, "p"), (7, "min"), (9, "maj"), (11, "p")],
        fallback_skeleton: SkeletonId::Min7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["min9", "mi9", "m9", "-9"],
        panel: &[(3, "min"), (5, "p"), (7, "min"), (9, "maj")],
        fallback_skeleton: SkeletonId::Min7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["min7", "mi7", "m7", "-7"],
        panel: &[(3, "min"), (5, "p"), (7, "min")],
        fallback_skeleton: SkeletonId::Min7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &[
            "min6/9",
            "min69",
            "min6add9",
            "min3add6add9",
            "m6/9",
            "m69",
            "-6/9",
            "-69",
        ],
        panel: &[(3, "min"), (5, "p"), (6, "maj"), (9, "maj")],
        fallback_skeleton: SkeletonId::Min6,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["min6", "min3add6", "m6", "-6"],
        panel: &[(3, "min"), (5, "p"), (6, "maj")],
        fallback_skeleton: SkeletonId::Min6,
        guard: BaseGuard::None,
    },
    // 属七/九/十一/十三与大六系
    BasePrefixRule {
        prefixes: &["dom13", "13"],
        panel: &[
            (3, "maj"),
            (5, "p"),
            (7, "min"),
            (9, "maj"),
            (11, "p"),
            (13, "maj"),
        ],
        fallback_skeleton: SkeletonId::Dom7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["dom11", "11"],
        panel: &[(3, "maj"), (5, "p"), (7, "min"), (9, "maj"), (11, "p")],
        fallback_skeleton: SkeletonId::Dom7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["dom9", "9"],
        panel: &[(3, "maj"), (5, "p"), (7, "min"), (9, "maj")],
        fallback_skeleton: SkeletonId::Dom7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["dom7", "7"],
        panel: &[(3, "maj"), (5, "p"), (7, "min")],
        fallback_skeleton: SkeletonId::Dom7,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["maj6/9", "maj69", "maj6add9", "maj3add6add9", "6/9", "69"],
        panel: &[(3, "maj"), (5, "p"), (6, "maj"), (9, "maj")],
        fallback_skeleton: SkeletonId::Maj6,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["maj6", "maj3add6", "6"],
        panel: &[(3, "maj"), (5, "p"), (6, "maj")],
        fallback_skeleton: SkeletonId::Maj6,
        guard: BaseGuard::None,
    },
    // 挂留与基础三和弦
    BasePrefixRule {
        prefixes: &["sus2"],
        panel: &[(2, "maj"), (5, "p")],
        fallback_skeleton: SkeletonId::Sus2,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["sus4", "sus"],
        panel: &[(4, "p"), (5, "p")],
        fallback_skeleton: SkeletonId::Sus4,
        guard: BaseGuard::NotStartsWith2,
    },
    BasePrefixRule {
        prefixes: &["dim3", "dim", "°", "º"],
        panel: &[(3, "min"), (5, "dim")],
        fallback_skeleton: SkeletonId::Dim3,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["o"],
        panel: &[(3, "min"), (5, "dim")],
        fallback_skeleton: SkeletonId::Dim3,
        guard: BaseGuard::NotStartsWithMit,
    },
    BasePrefixRule {
        prefixes: &["aug3", "aug", "+"],
        panel: &[(3, "maj"), (5, "aug")],
        fallback_skeleton: SkeletonId::Aug3,
        guard: BaseGuard::None,
    },
    BasePrefixRule {
        prefixes: &["maj3", "major", "Major", "Maj", "maj"],
        panel: &[(3, "maj"), (5, "p")],
        fallback_skeleton: SkeletonId::Maj3,
        guard: BaseGuard::NotExtDigits,
    },
    BasePrefixRule {
        prefixes: &["Ma", "M"],
        panel: &[(3, "maj"), (5, "p")],
        fallback_skeleton: SkeletonId::Maj3,
        guard: BaseGuard::NotExtDigitsOrLower,
    },
    BasePrefixRule {
        prefixes: &["min3", "minor", "Minor", "Min", "min", "mi"],
        panel: &[(3, "min"), (5, "p")],
        fallback_skeleton: SkeletonId::Min3,
        guard: BaseGuard::MinorWordBoundary,
    },
    BasePrefixRule {
        prefixes: &["m"],
        panel: &[(3, "min"), (5, "p")],
        fallback_skeleton: SkeletonId::Min3,
        guard: BaseGuard::SingleMBoundary,
    },
    BasePrefixRule {
        prefixes: &["-"],
        panel: &[(3, "min"), (5, "p")],
        fallback_skeleton: SkeletonId::Min3,
        guard: BaseGuard::NotDashAltDigit,
    },
];

fn is_alt_token_prefix(s: &str) -> bool {
    let lower = s.to_ascii_lowercase();
    let rest = if let Some(r) = lower.strip_prefix("7alt") {
        r
    } else if let Some(r) = lower.strip_prefix("alt") {
        r
    } else {
        return false;
    };
    rest.chars().next().is_none_or(|c| !c.is_ascii_lowercase())
}

fn is_exact_alt_token(s: &str) -> bool {
    let lower = s.to_ascii_lowercase();
    lower == "alt" || lower == "7alt"
}

fn apply_single_modifier_token(
    token: &str,
    panel: &mut BTreeMap<u8, String>,
    modified_degrees: &mut BTreeMap<u8, String>,
    raw_symbol: &str,
    pos: usize,
) -> Result<(), Music12Error> {
    if is_exact_alt_token(token) {
        return Err(parse_err(
            pos,
            "Ambiguous altered chord 'alt': specify explicit alterations such as 7#5#9 or 7b5b9.",
        ));
    }

    if token == "sus2" {
        panel.remove(&3);
        panel.insert(2, "maj".to_string());
        return Ok(());
    }
    if token == "sus4" || token == "sus" {
        panel.remove(&3);
        panel.insert(4, "p".to_string());
        return Ok(());
    }

    if matches!(
        token,
        "maj7" | "Maj7" | "M7" | "Ma7" | "Δ7" | "Δ" | "^7" | "^"
    ) {
        if let Some(prev) = modified_degrees.get(&7)
            && prev != "maj"
        {
            return Err(parse_err(
                pos,
                format!("Conflicting 7th modifiers in {:?}.", raw_symbol),
            ));
        }
        modified_degrees.insert(7, "maj".to_string());
        panel.insert(7, "maj".to_string());
        return Ok(());
    }

    let lower = token.to_ascii_lowercase();
    if let Some(d_str) = lower
        .strip_prefix("omit")
        .or_else(|| lower.strip_prefix("no"))
        && !d_str.is_empty()
        && d_str.chars().all(|c| c.is_ascii_digit())
    {
        let d: u8 = d_str.parse().map_err(|_| {
            parse_err(
                pos,
                format!("Cannot omit unsupported degree in {:?}.", raw_symbol),
            )
        })?;
        if d == 1 {
            return Err(parse_err(pos, "Cannot omit root degree 1."));
        }
        if !is_valid_chord_degree(d) {
            return Err(parse_err(
                pos,
                format!("Cannot omit unsupported degree {} in {:?}.", d, raw_symbol),
            ));
        }
        if let Some(prev) = modified_degrees.get(&d)
            && prev != "omit"
        {
            return Err(parse_err(
                pos,
                format!(
                    "Conflicting modifier and omit on degree {} in {:?}.",
                    d, raw_symbol
                ),
            ));
        }
        modified_degrees.insert(d, "omit".to_string());
        panel.remove(&d);
        return Ok(());
    }

    if let Some(after_add) = lower.strip_prefix("add") {
        let (acc, d_str) = if let Some(first) = after_add.chars().next()
            && matches!(first, '#' | 'b' | '+' | '-')
        {
            (Some(first), &after_add[1..])
        } else {
            (None, after_add)
        };
        if !d_str.is_empty() && d_str.chars().all(|c| c.is_ascii_digit()) {
            let d: u8 = d_str
                .parse()
                .map_err(|_| parse_err(pos, format!("Invalid add degree in {:?}.", raw_symbol)))?;
            if !is_valid_chord_degree(d) {
                return Err(parse_err(
                    pos,
                    format!("Invalid add degree {} in {:?}.", d, raw_symbol),
                ));
            }
            let delta = match acc {
                Some('#' | '+') => 1,
                Some('b' | '-') => -1,
                _ => 0,
            };
            let itv = map_degree_alter_to_interval(d, delta)?;
            if d == 3
                && let Some(existing_third) = panel.get(&3)
                && existing_third != itv
            {
                return Err(parse_err(
                    pos,
                    format!("Conflicting third quality in {:?}.", raw_symbol),
                ));
            }
            if let Some(prev) = modified_degrees.get(&d)
                && prev != itv
            {
                return Err(parse_err(
                    pos,
                    format!("Conflicting modifiers on degree {} in {:?}.", d, raw_symbol),
                ));
            }
            modified_degrees.insert(d, itv.to_string());
            panel.insert(d, itv.to_string());
            return Ok(());
        }
    }

    // 后置增号简写: "+" 单独作修饰词时等价 "#5"（如 C7+）
    if token == "+" {
        if let Some(prev) = modified_degrees.get(&5)
            && prev != "aug"
        {
            return Err(parse_err(
                pos,
                format!("Conflicting 5th alterations in {:?}.", raw_symbol),
            ));
        }
        modified_degrees.insert(5, "aug".to_string());
        panel.insert(5, "aug".to_string());
        return Ok(());
    }

    // 前置变音: [#b+-]<digits>
    if let Some(first) = token.chars().next()
        && matches!(first, '#' | 'b' | '+' | '-')
    {
        let d_str = &token[1..];
        if !d_str.is_empty() && d_str.chars().all(|c| c.is_ascii_digit()) {
            let d: u8 = d_str.parse().map_err(|_| {
                parse_err(
                    pos,
                    format!(
                        "Unsupported altered degree {:?} in {:?}.",
                        token, raw_symbol
                    ),
                )
            })?;
            if !is_valid_chord_degree(d) {
                return Err(parse_err(
                    pos,
                    format!(
                        "Unsupported altered degree {:?} in {:?}.",
                        token, raw_symbol
                    ),
                ));
            }
            let delta = if first == '#' || first == '+' { 1 } else { -1 };
            let itv = map_degree_alter_to_interval(d, delta)?;
            if let Some(prev) = modified_degrees.get(&d)
                && prev != itv
            {
                return Err(parse_err(
                    pos,
                    format!(
                        "Conflicting alterations on degree {} in {:?}.",
                        d, raw_symbol
                    ),
                ));
            }
            modified_degrees.insert(d, itv.to_string());
            panel.insert(d, itv.to_string());
            return Ok(());
        }
    }

    // 后置变音: <digits>[#b+-]
    if let Some(last) = token.chars().next_back()
        && matches!(last, '#' | 'b' | '+' | '-')
    {
        let d_str = &token[..token.len() - 1];
        if !d_str.is_empty() && d_str.chars().all(|c| c.is_ascii_digit()) {
            let d: u8 = d_str.parse().map_err(|_| {
                parse_err(
                    pos,
                    format!(
                        "Unsupported altered degree {:?} in {:?}.",
                        token, raw_symbol
                    ),
                )
            })?;
            if !is_valid_chord_degree(d) {
                return Err(parse_err(
                    pos,
                    format!(
                        "Unsupported altered degree {:?} in {:?}.",
                        token, raw_symbol
                    ),
                ));
            }
            let delta = if last == '#' || last == '+' { 1 } else { -1 };
            let itv = map_degree_alter_to_interval(d, delta)?;
            if let Some(prev) = modified_degrees.get(&d)
                && prev != itv
            {
                return Err(parse_err(
                    pos,
                    format!(
                        "Conflicting alterations on degree {} in {:?}.",
                        d, raw_symbol
                    ),
                ));
            }
            modified_degrees.insert(d, itv.to_string());
            panel.insert(d, itv.to_string());
            return Ok(());
        }
    }

    // 自然延伸度数: 2 | 4 | 6 | 9 | 11 | 13
    if matches!(token, "2" | "4" | "6" | "9" | "11" | "13")
        && let Ok(d) = token.parse::<u8>()
        && let Some(itv) = default_chord_degree_interval(d)
    {
        if let Some(prev) = modified_degrees.get(&d)
            && prev != itv
        {
            return Err(parse_err(
                pos,
                format!("Conflicting modifiers on degree {} in {:?}.", d, raw_symbol),
            ));
        }
        modified_degrees.insert(d, itv.to_string());
        panel.insert(d, itv.to_string());
        return Ok(());
    }

    Err(parse_err(
        pos,
        format!(
            "Unrecognized chord modifier {:?} in {:?}.",
            token, raw_symbol
        ),
    ))
}

fn match_next_modifier_token(slice: &str) -> Option<&str> {
    // 1. sus2 | sus4 | sus
    for tok in ["sus2", "sus4", "sus"] {
        if slice.starts_with(tok) {
            return Some(&slice[..tok.len()]);
        }
    }
    // 2. maj7 | Maj7 | Ma7 | M7 | Δ7 | Δ | ^7 | ^
    for tok in ["maj7", "Maj7", "Ma7", "M7", "Δ7", "Δ", "^7", "^"] {
        if slice.starts_with(tok) {
            return Some(&slice[..tok.len()]);
        }
    }
    // 3. (omit|no)\d+ (case-insensitive)
    let lower = slice.to_ascii_lowercase();
    for prefix in ["omit", "no"] {
        if lower.starts_with(prefix) {
            let after = &slice[prefix.len()..];
            let digit_len = after.bytes().take_while(|b| b.is_ascii_digit()).count();
            if digit_len > 0 {
                return Some(&slice[..prefix.len() + digit_len]);
            }
        }
    }
    // 4. add[#b+-]?\d+ (case-insensitive)
    if lower.starts_with("add") {
        let mut idx = 3;
        if let Some(b) = slice.as_bytes().get(idx)
            && matches!(*b, b'#' | b'b' | b'+' | b'-')
        {
            idx += 1;
        }
        let digit_len = slice[idx..]
            .bytes()
            .take_while(|b| b.is_ascii_digit())
            .count();
        if digit_len > 0 {
            return Some(&slice[..idx + digit_len]);
        }
    }
    // 5. [#b+-](11|13|[2-9])
    if let Some(&first) = slice.as_bytes().first()
        && matches!(first, b'#' | b'b' | b'+' | b'-')
    {
        let after = &slice[1..];
        if after.starts_with("11") || after.starts_with("13") {
            return Some(&slice[..3]);
        }
        if let Some(&d) = after.as_bytes().first()
            && (b'2'..=b'9').contains(&d)
        {
            return Some(&slice[..2]);
        }
    }
    // 6. (11|13|[2-9])[#b+-]
    if (slice.starts_with("11") || slice.starts_with("13"))
        && let Some(&acc) = slice.as_bytes().get(2)
        && matches!(acc, b'#' | b'b' | b'+' | b'-')
    {
        return Some(&slice[..3]);
    }
    if let Some(&d) = slice.as_bytes().first()
        && (b'2'..=b'9').contains(&d)
        && let Some(&acc) = slice.as_bytes().get(1)
        && matches!(acc, b'#' | b'b' | b'+' | b'-')
    {
        return Some(&slice[..2]);
    }
    // 7. 11 | 13 | 2 | 4 | 6 | 9
    for tok in ["11", "13", "2", "4", "6", "9"] {
        if slice.starts_with(tok) {
            return Some(&slice[..tok.len()]);
        }
    }
    // 8. +
    if slice.starts_with('+') {
        return Some(&slice[..1]);
    }
    None
}

#[derive(Clone, Copy, PartialEq, Eq)]
enum InheritedVerb {
    Add,
    Omit,
}

fn consume_continuous_modifiers(
    segment: &str,
    panel: &mut BTreeMap<u8, String>,
    modified_degrees: &mut BTreeMap<u8, String>,
    raw_symbol: &str,
    inherited_verb: Option<InheritedVerb>,
) -> Result<Option<InheritedVerb>, Music12Error> {
    let mut verb = inherited_verb;

    if !segment.is_empty()
        && segment.bytes().all(|b| b.is_ascii_digit())
        && let Some(v) = verb
    {
        let combined = match v {
            InheritedVerb::Add => format!("add{}", segment),
            InheritedVerb::Omit => format!("omit{}", segment),
        };
        apply_single_modifier_token(&combined, panel, modified_degrees, raw_symbol, 0)?;
        return Ok(verb);
    }

    if verb == Some(InheritedVerb::Add)
        && let Some(&first) = segment.as_bytes().first()
        && matches!(first, b'#' | b'b' | b'+' | b'-')
        && segment.len() > 1
        && segment[1..].bytes().all(|b| b.is_ascii_digit())
    {
        let combined = format!("add{}", segment);
        apply_single_modifier_token(&combined, panel, modified_degrees, raw_symbol, 0)?;
        return Ok(verb);
    }

    let mut pos = 0usize;
    while pos < segment.len() {
        let slice = &segment[pos..];
        if is_alt_token_prefix(slice) {
            return Err(parse_err(
                pos,
                "Ambiguous altered chord 'alt': specify explicit alterations such as 7#5#9 or 7b5b9.",
            ));
        }
        let Some(tok) = match_next_modifier_token(slice) else {
            return Err(parse_err(
                pos,
                format!(
                    "Unrecognized chord modifier {:?} at offset {} in {:?}.",
                    slice, pos, raw_symbol
                ),
            ));
        };
        let lower_tok = tok.to_ascii_lowercase();
        if lower_tok.starts_with("omit") || lower_tok.starts_with("no") {
            verb = Some(InheritedVerb::Omit);
        } else if lower_tok.starts_with("add") {
            verb = Some(InheritedVerb::Add);
        } else {
            verb = None;
        }
        apply_single_modifier_token(tok, panel, modified_degrees, raw_symbol, pos)?;
        pos += tok.len();
    }

    Ok(verb)
}

fn is_valid_formula_prefix_rest(rest: &str) -> bool {
    if rest.is_empty() {
        return true;
    }
    if rest.starts_with('(')
        || rest.starts_with("add")
        || rest.starts_with("omit")
        || rest.starts_with("no")
        || rest.starts_with("sus")
    {
        return true;
    }
    if let Some(&first) = rest.as_bytes().first()
        && matches!(first, b'#' | b'b' | b'+' | b'-')
        && rest.as_bytes().get(1).is_some_and(|b| b.is_ascii_digit())
    {
        return true;
    }
    false
}

fn parse_pop_descriptor(
    raw_descriptor: &str,
    raw_symbol: &str,
) -> Result<Stage2Result, Music12Error> {
    check_parentheses(raw_descriptor)?;

    // Unicode 符号规范化（严格保留 M / m 大小写区分）
    let desc = raw_descriptor
        .trim()
        .replace('♯', "#")
        .replace('♭', "b")
        .replace('∆', "Δ")
        .replace(['−', '–'], "-");

    let desc_lower = desc.to_ascii_lowercase();
    if is_exact_alt_token(&desc) || desc_lower.contains("(alt)") {
        return Err(parse_err(
            0,
            "Ambiguous altered chord 'alt': specify explicit alterations such as 7#5#9 or 7b5b9.",
        ));
    }

    // 纯强力和弦 C5
    if desc == "5" {
        let mut panel = BTreeMap::new();
        panel.insert(5, "p".to_string());
        return Ok(Stage2Result {
            kind: ParsedChordKind::Power,
            panel,
            fallback_skeleton: SkeletonId::Maj3,
        });
    }

    // O(1) 精确命中内部 97 词典 ID
    if let Some(meta) = CHORD_FORMULAS.iter().find(|f| f.id == desc) {
        let mut panel = BTreeMap::new();
        for slot in meta.interval_list.iter().flatten() {
            panel.insert(slot.num, slot.itype.to_string());
        }
        let skel = SkeletonId::parse(meta.skeleton_id).unwrap_or(SkeletonId::Maj3);
        return Ok(Stage2Result {
            kind: ParsedChordKind::Chord,
            panel,
            fallback_skeleton: skel,
        });
    }

    let mut panel: BTreeMap<u8, String> = BTreeMap::new();
    let mut fallback_skeleton = SkeletonId::Maj3;
    let mut cursor = 0usize;
    let mut matched_base = false;

    // 优先检查 97 词典 ID 最长前缀
    let mut sorted_formulas: Vec<&crate::data::ChordFormulaData> = CHORD_FORMULAS.iter().collect();
    sorted_formulas.sort_by_key(|a| std::cmp::Reverse(a.id.len()));
    for meta in sorted_formulas {
        if let Some(rest) = desc.strip_prefix(meta.id)
            && is_valid_formula_prefix_rest(rest)
        {
            for slot in meta.interval_list.iter().flatten() {
                panel.insert(slot.num, slot.itype.to_string());
            }
            fallback_skeleton = SkeletonId::parse(meta.skeleton_id).unwrap_or(SkeletonId::Maj3);
            cursor = meta.id.len();
            matched_base = true;
            break;
        }
    }

    if !matched_base {
        for rule in POP_BASE_RULES {
            let mut hit_len = None;
            for &prefix in rule.prefixes {
                if let Some(rest) = desc.strip_prefix(prefix)
                    && rule.guard.check(rest)
                {
                    hit_len = Some(prefix.len());
                    break;
                }
            }
            if let Some(len) = hit_len {
                for &(deg, itv) in rule.panel {
                    panel.insert(deg, itv.to_string());
                }
                fallback_skeleton = rule.fallback_skeleton;
                cursor = len;
                matched_base = true;
                break;
            }
        }
    }

    if !matched_base {
        panel.insert(3, "maj".to_string());
        panel.insert(5, "p".to_string());
        fallback_skeleton = SkeletonId::Maj3;
    }

    let mut modified_degrees: BTreeMap<u8, String> = BTreeMap::new();
    let tail = &desc[cursor..];
    let mut i = 0usize;
    while i < tail.len() {
        let rem = &tail[i..];
        if rem.starts_with(' ') {
            i += 1;
            continue;
        }
        if let Some(after_open) = rem.strip_prefix('(') {
            let close_rel = after_open.find(')').ok_or_else(|| {
                parse_err(i, format!("Unclosed \"(\" in chord descriptor {:?}.", desc))
            })?;
            let inner = after_open[..close_rel].trim();
            let mut inherited_verb: Option<InheritedVerb> = None;
            for part in inner.split(|c: char| c == ',' || c == ';' || c.is_whitespace()) {
                let p = part.trim();
                if p.is_empty() {
                    continue;
                }
                inherited_verb = consume_continuous_modifiers(
                    p,
                    &mut panel,
                    &mut modified_degrees,
                    raw_symbol,
                    inherited_verb,
                )?;
            }
            i += 1 + close_rel + 1;
        } else {
            let next_paren = rem.find('(');
            let chunk = match next_paren {
                Some(idx) => rem[..idx].trim(),
                None => rem.trim(),
            };
            if !chunk.is_empty() {
                consume_continuous_modifiers(
                    chunk,
                    &mut panel,
                    &mut modified_degrees,
                    raw_symbol,
                    None,
                )?;
            }
            i = match next_paren {
                Some(idx) => i + idx,
                None => tail.len(),
            };
        }
    }

    if is_pure_power_panel(&panel) {
        return Ok(Stage2Result {
            kind: ParsedChordKind::Power,
            panel,
            fallback_skeleton: SkeletonId::Maj3,
        });
    }

    if panel.is_empty() {
        return Err(parse_err(
            0,
            format!("No intervals remain in chord symbol {:?}.", raw_symbol),
        ));
    }

    Ok(Stage2Result {
        kind: ParsedChordKind::Chord,
        panel,
        fallback_skeleton,
    })
}

fn parse_harte_degree_bass(s: &str) -> Option<(i8, u8)> {
    let mut delta: i8 = 0;
    let mut acc_count = 0usize;
    let mut rest = s;
    while let Some(c) = rest.chars().next() {
        if matches!(c, 'b' | '♭' | '#' | '♯') {
            acc_count += 1;
            if acc_count > 2 {
                return None;
            }
            delta += if c == '#' || c == '♯' { 1 } else { -1 };
            rest = &rest[c.len_utf8()..];
        } else {
            break;
        }
    }
    if rest.is_empty() || !rest.chars().all(|c| c.is_ascii_digit()) {
        return None;
    }
    let deg: u8 = rest.parse().ok()?;
    if (1..=13).contains(&deg) {
        Some((delta, deg))
    } else {
        None
    }
}

/// 四阶段组合式和弦符号解析器（spec/04 §9）。
pub fn parse_chord_symbol(symbol: &str) -> Result<ParsedChordSymbol, Music12Error> {
    let raw = symbol.trim().to_string();
    if raw.is_empty() {
        return Err(parse_err(0, "Empty chord symbol."));
    }

    // Stage 0: 哨兵分流
    let raw_upper = raw.to_ascii_uppercase();
    if matches!(raw_upper.as_str(), "N" | "NC" | "N.C." | "N.C") {
        return Ok(ParsedChordSymbol {
            raw,
            kind: ParsedChordKind::NoChord,
            root_step: None,
            root_alter: None,
            root_piano_key_id: None,
            bass_step: None,
            bass_alter: None,
            bass_piano_key_id: None,
            skeleton_id: None,
            decorations: TransformPanel::new(),
            formula_id: None,
            transforms: HashTransform::default(),
            interval_panel: BTreeMap::new(),
            piano_key_ids: Vec::new(),
            dialect: ParsedChordDialect::Sentinel,
        });
    }

    if raw_upper == "X" {
        return Ok(ParsedChordSymbol {
            raw,
            kind: ParsedChordKind::Unknown,
            root_step: None,
            root_alter: None,
            root_piano_key_id: None,
            bass_step: None,
            bass_alter: None,
            bass_piano_key_id: None,
            skeleton_id: None,
            decorations: TransformPanel::new(),
            formula_id: None,
            transforms: HashTransform::default(),
            interval_panel: BTreeMap::new(),
            piano_key_ids: Vec::new(),
            dialect: ParsedChordDialect::Sentinel,
        });
    }

    // Stage 1: 根音与低音切分
    let root_info = parse_note_prefix(&raw, false)?;
    let mut after_root = &raw[root_info.consumed_bytes..];
    let is_harte = if let Some(stripped) = after_root.strip_prefix(':') {
        after_root = stripped;
        true
    } else {
        false
    };

    let (descriptor, bass_raw) = split_descriptor_and_bass(after_root, is_harte)?;

    let mut bass_step: Option<String> = None;
    let mut bass_alter: Option<i8> = None;
    let mut bass_piano_key_id: Option<u8> = None;

    if let Some(br) = bass_raw {
        let trimmed_bass = br.trim();
        if is_harte
            && let Some((delta, deg_num)) = parse_harte_degree_bass(trimmed_bass)
            && let Some(base_semi) = natural_degree_semitones(deg_num)
        {
            let pk = (((root_info.piano_key_id as i32 + base_semi + delta as i32) % 12) + 12) % 12;
            bass_piano_key_id = Some(pk as u8);
        } else {
            let bass_note = parse_note_prefix(trimmed_bass, true)?;
            bass_step = Some(bass_note.step);
            bass_alter = Some(bass_note.alter);
            bass_piano_key_id = Some(bass_note.piano_key_id);
        }
    }

    // Stage 2: 词法与度数面板合成
    let stage2 = if is_harte {
        parse_harte_descriptor(descriptor)?
    } else {
        parse_pop_descriptor(descriptor, &raw)?
    };

    let dialect = if is_harte {
        ParsedChordDialect::Harte
    } else {
        ParsedChordDialect::Pop
    };

    if stage2.kind == ParsedChordKind::Power {
        let mut power_panel = BTreeMap::new();
        power_panel.insert(5, "p".to_string());
        return Ok(ParsedChordSymbol {
            raw,
            kind: ParsedChordKind::Power,
            root_step: Some(root_info.step),
            root_alter: Some(root_info.alter),
            root_piano_key_id: Some(root_info.piano_key_id),
            bass_step,
            bass_alter,
            bass_piano_key_id,
            skeleton_id: None,
            decorations: TransformPanel::new(),
            formula_id: None,
            transforms: HashTransform::default(),
            interval_panel: power_panel,
            piano_key_ids: vec![root_info.piano_key_id, (root_info.piano_key_id + 7) % 12],
            dialect,
        });
    }

    // Stage 3: 18 骨架规范分解与内部 97 词典归约
    let decomp = decompose_interval_panel(&stage2.panel, stage2.fallback_skeleton);
    let formula_id = match_chord_formula_by_skeleton(decomp.skeleton_id, &decomp.decorations)
        .map(|m| m.id.to_string());
    let transforms = decorations_to_hash_transform(&decomp.decorations);
    let piano_key_ids = compute_piano_key_ids(root_info.piano_key_id, &stage2.panel)?;

    Ok(ParsedChordSymbol {
        raw,
        kind: ParsedChordKind::Chord,
        root_step: Some(root_info.step),
        root_alter: Some(root_info.alter),
        root_piano_key_id: Some(root_info.piano_key_id),
        bass_step,
        bass_alter,
        bass_piano_key_id,
        skeleton_id: Some(decomp.skeleton_id),
        decorations: decomp.decorations,
        formula_id,
        transforms,
        interval_panel: stage2.panel,
        piano_key_ids,
        dialect,
    })
}

/// 将 `parse_chord_symbol` 的解析结果还原为 `Chord` 实例（`power` / `no_chord` / `unknown` 返回 `Ok(None)`）。
pub fn parsed_chord_to_chord(parsed: &ParsedChordSymbol) -> Result<Option<Chord>, Music12Error> {
    if parsed.kind != ParsedChordKind::Chord {
        return Ok(None);
    }
    let Some(root_pk) = parsed.root_piano_key_id else {
        return Ok(None);
    };
    let Some(skeleton_id) = parsed.skeleton_id else {
        return Ok(None);
    };
    let chord =
        Chord::from_skeleton_and_decorations(root_pk, skeleton_id, parsed.decorations.clone())?;
    Ok(Some(chord))
}
