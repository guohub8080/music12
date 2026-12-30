//! music12 移植数据层类型（由 ts-dev/port/generatePortData.ts 生成，v6.0）。
//! 零第三方依赖：所有烘焙表以原生代码形态嵌入；可选 `serde` feature 派生序列化支持。

/// 钢琴键拼法表（35 条）
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct NoteData {
    pub art_name: &'static str,
    pub step: &'static str,
    pub alter: i8,
    pub semitone: i8,
    pub step_id: u8,
    pub fifth_value: i8,
    pub piano_key_id: u8,
    pub piano_key_symbol: &'static str,
    pub is_normal: bool,
    pub is_black: bool,
    pub math_name: &'static str,
}

/// 音程表（39 条）
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct IntervalData {
    pub itype: &'static str,
    pub num: u8,
    pub cn_prefix: &'static str,
    pub is_natural: bool,
    pub alter: i8,
    pub semitone_gap: i8,
    pub semitone_clock_position: u8,
    pub octave_gap: i8,
}

/// 音程引用槽位
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct IntervalRef {
    pub itype: &'static str,
    pub num: u8,
}

/// scoreDisplay 对象形态的「度→alterations」（1 或 2 个变音）
pub type DegreeAlter = (u8, &'static [i8]);

/// string（普通符号）或按度分组
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub enum ScoreDisplay {
    Text(&'static str),
    Degrees(&'static [DegreeAlter]),
}

/// 变换原子（omit/add/sharp/flat）；值统一为度数列表
pub type TransformKV = (&'static str, &'static [i8]);

/// 和弦公式（97 条，含 18 骨架双射字段与 base_key_mask）
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct ChordFormulaData {
    pub id: &'static str,
    pub skeleton_id: &'static str,
    pub triad_skeleton_id: &'static str,
    pub is_skeleton: bool,
    pub decorations: &'static [(u8, &'static str)],
    pub cn_name: &'static str,
    pub name: &'static str,
    pub score_display: &'static str,
    pub interval_list: &'static [Option<IntervalRef>],
    pub tags: &'static [&'static str],
    pub semitones_list: &'static [i8],
    pub base_key_mask: u16,
    pub notes_num: u8,
    pub degree_to_interval: &'static [(u8, &'static str)],
}

/// 第一层：45 个唯一客观调式半音模板（1–7 度 7 槽对齐，缺度为 None）
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct ScaleModeData {
    pub id: &'static str,
    pub cn_name: &'static str,
    pub tonic_quality: &'static str,
    pub degree_intervals: [Option<IntervalRef>; 7],
    pub degree_semitones: [Option<u8>; 7],
    pub semitones: &'static [u8],
    pub notes_num: u8,
    pub base_key_mask: u16,
    pub degree_alterations: [Option<i8>; 7],
    pub forte: &'static str,
    pub tags: &'static [&'static str],
    pub profile_ids: &'static [&'static str],
}

/// 六种纯客观定性音级角色（spec/05 §8.2）
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ScaleDegreeRole {
    Tonic,
    Characteristic,
    Leading,
    Pillar,
    Normal,
    Passing,
}

impl ScaleDegreeRole {
    /// 对应规范 JSON 小写字符串表示。
    pub fn as_str(self) -> &'static str {
        match self {
            ScaleDegreeRole::Tonic => "tonic",
            ScaleDegreeRole::Characteristic => "characteristic",
            ScaleDegreeRole::Leading => "leading",
            ScaleDegreeRole::Pillar => "pillar",
            ScaleDegreeRole::Normal => "normal",
            ScaleDegreeRole::Passing => "passing",
        }
    }

    /// 从规范字符串解析角色枚举。
    pub fn parse(s: &str) -> Option<ScaleDegreeRole> {
        match s {
            "tonic" => Some(ScaleDegreeRole::Tonic),
            "characteristic" => Some(ScaleDegreeRole::Characteristic),
            "leading" => Some(ScaleDegreeRole::Leading),
            "pillar" => Some(ScaleDegreeRole::Pillar),
            "normal" => Some(ScaleDegreeRole::Normal),
            "passing" => Some(ScaleDegreeRole::Passing),
            _ => None,
        }
    }
}

/// 单音级文化与半音倾向档案
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct ScaleDegreeProfileData {
    pub degree: u8,
    pub role: ScaleDegreeRole,
    pub label: Option<&'static str>,
    pub tendency_to: Option<u8>,
}

/// 63 张 1:N 调式文化与音级角色档案卡
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct ScaleProfileData {
    pub profile_id: &'static str,
    pub canonical_mode_id: &'static str,
    pub cn_name: &'static str,
    pub system: &'static str,
    pub description: Option<&'static str>,
    pub ascending_mode_id: Option<&'static str>,
    pub descending_mode_id: Option<&'static str>,
    pub degrees: &'static [ScaleDegreeProfileData],
}

/// special-set 实体（117 条）
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct SpecialSetData {
    pub id: &'static str,
    pub forte: &'static str,
    pub cn_name: &'static str,
    pub name: &'static str,
    pub score_display: ScoreDisplay,
    pub offsets: &'static [i8],
    pub tags: &'static [&'static str],
}

/// 五度圈调号裁决（42 条）
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct FifthData {
    pub raw_note_step: &'static str,
    pub raw_note_alter: i8,
    pub mode: &'static str,
    pub actual_note_step: &'static str,
    pub actual_note_alter: i8,
    pub is_tonic_replaced: bool,
    pub is_tonic_normal: bool,
    pub is_double_alter_included: bool,
    pub raw_stave_alters: i8,
    pub circle_id: i8,
}

/// findChord 哈希表条目（v6.0 根音字段统一为 root_piano_key_id / root_piano_key_symbol）
#[derive(Debug, Clone, Copy, PartialEq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct HashEntry {
    pub root_piano_key_id: u8,
    pub root_piano_key_symbol: &'static str,
    pub formula_id: &'static str,
    pub score_display: ScoreDisplay,
    pub transform: &'static [TransformKV],
    pub cost: f64,
    pub tier: u8,
    pub is_chord_formula: bool,
    pub cn_name: &'static str,
}

/// 12 位掩码（bit i = pianoKeyId i）→ 条目列表
#[derive(Debug, Clone, Copy, PartialEq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct MaskedChordEntries {
    pub mask: u16,
    pub entries: &'static [HashEntry],
}

/// 精简版 findByScaleHash 条目（纯第二层身份索引，126 键集 / 540 唯一读法）
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct ScaleHashEntry {
    pub root_piano_key_id: u8,
    pub root_piano_key_symbol: &'static str,
    pub scale_mode_id: &'static str,
}

/// 12 位掩码 → 调式读法列表
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct MaskedScaleEntries {
    pub mask: u16,
    pub entries: &'static [ScaleHashEntry],
}

/// prime form（字典序逗号键）→ 集合论命名
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct PcsetNameEntry {
    pub forte: &'static str,
    pub cn_name: &'static str,
    pub name: &'static str,
    pub description: &'static str,
    pub tags: &'static [&'static str],
}
