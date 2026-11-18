//! music12 移植数据层类型（由 ts-dev/port/generatePortData.ts 生成）。
//! 零第三方依赖：所有烘焙表以原生代码形态嵌入。

/// 钢琴键拼法表（35 条）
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

/// intervalList 槽位；itype 为空串表示缺度（五声等）
pub struct IntervalRef {
    pub itype: &'static str,
    pub num: u8,
}

/// scoreDisplay 对象形态的「度→alterations」（1 或 2 个变音）
pub type DegreeAlter = (u8, &'static [i8]);

/// string（普通符号）或按度分组
pub enum ScoreDisplay {
    Text(&'static str),
    Degrees(&'static [DegreeAlter]),
}

/// 变换原子（omit/add/sus…）；值统一为度数列表
pub type TransformKV = (&'static str, &'static [i8]);

/// 和弦公式（97 条）
pub struct ChordFormulaData {
    pub id: &'static str,
    pub cn_name: &'static str,
    pub name: &'static str,
    pub score_display: &'static str,
    pub interval_list: &'static [Option<IntervalRef>],
    pub tags: &'static [&'static str],
    pub semitones_list: &'static [i8],
    pub notes_num: u8,
    pub degree_to_interval: &'static [(u8, &'static str)],
}

/// 调式（63 条）
pub struct ScaleModeData {
    pub id: &'static str,
    pub itype: &'static str,
    pub cn_name: &'static str,
    pub forte: &'static str,
    pub same_shape_as: &'static str,
    pub interval_list: &'static [Option<IntervalRef>],
    pub semitones_list: &'static [i8],
    pub degree_alterations: &'static [i8],
    pub tags: &'static [&'static str],
}

/// special-set 实体（117 条）
pub struct SpecialSetData {
    pub id: &'static str,
    pub forte: &'static str,
    pub cn_name: &'static str,
    pub name: &'static str,
    pub score_display: ScoreDisplay,
    pub offsets: &'static [i8],
    pub tags: &'static [&'static str],
}

/// 拼写行音位（缺度用 None；名字避开 findByScaleHash 的 SpellingNote）
pub struct ScaleDegreeSpelling {
    pub step: &'static str,
    pub alter: i32,
}

/// 烘焙拼写行（≥3 重升降已在生成期排除）
pub struct ScaleSpellingRow {
    pub tonic_step: &'static str,
    pub tonic_alter: i32,
    pub is_tonic_normal: bool,
    pub is_tonic_enharmonic: bool,
    pub alter_note_count: i32,
    pub alter_sum: i32,
    pub notes_map: [Option<ScaleDegreeSpelling>; 7], // 度数 1-7
}

/// 调式实例（756 条 = 63 调式 × 12 主音）
pub struct ScaleInstance {
    pub piano_key_id_root: i32,
    pub mode_idx: usize, // SCALE_MODES 下标
    pub piano_key_ids: &'static [i32],
    pub piano_key_ids_sorted: &'static [i32],
    pub degree_to_piano_key_id: [i32; 7], // 度数 1-7（下标 d-1），-1=缺度
    pub piano_key_id_to_degree: [i32; 12], // 键 0-11，-1=不在调内
    pub degree_alterations: [i32; 7],     // 槽 0 未用，度数 1-7，-1=缺度
    pub scales: &'static [ScaleSpellingRow],
}

/// 五度圈调号裁决（42 条）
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

/// findChord 哈希表条目
pub struct HashEntry {
    pub piano_key_id_root: u8,
    pub piano_key_symbol_root: &'static str,
    pub formula_id: &'static str,
    pub score_display: ScoreDisplay,
    pub transform: &'static [TransformKV],
    pub cost: f64,
    pub tier: u8,
    pub is_chord_formula: bool,
    pub cn_name: &'static str,
}

/// 12 位掩码（bit i = pianoKeyId i）→ 条目列表
pub struct MaskedChordEntries {
    pub mask: u16,
    pub entries: &'static [HashEntry],
}

/// 调式拼法单音
pub struct SpellingNote {
    pub step: &'static str,
    pub alter: i8,
}

/// 等音拼法层（输出层信息，输入永远走 pianoKeyId）
pub struct Spelling {
    pub root_step: &'static str,
    pub root_alter: i8,
    pub notes: &'static [SpellingNote],
    pub key_signature: i8,
    pub accidentals: &'static [(&'static str, i8)],
    pub is_theoretical: bool,
    pub enharmonic_root: Option<(&'static str, i8)>,
}

/// findByScaleHash 条目
pub struct ScaleHashEntry {
    pub root_piano_key_id: u8,
    pub root_piano_key_symbol: &'static str,
    pub scale_mode_id: &'static str,
    pub cn_name: &'static str,
    pub itype: &'static str,
    pub forte: &'static str,
    pub tags: &'static [&'static str],
    pub alias_mode_ids: &'static [&'static str],
    pub piano_key_ids: &'static [i8],
    pub piano_key_id_to_degree: &'static [(i8, i8)],
    pub degree_alterations: &'static [(i8, i8)],
    pub spellings: &'static [Spelling],
}

/// 12 位掩码 → 调式读法列表
pub struct MaskedScaleEntries {
    pub mask: u16,
    pub entries: &'static [ScaleHashEntry],
}

/// prime form（字典序逗号键）→ 集合论命名
pub struct PcsetNameEntry {
    pub forte: &'static str,
    pub cn_name: &'static str,
    pub name: &'static str,
    pub description: &'static str,
    pub tags: &'static [&'static str],
}

/// findPcset 最近邻扫描的单个实例（97 公式 × 12 根音，公式序×根序）
pub struct NearestChordData {
    pub formula_id: &'static str,
    pub root: u8,
    pub sorted_ids: &'static [i8],
    pub pk_to_degree: &'static [(i8, i8)],
}
