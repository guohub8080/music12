//! radix — 进制家族（镜像 typescript/common/radix，345 行语义全量）。
//!
//! 两组"钟"：七进制（音级/度数域，C=0..B=6，8 度进位 [1,1] 回根音字母）
//! 与十二进制（半音域，位置恒非负，圈数可负）。
//! 音程/音阶级数从 1 起，内部减 1 转从 0 起。

use crate::error::Music12Error;

/// 音级字母表（C..B → 0..6）。注意与 pianoKeyId（D=2）不同域。
pub const STEP_LIST: [&str; 7] = ["C", "D", "E", "F", "G", "A", "B"];

/// 音名 → 音级索引；无效字母报错（镜像 getIndexByStep 文案）。
pub fn get_index_by_step(step: &str) -> Result<usize, Music12Error> {
    STEP_LIST
        .iter()
        .position(|step_name| *step_name == step)
        .ok_or_else(|| Music12Error::InvalidInput(format!("Invalid step: {}", step)))
}

/// 音级索引 → 音名。
pub fn get_step_by_index(index: usize) -> &'static str {
    STEP_LIST[index]
}

// ==================== 基类 ====================

/// 任意进制数值，支持数位对分解。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct Radix {
    base10: i32,
    radix_base: i32,
}

impl Radix {
    /// 十进制值 + 进制基数。
    pub fn new(base10: i32, radix_base: i32) -> Radix {
        Radix { base10, radix_base }
    }

    /// 从数位对 [高位, 低位] 创建。
    pub fn from_array(array: &[i32], radix_base: i32) -> Result<Radix, Music12Error> {
        if array.len() != 2 {
            return Err(Music12Error::InvalidInput(
                "Array length must be 2.".to_string(),
            ));
        }
        Ok(Radix::new(array[0] * radix_base + array[1], radix_base))
    }

    /// 原始十进制值。
    pub fn base10(&self) -> i32 {
        self.base10
    }

    /// 进制基数。
    pub fn radix_base(&self) -> i32 {
        self.radix_base
    }

    /// [圈数, 位置]；位置永远非负（欧几里得除法）。
    ///
    /// Radix::new(13, 12) → (1, 1)；Radix::new(-13, 7) → (-2, 1)
    pub fn digit_pair(&self) -> (i32, i32) {
        let position = ((self.base10 % self.radix_base) + self.radix_base) % self.radix_base;
        let circle = (self.base10 - position) / self.radix_base;
        (circle, position)
    }

    /// 与另一个 Radix 的差值（other - this）。
    pub fn get_gap(&self, other: Radix) -> i32 {
        other.base10 - self.base10
    }

    /// 加法，返回新实例。
    pub fn add(&self, num: i32) -> Radix {
        Radix::new(self.base10 + num, self.radix_base)
    }
}

// ==================== 七进制 ====================

/// 七进制数（音阶级数计算，7 个自然音级）。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct Base7Radix {
    pub radix: Radix,
}

impl Base7Radix {
    /// 十进制值。
    pub fn new(num: i32) -> Base7Radix {
        Base7Radix {
            radix: Radix::new(num, 7),
        }
    }

    /// 从 [八度数, 音级索引] 创建。
    pub fn from_array(array: &[i32]) -> Result<Base7Radix, Music12Error> {
        if array.len() != 2 {
            return Err(Music12Error::InvalidInput(
                "Array length must be 2.".to_string(),
            ));
        }
        Ok(Base7Radix::new(array[0] * 7 + array[1]))
    }

    /// 高位（八度数）。
    pub fn first_digit(&self) -> i32 {
        self.radix.digit_pair().0
    }

    /// 低位（音级索引）。
    pub fn last_digit(&self) -> i32 {
        self.radix.digit_pair().1
    }

    /// 原始十进制值。
    pub fn base10(&self) -> i32 {
        self.radix.base10()
    }

    /// 加法（保持七进制语义）。
    pub fn add(&self, num: i32) -> Base7Radix {
        Base7Radix::new(self.base10() + num)
    }

    /// 差值。
    pub fn get_gap(&self, other: Base7Radix) -> i32 {
        other.base10() - self.base10()
    }
}

// ==================== 十二进制 ====================

/// 十二进制数（半音位置计算，12 个半音）。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct Base12Radix {
    pub radix: Radix,
}

impl Base12Radix {
    /// 十进制值。
    pub fn new(num: i32) -> Base12Radix {
        Base12Radix {
            radix: Radix::new(num, 12),
        }
    }

    /// 从 [八度数, 半音位置] 创建。
    pub fn from_array(array: &[i32]) -> Result<Base12Radix, Music12Error> {
        if array.len() != 2 {
            return Err(Music12Error::InvalidInput(
                "Array length must be 2.".to_string(),
            ));
        }
        Ok(Base12Radix::new(array[0] * 12 + array[1]))
    }

    /// 高位（八度数）。
    pub fn first_digit(&self) -> i32 {
        self.radix.digit_pair().0
    }

    /// 低位（半音位置）。
    pub fn last_digit(&self) -> i32 {
        self.radix.digit_pair().1
    }

    /// 原始十进制值。
    pub fn base10(&self) -> i32 {
        self.radix.base10()
    }

    /// 加法（保持十二进制语义）。
    pub fn add(&self, num: i32) -> Base12Radix {
        Base12Radix::new(self.base10() + num)
    }

    /// 差值。
    pub fn get_gap(&self, other: Base12Radix) -> i32 {
        other.base10() - self.base10()
    }
}

// ==================== 音级进制 ====================

