//! 钢琴键（pianoKeyId 0-11）一等公民抽象。
//!
//! pianoKeyId 不带八度：C4/C5/C3 的 pianoKeyId 都是 0。黑键有两个名字
//!（C♯=D♭=1），符号层用单字母：白键 C D E F G A B，黑键 P Q X Y Z。

/// 十二个钢琴键常量
pub const C: u8 = 0;
pub const P: u8 = 1; // C♯/D♭
pub const D: u8 = 2;
pub const Q: u8 = 3; // D♯/E♭
pub const E: u8 = 4;
pub const F: u8 = 5;
pub const X: u8 = 6; // F♯/G♭
pub const G: u8 = 7;
pub const Y: u8 = 8; // G♯/A♭
pub const A: u8 = 9;
pub const Z: u8 = 10; // A♯/B♭
pub const B: u8 = 11;

/// 与 TS PianoKey.SYMBOLS 一致（哈希表键=符号字母）
pub const SYMBOLS: [&str; 12] = ["C", "P", "D", "Q", "E", "F", "X", "G", "Y", "A", "Z", "B"];

/// 返回钢琴键的单字母符号；id 越界 panic（TS 同为直接索引）。
pub fn symbol(id: u8) -> &'static str {
    SYMBOLS[id as usize]
}

/// 是否黑键（1,3,6,8,10 五个）。
pub fn is_black(id: u8) -> bool {
    matches!(id, 1 | 3 | 6 | 8 | 10)
}

/// pitchValue → (实际八度, pianoKeyId)（floor/mod 双射，pv ≥ 0）。
/// 注意这是「实际八度」：pv=47 → (3, 11) 即 B3；C♭4 的 pv 同为 47。
pub fn from_pitch_int(pv: i32) -> (i32, u8) {
    (pv.div_euclid(12), pv.rem_euclid(12) as u8)
}

/// pianoKeyId 集合 → 12 位掩码（bit i = 键 i）。哈希表键的数值形态。
pub fn mask_of(ids: &[u8]) -> u16 {
    ids.iter()
        .fold(0u16, |mask, &piano_key_id| mask | (1 << piano_key_id))
}
