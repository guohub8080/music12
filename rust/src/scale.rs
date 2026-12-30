//! Scale — v6.0 音阶三层架构（第二层客观琴键实时合成 + 第三层 `ScaleSpelling`，spec/05 §1–§10）。
//!
//! - 彻底零 `gen_scale_instances` 依赖：由第一层 45 唯一 `ScaleModeData` 纯模 12 加法与位旋转实时合成。
//! - 五线谱音名拼写、变音统计与最佳实用调号统一归位至第三层 `get_spellings` / `get_preferred_spelling` / `get_spelling`。

use std::cmp::Ordering;

use crate::data::{self, ScaleModeData, ScaleProfileData};
use crate::error::Music12Error;
use crate::find::{ChordReading, FindConfig, FindResult, find_chord};
use crate::keymask;
use crate::scalemode::{resolve_scale_mode_id, resolve_scale_profile_id};

/// 本位字母半音位（alter 推导用：step + 键位 → 变音）
pub fn semi_of_step(step: &str) -> Option<i32> {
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

/// 第二层客观琴键音阶实例（纯 `pianoKeyId` 域，零实例大表依赖）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct Scale {
    pub root_piano_key_id: u8,
    mode_idx: usize,
    profile_idx: usize,
    piano_key_ids: Vec<u8>,
    piano_key_ids_sorted: Vec<u8>,
    key_mask: u16,
    degree_to_piano_key_id: [Option<u8>; 7],
    piano_key_id_to_degree: [Option<u8>; 12],
}

impl Scale {
    /// 构造音阶（spec/05 §2）：兼容 45 唯一结构 ID、63 文化档案 ID 与古典上下行便利别名。
    pub fn new(root_piano_key_id: u8, mode_or_profile_id: &str) -> Result<Scale, Music12Error> {
        if root_piano_key_id > 11 {
            return Err(Music12Error::InvalidInput(
                "rootPianoKeyId must be between 0 and 11".to_string(),
            ));
        }

        let canonical_mode_id = resolve_scale_mode_id(mode_or_profile_id)?;
        let active_profile_id = resolve_scale_profile_id(mode_or_profile_id)?;

        let mode_idx = data::SCALE_MODES
            .iter()
            .position(|m| m.id == canonical_mode_id)
            .ok_or_else(|| {
                Music12Error::NotFound(format!("ScaleMode not found: {}", mode_or_profile_id))
            })?;
        let profile_idx = data::SCALE_PROFILES
            .iter()
            .position(|p| p.profile_id == active_profile_id)
            .ok_or_else(|| {
                Music12Error::NotFound(format!("ScaleProfile not found: {}", active_profile_id))
            })?;

        let mode = &data::SCALE_MODES[mode_idx];
        let mut ids = Vec::with_capacity(mode.notes_num as usize);
        let mut d2pk = [None; 7];
        let mut pk2d = [None; 12];

        for d in 1u8..=7 {
            if let Some(semi) = mode.degree_semitones[(d - 1) as usize] {
                let pk = (root_piano_key_id + semi) % 12;
                ids.push(pk);
                d2pk[(d - 1) as usize] = Some(pk);
                pk2d[pk as usize] = Some(d);
            }
        }

        let mut sorted = ids.clone();
        sorted.sort_unstable();
        let key_mask = keymask::rotate(mode.base_key_mask, root_piano_key_id as i32);

        Ok(Scale {
            root_piano_key_id,
            mode_idx,
            profile_idx,
            piano_key_ids: ids,
            piano_key_ids_sorted: sorted,
            key_mask,
            degree_to_piano_key_id: d2pk,
            piano_key_id_to_degree: pk2d,
        })
    }

    // ==================== 第二层客观琴键与元数据属性 ====================

    pub fn root_piano_key_id(&self) -> u8 {
        self.root_piano_key_id
    }

