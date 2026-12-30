//! 可选 `serde` feature 序列化与往返测试（零额外 dev-dependencies：内置极简内存 `SerdeVal` Serializer/Deserializer）。
//!
//! 运行：`cargo test --manifest-path rust/Cargo.toml --features serde --test serde_roundtrip`

#![cfg(feature = "serde")]

use std::fmt;

use music12::chord::{OriginChordInfo, TransformResult};
use music12::data::{CHORD_FORMULAS, SCALE_MODES, SCALE_PROFILES};
use music12::interval::EqualOptions;
use music12::keysig::KeyTonic;
use music12::prelude::*;
use music12::radix::Radix;

use serde::Serialize;
use serde::de::{self, DeserializeOwned, EnumAccess, MapAccess, SeqAccess, VariantAccess, Visitor};
use serde::ser::{
    self, SerializeMap, SerializeSeq, SerializeStruct, SerializeStructVariant, SerializeTuple,
    SerializeTupleStruct, SerializeTupleVariant,
};

// ==================== 极简内存 Value 树 Serializer / Deserializer ====================

#[derive(Debug, Clone, PartialEq)]
enum Val {
    Unit,
    Bool(bool),
    I64(i64),
    U64(u64),
    F64(f64),
    Char(char),
    Str(String),
    Opt(Option<Box<Val>>),
    Seq(Vec<Val>),
    Map(Vec<(Val, Val)>),
    Enum { variant: String, data: Box<Val> },
}

#[derive(Debug)]
struct ErrMsg(String);

impl fmt::Display for ErrMsg {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.0)
    }
}
impl std::error::Error for ErrMsg {}
impl ser::Error for ErrMsg {
    fn custom<T: fmt::Display>(msg: T) -> Self {
        ErrMsg(msg.to_string())
    }
}
impl de::Error for ErrMsg {
    fn custom<T: fmt::Display>(msg: T) -> Self {
        ErrMsg(msg.to_string())
    }
}

struct ValSerializer;

struct SeqSer(Vec<Val>);
impl SerializeSeq for SeqSer {
    type Ok = Val;
    type Error = ErrMsg;
    fn serialize_element<T: ?Sized + Serialize>(&mut self, value: &T) -> Result<(), ErrMsg> {
        self.0.push(value.serialize(ValSerializer)?);
        Ok(())
    }
    fn end(self) -> Result<Val, ErrMsg> {
        Ok(Val::Seq(self.0))
    }
}
impl SerializeTuple for SeqSer {
    type Ok = Val;
    type Error = ErrMsg;
    fn serialize_element<T: ?Sized + Serialize>(&mut self, value: &T) -> Result<(), ErrMsg> {
        self.0.push(value.serialize(ValSerializer)?);
        Ok(())
    }
    fn end(self) -> Result<Val, ErrMsg> {
        Ok(Val::Seq(self.0))
    }
}
impl SerializeTupleStruct for SeqSer {
    type Ok = Val;
    type Error = ErrMsg;
    fn serialize_field<T: ?Sized + Serialize>(&mut self, value: &T) -> Result<(), ErrMsg> {
        self.0.push(value.serialize(ValSerializer)?);
        Ok(())
    }
    fn end(self) -> Result<Val, ErrMsg> {
        Ok(Val::Seq(self.0))
    }
}

struct TupleVarSer {
    variant: String,
    items: Vec<Val>,
}
impl SerializeTupleVariant for TupleVarSer {
    type Ok = Val;
    type Error = ErrMsg;
    fn serialize_field<T: ?Sized + Serialize>(&mut self, value: &T) -> Result<(), ErrMsg> {
        self.items.push(value.serialize(ValSerializer)?);
        Ok(())
    }
    fn end(self) -> Result<Val, ErrMsg> {
        Ok(Val::Enum {
            variant: self.variant,
            data: Box::new(Val::Seq(self.items)),
        })
    }
}

struct MapSer {
    entries: Vec<(Val, Val)>,
    next_key: Option<Val>,
}
impl SerializeMap for MapSer {
    type Ok = Val;
    type Error = ErrMsg;
    fn serialize_key<T: ?Sized + Serialize>(&mut self, key: &T) -> Result<(), ErrMsg> {
        self.next_key = Some(key.serialize(ValSerializer)?);
        Ok(())
    }
    fn serialize_value<T: ?Sized + Serialize>(&mut self, value: &T) -> Result<(), ErrMsg> {
        let k = self
            .next_key
            .take()
            .ok_or_else(|| ErrMsg("missing key".into()))?;
        self.entries.push((k, value.serialize(ValSerializer)?));
        Ok(())
    }
    fn end(self) -> Result<Val, ErrMsg> {
        Ok(Val::Map(self.entries))
    }
}

