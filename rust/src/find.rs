//! findChord / findByHash / findByScaleHash 直查 + 低音与转位真值（spec/06 §1–§5, §9–§10）。
//!
//! 同时重导出输出层（`format_chord_symbol` / `simplify_chord` / `format_chord_degree`）
//! 与栈上 Chroma 引擎（`score_chroma` / `find_chord_weighted`）。

use std::collections::{HashMap, HashSet};
use std::sync::OnceLock;

pub use crate::chord_format::{
    AccidentalPreference, ChordDisplayTarget, ChordQualityStyle, ChordSymbolStyle,
    DegreeNotationSystem, FormatChordInput, FormatChordOptions, FormatDegreeOptions, KeyContext,
    KeyMode, SimplifiedChord, SimplifyLevel, format_chord_degree, format_chord_symbol,
    simplify_chord,
};
pub use crate::chroma::{
    ChromaChordCandidate, ChromaPreset, ChromaScoreConfig, WeightedMidiNote, find_chord_weighted,
    score_chroma, score_chroma_slice,
};

use crate::chord::Chord;
use crate::data::{self, HashEntry, ScaleHashEntry};
use crate::error::Music12Error;
use crate::keymask;
use crate::notes::{ScaleScope, ScaleScopeSpec, resolve_scale_filter, scale_scope_modes};
use crate::pcset::{PcsetResult, find_pcset};
use crate::scale::{Scale, ScaleSpelling};
use crate::scalemode::get_scale_profile_by_id;

/// 非负正模 `((x % 12) + 12) % 12`（确保跨零负音高正确回卷）。
#[inline]
pub(crate) fn pos_mod12(x: i32) -> u8 {
    x.rem_euclid(12) as u8
}

/// 无匹配时的降级策略（去字符串化枚举，spec/09 §6.2.4）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum FallbackMode {
    #[default]
    None,
    Pcset,
}

/// `find_chord` 选项；支持链式构造器 `FindConfig::new().strict(...).root(...).only_root_position(...).fallback(...)`。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct FindConfig {
    /// 只留完全匹配（`cost == 0` 且无变换）
    pub is_strict: bool,
    /// 可选：按和弦根音键位 (`0..=11`) 过滤读法
    pub root_piano_key_id: Option<u8>,
    /// `true` = 仅保留原位读法 (`is_root_position == true`，即 `root_piano_key_id == bass_piano_key_id`)
    pub only_root_position: bool,
    /// 无匹配时降级返回集合论身份
    pub fallback: FallbackMode,
}

impl FindConfig {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn strict(mut self, is_strict: bool) -> Self {
        self.is_strict = is_strict;
        self
    }

    pub fn root(mut self, root_piano_key_id: u8) -> Self {
        self.root_piano_key_id = Some(root_piano_key_id);
        self
    }

    pub fn only_root_position(mut self, only_root_position: bool) -> Self {
        self.only_root_position = only_root_position;
        self
    }

    pub fn fallback(mut self, fallback: FallbackMode) -> Self {
        self.fallback = fallback;
        self
    }
}

/// 单条和弦读法（v6.0：统一 `root_piano_key_id` + 客观 `bass_piano_key_id` / `is_root_position` / `is_inversion` 真值）。
#[derive(Debug, Clone, PartialEq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct ChordReading {
    pub entry: &'static HashEntry,
    pub root_piano_key_id: u8,
    pub root_piano_key_symbol: &'static str,
    pub chord_name: String,
    pub is_exact: bool,
    pub bass_piano_key_id: u8,
    pub is_root_position: bool,
    pub is_inversion: bool,
}

impl ChordReading {
    /// 惰性还原 `Chord` 实例（special-set 条目返回 `None`）。
    pub fn chord(&self) -> Option<Result<Chord, Music12Error>> {
        restore_chord(self.entry)
    }

    /// 惰性还原 `SetEntity`（chord 公式条目返回 `None`）。
    pub fn set_entity(&self) -> Option<SetEntity> {
        restore_set(self.entry)
    }
}

/// `find_chord` 输出：和弦读法或 pcset 降级。
#[derive(Debug, Clone, PartialEq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub enum FindResult {
    Chord(ChordReading),
    Pcset(PcsetResult),
}

/// `find_by_scale_hash` 选项（支持 7 档 `ScaleScope` / 45 结构或 63 档案 ID / 排除根音）。
#[derive(Debug, Clone, Default, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ScaleHashOptions {
    pub scope: Option<ScaleScopeSpec>,
    pub scale_mode_ids: Option<Vec<String>>,
    pub exclude_as_root: Option<u8>,
}

