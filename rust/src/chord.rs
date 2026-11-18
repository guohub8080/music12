//! 和弦（root_piano_key_id + chord_formula_id + 变换面板）。
//!
//! 核心设计（对齐 typescript/Chord）：和弦 = 公式元数据 + transformPanel。
//! transformPanel 记录用户变换（升/降/添加/省略/挂留），最终音程面板 =
//! 公式 degreeToIntervalMap + transformPanel。记谱符号由 baseSymbol +
//! 变换面板直接推导（cls_getScoreSymbol 的 sus 检测与分组规则 1:1 移植）。

use std::collections::BTreeMap;
use std::fmt;

use crate::data::types::{ChordFormulaData, IntervalRef};
use crate::data::{CHORD_FORMULAS, NOTES};
use crate::interval::{Interval, IntervalType};
use crate::note::Note;

/// 和弦错误（与 TS RangeError / ChordError / Error 语义一一对应，文本一致）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ChordError(pub String);

impl fmt::Debug for Chord {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.debug_struct("Chord")
            .field("root_piano_key_id", &self.root_piano_key_id)
            .field("formula", &self.meta.id)
            .finish()
    }
}

impl fmt::Display for ChordError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}", self.0)
    }
}
impl std::error::Error for ChordError {}

/// 变换面板：度数 → 变换值（"omit" 或音程类型字符串；空串=未设）。
pub type TransformPanel = BTreeMap<i32, String>;

/// intervalList 元素（类型 + 度数）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct IntervalEntry {
    pub itype: String,
    pub degree: i32,
}

/// 和弦实例。
pub struct Chord {
    /// 根音的钢琴键 ID (0-11)
    pub root_piano_key_id: i32,
    meta: &'static ChordFormulaData,
    transform: TransformPanel,
}

/// 数字路径默认音程类型；度数不在表内返回 ""（静默 no-op，
/// 对齐 TS cls_setChordDegree 数字路径无校验的实测行为：set(8) 不报错）。
fn default_interval(degree: i32) -> &'static str {
    match degree {
        2 | 3 | 6 | 7 | 9 | 13 => "maj",
        4 | 5 | 11 => "p",
        _ => "",
    }
}

impl Chord {
    /// 构造和弦（TS: new Chord(rootPianoKeyId, chordFormulaId)）。
    pub fn new(root_piano_key_id: i32, chord_formula_id: &str) -> Result<Chord, ChordError> {
        if !(0..=11).contains(&root_piano_key_id) {
            return Err(ChordError("rootPianoKeyId must be between 0 and 11".into()));
        }
        let meta = CHORD_FORMULAS
            .iter()
            .find(|f| f.id == chord_formula_id)
            .ok_or_else(|| {
                ChordError(format!(
                    "Chord formula metadata not found: {:?}",
                    chord_formula_id
                ))
            })?;
        Ok(Chord {
            root_piano_key_id,
            meta,
            transform: TransformPanel::new(),
        })
    }

