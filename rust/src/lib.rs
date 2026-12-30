//! music12 Rust 移植（v6.0.0）——钢琴键（pianoKeyId 0-11）一等公民乐理库。
//!
//! 移植契约（spec/README + spec/09 §6）：默认零第三方依赖，支持可选 `serde` feature；
//! 数据即代码（烘焙表由 `ts-dev/port/generatePortData.ts` 生成）；行为分歧以 TS 实测与黄金向量为最高裁决。

pub mod chord;
mod chord_format;
mod chord_parse;
pub mod chordformula;
mod chroma;
pub mod data;
pub mod derive_tags;
pub mod error;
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
pub mod prelude;
pub mod radix;
pub mod scale;
pub mod scalemode;

// 根部高频重导出（spec/09 §6.2.1）
pub use crate::chord::{
    Chord, ChordDegreeNote, ChordError, ChordSpelling, HashTransform, ParsedChordDialect,
    ParsedChordKind, ParsedChordSymbol, SkeletonId, TriadSkeletonId, parse_chord_symbol,
    parsed_chord_to_chord, spelling_to_notes,
};
pub use crate::error::Music12Error;
pub use crate::factory::{get_chord, get_interval, get_note, get_scale};
pub use crate::fifth::CircleOfFifths;
pub use crate::find::{
    AccidentalPreference, ChordDisplayTarget, ChordQualityStyle, ChordReading, ChordSymbolStyle,
    ChromaChordCandidate, ChromaPreset, ChromaScoreConfig, DegreeNotationSystem, FallbackMode,
    FindConfig, FindResult, FormatChordInput, FormatChordOptions, FormatDegreeOptions, KeyContext,
    KeyMode, ScaleHashOptions, ScaleHashReading, SetEntity, SimplifiedChord, SimplifyLevel,
    WeightedMidiNote, find_by_hash, find_by_scale_hash, find_chord, find_chord_weighted,
    format_chord_degree, format_chord_symbol, get_bass_piano_key_id, is_inversion, score_chroma,
    simplify_chord, slash_display,
};
pub use crate::interval::{Interval, IntervalError, IntervalType};
pub use crate::note::{InvalidNote, Note};
pub use crate::notes::{
    ChordNotesScope, DegreePositionConstraint, FindNotesInChordsOptions, FindNotesInScalesOptions,
    FindScaleByDegreePositionsOptions, NoteInChordMatch, NoteInScaleMatch, NotesInChordResult,
    NotesInScaleResult, PianoKeyInput, ScaleData, ScaleScope, ScaleScopeSpec, find_notes_in_chords,
    find_notes_in_scales, find_scale_by_degree_positions,
};
pub use crate::pcset::{NearestInfo, PcsetResult, find_pcset};
pub use crate::scale::{Scale, ScaleDegreeNote, ScaleSpelling};
pub use crate::scalemode::{
    ScaleDegreeProfile, ScaleDegreeRole, ScaleProfile, ScaleSystem, get_scale_mode_by_tags,
    get_scale_mode_meta_by_id, get_scale_profile_by_id, get_scale_profiles, resolve_scale_mode_id,
};
