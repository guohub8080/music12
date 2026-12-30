//! 和弦三层镜像模型（v6.0 定稿，spec/04 §1–§9）：
//! 1. 第一层：18 原子功能骨架 (`SkeletonId`) + 装饰面板 (`TransformPanel`) / 幕后 97 词典
//! 2. 第二层：客观琴键和弦 (`Chord`)，零实例大表依赖
//! 3. 第三层：五线谱音名拼写与变音统计 (`ChordSpelling` + `spelling_to_notes`)

use std::cmp::Ordering;
use std::collections::{BTreeMap, HashMap, HashSet};
use std::fmt;

pub use crate::chord_parse::{
    HashTransform, ParsedChordDialect, ParsedChordKind, ParsedChordSymbol, parse_chord_symbol,
    parsed_chord_to_chord,
};
pub use crate::chordformula::{
    CHORD_DEGREES, SKELETON_IDS, SkeletonDecomposition, SkeletonId, TRIAD_SKELETON_IDS,
    TriadSkeletonId, decompose_interval_panel, derive_skeleton, is_skeleton_id,
    is_triad_skeleton_id,
};

use crate::chordformula::match_chord_formula_by_skeleton;
use crate::data::CHORD_FORMULAS;
use crate::data::types::IntervalRef;
use crate::error::Music12Error;
use crate::interval::{Interval, IntervalType};
use crate::keymask;
use crate::note::Note;

/// 和弦错误（与 TS `ChordError` 语义一一对应）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ChordError(pub String);

impl fmt::Display for ChordError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}", self.0)
    }
}
impl std::error::Error for ChordError {}

/// 装饰/变换面板：度数 (`2..=13`) → 变换值（`"omit"` 或音程类型字符串）。
pub type TransformPanel = BTreeMap<u8, String>;

/// `interval_list` 元素（类型 + 度数）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct IntervalEntry {
    pub itype: String,
    pub degree: u8,
}

/// 各和弦度数的自然基准音程类型（spec/04 §3.1）。
pub fn default_chord_degree_interval(degree: u8) -> Option<&'static str> {
    match degree {
        2 | 3 | 6 | 7 | 9 | 13 => Some("maj"),
        4 | 5 | 11 => Some("p"),
        _ => None,
    }
}

/// 单个度数修饰输入（数字度数或带升降字符串如 `"#5"`, `"b9"`, `"2#"`）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ChordDegreeInput<'a> {
    Num(u8),
    Str(&'a str),
}

impl<'a> From<u8> for ChordDegreeInput<'a> {
    fn from(deg: u8) -> Self {
        ChordDegreeInput::Num(deg)
    }
}

impl<'a> From<&'a str> for ChordDegreeInput<'a> {
    fn from(s: &'a str) -> Self {
        ChordDegreeInput::Str(s)
    }
}

/// 支持 `.set(...)` 接收单个输入或切片/数组多修饰（顺序无关）。
pub trait IntoChordDegreeInputs<'a> {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>>;
}

impl<'a> IntoChordDegreeInputs<'a> for &'a str {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        vec![ChordDegreeInput::Str(self)]
    }
}

impl<'a> IntoChordDegreeInputs<'a> for &'a String {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        vec![ChordDegreeInput::Str(self.as_str())]
    }
}

impl<'a> IntoChordDegreeInputs<'a> for u8 {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        vec![ChordDegreeInput::Num(self)]
    }
}

impl<'a> IntoChordDegreeInputs<'a> for ChordDegreeInput<'a> {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        vec![self]
    }
}

impl<'a, const N: usize> IntoChordDegreeInputs<'a> for [&'a str; N] {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        self.into_iter().map(ChordDegreeInput::Str).collect()
    }
}

impl<'a> IntoChordDegreeInputs<'a> for &'a [&'a str] {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        self.iter().copied().map(ChordDegreeInput::Str).collect()
    }
}

impl<'a, const N: usize> IntoChordDegreeInputs<'a> for [u8; N] {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        self.into_iter().map(ChordDegreeInput::Num).collect()
    }
}

impl<'a> IntoChordDegreeInputs<'a> for &'a [u8] {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        self.iter().copied().map(ChordDegreeInput::Num).collect()
    }
}

impl<'a, const N: usize> IntoChordDegreeInputs<'a> for [ChordDegreeInput<'a>; N] {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        self.into_iter().collect()
    }
}

impl<'a> IntoChordDegreeInputs<'a> for &'a [ChordDegreeInput<'a>] {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        self.to_vec()
    }
}

impl<'a> IntoChordDegreeInputs<'a> for Vec<ChordDegreeInput<'a>> {
    fn into_chord_degree_inputs(self) -> Vec<ChordDegreeInput<'a>> {
        self
    }
}

/// 支持 `.set_omit(...)` / `.unset(...)` 接收单个度数或切片/数组多度数。
pub trait IntoChordDegrees {
    fn into_chord_degrees(self) -> Vec<u8>;
}

impl IntoChordDegrees for u8 {
    fn into_chord_degrees(self) -> Vec<u8> {
        vec![self]
    }
}

impl<const N: usize> IntoChordDegrees for [u8; N] {
    fn into_chord_degrees(self) -> Vec<u8> {
        self.into_iter().collect()
    }
}

impl IntoChordDegrees for &[u8] {
    fn into_chord_degrees(self) -> Vec<u8> {
        self.to_vec()
    }
}

impl IntoChordDegrees for Vec<u8> {
    fn into_chord_degrees(self) -> Vec<u8> {
        self
    }
}

