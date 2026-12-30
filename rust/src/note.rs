//! 音符（step + alter + octave → pianoKeyId / pitchValue）。
//!
//! 数据驱动：35 拼法表（NOTES）是唯一事实源，构造时按 (step, alter) 命中一行
//! `&'static NoteData`，派生字段全部来自表，零重复逻辑。

use crate::data::NOTES;
use crate::data::types::NoteData;
use crate::error::Music12Error;
use crate::interval::Interval;
use crate::pianokey;
use crate::radix::StepRadix;

/// 音符错误：step ∉ {C,D,E,F,G,A,B} 或 alter ∉ [-2,2]（表外拼法）。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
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
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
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

    /// 半音移动（镜像 TS `Note.semitoneMove`）：
    /// 优先选择 alter == 0 自然音；否则上行选升号、下行选降号。
    pub fn semitone_move(&self, move_step: i32) -> Result<Note, Music12Error> {
        if move_step == 0 {
            return Ok(*self);
        }
        let target_pitch = self.pitch_value() + move_step;
        let (actual_octave, target_pk) = pianokey::from_pitch_int(target_pitch);

        // 收集目标键位上 is_normal 且 |alter| <= 1 的拼写，按 PianoKey.getNotes 调整逻辑八度
        let candidates: Vec<Note> = NOTES
            .iter()
            .filter(|m| m.piano_key_id == target_pk && m.is_normal && m.alter.abs() <= 1)
            .map(|m| {
                // 保持 pitchValue == target_pitch: logic_octave * 12 + m.semitone == target_pitch
                let logic_octave = if m.semitone < 0 {
                    actual_octave + 1
                } else if m.semitone >= 12 {
                    actual_octave - 1
                } else {
                    actual_octave
                };
                Note {
                    octave: logic_octave,
                    meta: m,
                }
            })
            .collect();

        if let Some(nat) = candidates.iter().find(|n| n.alter() == 0) {
            return Ok(*nat);
        }
        if move_step > 0 {
            candidates
                .iter()
                .find(|n| n.alter() > 0)
                .copied()
                .ok_or_else(|| {
                    Music12Error::NotFound("No sharp note found at this location.".to_string())
                })
        } else {
            candidates
                .iter()
                .find(|n| n.alter() < 0)
                .copied()
                .ok_or_else(|| {
                    Music12Error::NotFound("No flat note found at this location.".to_string())
                })
        }
    }

    /// 按音程计算目标音符（镜像 TS `Note.getNoteByInterval`）。
    pub fn get_note_by_interval(
        &self,
        interval: &Interval,
        is_ascending: bool,
    ) -> Result<Note, Music12Error> {
        let base_step_radix = StepRadix::from_array_step(self.octave, self.step())?;
        let delta_steps = if is_ascending {
            interval.num - 1
        } else {
            -(interval.num - 1)
        };
        let target_step_radix = base_step_radix.add(delta_steps);

        let target_pitch = if is_ascending {
            self.pitch_value() + interval.semitone_gap
        } else {
            self.pitch_value() - interval.semitone_gap
        };
        let (_, target_pk) = pianokey::from_pitch_int(target_pitch);

        let hit = NOTES
            .iter()
            .find(|m| m.step == target_step_radix.step() && m.piano_key_id == target_pk)
            .ok_or_else(|| {
                Music12Error::NotFound("No matching note found for the given interval.".to_string())
            })?;

        Ok(Note {
            octave: target_step_radix.octave(),
            meta: hit,
        })
    }
}
