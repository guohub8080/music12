//! 音集包含关系对偶反查族（`find_notes_in_chords` / `find_notes_in_scales` /
//! `find_scale_by_degree_positions`）与统一 7 档 `ScaleScope` 位掩码池（spec/06 §5–§6）。
//!
//! 零实例巨表依赖：直接从第一层 `data::CHORD_FORMULAS`（97 条）与 `data::SCALE_MODES`（45 条）
//! 的 `base_key_mask` 位旋转 12 根音构建紧凑位掩码索引池。

use std::collections::{HashMap, HashSet};
use std::fmt;
use std::sync::OnceLock;

use crate::chord::Chord;
use crate::chordformula::{SKELETON_IDS, SkeletonId, TriadSkeletonId};
use crate::data::{self, ScaleModeData, ScaleProfileData};
use crate::error::Music12Error;
use crate::keymask;
use crate::pianokey::SYMBOLS;
use crate::scale::Scale;
use crate::scalemode::{get_scale_profile_by_id, resolve_scale_mode_id, resolve_scale_profile_id};

// ==================== 统一 PianoKey 输入与单音去废话规则（spec/06 §6.1） ====================

/// 单个钢琴键输入：0–11 整数或 12 单字母位置符号 (`C/P/D/Q/E/F/X/G/Y/A/Z/B`，大小写不敏感)。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum PianoKeyInput {
    Id(i32),
    Symbol(String),
}

impl From<u8> for PianoKeyInput {
    fn from(id: u8) -> Self {
        PianoKeyInput::Id(id as i32)
    }
}

impl From<i32> for PianoKeyInput {
    fn from(id: i32) -> Self {
        PianoKeyInput::Id(id)
    }
}

impl From<&str> for PianoKeyInput {
    fn from(sym: &str) -> Self {
        PianoKeyInput::Symbol(sym.to_string())
    }
}

impl From<String> for PianoKeyInput {
    fn from(sym: String) -> Self {
        PianoKeyInput::Symbol(sym)
    }
}

/// 统一接受单音或多音键位输入的转换 trait。
pub trait IntoPianoKeyInputs {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput>;
}

impl IntoPianoKeyInputs for u8 {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput> {
        vec![PianoKeyInput::Id(self as i32)]
    }
}

impl IntoPianoKeyInputs for &str {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput> {
        vec![PianoKeyInput::Symbol(self.to_string())]
    }
}

impl IntoPianoKeyInputs for String {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput> {
        vec![PianoKeyInput::Symbol(self)]
    }
}

impl IntoPianoKeyInputs for PianoKeyInput {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput> {
        vec![self]
    }
}

impl<const N: usize> IntoPianoKeyInputs for [u8; N] {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput> {
        self.into_iter()
            .map(|v| PianoKeyInput::Id(v as i32))
            .collect()
    }
}

impl IntoPianoKeyInputs for &[u8] {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput> {
        self.iter().map(|&v| PianoKeyInput::Id(v as i32)).collect()
    }
}

impl<const N: usize> IntoPianoKeyInputs for [&str; N] {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput> {
        self.into_iter()
            .map(|s| PianoKeyInput::Symbol(s.to_string()))
            .collect()
    }
}

impl IntoPianoKeyInputs for &[&str] {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput> {
        self.iter()
            .map(|&s| PianoKeyInput::Symbol(s.to_string()))
            .collect()
    }
}

impl IntoPianoKeyInputs for &[PianoKeyInput] {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput> {
        self.to_vec()
    }
}

impl IntoPianoKeyInputs for Vec<PianoKeyInput> {
    fn into_piano_key_inputs(self) -> Vec<PianoKeyInput> {
        self
    }
}

fn symbol_to_pk_id(sym: &str) -> Option<u8> {
    match sym {
        "C" => Some(0),
        "P" => Some(1),
        "D" => Some(2),
        "Q" => Some(3),
        "E" => Some(4),
        "F" => Some(5),
        "X" => Some(6),
        "G" => Some(7),
        "Y" => Some(8),
        "A" => Some(9),
        "Z" => Some(10),
        "B" => Some(11),
        _ => None,
    }
}

