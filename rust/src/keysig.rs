//! 调号域（key-signature）移植。
//!
//! 行为基准：typescript/KeySignature/methods/ 四件。概念裁决（用户2）：
//! 临时记号不存在——音符永远是 (step, alter)，本模块只管调号本身。

use crate::data::{self, FifthData};
use crate::error::Music12Error;

/// 本位字母的五度圈位
fn fifth_pos(step: &str) -> Option<i32> {
    match step {
        "C" => Some(0),
        "G" => Some(1),
        "D" => Some(2),
        "A" => Some(3),
        "E" => Some(4),
        "B" => Some(5),
        "F" => Some(-1),
        _ => None,
    }
}

/// 按圈位排列的字母序列（圈位 mod 7 → 字母）
const FIFTH_LETTERS: [&str; 7] = ["C", "G", "D", "A", "E", "B", "F"];

/// 等音枚举序（复刻 Object.keys 插入序）
const LETTER_ORDER: [&str; 7] = ["C", "D", "E", "F", "G", "A", "B"];

fn letter_semi(step: &str) -> Option<i32> {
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

/// 调主音：拼写 + 同名大调调号数（♯正♭负）。
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct KeyTonic {
    pub step: &'static str,
    pub alter: i32,
    pub stave_alters: i32,
}

/// 调号距离计算端点。
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct KeyPoint {
    pub step: &'static str,
    pub alter: i32,
}

fn pos_of(step: &str, alter: i32) -> Result<i32, Music12Error> {
    let base = fifth_pos(step)
        .ok_or_else(|| Music12Error::InvalidInput(format!("Invalid step: {}", step)))?;
    if alter.abs() > 2 {
        return Err(Music12Error::InvalidInput(format!(
            "Invalid alter: {}",
            alter
        )));
    }
    Ok(base + 7 * alter)
}

/// 圈位 → 主音拼写（字母按 mod 7 定，变音 = (圈位 − 字母位)/7，恒为整数）
fn tonic_of(pos: i32) -> KeyTonic {
    let letter = FIFTH_LETTERS[pos.rem_euclid(7) as usize];
    let letter_base = fifth_pos(letter).unwrap_or(0);
    let alter = (pos - letter_base) / 7;
    KeyTonic {
        step: letter,
        alter,
        stave_alters: pos,
    }
}

/// 音符 → 以其为根音的全部调性（大调+小调）。
pub fn stave_alter_by_note(
    step: &str,
    alter: i32,
) -> Result<Vec<&'static FifthData>, Music12Error> {
    let out: Vec<_> = data::FIFTH
        .iter()
        .filter(|row| {
            row.circle_id >= 0
                && row.circle_id <= 12
                && row.raw_note_step == step
                && row.raw_note_alter as i32 == alter
        })
        .collect();
    if out.is_empty() {
        let suffix = if alter > 0 {
            "#"
        } else if alter < 0 {
            "b"
        } else {
            ""
        };
        return Err(Music12Error::NotFound(format!(
            "No matching scale found for the given note: {}{}",
            step, suffix
        )));
    }
    Ok(out)
}

/// 调号数 → 升降音名列表（五度圈顺序）。
pub fn alter_step_list_by_num(num: i32) -> Result<Vec<&'static str>, Music12Error> {
    if num == 0 {
        return Ok(vec![]);
    }
    if !(-7..=7).contains(&num) {
        return Err(Music12Error::InvalidInput(
            "Invalid num: must be between -7 and 7.".to_string(),
        ));
    }
    if num > 0 {
        Ok(crate::fifth::SHARP_ORDER[..num as usize].to_vec())
    } else {
        Ok(crate::fifth::FLAT_ORDER[..(-num) as usize].to_vec())
    }
}

/// 调号数 → 调性记录。
/// |x|≤6 只返回常用调（排除主音被替换）；±7 返回全部（含等音异名）。
pub fn scale_by_stave_alters(stave_alter: i32) -> Result<Vec<&'static FifthData>, Music12Error> {
    if stave_alter.abs() > 7 {
        return Err(Music12Error::InvalidInput(
            "Invalid staveAlter: must be between -7 and 7.".to_string(),
        ));
    }
    if stave_alter.abs() <= 6 {
        return Ok(data::FIFTH
            .iter()
            .filter(|row| {
                row.circle_id >= 0
                    && row.circle_id <= 12
                    && row.raw_stave_alters as i32 == stave_alter
                    && !row.is_tonic_replaced
            })
            .collect());
    }
    Ok(data::FIFTH
        .iter()
        .filter(|row| row.raw_stave_alters as i32 == stave_alter)
        .collect())
}

/// 关系小调（同调号）：大调主音 → 下小三度主音。圈位 +3。
/// D♯ 大调 → b♯ 小调（共享 9♯，理论调位置数学天然优雅）。
pub fn relative_minor(step: &str, alter: i32) -> Result<KeyTonic, Music12Error> {
    let pos = pos_of(step, alter)?;
    let mut relative_tonic = tonic_of(pos + 3);
    relative_tonic.stave_alters = pos; // 共享调号：关系调定义即同调号
    Ok(relative_tonic)
}

/// 关系大调（同调号）：小调主音 → 上小三度主音。圈位 −3。
pub fn relative_major(step: &str, alter: i32) -> Result<KeyTonic, Music12Error> {
    let pos = pos_of(step, alter)?;
    Ok(tonic_of(pos - 3))
}

/// 等音调对：同琴键位的另一拼写（|alter| ≤ 1 内恒存在）。
pub fn enharmonic_key(step: &str, alter: i32) -> Result<KeyTonic, Music12Error> {
    let _ = pos_of(step, alter)?;
    let base_semi = letter_semi(step)
        .ok_or_else(|| Music12Error::InvalidInput(format!("Invalid step: {}", step)))?;
    let key_id = (base_semi + alter).rem_euclid(12);
    for &letter in &LETTER_ORDER {
        let Some(ls) = letter_semi(letter) else {
            continue;
        };
        for &a in &[-1, 0, 1] {
            if letter == step && a == alter {
                continue;
            }
            if (ls + a).rem_euclid(12) == key_id {
                return Ok(tonic_of(pos_of(letter, a)?));
            }
        }
    }
    Err(Music12Error::NotFound(format!(
        "No enharmonic sibling for {}{}(理论不可达)",
        step, alter
    )))
}

/// 相邻调对：属调（+1 升号方向）与下属调（+1 降号方向）。
pub fn neighbor_keys(step: &str, alter: i32) -> Result<(KeyTonic, KeyTonic), Music12Error> {
    let pos = pos_of(step, alter)?;
    Ok((tonic_of(pos + 1), tonic_of(pos - 1)))
}

/// 调号距离（默认升号方向，绕圈 0..11）。
pub fn key_signature_distance(from: KeyPoint, to: KeyPoint) -> Result<i32, Music12Error> {
    key_signature_distance_with_direction(from, to, true)
}

/// is_ascending=false 沿降号方向取距。两方向距离之和恒为 12（或同为 0）。
pub fn key_signature_distance_with_direction(
    from: KeyPoint,
    to: KeyPoint,
    is_ascending: bool,
) -> Result<i32, Music12Error> {
    let from_pos = pos_of(from.step, from.alter)?;
    let to_pos = pos_of(to.step, to.alter)?;
    let diff = to_pos - from_pos;
    let wrapped = diff.rem_euclid(12);
    Ok(if is_ascending {
        wrapped
    } else {
        (12 - wrapped) % 12
    })
}
