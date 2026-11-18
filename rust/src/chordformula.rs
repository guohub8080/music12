//! 和弦公式查询三件——与 typescript/ChordFormula/methods/ 对齐。

use crate::data::CHORD_FORMULAS;
use crate::data::types::ChordFormulaData;

/// 标签交集查询（镜像 getChordFormulaByTags：必须同时含所有标签；空标签返回全部）。
pub fn by_tags(tags: &[&str]) -> Vec<&'static ChordFormulaData> {
    CHORD_FORMULAS
        .iter()
        .filter(|formula| tags.iter().all(|tag| formula.tags.contains(tag)))
        .collect()
}

/// 按公式 ID 取元数据；未知 ID 报错（错误串与 TS 逐字一致）。
pub fn meta_by_id(chord_formula_id: &str) -> Result<&'static ChordFormulaData, String> {
    CHORD_FORMULAS
        .iter()
        .find(|formula| formula.id == chord_formula_id)
        .ok_or_else(|| format!("Chord formula not found: {}", chord_formula_id))
}

/// 全部公式元数据（定义序，97 条）。
pub fn all_meta_list() -> Vec<&'static ChordFormulaData> {
    CHORD_FORMULAS.iter().collect()
}
