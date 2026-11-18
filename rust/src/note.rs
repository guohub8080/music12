//! 音符（step + alter + octave → pianoKeyId / pitchValue）。
//!
//! 数据驱动：35 拼法表（NOTES）是唯一事实源，构造时按 (step, alter) 命中一行
//! `&'static NoteData`，派生字段全部来自表，零重复逻辑。

use crate::data::NOTES;
use crate::data::types::NoteData;

/// 音符错误：step ∉ {C,D,E,F,G,A,B} 或 alter ∉ [-2,2]（表外拼法）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct InvalidNote;

impl std::fmt::Display for InvalidNote {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(
            f,
            "note: invalid step/alter (step ∈ C D E F G A B, alter ∈ [-2,2])"
        )
    }
}
impl std::error::Error for InvalidNote {}

/// 具有绝对音高的音符。`octave` 为逻辑八度；`meta` 为拼法表命中行。
pub struct Note {
    pub octave: i32,
    pub meta: &'static NoteData,
}

impl Note {
    /// 构造音符（TS: new Note(step, alter, octave)）。
    pub fn new(step: &str, alter: i8, octave: i32) -> Result<Note, InvalidNote> {
        NOTES
            .iter()
            .find(|meta| meta.step == step && meta.alter == alter)
            .map(|meta| Note { octave, meta })
            .ok_or(InvalidNote)
    }

    pub fn step(&self) -> &'static str {
        self.meta.step
    }
    pub fn alter(&self) -> i8 {
        self.meta.alter
    }
    pub fn art_name(&self) -> &'static str {
        self.meta.art_name
    }
    pub fn math_name(&self) -> &'static str {
        self.meta.math_name
    }
    pub fn fifth_value(&self) -> i8 {
        self.meta.fifth_value
    }
    pub fn is_normal(&self) -> bool {
        self.meta.is_normal
    }
    pub fn is_black(&self) -> bool {
        self.meta.is_black
    }
    pub fn piano_key_id(&self) -> u8 {
        self.meta.piano_key_id
    }
    pub fn semitone(&self) -> i8 {
        self.meta.semitone
    }
    pub fn step_id(&self) -> u8 {
        self.meta.step_id
    }
    pub fn piano_key_symbol(&self) -> &'static str {
        self.meta.piano_key_symbol
    }

    /// 绝对音高 = 逻辑八度 × 12 + 原始半音（C4=48）。
    /// 正向非单射：C♭4 → 47 ≡ B3；B♯3 → 48 ≡ C4。反向用 [`crate::pianokey::from_pitch_int`]。
    pub fn pitch_value(&self) -> i32 {
        self.octave * 12 + self.meta.semitone as i32
    }

    /// 简洁描述（如 "C♯4"）。
    pub fn simple_description(&self) -> String {
        format!("{}{}", self.art_name(), self.octave)
    }
}
