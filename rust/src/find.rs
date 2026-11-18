//! findChord / findByHash 直查（与 typescript/Find/findChord 对齐）。

use crate::chord::Chord;
use crate::data::{self, HashEntry, ScaleHashEntry};
use crate::keymask;
use crate::pcset::{PcsetResult, find_pcset};
use std::collections::HashMap;
use std::sync::OnceLock;

/// findChord 选项；Default = 不过滤
#[derive(Default)]
pub struct FindConfig {
    /// 只留完全匹配（cost 0 且无变换）
    pub is_strict: bool,
    /// 指定根音（pianoKeyId）；None = 不限
    pub root_note_location: Option<i32>,
    /// "" | "pcset"
    pub fallback: String,
}

/// 单条和弦读法
pub struct ChordReading {
    pub entry: &'static HashEntry,
    pub chord_name: String,
    pub is_exact: bool,
    pub is_root_position: bool,
}

/// findChord 输出：和弦读法或 pcset 降级
pub enum FindResult {
    Chord(ChordReading),
    Pcset(PcsetResult),
}

/// findByScaleHash 选项
#[derive(Default)]
pub struct ScaleHashOptions {
    /// 命中 scaleModeId 或 aliasModeIds 任一
    pub scale_mode_ids: Vec<&'static str>,
    /// 排除以该 pianoKeyId 为根音的读法
    pub exclude_as_root: Option<i32>,
}

/// 单条调式读法（惰性 Scale getter 待 scale 模块移植后补充）
pub struct ScaleHashReading {
    pub entry: &'static ScaleHashEntry,
    pub scale_name: String,
}

impl ScaleHashReading {
    /// 惰性 Scale getter 回填：从读法条目构造 Scale 实例。
    pub fn scale(&self) -> Result<crate::scale::Scale, String> {
        crate::scale::Scale::new(
            self.entry.root_piano_key_id as i32,
            self.entry.scale_mode_id,
        )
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

/// cost===0 且无 transform
pub fn is_exact_entry(e: &HashEntry) -> bool {
    e.cost == 0.0 && e.transform.is_empty()
}

/// set 条目 = 符号·中文名；chord 条目 = 符号+formulaId
pub fn chord_name_of(e: &HashEntry) -> String {
    if !e.is_chord_formula {
        format!("{}·{}", e.piano_key_symbol_root, e.cn_name)
    } else {
        format!("{}{}", e.piano_key_symbol_root, e.formula_id)
    }
}

fn midi_list_to_piano_keys(midi_list: &[i32]) -> Result<Vec<i32>, String> {
    if midi_list.len() < 3 {
        return Err("Input must contain at least 3 notes.".to_string());
    }
    let mut sorted = midi_list.to_vec();
    sorted.sort_unstable();
    let mut uniq: Vec<i32> = Vec::new();
    for value in sorted {
        if uniq.last() != Some(&value) {
            uniq.push(value);
        }
    }
    if uniq.len() < 3 {
        return Err("Input must contain at least 3 unique notes.".to_string());
    }
    Ok(uniq.into_iter().map(|value| value.rem_euclid(12)).collect())
}

/// pianoKeyIds（可重复/乱序）→ 烘焙表条目；3~7 音之外为空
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

/// MIDI 列表 → 全部读法
pub fn find_chord(midi_list: &[i32], cfg: &FindConfig) -> Result<Vec<FindResult>, String> {
    let ids = midi_list_to_piano_keys(midi_list)?;
    let mut out: Vec<FindResult> = Vec::new();
    for entry in find_by_hash(&ids) {
        if cfg
            .root_note_location
            .is_some_and(|root| entry.piano_key_id_root as i32 != root)
        {
            continue;
        }
        if cfg.is_strict && !is_exact_entry(entry) {
            continue;
        }
        out.push(FindResult::Chord(ChordReading {
            entry,
            chord_name: chord_name_of(entry),
            is_exact: is_exact_entry(entry),
            is_root_position: cfg.root_note_location.is_some(),
        }));
    }
    if out.is_empty() && cfg.fallback == "pcset" && !cfg.is_strict {
        out.push(FindResult::Pcset(find_pcset(&ids)));
    }
    Ok(out)
}

/// set 条目 → SetEntity；chord 条目返回 None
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
            let mut ids = vec![e.piano_key_id_root as i32];
            for &off in s.offsets.iter() {
                ids.push((e.piano_key_id_root as i32 + off as i32) % 12);
            }
            ids.sort_unstable();
            ids.dedup();
            SetEntity {
                set_id: s.id,
                cn_name: s.cn_name,
                name: s.name,
                forte: s.forte,
                root: e.piano_key_id_root,
                symbol: e.piano_key_symbol_root,
                piano_key_ids: ids,
            }
        })
}

