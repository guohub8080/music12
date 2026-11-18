//! notes 家族——音符×调式查询，与 typescript/Find/notes/ 三件对齐。
//! 输入域：pianoKeyId(0-11)（非 MIDI）。

use crate::data::{self, ScaleInstance};

/// 音符在调式中的度数信息。
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub struct NoteDegree {
    pub piano_key_id: i32,
    pub degree: i32,
    pub alter: i32,
}

/// 音符组在调式中的匹配信息。
pub struct NotesInScale {
    pub note_degrees: Vec<NoteDegree>,
    pub instance: &'static ScaleInstance,
}

/// 单音在调式中的级数信息。
pub struct NoteDegreeInScale {
    pub degree: i32,
    pub alter: i32,
    pub instance: &'static ScaleInstance,
}

/// 度数位置约束（复音程 8-14 自动归一）。
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub struct DegreePositionConstraint {
    pub piano_key_id: i32,
    pub as_degree: i32,
}

/// findScaleByDegreePositions 返回的调式数据。
pub struct ScaleData {
    pub root_note_piano_key: i32,
    pub scale_mode_id: &'static str,
    pub notes_piano_key_list: &'static [i32],
    pub ordered_notes_piano_key_list: &'static [i32],
}

fn mode_id_of(inst: &ScaleInstance) -> &'static str {
    data::SCALE_MODES[inst.mode_idx].id
}

fn mode_allowed(inst: &ScaleInstance, ids: &[&str]) -> bool {
    ids.is_empty() || ids.contains(&mode_id_of(inst))
}

fn degree_alter_of(inst: &ScaleInstance, degree: i32) -> i32 {
    let alteration = inst.degree_alterations[(degree - 1) as usize];
    if alteration == -1 { 0 } else { alteration }
}

/// 查找一组音符共同属于哪些调式。note_degrees 按输入顺序。
pub fn find_notes_in_scales(
    note_piano_key_ids: &[i32],
    scale_mode_ids: &[&str],
) -> Vec<NotesInScale> {
    let mut out = Vec::new();
    for inst in data::SCALE_INSTANCES {
        if !mode_allowed(inst, scale_mode_ids) {
            continue;
        }
        let mut note_degrees = Vec::with_capacity(note_piano_key_ids.len());
        let mut all = true;
        for &piano_key_id in note_piano_key_ids {
            if !(0..=11).contains(&piano_key_id) {
                all = false;
                break;
            }
            let degree = inst.piano_key_id_to_degree[piano_key_id as usize];
            if degree == -1 {
                all = false;
                break;
            }
            note_degrees.push(NoteDegree {
                piano_key_id,
                degree,
                alter: degree_alter_of(inst, degree),
            });
        }
        if all {
            out.push(NotesInScale {
                note_degrees,
                instance: inst,
            });
        }
    }
    out
}

/// 一组音符是否全部属于指定调式。
pub fn are_notes_in_scale(
    note_piano_key_ids: &[i32],
    root_piano_key_id: i32,
    scale_mode_id: &str,
) -> bool {
    for inst in data::SCALE_INSTANCES {
        if inst.piano_key_id_root == root_piano_key_id && mode_id_of(inst) == scale_mode_id {
            return note_piano_key_ids.iter().all(|&pk| {
                (0..=11).contains(&pk) && inst.piano_key_id_to_degree[pk as usize] != -1
            });
        }
    }
    false
}

/// 单音在所有调式中的级数（自动排除该音为根音的调）。
pub fn find_note_degree_in_all_scales(
    piano_key_id: i32,
    scale_mode_ids: &[&str],
) -> Vec<NoteDegreeInScale> {
    let mut out = Vec::new();
    for inst in data::SCALE_INSTANCES {
        if !mode_allowed(inst, scale_mode_ids) {
            continue;
        }
        if inst.piano_key_id_root == piano_key_id {
            continue;
        }
        if !(0..=11).contains(&piano_key_id) {
            continue;
        }
        let degree = inst.piano_key_id_to_degree[piano_key_id as usize];
        if degree == -1 {
            continue;
        }
        out.push(NoteDegreeInScale {
            degree,
            alter: degree_alter_of(inst, degree),
            instance: inst,
        });
    }
    out
}

/// 单音在指定调式中的级数；不在调内返回 None。
pub fn find_note_degree_in_scale(
    piano_key_id: i32,
    root_piano_key_id: i32,
    scale_mode_id: &str,
) -> Option<i32> {
    for inst in data::SCALE_INSTANCES {
        if inst.piano_key_id_root == root_piano_key_id && mode_id_of(inst) == scale_mode_id {
            if !(0..=11).contains(&piano_key_id) {
                return None;
            }
            let degree = inst.piano_key_id_to_degree[piano_key_id as usize];
            return if degree == -1 { None } else { Some(degree) };
        }
    }
    None
}

/// 复音程归一（0/1→1；8-14→-7）。
fn normalize_degree(degree: i32) -> i32 {
    if degree == 0 || degree == 1 {
        return 1;
    }
    if (8..=14).contains(&degree) {
        return degree - 7;
    }
    degree
}

/// 度数位置约束查找调式：指定「度数位置」（根音是 C、三度是 E），
/// 而非仅音符组合（那是 find_notes_in_scales 的职责）。
pub fn find_scale_by_degree_positions(constraints: &[DegreePositionConstraint]) -> Vec<ScaleData> {
    if constraints.is_empty() {
        return vec![];
    }
    // TS 用 Record<number, number>：同度数后写覆盖先写
    let mut constraint_map: std::collections::HashMap<i32, i32> = std::collections::HashMap::new();
    for constraint in constraints {
        let degree = normalize_degree(constraint.as_degree);
        if (1..=7).contains(&degree) {
            constraint_map.insert(degree, constraint.piano_key_id);
        }
    }
    let mut out = Vec::new();
    for inst in data::SCALE_INSTANCES {
        let mut matched = true;
        for (&degree, &expected) in &constraint_map {
            // TS 语义：缺度在表里是 null，与任何期望值都不相等（含 -1 输入）
            let actual = inst.degree_to_piano_key_id[(degree - 1) as usize];
            if actual == -1 || actual != expected {
                matched = false;
                break;
            }
        }
        if matched {
            out.push(ScaleData {
                root_note_piano_key: inst.piano_key_id_root,
                scale_mode_id: mode_id_of(inst),
                notes_piano_key_list: inst.piano_key_ids,
                ordered_notes_piano_key_list: inst.piano_key_ids_sorted,
            });
        }
    }
    out
}
