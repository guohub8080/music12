use music12::chordformula;
use music12::note_methods::*;
use music12::scalemode;

struct SeqRng {
    v: usize,
}
impl Rng for SeqRng {
    fn below(&mut self, n: usize) -> usize {
        self.v % n
    }
}

#[test]
fn test_chordformula_meta() {
    assert_eq!(chordformula::by_tags(&[]).len(), 97);
    assert_eq!(chordformula::by_tags(&["sus"]).len(), 14);
    let dom = chordformula::by_tags(&["dom", "altered"]);
    assert!(dom.iter().all(|formula| formula.tags.contains(&"dom")));
    assert!(dom.iter().any(|formula| formula.id == "dom7b13"));
    let dom7_meta = chordformula::meta_by_id("dom7").unwrap();
    assert_eq!(dom7_meta.cn_name, "属七");
    assert_eq!(dom7_meta.score_display, "7");
    assert_eq!(
        chordformula::meta_by_id("NOPE").unwrap_err().to_string(),
        "Chord formula not found: NOPE"
    );
    let all = chordformula::all_meta_list();
    assert_eq!(all.len(), 97);
    assert_eq!(all[0].id, "maj3");
}

#[test]
fn test_scalemode_meta() {
    // v6.0: 45 唯一结构 + 63 文化角色档案
    assert_eq!(scalemode::by_tags(&[]).len(), 45);
    assert_eq!(scalemode::get_all_scale_profile_list().len(), 63);
    assert_eq!(scalemode::by_tags(&["melodic-minor"]).len(), 7);
    let penta: Vec<&str> = scalemode::by_tags(&["pentatonic", "chinese"])
        .iter()
        .map(|mode| mode.id)
        .collect();
    assert_eq!(penta, vec!["GONG", "SHANG", "JUE", "ZHI", "YU"]);
    let lyd = scalemode::meta_by_id("LYDIAN").unwrap();
    assert!(lyd.tags.contains(&"#4"));
    // PROMETHEUS Forte 修正为 6-34A
    assert_eq!(scalemode::meta_by_id("PROMETHEUS").unwrap().forte, "6-34A");
    // 兼容档案 ID
    assert_eq!(scalemode::meta_by_id("IONIAN").unwrap().id, "NATURAL_MAJOR");
    assert!(scalemode::meta_by_id("NOPE").is_err());
    assert_eq!(scalemode::all_meta_list().len(), 45);
    assert_eq!(scalemode::all_meta_list()[0].id, "NATURAL_MAJOR");
}

#[test]
fn test_get_note_by_piano_key_id() {
    let white = get_note_by_piano_key_id(0, &ByPianoKeyIdConfig::default()).unwrap();
    assert_eq!(white.len(), 1);
    assert_eq!(white[0].step(), "C");
    let black = get_note_by_piano_key_id(1, &ByPianoKeyIdConfig::default()).unwrap();
    assert_eq!(black.len(), 2);
    // TS 实测：pk0 全等音 = C/B♯/D♭♭ 三条
    let complex = get_note_by_piano_key_id(
        0,
        &ByPianoKeyIdConfig {
            is_complex_included: true,
            ..Default::default()
        },
    )
    .unwrap();
    assert_eq!(complex.len(), 3);
    let oct5 = get_note_by_piano_key_id(
        1,
        &ByPianoKeyIdConfig {
            octave: Some(5),
            ..Default::default()
        },
    )
    .unwrap();
    assert_eq!(oct5[0].octave, 5);
    assert_eq!(
        get_note_by_piano_key_id(12, &ByPianoKeyIdConfig::default())
            .unwrap_err()
            .to_string(),
        "pianoKeyId must be between 0 and 11."
    );
}

#[test]
fn test_upward_gap_and_octave() {
    assert_eq!(get_upward_piano_key_gap(0, 7), 7);
    assert_eq!(get_upward_piano_key_gap(7, 0), 5);
    assert_eq!(get_upward_piano_key_gap(0, 0), 0);
    assert_eq!(get_upward_piano_key_gap(11, 1), 2);

    let mut rng = SeqRng { v: 0 };
    assert_eq!(
        normalize_octave(&mut rng, OctaveChoice::Value(4)).unwrap(),
        4
    );
    let mut rng2 = SeqRng { v: 2 };
    assert_eq!(
        normalize_octave(&mut rng2, OctaveChoice::List(vec![3, 4, 5])).unwrap(),
        5
    );
    let mut rng3 = SeqRng { v: 0 };
    assert_eq!(
        normalize_octave(&mut rng3, OctaveChoice::List(vec![]))
            .unwrap_err()
            .to_string(),
        "Octave array must not be empty."
    );
}

#[test]
fn test_random_notes() {
    let mut rng = SeqRng { v: 0 };
    let white = get_white_random_note(&mut rng, &RandomNoteConfig::default()).unwrap();
    assert_eq!(white.alter(), 0);

    let mut rng2 = SeqRng { v: 0 };
    let black = get_black_random_note(&mut rng2, &RandomNoteConfig::default()).unwrap();
    assert!(black.is_black() && black.is_normal());

    let mut rng3 = SeqRng { v: 0 };
    let casual = get_casual_random_note(&mut rng3, &RandomNoteConfig::default()).unwrap();
    assert_eq!(casual.octave, 4);

    // 遍历性：xorshift 扫 300 轮，白池不出黑、黑池不出白
    let mut rng = Xorshift64::new(42);
    for _ in 0..300 {
        let white_note = get_white_random_note(
            &mut rng,
            &RandomNoteConfig {
                is_normal: Some(false),
                ..Default::default()
            },
        )
        .unwrap();
        assert!(!white_note.is_black());
        let black_note = get_black_random_note(
            &mut rng,
            &RandomNoteConfig {
                is_normal: Some(false),
                ..Default::default()
            },
        )
        .unwrap();
        assert!(black_note.is_black());
    }
}
