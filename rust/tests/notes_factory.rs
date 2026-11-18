use music12::factory::*;
use music12::notes::{
    DegreePositionConstraint, are_notes_in_scale, find_note_degree_in_all_scales,
    find_note_degree_in_scale, find_notes_in_scales, find_scale_by_degree_positions,
};

#[test]
fn test_find_notes_in_scales() {
    let results = find_notes_in_scales(&[0, 4, 7], &[]);
    assert!(!results.is_empty());
    for reading in &results {
        assert_eq!(reading.note_degrees.len(), 3);
    }
    let all = find_notes_in_scales(&(0..12).collect::<Vec<_>>(), &[]);
    assert!(all.is_empty());
    // C-E-G 在 C 大调是 1/3/5 度
    let c_major_reading = results
        .iter()
        .find(|reading| {
            reading.instance.piano_key_id_root == 0
                && music12::data::SCALE_MODES[reading.instance.mode_idx].id == "NATURAL_MAJOR"
        })
        .expect("C major in results");
    assert_eq!(c_major_reading.note_degrees[0].degree, 1);
    assert_eq!(c_major_reading.note_degrees[1].degree, 3);
    assert_eq!(c_major_reading.note_degrees[2].degree, 5);
}

#[test]
fn test_are_notes_in_scale() {
    assert!(are_notes_in_scale(&[0, 4, 7], 0, "NATURAL_MAJOR"));
    assert!(!are_notes_in_scale(&[0, 3, 7], 0, "NATURAL_MAJOR"));
    // C-E-G 都在 F 大调音集内
    assert!(are_notes_in_scale(&[0, 4, 7], 5, "NATURAL_MAJOR"));
    assert!(!are_notes_in_scale(&[0, 1, 4], 0, "NATURAL_MAJOR"));
}

#[test]
fn test_find_note_degree_in_all_scales() {
    let results = find_note_degree_in_all_scales(0, &[]);
    assert!(!results.is_empty());
    for reading in &results {
        assert!(
            !(reading.instance.piano_key_id_root == 0
                && music12::data::SCALE_MODES[reading.instance.mode_idx].id == "NATURAL_MAJOR"),
            "root-as-tonic scales must be excluded"
        );
    }
}

#[test]
fn test_find_note_degree_in_scale() {
    assert_eq!(find_note_degree_in_scale(4, 0, "NATURAL_MAJOR"), Some(3));
    assert_eq!(find_note_degree_in_scale(7, 0, "NATURAL_MAJOR"), Some(5));
    assert_eq!(find_note_degree_in_scale(1, 0, "NATURAL_MAJOR"), None);
}

#[test]
fn test_find_scale_by_degree_positions() {
    let matches = find_scale_by_degree_positions(&[
        DegreePositionConstraint {
            piano_key_id: 0,
            as_degree: 1,
        },
        DegreePositionConstraint {
            piano_key_id: 4,
            as_degree: 3,
        },
    ]);
    assert!(!matches.is_empty());
    assert!(
        matches
            .iter()
            .any(|entry| entry.root_note_piano_key == 0 && entry.scale_mode_id == "NATURAL_MAJOR")
    );
    assert!(
        matches
            .iter()
            .any(|entry| entry.root_note_piano_key == 0 && entry.scale_mode_id == "LYDIAN")
    );

    let r_min = find_scale_by_degree_positions(&[
        DegreePositionConstraint {
            piano_key_id: 0,
            as_degree: 1,
        },
        DegreePositionConstraint {
            piano_key_id: 3,
            as_degree: 3,
        },
    ]);
    assert!(
        r_min
            .iter()
            .any(|entry| entry.scale_mode_id == "NATURAL_MINOR")
    );
    assert!(
        !r_min
            .iter()
            .any(|entry| entry.scale_mode_id == "NATURAL_MAJOR")
    );

    // 复音程 10 归一到 3
    let r10 = find_scale_by_degree_positions(&[
        DegreePositionConstraint {
            piano_key_id: 0,
            as_degree: 1,
        },
        DegreePositionConstraint {
            piano_key_id: 4,
            as_degree: 10,
        },
    ]);
    assert!(
        r10.iter()
            .any(|entry| entry.root_note_piano_key == 0 && entry.scale_mode_id == "NATURAL_MAJOR")
    );

    assert!(find_scale_by_degree_positions(&[]).is_empty());
}

#[test]
fn test_factory_get_note() {
    let note_c = get_note("c", 0, 4).unwrap();
    assert_eq!(note_c.meta.step, "C");
    assert_eq!(note_c.octave, 4);
    let note_d = get_note_default_octave("D", -1).unwrap();
    assert_eq!(note_d.octave, 5);
    assert_eq!(get_note("H", 0, 4).err().unwrap(), "Invalid step.");
    assert_eq!(get_note("C", 3, 4).err().unwrap(), "Invalid alter.");
}

#[test]
fn test_factory_get_interval() {
    let major_third = get_interval(" maj ", 3).unwrap();
    assert_eq!(major_third.semitone_gap, 4);
}

#[test]
fn test_factory_get_chord() {
    let c_maj7 = get_chord("C", 0, "maj7").unwrap();
    assert_eq!(c_maj7.piano_key_ids().unwrap(), vec![0, 4, 7, 11]);
    assert!(get_chord("H", 0, "maj7").is_err());
}

#[test]
fn test_factory_get_scale() {
    let c_major = get_scale("C", 0, " natural_major ").unwrap();
    assert_eq!(c_major.piano_key_ids(), vec![0, 2, 4, 5, 7, 9, 11]);
    assert_eq!(c_major.get_alter_sum("C", None).unwrap(), 0);
    let c_minor = get_scale("C", 0, "NATURAL_MINOR").unwrap();
    assert_eq!(c_minor.get_alter_sum("C", None).unwrap(), -3);
    assert!(get_scale("Z", 0, "NATURAL_MAJOR").is_err());
}