/// 解析单个度数修饰输入（镜像 TS `parseChordDegreeInput`）。
pub fn parse_chord_degree_input(
    input: &ChordDegreeInput<'_>,
) -> Result<(u8, &'static str), Music12Error> {
    match *input {
        ChordDegreeInput::Num(deg) => {
            let std = default_chord_degree_interval(deg).ok_or_else(|| {
                Music12Error::Chord(ChordError(format!("Invalid chord degree: {}", deg)))
            })?;
            Ok((deg, std))
        }
        ChordDegreeInput::Str(raw) => {
            let normalized = raw
                .trim()
                .replace('♯', "#")
                .replace('♭', "b")
                .to_ascii_uppercase()
                .replace('B', "b");
            let bytes = normalized.as_bytes();
            let mut pos = 0;
            let len = bytes.len();
            let mut prefix = None;
            if pos < len && (bytes[pos] == b'#' || bytes[pos] == b'b') {
                prefix = Some(bytes[pos]);
                pos += 1;
            }
            let digits_start = pos;
            while pos < len && bytes[pos].is_ascii_digit() {
                pos += 1;
            }
            if pos == digits_start {
                return Err(Music12Error::Chord(ChordError(format!(
                    "Invalid degree input: {:?}",
                    raw
                ))));
            }
            let digits_end = pos;
            let mut suffix = None;
            if pos < len && (bytes[pos] == b'#' || bytes[pos] == b'b') {
                suffix = Some(bytes[pos]);
                pos += 1;
            }
            if pos != len {
                return Err(Music12Error::Chord(ChordError(format!(
                    "Invalid degree input: {:?}",
                    raw
                ))));
            }
            if prefix.is_some() && suffix.is_some() {
                return Err(Music12Error::Chord(ChordError(format!(
                    "Invalid degree input with dual accidentals: {:?}",
                    raw
                ))));
            }
            let deg: u8 = normalized[digits_start..digits_end].parse().map_err(|_| {
                Music12Error::Chord(ChordError(format!("Invalid degree input: {:?}", raw)))
            })?;
            let std = default_chord_degree_interval(deg).ok_or_else(|| {
                Music12Error::Chord(ChordError(format!("Invalid degree: {}", deg)))
            })?;
            let has_sharp = prefix == Some(b'#') || suffix == Some(b'#');
            let has_flat = prefix == Some(b'b') || suffix == Some(b'b');
            let itype = if has_sharp {
                "aug"
            } else if has_flat {
                if std == "maj" { "min" } else { "dim" }
            } else {
                std
            };
            Ok((deg, itype))
        }
    }
}

/// 动态拼装表外组合的乐谱后缀（镜像 TS `cls_getScoreSymbol.ts`）。
pub(crate) fn dynamic_score_symbol(base_symbol: &str, decorations: &TransformPanel) -> String {
    let mut adds: Vec<String> = Vec::new();
    let mut omits: Vec<String> = Vec::new();
    let mut sharps: Vec<String> = Vec::new();
    let mut flats: Vec<String> = Vec::new();
    let mut has_decoration = false;

    for &degree in &CHORD_DEGREES {
        let Some(value) = decorations.get(&degree) else {
            continue;
        };
        if value.is_empty() {
            continue;
        }
        has_decoration = true;
        if value == "omit" {
            omits.push(degree.to_string());
            continue;
        }
        let std = default_chord_degree_interval(degree).unwrap_or("");
        if value == std {
            adds.push(degree.to_string());
        } else if value == "aug" {
            sharps.push(format!("#{}", degree));
        } else if value == "aug+" {
            sharps.push(format!("##{}", degree));
        } else if (std == "maj" && value == "min") || (std == "p" && value == "dim") {
            flats.push(format!("b{}", degree));
        } else if (std == "maj" && value == "dim") || (std == "p" && value == "dim-") {
            flats.push(format!("bb{}", degree));
        } else {
            adds.push(degree.to_string());
        }
    }

    if !has_decoration {
        return base_symbol.to_string();
    }

    let mut groups: Vec<String> = Vec::new();
    if !adds.is_empty() {
        groups.push(format!("add{}", adds.join(",")));
    }
    if !sharps.is_empty() {
        groups.push(sharps.join(","));
    }
    if !flats.is_empty() {
        groups.push(flats.join(","));
    }
    if !omits.is_empty() {
        groups.push(format!("omit{}", omits.join(",")));
    }

    if groups.is_empty() {
        base_symbol.to_string()
    } else {
        format!("{}({})", base_symbol, groups.join(";"))
    }
}

/// 第二层和弦实例（18 原子骨架 + 规范装饰面板）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct Chord {
    /// 根音的钢琴键 ID (0-11)
    pub root_piano_key_id: u8,
    skeleton_id: SkeletonId,
    decorations: TransformPanel,
}

impl Chord {
    /// 构造和弦（spec/04 §2）：严格只接收 18 个原子功能骨架 `SkeletonId`。
    pub fn new(root_piano_key_id: u8, skeleton: SkeletonId) -> Result<Chord, Music12Error> {
        if root_piano_key_id > 11 {
            return Err(Music12Error::InvalidInput(
                "rootPianoKeyId must be between 0 and 11".to_string(),
            ));
        }
        Ok(Chord {
            root_piano_key_id,
            skeleton_id: skeleton,
            decorations: TransformPanel::new(),
        })
    }