struct StructSer(Vec<(Val, Val)>);
impl SerializeStruct for StructSer {
    type Ok = Val;
    type Error = ErrMsg;
    fn serialize_field<T: ?Sized + Serialize>(
        &mut self,
        key: &'static str,
        value: &T,
    ) -> Result<(), ErrMsg> {
        self.0
            .push((Val::Str(key.to_string()), value.serialize(ValSerializer)?));
        Ok(())
    }
    fn end(self) -> Result<Val, ErrMsg> {
        Ok(Val::Map(self.0))
    }
}

struct StructVarSer {
    variant: String,
    fields: Vec<(Val, Val)>,
}
impl SerializeStructVariant for StructVarSer {
    type Ok = Val;
    type Error = ErrMsg;
    fn serialize_field<T: ?Sized + Serialize>(
        &mut self,
        key: &'static str,
        value: &T,
    ) -> Result<(), ErrMsg> {
        self.fields
            .push((Val::Str(key.to_string()), value.serialize(ValSerializer)?));
        Ok(())
    }
    fn end(self) -> Result<Val, ErrMsg> {
        Ok(Val::Enum {
            variant: self.variant,
            data: Box::new(Val::Map(self.fields)),
        })
    }
}

impl ser::Serializer for ValSerializer {
    type Ok = Val;
    type Error = ErrMsg;
    type SerializeSeq = SeqSer;
    type SerializeTuple = SeqSer;
    type SerializeTupleStruct = SeqSer;
    type SerializeTupleVariant = TupleVarSer;
    type SerializeMap = MapSer;
    type SerializeStruct = StructSer;
    type SerializeStructVariant = StructVarSer;