fn normalize_single_piano_key_input(
    input: &PianoKeyInput,
    label: &str,
) -> Result<u8, Music12Error> {
    match input {
        PianoKeyInput::Id(v) => {
            if !(0..=11).contains(v) {
                return Err(Music12Error::InvalidInput(format!(
                    "{} must be an integer between 0 and 11 (got {}).",
                    label, v
                )));
            }
            Ok(*v as u8)
        }
        PianoKeyInput::Symbol(raw) => {
            let sym = raw.trim().to_ascii_uppercase();
            symbol_to_pk_id(&sym).ok_or_else(|| {
                Music12Error::InvalidInput(format!(
                    "Invalid {} symbol {:?}: expected one of C/P/D/Q/E/F/X/G/Y/A/Z/B (accidental note names like C# or Bb are rejected).",
                    label, raw
                ))
            })
        }
    }
}

fn normalize_piano_key_inputs(inputs: &[PianoKeyInput]) -> Result<(Vec<u8>, u16), Music12Error> {
    if inputs.is_empty() {
        return Err(Music12Error::InvalidInput(
            "notes must contain at least 1 piano key.".to_string(),
        ));
    }
    let mut normalized_ids = Vec::with_capacity(inputs.len());
    let mut input_mask: u16 = 0;
    for item in inputs {
        let id = normalize_single_piano_key_input(item, "note")?;
        let bit = 1u16 << id;
        if input_mask & bit == 0 {
            input_mask |= bit;
            normalized_ids.push(id);
        }
    }
    Ok((normalized_ids, input_mask))
}

fn build_excluded_root_mask(
    normalized_ids: &[u8],
    exclude_roots: &[PianoKeyInput],
    include_own_root: bool,
) -> Result<u16, Music12Error> {
    let mut mask: u16 = 0;
    if normalized_ids.len() == 1 && !include_own_root {
        mask |= 1u16 << normalized_ids[0];
    }
    for r in exclude_roots {
        let id = normalize_single_piano_key_input(r, "excludeRoots item")?;
        mask |= 1u16 << id;
    }
    Ok(mask)
}

// ==================== 全库统一 7 档音阶冷热范围 ScaleScope（spec/06 §5.1） ====================

/// 全库统一 7 档音阶冷热范围预设（spec/06 §5.1）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ScaleScope {
    Major,
    Minor,
    MajorMinor,
    Diatonic,
    Western,
    Pentatonic,
    All,
}

impl ScaleScope {
    pub fn as_str(self) -> &'static str {
        match self {
            ScaleScope::Major => "major",
            ScaleScope::Minor => "minor",
            ScaleScope::MajorMinor => "majorMinor",
            ScaleScope::Diatonic => "diatonic",
            ScaleScope::Western => "western",
            ScaleScope::Pentatonic => "pentatonic",
            ScaleScope::All => "all",
        }
    }

    pub fn parse(s: &str) -> Option<ScaleScope> {
        match s {
            "major" => Some(ScaleScope::Major),
            "minor" => Some(ScaleScope::Minor),
            "majorMinor" => Some(ScaleScope::MajorMinor),
            "diatonic" => Some(ScaleScope::Diatonic),
            "western" => Some(ScaleScope::Western),
            "pentatonic" => Some(ScaleScope::Pentatonic),
            "all" => Some(ScaleScope::All),
            _ => None,
        }
    }
}

impl fmt::Display for ScaleScope {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self.as_str())
    }
}

/// 单档预设或预设数组并集（如 `ScaleScope::MajorMinor` 或 `[ScaleScope::MajorMinor, ScaleScope::Pentatonic]`）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ScaleScopeSpec {
    Single(ScaleScope),
    Union(Vec<ScaleScope>),
}

impl From<ScaleScope> for ScaleScopeSpec {
    fn from(scope: ScaleScope) -> Self {
        ScaleScopeSpec::Single(scope)
    }
}

impl From<Vec<ScaleScope>> for ScaleScopeSpec {
    fn from(scopes: Vec<ScaleScope>) -> Self {
        ScaleScopeSpec::Union(scopes)
    }
}

impl From<&[ScaleScope]> for ScaleScopeSpec {
    fn from(scopes: &[ScaleScope]) -> Self {
        ScaleScopeSpec::Union(scopes.to_vec())
    }
}

impl<const N: usize> From<[ScaleScope; N]> for ScaleScopeSpec {
    fn from(scopes: [ScaleScope; N]) -> Self {
        ScaleScopeSpec::Union(scopes.to_vec())
    }
}

