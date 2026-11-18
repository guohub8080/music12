//! find 模块对拍测试（向量来自 TS 实测探针）。

use music12::find::{
    FindConfig, FindResult, ScaleHashOptions, chord_name_of, find_by_hash, find_by_scale_hash,
    find_chord, get_bass_piano_key_id, is_inversion, render_transform, restore_chord, restore_set,
    slash_display,
};
use music12::pcset::find_pcset;

fn chord_readings(midi: &[i32], cfg: FindConfig) -> Vec<(String, u8, bool, u8, String, String)> {
    find_chord(midi, &cfg)
        .unwrap()
        .into_iter()
        .map(|result| match result {
            FindResult::Chord(chord_reading) => (
                chord_reading.entry.formula_id.to_string(),
                chord_reading.entry.piano_key_id_root,
                chord_reading.is_exact,
                chord_reading.entry.tier,
                chord_reading.chord_name.clone(),
                chord_reading
                    .entry
                    .transform
                    .iter()
                    .map(|(transform_key, transform_value)| {
                        format!("{}{:?}", transform_key, transform_value)
                    })
                    .collect::<Vec<_>>()
                    .join("+"),
            ),
            FindResult::Pcset(_) => (
                "pcset".to_string(),
                0,
                false,
                0,
                String::new(),
                String::new(),
            ),
        })
        .collect()
}

#[test]
fn basic_vectors() {
    let readings = chord_readings(&[60, 64, 67], FindConfig::default());
    assert_eq!(
        readings,
        vec![
            ("maj3".into(), 0, true, 1, "Cmaj3".into(), "".into()),
            (
                "6sus4".into(),
                7,
                false,
                2,
                "G6sus4".into(),
                "omit[5]".into()
            ),
        ]
    );
    let readings = chord_readings(&[60, 64, 67, 69], FindConfig::default());
    assert_eq!(
        readings,
        vec![
            ("maj3add6".into(), 0, true, 1, "Cmaj3add6".into(), "".into()),
            ("min7".into(), 9, true, 1, "Amin7".into(), "".into()),
        ]
    );
    let readings = chord_readings(&[60, 64, 71], FindConfig::default());
    assert_eq!(
        readings,
        vec![
            (
                "spset-phrygian_sus".into(),
                11,
                true,
                1,
                "B·Phrygian挂留前三音".into(),
                "".into()
            ),
            ("maj7".into(), 0, false, 2, "Cmaj7".into(), "omit[5]".into()),
        ]
    );
    let readings = chord_readings(&[60, 63, 64], FindConfig::default());
    assert_eq!(
        readings,
        vec![(
            "spset-split_third".into(),
            0,
            true,
            1,
            "C·分叉三和弦".into(),
            "".into()
        )]
    );
    let readings = chord_readings(&[60, 63, 66, 69], FindConfig::default());
    assert_eq!(
        readings,
        vec![
            ("dim7".into(), 0, true, 1, "Cdim7".into(), "".into()),
            ("dim7".into(), 3, true, 1, "Qdim7".into(), "".into()),
            ("dim7".into(), 6, true, 1, "Xdim7".into(), "".into()),
            ("dim7".into(), 9, true, 1, "Adim7".into(), "".into()),
        ]
    );
    let readings = chord_readings(&[60, 62, 67, 69, 71], FindConfig::default());
    assert_eq!(
        readings,
        vec![
            (
                "maj13sus2".into(),
                0,
                true,
                1,
                "Cmaj13sus2".into(),
                "".into()
            ),
            (
                "min11".into(),
                9,
                false,
                2,
                "Amin11".into(),
                "omit[5]".into()
            ),
        ]
    );
}

#[test]
fn config_filters() {
    let readings = chord_readings(
        &[60, 64, 67, 69],
        FindConfig {
            root_note_location: Some(0),
            ..Default::default()
        },
    );
    assert_eq!(readings.len(), 1);
    assert_eq!(readings[0].0, "maj3add6");
    let readings = chord_readings(
        &[60, 64, 67, 69],
        FindConfig {
            root_note_location: Some(9),
            ..Default::default()
        },
    );
    assert_eq!(readings[0].0, "min7");
    let readings = chord_readings(
        &[60, 64, 67, 69],
        FindConfig {
            is_strict: true,
            ..Default::default()
        },
    );
    assert_eq!(readings.len(), 2);
    assert!(readings.iter().all(|reading| reading.2));
    let readings = chord_readings(
        &[60, 64, 71],
        FindConfig {
            is_strict: true,
            ..Default::default()
        },
    );
    assert_eq!(readings.len(), 1);
    assert_eq!(readings[0].0, "spset-phrygian_sus");
}

#[test]
fn edge_cases() {
    let err = match find_chord(&[60, 64], &FindConfig::default()) {
        Err(e) => e,
        Ok(v) => panic!("expected err, got {:?} entries", v.len()),
    };
    assert_eq!(err, "Input must contain at least 3 notes.");
    let err = match find_chord(&[60, 60, 72], &FindConfig::default()) {
        Err(e) => e,
        Ok(v) => panic!("expected err, got {:?} entries", v.len()),
    };
    assert_eq!(err, "Input must contain at least 3 unique notes.");
    assert!(
        find_chord(&[0, 1, 2, 3, 4, 5, 6, 7], &FindConfig::default())
            .unwrap()
            .is_empty()
    );
    let readings = find_chord(
        &[0, 1, 2, 3, 4, 5, 6, 7],
        &FindConfig {
            fallback: "pcset".into(),
            ..Default::default()
        },
    )
    .unwrap();
    assert_eq!(readings.len(), 1);
    assert!(matches!(readings[0], FindResult::Pcset(_)));
    // 同 midi 不同八度折叠成同一键集（8 音 midi → 6 键 → 全音六音）
    let readings = chord_readings(&[60, 62, 64, 66, 68, 70, 72, 74], FindConfig::default());
    assert_eq!(
        readings,
        vec![(
            "spset-whole_tone".into(),
            0,
            true,
            1,
            "C·全音六音".into(),
            "".into()
        )]
    );
    // [0,4,7,10] 桶：德国增六在前，dom7 在后
    let readings = chord_readings(&[60, 64, 67, 70], FindConfig::default());
    assert_eq!(readings[0].4, "E·德国增六");
    assert_eq!(readings[1].0, "dom7");
    assert!(readings[1].2);
}