/// 单条调式哈希读法（消费精简 126 键集 `SCALE_HASH`，惰性委托 `Scale` 与第三层 `Scale::get_spellings`）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct ScaleHashReading {
    pub entry: &'static ScaleHashEntry,
    pub root_piano_key_id: u8,
    pub root_piano_key_symbol: &'static str,
    pub scale_mode_id: &'static str,
    pub active_profile_id: &'static str,
    pub cn_name: &'static str,
    pub tonic_quality: &'static str,
    pub forte: &'static str,
    pub tags: &'static [&'static str],
    pub profile_ids: &'static [&'static str],
    pub piano_key_ids: Vec<u8>,
    pub piano_key_id_to_degree: [Option<u8>; 12],
    pub degree_alterations: [Option<i8>; 7],
    pub scale_name: String,
}

impl ScaleHashReading {
    /// 惰性构造第二层 `Scale` 实例（按 `active_profile_id` 激活档案）。
    pub fn scale(&self) -> Result<Scale, Music12Error> {
        Scale::new(self.root_piano_key_id, self.active_profile_id)
    }

    /// 惰性委托第三层 `Scale::get_spellings()`。
    pub fn spellings(&self) -> Result<Vec<ScaleSpelling>, Music12Error> {
        Ok(self.scale()?.get_spellings())
    }
}

fn chord_hash(k: usize) -> &'static HashMap<u16, Vec<&'static HashEntry>> {
    static MAPS: [OnceLock<HashMap<u16, Vec<&'static HashEntry>>>; 8] = [
        OnceLock::new(),
        OnceLock::new(),
        OnceLock::new(),
        OnceLock::new(),
        OnceLock::new(),
        OnceLock::new(),
        OnceLock::new(),
        OnceLock::new(),
    ];
    MAPS[k].get_or_init(|| {
        let table: &[data::MaskedChordEntries] = match k {
            3 => data::CHORD_HASH_3,
            4 => data::CHORD_HASH_4,
            5 => data::CHORD_HASH_5,
            6 => data::CHORD_HASH_6,
            _ => data::CHORD_HASH_7,
        };
        table
            .iter()
            .map(|b| (b.mask, b.entries.iter().collect()))
            .collect()
    })
}

fn scale_hash_map() -> &'static HashMap<u16, Vec<&'static ScaleHashEntry>> {
    static MAP: OnceLock<HashMap<u16, Vec<&'static ScaleHashEntry>>> = OnceLock::new();
    MAP.get_or_init(|| {
        data::SCALE_HASH
            .iter()
            .map(|b| (b.mask, b.entries.iter().collect()))
            .collect()
    })
}

/// `cost == 0.0` 且无 `transform`。
pub fn is_exact_entry(e: &HashEntry) -> bool {
    e.cost == 0.0 && e.transform.is_empty()
}

/// set 条目 = 符号·中文名；chord 条目 = 符号+formulaId。
pub fn chord_name_of(e: &HashEntry) -> String {
    if !e.is_chord_formula {
        format!("{}·{}", e.root_piano_key_symbol, e.cn_name)
    } else {
        format!("{}{}", e.root_piano_key_symbol, e.formula_id)
    }
}

fn midi_list_to_piano_keys(midi_list: &[i32]) -> Result<(u8, Vec<i32>), Music12Error> {
    if midi_list.len() < 3 {
        return Err(Music12Error::InvalidInput(
            "Input must contain at least 3 notes.".to_string(),
        ));
    }
    let min_midi = midi_list.iter().copied().min().ok_or_else(|| {
        Music12Error::InvalidInput("Input must contain at least 3 notes.".to_string())
    })?;
    let bass_piano_key_id = pos_mod12(min_midi);

    let mut uniq: Vec<i32> = midi_list.iter().map(|&v| pos_mod12(v) as i32).collect();
    uniq.sort_unstable();
    uniq.dedup();
    if uniq.len() < 3 {
        return Err(Music12Error::InvalidInput(
            "Input must contain at least 3 unique notes.".to_string(),
        ));
    }
    Ok((bass_piano_key_id, uniq))
}

/// pianoKeyIds（可重复/乱序）→ 烘焙表条目；3~7 音之外为空。
pub fn find_by_hash(piano_key_ids: &[i32]) -> Vec<&'static HashEntry> {
    let uniq = keymask::sorted_unique_ids(piano_key_ids);
    let key_count = uniq.len();
    if !(3..=7).contains(&key_count) {
        return Vec::new();
    }
    chord_hash(key_count)
        .get(&keymask::key_mask_from_ids(&uniq))
        .cloned()
        .unwrap_or_default()
}