const MAJOR_MODES: &[&str] = &["NATURAL_MAJOR"];
const MINOR_MODES: &[&str] = &["NATURAL_MINOR"];
const MAJOR_MINOR_MODES: &[&str] = &["NATURAL_MAJOR", "NATURAL_MINOR"];
const DIATONIC_REST_MODES: &[&str] = &["DORIAN", "PHRYGIAN", "LYDIAN", "MIXOLYDIAN", "LOCRIAN"];
const WESTERN_REST_MODES: &[&str] = &[
    "HARMONIC_MAJOR",
    "HARMONIC_MINOR",
    "MELODIC_MINOR_ASCENDING",
    "MELODIC_MAJOR_DESCENDING",
];
const PENTATONIC_MODES: &[&str] = &["GONG", "SHANG", "JUE", "ZHI", "YU"];

pub(crate) fn scale_scope_modes(scope: ScaleScope) -> Vec<&'static str> {
    match scope {
        ScaleScope::Major => MAJOR_MODES.to_vec(),
        ScaleScope::Minor => MINOR_MODES.to_vec(),
        ScaleScope::MajorMinor => MAJOR_MINOR_MODES.to_vec(),
        ScaleScope::Diatonic => {
            let mut v = MAJOR_MINOR_MODES.to_vec();
            v.extend_from_slice(DIATONIC_REST_MODES);
            v
        }
        ScaleScope::Western => {
            let mut v = MAJOR_MINOR_MODES.to_vec();
            v.extend_from_slice(DIATONIC_REST_MODES);
            v.extend_from_slice(WESTERN_REST_MODES);
            v
        }
        ScaleScope::Pentatonic => PENTATONIC_MODES.to_vec(),
        ScaleScope::All => hot_first_mode_order().to_vec(),
    }
}

/// 高频前置的 45 个唯一调式固定排列（spec/06 §6.3）：
/// `[0..2: majorMinor] → [2..7: diatonic 其余 5] → [7..11: western 其余 4] → [11..16: pentatonic 5] → [16..45: 长尾 29]`
pub(crate) fn hot_first_mode_order() -> &'static [&'static str] {
    static ORDER: OnceLock<Vec<&'static str>> = OnceLock::new();
    ORDER.get_or_init(|| {
        let mut order: Vec<&'static str> = Vec::with_capacity(data::SCALE_MODES.len());
        order.extend_from_slice(MAJOR_MINOR_MODES);
        order.extend_from_slice(DIATONIC_REST_MODES);
        order.extend_from_slice(WESTERN_REST_MODES);
        order.extend_from_slice(PENTATONIC_MODES);
        for mode in data::SCALE_MODES {
            if !order.contains(&mode.id) {
                order.push(mode.id);
            }
        }
        order
    })
}

pub(crate) struct ScalePoolEntry {
    pub root_piano_key_id: u8,
    pub root_piano_key_symbol: &'static str,
    pub scale_mode_id: &'static str,
    pub meta: &'static ScaleModeData,
    pub key_mask: u16,
    pub piano_key_ids: Vec<u8>,
    pub piano_key_ids_sorted: Vec<u8>,
    /// 索引 d - 1 (0..6) → Some(pk) 或 None（缺度）
    pub degree_to_piano_key_id: [Option<u8>; 7],
    /// 索引 pk (0..11) → 1..7 或 0（非调内）
    pub piano_key_id_to_degree: [u8; 12],
    /// 索引 pk (0..11) → 相对自然大调同度的半音差
    pub piano_key_id_to_alter: [i8; 12],
}

