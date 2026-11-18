//! 烘焙数据层：9 张生成表（notes/intervals/chord-formulas/scale-modes/
//! special-sets/fifth/chord-hash-{3..7}/scale-hash）+ 类型定义。
//! 表内容由 ts-dev/port/generatePortData.ts 生成，永不手改。

pub mod types;

pub use types::*;

mod gen_chord_formulas;
mod gen_chord_hash;
mod gen_fifth;
mod gen_intervals;
mod gen_nearest_chords;
mod gen_notes;
mod gen_pcset_names;
mod gen_scale_hash;
mod gen_scale_instances;
mod gen_scale_modes;
mod gen_special_sets;

pub use gen_chord_formulas::CHORD_FORMULAS;
pub use gen_chord_hash::{CHORD_HASH_3, CHORD_HASH_4, CHORD_HASH_5, CHORD_HASH_6, CHORD_HASH_7};
pub use gen_fifth::FIFTH;
pub use gen_intervals::INTERVALS;
pub use gen_nearest_chords::NEAREST_CHORDS;
pub use gen_notes::NOTES;
pub use gen_pcset_names::PCSET_NAMES;
pub use gen_scale_hash::SCALE_HASH;
pub use gen_scale_instances::SCALE_INSTANCES;
pub use gen_scale_modes::SCALE_MODES;
pub use gen_special_sets::SPECIAL_SETS;
