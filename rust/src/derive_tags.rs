//! deriveTags — 和弦标签五维度推导（镜像 typescript/ChordFormula/static/deriveTags.ts）。
//! 全部从 intervalList 客观推导；97 条公式与烘焙 tags 全量对拍见 tests/gap_closer.rs。

use crate::data::types::IntervalRef;

/// 三度堆叠链顺序：1→3→5→7→9→11→13。
const STACK_ORDER: [i32; 7] = [1, 3, 5, 7, 9, 11, 13];

/// 非基因度数的标准音程（变音检测基准）。
const NON_GENE_STANDARD: [(i32, &str); 4] = [(5, "p"), (9, "maj"), (11, "p"), (13, "maj")];

/// 从音程列表自动推导和弦的全部标签。
/// 入参形如 [("maj",3),("p",5),("min",7)]；根音度数 1 自动并入。
pub fn derive_tags(interval_list: &[Option<IntervalRef>]) -> Vec<String> {
    let mut degrees = std::collections::HashSet::new();
    let mut interval_map: std::collections::HashMap<i32, &str> = std::collections::HashMap::new();
    degrees.insert(1i32);
    for slot in interval_list.iter().flatten() {
        degrees.insert(slot.num as i32);
        interval_map.insert(slot.num as i32, slot.itype);
    }

    let family_tags = derive_family_tags(&degrees);
    let is_sus = family_tags.first().map(|family_tag| family_tag.as_str()) == Some("sus");

    let mut tags = family_tags;
    if is_sus {
        tags.push(derive_extension_tag(&degrees));
    }
    tags.extend(derive_quality_tags(&interval_map, &degrees));
    tags.extend(derive_alteration_tags(&interval_map));
    tags.extend(derive_structure_tags(&degrees));
    tags
}

/// 几和弦：无三度但有 2/4 → sus；否则按堆叠链连续性取最高级。
fn derive_family_tags(degrees: &std::collections::HashSet<i32>) -> Vec<String> {
    let has3 = degrees.contains(&3);
    let has2 = degrees.contains(&2);
    let has4 = degrees.contains(&4);
    if !has3 && (has2 || has4) {
        return vec!["sus".to_string()];
    }
    let mut family = 3;
    for stack_index in 2..STACK_ORDER.len() {
        let has_prev = degrees.contains(&STACK_ORDER[stack_index - 1]);
        let has_cur = degrees.contains(&STACK_ORDER[stack_index]);
        let stacked_degree = STACK_ORDER[stack_index];
        if has_prev
            && has_cur
            && (stacked_degree == 7
                || stacked_degree == 9
                || stacked_degree == 11
                || stacked_degree == 13)
        {
            family = stacked_degree;
        } else if has_prev && !has_cur {
            break; // 链断了
        }
    }
    vec![format!("chord{}", family)]
}

/// sus 家族扩展级别（最高度数）。
fn derive_extension_tag(degrees: &std::collections::HashSet<i32>) -> String {
    for degree in [13, 11, 9, 7, 5, 3] {
        if degrees.contains(&degree) {
            return format!("ext{}", degree);
        }
    }
    "ext5".to_string()
}

/// 性质标签（3度+5度+7度 音程组合）。
fn derive_quality_tags(
    interval_map: &std::collections::HashMap<i32, &str>,
    degrees: &std::collections::HashSet<i32>,
) -> Vec<String> {
    let third = interval_map.get(&3).copied();
    let fifth = interval_map.get(&5).copied();
    let seventh = interval_map.get(&7).copied();

    // sus 无三度：性质由七度决定
    if !degrees.contains(&3) {
        let mut tags = Vec::new();
        if seventh == Some("maj") {
            tags.push("maj7".to_string());
        } else if seventh == Some("min") {
            tags.push("dom".to_string());
        }
        return tags;
    }

    // 增三和弦（大三 + 增五，无七度）
    if third == Some("maj") && fifth == Some("aug") && seventh.is_none() {
        return vec!["aug".to_string()];
    }

    // 减系（小三 + 减五）
    if third == Some("min") && fifth == Some("dim") {
        return match seventh {
            Some("dim") => vec!["dim".to_string()],
            Some("min") => vec!["halfdim".to_string()],
            Some("maj") => vec!["min".to_string(), "maj7".to_string()],
            _ => vec!["dim".to_string()], // 减三（无七度）
        };
    }

    // 有七度：3度+7度组合
    if seventh == Some("maj") && third == Some("min") {
        return vec!["min".to_string(), "maj7".to_string()];
    }
    if seventh == Some("maj") {
        return vec!["maj7".to_string()];
    }
    if seventh == Some("min") && third == Some("min") {
        return vec!["min".to_string()];
    }
    if seventh == Some("min") {
        return vec!["dom".to_string()];
    }

    // 无七度三和弦
    if third == Some("min") {
        return vec!["min".to_string()];
    }
    if third == Some("maj") {
        return vec!["maj".to_string()];
    }
    Vec::new()
}

/// 变音标签（偏离纯五/大九/纯十一/大十三）。
fn derive_alteration_tags(interval_map: &std::collections::HashMap<i32, &str>) -> Vec<String> {
    let mut tags = Vec::new();
    let mut altered = false;
    // TS Object.entries 数值升序迭代 → 5,9,11,13
    for (degree, standard_type) in NON_GENE_STANDARD {
        let actual = match interval_map.get(&degree) {
            None => continue,
            Some(interval_type) => *interval_type,
        };
        if actual == standard_type {
            continue;
        }
        if !altered {
            tags.push("altered".to_string());
            altered = true;
        }
        let direction = if actual == "aug" || actual == "aug+" {
            "sharp"
        } else {
            "flat"
        };
        tags.push(format!("{}{}", direction, degree));
    }
    tags
}

/// 结构标签：含 6 度 → add6；高音（9/11/13）无 7 度，或含三度且附加 2/4 度（如 maj3add2/min3add2）→ add。
fn derive_structure_tags(degrees: &std::collections::HashSet<i32>) -> Vec<String> {
    let mut tags = Vec::new();
    if degrees.contains(&6) {
        tags.push("add6".to_string());
    }
    let has_upper_without_7 =
        (degrees.contains(&9) || degrees.contains(&11) || degrees.contains(&13))
            && !degrees.contains(&7);
    let has_triad_added_2_or_4 =
        degrees.contains(&3) && (degrees.contains(&2) || degrees.contains(&4));
    if has_upper_without_7 || has_triad_added_2_or_4 {
        tags.push("add".to_string());
    }
    tags
}