    /// 按字符串骨架 ID 构造和弦（仅接受 18 原子骨架 ID，拒绝 97 预置词表中的非骨架 ID）。
    pub fn from_skeleton_str(
        root_piano_key_id: u8,
        skeleton_id: &str,
    ) -> Result<Chord, Music12Error> {
        if root_piano_key_id > 11 {
            return Err(Music12Error::InvalidInput(
                "rootPianoKeyId must be between 0 and 11".to_string(),
            ));
        }
        let skeleton = SkeletonId::parse(skeleton_id).ok_or_else(|| {
            Music12Error::Chord(ChordError(format!(
                "Invalid skeletonId {:?}: must be one of the 18 atomic chord skeletons.",
                skeleton_id
            )))
        })?;
        Ok(Chord {
            root_piano_key_id,
            skeleton_id: skeleton,
            decorations: TransformPanel::new(),
        })
    }

    /// 包内构造器：由规范骨架 + 装饰面板还原 `Chord`。
    pub(crate) fn from_skeleton_and_decorations(
        root_piano_key_id: u8,
        skeleton_id: SkeletonId,
        decorations: TransformPanel,
    ) -> Result<Chord, Music12Error> {
        if root_piano_key_id > 11 {
            return Err(Music12Error::InvalidInput(
                "rootPianoKeyId must be between 0 and 11".to_string(),
            ));
        }
        Ok(Chord {
            root_piano_key_id,
            skeleton_id,
            decorations,
        })
    }

    /// 包内私有解包器：将内部 97 词典条目拆包为标准 18 骨架 `Chord`（不向新建入口暴露 97 预置 ID）。
    pub(crate) fn unpack_formula(
        root_piano_key_id: u8,
        formula_id: &str,
    ) -> Result<Chord, Music12Error> {
        if root_piano_key_id > 11 {
            return Err(Music12Error::InvalidInput(
                "rootPianoKeyId must be between 0 and 11".to_string(),
            ));
        }
        let meta = CHORD_FORMULAS
            .iter()
            .find(|f| f.id == formula_id)
            .ok_or_else(|| {
                Music12Error::Chord(ChordError(format!(
                    "Chord formula metadata not found: {:?}",
                    formula_id
                )))
            })?;
        let skel = SkeletonId::parse(meta.skeleton_id).ok_or_else(|| {
            Music12Error::Chord(ChordError(format!(
                "Invalid skeletonId {:?} in chord formula metadata.",
                meta.skeleton_id
            )))
        })?;
        let mut decorations = TransformPanel::new();
        for &(deg, val) in meta.decorations {
            decorations.insert(deg, val.to_string());
        }
        Ok(Chord {
            root_piano_key_id,
            skeleton_id: skel,
            decorations,
        })
    }

    /// 从已解析的 `ParsedChordSymbol` 还原 `Chord`（`power` / `no_chord` / `unknown` 返回 `None`）。
    pub fn from_parsed(parsed: &ParsedChordSymbol) -> Option<Chord> {
        parsed_chord_to_chord(parsed).ok().flatten()
    }

    /// 直接由乐谱和弦符号构造 `Chord`（委托四阶段 `parse_chord_symbol`）。
    pub fn from_symbol(symbol: &str) -> Result<Chord, Music12Error> {
        let parsed = parse_chord_symbol(symbol)?;
        match parsed_chord_to_chord(&parsed)? {
            Some(chord) => Ok(chord),
            None => Err(Music12Error::Chord(ChordError(format!(
                "Cannot construct tertian Chord from symbol {:?} (kind={}).",
                symbol,
                parsed.kind.as_str()
            )))),
        }
    }

    fn apply_effective_panel(
        &mut self,
        next_panel: &BTreeMap<u8, String>,
        fallback_skeleton: SkeletonId,
    ) {
        let decomp = decompose_interval_panel(next_panel, fallback_skeleton);
        self.skeleton_id = decomp.skeleton_id;
        self.decorations = decomp.decorations;
    }

    // ==================== 骨架与词典认亲属性 ====================

    pub fn root_piano_key_id(&self) -> u8 {
        self.root_piano_key_id
    }

    pub fn skeleton_id(&self) -> SkeletonId {
        self.skeleton_id
    }

    pub fn triad_skeleton_id(&self) -> TriadSkeletonId {
        self.skeleton_id.triad_skeleton_id()
    }

    pub fn is_skeleton(&self) -> bool {
        !self.has_decorations()
    }

    pub fn has_decorations(&self) -> bool {
        self.decorations.values().any(|v| !v.is_empty())
    }

    pub fn is_transformed(&self) -> bool {
        self.has_decorations()
    }

    pub fn decorations(&self) -> &TransformPanel {
        &self.decorations
    }

    pub fn transform_panel(&self) -> &TransformPanel {
        &self.decorations
    }