    pub fn chord_formula_id(&self) -> &'static str {
        self.meta.id
    }
    /// 基础符号（不含变换；maj3 为空串）。
    pub fn base_symbol(&self) -> &'static str {
        self.meta.score_display
    }
    pub fn cn_name(&self) -> &'static str {
        self.meta.cn_name
    }
    pub fn name(&self) -> &'static str {
        self.meta.name
    }
    pub fn base_interval_list(&self) -> Vec<&'static IntervalRef> {
        self.meta
            .interval_list
            .iter()
            .filter_map(|r| r.as_ref())
            .collect()
    }
    pub fn semitones_list(&self) -> &'static [i8] {
        self.meta.semitones_list
    }

    /// 字符串度数输入："2" "#2" "2#" "b2" "B2"（# 和 b 不区分大小写和位置）。
    /// 合法度数 ∈ {2,3,4,5,6,7,9,11,13}；maj+#→aug，maj+b→min，p+#→aug，p+b→dim。
    pub fn set(&mut self, input: &str) -> Result<&mut Self, ChordError> {
        let normalized: String = input.to_uppercase().replace('B', "b");
        let bytes = normalized.as_bytes();
        let mut position = 0;
        let length = bytes.len();
        let mut prefix = b' ';
        if position < length && (bytes[position] == b'#' || bytes[position] == b'b') {
            prefix = bytes[position];
            position += 1;
        }
        let digits_start = position;
        while position < length && bytes[position].is_ascii_digit() {
            position += 1;
        }
        if position == digits_start {
            return Err(ChordError(format!("Invalid degree input: {:?}", input)));
        }
        let digits_end = position;
        let mut suffix = b' ';
        if position < length && (bytes[position] == b'#' || bytes[position] == b'b') {
            suffix = bytes[position];
            position += 1;
        }
        if position != length {
            return Err(ChordError(format!("Invalid degree input: {:?}", input)));
        }
        let degree: i32 = normalized[digits_start..digits_end].parse().unwrap();
        match degree {
            2 | 3 | 4 | 5 | 6 | 7 | 9 | 11 | 13 => {}
            _ => return Err(ChordError(format!("Invalid degree: {}", degree))),
        }
        let default_type = default_interval(degree);
        let itype = if prefix == b'#' || suffix == b'#' {
            "aug"
        } else if prefix == b'b' || suffix == b'b' {
            if default_type == "maj" { "min" } else { "dim" }
        } else {
            default_type
        };
        self.transform.insert(degree, itype.to_string());
        Ok(self)
    }

    /// 数字度数输入（TS set(7) 等）。无校验：表外度数写入空值即 no-op。
    pub fn set_num(&mut self, degree: i32) -> &mut Self {
        self.transform
            .insert(degree, default_interval(degree).to_string());
        self
    }

    /// 省略指定度数的音（无校验，动态键照写——omit(8) 记谱为 "(omit8)"）。
    pub fn set_omit(&mut self, degree: i32) -> &mut Self {
        self.transform.insert(degree, "omit".to_string());
        self
    }

    /// 挂留：省略 3 度；susNum==2 加大二度，否则加纯四度（对齐 TS 无校验）。
    pub fn set_sus(&mut self, sus_num: i32) -> &mut Self {
        self.transform.insert(3, "omit".to_string());
        if sus_num == 2 {
            self.transform.insert(2, "maj".to_string());
        } else {
            self.transform.insert(sus_num, "p".to_string());
        }
        self
    }

    /// 清空所有变换。
    pub fn clear_transform(&mut self) {
        self.transform = TransformPanel::new();
    }

    pub fn transform_panel(&self) -> &TransformPanel {
        &self.transform
    }

    /// 是否有变换（任一槽位非空）。
    pub fn is_transformed(&self) -> bool {
        self.transform.values().any(|v| !v.is_empty())
    }

    /// 应用变换后的音程面板：公式 degreeToIntervalMap + transformPanel。
    /// omit 的度数从面板移除（对齐 TS void 语义）。
    pub fn interval_panel(&self) -> BTreeMap<i32, String> {
        let mut panel: BTreeMap<i32, String> = self
            .meta
            .degree_to_interval
            .iter()
            .map(|(degree, interval)| (*degree as i32, interval.to_string()))
            .collect();
        for (&degree, value) in &self.transform {
            if value == "omit" || value.is_empty() {
                panel.remove(&degree);
            } else {
                panel.insert(degree, value.clone());
            }
        }
        panel
    }

    /// 应用变换后的音程列表（按度数升序）。
    pub fn interval_list(&self) -> Vec<IntervalEntry> {
        self.interval_panel()
            .into_iter()
            .filter(|(d, t)| !t.is_empty() && (2..=13).contains(d))
            .map(|(degree, itype)| IntervalEntry { itype, degree })
            .collect()
    }

    /// 钢琴键 ID 列表（按度数顺序，已去重保序）。
    /// 依据音程面板逐项构造 Interval 取半音；表外 (type, degree) 组合返回错误
    /// （对齐 TS getter 抛错行为）。
    pub fn piano_key_ids(&self) -> Result<Vec<i32>, ChordError> {
        let mut piano_key_ids = vec![self.root_piano_key_id];
        for (degree, interval_type) in self.interval_panel() {
            if interval_type.is_empty() {
                continue;
            }
            let itype = IntervalType::parse(&interval_type)
                .ok_or_else(|| ChordError(format!("unknown interval type: {}", interval_type)))?;
            let interval_value =
                Interval::new(itype, degree).map_err(|e| ChordError(e.to_string()))?;
            piano_key_ids
                .push((self.root_piano_key_id + interval_value.semitone_gap).rem_euclid(12));
        }
        let mut seen = std::collections::HashSet::new();
        Ok(piano_key_ids
            .into_iter()
            .filter(|id| seen.insert(*id))
            .collect())
    }

    /// 钢琴键 ID 列表（按音高排序）。
    pub fn piano_key_ids_sorted(&self) -> Result<Vec<i32>, ChordError> {
        let mut ids = self.piano_key_ids()?;
        ids.sort();
        Ok(ids)
    }

    /// 和弦音符数量。
    pub fn notes_num(&self) -> Result<usize, ChordError> {
        Ok(self.piano_key_ids()?.len())
    }

    /// 乐谱符号（含变换）。分组顺序 add → # → b → omit，组内度数升序，
    /// 组间分号连接，整体括号包裹；sus 检测（omit3+add2/add4）优先。
    pub fn score_symbol(&self) -> String {
        let transform = &self.transform;
        let has_omit3 = transform.get(&3).map(|v| v == "omit").unwrap_or(false);
        let has_add2 = transform
            .get(&2)
            .map(|v| !v.is_empty() && v != "omit")
            .unwrap_or(false);
        let has_add4 = transform
            .get(&4)
            .map(|v| !v.is_empty() && v != "omit")
            .unwrap_or(false);

        let mut sus_prefix = "";
        let mut skip: Vec<i32> = Vec::new();
        if has_omit3 {
            if has_add2 {
                sus_prefix = "sus2";
                skip = vec![2, 3];
            } else if has_add4 {
                sus_prefix = "sus4";
                skip = vec![3, 4];
            }
        }

        let mut adds: Vec<i32> = Vec::new();
        let mut omits: Vec<i32> = Vec::new();
        let mut sharps: Vec<i32> = Vec::new();
        let mut flats: Vec<i32> = Vec::new();
        let mut has_transform = false;
        for (&degree, value) in transform {
            if value.is_empty() {
                continue;
            }
            has_transform = true;
            if skip.contains(&degree) {
                continue;
            }
            match value.as_str() {
                "omit" => omits.push(degree),
                "aug" => sharps.push(degree),
                "dim" => flats.push(degree),
                _ => adds.push(degree),
            }
        }

        if !has_transform {
            return self.meta.score_display.to_string();
        }

        let join_nums = |numbers: &[i32]| -> String {
            numbers
                .iter()
                .map(|number| number.to_string())
                .collect::<Vec<_>>()
                .join(",")
        };
        let mut groups: Vec<String> = Vec::new();
        if !adds.is_empty() {
            groups.push(format!("add{}", join_nums(&adds)));
        }
        if !sharps.is_empty() {
            groups.push(
                sharps
                    .iter()
                    .map(|degree| format!("#{}", degree))
                    .collect::<Vec<_>>()
                    .join(","),
            );
        }
        if !flats.is_empty() {
            groups.push(
                flats
                    .iter()
                    .map(|degree| format!("b{}", degree))
                    .collect::<Vec<_>>()
                    .join(","),
            );
        }
        if !omits.is_empty() {
            groups.push(format!("omit{}", join_nums(&omits)));
        }

        if !sus_prefix.is_empty() {
            if !groups.is_empty() {
                return format!("{}({})", sus_prefix, groups.join(";"));
            }
            return sus_prefix.to_string();
        }
        if groups.is_empty() {
            return self.meta.score_display.to_string();
        }
        format!("{}({})", self.meta.score_display, groups.join(";"))
    }

    /// 该钢琴键的常用拼法音符（isNormal 过滤，白键 1 个黑键 2 个）。
    pub fn notes_by_piano_key_id(piano_key_id: i32, octave: i32) -> Vec<Note> {
        NOTES
            .iter()
            .filter(|note| note.piano_key_id as i32 == piano_key_id && note.is_normal)
            .filter_map(|note| Note::new(note.step, note.alter, octave).ok())
            .collect()
    }

    /// 根音的全部常用拼法。
    pub fn get_root_notes(&self, octave: i32) -> Vec<Note> {
        Self::notes_by_piano_key_id(self.root_piano_key_id, octave)
    }

    /// 各 pianoKeyId 的第一个常用拼法音符。
    pub fn get_notes_list(&self, octave: i32) -> Result<Vec<Note>, ChordError> {
        let piano_key_ids = self.piano_key_ids()?;
        let mut out = Vec::new();
        for piano_key_id in piano_key_ids {
            let mut notes_list = Self::notes_by_piano_key_id(piano_key_id, octave);
            if !notes_list.is_empty() {
                out.push(notes_list.remove(0));
            }
        }
        Ok(out)
    }

    /// 简单描述（如 "C4,E4,G4"，默认八度 4）。
    pub fn simple_description(&self) -> Result<String, ChordError> {
        let notes = self.get_notes_list(4)?;
        Ok(notes
            .iter()
            .map(|n| n.simple_description())
            .collect::<Vec<_>>()
            .join(","))
    }
}