/// 音级进制（基于七进制），支持字母或索引构造。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct StepRadix {
    pub base7: Base7Radix,
}

impl StepRadix {
    /// 从十进制值创建。
    pub fn from_num(step: i32) -> StepRadix {
        StepRadix {
            base7: Base7Radix::new(step),
        }
    }

    /// 从音名字母创建。
    pub fn from_step(step: &str) -> Result<StepRadix, Music12Error> {
        Ok(StepRadix::from_num(get_index_by_step(step)? as i32))
    }

    /// 从 [八度数, 音名] 创建。
    pub fn from_array_step(octave: i32, step: &str) -> Result<StepRadix, Music12Error> {
        let id = get_index_by_step(step)
            .map_err(|_| Music12Error::InvalidInput("Invalid step name.".to_string()))?;
        Ok(StepRadix::from_num(octave * 7 + id as i32))
    }

    /// 从 [八度数, 音级索引] 创建。
    pub fn from_array_index(octave: i32, step_id: i32) -> StepRadix {
        StepRadix::from_num(octave * 7 + step_id)
    }

    /// 音名（C, D, E...）。
    pub fn step(&self) -> &'static str {
        get_step_by_index(self.base7.last_digit() as usize)
    }

    /// 八度数。
    pub fn octave(&self) -> i32 {
        self.base7.first_digit()
    }

    /// 音级索引（0-6）。
    pub fn step_id(&self) -> i32 {
        self.base7.last_digit()
    }

    /// 原始十进制值。
    pub fn base10(&self) -> i32 {
        self.base7.base10()
    }

    /// 加法。
    pub fn add(&self, num: i32) -> StepRadix {
        StepRadix::from_num(self.base10() + num)
    }

    /// 差值。
    pub fn get_gap(&self, other: StepRadix) -> i32 {
        other.base10() - self.base10()
    }

    /// 到另一音级的音程（度数从 1 起）。
    pub fn get_interval_gap(&self, other: StepRadix) -> Result<IntervalRadix, Music12Error> {
        IntervalRadix::new(1 + other.base10() - self.base10())
    }
}

// ==================== 音程进制 ====================

/// 音程进制：音程数从 1 起，内部减 1 转从 0 起。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct IntervalRadix {
    inner: Base7Radix,
}

impl IntervalRadix {
    /// 音程数（≥1）。
    pub fn new(interval_num: i32) -> Result<IntervalRadix, Music12Error> {
        if interval_num < 1 {
            return Err(Music12Error::InvalidInput(
                "Interval number must be greater than or equal to 1.".to_string(),
            ));
        }
        Ok(IntervalRadix {
            inner: Base7Radix::new(interval_num - 1),
        })
    }

    /// 音程数（从 1 起，即原始输入值）。
    pub fn base10(&self) -> i32 {
        self.inner.base10() + 1
    }

    /// [八度数, 八度内音程数（1-7）]。
    pub fn digit_pair(&self) -> (i32, i32) {
        let (octaves, within) = self.inner.radix.digit_pair();
        (octaves, within + 1)
    }

    /// 八度数。
    pub fn octave(&self) -> i32 {
        self.digit_pair().0
    }

    /// 音程数。
    pub fn interval_num(&self) -> i32 {
        self.base10()
    }

    /// 八度内音程数（1-7）。
    pub fn interval_num_within_octave(&self) -> i32 {
        self.digit_pair().1
    }
}

// ==================== 音阶进制 ====================

/// 音阶进制：音阶级数从 1 起，内部减 1 转从 0 起。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ScaleRadix {
    inner: Base7Radix,
}

impl ScaleRadix {
    /// 音阶级数（≥1）。
    pub fn new(scale_degree_num: i32) -> Result<ScaleRadix, Music12Error> {
        if scale_degree_num < 1 {
            return Err(Music12Error::InvalidInput(
                "Scale degree number must be greater than or equal to 1.".to_string(),
            ));
        }
        Ok(ScaleRadix {
            inner: Base7Radix::new(scale_degree_num - 1),
        })
    }

    /// 总音阶级数（即原始输入值）。
    pub fn base10(&self) -> i32 {
        self.inner.base10() + 1
    }

    /// [八度数, 八度内级数（1-7）]。
    pub fn digit_pair(&self) -> (i32, i32) {
        let (octaves, within) = self.inner.radix.digit_pair();
        (octaves, within + 1)
    }

    /// 八度数。
    pub fn octave(&self) -> i32 {
        self.digit_pair().0
    }

    /// 总音阶级数。
    pub fn total_scale_degrees(&self) -> i32 {
        self.base10()
    }

    /// 八度内级数（1-7）。
    pub fn scale_degree(&self) -> i32 {
        self.digit_pair().1
    }

    /// 加法。
    pub fn add(&self, num: i32) -> Result<ScaleRadix, Music12Error> {
        ScaleRadix::new(self.total_scale_degrees() + num)
    }
}

// ==================== 半音进制 ====================

/// 半音位置十二进制分解（mtkit 对照2）：
/// semitone 26 → octave 2, location 2（C2 + 2 = D）。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct SemitoneRadix {
    pub base12: Base12Radix,
}

impl SemitoneRadix {
    /// 绝对半音位置。
    pub fn new(semitone: i32) -> SemitoneRadix {
        SemitoneRadix {
            base12: Base12Radix::new(semitone),
        }
    }

    /// 八度内键位（0-11，pianoKeyId 语义）。
    pub fn location(&self) -> i32 {
        self.base12.last_digit()
    }

    /// 八度数。
    pub fn octave(&self) -> i32 {
        self.base12.first_digit()
    }
}