    /// 恒为 45 个唯一客观音程结构 ID 之一。
    pub fn scale_mode_id(&self) -> &'static str {
        data::SCALE_MODES[self.mode_idx].id
    }

    /// 当前激活档案 ID（63 个之一）。
    pub fn profile_id(&self) -> &'static str {
        data::SCALE_PROFILES[self.profile_idx].profile_id
    }

    /// 第一层调式半音模板元数据。
    pub fn mode(&self) -> &'static ScaleModeData {
        &data::SCALE_MODES[self.mode_idx]
    }

    /// 当前激活的文化与音级角色档案卡。
    pub fn profile(&self) -> &'static ScaleProfileData {
        &data::SCALE_PROFILES[self.profile_idx]
    }

    /// 该结构名下全部 1:N 文化与音级角色档案卡（主档案排首）。
    pub fn profiles(&self) -> Vec<&'static ScaleProfileData> {
        let mode = self.mode();
        let mut out = Vec::with_capacity(mode.profile_ids.len());
        for &pid in mode.profile_ids {
            if let Some(p) = data::SCALE_PROFILES.iter().find(|p| p.profile_id == pid) {
                out.push(p);
            }
        }
        out
    }

    /// 当前激活档案中文/通用名。
    pub fn mode_name(&self) -> &'static str {
        self.profile().cn_name
    }

    /// 一级主和弦性质（`major` | `minor` | `halfdim7` | `dim7`）。
    pub fn tonic_quality(&self) -> &'static str {
        self.mode().tonic_quality
    }

    /// 度数序紧凑键集（五声 5 个 / 六声 6 个 / 七声 7 个）。
    pub fn piano_key_ids(&self) -> &[u8] {
        &self.piano_key_ids
    }

    /// 音高类数值升序键集。
    pub fn piano_key_ids_sorted(&self) -> &[u8] {
        &self.piano_key_ids_sorted
    }

    /// 12-bit 键位掩码 `rotate(mode.base_key_mask, root_piano_key_id)`。
    pub fn key_mask(&self) -> u16 {
        self.key_mask
    }

    /// 1–7 度 → 琴键 `0–11`（槽 `d - 1`，缺度为 `None`）。
    pub fn degree_to_piano_key_id(&self) -> [Option<u8>; 7] {
        self.degree_to_piano_key_id
    }

    /// 琴键 `0–11` → 1–7 度（非调内键为 `None`）。
    pub fn piano_key_id_to_degree(&self) -> [Option<u8>; 12] {
        self.piano_key_id_to_degree
    }

    /// 1–7 度相对自然大调同度的半音差（槽 0 恒 `Some(0)`，缺度为 `None`）。
    pub fn degree_alterations(&self) -> [Option<i8>; 7] {
        self.mode().degree_alterations
    }

    // ==================== 第二层度数与键位查询 ====================

    /// 检查指定钢琴键是否在调内。
    pub fn has_piano_key_id(&self, piano_key_id: u8) -> bool {
        (piano_key_id as usize) < 12 && self.piano_key_id_to_degree[piano_key_id as usize].is_some()
    }

    /// 获取指定钢琴键在调式中的级数（1–7），调外返回 `None`。
    pub fn get_degree_by_piano_key_id(&self, piano_key_id: u8) -> Option<u8> {
        if piano_key_id > 11 {
            return None;
        }
        self.piano_key_id_to_degree[piano_key_id as usize]
    }

    /// 获取指定钢琴键的 `(degree, alter)`（相对自然大调同度半音差），调外返回 `None`。
    pub fn get_degree_and_alter(&self, piano_key_id: u8) -> Option<(u8, i8)> {
        let deg = self.get_degree_by_piano_key_id(piano_key_id)?;
        let alt = self.get_alter_by_degree(deg);
        Some((deg, alt))
    }

    /// 获取指定级数的钢琴键 ID（1–7）；缺度或越界返回 `Err`。
    pub fn get_piano_key_id_by_degree(&self, degree: u8) -> Result<u8, Music12Error> {
        if (1..=7).contains(&degree)
            && let Some(pk) = self.degree_to_piano_key_id[(degree - 1) as usize]
        {
            return Ok(pk);
        }
        Err(Music12Error::NotFound(format!(
            "Degree {} not found in scale",
            degree
        )))
    }

    /// 获取指定级数相对自然大调同度的半音差，缺度或越界返回 `0`。
    pub fn get_alter_by_degree(&self, degree: u8) -> i8 {
        if !(1..=7).contains(&degree) {
            return 0;
        }
        self.mode().degree_alterations[(degree - 1) as usize].unwrap_or(0)
    }

    /// 按度数（支持跨八度复音程，如 `9`）取第二层 `(piano_key_id, octave)`；缺度返回 `None`。
    pub fn get_note_by_interval_num(&self, num: i32) -> Option<(u8, i32)> {
        let normalized_degree = (num - 1).rem_euclid(7) + 1;
        let octave_offset = (num - 1).div_euclid(7);
        let pk = self.degree_to_piano_key_id[(normalized_degree - 1) as usize]?;
        Some((pk, octave_offset))
    }

    // ==================== 顺阶和弦（递增 MIDI，spec/05 §6） ====================

    fn degree_chord(
        &self,
        scale_degree: u8,
        seventh: bool,
    ) -> Result<Vec<ChordReading>, Music12Error> {
        if !(1..=7).contains(&scale_degree) {
            return Err(Music12Error::InvalidInput(
                "scaleDegree must be between 1 and 7".to_string(),
            ));
        }
        let root_key =
            self.degree_to_piano_key_id[(scale_degree - 1) as usize].ok_or_else(|| {
                Music12Error::NotFound(format!("Degree {} not found in scale", scale_degree))
            })?;

        let ids = &self.piano_key_ids;
        let start_idx = ids.iter().position(|&pk| pk == root_key).ok_or_else(|| {
            Music12Error::NotFound(format!("Degree {} not found in scale", scale_degree))
        })?;
        let n = ids.len();
        let mut key_ids = vec![
            ids[start_idx],
            ids[(start_idx + 2) % n],
            ids[(start_idx + 4) % n],
        ];
        if seventh {
            key_ids.push(ids[(start_idx + 6) % n]);
        }

        let root_i32 = root_key as i32;
        let midi_list: Vec<i32> = key_ids
            .into_iter()
            .map(|pk| root_i32 + 48 + ((pk as i32 - root_i32 + 12) % 12))
            .collect();

        let results = find_chord(&midi_list, &FindConfig::default())?;
        let mut chords: Vec<ChordReading> = results
            .into_iter()
            .filter_map(|r| match r {
                FindResult::Chord(c) => Some(c),
                FindResult::Pcset(_) => None,
            })
            .collect();

        chords.sort_by_key(|c| if c.is_root_position { 0u8 } else { 1u8 });
        Ok(chords)
    }

    /// 该级顺阶三和弦（向上递增 MIDI 调用 `find_chord`，原位读法排前）。
    pub fn get_scale_degree_chord3(
        &self,
        scale_degree: u8,
    ) -> Result<Vec<ChordReading>, Music12Error> {
        self.degree_chord(scale_degree, false)
    }

    /// 该级顺阶七和弦（向上递增 MIDI 调用 `find_chord`，原位读法排前）。
    pub fn get_scale_degree_chord7(
        &self,
        scale_degree: u8,
    ) -> Result<Vec<ChordReading>, Music12Error> {
        self.degree_chord(scale_degree, true)
    }

    fn degree_chord_names(&self, seventh: bool) -> Result<Vec<String>, Music12Error> {
        let mut out = Vec::new();
        for degree in 1u8..=7 {
            let Some(root_key) = self.degree_to_piano_key_id[(degree - 1) as usize] else {
                continue;
            };
            let results = if seventh {
                self.get_scale_degree_chord7(degree)?
            } else {
                self.get_scale_degree_chord3(degree)?
            };
            if let Some(first) = results
                .into_iter()
                .find(|r| r.root_piano_key_id == root_key)
            {
                out.push(first.chord_name);
            }
        }
        Ok(out)
    }

    /// 顺阶三和弦全列表（1–7 级，每级取根音等于该级键位的首读法 `chord_name`；缺度跳过）。
    pub fn chord3_of_degrees_list(&self) -> Result<Vec<String>, Music12Error> {
        self.degree_chord_names(false)
    }

    /// 顺阶七和弦全列表（1–7 级，每级取根音等于该级键位的首读法 `chord_name`；缺度跳过）。
    pub fn chord7_of_degrees_list(&self) -> Result<Vec<String>, Music12Error> {
        self.degree_chord_names(true)
    }

    // ==================== 第三层：五线谱音名拼写（ScaleSpelling） ====================

    /// 枚举当前 `root_piano_key_id` 下全部 21 个 `|root_alter| <= 1` 候选根音拼写，
    /// 剔除 `|alter| >= 3` 方案，以 `is_normal` 标准根音为第 0 排序键按最简序排列。
    pub fn get_spellings(&self) -> Vec<ScaleSpelling> {
        compute_scale_spellings(self.mode(), self.root_piano_key_id)
    }

    /// 返回最实用的首选五线谱音阶拼写（同级打平时按 `prefer` 决胜，默认 `"flat"`）。
    pub fn get_preferred_spelling(&self, prefer: Option<&str>) -> ScaleSpelling {
        let spellings = self.get_spellings();
        let pref = prefer.unwrap_or("flat");
        select_preferred_scale_spelling(self.root_piano_key_id, spellings, pref)
    }

    /// 指定根音音名获取第三层拼写（接受全部 35 个 `|root_alter| <= 2` 根音）；
    /// 键位不符或任一度需 `|alter| >= 3` 时返回 `Err(Music12Error::TheoreticalKey(...))` 并附同键合法等音建议。
    pub fn get_spelling(
        &self,
        step: &str,
        alter: Option<i8>,
    ) -> Result<ScaleSpelling, Music12Error> {
        let spellings = self.get_spellings();
        compute_scale_spelling_for_root(
            self.mode(),
            self.root_piano_key_id,
            &spellings,
            step,
            alter,
        )
    }
}

