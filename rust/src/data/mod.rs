//! 烘焙数据层（v6.0 零实例巨表架构）：
//! notes / intervals / chord-formulas (97) / scale-modes (45) / scale-profiles (63) /
//! special-sets (117) / fifth (42) / chord-hash-{3..7} / scale-hash (126) / pcset-names。
//! 表内容由 ts-dev/port/generatePortData.ts 生成，永不手改。

pub mod types;

pub use types::*;

#[rustfmt::skip]
mod gen_chord_formulas;
#[rustfmt::skip]
mod gen_chord_hash;
#[rustfmt::skip]
mod gen_fifth;
#[rustfmt::skip]
mod gen_intervals;
#[rustfmt::skip]
mod gen_notes;
#[rustfmt::skip]
mod gen_pcset_names;
#[rustfmt::skip]
mod gen_scale_hash;
#[rustfmt::skip]
mod gen_scale_modes;
#[rustfmt::skip]
mod gen_scale_profiles;
#[rustfmt::skip]
mod gen_special_sets;

pub use gen_chord_formulas::CHORD_FORMULAS;
pub use gen_chord_hash::{CHORD_HASH_3, CHORD_HASH_4, CHORD_HASH_5, CHORD_HASH_6, CHORD_HASH_7};
pub use gen_fifth::FIFTH;
pub use gen_intervals::INTERVALS;
pub use gen_notes::NOTES;
pub use gen_pcset_names::PCSET_NAMES;
pub use gen_scale_hash::SCALE_HASH;
pub use gen_scale_modes::SCALE_MODES;
pub use gen_scale_profiles::SCALE_PROFILES;
pub use gen_special_sets::SPECIAL_SETS;
