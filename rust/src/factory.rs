//! 工厂四件套——音名快捷入口（v6.0 对齐 typescript/factory/ + spec/04 §7 + spec/05 §9）。
//!
//! `get_note_default_octave` 默认八度 5；类构造默认 4。
//! `get_chord` 严格只接收 18 个原子功能骨架 `SkeletonId`。

use crate::chord::Chord;
use crate::chordformula::SkeletonId;
use crate::error::Music12Error;
use crate::interval::{Interval, IntervalType};
use crate::note::Note;
use crate::scale::Scale;

fn is_step(s: &str) -> bool {
    matches!(s, "C" | "D" | "E" | "F" | "G" | "A" | "B")
}

/// 音名+变音+八度 → Note。step 自动 trim+大写。
pub fn get_note(step: &str, alter: i32, octave: i32) -> Result<Note, Music12Error> {
    let normalized_step = step.trim().to_ascii_uppercase();
    let normalized_step = normalized_step.as_str();
    if !is_step(normalized_step) {
        return Err(Music12Error::InvalidInput("Invalid step.".to_string()));
    }
    if alter.abs() > 2 {
        return Err(Music12Error::InvalidInput("Invalid alter.".to_string()));
    }
    Ok(Note::new(normalized_step, alter as i8, octave)?)
}

/// TS `getNote(step, alter)` 的默认八度 5 变体。
pub fn get_note_default_octave(step: &str, alter: i32) -> Result<Note, Music12Error> {
    get_note(step, alter, 5)
}

/// 音名+变音+18 原子骨架 `SkeletonId` → `Chord`（对新建入口隐藏 97 预置词表）。
pub fn get_chord(step: &str, alter: i32, skeleton: SkeletonId) -> Result<Chord, Music12Error> {
    let root = get_note_default_octave(step, alter)?;
    Chord::new(root.piano_key_id(), skeleton)
}

/// 音名+变音+调式/档案 ID → `Scale`（自动 trim+大写，兼容 45 结构 ID / 63 档案 ID / 别名）。
pub fn get_scale(step: &str, alter: i32, mode_or_profile_id: &str) -> Result<Scale, Music12Error> {
    let root = get_note_default_octave(step, alter)?;
    let mode = mode_or_profile_id.trim().to_ascii_uppercase();
    Scale::new(root.piano_key_id(), &mode)
}

/// 音程类型+度数 → `Interval`（type 自动 trim）。
pub fn get_interval(interval_type: &str, num: i32) -> Result<Interval, Music12Error> {
    let itype = IntervalType::parse(interval_type.trim())
        .ok_or_else(|| Music12Error::InvalidInput("Invalid interval type.".to_string()))?;
    Ok(Interval::new(itype, num)?)
}
