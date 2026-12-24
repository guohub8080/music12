import { Chord } from "@chord"
import { unpackFormulaToChord } from "@chord/cls/unpackFormulaToChord"
import { isArray } from "es-toolkit/compat"
import { isNil } from "es-toolkit/predicate"

export type I_HashTransform = Partial<
  Record<"add" | "omit" | "sharp" | "flat", number | number[]>
>

interface I_HashEntryShape {
  pianoKeyIdRoot: number
  formulaId: string
  transform: I_HashTransform
  isChordFormula?: boolean
}

const degreesOf = (value: number | number[] | undefined): number[] => {
  if (isNil(value)) return []
  return isArray(value) ? value : [value]
}

const applyTransform = (chord: Chord, transform: I_HashTransform): void => {
  for (const degree of degreesOf(transform.omit)) chord.setOmit(degree as never)
  for (const degree of degreesOf(transform.sharp)) chord.set(`#${degree}` as never)
  for (const degree of degreesOf(transform.flat)) chord.set(`b${degree}` as never)
  for (const degree of degreesOf(transform.add)) chord.set(degree as never)
}

export const renderTransform = (transform: I_HashTransform): string => {
  const parts: string[] = []
  for (const degree of degreesOf(transform.omit)) parts.push(`omit${degree}`)
  for (const degree of degreesOf(transform.flat)) parts.push(`♭${degree}`)
  for (const degree of degreesOf(transform.sharp)) parts.push(`♯${degree}`)
  for (const degree of degreesOf(transform.add)) parts.push(`add${degree}`)
  return parts.join(" ")
}

/**
 * 哈希条目 → Chord 实例（使用包内私有 unpackFormulaToChord 解包为 18 骨架实例）
 */
export const restoreChord = (entry: I_HashEntryShape): Chord | null => {
  if (entry.isChordFormula === false) return null
  const chord = unpackFormulaToChord(entry.pianoKeyIdRoot, entry.formulaId)
  applyTransform(chord, entry.transform)
  return chord
}

export default restoreChord