    fn serialize_bool(self, v: bool) -> Result<Val, ErrMsg> {
        Ok(Val::Bool(v))
    }
    fn serialize_i8(self, v: i8) -> Result<Val, ErrMsg> {
        Ok(Val::I64(v as i64))
    }
    fn serialize_i16(self, v: i16) -> Result<Val, ErrMsg> {
        Ok(Val::I64(v as i64))
    }
    fn serialize_i32(self, v: i32) -> Result<Val, ErrMsg> {
        Ok(Val::I64(v as i64))
    }
    fn serialize_i64(self, v: i64) -> Result<Val, ErrMsg> {
        Ok(Val::I64(v))
    }
    fn serialize_u8(self, v: u8) -> Result<Val, ErrMsg> {
        Ok(Val::U64(v as u64))
    }
    fn serialize_u16(self, v: u16) -> Result<Val, ErrMsg> {
        Ok(Val::U64(v as u64))
    }
    fn serialize_u32(self, v: u32) -> Result<Val, ErrMsg> {
        Ok(Val::U64(v as u64))
    }
    fn serialize_u64(self, v: u64) -> Result<Val, ErrMsg> {
        Ok(Val::U64(v))
    }
    fn serialize_f32(self, v: f32) -> Result<Val, ErrMsg> {
        Ok(Val::F64(v as f64))
    }
    fn serialize_f64(self, v: f64) -> Result<Val, ErrMsg> {
        Ok(Val::F64(v))
    }
    fn serialize_char(self, v: char) -> Result<Val, ErrMsg> {
        Ok(Val::Char(v))
    }
    fn serialize_str(self, v: &str) -> Result<Val, ErrMsg> {
        Ok(Val::Str(v.to_string()))
    }
    fn serialize_bytes(self, v: &[u8]) -> Result<Val, ErrMsg> {
        Ok(Val::Seq(v.iter().map(|&b| Val::U64(b as u64)).collect()))
    }
    fn serialize_none(self) -> Result<Val, ErrMsg> {
        Ok(Val::Opt(None))
    }
    fn serialize_some<T: ?Sized + Serialize>(self, value: &T) -> Result<Val, ErrMsg> {
        Ok(Val::Opt(Some(Box::new(value.serialize(ValSerializer)?))))
    }
    fn serialize_unit(self) -> Result<Val, ErrMsg> {
        Ok(Val::Unit)
    }
    fn serialize_unit_struct(self, _: &'static str) -> Result<Val, ErrMsg> {
        Ok(Val::Unit)
    }
    fn serialize_unit_variant(
        self,
        _: &'static str,
        _: u32,
        variant: &'static str,
    ) -> Result<Val, ErrMsg> {
        Ok(Val::Enum {
            variant: variant.to_string(),
            data: Box::new(Val::Unit),
        })
    }
    fn serialize_newtype_struct<T: ?Sized + Serialize>(
        self,
        _: &'static str,
        value: &T,
    ) -> Result<Val, ErrMsg> {
        value.serialize(ValSerializer)
    }
    fn serialize_newtype_variant<T: ?Sized + Serialize>(
        self,
        _: &'static str,
        _: u32,
        variant: &'static str,
        value: &T,
    ) -> Result<Val, ErrMsg> {
        Ok(Val::Enum {
            variant: variant.to_string(),
            data: Box::new(value.serialize(ValSerializer)?),
        })
    }
    fn serialize_seq(self, len: Option<usize>) -> Result<SeqSer, ErrMsg> {
        Ok(SeqSer(Vec::with_capacity(len.unwrap_or(0))))
    }
    fn serialize_tuple(self, len: usize) -> Result<SeqSer, ErrMsg> {
        Ok(SeqSer(Vec::with_capacity(len)))
    }
    fn serialize_tuple_struct(self, _: &'static str, len: usize) -> Result<SeqSer, ErrMsg> {
        Ok(SeqSer(Vec::with_capacity(len)))
    }
    fn serialize_tuple_variant(
        self,
        _: &'static str,
        _: u32,
        variant: &'static str,
        len: usize,
    ) -> Result<TupleVarSer, ErrMsg> {
        Ok(TupleVarSer {
            variant: variant.to_string(),
            items: Vec::with_capacity(len),
        })
    }
    fn serialize_map(self, len: Option<usize>) -> Result<MapSer, ErrMsg> {
        Ok(MapSer {
            entries: Vec::with_capacity(len.unwrap_or(0)),
            next_key: None,
        })
    }
    fn serialize_struct(self, _: &'static str, len: usize) -> Result<StructSer, ErrMsg> {
        Ok(StructSer(Vec::with_capacity(len)))
    }
    fn serialize_struct_variant(
        self,
        _: &'static str,
        _: u32,
        variant: &'static str,
        len: usize,
    ) -> Result<StructVarSer, ErrMsg> {
        Ok(StructVarSer {
            variant: variant.to_string(),
            fields: Vec::with_capacity(len),
        })
    }
}

struct ValDe(Val);

struct SeqDe(std::vec::IntoIter<Val>);
impl<'de> SeqAccess<'de> for SeqDe {
    type Error = ErrMsg;
    fn next_element_seed<T: de::DeserializeSeed<'de>>(
        &mut self,
        seed: T,
    ) -> Result<Option<T::Value>, ErrMsg> {
        match self.0.next() {
            Some(v) => Ok(Some(seed.deserialize(ValDe(v))?)),
            None => Ok(None),
        }
    }
}

struct MapDe {
    iter: std::vec::IntoIter<(Val, Val)>,
    next_val: Option<Val>,
}
impl<'de> MapAccess<'de> for MapDe {
    type Error = ErrMsg;
    fn next_key_seed<K: de::DeserializeSeed<'de>>(
        &mut self,
        seed: K,
    ) -> Result<Option<K::Value>, ErrMsg> {
        match self.iter.next() {
            Some((k, v)) => {
                self.next_val = Some(v);
                Ok(Some(seed.deserialize(ValDe(k))?))
            }
            None => Ok(None),
        }
    }
    fn next_value_seed<V: de::DeserializeSeed<'de>>(
        &mut self,
        seed: V,
    ) -> Result<V::Value, ErrMsg> {
        let v = self
            .next_val
            .take()
            .ok_or_else(|| ErrMsg("missing map value".into()))?;
        seed.deserialize(ValDe(v))
    }
}