    /// O(1) 逆查内部 97 词典命中 ID（表外自创组合返回 `None`）。
    pub fn matched_formula_id(&self) -> Option<&'static str> {
        match_chord_formula_by_skeleton(self.skeleton_id, &self.decorations).map(|m| m.id)
    }

    /// 当前骨架的基础记谱符号（不受 `decorations` 影响）。
    pub fn base_symbol(&self) -> &'static str {
        self.skeleton_id
            .formula_meta()
            .map(|m| m.score_display)
            .unwrap_or("")
    }

    /// 当前骨架的基础音程列表（不受 `decorations` 影响）。
    pub fn base_interval_list(&self) -> Vec<&'static IntervalRef> {
        self.skeleton_id
            .formula_meta()
            .map(|m| m.interval_list.iter().filter_map(|r| r.as_ref()).collect())
            .unwrap_or_default()
    }

    /// 和弦中文名（命中内部 97 词典时取传统名，表外组合自动合成）。
    pub fn cn_name(&self) -> String {
        if let Some(hit) = match_chord_formula_by_skeleton(self.skeleton_id, &self.decorations) {
            return hit.cn_name.to_string();
        }
        let skel_cn = self
            .skeleton_id
            .formula_meta()
            .map(|m| m.cn_name)
            .unwrap_or("");
        let dyn_suffix = dynamic_score_symbol("", &self.decorations);
        format!("{}{}", skel_cn, dyn_suffix)
    }

    /// 最终记谱后缀（不含根音）：命中 97 词典直出紧凑 `score_display`，表外组合动态拼括号。
    pub fn score_symbol(&self) -> String {
        if let Some(hit) = match_chord_formula_by_skeleton(self.skeleton_id, &self.decorations) {
            return hit.score_display.to_string();
        }
        dynamic_score_symbol(self.base_symbol(), &self.decorations)
    }

    // ==================== 装饰、高叠延伸与剥离方法 ====================

    /// 变长/单点度数写入或变音（顺序无关；单次调用内同度冲突返回 `Err`）。
    pub fn set<'a>(
        &mut self,
        inputs: impl IntoChordDegreeInputs<'a>,
    ) -> Result<&mut Self, Music12Error> {
        let list = inputs.into_chord_degree_inputs();
        if list.is_empty() {
            return Err(Music12Error::Chord(ChordError(
                "set() requires at least one degree input.".to_string(),
            )));
        }
        let mut seen: BTreeMap<u8, &'static str> = BTreeMap::new();
        for raw in &list {
            let (degree, itype) = parse_chord_degree_input(raw)?;
            if let Some(&prev) = seen.get(&degree)
                && prev != itype
            {
                return Err(Music12Error::Chord(ChordError(format!(
                    "Conflicting alterations on degree {} in a single set() call.",
                    degree
                ))));
            }
            seen.insert(degree, itype);
        }

        let mut next_panel = self.interval_panel();
        for (deg, itv) in seen {
            next_panel.insert(deg, itv.to_string());
        }
        self.apply_effective_panel(&next_panel, self.skeleton_id);
        Ok(self)
    }

    /// 三度高叠 9 / 11 / 13 套餐（仅限 6/7 度四音骨架，纯三音/挂留骨架调用返回 `Err`）。
    pub fn ext(&mut self, extension: u8) -> Result<&mut Self, Music12Error> {
        if !matches!(extension, 9 | 11 | 13) {
            return Err(Music12Error::Chord(ChordError(format!(
                "ext() only accepts 9, 11, or 13 (got {}).",
                extension
            ))));
        }
        if self.skeleton_id.is_triad() {
            return Err(Music12Error::Chord(ChordError(format!(
                "ext({}) requires a 6th or 7th skeleton (got {:?}); use set() for triad add-chords.",
                extension,
                self.skeleton_id.as_str()
            ))));
        }

        let is_sus2 = matches!(
            self.skeleton_id,
            SkeletonId::Dom7Sus2 | SkeletonId::Maj7Sus2
        );
        let is_sus4 = matches!(
            self.skeleton_id,
            SkeletonId::Dom7Sus4 | SkeletonId::Maj7Sus4
        );

        let mut next_panel = self.interval_panel();
        if extension >= 9 && !is_sus2 && !next_panel.contains_key(&9) {
            next_panel.insert(9, "maj".to_string());
        }
        if extension >= 11 && !is_sus2 && !is_sus4 && !next_panel.contains_key(&11) {
            next_panel.insert(11, "p".to_string());
        }
        if extension == 13 && !next_panel.contains_key(&13) {
            next_panel.insert(13, "maj".to_string());
        }

        self.apply_effective_panel(&next_panel, self.skeleton_id);
        Ok(self)
    }

    /// 将 3 度替换为挂留 2 度或 4 度并重归约骨架。
    pub fn set_sus(&mut self, sus_num: u8) -> Result<&mut Self, Music12Error> {
        if !matches!(sus_num, 2 | 4) {
            return Err(Music12Error::Chord(ChordError(format!(
                "setSus() only accepts 2 or 4 (got {}).",
                sus_num
            ))));
        }
        let base_map = self.skeleton_id.degree_map();
        let has_base_4 = base_map.iter().any(|&(d, _)| d == 4);
        let has_base_2 = base_map.iter().any(|&(d, _)| d == 2);

        let mut next_panel = self.interval_panel();
        next_panel.remove(&3);
        if sus_num == 2 {
            if has_base_4 {
                next_panel.remove(&4);
            }
            next_panel.insert(2, "maj".to_string());
            self.apply_effective_panel(&next_panel, SkeletonId::Sus2);
        } else {
            if has_base_2 {
                next_panel.remove(&2);
            }
            next_panel.insert(4, "p".to_string());
            self.apply_effective_panel(&next_panel, SkeletonId::Sus4);
        }
        Ok(self)
    }

    /// 省略一个或多个度数（根音不可省略，非法度数返回 `Err`）。
    pub fn set_omit(&mut self, degrees: impl IntoChordDegrees) -> Result<&mut Self, Music12Error> {
        let list = degrees.into_chord_degrees();
        if list.is_empty() {
            return Err(Music12Error::Chord(ChordError(
                "setOmit() requires at least one degree.".to_string(),
            )));
        }
        let mut next_panel = self.interval_panel();
        for d in list {
            if !CHORD_DEGREES.contains(&d) {
                return Err(Music12Error::Chord(ChordError(format!(
                    "Cannot omit unsupported degree: {}.",
                    d
                ))));
            }
            next_panel.remove(&d);
        }
        self.apply_effective_panel(&next_panel, self.skeleton_id);
        Ok(self)
    }

    /// 卸载指定度数的装饰或取消该度数的 `omit`，恢复当前骨架默认状态。
    pub fn unset(&mut self, degrees: impl IntoChordDegrees) -> Result<&mut Self, Music12Error> {
        let list = degrees.into_chord_degrees();
        if list.is_empty() {
            return Err(Music12Error::Chord(ChordError(
                "unset() requires at least one degree.".to_string(),
            )));
        }
        let base_map = self.skeleton_id.degree_map();
        let mut next_panel = self.interval_panel();
        for d in list {
            if !CHORD_DEGREES.contains(&d) {
                return Err(Music12Error::Chord(ChordError(format!(
                    "Cannot unset unsupported degree: {}.",
                    d
                ))));
            }
            if let Some(&(_, base_itv)) = base_map.iter().find(|&&(bd, _)| bd == d) {
                next_panel.insert(d, base_itv.to_string());
            } else {
                next_panel.remove(&d);
            }
        }
        self.apply_effective_panel(&next_panel, self.skeleton_id);
        Ok(self)
    }

    /// 原地清空全部装饰面板，回到纯骨架状态。
    pub fn clear_decorations(&mut self) -> &mut Self {
        self.decorations.clear();
        self
    }

    /// 兼容别名：等价于 `clear_decorations`。
    pub fn clear_transform(&mut self) -> &mut Self {
        self.clear_decorations()
    }

    /// 第一阶剥离（四音/功能骨架层，18 个）：不修改原实例，返回纯骨架新实例。
    pub fn to_skeleton(&self) -> Chord {
        Chord {
            root_piano_key_id: self.root_piano_key_id,
            skeleton_id: self.skeleton_id,
            decorations: TransformPanel::new(),
        }
    }

    /// 第二阶剥离（三音/挂留根基层，6 个）：不修改原实例，返回根基三音新实例。
    pub fn to_triad_skeleton(&self) -> Chord {
        Chord {
            root_piano_key_id: self.root_piano_key_id,
            skeleton_id: self.triad_skeleton_id().to_skeleton_id(),
            decorations: TransformPanel::new(),
        }
    }

    // ==================== 第二层：客观琴键与音程面板 ====================

    /// 应用 `decorations` 后的最终度数→音程面板。
    pub fn interval_panel(&self) -> BTreeMap<u8, String> {
        let mut panel: BTreeMap<u8, String> = self
            .skeleton_id
            .degree_map()
            .iter()
            .map(|&(deg, itv)| (deg, itv.to_string()))
            .collect();
        for (&deg, val) in &self.decorations {
            if val == "omit" || val.is_empty() {
                panel.remove(&deg);
            } else {
                panel.insert(deg, val.clone());
            }
        }
        panel
    }

    /// 应用装饰后的音程列表（按度数升序 2..=13）。
    pub fn interval_list(&self) -> Vec<IntervalEntry> {
        let panel = self.interval_panel();
        let mut out = Vec::new();
        for &deg in &CHORD_DEGREES {
            if let Some(itv) = panel.get(&deg)
                && !itv.is_empty()
            {
                out.push(IntervalEntry {
                    itype: itv.clone(),
                    degree: deg,
                });
            }
        }
        out
    }

    /// 钢琴键 ID 列表（根音开头，按度数顺序，已去重保序）。
    pub fn piano_key_ids(&self) -> Vec<u8> {
        let mut ids = vec![self.root_piano_key_id];
        let panel = self.interval_panel();
        for &deg in &CHORD_DEGREES {
            if let Some(itv_str) = panel.get(&deg)
                && let Some(itype) = IntervalType::parse(itv_str)
                && let Ok(interval) = Interval::new(itype, deg as i32)
            {
                let pk = (((self.root_piano_key_id as i32 + interval.semitone_gap) % 12) + 12) % 12;
                let pk_u8 = pk as u8;
                if !ids.contains(&pk_u8) {
                    ids.push(pk_u8);
                }
            }
        }
        ids
    }

    /// 钢琴键 ID 列表（音高类升序）。
    pub fn piano_key_ids_sorted(&self) -> Vec<u8> {
        let mut ids = self.piano_key_ids();
        ids.sort_unstable();
        ids
    }

    /// 唯一钢琴键数量。
    pub fn notes_num(&self) -> usize {
        self.piano_key_ids().len()
    }

    /// 12-bit 键位掩码。
    pub fn key_mask(&self) -> u16 {
        let ids_i32: Vec<i32> = self.piano_key_ids().into_iter().map(i32::from).collect();
        keymask::key_mask_from_ids(&ids_i32)
    }

    /// 有效度数（含根音 1 及 2..=13）→ 琴键 0–11。
    pub fn degree_to_piano_key_id(&self) -> BTreeMap<u8, u8> {
        let mut map = BTreeMap::new();
        map.insert(1, self.root_piano_key_id);
        let panel = self.interval_panel();
        for &deg in &CHORD_DEGREES {
            if let Some(itv_str) = panel.get(&deg)
                && let Some(itype) = IntervalType::parse(itv_str)
                && let Ok(interval) = Interval::new(itype, deg as i32)
            {
                let pk = (((self.root_piano_key_id as i32 + interval.semitone_gap) % 12) + 12) % 12;
                map.insert(deg, pk as u8);
            }
        }
        map
    }

    /// 以当前 `root_piano_key_id` 为最低音向上单调递增合成 MIDI 后调用 `find_chord`。
    pub fn find(
        &self,
        config: &crate::find::FindConfig,
    ) -> Result<Vec<crate::find::FindResult>, Music12Error> {
        let root = self.root_piano_key_id as i32;
        let midi_list: Vec<i32> = self
            .piano_key_ids()
            .into_iter()
            .map(|pk| root + 48 + ((pk as i32 - root + 12) % 12))
            .collect();
        crate::find::find_chord(&midi_list, config)
    }

    // ==================== 第三层：五线谱音名拼写（ChordSpelling） ====================

    /// 枚举当前 `root_piano_key_id` 下 17 个标准 `is_normal` 候选根音拼写，
    /// 剔除 `|alter| >= 3` 方案并按最简谱面序排列。
    pub fn get_spellings(&self) -> Vec<ChordSpelling> {
        let intervals = self.interval_list();
        compute_chord_spellings(self.root_piano_key_id, &intervals)
    }

    /// 返回最简首选五线谱和弦拼写（平手时按 `prefer` 决胜，默认 `"flat"`）。
    pub fn get_preferred_spelling(&self, prefer: Option<&str>) -> ChordSpelling {
        let spellings = self.get_spellings();
        let pref = prefer.unwrap_or("flat");
        select_preferred_chord_spelling(self.root_piano_key_id, spellings, pref)
    }

    /// 按指定根音音名 `(step, alter?)` 获取第三层和弦拼写（接受全部 35 个 `|root_alter| <= 2` 根音）；
    /// 键位不符或触发 `|alter| >= 3` 时返回 `Err(Music12Error::Chord(...))` 并附同键合法等音建议。
    pub fn get_spelling(
        &self,
        step: &str,
        alter: Option<i8>,
    ) -> Result<ChordSpelling, Music12Error> {
        let intervals = self.interval_list();
        let spellings = compute_chord_spellings(self.root_piano_key_id, &intervals);
        compute_chord_spelling_for_root(self.root_piano_key_id, &intervals, &spellings, step, alter)
    }
}

