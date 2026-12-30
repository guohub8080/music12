//! 五度圈（CircleOfFifths）移植。
//!
//! 行为基准：typescript/CircleOfFifths/cls/CircleClass.ts + getFifthCircleByAlter.ts。
//! 哨兵防线：理论调（|alter| ≥ 8）circle_id = -1 是墓碑标记，
//! 直接取模会静默落到 F 位——必须显式抛错附等音实用调号。

use crate::data::{self, FifthData};
use crate::error::Music12Error;

/// 升号添加顺序（F→C→G→D→A→E→B）。
pub const SHARP_ORDER: [&str; 7] = ["F", "C", "G", "D", "A", "E", "B"];

/// 降号添加顺序（B→E→A→D→G→C→F）。
pub const FLAT_ORDER: [&str; 7] = ["B", "E", "A", "D", "G", "C", "F"];

/// 五度圈位置。base10 值 = 圈数×12 + 圈位。
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct CircleOfFifths {
    base10: i32,
}

impl CircleOfFifths {
    pub fn new(i: i32) -> CircleOfFifths {
        CircleOfFifths { base10: i }
    }

    /// 圈位（0-11，恒为非负——十二进制低位）。
    pub fn location(&self) -> i32 {
        self.base10.rem_euclid(12)
    }

    /// 绕圈数（Math.floor 语义，可为负）。
    pub fn circle_number(&self) -> i32 {
        self.base10.div_euclid(12)
    }

    /// 原始十二进制值。
    pub fn base10(&self) -> i32 {
        self.base10
    }

    /// 进制基数（恒为 12）。
    pub fn radix_base(&self) -> i32 {
        12
    }

    /// 移动（正=顺时针加升号，负=逆时针加降号）；0 返回自身。
    pub fn move_by(&self, num: i32) -> CircleOfFifths {
        if num == 0 {
            return *self;
        }
        CircleOfFifths::new(self.base10 + num)
    }

    fn rows_matching(&self, mode: Option<&str>) -> Vec<&'static FifthData> {
        data::FIFTH
            .iter()
            .filter(|row| {
                row.circle_id >= 0
                    && row.circle_id <= 12
                    && i32::from(row.circle_id) == self.location()
            })
            .filter(|row| match mode {
                None => true,
                Some(expected) => row.mode == expected,
            })
            .collect()
    }

    /// 该位置的大调记录。
    pub fn maj_circle(&self) -> Vec<&'static FifthData> {
        self.rows_matching(Some("major"))
    }

    /// 该位置的小调（关系小调）记录。
    pub fn min_circle(&self) -> Vec<&'static FifthData> {
        self.rows_matching(Some("minor"))
    }

    /// 该位置全部调性记录（大小调并列）。
    pub fn current(&self) -> Vec<&'static FifthData> {
        self.rows_matching(None)
    }
}

/// 指定圈位的正常大调主音（非等音替换拼写）。
pub fn normal_major_step(circle_id: i32) -> Result<&'static str, Music12Error> {
    for row in data::FIFTH {
        if row.circle_id >= 0
            && row.circle_id <= 12
            && row.mode == "major"
            && i32::from(row.circle_id) == circle_id
            && row.is_tonic_normal
        {
            return Ok(row.actual_note_step);
        }
    }
    Err(Music12Error::NotFound(format!(
        "No normal major scale found at circleID {}",
        circle_id
    )))
}

/// 调号数（正=升号数，负=降号数）→ 圈位。
///
/// 理论调（|alter| ≥ 8，circle_id = -1 哨兵）显式报错，错误附等音实用调号
/// （alter - 12×sign(alter)）。表中不存在的调号报 No circle found。
pub fn fifth_circle_by_alter(alter: i32) -> Result<CircleOfFifths, Music12Error> {
    for row in data::FIFTH {
        if row.raw_stave_alters as i32 == alter {
            if row.circle_id == -1 {
                let enharmonic = alter - 12 * alter.signum();
                return Err(Music12Error::TheoreticalKey(format!(
                    "Alter {} is a theoretical key (double sharps/flats in its signature) and has no circle-of-fifths position. Use the enharmonic practical signature {} instead.",
                    alter, enharmonic
                )));
            }
            return Ok(CircleOfFifths::new(row.circle_id as i32));
        }
    }
    Err(Music12Error::NotFound(format!(
        "No circle found for alter value {}.",
        alter
    )))
}