/// 540 条高频前置紧凑位掩码索引池（从第一层 45 `SCALE_MODES` 实时构建，零实例巨表依赖）。
pub(crate) fn scale_pool() -> &'static [ScalePoolEntry] {
    static POOL: OnceLock<Vec<ScalePoolEntry>> = OnceLock::new();
    POOL.get_or_init(|| {
        let mut pool = Vec::with_capacity(data::SCALE_MODES.len() * 12);
        for &mode_id in hot_first_mode_order() {
            let Some(meta) = data::SCALE_MODES.iter().find(|m| m.id == mode_id) else {
                continue;
            };
            for root in 0u8..12 {
                let mask = keymask::rotate(meta.base_key_mask, root as i32);
                let mut piano_key_ids = Vec::with_capacity(meta.notes_num as usize);
                let mut degree_to_piano_key_id = [None; 7];
                let mut piano_key_id_to_degree = [0u8; 12];
                let mut piano_key_id_to_alter = [0i8; 12];

                for d in 1u8..=7 {
                    let Some(semi) = meta.degree_semitones[(d - 1) as usize] else {
                        continue;
                    };
                    let pk = (root + semi) % 12;
                    piano_key_ids.push(pk);
                    degree_to_piano_key_id[(d - 1) as usize] = Some(pk);
                    piano_key_id_to_degree[pk as usize] = d;
                    piano_key_id_to_alter[pk as usize] =
                        meta.degree_alterations[(d - 1) as usize].unwrap_or(0);
                }
                let mut sorted = piano_key_ids.clone();
                sorted.sort_unstable();
                pool.push(ScalePoolEntry {
                    root_piano_key_id: root,
                    root_piano_key_symbol: SYMBOLS[root as usize],
                    scale_mode_id: mode_id,
                    meta,
                    key_mask: mask,
                    piano_key_ids,
                    piano_key_ids_sorted: sorted,
                    degree_to_piano_key_id,
                    piano_key_id_to_degree,
                    piano_key_id_to_alter,
                });
            }
        }
        pool
    })
}

pub(crate) struct ResolvedScaleFilter {
    pub allowed_modes: Option<HashSet<&'static str>>,
    pub profile_override_by_mode: HashMap<&'static str, &'static str>,
    pub contiguous_slice: Option<(usize, usize)>,
}

pub(crate) fn resolve_scale_filter(
    scope: Option<&ScaleScopeSpec>,
    scale_mode_ids: Option<&[String]>,
    default_scope: ScaleScope,
) -> Result<ResolvedScaleFilter, Music12Error> {
    let mut profile_override_by_mode: HashMap<&'static str, &'static str> = HashMap::new();

    if let Some(ids) = scale_mode_ids {
        let mut allowed = HashSet::new();
        for raw_id in ids {
            let canonical = resolve_scale_mode_id(raw_id).map_err(|_| {
                Music12Error::InvalidInput(format!(
                    "Unknown scaleModeId or profileId: {:?}.",
                    raw_id
                ))
            })?;
            let active_profile = resolve_scale_profile_id(raw_id).map_err(|_| {
                Music12Error::InvalidInput(format!(
                    "Unknown scaleModeId or profileId: {:?}.",
                    raw_id
                ))
            })?;
            allowed.insert(canonical);
            profile_override_by_mode
                .entry(canonical)
                .or_insert(active_profile);
        }
        return Ok(ResolvedScaleFilter {
            allowed_modes: Some(allowed),
            profile_override_by_mode,
            contiguous_slice: None,
        });
    }

    let scopes: Vec<ScaleScope> = match scope {
        None => vec![default_scope],
        Some(ScaleScopeSpec::Single(s)) => vec![*s],
        Some(ScaleScopeSpec::Union(list)) => list.clone(),
    };

    if scopes.is_empty() {
        return Ok(ResolvedScaleFilter {
            allowed_modes: Some(HashSet::new()),
            profile_override_by_mode,
            contiguous_slice: Some((0, 0)),
        });
    }

    if scopes.len() == 1 {
        let sc = scopes[0];
        let slice = match sc {
            ScaleScope::Major => (0, 12),
            ScaleScope::Minor => (12, 24),
            ScaleScope::MajorMinor => (0, 24),
            ScaleScope::Diatonic => (0, 84),
            ScaleScope::Western => (0, 132),
            ScaleScope::Pentatonic => (132, 192),
            ScaleScope::All => (0, scale_pool().len()),
        };
        return Ok(ResolvedScaleFilter {
            allowed_modes: None,
            profile_override_by_mode,
            contiguous_slice: Some(slice),
        });
    }

    let mut allowed = HashSet::new();
    for sc in scopes {
        for m in scale_scope_modes(sc) {
            allowed.insert(m);
        }
    }
    Ok(ResolvedScaleFilter {
        allowed_modes: Some(allowed),
        profile_override_by_mode,
        contiguous_slice: None,
    })
}

// ==================== find_notes_in_chords（spec/06 §6.2） ====================

/// `find_notes_in_chords` 候选和弦池范围。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ChordNotesScope {
    /// 18 原子功能骨架 + `power5`（19 × 12 = 228）
    #[default]
    Skeletons,
    /// 内部 97 全量和弦公式（97 × 12 = 1164）
    All,
}

