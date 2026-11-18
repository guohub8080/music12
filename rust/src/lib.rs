//! music12 Rust 移植——钢琴键（pianoKeyId 0-11）一等公民乐理库。
//!
//! 移植契约（spec/README）：纯计算零第三方依赖；数据即代码（烘焙表由
//! ts-dev/port/generatePortData.ts 从 static-data 生成）；行为分歧以 TS 实测为最高裁决。

pub mod chord;
pub mod chordformula;
pub mod data;
pub mod derive_tags;
pub mod factory;
pub mod fifth;
pub mod find;
pub mod groups;
pub mod interval;
pub mod keymask;
pub mod keysig;
pub mod note;
pub mod note_methods;
pub mod notes;
pub mod pcset;
pub mod pianokey;
pub mod radix;
pub mod scale;
pub mod scalemode;