// ==================== 变换推导（镜像 getChordTransformByLocationList.ts） ====================

/// 原始和弦信息：根音 + 音符面板（度数 → 钢琴键 ID；缺度不进 map）。
/// TS 侧 notesPanel 是 Record<度数, Note|null>；移植收窄为度数→键，等价且免循环引用。
pub struct OriginChordInfo {
    pub root_note_piano_key_id: i32,
    pub notes_panel: std::collections::HashMap<i32, i32>,
}

/// 变换结果六桶（全部返回，空桶为空 vec，与 TS 恒返回六键对齐）。
#[derive(Default)]
pub struct TransformResult {
    pub omit: Vec<i32>,
    pub min: Vec<i32>,
    pub maj: Vec<i32>,
    pub p: Vec<i32>,
    pub dim: Vec<i32>,
    pub aug: Vec<i32>,
}

/// 半音数 → 桶名（新增音的音程类型）。
fn semitone_to_bucket(gap: i32) -> Option<&'static str> {
    Some(match gap {
        1 | 3 | 8 | 10 => "min",
        2 | 4 | 9 | 11 => "maj",
        5 | 7 => "p",
        6 => "aug",
        _ => return None,
    })
}

/// 半音数 → 度数。
fn semitone_to_degree(gap: i32) -> Option<i32> {
    Some(match gap {
        1 | 2 => 2,
        3 | 4 => 3,
        5 | 6 => 4,
        7 => 5,
        8 | 9 => 6,
        10 | 11 => 7,
        _ => return None,
    })
}