// ==================== 第三层 ChordSpelling 实现（spec/04 §4.2） ====================

/// 第三层和弦单度数五线谱音名。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ChordDegreeNote {
    pub degree: u8,
    pub step: String,
    pub alter: i8,
    /// 相对根音逻辑八度的跨 C 界八度偏移（纯整数七进制进位 0 / 1 / 2）。
    pub octave_offset: i8,
    pub piano_key_id: u8,
}

/// 第三层和弦完整五线谱拼写与变音统计。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ChordSpelling {
    pub root_step: String,
    pub root_alter: i8,
    pub notes: Vec<ChordDegreeNote>,
    pub degree_notes: BTreeMap<u8, ChordDegreeNote>,
    pub natural_notes_num: usize,
    pub altered_notes_num: usize,
    pub single_altered_num: usize,
    pub double_altered_num: usize,
    pub alter_sum: i32,
    pub abs_alter_sum: i32,
    pub is_theoretical: bool,
    pub enharmonic_root: Option<(String, i8)>,
}

const LETTERS: [&str; 7] = ["C", "D", "E", "F", "G", "A", "B"];

fn semi_of_step(step: &str) -> Option<i32> {
    match step {
        "C" => Some(0),
        "D" => Some(2),
        "E" => Some(4),
        "F" => Some(5),
        "G" => Some(7),
        "A" => Some(9),
        "B" => Some(11),
        _ => None,
    }
}

