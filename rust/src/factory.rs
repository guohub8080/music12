//! 工厂四件套——音名快捷入口。
//!
//! 行为基准：typescript/factory/ 四件。get_note 的默认八度是 5
//! （TS 签名 octave = 5）；类构造默认是 4，两者刻意不同。

use crate::chord::Chord;
use crate::interval::{Interval, IntervalType};
use crate::note::Note;
use crate::scale::Scale;

fn is_step(s: &str) -> bool {
    matches!(s, "C" | "D" | "E" | "F" | "G" | "A" | "B")
}

/// 音名+变音+八度 → Note。step 自动 trim+大写。
pub fn get_note(step: &str, alter: i32, octave: i32) -> Result<Note, String> {
    let normalized_step = step.trim().to_uppercase();
    let normalized_step = normalized_step.as_str();
    if !is_step(normalized_step) {
        return Err("Invalid step.".to_string());
    }
    if alter.abs() > 2 {
        return Err("Invalid alter.".to_string());
    }
    Note::new(normalized_step, alter as i8, octave).map_err(|_| "invalid note".to_string())
}

/// TS getNote(step, alter) 的默认八度 5 变体。
pub fn get_note_default_octave(step: &str, alter: i32) -> Result<Note, String> {
    get_note(step, alter, 5)
}

/// 音名+变音+公式 ID → Chord（八度无意义，Chord 只用 pianoKeyId）。
pub fn get_chord(step: &str, alter: i32, chord_formula_id: &str) -> Result<Chord, String> {
    let root = get_note_default_octave(step, alter)?;
    Chord::new(root.piano_key_id() as i32, chord_formula_id).map_err(|error| error.to_string())
}

/// 音名+变音+调式 ID → Scale（mode 自动 trim+大写）。
pub fn get_scale(step: &str, alter: i32, mode: &str) -> Result<Scale, String> {
    let root = get_note_default_octave(step, alter)?;
    let mode = mode.trim().to_uppercase();
    Scale::new(root.piano_key_id() as i32, &mode)
}

/// 音程类型+度数 → Interval（type 自动 trim）。
pub fn get_interval(interval_type: &str, num: i32) -> Result<Interval, String> {
    let itype = IntervalType::parse(interval_type.trim())
        .ok_or_else(|| "Invalid interval type.".to_string())?;
    Interval::new(itype, num).map_err(|error| error.0)
}
