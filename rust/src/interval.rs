//! 音程（type + num → 半音距离 / 等音程 / 度数换算）。
//!
//! 数据驱动：39 行音程表（INTERVALS）是唯一事实源，构造时按 (type, 八度内
//! 度数) 命中一行，派生字段全部来自表，零重复逻辑。
//! 度数用七进制拆位：logic_octave_gap = (num-1)/7，num_within_octave = (num-1)%7+1。
//!
//! 自然音程 = 大调音阶内任意两音可构成的全部音程（表内 is_natural 恰 13 条），
//! 含三全音两种拼写 aug4/dim5(7 用户裁决：增四/减五是自然音程）。

use crate::data::INTERVALS;
use crate::data::types::IntervalData;
use crate::note::Note;

/// 音程性质（p=纯 maj=大 min=小 aug=增 dim=减；+/- 后缀表示「倍」）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum IntervalType {
    P,
    Maj,
    Min,
    Aug,
    Dim,
    AugPlus,
    DimMinus,
}

impl IntervalType {
    pub fn as_str(self) -> &'static str {
        match self {
            IntervalType::P => "p",
            IntervalType::Maj => "maj",
            IntervalType::Min => "min",
            IntervalType::Aug => "aug",
            IntervalType::Dim => "dim",
            IntervalType::AugPlus => "aug+",
            IntervalType::DimMinus => "dim-",
        }
    }

    pub fn parse(s: &str) -> Option<IntervalType> {
        match s {
            "p" => Some(IntervalType::P),
            "maj" => Some(IntervalType::Maj),
            "min" => Some(IntervalType::Min),
            "aug" => Some(IntervalType::Aug),
            "dim" => Some(IntervalType::Dim),
            "aug+" => Some(IntervalType::AugPlus),
            "dim-" => Some(IntervalType::DimMinus),
            _ => None,
        }
    }
}

/// 音程错误（与 TS IntervalError 语义一一对应）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct IntervalError(pub String);

impl std::fmt::Display for IntervalError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "interval: {}", self.0)
    }
}
impl std::error::Error for IntervalError {}

fn err(msg: &str) -> IntervalError {
    IntervalError(msg.to_string())
}

/// 音程实例。num 为完整度数；*_within_octave 系列为八度内拆位。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct Interval {
    pub itype: IntervalType,
    pub num: i32,
    pub num_within_octave: i32,
    pub cn_prefix: &'static str,
    pub is_natural: bool,
    pub semitone_clock_position: i32,
    pub semitone_gap: i32,
    pub semitone_gap_within_octave: i32,
    pub logic_octave_gap: i32,
    pub fact_octave_gap: i32,
}

impl Interval {
    /// 构造音程（TS: new Interval(type, num)）。
    pub fn new(itype: IntervalType, num: i32) -> Result<Interval, IntervalError> {
        if num <= 0 {
            return Err(err("number cannot be zero or negative"));
        }
        let logic_octave = (num - 1) / 7;
        let within = (num - 1) % 7 + 1;
        let hit = find_row(itype, within)
            .ok_or_else(|| err("type does not match interval number (e.g. maj1)"))?;
        Ok(Interval {
            itype,
            num,
            num_within_octave: hit.num as i32,
            cn_prefix: hit.cn_prefix,
            is_natural: hit.is_natural,
            semitone_clock_position: hit.semitone_clock_position as i32,
            semitone_gap: hit.semitone_gap as i32 + logic_octave * 12,
            semitone_gap_within_octave: hit.semitone_gap as i32,
            logic_octave_gap: logic_octave,
            fact_octave_gap: hit.octave_gap as i32 + logic_octave,
        })
    }

    /// 如 "纯一度"、"大九度"。
    pub fn simple_description(&self) -> String {
        format!("{}{}度", self.cn_prefix, chinese_number(self.num))
    }