#[test]
fn restore_entities() {
    let split_third_entry = find_by_hash(&[0, 3, 4])[0];
    let split_third_set = restore_set(split_third_entry).unwrap();
    assert_eq!(split_third_set.set_id, "spset-split_third");
    assert_eq!(split_third_set.cn_name, "分叉三和弦");
    assert_eq!(split_third_set.forte, "3-3A");
    assert_eq!(split_third_set.piano_key_ids, vec![0, 3, 4]);

    let maj3_entry = find_by_hash(&[0, 4, 7])[0];
    let maj3_chord = restore_chord(maj3_entry).unwrap().unwrap();
    assert_eq!(maj3_chord.piano_key_ids().unwrap(), vec![0, 4, 7]);
    assert_eq!(maj3_chord.score_symbol(), "");

    let omit5_hits = find_by_hash(&[0, 4, 11]);
    let maj7_omit5 = omit5_hits
        .iter()
        .find(|entry| entry.formula_id == "maj7")
        .unwrap();
    let maj7_omit5_chord = restore_chord(maj7_omit5).unwrap().unwrap();
    assert_eq!(maj7_omit5_chord.piano_key_ids().unwrap(), vec![0, 4, 11]);
    assert_eq!(maj7_omit5_chord.score_symbol(), "M7(omit5)");

    assert_eq!(render_transform(maj7_omit5.transform), "omit5");
    assert_eq!(chord_name_of(maj7_omit5), "Cmaj7");
}

#[test]
fn bass_utils() {
    assert_eq!(get_bass_piano_key_id(&[64, 67, 72]).unwrap(), 4);
    assert_eq!(
        get_bass_piano_key_id(&[]).unwrap_err(),
        "Input must be a non-empty array."
    );
    let maj3 = find_by_hash(&[0, 4, 7])[0];
    assert!(is_inversion(maj3, &[64, 67, 72]).unwrap());
    assert!(!is_inversion(maj3, &[60, 64, 67]).unwrap());
    assert_eq!(slash_display(maj3, &[64, 67, 72], "").unwrap(), "C/E");
    let dom7e = find_by_hash(&[0, 4, 7, 10])
        .into_iter()
        .find(|entry| entry.is_chord_formula)
        .unwrap();
    assert_eq!(slash_display(dom7e, &[64, 67, 72, 76], "").unwrap(), "C7/E");
}

#[test]
fn pcset_results() {
    let phrygic_pcset = find_pcset(&[0, 1, 4]);
    assert_eq!(phrygic_pcset.prime_form_ids, vec![0, 1, 4]);
    assert_eq!(phrygic_pcset.forte, "3-3");
    assert_eq!(phrygic_pcset.cn_name, "半音叠大三组");
    assert_eq!(phrygic_pcset.nearest_distance, 1);
    assert!(phrygic_pcset.nearests.len() >= 3);
    assert_eq!(phrygic_pcset.nearests[0].formula_id, "minmaj7");
    assert_eq!(phrygic_pcset.nearests[0].transform_string, "omit5");
    assert_eq!(phrygic_pcset.nearests[0].mask_distance, 1);

    let whole_tone = find_pcset(&[0, 2, 4, 6, 8, 10]);
    assert_eq!(whole_tone.nearest_distance, 1);
    assert_eq!(whole_tone.nearests.len(), 12);
    assert_eq!(whole_tone.nearests[0].formula_id, "dom9#5");
    assert_eq!(whole_tone.nearests[0].root, 0);
    assert_eq!(whole_tone.nearests[0].transform_string, "extraX");
    assert_eq!(whole_tone.forte, "");
}

#[test]
fn scale_hash_results() {
    let ids = [0, 2, 4, 5, 7, 9, 11];
    let names: Vec<String> = find_by_scale_hash(&ids, None)
        .into_iter()
        .map(|reading| reading.scale_name)
        .collect();
    assert_eq!(
        names,
        vec![
            "C·自然大调",
            "F·Lydian",
            "G·Mixolydian",
            "A·自然小调",
            "D·Dorian",
            "E·Phrygian",
            "B·Locrian"
        ]
    );
    let one = find_by_scale_hash(
        &ids,
        Some(&ScaleHashOptions {
            scale_mode_ids: vec!["DORIAN"],
            ..Default::default()
        }),
    );
    assert_eq!(one.len(), 1);
    assert_eq!(one[0].scale_name, "D·Dorian");
    let excl = find_by_scale_hash(
        &ids,
        Some(&ScaleHashOptions {
            exclude_as_root: Some(0),
            ..Default::default()
        }),
    );
    assert_eq!(excl.len(), 6);
    assert_eq!(excl[0].scale_name, "F·Lydian");
    let sharp: Vec<String> = find_by_scale_hash(&[1, 3, 5, 6, 8, 10, 0], None)
        .into_iter()
        .map(|reading| reading.entry.root_piano_key_symbol.to_string())
        .collect();
    assert_eq!(sharp, vec!["P", "X", "Y", "Z", "Q", "F", "C"]);
}
