export default {
  // 自然七调式（含 Ionian / Aeolian 档案键）
  NaturalMajor: "NATURAL_MAJOR",
  Ionian: "IONIAN",
  Lydian: "LYDIAN",
  Mixolydian: "MIXOLYDIAN",
  NaturalMinor: "NATURAL_MINOR",
  Aeolian: "AEOLIAN",
  Dorian: "DORIAN",
  Phrygian: "PHRYGIAN",
  Locrian: "LOCRIAN",

  // 和声大调族
  HarmonicMajor: "HARMONIC_MAJOR",
  DorianFlat5: "DORIAN_FLAT5",
  PhrygianFlat4: "PHRYGIAN_FLAT4",
  LydianFlat3: "LYDIAN_FLAT3",
  MixolydianFlat2: "MIXOLYDIAN_FLAT2",
  LydianAugmentedSharp2: "LYDIAN_AUGMENTED_SHARP2",
  LocrianDoubleFlat7: "LOCRIAN_DOUBLE_FLAT7",

  // 和声小调族
  HarmonicMinor: "HARMONIC_MINOR",
  PhrygianDominant: "PHRYGIAN_DOMINANT",
  LocrianSharp6: "LOCRIAN_SHARP6",
  IonianSharp5: "IONIAN_SHARP5",
  DorianSharp4: "DORIAN_SHARP4",
  LydianSharp2: "LYDIAN_SHARP2",
  UltraLocrian: "ULTRA_LOCRIAN",

  // 旋律大调族
  MelodicMajorDescending: "MELODIC_MAJOR_DESCENDING",

  // 旋律小调族
  MelodicMinorAscending: "MELODIC_MINOR_ASCENDING",
  LydianDominant: "LYDIAN_DOMINANT",
  DorianFlat2: "DORIAN_FLAT2",
  LydianAugmented: "LYDIAN_AUGMENTED",
  LocrianSharp2: "LOCRIAN_SHARP2",
  MixolydianFlat6: "MIXOLYDIAN_FLAT6",
  Altered: "ALTERED",

  // 双重和声大调族
  DoubleHarmonicMajor: "DOUBLE_HARMONIC_MAJOR",
  HungarianMinor: "HUNGARIAN_MINOR",
  Oriental: "ORIENTAL",
  IonianSharp2Sharp5: "IONIAN_SHARP2_SHARP5",
  LydianSharp2Sharp6: "LYDIAN_SHARP2_SHARP6",
  Ultraphrygian: "ULTRAPHRYGIAN",

  // 其他常用
  NeapolitanMajor: "NEAPOLITAN_MAJOR",
  NeapolitanMinor: "NEAPOLITAN_MINOR",
  HungarianMajor: "HUNGARIAN_MAJOR",

  // 对称/特构六声
  WholeTone: "WHOLE_TONE",
  Prometheus: "PROMETHEUS",
  Augmented: "AUGMENTED",

  // 中国五声调式
  Gong: "GONG",
  Shang: "SHANG",
  Jue: "JUE",
  Zhi: "ZHI",
  Yu: "YU",

  // 中国雅乐七声调式档案
  YaYueGong: "YA_YUE_GONG",
  YaYueShang: "YA_YUE_SHANG",
  YaYueJue: "YA_YUE_JUE",
  YaYueZhi: "YA_YUE_ZHI",
  YaYueYu: "YA_YUE_YU",

  // 中国清乐七声调式档案
  QingYueGong: "QING_YUE_GONG",
  QingYueShang: "QING_YUE_SHANG",
  QingYueJue: "QING_YUE_JUE",
  QingYueZhi: "QING_YUE_ZHI",
  QingYueYu: "QING_YUE_YU",

  // 中国燕乐七声调式档案
  YanYueGong: "YAN_YUE_GONG",
  YanYueShang: "YAN_YUE_SHANG",
  YanYueJue: "YAN_YUE_JUE",
  YanYueZhi: "YAN_YUE_ZHI",
  YanYueYu: "YAN_YUE_YU",
} as const
