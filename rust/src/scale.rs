//! Scale — 调式类移植。
//!
//! 行为基准：typescript/Scale/cls/ScaleClass.ts(7 快照）。
//! 数据驱动：data::SCALE_INSTANCES（756 条烘焙实例，含拼写行）。

use crate::chord;
use crate::data::{self, ScaleModeData};
use crate::note::Note;

/// 本位字母半音位（alter 推导用：step+键位 → 变音）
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

/// 调式：根音钢琴键 + 调式 ID。
#[derive(Clone, Copy)]
pub struct Scale {
    root_piano_key_id: i32,
    scale_mode_id: &'static str,
    inst: &'static data::ScaleInstance,
}

impl Scale {
    pub fn new(root_piano_key_id: i32, scale_mode_id: &str) -> Result<Scale, String> {
        if !(0..=11).contains(&root_piano_key_id) {
            return Err("rootPianoKeyId must be between 0 and 11".to_string());
        }
        for inst in data::SCALE_INSTANCES {
            if inst.piano_key_id_root == root_piano_key_id
                && data::SCALE_MODES[inst.mode_idx].id == scale_mode_id
            {
                return Ok(Scale {
                    root_piano_key_id,
                    scale_mode_id: data::SCALE_MODES[inst.mode_idx].id,
                    inst,
                });
            }
        }
        Err(format!(
            "Scale not found: rootPianoKeyId={}, scaleModeId={}",
            root_piano_key_id, scale_mode_id
        ))
    }