fn letter_index(step: &str) -> usize {
    LETTERS.iter().position(|&l| l == step).unwrap_or(0)
}

/// 17 个标准 `is_normal == true` 根音（白键唯一自然根音，黑键一升一降）。
fn normal_chord_roots(pk: u8) -> &'static [(&'static str, i8)] {
    match pk {
        0 => &[("C", 0)],
        1 => &[("C", 1), ("D", -1)],
        2 => &[("D", 0)],
        3 => &[("D", 1), ("E", -1)],
        4 => &[("E", 0)],
        5 => &[("F", 0)],
        6 => &[("F", 1), ("G", -1)],
        7 => &[("G", 0)],
        8 => &[("G", 1), ("A", -1)],
        9 => &[("A", 0)],
        10 => &[("A", 1), ("B", -1)],
        11 => &[("B", 0)],
        _ => &[],
    }
}

fn format_step_alter_text(step: &str, alter: i8) -> String {
    if alter == 0 {
        step.to_string()
    } else if alter > 0 {
        format!("{}{}", step, "♯".repeat(alter as usize))
    } else {
        format!("{}{}", step, "♭".repeat(alter.unsigned_abs() as usize))
    }
}

fn derive_chord_spelling_core(
    root_piano_key_id: u8,
    interval_list: &[IntervalEntry],
    root_step: &str,
    root_alter: i8,
) -> Option<ChordSpelling> {
    let root_step_idx = LETTERS.iter().position(|&l| l == root_step)?;
    let root_raw = semi_of_step(root_step)? + root_alter as i32;

    let root_note = ChordDegreeNote {
        degree: 1,
        step: root_step.to_string(),
        alter: root_alter,
        octave_offset: 0,
        piano_key_id: root_piano_key_id,
    };

    let mut notes = vec![root_note.clone()];
    let mut degree_notes = BTreeMap::new();
    degree_notes.insert(1, root_note);

    let mut natural_notes_num = 0usize;
    let mut altered_notes_num = 0usize;
    let mut single_altered_num = 0usize;
    let mut double_altered_num = 0usize;
    let mut alter_sum = 0i32;
    let mut abs_alter_sum = 0i32;

    let mut record_alter = |a: i8| {
        if a == 0 {
            natural_notes_num += 1;
        } else {
            altered_notes_num += 1;
            let abs_a = a.abs();
            if abs_a == 1 {
                single_altered_num += 1;
            } else if abs_a == 2 {
                double_altered_num += 1;
            }
            alter_sum += a as i32;
            abs_alter_sum += abs_a as i32;
        }
    };

    record_alter(root_alter);

    for entry in interval_list {
        let itype = IntervalType::parse(&entry.itype)?;
        let semitone_gap = Interval::new(itype, entry.degree as i32).ok()?.semitone_gap;
        let step_sum = root_step_idx + (entry.degree as usize) - 1;
        let step = LETTERS[step_sum % 7];
        let octave_offset = (step_sum / 7) as i8;
        let target_raw = root_raw + semitone_gap;
        let raw_alter = target_raw - (octave_offset as i32) * 12 - semi_of_step(step)?;
        if raw_alter.abs() >= 3 {
            return None;
        }
        let alter = raw_alter as i8;
        let piano_key_id = (((target_raw % 12) + 12) % 12) as u8;
        let deg_note = ChordDegreeNote {
            degree: entry.degree,
            step: step.to_string(),
            alter,
            octave_offset,
            piano_key_id,
        };
        notes.push(deg_note.clone());
        degree_notes.insert(entry.degree, deg_note);
        record_alter(alter);
    }

    let is_theoretical = double_altered_num > 0 || natural_notes_num == 0;

    Some(ChordSpelling {
        root_step: root_step.to_string(),
        root_alter,
        notes,
        degree_notes,
        natural_notes_num,
        altered_notes_num,
        single_altered_num,
        double_altered_num,
        alter_sum,
        abs_alter_sum,
        is_theoretical,
        enharmonic_root: None,
    })
}