/// chord 条目 → Chord 实例（按 omit → sharp → flat → add 顺序回放变换）
pub fn restore_chord(e: &HashEntry) -> Option<Result<Chord, crate::chord::ChordError>> {
    if !e.is_chord_formula {
        return None;
    }
    let mut chord = match Chord::new(e.piano_key_id_root as i32, e.formula_id) {
        Ok(chord) => chord,
        Err(err) => return Some(Err(err)),
    };
    for (key, values) in e.transform.iter() {
        for &degree in values.iter() {
            match *key {
                "omit" => {
                    chord.set_omit(degree as i32);
                }
                "sharp" => {
                    if let Err(err) = chord.set(&format!("#{}", degree)) {
                        return Some(Err(err));
                    }
                }
                "flat" => {
                    if let Err(err) = chord.set(&format!("b{}", degree)) {
                        return Some(Err(err));
                    }
                }
                _ => {
                    if let Err(err) = chord.set(&degree.to_string()) {
                        return Some(Err(err));
                    }
                }
            }
        }
    }
    Some(Ok(chord))
}

/// 变换原子 → 显示串（omit5 ♯9 ♭13 add2，空格连接；括号由调用方加）
pub fn render_transform(transform: &[data::TransformKV]) -> String {
    let mut parts: Vec<String> = Vec::new();
    for (key, values) in transform.iter() {
        for &degree in values.iter() {
            match *key {
                "omit" => parts.push(format!("omit{}", degree)),
                "flat" => parts.push(format!("♭{}", degree)),
                "sharp" => parts.push(format!("♯{}", degree)),
                _ => parts.push(format!("add{}", degree)),
            }
        }
    }
    parts.join(" ")
}

/// 最低音 %12（空切片在类型层即拒绝）
pub fn get_bass_piano_key_id(midi_list: &[i32]) -> Result<i32, String> {
    if midi_list.is_empty() {
        return Err("Input must be a non-empty array.".to_string());
    }
    let min = *midi_list.iter().min().unwrap();
    Ok(((min % 12) + 12) % 12)
}

/// 低音 ≠ 读法根音（与 is_root_position 正交）
pub fn is_inversion(e: &HashEntry, midi_list: &[i32]) -> Result<bool, String> {
    Ok(get_bass_piano_key_id(midi_list)? != e.piano_key_id_root as i32)
}

/// 转位斜线记谱（如 "C/E"）；base 为空串时用默认基底
pub fn slash_display(e: &HashEntry, midi_list: &[i32], base: &str) -> Result<String, String> {
    let base_str = if base.is_empty() {
        match (&e.score_display, e.is_chord_formula) {
            (data::ScoreDisplay::Text(sd), true) => {
                format!("{}{}", e.piano_key_symbol_root, sd)
            }
            _ => chord_name_of(e),
        }
    } else {
        base.to_string()
    };
    let bass = get_bass_piano_key_id(midi_list)?;
    if bass == e.piano_key_id_root as i32 {
        return Ok(base_str);
    }
    Ok(format!(
        "{}/{}",
        base_str,
        crate::pianokey::SYMBOLS[bass as usize]
    ))
}

/// pianoKeyIds → 调式读法列表
pub fn find_by_scale_hash(
    piano_key_ids: &[i32],
    opts: Option<&ScaleHashOptions>,
) -> Vec<ScaleHashReading> {
    let uniq = keymask::sorted_unique_ids(piano_key_ids);
    let empty: Vec<&'static ScaleHashEntry> = Vec::new();
    let entries = scale_hash_map()
        .get(&keymask::key_mask_from_ids(&uniq))
        .cloned()
        .unwrap_or(empty);
    entries
        .into_iter()
        .filter(|entry| {
            if let Some(options) = opts {
                if !options.scale_mode_ids.is_empty() {
                    let hit = options.scale_mode_ids.iter().any(|wanted| {
                        entry.scale_mode_id == *wanted
                            || entry.alias_mode_ids.iter().any(|alias| alias == wanted)
                    });
                    if !hit {
                        return false;
                    }
                }
                if options
                    .exclude_as_root
                    .is_some_and(|excluded| entry.root_piano_key_id as i32 == excluded)
                {
                    return false;
                }
            }
            true
        })
        .map(|entry| ScaleHashReading {
            scale_name: format!("{}·{}", entry.root_piano_key_symbol, entry.cn_name),
            entry,
        })
        .collect()
}
