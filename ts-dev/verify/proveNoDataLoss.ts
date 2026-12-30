// @ts-nocheck
// 验证 v6.0 零实例巨表架构：所有 97×12 和弦与 45×12 音阶的客观键集与位掩码均实时无损推导
import { values } from "es-toolkit/compat"
import { CHORD_FORMULA_META_MAP } from "../../typescript/ChordFormula/static/chord-formula-data"
import { unpackFormulaToChord } from "../../typescript/Chord/cls/unpackFormulaToChord"
import { SCALE_MODE_META_MAP } from "../../typescript/ScaleMode/static/scale-mode-data"
import { Scale } from "../../typescript/Scale"
import { idsFromKeyMask, rotate } from "../../typescript/common/keyMask"

let checked = 0
let mismatch = 0

for (const meta of values(CHORD_FORMULA_META_MAP)) {
  for (let root = 0; root < 12; root++) {
    checked++
    const chord = unpackFormulaToChord(root, meta.chordFormulaId)
    const expectedMask = rotate(meta.baseKeyMask, root)
    const expectedSorted = idsFromKeyMask(expectedMask)
    if (
      chord.keyMask !== expectedMask ||
      JSON.stringify(chord.pianoKeyIdsSorted) !== JSON.stringify(expectedSorted)
    ) {
      mismatch++
      console.log(`✗ Chord ${meta.chordFormulaId}@${root}`)
    }
  }
}

for (const mode of values(SCALE_MODE_META_MAP)) {
  for (let root = 0; root < 12; root++) {
    checked++
    const scale = new Scale(root, mode.scaleModeId)
    const expectedMask = rotate(mode.baseKeyMask, root)
    const expectedSorted = idsFromKeyMask(expectedMask)
    if (
      scale.keyMask !== expectedMask ||
      JSON.stringify(scale.pianoKeyIdsSorted) !== JSON.stringify(expectedSorted)
    ) {
      mismatch++
      console.log(`✗ Scale ${mode.scaleModeId}@${root}`)
    }
  }
}

console.log(`零实例表无损验证: ${checked} 项 (97×12 和弦 + 45×12 音阶) | 不一致: ${mismatch}`)
process.exit(mismatch === 0 ? 0 : 1)
