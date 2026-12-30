//! 与 TS 行为对拍的集成测试（基准值来自 static-data 实测 + spec/01 §3）。

use music12::data::{CHORD_HASH_3, NOTES};
use music12::note::Note;
use music12::pianokey;

#[test]
fn symbols_match_ts() {
    assert_eq!(
        pianokey::SYMBOLS,
        ["C", "P", "D", "Q", "E", "F", "X", "G", "Y", "A", "Z", "B"]
    );
    assert_eq!(pianokey::symbol(1), "P");
    assert_eq!(pianokey::symbol(11), "B");
    for id in 0u8..12 {
        assert_eq!(pianokey::is_black(id), matches!(id, 1 | 3 | 6 | 8 | 10));
    }
}

#[test]
fn from_pitch_int_floor_mod() {
    assert_eq!(pianokey::from_pitch_int(48), (4, 0)); // C4
    assert_eq!(pianokey::from_pitch_int(60), (5, 0)); // C5
    assert_eq!(pianokey::from_pitch_int(47), (3, 11)); // B3（C♭4 的 pv 同为 47）
    assert_eq!(pianokey::from_pitch_int(0), (0, 0));
    assert_eq!(pianokey::from_pitch_int(59), (4, 11)); // B4
    // 跨零界负音高（spec/01 §3 + authoritative-theory-audit C.5）
    assert_eq!(pianokey::from_pitch_int(-1), (-1, 11)); // C♭0 / B-1
    assert_eq!(pianokey::from_pitch_int(-2), (-1, 10)); // C𝄫0
}

#[test]
fn mask_of_keysets() {
    assert_eq!(pianokey::mask_of(&[0, 4, 7]), 0x091); // C-E-G
    assert_eq!(pianokey::mask_of(&[0, 1, 3, 4]), 0x1b); // bits 0,1,3,4 = 27
    assert_eq!(pianokey::mask_of(&(0u8..12).collect::<Vec<_>>()), 0xfff);
}

#[test]
fn note_basics() {
    let c4_note = Note::new("C", 0, 4).unwrap();
    assert_eq!(
        (
            c4_note.pitch_value(),
            c4_note.piano_key_id(),
            c4_note.art_name()
        ),
        (48, 0, "C")
    );
    assert_eq!(c4_note.simple_description(), "C4");
    assert_eq!(c4_note.fifth_value(), 0);
    assert!(c4_note.is_normal() && !c4_note.is_black());

    let cs4 = Note::new("C", 1, 4).unwrap();
    assert_eq!((cs4.pitch_value(), cs4.piano_key_id()), (49, 1));
    assert!(cs4.is_black());
    assert_eq!(cs4.fifth_value(), 7);
    assert_eq!(cs4.art_name(), "C♯");

    let eb4 = Note::new("E", -1, 4).unwrap();
    assert_eq!((eb4.pitch_value(), eb4.piano_key_id()), (51, 3));
    assert_eq!(eb4.piano_key_symbol(), "Q");
    assert_eq!(eb4.art_name(), "E♭");
}

#[test]
fn pitch_value_collisions_and_zero_boundary() {
    // 正向非单射：C♭4(4,-1)≡B3(3,11)≡47；B♯3(3,12)≡C4(4,0)≡48；C♭0≡B-1≡-1；B♯-1≡C0≡0
    let cb4 = Note::new("C", -1, 4).unwrap();
    let b3_note = Note::new("B", 0, 3).unwrap();
    assert_eq!(cb4.pitch_value(), 47);
    assert_eq!(b3_note.pitch_value(), 47);
    assert_eq!(cb4.piano_key_id(), 11);
    assert!(!cb4.is_normal());

    let bs3 = Note::new("B", 1, 3).unwrap();
    assert_eq!(
        (bs3.pitch_value(), bs3.piano_key_id(), bs3.semitone()),
        (48, 0, 12)
    );

    let bss3 = Note::new("B", 2, 3).unwrap();
    assert_eq!((bss3.pitch_value(), bss3.piano_key_id()), (49, 1));

    let cb0 = Note::new("C", -1, 0).unwrap();
    let bm1 = Note::new("B", 0, -1).unwrap();
    assert_eq!(cb0.pitch_value(), -1);
    assert_eq!(bm1.pitch_value(), -1);
    assert_eq!(cb0.piano_key_id(), 11);

    let cbb0 = Note::new("C", -2, 0).unwrap();
    assert_eq!((cbb0.pitch_value(), cbb0.piano_key_id()), (-2, 10));

    let bsm1 = Note::new("B", 1, -1).unwrap();
    assert_eq!((bsm1.pitch_value(), bsm1.piano_key_id()), (0, 0));
}

#[test]
fn double_alters() {
    let fss4 = Note::new("F", 2, 4).unwrap();
    assert_eq!((fss4.semitone(), fss4.piano_key_id()), (7, 7));
    assert_eq!(fss4.art_name(), "F♯♯");
    assert_eq!(fss4.math_name(), "F+2");
    assert_eq!(fss4.piano_key_symbol(), "G");

    let dbb4 = Note::new("D", -2, 4).unwrap();
    assert_eq!(
        (dbb4.pitch_value(), dbb4.fifth_value(), dbb4.piano_key_id()),
        (48, -12, 0)
    );
}

#[test]
fn invalid_notes_rejected() {
    assert!(Note::new("H", 0, 4).is_err());
    assert!(Note::new("c", 0, 4).is_err());
    assert!(Note::new("C", 3, 4).is_err());
    assert!(Note::new("C", -3, 4).is_err());
}

#[test]
fn data_table_sanity() {
    assert_eq!(NOTES.len(), 35);
    // 烘焙表端到端探针：C-E-G（mask 0x91）桶内含 maj3@0 读法
    let bucket = CHORD_HASH_3
        .iter()
        .find(|bucket| bucket.mask == 0x091)
        .expect("C-E-G bucket exists");
    assert!(
        bucket
            .entries
            .iter()
            .any(|entry| entry.root_piano_key_id == 0
                && entry.formula_id == "maj3"
                && entry.is_chord_formula)
    );
}