    /// 所有与当前音程半音数相同的其他音程（等音程）。
    /// 例：aug4 → [aug+3, aug4, dim5, dim-6]（表序）。
    pub fn equal_intervals(&self, options: EqualOptions) -> Result<Vec<Interval>, IntervalError> {
        if self.num < 1 {
            return Err(err("number cannot be zero or negative"));
        }
        // 极特殊音程：减一度 / 倍减一度 / 倍减二度理论上存在但无意义
        if self.num == 1
            && (self.semitone_clock_position == 10 || self.semitone_clock_position == 11)
        {
            return Err(err(
                "cannot calculate diminished 1st or double diminished 1st",
            ));
        }
        if self.num == 2 && self.semitone_clock_position == 11 {
            return Err(err("cannot calculate double diminished 2nd"));
        }

        // 纯一度特殊处理：等音程只有减二度
        if self.num == 1 && self.semitone_clock_position == 0 {
            let mut res = Vec::new();
            if !options.exclude_self_type {
                res.push(Interval::new(IntervalType::P, 1)?);
            }
            if !options.exclude_aug_dim {
                res.push(Interval::new(IntervalType::Dim, 2)?);
            }
            return Ok(res);
        }

        let mut res = Vec::new();
        for row in INTERVALS.iter().filter(|candidate| {
            candidate.semitone_clock_position as i32 == self.semitone_clock_position
        }) {
            if options.exclude_self_type && row.itype == self.itype.as_str() {
                continue;
            }
            if options.exclude_aug_dim && (row.itype == "aug" || row.itype == "dim") {
                continue;
            }
            if options.exclude_double_aug_dim && (row.itype == "aug+" || row.itype == "dim-") {
                continue;
            }
            // 实际度数 = 表内度数 + 7 × (当前八度跨度 - 表行八度跨度)
            let num = row.num as i32 + 7 * (self.fact_octave_gap - row.octave_gap as i32);
            if num <= 0 {
                continue;
            }
            let parsed_type =
                IntervalType::parse(row.itype).ok_or_else(|| err("invalid table interval type"))?;
            res.push(Interval::new(parsed_type, num)?);
        }
        Ok(res)
    }
}

/// 等音程过滤选项（Default = 全保留，与 TS defaultTo false 对齐）。
#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct EqualOptions {
    pub exclude_self_type: bool,
    pub exclude_aug_dim: bool,
    pub exclude_double_aug_dim: bool,
}

fn find_row(itype: IntervalType, within: i32) -> Option<&'static IntervalData> {
    INTERVALS
        .iter()
        .find(|row| row.itype == itype.as_str() && row.num as i32 == within)
}

/// 按半音距离查自然音程（is_natural 表行，含三全音特例 aug4/dim5）。
/// 负数取绝对值；无匹配返回空。例：6 → [aug4, dim5]。
pub fn interval_by_semitone_gap(semitone_gap: i32) -> Vec<Interval> {
    let abs_gap = semitone_gap.abs();
    let (octaves, within) = (abs_gap / 12, abs_gap % 12);
    INTERVALS
        .iter()
        .filter(|row| row.is_natural && row.semitone_gap as i32 == within)
        .filter_map(|row| {
            let num = row.num as i32 + octaves * 7;
            let parsed_type = IntervalType::parse(row.itype)?;
            Interval::new(parsed_type, num).ok()
        })
        .collect()
}

/// 度数是否为纯音程家族（1/4/5 度及其八度扩展 8/11/12...）。
pub fn is_pure_interval(degree: i32) -> Result<bool, IntervalError> {
    if degree <= 0 {
        return Err(err("number cannot be zero or negative"));
    }
    let within = (degree - 1) % 7 + 1;
    Ok(within == 1 || within == 4 || within == 5)
}

const LIST_145: &[IntervalType] = &[
    IntervalType::DimMinus,
    IntervalType::Dim,
    IntervalType::P,
    IntervalType::Aug,
    IntervalType::AugPlus,
];
const LIST_2367: &[IntervalType] = &[
    IntervalType::DimMinus,
    IntervalType::Dim,
    IntervalType::Min,
    IntervalType::Maj,
    IntervalType::Aug,
    IntervalType::AugPlus,
];

fn slide(
    list: &[IntervalType],
    current: IntervalType,
    mv: i32,
) -> Result<IntervalType, IntervalError> {
    let idx = list
        .iter()
        .position(|itype| *itype == current)
        .ok_or_else(|| err("type does not match interval number"))?;
    let next = idx as i32 + mv;
    if next < 0 || next >= list.len() as i32 {
        return Err(err("beyond limit (min: dim-, max: aug+)"));
    }
    Ok(list[next as usize])
}