struct EnumDe {
    variant: String,
    data: Val,
}
impl<'de> EnumAccess<'de> for EnumDe {
    type Error = ErrMsg;
    type Variant = ValDe;
    fn variant_seed<V: de::DeserializeSeed<'de>>(
        self,
        seed: V,
    ) -> Result<(V::Value, ValDe), ErrMsg> {
        let v = seed.deserialize(ValDe(Val::Str(self.variant)))?;
        Ok((v, ValDe(self.data)))
    }
}
impl<'de> VariantAccess<'de> for ValDe {
    type Error = ErrMsg;
    fn unit_variant(self) -> Result<(), ErrMsg> {
        match self.0 {
            Val::Unit => Ok(()),
            other => Err(ErrMsg(format!("expected unit variant, got {:?}", other))),
        }
    }
    fn newtype_variant_seed<T: de::DeserializeSeed<'de>>(
        self,
        seed: T,
    ) -> Result<T::Value, ErrMsg> {
        seed.deserialize(self)
    }
    fn tuple_variant<V: Visitor<'de>>(self, _: usize, visitor: V) -> Result<V::Value, ErrMsg> {
        match self.0 {
            Val::Seq(v) => visitor.visit_seq(SeqDe(v.into_iter())),
            other => Err(ErrMsg(format!("expected tuple variant, got {:?}", other))),
        }
    }
    fn struct_variant<V: Visitor<'de>>(
        self,
        _: &'static [&'static str],
        visitor: V,
    ) -> Result<V::Value, ErrMsg> {
        match self.0 {
            Val::Map(entries) => visitor.visit_map(MapDe {
                iter: entries.into_iter(),
                next_val: None,
            }),
            other => Err(ErrMsg(format!("expected struct variant, got {:?}", other))),
        }
    }
}

impl<'de> de::Deserializer<'de> for ValDe {
    type Error = ErrMsg;

    fn deserialize_any<V: Visitor<'de>>(self, visitor: V) -> Result<V::Value, ErrMsg> {
        match self.0 {
            Val::Unit => visitor.visit_unit(),
            Val::Bool(b) => visitor.visit_bool(b),
            Val::I64(n) => visitor.visit_i64(n),
            Val::U64(n) => visitor.visit_u64(n),
            Val::F64(n) => visitor.visit_f64(n),
            Val::Char(c) => visitor.visit_char(c),
            Val::Str(s) => visitor.visit_string(s),
            Val::Opt(None) => visitor.visit_none(),
            Val::Opt(Some(inner)) => visitor.visit_some(ValDe(*inner)),
            Val::Seq(items) => visitor.visit_seq(SeqDe(items.into_iter())),
            Val::Map(entries) => visitor.visit_map(MapDe {
                iter: entries.into_iter(),
                next_val: None,
            }),
            Val::Enum { variant, data } => visitor.visit_enum(EnumDe {
                variant,
                data: *data,
            }),
        }
    }

    fn deserialize_option<V: Visitor<'de>>(self, visitor: V) -> Result<V::Value, ErrMsg> {
        match self.0 {
            Val::Opt(None) => visitor.visit_none(),
            Val::Opt(Some(inner)) => visitor.visit_some(ValDe(*inner)),
            other => Err(ErrMsg(format!("expected Opt, got {:?}", other))),
        }
    }

    fn deserialize_enum<V: Visitor<'de>>(
        self,
        _: &'static str,
        _: &'static [&'static str],
        visitor: V,
    ) -> Result<V::Value, ErrMsg> {
        match self.0 {
            Val::Enum { variant, data } => visitor.visit_enum(EnumDe {
                variant,
                data: *data,
            }),
            other => Err(ErrMsg(format!("expected Enum, got {:?}", other))),
        }
    }

    fn deserialize_newtype_struct<V: Visitor<'de>>(
        self,
        _: &'static str,
        visitor: V,
    ) -> Result<V::Value, ErrMsg> {
        visitor.visit_newtype_struct(self)
    }

    serde::forward_to_deserialize_any! {
        bool i8 i16 i32 i64 u8 u16 u32 u64 f32 f64 char str string bytes byte_buf
        unit unit_struct seq tuple tuple_struct map struct identifier ignored_any
    }
}

fn roundtrip<T>(value: &T) -> T
where
    T: Serialize + DeserializeOwned + PartialEq + fmt::Debug,
{
    let serialized = value.serialize(ValSerializer).expect("serialize ok");
    let decoded = T::deserialize(ValDe(serialized)).expect("deserialize ok");
    assert_eq!(&decoded, value);
    decoded
}