    pub fn root_piano_key_id(&self) -> i32 {
        self.root_piano_key_id
    }
    pub fn scale_mode_id(&self) -> &'static str {
        self.scale_mode_id
    }
    pub fn instance(&self) -> &'static data::ScaleInstance {
        self.inst
    }
    pub fn mode(&self) -> &'static ScaleModeData {
        &data::SCALE_MODES[self.inst.mode_idx]
    }

    /// 按度数顺序（1-7）。
    pub fn piano_key_ids(&self) -> &'static [i32] {
        self.inst.piano_key_ids
    }

    /// 按音高排序。
    pub fn piano_key_ids_sorted(&self) -> &'static [i32] {
        self.inst.piano_key_ids_sorted
    }

    /// 中文名。
    pub fn mode_name(&self) -> &'static str {
        self.mode().cn_name
    }

    /// 调式类型（major/minor…）。
    pub fn scale_type(&self) -> &'static str {
        self.mode().itype
    }

    /// 度数(1-7)→键；None=缺度（五声）。
    pub fn degree_to_piano_key_id(&self, degree: i32) -> Option<i32> {
        if !(1..=7).contains(&degree) {
            return None;
        }
        let piano_key = self.inst.degree_to_piano_key_id[(degree - 1) as usize];
        if piano_key == -1 {
            None
        } else {
            Some(piano_key)
        }
    }

    /// 键(0-11)→度数；None=不在调内。
    pub fn piano_key_id_to_degree(&self, piano_key_id: i32) -> Option<i32> {
        if !(0..=11).contains(&piano_key_id) {
            return None;
        }
        let degree = self.inst.piano_key_id_to_degree[piano_key_id as usize];
        if degree == -1 { None } else { Some(degree) }
    }

    /// 度数(2-7)变音值；缺度返回 0（defaultTo 语义）。
    pub fn degree_alterations(&self, degree: i32) -> i32 {
        if !(1..=7).contains(&degree) {
            return 0;
        }
        let alteration = self.inst.degree_alterations[(degree - 1) as usize];
        if alteration == -1 { 0 } else { alteration }
    }

    /// 如 "C4,D4,E4,F4,G4,A4,B4"。
    pub fn simple_description(&self) -> String {
        self.inst
            .piano_key_ids
            .iter()
            .map(|&id| {
                chord::Chord::notes_by_piano_key_id(id, 4)
                    .first()
                    .map(|note| note.simple_description())
                    .unwrap_or_default()
            })
            .collect::<Vec<_>>()
            .join(",")
    }

    /// 度数 2-7 的变音值（缺度跳过，等价 TS values() 过滤 null）。
    fn alteration_values(&self) -> Vec<i32> {
        (2..=7)
            .map(|degree| self.inst.degree_alterations[(degree - 1) as usize])
            .filter(|&alteration| alteration != -1)
            .collect()
    }

    pub fn natural_notes_num(&self) -> usize {
        self.alteration_values()
            .iter()
            .filter(|&&alteration| alteration == 0)
            .count()
    }
    pub fn altered_notes_num(&self) -> usize {
        self.alteration_values()
            .iter()
            .filter(|&&alteration| alteration != 0)
            .count()
    }
    pub fn sharp_or_flat_notes_num(&self) -> usize {
        self.alteration_values()
            .iter()
            .filter(|&alteration| alteration.abs() == 1)
            .count()
    }
    pub fn double_sharp_or_flat_notes_num(&self) -> usize {
        self.alteration_values()
            .iter()
            .filter(|&alteration| alteration.abs() == 2)
            .count()
    }
    /// 所有音符都是变化音。
    pub fn is_tonic_replaced(&self) -> bool {
        self.altered_notes_num() == self.inst.piano_key_ids.len()
    }

    /// 键是否在调内。
    pub fn has_piano_key_id(&self, piano_key_id: i32) -> bool {
        self.piano_key_id_to_degree(piano_key_id).is_some()
    }

    /// 键→(度数, 变音)；不在调内 None。
    pub fn degree_and_alter(&self, piano_key_id: i32) -> Option<(i32, i32)> {
        self.piano_key_id_to_degree(piano_key_id)
            .map(|degree| (degree, self.degree_alterations(degree)))
    }

    /// 度数→键；缺度报错。
    pub fn piano_key_id_by_degree(&self, degree: i32) -> Result<i32, String> {
        self.degree_to_piano_key_id(degree)
            .ok_or_else(|| format!("Degree {} not found in scale", degree))
    }

    // ---- 拼写行（mtkit 对照三件套） ----

    fn find_spelling_row(
        &self,
        step: &str,
        alter: Option<i32>,
    ) -> Result<&'static data::ScaleSpellingRow, String> {
        let wanted = match alter {
            Some(a) => a,
            None => {
                let semi = semi_of_step(step).ok_or_else(|| format!("unknown step {:?}", step))?;
                let diff = (self.root_piano_key_id - semi + 12) % 12;
                if diff > 6 { diff - 12 } else { diff }
            }
        };
        for row in self.inst.scales {
            if row.tonic_step == step && row.tonic_alter == wanted {
                return Ok(row);
            }
        }
        let acc = if wanted > 0 {
            "\u{266f}".repeat(wanted as usize)
        } else {
            "\u{266d}".repeat((-wanted) as usize)
        };
        Err(format!(
            "Scale spelling {}{} not in baked instances (excluded at generation for \u{2265}3 double accidentals; an enharmonic root spelling exists \u{2014} try another step letter)",
            step, acc
        ))
    }

    /// 调号升降号代数和（直查烘焙拼写行）。
    pub fn get_alter_sum(&self, step: &str, alter: Option<i32>) -> Result<i32, String> {
        Ok(self.find_spelling_row(step, alter)?.alter_sum)
    }

    /// 升降号方向计数（不计重数）。
    pub fn get_alter_times_sum(&self, step: &str, alter: Option<i32>) -> Result<i32, String> {
        let row = self.find_spelling_row(step, alter)?;
        let mut sum = 0;
        for note in row.notes_map.iter().flatten() {
            if note.alter > 0 {
                sum += 1;
            } else if note.alter < 0 {
                sum -= 1;
            }
        }
        Ok(sum)
    }

    /// 等音替换建议（全部音带变音时返回兄弟拼写根音）。
    pub fn get_equal_root_note(&self, step: &str, alter: Option<i32>) -> Result<Note, String> {
        let row = self.find_spelling_row(step, alter)?;
        if !row.is_tonic_enharmonic {
            return Note::new(row.tonic_step, row.tonic_alter as i8, 4)
                .map_err(|_| "invalid note".to_string());
        }
        for sibling in self.inst.scales {
            if !std::ptr::eq(sibling, row) {
                return Note::new(sibling.tonic_step, sibling.tonic_alter as i8, 4)
                    .map_err(|_| "invalid note".to_string());
            }
        }
        Note::new(row.tonic_step, row.tonic_alter as i8, 4).map_err(|_| "invalid note".to_string())
    }

    // ---- 顺阶和弦 ----

    fn degree_chord(
        &self,
        scale_degree: i32,
        seventh: bool,
    ) -> Result<Vec<crate::find::FindResult>, String> {
        if !(1..=7).contains(&scale_degree) {
            return Err("scaleDegree must be between 1 and 7".to_string());
        }
        let ids = self.inst.piano_key_ids;
        let key_count = ids.len() as i32;
        let at = |offset: i32| ids[((scale_degree - 1 + offset) % key_count) as usize];
        let mut picks = vec![at(0), at(2), at(4)];
        if seventh {
            picks.push(at(6));
        }
        let results = crate::find::find_chord(&picks, &Default::default())?;
        let root_key_id = at(0);
        let mut chords: Vec<_> = results
            .into_iter()
            .filter(|result| matches!(result, crate::find::FindResult::Chord(_)))
            .collect();
        chords.sort_by_key(|result| {
            let root = match result {
                crate::find::FindResult::Chord(c) => c.entry.piano_key_id_root as i32,
                _ => -1,
            };
            if root == root_key_id { 0 } else { 1 }
        });
        Ok(chords)
    }

    /// 该级顺阶三和弦（根音优先排序）。
    pub fn scale_degree_chord3(
        &self,
        scale_degree: i32,
    ) -> Result<Vec<crate::find::FindResult>, String> {
        self.degree_chord(scale_degree, false)
    }

    /// 该级顺阶七和弦（根音优先排序）。
    pub fn scale_degree_chord7(
        &self,
        scale_degree: i32,
    ) -> Result<Vec<crate::find::FindResult>, String> {
        self.degree_chord(scale_degree, true)
    }

    fn degree_chord_names(&self, seventh: bool) -> Result<Vec<String>, String> {
        let mut out = Vec::new();
        for degree in 1..=7 {
            let root_piano_key_id = match self.degree_to_piano_key_id(degree) {
                Some(piano_key_id) => piano_key_id,
                None => continue,
            };
            let results = if seventh {
                self.scale_degree_chord7(degree)?
            } else {
                self.scale_degree_chord3(degree)?
            };
            for result in results {
                if let crate::find::FindResult::Chord(chord_reading) = result
                    && chord_reading.entry.piano_key_id_root as i32 == root_piano_key_id
                {
                    out.push(chord_reading.chord_name.clone());
                    break;
                }
            }
        }
        Ok(out)
    }

    /// 顺阶三和弦名列表（缺度跳过）。
    pub fn chord3_of_degrees_list(&self) -> Result<Vec<String>, String> {
        self.degree_chord_names(false)
    }

    /// 顺阶七和弦名列表（缺度跳过）。
    pub fn chord7_of_degrees_list(&self) -> Result<Vec<String>, String> {
        self.degree_chord_names(true)
    }

    // ---- Note 查询 ----

    /// 根音全部常用拼法。
    pub fn root_notes(&self) -> Vec<Note> {
        chord::Chord::notes_by_piano_key_id(self.root_piano_key_id, 4)
    }

    /// 该度数全部常用拼法；缺度报错。
    pub fn note_by_degree(&self, degree: i32) -> Result<Vec<Note>, String> {
        let piano_key_id = self.piano_key_id_by_degree(degree)?;
        Ok(chord::Chord::notes_by_piano_key_id(piano_key_id, 4))
    }

    /// 音级数（可跨八度）→键+八度；缺度 None（TS null）。
    /// 复刻 JS ((num-1)%7)+1 的截断余数语义与 Math.floor。
    pub fn note_by_interval_num(&self, num: i32) -> Option<(i32, i32)> {
        // JS: normalized = ((num-1) % 7) + 1，% 为截断余数（负数得负）；Rust % 同为截断
        let rem = (num - 1) % 7;
        let normalized = rem + 1;
        if !(1..=7).contains(&normalized) {
            return None;
        }
        let piano_key_id = self.degree_to_piano_key_id(normalized)?;
        let octave_offset = ((num - 1) as f64 / 7.0).floor() as i32;
        let total = piano_key_id + octave_offset * 12;
        Some((total.rem_euclid(12), total.div_euclid(12)))
    }
}

