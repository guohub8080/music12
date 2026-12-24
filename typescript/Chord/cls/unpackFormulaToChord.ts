import { isNil, isNotNil } from "es-toolkit/predicate"
import { ChordError } from "@common/processError/errorTypes"
import { CHORD_DEGREES } from "@chord-formula/static/deriveSkeleton"
import { CHORD_FORMULA_META_MAP } from "@chord-formula/static/chord-formula-data"
import { DEFAULT_CHORD_DEGREE_INTERVAL } from "./classFn/cls_setChordDegree"
import { Chord } from "./ChordClass"

/**
 * 包内私有解包器：将内部 97 词典条目拆包为标准 18 骨架 Chord 实例（专供 restoreChord 等内部引擎使用，不向使用端新建入口暴露）
 */
export const unpackFormulaToChord = (
  rootPianoKeyId: number,
  formulaId: string,
): Chord => {
  const meta = CHORD_FORMULA_META_MAP[formulaId]
  if (isNil(meta)) {
    throw new ChordError(`Chord formula metadata not found: "${formulaId}"`)
  }

  const chord = new Chord(rootPianoKeyId, meta.skeletonId)
  for (const deg of CHORD_DEGREES) {
    const val = meta.decorations[`${deg}`]
    if (isNil(val)) continue
    if (val === "omit") {
      chord.setOmit(deg)
    } else {
      const std = DEFAULT_CHORD_DEGREE_INTERVAL[deg]
      if (val === std) {
        chord.set(deg)
      } else if (val === "aug") {
        chord.set(`#${deg}`)
      } else if (
        (std === "maj" && val === "min") ||
        (std === "p" && val === "dim")
      ) {
        chord.set(`b${deg}`)
      } else if (isNotNil(val)) {
        chord.set(deg)
      }
    }
  }
  return chord
}
