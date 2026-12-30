//! 统一错误类型 `Music12Error`（spec/09 §6.2.2）。

use std::fmt;

use crate::chord::ChordError;
use crate::interval::IntervalError;
use crate::note::InvalidNote;

/// `music12` 统一错误枚举，覆盖音符、音程、和弦、解析、输入域校验、查找缺失与理论调超界。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
#[non_exhaustive]
pub enum Music12Error {
    /// 非法音符（step ∉ C..B 或 |alter| > 2）
    InvalidNote,
    /// 和弦领域错误（骨架、装饰冲突、第三层和弦拼写超界等）
    Chord(ChordError),
    /// 音程领域错误
    Interval(IntervalError),
    /// 和弦符号解析错误（携带字符偏移与原因）
    ChordParse { position: usize, reason: String },
    /// 参数值越界或格式不合法
    InvalidInput(String),
    /// 目标实体未找到（公式、调式、档案、五度圈等）
    NotFound(String),
    /// 理论调无圈位座位或音阶第三层拼写触发三重升降（|alter| >= 3）
    TheoreticalKey(String),
}

impl fmt::Display for Music12Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Music12Error::InvalidNote => write!(f, "{}", InvalidNote),
            Music12Error::Chord(err) => write!(f, "{}", err),
            Music12Error::Interval(err) => write!(f, "{}", err),
            Music12Error::ChordParse { position, reason } => {
                if *position == 0 {
                    write!(f, "{}", reason)
                } else {
                    write!(f, "{} (at offset {})", reason, position)
                }
            }
            Music12Error::InvalidInput(msg) => write!(f, "{}", msg),
            Music12Error::NotFound(msg) => write!(f, "{}", msg),
            Music12Error::TheoreticalKey(msg) => write!(f, "{}", msg),
        }
    }
}

impl std::error::Error for Music12Error {
    fn source(&self) -> Option<&(dyn std::error::Error + 'static)> {
        match self {
            Music12Error::InvalidNote => None,
            Music12Error::Chord(err) => Some(err),
            Music12Error::Interval(err) => Some(err),
            Music12Error::ChordParse { .. }
            | Music12Error::InvalidInput(_)
            | Music12Error::NotFound(_)
            | Music12Error::TheoreticalKey(_) => None,
        }
    }
}

impl From<ChordError> for Music12Error {
    fn from(err: ChordError) -> Self {
        Music12Error::Chord(err)
    }
}

impl From<IntervalError> for Music12Error {
    fn from(err: IntervalError) -> Self {
        Music12Error::Interval(err)
    }
}

impl From<InvalidNote> for Music12Error {
    fn from(_: InvalidNote) -> Self {
        Music12Error::InvalidNote
    }
}