/// MIDI 列表 → 全部读法（带非负正模、客观低音与原位/转位布尔真值，spec/06 §1）。
pub fn find_chord(midi_list: &[i32], cfg: &FindConfig) -> Result<Vec<FindResult>, Music12Error> {
    if let Some(root_pk) = cfg.root_piano_key_id
        && root_pk > 11
    {
        return Err(Music12Error::InvalidInput(
            "rootPianoKeyId must be an integer between 0 and 11.".to_string(),
        ));
    }

    let (bass_piano_key_id, ids) = midi_list_to_piano_keys(midi_list)?;
    let mut out: Vec<FindResult> = Vec::new();

    for entry in find_by_hash(&ids) {
        if let Some(wanted_root) = cfg.root_piano_key_id
            && entry.root_piano_key_id != wanted_root
        {
            continue;
        }
        let is_exact = is_exact_entry(entry);
        if cfg.is_strict && !is_exact {
            continue;
        }
        let is_root_position = entry.root_piano_key_id == bass_piano_key_id;
        if cfg.only_root_position && !is_root_position {
            continue;
        }
        out.push(FindResult::Chord(ChordReading {
            entry,
            root_piano_key_id: entry.root_piano_key_id,
            root_piano_key_symbol: entry.root_piano_key_symbol,
            chord_name: chord_name_of(entry),
            is_exact,
            bass_piano_key_id,
            is_root_position,
            is_inversion: !is_root_position,
        }));
    }

    if out.is_empty() && cfg.fallback == FallbackMode::Pcset && !cfg.is_strict {
        out.push(FindResult::Pcset(find_pcset(&ids)));
    }
    Ok(out)
}

/// set 条目 → `SetEntity`；chord 条目返回 `None`。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct SetEntity {
    pub set_id: &'static str,
    pub cn_name: &'static str,
    pub name: &'static str,
    pub forte: &'static str,
    pub root: u8,
    pub symbol: &'static str,
    pub piano_key_ids: Vec<i32>,
}

pub fn restore_set(e: &HashEntry) -> Option<SetEntity> {
    if e.is_chord_formula {
        return None;
    }
    data::SPECIAL_SETS
        .iter()
        .find(|s| s.id == e.formula_id)
        .map(|s| {
            let mut ids = vec![e.root_piano_key_id as i32];
            for &off in s.offsets.iter() {
                ids.push((e.root_piano_key_id as i32 + off as i32).rem_euclid(12));
            }
            ids.sort_unstable();
            ids.dedup();
            SetEntity {
                set_id: s.id,
                cn_name: s.cn_name,
                name: s.name,
                forte: s.forte,
                root: e.root_piano_key_id,
                symbol: e.root_piano_key_symbol,
                piano_key_ids: ids,
            }
        })
}

/// chord 条目 → `Chord` 实例（包内私有解包为 18 骨架实例，按 `omit → sharp → flat → add` 顺序回放变换）。
pub fn restore_chord(e: &HashEntry) -> Option<Result<Chord, Music12Error>> {
    if !e.is_chord_formula {
        return None;
    }
    let mut chord = match Chord::unpack_formula(e.root_piano_key_id, e.formula_id) {
        Ok(c) => c,
        Err(err) => return Some(Err(err)),
    };
    for &(key, values) in e.transform {
        for &degree in values {
            if degree <= 0 {
                continue;
            }
            let d = degree as u8;
            let step_res = match key {
                "omit" => chord.set_omit(d),
                "sharp" => chord.set(format!("#{}", d).as_str()),
                "flat" => chord.set(format!("b{}", d).as_str()),
                _ => chord.set(d),
            };
            if let Err(err) = step_res {
                return Some(Err(err));
            }
        }
    }
    Some(Ok(chord))
}

/// 变换原子 → 显示串（`omit5 ♭2 ♯7 add2`，空格连接；括号由调用方加）。
pub fn render_transform(transform: &[data::TransformKV]) -> String {
    let mut parts: Vec<String> = Vec::new();
    for &(key, values) in transform {
        for &degree in values {
            match key {
                "omit" => parts.push(format!("omit{}", degree)),
                "flat" => parts.push(format!("♭{}", degree)),
                "sharp" => parts.push(format!("♯{}", degree)),
                _ => parts.push(format!("add{}", degree)),
            }
        }
    }
    parts.join(" ")
}

/// 最低音非负正模 `((min % 12) + 12) % 12`（空切片返回错误）。
pub fn get_bass_piano_key_id(midi_list: &[i32]) -> Result<u8, Music12Error> {
    let min = midi_list.iter().copied().min().ok_or_else(|| {
        Music12Error::InvalidInput("Input must be a non-empty array.".to_string())
    })?;
    Ok(pos_mod12(min))
}

