import chordHash3 from "@static-data/chord-hash-3.json"
import chordHash4 from "@static-data/chord-hash-4.json"
import chordHash5 from "@static-data/chord-hash-5.json"
import chordHash6 from "@static-data/chord-hash-6.json"
import chordHash7 from "@static-data/chord-hash-7.json"
import { isNil, isUndefined } from "es-toolkit/predicate"
import { PianoKey } from "@pianokey"
import { Chord } from "@chord"
import { restoreChord, type I_HashTransform } from "./restoreChord"
import { restoreSet, type I_SetEntity } from "./restoreSet"

/**
 * 哈希条目（烘焙产物的一行；chord 与 set 双态，spec/06 §2.3）
 */
export type I_HashEntry = {
  /** 根音 pianoKeyId (0–11) */
  rootPianoKeyId: number
  /** 根音单字母符号 (C P D Q E F X G Y A Z B) */
  rootPianoKeySymbol: string
  /** 和弦公式 id 或 set id (spset- 前缀) */
  formulaId: string
  /** 记谱原子：chord 条目为公式 scoreDisplay 字符串；set 条目为 {度数: 变化量|变化量[]} */
  scoreDisplay: string | Record<string, number | number[]>
  /** 变换分组对象（完全命中为 {}） */
  transform: I_HashTransform
  /** 加权 cost（越低越合理） */
  cost: number
  /** tier（1 完全命中 … 6 极端） */
  tier: number
  /** true=chord 公式条目 / false=special-set 条目 */
  isChordFormula: boolean
  /** 仅 set 条目：中文名 */
  cnName?: string
}

export type I_HashResult = I_HashEntry & {
  /** 完整和弦名：根音 symbol + 公式 id（set 条目为 根音·中文名） */
  chordName: string
  /** 是否为完全匹配（cost=0 且无变换） */
  isExact: boolean
  /** 惰性反推的 Chord 实例（set 条目为 null） */
  readonly chord: Chord | null
  /** 惰性还原的 set 实体（chord 条目为 null） */
  readonly setEntity: I_SetEntity | null
}

const TABLES: Record<number, Record<string, I_HashEntry[]>> = {
  3: chordHash3 as unknown as Record<string, I_HashEntry[]>,
  4: chordHash4 as unknown as Record<string, I_HashEntry[]>,
  5: chordHash5 as unknown as Record<string, I_HashEntry[]>,
  6: chordHash6 as unknown as Record<string, I_HashEntry[]>,
  7: chordHash7 as unknown as Record<string, I_HashEntry[]>,
}

const hashKey = (ids: number[]): string =>
  [...new Set(ids)]
    .sort((a, b) => a - b)
    .map(i => PianoKey.SYMBOLS[i])
    .sort()
    .join("")

/**
 * 键集 → 全部解释（纯音高类层，不含八度/低音/转位），一次 O(1)（spec/06 §2）
 */
export const findByHash = (ids: number[]): I_HashResult[] => {
  const k = new Set(ids).size
  const table = TABLES[k]
  if (isNil(table)) return []

  const entries = table[hashKey(ids)]
  if (isNil(entries)) return []

  return entries.map(e => {
    let cachedChord: Chord | null | undefined
    let cachedSet: I_SetEntity | null | undefined
    return {
      ...e,
      chordName:
        e.isChordFormula === false
          ? `${e.rootPianoKeySymbol}·${e.cnName}`
          : `${e.rootPianoKeySymbol}${e.formulaId}`,
      isExact: e.cost === 0 && Object.keys(e.transform).length === 0,
      get chord(): Chord | null {
        if (isUndefined(cachedChord)) cachedChord = restoreChord(e)
        return cachedChord
      },
      get setEntity(): I_SetEntity | null {
        if (isUndefined(cachedSet)) cachedSet = restoreSet(e)
        return cachedSet
      },
    }
  })
}
