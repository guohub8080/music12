//! Note 方法族——getNoteByPianoKeyId / getUpwardPianoKeyGap / normalizeOctave / 三个随机音符。
//! 与 typescript/Note/methods/ 对齐；随机源显式注入（Rng trait）保持纯计算可测，
//! 零第三方依赖（移植契约）。

use crate::data::types::NoteData;
use crate::error::Music12Error;
use crate::note::Note;

/// 随机源抽象——调用方注入（如测试用确定性实现，生产用任意 PRNG）。
pub trait Rng {
    /// 返回 [0, n) 内整数；n>0。
    fn below(&mut self, n: usize) -> usize;
}

/// xorshift64* — 内置最小确定性 PRNG（零依赖时的现成实现）。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct Xorshift64(u64);

impl Xorshift64 {
    pub fn new(seed: u64) -> Xorshift64 {
        Xorshift64(seed.wrapping_add(0x9E3779B97F4A7C15))
    }
}

impl Rng for Xorshift64 {
    fn below(&mut self, n: usize) -> usize {
        if n == 0 {
            return 0;
        }
        let mut state = self.0;
        state ^= state >> 12;
        state ^= state << 25;
        state ^= state >> 27;
        self.0 = state;
        let mixed = state.wrapping_mul(0x2545F4914F6CDD1D);
        (mixed >> 33) as usize % n
    }
}

/// getNoteByPianoKeyId 的配置。
#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ByPianoKeyIdConfig {
    /// 默认 4。
    pub octave: Option<i32>,
    /// 默认 false（只取 isNormal 最简表示）。
    pub is_complex_included: bool,
}

/// 按钢琴键取拼法数组（白键最简 1 个、黑键 2 个；is_complex_included 取全部等音）。
pub fn get_note_by_piano_key_id(
    piano_key_id: i32,
    config: &ByPianoKeyIdConfig,
) -> Result<Vec<Note>, Music12Error> {
    if !(0..=11).contains(&piano_key_id) {
        return Err(Music12Error::InvalidInput(
            "pianoKeyId must be between 0 and 11.".to_string(),
        ));
    }
    let octave = config.octave.unwrap_or(4);
    let mut out = Vec::new();
    for note_data in crate::data::NOTES.iter() {
        if note_data.piano_key_id as i32 != piano_key_id {
            continue;
        }
        if !config.is_complex_included && !note_data.is_normal {
            continue;
        }
        out.push(Note::new(note_data.step, note_data.alter, octave)?);
    }
    Ok(out)
}

/// 从 base 到 target 的向上半音距离（0-11）。
/// TS 用 Base12Radix：同八度差为负时跨八度重算（等价 +12）。
pub fn get_upward_piano_key_gap(base_piano_key_id: i32, target_piano_key_id: i32) -> i32 {
    let gap = target_piano_key_id - base_piano_key_id;
    if gap < 0 { 12 + gap } else { gap }
}

/// normalizeOctave 的输入：单值或数组（数组随机取一）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum OctaveChoice {
    Value(i32),
    List(Vec<i32>),
}

/// 八度参数规范化（数组走随机取一）。
pub fn normalize_octave(rng: &mut dyn Rng, octave: OctaveChoice) -> Result<i32, Music12Error> {
    match octave {
        OctaveChoice::Value(v) => Ok(v),
        OctaveChoice::List(list) => {
            if list.is_empty() {
                Err(Music12Error::InvalidInput(
                    "Octave array must not be empty.".to_string(),
                ))
            } else {
                Ok(list[rng.below(list.len())])
            }
        }
    }
}

/// 随机音符选项（默认：octave 4 / is_normal true）。
#[derive(Debug, Clone, Default, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct RandomNoteConfig {
    pub octave: Option<OctaveChoice>,
    pub is_normal: Option<bool>,
}

fn random_from(
    rng: &mut dyn Rng,
    filter: impl Fn(&'static NoteData) -> bool,
) -> Result<&'static NoteData, Music12Error> {
    let pool: Vec<&'static NoteData> = crate::data::NOTES
        .iter()
        .filter(|note_data| filter(note_data))
        .collect();
    if pool.is_empty() {
        return Err(Music12Error::NotFound(
            "Random note source exhausted (data corruption?)".to_string(),
        ));
    }
    Ok(pool[rng.below(pool.len())])
}

fn build_note(
    rng: &mut dyn Rng,
    note_data: &'static NoteData,
    cfg: &RandomNoteConfig,
) -> Result<Note, Music12Error> {
    let octave = match cfg.octave.clone() {
        Some(choice) => normalize_octave(rng, choice)?,
        None => 4,
    };
    Ok(Note::new(note_data.step, note_data.alter, octave)?)
}

/// 白键随机音符（is_normal=true 即 7 个自然音 alter===0）。
pub fn get_white_random_note(
    rng: &mut dyn Rng,
    cfg: &RandomNoteConfig,
) -> Result<Note, Music12Error> {
    let is_normal = cfg.is_normal.unwrap_or(true);
    let note_data = if is_normal {
        random_from(rng, |note_data| note_data.alter == 0)?
    } else {
        random_from(rng, |note_data| !note_data.is_black)?
    };
    build_note(rng, note_data, cfg)
}

/// 黑键随机音符（is_normal=true 即 5 个常用黑键）。
pub fn get_black_random_note(
    rng: &mut dyn Rng,
    cfg: &RandomNoteConfig,
) -> Result<Note, Music12Error> {
    let is_normal = cfg.is_normal.unwrap_or(true);
    let note_data = if is_normal {
        random_from(rng, |note_data| note_data.is_black && note_data.is_normal)?
    } else {
        random_from(rng, |note_data| note_data.is_black)?
    };
    build_note(rng, note_data, cfg)
}

/// 全部 35 拼法随机取一。
pub fn get_casual_random_note(
    rng: &mut dyn Rng,
    cfg: &RandomNoteConfig,
) -> Result<Note, Music12Error> {
    let note_data = random_from(rng, |_| true)?;
    build_note(rng, note_data, cfg)
}

/// 常用随机音符（黑白键都含，变化音不超过 1，isNormal 共 17 条）。
/// 镜像 TS getNormalRandomNote(options?: {octave})。
pub fn get_normal_random_note(
    rng: &mut dyn Rng,
    cfg: &RandomNoteConfig,
) -> Result<Note, Music12Error> {
    let note_data = random_from(rng, |note_data| note_data.is_normal)?;
    build_note(rng, note_data, cfg)
}