/// 1/4/5 度音程类型滑动（正数向增，负数向减）。
pub fn interval_slide_145(current: IntervalType, mv: i32) -> Result<IntervalType, IntervalError> {
    slide(LIST_145, current, mv)
}

/// 2/3/6/7 度音程类型滑动。
pub fn interval_slide_2367(current: IntervalType, mv: i32) -> Result<IntervalType, IntervalError> {
    slide(LIST_2367, current, mv)
}

fn step_id(step: &str) -> Option<i32> {
    match step {
        "C" => Some(0),
        "D" => Some(1),
        "E" => Some(2),
        "F" => Some(3),
        "G" => Some(4),
        "A" => Some(5),
        "B" => Some(6),
        _ => None,
    }
}

/// 仅按音名计算度数（1-7，不含前缀，升降与八度无关）。
pub fn interval_degree_by_step(
    from_step: &str,
    to_step: &str,
    ascending: bool,
) -> Result<u8, IntervalError> {
    let (from, to) = (
        step_id(from_step).ok_or_else(|| err("invalid step name"))?,
        step_id(to_step).ok_or_else(|| err("invalid step name"))?,
    );
    let diff = if ascending { to - from } else { from - to };
    Ok(((diff + 7) % 7 + 1) as u8)
}

/// 比较两个音符求精确音程。
/// 音高差（pitch_value）走十二进制拆位，音级差（octave×7+step_id）走七进制拆位；
/// 两者八度位不一致时（等音跨界，如 B♯♯3→C4）对八度内半音做 ±12 修正。
pub fn interval_by_comparing_notes(n1: &Note, n2: &Note) -> Result<Interval, IntervalError> {
    let semitone_gap = n2.pitch_value() - n1.pitch_value();
    let staff_pos1 = n1.octave * 7 + n1.step_id() as i32;
    let staff_pos2 = n2.octave * 7 + n2.step_id() as i32;

    // 半音距离为 0：同音高或等音（C4 vs B♯3 → 减二度）
    if semitone_gap == 0 {
        let interval_gap = (staff_pos2 - staff_pos1).abs() + 1;
        let row = INTERVALS
            .iter()
            .find(|row| row.semitone_gap as i32 == 0 && row.num as i32 == interval_gap)
            .ok_or_else(|| err("parallel notes but no matching interval found"))?;
        let parsed_type =
            IntervalType::parse(row.itype).ok_or_else(|| err("invalid table interval type"))?;
        return Interval::new(parsed_type, row.num as i32);
    }

    let abs_gap = semitone_gap.abs();
    let (sg_oct, mut sg_within) = (abs_gap / 12, abs_gap % 12);
    let step_gap = (staff_pos2 - staff_pos1).abs();
    let (st_oct, st_within) = (step_gap / 7, step_gap % 7);

    // 等音八度边界修正
    if st_oct != sg_oct {
        sg_within += 12 * (sg_oct - st_oct);
    }

    let row = INTERVALS
        .iter()
        .find(|row| row.semitone_gap as i32 == sg_within && row.num as i32 == st_within + 1)
        .ok_or_else(|| err("no interval found for the given notes"))?;
    let parsed_type =
        IntervalType::parse(row.itype).ok_or_else(|| err("invalid table interval type"))?;
    Interval::new(parsed_type, st_oct * 7 + st_within + 1)
}

/// 简体中文数字（1-99；区间外退回阿拉伯数字，音程度数实际用不到）。
pub fn chinese_number(n: i32) -> String {
    if !(1..=99).contains(&n) {
        return n.to_string();
    }
    const DIGITS: [&str; 10] = ["", "一", "二", "三", "四", "五", "六", "七", "八", "九"];
    let (tens, ones) = (n / 10, n % 10);
    if n < 10 {
        DIGITS[n as usize].to_string()
    } else {
        let head = if tens > 1 { DIGITS[tens as usize] } else { "" };
        if ones == 0 {
            format!("{head}十")
        } else {
            format!("{head}十{}", DIGITS[ones as usize])
        }
    }
}