fn assert_serializes<T: Serialize>(value: &T) {
    let serialized = value.serialize(ValSerializer).expect("serialize ok");
    assert_ne!(serialized, Val::Unit);
}

#[test]
fn owned_types_serde_roundtrip() {
    let mut chord = Chord::new(0, SkeletonId::Maj7).unwrap();
    chord.set("#11").unwrap();
    roundtrip(&chord);
    roundtrip(&chord.get_preferred_spelling(None));
    roundtrip(&SkeletonId::HalfDim7);
    roundtrip(&TriadSkeletonId::Dim3);

    let parsed = parse_chord_symbol("G7(b9,#11,omit5)/B").unwrap();
    roundtrip(&parsed);
    roundtrip(&parsed.transforms);

    let scale = Scale::new(1, "IONIAN").unwrap();
    roundtrip(&scale);
    roundtrip(&scale.get_preferred_spelling(None));
    roundtrip(&ScaleDegreeRole::Passing);
    roundtrip(&ScaleSystem::ChineseQingyue);
    roundtrip(&ScaleScope::MajorMinor);

    let cfg = FindConfig::new()
        .strict(true)
        .root(0)
        .only_root_position(true)
        .fallback(FallbackMode::Pcset);
    roundtrip(&cfg);

    let nc = find_notes_in_chords("C", None).unwrap();
    roundtrip(&nc[0]);
    let ns = find_notes_in_scales("C", None).unwrap();
    roundtrip(&ns[0]);

    let sdp = find_scale_by_degree_positions(
        &[DegreePositionConstraint {
            piano_key_id: 0,
            as_degree: 1,
        }],
        None,
    )
    .unwrap();
    roundtrip(&sdp[0]);

    let key_ctx = KeyContext {
        tonic_piano_key_id: 5,
        mode: KeyMode::Major,
        stave_alters: Some(-1),
    };
    roundtrip(&key_ctx);
    roundtrip(&FormatChordOptions::default());
    roundtrip(&FormatDegreeOptions::default());
    let simp = simplify_chord(&chord, SimplifyLevel::Practical).unwrap();
    roundtrip(&simp);

    let chroma_cfg = ChromaScoreConfig::default();
    roundtrip(&chroma_cfg);
    let chroma: [f32; 12] = [1.0, 0.0, 0.0, 0.0, 1.0, 0.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0];
    let cands = score_chroma(&chroma, &chroma_cfg).unwrap();
    roundtrip(&cands[0]);
    roundtrip(&WeightedMidiNote {
        midi: 60,
        weight: Some(1.5),
    });

    roundtrip(&Music12Error::ChordParse {
        position: 3,
        reason: "test".into(),
    });
    roundtrip(&CircleOfFifths::new(7));
    roundtrip(&Radix::new(13, 12));
    roundtrip(&EqualOptions::default());
    roundtrip(&OriginChordInfo {
        root_note_piano_key_id: 0,
        notes_panel: [(1, 0), (3, 4), (5, 7)].into_iter().collect(),
    });
    roundtrip(&TransformResult {
        omit: vec![5],
        ..Default::default()
    });
}

#[test]
fn borrowed_view_types_serialize() {
    let found = find_chord(&[60, 64, 67], &FindConfig::default()).unwrap();
    assert_serializes(&found);
    if let FindResult::Chord(reading) = &found[0] {
        assert_serializes(reading);
        assert_serializes(reading.entry);
    }

    let split_entry = find_by_hash(&[0, 3, 4])[0];
    let set_ent = music12::find::restore_set(split_entry).unwrap();
    assert_serializes(&set_ent);

    let pc = find_pcset(&[0, 1, 4]);
    assert_serializes(&pc);

    let sh = find_by_scale_hash(&[0, 2, 4, 5, 7, 9, 11], None).unwrap();
    assert_serializes(&sh[0]);
    assert_serializes(sh[0].entry);

    let note = Note::new("C", 1, 4).unwrap();
    assert_serializes(&note);
    let iv = Interval::new(IntervalType::Maj, 3).unwrap();
    assert_serializes(&iv);
    let kt = KeyTonic {
        step: "C",
        alter: 0,
        stave_alters: 0,
    };
    assert_serializes(&kt);

    assert_serializes(&CHORD_FORMULAS[0]);
    assert_serializes(&SCALE_MODES[0]);
    assert_serializes(&SCALE_PROFILES[0]);
}