fn compare_chord_spellings(a: &ChordSpelling, b: &ChordSpelling) -> Ordering {
    a.double_altered_num
        .cmp(&b.double_altered_num)
        .then_with(|| a.abs_alter_sum.cmp(&b.abs_alter_sum))
        .then_with(|| a.altered_notes_num.cmp(&b.altered_notes_num))
        .then_with(|| {
            let a_flat = if a.alter_sum < 0 { 0u8 } else { 1u8 };
            let b_flat = if b.alter_sum < 0 { 0u8 } else { 1u8 };
            a_flat.cmp(&b_flat)
        })
        .then_with(|| letter_index(&a.root_step).cmp(&letter_index(&b.root_step)))
}

fn compute_chord_spellings(
    root_piano_key_id: u8,
    interval_list: &[IntervalEntry],
) -> Vec<ChordSpelling> {
    let mut valid: Vec<ChordSpelling> = Vec::new();
    for &(step, alter) in normal_chord_roots(root_piano_key_id) {
        if let Some(sp) = derive_chord_spelling_core(root_piano_key_id, interval_list, step, alter)
        {
            valid.push(sp);
        }
    }
    valid.sort_by(compare_chord_spellings);

    if let Some(preferred) = valid.first().cloned() {
        for sp in &mut valid {
            if sp.is_theoretical
                && (preferred.root_step != sp.root_step || preferred.root_alter != sp.root_alter)
                && (!preferred.is_theoretical
                    || compare_chord_spellings(&preferred, sp) == Ordering::Less)
            {
                sp.enharmonic_root = Some((preferred.root_step.clone(), preferred.root_alter));
            }
        }
    }

    valid
}

fn select_preferred_chord_spelling(
    root_piano_key_id: u8,
    spellings: Vec<ChordSpelling>,
    prefer: &str,
) -> ChordSpelling {
    if let Some(top) = spellings.first() {
        if prefer == "sharp"
            && let Some(sharp_tie) = spellings.iter().find(|s| {
                s.double_altered_num == top.double_altered_num
                    && s.abs_alter_sum == top.abs_alter_sum
                    && s.altered_notes_num == top.altered_notes_num
                    && s.alter_sum > 0
            })
        {
            return sharp_tie.clone();
        }
        return top.clone();
    }

    // 数学上不可达兜底（零 panic / 零 unwrap）
    let (step, alter) = normal_chord_roots(root_piano_key_id)
        .first()
        .copied()
        .unwrap_or(("C", 0));
    let root_note = ChordDegreeNote {
        degree: 1,
        step: step.to_string(),
        alter,
        octave_offset: 0,
        piano_key_id: root_piano_key_id,
    };
    let mut degree_notes = BTreeMap::new();
    degree_notes.insert(1, root_note.clone());
    ChordSpelling {
        root_step: step.to_string(),
        root_alter: alter,
        notes: vec![root_note],
        degree_notes,
        natural_notes_num: usize::from(alter == 0),
        altered_notes_num: usize::from(alter != 0),
        single_altered_num: usize::from(alter.abs() == 1),
        double_altered_num: usize::from(alter.abs() == 2),
        alter_sum: alter as i32,
        abs_alter_sum: alter.abs() as i32,
        is_theoretical: alter != 0,
        enharmonic_root: None,
    }
}

