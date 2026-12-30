import specialSetsJson from "@static-data/special-sets.json"
import { isNil } from "es-toolkit/predicate"
import type { I_HashTransform } from "./restoreChord"

interface I_SpecialSetDef {
  cnName: string
  name: string
  forte: string
  scoreDisplay: Record<string, number | number[]>
  offsets: number[]
  tags: string[]
}

interface I_HashSetEntryShape {
  rootPianoKeyId: number
  rootPianoKeySymbol: string
  formulaId: string
  transform: I_HashTransform
  isChordFormula?: boolean
}

/** set 实体：定义（中文名/度数原子/偏移）+ 实例（根音/音集） */
export type I_SetEntity = {
  setId: string
  cnName: string
  name: string
  forte: string
  scoreDisplay: Record<string, number | number[]>
  offsets: number[]
  tags: string[]
  rootPianoKeyId: number
  rootPianoKeySymbol: string
  pianoKeyIds: number[]
}

const SPECIAL_SETS = specialSetsJson as Record<string, I_SpecialSetDef>

/**
 * 哈希 set 条目 → set 实体
 */
export const restoreSet = (entry: I_HashSetEntryShape): I_SetEntity | null => {
  if (entry.isChordFormula !== false) return null

  const def = SPECIAL_SETS[entry.formulaId]
  if (isNil(def)) return null

  const pianoKeyIds = [
    entry.rootPianoKeyId,
    ...def.offsets.map(o => (entry.rootPianoKeyId + o) % 12),
  ].sort((a, b) => a - b)

  return {
    setId: entry.formulaId,
    cnName: def.cnName,
    name: def.name,
    forte: def.forte,
    scoreDisplay: def.scoreDisplay,
    offsets: def.offsets,
    tags: def.tags,
    rootPianoKeyId: entry.rootPianoKeyId,
    rootPianoKeySymbol: entry.rootPianoKeySymbol,
    pianoKeyIds,
  }
}

export default restoreSet