impl ChordNotesScope {
    pub fn parse(s: &str) -> Option<ChordNotesScope> {
        match s {
            "skeletons" => Some(ChordNotesScope::Skeletons),
            "all" => Some(ChordNotesScope::All),
            _ => None,
        }
    }
}

/// `find_notes_in_chords` 选项。
#[derive(Debug, Clone, Default, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct FindNotesInChordsOptions {
    pub scope: ChordNotesScope,
    pub formula_ids: Option<Vec<String>>,
    pub exclude_roots: Vec<PianoKeyInput>,
    pub include_own_root: bool,
}

/// 单个输入音在命中和弦中的音程角色。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct NoteInChordMatch {
    pub piano_key_id: u8,
    pub piano_key_symbol: String,
    pub semitones: u8,
    pub interval_type: String,
    pub interval_num: u8,
}

/// `find_notes_in_chords` 单条命中结果。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct NotesInChordResult {
    pub root_piano_key_id: u8,
    pub root_piano_key_symbol: String,
    pub formula_id: String,
    pub skeleton_id: Option<SkeletonId>,
    pub triad_skeleton_id: Option<TriadSkeletonId>,
    pub chord_name: String,
    pub piano_key_ids: Vec<u8>,
    pub matched_notes: Vec<NoteInChordMatch>,
}

impl NotesInChordResult {
    /// 惰性构造 `Chord` 实例（`power5` 返回 `None`）。
    pub fn chord(&self) -> Option<Result<Chord, Music12Error>> {
        if self.formula_id == "power5" {
            return None;
        }
        Some(Chord::unpack_formula(
            self.root_piano_key_id,
            &self.formula_id,
        ))
    }
}