/// 低音 ≠ 读法根音（与 `is_root_position` 正交）。
pub fn is_inversion(e: &HashEntry, midi_list: &[i32]) -> Result<bool, Music12Error> {
    Ok(get_bass_piano_key_id(midi_list)? != e.root_piano_key_id)
}

/// 转位斜线记谱（如 `"C/E"`）；`base` 为空串时用默认基底。
pub fn slash_display(e: &HashEntry, midi_list: &[i32], base: &str) -> Result<String, Music12Error> {
    let base_str = if base.is_empty() {
        match (&e.score_display, e.is_chord_formula) {
            (data::ScoreDisplay::Text(sd), true) => {
                format!("{}{}", e.root_piano_key_symbol, sd)
            }
            _ => chord_name_of(e),
        }
    } else {
        base.to_string()
    };
    let bass = get_bass_piano_key_id(midi_list)?;
    if bass == e.root_piano_key_id {
        return Ok(base_str);
    }
    Ok(format!(
        "{}/{}",
        base_str,
        crate::pianokey::SYMBOLS[bass as usize]
    ))
}

/// pianoKeyIds → 调式读法列表（消费精简 126 键集 `SCALE_HASH`，支持 7 档 `ScaleScope`，spec/06 §5）。
pub fn find_by_scale_hash(
    piano_key_ids: &[i32],
    opts: Option<&ScaleHashOptions>,
) -> Result<Vec<ScaleHashReading>, Music12Error> {
    let filter = resolve_scale_filter(
        opts.and_then(|o| o.scope.as_ref()),
        opts.and_then(|o| o.scale_mode_ids.as_deref()),
        ScaleScope::All,
    )?;

    // 若用户传了单档非 All 的 scope（走 contiguous_slice 快速路径），这里需要集合过滤哈希桶结果
    let single_scope_allowed: Option<HashSet<&'static str>> = if filter.allowed_modes.is_none()
        && let Some(ScaleScopeSpec::Single(sc)) = opts.and_then(|o| o.scope.as_ref())
        && *sc != ScaleScope::All
    {
        Some(scale_scope_modes(*sc).into_iter().collect())
    } else {
        None
    };

    let uniq = keymask::sorted_unique_ids(piano_key_ids);
    let Some(entries) = scale_hash_map().get(&keymask::key_mask_from_ids(&uniq)) else {
        return Ok(Vec::new());
    };

    let exclude_root = opts.and_then(|o| o.exclude_as_root);
    let mut results = Vec::new();

    for &entry in entries {
        if let Some(ex) = exclude_root
            && entry.root_piano_key_id == ex
        {
            continue;
        }
        if let Some(ref allowed) = filter.allowed_modes
            && !allowed.contains(entry.scale_mode_id)
        {
            continue;
        }
        if let Some(ref single_allowed) = single_scope_allowed
            && !single_allowed.contains(entry.scale_mode_id)
        {
            continue;
        }

        let Some(meta) = data::SCALE_MODES
            .iter()
            .find(|m| m.id == entry.scale_mode_id)
        else {
            continue;
        };

        let active_profile_id = filter
            .profile_override_by_mode
            .get(entry.scale_mode_id)
            .copied()
            .unwrap_or(entry.scale_mode_id);
        let cn_name = get_scale_profile_by_id(active_profile_id)
            .map(|p| p.cn_name)
            .unwrap_or(meta.cn_name);

        let piano_key_ids: Vec<u8> = meta
            .semitones
            .iter()
            .map(|&s| (entry.root_piano_key_id + s) % 12)
            .collect();
        let mut pk2d = [None; 12];
        for d in 1u8..=7 {
            if let Some(semi) = meta.degree_semitones[(d - 1) as usize] {
                pk2d[((entry.root_piano_key_id + semi) % 12) as usize] = Some(d);
            }
        }

        results.push(ScaleHashReading {
            entry,
            root_piano_key_id: entry.root_piano_key_id,
            root_piano_key_symbol: entry.root_piano_key_symbol,
            scale_mode_id: entry.scale_mode_id,
            active_profile_id,
            cn_name,
            tonic_quality: meta.tonic_quality,
            forte: meta.forte,
            tags: meta.tags,
            profile_ids: meta.profile_ids,
            piano_key_ids,
            piano_key_id_to_degree: pk2d,
            degree_alterations: meta.degree_alterations,
            scale_name: format!("{}·{}", entry.root_piano_key_symbol, cn_name),
        });
    }

    Ok(results)
}
