//! 12 位键集掩码工具（bit i = pianoKeyId i），与 typescript/common/keyMask 对齐。

use crate::data;
use std::collections::HashMap;

/// pianoKeyIds → 掩码（自动去重；负值 mod 12 归一）
pub fn key_mask_from_ids(ids: &[i32]) -> u16 {
    let mut mask: u16 = 0;
    for &id in ids {
        let normalized_bit = (((id % 12) + 12) % 12) as u16;
        mask |= 1u16 << normalized_bit;
    }
    mask
}

/// 掩码 → 升序 pianoKeyIds
pub fn ids_from_key_mask(mask: u16) -> Vec<i32> {
    (0..12).filter(|&bit| mask & (1 << bit) != 0).collect()
}

/// 循环移位（低 12 位内）
pub fn rotate(mask: u16, rotation: i32) -> u16 {
    let rotation = rotation.rem_euclid(12) as u32;
    ((mask << rotation) | (mask >> (12 - rotation))) & 0xFFF
}

/// sub 的每个键都在 sup 中
pub fn is_subset_of(sub: u16, sup: u16) -> bool {
    sub & !sup == 0
}

/// 置位数
pub fn popcount(mask: u16) -> u32 {
    mask.count_ones()
}

/// 12 次循环移位中的最小值（旋转不变身份）
pub fn canonical_form(mask: u16) -> u16 {
    (1..12).map(|step| rotate(mask, step)).fold(mask, u16::min)
}

/// 对称差置位数
pub fn mask_distance(left: u16, right: u16) -> u32 {
    popcount(left ^ right)
}

/// 倒影（bit i → bit 12-i；bit 0 不动）
pub fn invert_mask(mask: u16) -> u16 {
    let mut inv = 0u16;
    for bit in 0..12 {
        if mask & (1 << bit) != 0 {
            inv |= 1 << ((12 - bit) % 12);
        }
    }
    inv
}

/// 集合论 prime form 掩码
pub fn prime_form_mask(mask: u16) -> u16 {
    canonical_form(mask).min(canonical_form(invert_mask(mask)))
}

/// 公式根归一化掩码（根音移回 0）
pub fn formula_patterns() -> Vec<(&'static str, u16)> {
    data::CHORD_FORMULAS
        .iter()
        .map(|formula| {
            let mut ids = vec![0i32];
            for &semitone in formula.semitones_list.iter() {
                ids.push(semitone as i32);
            }
            (formula.id, key_mask_from_ids(&ids))
        })
        .collect()
}

/// mask → 公式 id 列表
pub fn pattern_index() -> HashMap<u16, Vec<&'static str>> {
    let mut idx: HashMap<u16, Vec<&'static str>> = HashMap::new();
    for (id, mask) in formula_patterns() {
        idx.entry(mask).or_default().push(id);
    }
    idx
}

/// 对 12 个移位查 pattern_index；命中返回公式 id 与还原根音 (12-k)%12
pub fn transpose_family(mask: u16) -> Option<(Vec<&'static str>, i32)> {
    let idx = pattern_index();
    for shift in 0..12 {
        if let Some(ids) = idx.get(&rotate(mask, shift)) {
            return Some((ids.clone(), (12 - shift) % 12));
        }
    }
    None
}

/// 升序去重（mod 12 归一）
pub fn sorted_unique_ids(ids: &[i32]) -> Vec<i32> {
    let mut set: Vec<i32> = ids.iter().map(|&id| ((id % 12) + 12) % 12).collect();
    set.sort_unstable();
    set.dedup();
    set
}