struct ChordPoolEntry {
    root_piano_key_id: u8,
    root_piano_key_symbol: &'static str,
    formula_id: &'static str,
    skeleton_id: Option<SkeletonId>,
    triad_skeleton_id: Option<TriadSkeletonId>,
    chord_name: String,
    key_mask: u16,
    piano_key_ids: Vec<u8>,
    pk_to_interval: [Option<(&'static str, u8)>; 12],
}

struct ChordPools {
    by_formula: HashMap<&'static str, Vec<ChordPoolEntry>>,
    skeleton_pool: Vec<ChordPoolEntry>,
    all97_pool: Vec<ChordPoolEntry>,
}

fn build_chord_pool_for_template(
    formula_id: &'static str,
    skeleton_id: Option<SkeletonId>,
    triad_skeleton_id: Option<TriadSkeletonId>,
    base_key_mask: u16,
    intervals: &[(&'static str, u8, i8)],
) -> Vec<ChordPoolEntry> {
    let mut entries = Vec::with_capacity(12);
    for root in 0u8..12 {
        let mask = keymask::rotate(base_key_mask, root as i32);
        let mut pk_to_interval: [Option<(&'static str, u8)>; 12] = [None; 12];
        pk_to_interval[root as usize] = Some(("p", 1));
        let mut piano_key_ids = vec![root];

        for &(itype, num, semi) in intervals {
            let pk = (((root as i32 + semi as i32) % 12) + 12) % 12;
            let pk_u8 = pk as u8;
            if !piano_key_ids.contains(&pk_u8) {
                piano_key_ids.push(pk_u8);
            }
            if pk_to_interval[pk_u8 as usize].is_none() {
                pk_to_interval[pk_u8 as usize] = Some((itype, num));
            }
        }

        let root_sym = SYMBOLS[root as usize];
        entries.push(ChordPoolEntry {
            root_piano_key_id: root,
            root_piano_key_symbol: root_sym,
            formula_id,
            skeleton_id,
            triad_skeleton_id,
            chord_name: format!("{}{}", root_sym, formula_id),
            key_mask: mask,
            piano_key_ids,
            pk_to_interval,
        });
    }
    entries
}

fn chord_pools() -> &'static ChordPools {
    static POOLS: OnceLock<ChordPools> = OnceLock::new();
    POOLS.get_or_init(|| {
        let mut by_formula: HashMap<&'static str, Vec<ChordPoolEntry>> =
            HashMap::with_capacity(data::CHORD_FORMULAS.len() + 1);
        let mut all97_pool = Vec::with_capacity(data::CHORD_FORMULAS.len() * 12);

        for meta in data::CHORD_FORMULAS {
            let skel = SkeletonId::parse(meta.skeleton_id);
            let triad = TriadSkeletonId::parse(meta.triad_skeleton_id);
            let mut intervals = Vec::new();
            for (slot, &semi) in meta.interval_list.iter().zip(meta.semitones_list.iter()) {
                if let Some(iv) = slot {
                    intervals.push((iv.itype, iv.num, semi));
                }
            }
            let entries =
                build_chord_pool_for_template(meta.id, skel, triad, meta.base_key_mask, &intervals);
            all97_pool.extend(build_chord_pool_for_template(
                meta.id,
                skel,
                triad,
                meta.base_key_mask,
                &intervals,
            ));
            by_formula.insert(meta.id, entries);
        }

        let power5_entries = build_chord_pool_for_template(
            "power5",
            None,
            None,
            (1u16 << 0) | (1u16 << 7),
            &[("p", 5, 7)],
        );
        by_formula.insert("power5", power5_entries);

        let mut skeleton_pool = Vec::with_capacity((SKELETON_IDS.len() + 1) * 12);
        for skel in SKELETON_IDS {
            if let Some(meta) = data::CHORD_FORMULAS.iter().find(|f| f.id == skel.as_str()) {
                let mut intervals = Vec::new();
                for (slot, &semi) in meta.interval_list.iter().zip(meta.semitones_list.iter()) {
                    if let Some(iv) = slot {
                        intervals.push((iv.itype, iv.num, semi));
                    }
                }
                skeleton_pool.extend(build_chord_pool_for_template(
                    meta.id,
                    Some(skel),
                    Some(skel.triad_skeleton_id()),
                    meta.base_key_mask,
                    &intervals,
                ));
            }
        }
        skeleton_pool.extend(build_chord_pool_for_template(
            "power5",
            None,
            None,
            (1u16 << 0) | (1u16 << 7),
            &[("p", 5, 7)],
        ));

        ChordPools {
            by_formula,
            skeleton_pool,
            all97_pool,
        }
    })
}

/// 反查单个或多个音落在哪些和弦中及各自充当几度音（spec/06 §6.2）。
pub fn find_notes_in_chords(
    notes: impl IntoPianoKeyInputs,
    options: Option<&FindNotesInChordsOptions>,
) -> Result<Vec<NotesInChordResult>, Music12Error> {
    let raw_inputs = notes.into_piano_key_inputs();
    let (normalized_ids, input_mask) = normalize_piano_key_inputs(&raw_inputs)?;

    let default_opts = FindNotesInChordsOptions::default();
    let opts = options.unwrap_or(&default_opts);
    let excluded_mask =
        build_excluded_root_mask(&normalized_ids, &opts.exclude_roots, opts.include_own_root)?;

    let pools = chord_pools();
    let mut candidate_slices: Vec<&[ChordPoolEntry]> = Vec::new();
    if let Some(ref fids) = opts.formula_ids {
        let mut seen: HashSet<&str> = HashSet::new();
        for fid in fids {
            if !seen.insert(fid.as_str()) {
                continue;
            }
            let Some(entries) = pools.by_formula.get(fid.as_str()) else {
                return Err(Music12Error::InvalidInput(format!(
                    "Unknown chord formulaId: {:?}.",
                    fid
                )));
            };
            candidate_slices.push(entries.as_slice());
        }
    } else {
        match opts.scope {
            ChordNotesScope::Skeletons => candidate_slices.push(&pools.skeleton_pool),
            ChordNotesScope::All => candidate_slices.push(&pools.all97_pool),
        }
    }

    let mut results = Vec::new();
    for slice in candidate_slices {
        for entry in slice {
            if (excluded_mask & (1u16 << entry.root_piano_key_id)) != 0 {
                continue;
            }
            if (entry.key_mask & input_mask) != input_mask {
                continue;
            }

            let mut matched_notes = Vec::with_capacity(normalized_ids.len());
            for &pk in &normalized_ids {
                if let Some((itype, inum)) = entry.pk_to_interval[pk as usize] {
                    matched_notes.push(NoteInChordMatch {
                        piano_key_id: pk,
                        piano_key_symbol: SYMBOLS[pk as usize].to_string(),
                        semitones: (pk + 12 - entry.root_piano_key_id) % 12,
                        interval_type: itype.to_string(),
                        interval_num: inum,
                    });
                }
            }

            results.push(NotesInChordResult {
                root_piano_key_id: entry.root_piano_key_id,
                root_piano_key_symbol: entry.root_piano_key_symbol.to_string(),
                formula_id: entry.formula_id.to_string(),
                skeleton_id: entry.skeleton_id,
                triad_skeleton_id: entry.triad_skeleton_id,
                chord_name: entry.chord_name.clone(),
                piano_key_ids: entry.piano_key_ids.clone(),
                matched_notes,
            });
        }
    }

    Ok(results)
}

// ==================== find_notes_in_scales（spec/06 §6.3） ====================

/// `find_notes_in_scales` 选项（默认 `scope = ScaleScope::MajorMinor`）。
#[derive(Debug, Clone, Default, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct FindNotesInScalesOptions {
    pub scope: Option<ScaleScopeSpec>,
    pub scale_mode_ids: Option<Vec<String>>,
    pub exclude_roots: Vec<PianoKeyInput>,
    pub include_own_root: bool,
    pub limit: Option<usize>,
}

/// 单个输入音在命中调式中的级数与变音信息。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct NoteInScaleMatch {
    pub piano_key_id: u8,
    pub piano_key_symbol: String,
    pub semitones: u8,
    pub degree: u8,
    pub alter: i8,
}

/// `find_notes_in_scales` 单条命中结果。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct NotesInScaleResult {
    pub root_piano_key_id: u8,
    pub root_piano_key_symbol: String,
    pub scale_mode_id: String,
    pub active_profile_id: String,
    pub cn_name: String,
    pub scale_name: String,
    pub profile_ids: Vec<String>,
    pub piano_key_ids: Vec<u8>,
    pub matched_notes: Vec<NoteInScaleMatch>,
}

impl NotesInScaleResult {
    /// 惰性构造 `Scale` 实例（按 `active_profile_id` 激活档案）。
    pub fn scale(&self) -> Result<Scale, Music12Error> {
        Scale::new(self.root_piano_key_id, &self.active_profile_id)
    }

    /// 获取该结构名下全部 1:N 档案卡引用。
    pub fn profiles(&self) -> Result<Vec<&'static ScaleProfileData>, Music12Error> {
        crate::scalemode::get_scale_profiles(&self.scale_mode_id)
    }
}

/// 反查单个或多个音落在哪些调式中及各自充当第几级（7 档冷热 `ScaleScope` + 轻量位掩码池，spec/06 §6.3）。
pub fn find_notes_in_scales(
    notes: impl IntoPianoKeyInputs,
    options: Option<&FindNotesInScalesOptions>,
) -> Result<Vec<NotesInScaleResult>, Music12Error> {
    let raw_inputs = notes.into_piano_key_inputs();
    let (normalized_ids, input_mask) = normalize_piano_key_inputs(&raw_inputs)?;

    let default_opts = FindNotesInScalesOptions::default();
    let opts = options.unwrap_or(&default_opts);
    let excluded_mask =
        build_excluded_root_mask(&normalized_ids, &opts.exclude_roots, opts.include_own_root)?;

    if opts.limit == Some(0) {
        return Ok(Vec::new());
    }

    let filter = resolve_scale_filter(
        opts.scope.as_ref(),
        opts.scale_mode_ids.as_deref(),
        ScaleScope::MajorMinor,
    )?;

    let pool = scale_pool();
    let (start, end) = filter.contiguous_slice.unwrap_or((0, pool.len()));
    let mut results = Vec::new();

    for entry in &pool[start..end] {
        if let Some(ref allowed) = filter.allowed_modes
            && !allowed.contains(entry.scale_mode_id)
        {
            continue;
        }
        if (excluded_mask & (1u16 << entry.root_piano_key_id)) != 0 {
            continue;
        }
        if (entry.key_mask & input_mask) != input_mask {
            continue;
        }

        let active_profile_id = filter
            .profile_override_by_mode
            .get(entry.scale_mode_id)
            .copied()
            .unwrap_or(entry.scale_mode_id);
        let cn_name = get_scale_profile_by_id(active_profile_id)
            .map(|p| p.cn_name)
            .unwrap_or(entry.meta.cn_name);

        let mut matched_notes = Vec::with_capacity(normalized_ids.len());
        for &pk in &normalized_ids {
            matched_notes.push(NoteInScaleMatch {
                piano_key_id: pk,
                piano_key_symbol: SYMBOLS[pk as usize].to_string(),
                semitones: (pk + 12 - entry.root_piano_key_id) % 12,
                degree: entry.piano_key_id_to_degree[pk as usize],
                alter: entry.piano_key_id_to_alter[pk as usize],
            });
        }

        results.push(NotesInScaleResult {
            root_piano_key_id: entry.root_piano_key_id,
            root_piano_key_symbol: entry.root_piano_key_symbol.to_string(),
            scale_mode_id: entry.scale_mode_id.to_string(),
            active_profile_id: active_profile_id.to_string(),
            cn_name: cn_name.to_string(),
            scale_name: format!("{}·{}", entry.root_piano_key_symbol, cn_name),
            profile_ids: entry
                .meta
                .profile_ids
                .iter()
                .map(|s| (*s).to_string())
                .collect(),
            piano_key_ids: entry.piano_key_ids.clone(),
            matched_notes,
        });

        if let Some(lim) = opts.limit
            && results.len() >= lim
        {
            break;
        }
    }

    Ok(results)
}

// ==================== find_scale_by_degree_positions（spec/06 §6.4） ====================

/// 度数位置约束（复音程 8-14 自动归一）。
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct DegreePositionConstraint {
    pub piano_key_id: u8,
    pub as_degree: i32,
}

/// `find_scale_by_degree_positions` 选项（默认 `ScaleScope::All`）。
#[derive(Debug, Clone, Default, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct FindScaleByDegreePositionsOptions {
    pub scope: Option<ScaleScopeSpec>,
    pub scale_mode_ids: Option<Vec<String>>,
}