// ---- 调式 key 工具（modeMetaMap 移植） ----

const ABBR_ALIAS: &[(&str, &str)] = &[
    ("MAJ", "NATURAL_MAJOR"),
    ("ION", "NATURAL_MAJOR"),
    ("DOR", "DORIAN"),
    ("PHR", "PHRYGIAN"),
    ("LYD", "LYDIAN"),
    ("MLY", "MIXOLYDIAN"),
    ("MIN", "NATURAL_MINOR"),
    ("AEO", "NATURAL_MINOR"),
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

/// 全称或缩写别名 → 调式 ID。
pub fn resolve_mode_key(mode_key: &str) -> Result<&'static str, String> {
    for mode in data::SCALE_MODES {
        if mode.id == mode_key {
            return Ok(mode.id);
        }
    }
    for &(abbr, full) in ABBR_ALIAS {
        if abbr == mode_key {
            return Ok(full);
        }
    }
    Err(format!("Invalid modeKey: {:?}.", mode_key))
}

fn mode_by_id(id: &str) -> Option<&'static ScaleModeData> {
    data::SCALE_MODES.iter().find(|mode| mode.id == id)
}

/// 调式中文名。
pub fn mode_name_by_mode_key(mode_key: &str) -> Result<&'static str, String> {
    Ok(mode_by_id(resolve_mode_key(mode_key)?)
        .ok_or_else(|| format!("Scale mode not found: {}", mode_key))?
        .cn_name)
}

/// 调式类型。
pub fn mode_type_by_mode_key(mode_key: &str) -> Result<&'static str, String> {
    Ok(mode_by_id(resolve_mode_key(mode_key)?)
        .ok_or_else(|| format!("Scale mode not found: {}", mode_key))?
        .itype)
}

/// 该调式在全部 12 根音上的实例（未知 ID 报错）。
pub fn scale_mode_meta_by_id(
    scale_mode_id: &str,
) -> Result<Vec<&'static data::ScaleInstance>, String> {
    let out: Vec<_> = data::SCALE_INSTANCES
        .iter()
        .filter(|inst| data::SCALE_MODES[inst.mode_idx].id == scale_mode_id)
        .collect();
    if out.is_empty() {
        return Err(format!("Scale mode not found: {}", scale_mode_id));
    }
    Ok(out)
}
