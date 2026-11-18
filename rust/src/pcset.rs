//! findPcset — 集合论降级读法（fallback:"pcset" 时才触发），与 typescript findPcset 对齐。

use crate::data::{self, NearestChordData};
use crate::keymask;
use crate::pianokey::SYMBOLS;
use std::fmt;

/// 最近邻实例（97 公式 × 12 根音中的等距并列者）
pub struct NearestInfo {
    pub formula_id: &'static str,
    pub root: u8,
    pub transform_string: String,
    pub mask_distance: u32,
}

impl fmt::Debug for NearestInfo {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.debug_struct("NearestInfo")
            .field("formula_id", &self.formula_id)
            .field("root", &self.root)
            .field("transform_string", &self.transform_string)
            .field("mask_distance", &self.mask_distance)
            .finish()
    }
}

/// 集合论身份
#[derive(Debug)]
pub struct PcsetResult {
    pub level: u8,
    pub prime_form_ids: Vec<i32>,
    pub forte: &'static str,
    pub cn_name: &'static str,
    pub name: &'static str,
    pub description: &'static str,
    pub piano_key_ids_sorted: Vec<i32>,
    pub nearest_distance: u32,
    pub nearests: Vec<NearestInfo>,
}

fn key_of(ids: &[i32]) -> String {
    ids.iter()
        .map(|id| id.to_string())
        .collect::<Vec<_>>()
        .join(",")
}

/// 实例相对输入的差量描述：needRoot / omitN / extraS（空 = 完全一致）
fn describe_nearest(inst: &NearestChordData, input_ids: &[i32]) -> String {
    let in_set: std::collections::HashSet<i32> = input_ids.iter().copied().collect();
    let inst_set: std::collections::HashSet<i32> = inst
        .sorted_ids
        .iter()
        .map(|&piano_key_id| piano_key_id as i32)
        .collect();
    let mut need_root = false;
    let mut omitted: Vec<String> = Vec::new();
    let degree_of = |piano_key_id: i8| -> Option<i32> {
        inst.pk_to_degree
            .iter()
            .find(|(entry_pk, _)| *entry_pk as i32 == piano_key_id as i32)
            .map(|(_, degree)| *degree as i32)
    };
    for &piano_key_id in inst.sorted_ids.iter() {
        if in_set.contains(&(piano_key_id as i32)) {
            continue;
        }
        match degree_of(piano_key_id) {
            Some(1) => need_root = true,
            Some(omitted_degree) => omitted.push(omitted_degree.to_string()),
            None => {}
        }
    }
    let extras: Vec<&str> = input_ids
        .iter()
        .filter(|piano_key_id| !inst_set.contains(piano_key_id))
        .map(|piano_key_id| SYMBOLS[*piano_key_id as usize])
        .collect();
    let mut parts: Vec<String> = Vec::new();
    if need_root {
        parts.push("needRoot".to_string());
    }
    if !omitted.is_empty() {
        parts.push(format!("omit{}", omitted.join(",")));
    }
    if !extras.is_empty() {
        parts.push(format!("extra{}", extras.join(",")));
    }
    if parts.is_empty() {
        "(完全一致)".to_string()
    } else {
        parts.join(" ")
    }
}

/// prime form 命名 + 最近邻和弦实例
pub fn find_pcset(ids: &[i32]) -> PcsetResult {
    let sorted = keymask::sorted_unique_ids(ids);
    let input_mask = keymask::key_mask_from_ids(&sorted);
    let pf_ids = keymask::ids_from_key_mask(keymask::prime_form_mask(input_mask));
    let mut result = PcsetResult {
        level: 3,
        prime_form_ids: pf_ids.clone(),
        forte: "",
        cn_name: "",
        name: "",
        description: "",
        piano_key_ids_sorted: sorted.clone(),
        nearest_distance: u32::MAX,
        nearests: Vec::new(),
    };
    if let Some((_, named)) = data::PCSET_NAMES
        .iter()
        .find(|(entry_key, _)| *entry_key == key_of(&pf_ids))
    {
        result.forte = named.forte;
        result.cn_name = named.cn_name;
        result.name = named.name;
        result.description = named.description;
    }
    for inst in data::NEAREST_CHORDS.iter() {
        let inst_mask = keymask::key_mask_from_ids(
            &inst
                .sorted_ids
                .iter()
                .map(|&piano_key_id| piano_key_id as i32)
                .collect::<Vec<_>>(),
        );
        let distance = keymask::mask_distance(input_mask, inst_mask);
        if distance < result.nearest_distance {
            result.nearest_distance = distance;
            result.nearests.clear();
        }
        if distance == result.nearest_distance {
            result.nearests.push(NearestInfo {
                formula_id: inst.formula_id,
                root: inst.root,
                transform_string: describe_nearest(inst, &sorted),
                mask_distance: distance,
            });
        }
    }
    if result.nearest_distance > 4 {
        result.nearests.clear();
    }
    result
}