/// `find_scale_by_degree_positions` 返回的调式数据（v6.0 正名 `root_piano_key_id` + `profile_ids`）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ScaleData {
    pub root_piano_key_id: u8,
    pub scale_mode_id: String,
    pub profile_ids: Vec<String>,
    pub piano_key_ids: Vec<u8>,
    pub piano_key_ids_sorted: Vec<u8>,
}

fn normalize_degree(degree: i32) -> i32 {
    if degree == 0 || degree == 1 {
        return 1;
    }
    if (8..=14).contains(&degree) {
        return degree - 7;
    }
    degree
}

/// 根据度数位置约束查找调式（复用 540 条轻量位掩码池，支持 7 档 `ScaleScope` 过滤，spec/06 §6.4）。
pub fn find_scale_by_degree_positions(
    constraints: &[DegreePositionConstraint],
    options: Option<&FindScaleByDegreePositionsOptions>,
) -> Result<Vec<ScaleData>, Music12Error> {
    if constraints.is_empty() {
        return Ok(Vec::new());
    }

    let filter = resolve_scale_filter(
        options.and_then(|o| o.scope.as_ref()),
        options.and_then(|o| o.scale_mode_ids.as_deref()),
        ScaleScope::All,
    )?;

    let mut constraint_map: HashMap<u8, u8> = HashMap::new();
    for c in constraints {
        let deg = normalize_degree(c.as_degree);
        if (1..=7).contains(&deg) {
            constraint_map.insert(deg as u8, c.piano_key_id);
        }
    }
    if constraint_map.is_empty() {
        return Ok(Vec::new());
    }

    let pool = scale_pool();
    let (start, end) = filter.contiguous_slice.unwrap_or((0, pool.len()));
    let mut results = Vec::new();

    for entry in &pool[start..end] {
        if let Some(ref allowed) = filter.allowed_modes
            && !allowed.contains(entry.scale_mode_id)
        {
            continue;
        }
        let matched = constraint_map.iter().all(|(&deg, &expected)| {
            entry.degree_to_piano_key_id[(deg - 1) as usize] == Some(expected)
        });
        if matched {
            results.push(ScaleData {
                root_piano_key_id: entry.root_piano_key_id,
                scale_mode_id: entry.scale_mode_id.to_string(),
                profile_ids: entry
                    .meta
                    .profile_ids
                    .iter()
                    .map(|s| (*s).to_string())
                    .collect(),
                piano_key_ids: entry.piano_key_ids.clone(),
                piano_key_ids_sorted: entry.piano_key_ids_sorted.clone(),
            });
        }
    }

    Ok(results)
}