// ==================== 第三层 ScaleSpelling 实现（spec/05 §4） ====================

/// 第三层音阶单度数五线谱音名。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ScaleDegreeNote {
    pub degree: u8,
    pub step: String,
    pub alter: i8,
    pub piano_key_id: u8,
}

/// 第三层音阶完整五线谱拼写、变音统计与最佳实用调号（spec/05 §4.2）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ScaleSpelling {
    pub root_step: String,
    pub root_alter: i8,
    /// 1–7 度具体五线谱音名（槽 `d - 1`，缺度为 `None`）。
    pub degree_notes: [Option<ScaleDegreeNote>; 7],
    /// 非空度按度数升序的音名列表。
    pub notes: Vec<ScaleDegreeNote>,
    pub natural_notes_num: usize,
    pub altered_notes_num: usize,
    pub single_altered_num: usize,
    pub double_altered_num: usize,
    pub alter_sum: i32,
    pub alter_direction_sum: i32,
    pub abs_alter_sum: i32,
    pub key_signature: i8,
    pub accidentals: Vec<(String, i8)>,
    pub is_theoretical: bool,
    pub enharmonic_root: Option<(String, i8)>,
}

const LETTERS: [&str; 7] = ["C", "D", "E", "F", "G", "A", "B"];
const SHARP_ORDER: [&str; 7] = ["F", "C", "G", "D", "A", "E", "B"];
const FLAT_ORDER: [&str; 7] = ["B", "E", "A", "D", "G", "C", "F"];