fn compute_chord_spelling_for_root(
    root_piano_key_id: u8,
    interval_list: &[IntervalEntry],
    spellings: &[ChordSpelling],
    step: &str,
    alter: Option<i8>,
) -> Result<ChordSpelling, Music12Error> {
    let step_base = semi_of_step(step).ok_or_else(|| {
        Music12Error::Chord(ChordError(format!("Invalid note step: {:?}.", step)))
    })?;

    let preferred = spellings.first();
    let suggest_text = preferred
        .map(|p| format_step_alter_text(&p.root_step, p.root_alter))
        .unwrap_or_default();
    let suggest_suffix = if suggest_text.is_empty() {
        ".".to_string()
    } else {
        format!("; try enharmonic root {}.", suggest_text)
    };

    let wanted_alter: i32 = match alter {
        Some(a) => a as i32,
        None => {
            let diff = (((root_piano_key_id as i32 - step_base) % 12) + 12) % 12;
            if diff > 6 { diff - 12 } else { diff }
        }
    };

    if wanted_alter.abs() > 2 {
        return Err(Music12Error::Chord(ChordError(format!(
            "Root spelling {} exceeds |alter| <= 2 for pianoKeyId={}{}",
            format_step_alter_text(step, wanted_alter.clamp(-127, 127) as i8),
            root_piano_key_id,
            suggest_suffix
        ))));
    }
    let wanted_alter_i8 = wanted_alter as i8;

    let derived_key_id = (((step_base + wanted_alter) % 12) + 12) % 12;
    if derived_key_id != root_piano_key_id as i32 {
        return Err(Music12Error::Chord(ChordError(format!(
            "Root spelling {} (pianoKeyId={}) does not match chord rootPianoKeyId={}{}",
            format_step_alter_text(step, wanted_alter_i8),
            derived_key_id,
            root_piano_key_id,
            suggest_suffix
        ))));
    }

    if let Some(cached) = spellings
        .iter()
        .find(|s| s.root_step == step && s.root_alter == wanted_alter_i8)
    {
        return Ok(cached.clone());
    }

    let mut derived = derive_chord_spelling_core(
        root_piano_key_id,
        interval_list,
        step,
        wanted_alter_i8,
    )
    .ok_or_else(|| {
        Music12Error::Chord(ChordError(format!(
            "Chord spelling with root {} does not exist in Layer 3 (requires |alter| >= 3){}",
            format_step_alter_text(step, wanted_alter_i8),
            suggest_suffix
        )))
    })?;

    if derived.is_theoretical
        && let Some(pref) = preferred
        && (pref.root_step != derived.root_step || pref.root_alter != derived.root_alter)
        && (!pref.is_theoretical || compare_chord_spellings(pref, &derived) == Ordering::Less)
    {
        derived.enharmonic_root = Some((pref.root_step.clone(), pref.root_alter));
    }

    Ok(derived)
}

/// 将第三层 `ChordSpelling` 按指定根音八度实例化为精确八度 `Vec<Note>`（spec/04 §4.2）。
pub fn spelling_to_notes(
    spelling: &ChordSpelling,
    root_octave: i8,
) -> Result<Vec<Note>, Music12Error> {
    let mut out = Vec::with_capacity(spelling.notes.len());
    for n in &spelling.notes {
        let octave = (root_octave as i32) + (n.octave_offset as i32);
        out.push(Note::new(&n.step, n.alter, octave)?);
    }
    Ok(out)
}

// ==================== 变换推导（镜像 getChordTransformByLocationList.ts） ====================

/// 原始和弦信息：根音 + 音符面板（度数 → 钢琴键 ID；缺度不进 map）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct OriginChordInfo {
    pub root_note_piano_key_id: i32,
    pub notes_panel: HashMap<i32, i32>,
}

/// 变换结果六桶（全部返回，空桶为空 vec，与 TS 恒返回六键对齐）。
#[derive(Debug, Clone, Default, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct TransformResult {
    pub omit: Vec<i32>,
    pub min: Vec<i32>,
    pub maj: Vec<i32>,
    pub p: Vec<i32>,
    pub dim: Vec<i32>,
    pub aug: Vec<i32>,
}

fn semitone_to_bucket(gap: i32) -> Option<&'static str> {
    Some(match gap {
        1 | 3 | 8 | 10 => "min",
        2 | 4 | 9 | 11 => "maj",
        5 | 7 => "p",
        6 => "aug",
        _ => return None,
    })
}

fn semitone_to_degree(gap: i32) -> Option<i32> {
    Some(match gap {
        1 | 2 => 2,
        3 | 4 => 3,
        5 | 6 => 4,
        7 => 5,
        8 | 9 => 6,
        10 | 11 => 7,
        _ => return None,
    })
}

/// 比较原始和弦音符与给定键位，推导变换（omit/add/alter）。
pub fn get_chord_transform_by_piano_key_ids(
    origin: &OriginChordInfo,
    given_piano_key_ids: &[i32],
) -> TransformResult {
    let mut result = TransformResult::default();

    let mut degrees: Vec<i32> = origin.notes_panel.keys().copied().collect();
    degrees.sort_unstable();

    let in_given: HashSet<i32> = given_piano_key_ids.iter().copied().collect();
    for degree in &degrees {
        let piano_key_id = origin.notes_panel[degree];
        if !in_given.contains(&piano_key_id) {
            result.omit.push(*degree);
        }
    }

    let in_origin: HashSet<i32> = degrees
        .iter()
        .map(|degree| origin.notes_panel[degree])
        .collect();
    for id in given_piano_key_ids {
        if in_origin.contains(id) {
            continue;
        }
        let gap = crate::note_methods::get_upward_piano_key_gap(origin.root_note_piano_key_id, *id);
        if let (Some(bucket), Some(found_degree)) =
            (semitone_to_bucket(gap), semitone_to_degree(gap))
        {
            match bucket {
                "min" => result.min.push(found_degree),
                "maj" => result.maj.push(found_degree),
                "p" => result.p.push(found_degree),
                "dim" => result.dim.push(found_degree),
                "aug" => result.aug.push(found_degree),
                _ => {}
            }
        }
    }

    result
}
