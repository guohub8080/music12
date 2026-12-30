//! `music12` 常用公共接口预导入模块（spec/09 §6.2.1）。

pub use crate::chord::{
    Chord, ChordDegreeInput, ChordDegreeNote, ChordError, ChordSpelling, HashTransform,
    ParsedChordDialect, ParsedChordKind, ParsedChordSymbol, SkeletonId, TriadSkeletonId,
    parse_chord_symbol, parsed_chord_to_chord, spelling_to_notes,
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