fn fifths_pos(step: &str) -> i32 {
    match step {
        "F" => -1,
        "C" => 0,
        "G" => 1,
        "D" => 2,
        "A" => 3,
        "E" => 4,
        "B" => 5,
        _ => 0,
    }
}

fn letter_index(step: &str) -> usize {
    LETTERS.iter().position(|&l| l == step).unwrap_or(0)
}

fn is_white_key(pk: u8) -> bool {
    matches!(pk, 0 | 2 | 4 | 5 | 7 | 9 | 11)
}

fn is_normal_scale_root(root_piano_key_id: u8, root_alter: i8) -> bool {
    !(is_white_key(root_piano_key_id) && root_alter != 0) && root_alter.abs() <= 1
}

/// 21 个 `|root_alter| <= 1` 候选根音（17 常规根音 + 4 白键异名根音 `B♯/C♭/E♯/F♭`）。
fn scale_root_candidates(pk: u8) -> &'static [(&'static str, i8)] {
    match pk {
        0 => &[("C", 0), ("B", 1)],
        1 => &[("C", 1), ("D", -1)],
        2 => &[("D", 0)],
        3 => &[("D", 1), ("E", -1)],
        4 => &[("E", 0), ("F", -1)],
        5 => &[("F", 0), ("E", 1)],
        6 => &[("F", 1), ("G", -1)],
        7 => &[("G", 0)],
        8 => &[("G", 1), ("A", -1)],
        9 => &[("A", 0)],
        10 => &[("A", 1), ("B", -1)],
        11 => &[("B", 0), ("C", -1)],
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

fn sig_letter_alter(sig: i8, letter: &str) -> i8 {
    if sig > 0 {
        if SHARP_ORDER[..sig as usize].contains(&letter) {
            1
        } else {
            0
        }
    } else if sig < 0 {
        if FLAT_ORDER[..(-sig) as usize].contains(&letter) {
            -1
        } else {
            0
        }
    } else {
        0
    }
}

fn derive_scale_spelling_core(
    mode: &ScaleModeData,
    root_piano_key_id: u8,
    root_step: &str,
    root_alter: i8,
) -> Option<ScaleSpelling> {
    let root_step_idx = LETTERS.iter().position(|&l| l == root_step)?;
    let root_semi = semi_of_step(root_step)?;

    let mut degree_notes: [Option<ScaleDegreeNote>; 7] = Default::default();
    let mut notes = Vec::with_capacity(mode.notes_num as usize);
    let mut letter_alters: Vec<(&'static str, i8)> = Vec::with_capacity(mode.notes_num as usize);

    let mut natural_notes_num = 0usize;
    let mut altered_notes_num = 0usize;
    let mut single_altered_num = 0usize;
    let mut double_altered_num = 0usize;
    let mut alter_sum = 0i32;
    let mut alter_direction_sum = 0i32;
    let mut abs_alter_sum = 0i32;

    for d in 1u8..=7 {
        let Some(semi) = mode.degree_semitones[(d - 1) as usize] else {
            degree_notes[(d - 1) as usize] = None;
            continue;
        };
        let step = LETTERS[(root_step_idx + (d as usize) - 1) % 7];
        let step_semi = semi_of_step(step)?;
        let natural_dist = (step_semi - root_semi + 12) % 12;
        let raw_alter = (root_alter as i32) + (semi as i32) - natural_dist;
        if raw_alter.abs() >= 3 {
            return None;
        }
        let alter = raw_alter as i8;
        let piano_key_id = (root_piano_key_id + semi) % 12;
        let note_obj = ScaleDegreeNote {
            degree: d,
            step: step.to_string(),
            alter,
            piano_key_id,
        };
        degree_notes[(d - 1) as usize] = Some(note_obj.clone());
        notes.push(note_obj);
        letter_alters.push((step, alter));

        if alter == 0 {
            natural_notes_num += 1;
        } else {
            altered_notes_num += 1;
            let abs_a = alter.abs();
            if abs_a == 1 {
                single_altered_num += 1;
            } else if abs_a == 2 {
                double_altered_num += 1;
            }
            alter_sum += alter as i32;
            alter_direction_sum += if alter > 0 { 1 } else { -1 };
            abs_alter_sum += abs_a as i32;
        }
    }

    // 在 [-7, +7] 实用调号中找字母变音吻合度最高者（平手先取根音自身大调调号，再取偏离更少）
    let parent_sig = fifths_pos(root_step) + 7 * (root_alter as i32);
    let mut best_sig: i8 = 0;
    let mut best_agree: i32 = -1;
    let mut best_dev: i32 = i32::MAX;
    let mut best_is_parent = false;

    for sig in -7i8..=7 {
        let mut agree = 0i32;
        let mut dev = 0i32;
        for &(letter, a) in &letter_alters {
            if sig_letter_alter(sig, letter) == a {
                agree += 1;
            } else {
                dev += 1;
            }
        }
        let is_parent = (sig as i32) == parent_sig;
        if agree > best_agree
            || (agree == best_agree && is_parent && !best_is_parent)
            || (agree == best_agree && is_parent == best_is_parent && dev < best_dev)
        {
            best_sig = sig;
            best_agree = agree;
            best_dev = dev;
            best_is_parent = is_parent;
        }
    }

    let mut accidentals = Vec::new();
    for &(letter, a) in &letter_alters {
        if sig_letter_alter(best_sig, letter) != a {
            accidentals.push((letter.to_string(), a));
        }
    }

    let is_theoretical = double_altered_num > 0 || natural_notes_num == 0;

    Some(ScaleSpelling {
        root_step: root_step.to_string(),
        root_alter,
        degree_notes,
        notes,
        natural_notes_num,
        altered_notes_num,
        single_altered_num,
        double_altered_num,
        alter_sum,
        alter_direction_sum,
        abs_alter_sum,
        key_signature: best_sig,
        accidentals,
        is_theoretical,
        enharmonic_root: None,
    })
}

fn compare_scale_spellings(
    root_piano_key_id: u8,
    a: &ScaleSpelling,
    b: &ScaleSpelling,
) -> Ordering {
    let a_norm = if is_normal_scale_root(root_piano_key_id, a.root_alter) {
        0u8
    } else {
        1u8
    };
    let b_norm = if is_normal_scale_root(root_piano_key_id, b.root_alter) {
        0u8
    } else {
        1u8
    };
    a_norm
        .cmp(&b_norm)
        .then_with(|| a.double_altered_num.cmp(&b.double_altered_num))
        .then_with(|| a.abs_alter_sum.cmp(&b.abs_alter_sum))
        .then_with(|| a.altered_notes_num.cmp(&b.altered_notes_num))
        .then_with(|| {
            let a_flat = if a.alter_sum < 0 { 0u8 } else { 1u8 };
            let b_flat = if b.alter_sum < 0 { 0u8 } else { 1u8 };
            a_flat.cmp(&b_flat)
        })
        .then_with(|| letter_index(&a.root_step).cmp(&letter_index(&b.root_step)))
}

pub(crate) fn compute_scale_spellings(
    mode: &ScaleModeData,
    root_piano_key_id: u8,
) -> Vec<ScaleSpelling> {
    let mut valid = Vec::new();
    for &(step, alter) in scale_root_candidates(root_piano_key_id) {
        if let Some(sp) = derive_scale_spelling_core(mode, root_piano_key_id, step, alter) {
            valid.push(sp);
        }
    }
    valid.sort_by(|a, b| compare_scale_spellings(root_piano_key_id, a, b));

    if let Some(preferred) = valid.first().cloned() {
        for sp in &mut valid {
            if sp.is_theoretical
                && (preferred.root_step != sp.root_step || preferred.root_alter != sp.root_alter)
                && (!preferred.is_theoretical
                    || compare_scale_spellings(root_piano_key_id, &preferred, sp) == Ordering::Less)
            {
                sp.enharmonic_root = Some((preferred.root_step.clone(), preferred.root_alter));
            }
        }
    }

    valid
}

fn select_preferred_scale_spelling(
    root_piano_key_id: u8,
    spellings: Vec<ScaleSpelling>,
    prefer: &str,
) -> ScaleSpelling {
    if let Some(top) = spellings.first() {
        if prefer == "sharp" {
            let top_norm = is_normal_scale_root(root_piano_key_id, top.root_alter);
            if let Some(sharp_tie) = spellings.iter().find(|s| {
                is_normal_scale_root(root_piano_key_id, s.root_alter) == top_norm
                    && s.double_altered_num == top.double_altered_num
                    && s.abs_alter_sum == top.abs_alter_sum
                    && s.altered_notes_num == top.altered_notes_num
                    && s.alter_sum > 0
            }) {
                return sharp_tie.clone();
            }
        }
        return top.clone();
    }

    // 数学上不可达兜底（零 panic / 零 unwrap）
    let (step, alter) = scale_root_candidates(root_piano_key_id)
        .first()
        .copied()
        .unwrap_or(("C", 0));
    let root_note = ScaleDegreeNote {
        degree: 1,
        step: step.to_string(),
        alter,
        piano_key_id: root_piano_key_id,
    };
    let mut degree_notes: [Option<ScaleDegreeNote>; 7] = Default::default();
    degree_notes[0] = Some(root_note.clone());
    ScaleSpelling {
        root_step: step.to_string(),
        root_alter: alter,
        degree_notes,
        notes: vec![root_note],
        natural_notes_num: usize::from(alter == 0),
        altered_notes_num: usize::from(alter != 0),
        single_altered_num: usize::from(alter.abs() == 1),
        double_altered_num: usize::from(alter.abs() == 2),
        alter_sum: alter as i32,
        alter_direction_sum: alter.signum() as i32,
        abs_alter_sum: alter.abs() as i32,
        key_signature: 0,
        accidentals: Vec::new(),
        is_theoretical: alter != 0,
        enharmonic_root: None,
    }
}

fn compute_scale_spelling_for_root(
    mode: &ScaleModeData,
    root_piano_key_id: u8,
    spellings: &[ScaleSpelling],
    step: &str,
    alter: Option<i8>,
) -> Result<ScaleSpelling, Music12Error> {
    let step_base = semi_of_step(step)
        .ok_or_else(|| Music12Error::InvalidInput(format!("Invalid note step: {:?}.", step)))?;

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
        return Err(Music12Error::TheoreticalKey(format!(
            "Root spelling {} exceeds |alter| <= 2 for pianoKeyId={}{}",
            format_step_alter_text(step, wanted_alter.clamp(-127, 127) as i8),
            root_piano_key_id,
            suggest_suffix
        )));
    }
    let wanted_alter_i8 = wanted_alter as i8;

    let derived_key_id = (((step_base + wanted_alter) % 12) + 12) % 12;
    if derived_key_id != root_piano_key_id as i32 {
        return Err(Music12Error::InvalidInput(format!(
            "Root spelling {} (pianoKeyId={}) does not match scale rootPianoKeyId={}{}",
            format_step_alter_text(step, wanted_alter_i8),
            derived_key_id,
            root_piano_key_id,
            suggest_suffix
        )));
    }

    if let Some(cached) = spellings
        .iter()
        .find(|s| s.root_step == step && s.root_alter == wanted_alter_i8)
    {
        return Ok(cached.clone());
    }

    let mut derived = derive_scale_spelling_core(mode, root_piano_key_id, step, wanted_alter_i8)
        .ok_or_else(|| {
            Music12Error::TheoreticalKey(format!(
                "Scale spelling {} {} does not exist in Layer 3 (requires |alter| >= 3){}",
                format_step_alter_text(step, wanted_alter_i8),
                mode.id,
                suggest_suffix
            ))
        })?;

    if derived.is_theoretical
        && let Some(pref) = preferred
        && (pref.root_step != derived.root_step || pref.root_alter != derived.root_alter)
        && (!pref.is_theoretical
            || compare_scale_spellings(root_piano_key_id, pref, &derived) == Ordering::Less)
    {
        derived.enharmonic_root = Some((pref.root_step.clone(), pref.root_alter));
    }

    Ok(derived)
}

// ---- 调式 key 工具（modeMetaMap v6.0 移植） ----

const ABBR_ALIAS: &[(&str, &str)] = &[
    ("MAJ", "NATURAL_MAJOR"),
    ("ION", "IONIAN"),
    ("DOR", "DORIAN"),
    ("PHR", "PHRYGIAN"),
    ("LYD", "LYDIAN"),
    ("MLY", "MIXOLYDIAN"),
    ("MIN", "NATURAL_MINOR"),
    ("AEO", "AEOLIAN"),
    ("LOC", "LOCRIAN"),
    ("HMAJ", "HARMONIC_MAJOR"),
    ("MMAJ", "MELODIC_MAJOR_DESCENDING"),
    ("HMIN", "HARMONIC_MINOR"),
    ("MMIN", "MELODIC_MINOR_ASCENDING"),
    ("CG", "GONG"),
    ("CS", "SHANG"),
    ("CJ", "JUE"),
    ("CZ", "ZHI"),
    ("CY", "YU"),
];

/// 全称、63 档案 ID、上下行便利别名或缩写 → 档案 ID。
pub fn resolve_mode_key(mode_key: &str) -> Result<&'static str, Music12Error> {
    if let Ok(profile_id) = resolve_scale_profile_id(mode_key) {
        return Ok(profile_id);
    }
    for &(abbr, full) in ABBR_ALIAS {
        if abbr == mode_key {
            return Ok(full);
        }
    }
    Err(Music12Error::NotFound(format!(
        "Invalid modeKey: {:?}.",
        mode_key
    )))
}

/// 调式中文/通用名（按激活档案）。
pub fn mode_name_by_mode_key(mode_key: &str) -> Result<&'static str, Music12Error> {
    let profile_id = resolve_mode_key(mode_key)?;
    Ok(crate::scalemode::get_scale_profile_by_id(profile_id)?.cn_name)
}

/// 调式一级主和弦性质。
pub fn mode_type_by_mode_key(mode_key: &str) -> Result<&'static str, Music12Error> {
    let profile_id = resolve_mode_key(mode_key)?;
    Ok(crate::scalemode::get_scale_mode_meta_by_id(profile_id)?.tonic_quality)
}