/// 比较原始和弦音符与给定键位，推导变换（omit/add/alter）。
/// 语义：origin∩given=common；origin 有 given 无 → omit（按度数升序）；
/// given 有 origin 无 → 按根音上半音间隔入 min/maj/p/dim/aug 桶（保持 given 顺序）。
pub fn get_chord_transform_by_piano_key_ids(
    origin: &OriginChordInfo,
    given_piano_key_ids: &[i32],
) -> TransformResult {
    let mut result = TransformResult::default();

    // 度数升序（TS 对象整型键迭代即升序）
    let mut degrees: Vec<i32> = origin.notes_panel.keys().copied().collect();
    degrees.sort_unstable();

    let in_given: std::collections::HashSet<i32> = given_piano_key_ids.iter().copied().collect();
    for degree in &degrees {
        let piano_key_id = origin.notes_panel[degree];
        if !in_given.contains(&piano_key_id) {
            result.omit.push(*degree);
        }
    }

    let in_origin: std::collections::HashSet<i32> = degrees
        .iter()
        .map(|degree| origin.notes_panel[degree])
        .collect();
    for id in given_piano_key_ids {
        if in_origin.contains(id) {
            continue;
        }
        let gap = crate::note_methods::get_upward_piano_key_gap(origin.root_note_piano_key_id, *id);
        if let (Some(bucket), Some(found_degree)) =
            (semitone_to_bucket(gap), semitone_to_degree(gap))
        {
            match bucket {
                "min" => result.min.push(found_degree),
                "maj" => result.maj.push(found_degree),
                "p" => result.p.push(found_degree),
                "dim" => result.dim.push(found_degree),
                "aug" => result.aug.push(found_degree),
                _ => {}
            }
        }
    }

    result
}
