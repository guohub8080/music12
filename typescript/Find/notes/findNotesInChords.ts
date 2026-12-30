import { defaultTo, isArray, uniq, values } from "es-toolkit/compat"
import { isNil, isNotNil, isString, isUndefined } from "es-toolkit/predicate"
import { Chord } from "@chord"
import { unpackFormulaToChord } from "@chord/cls/unpackFormulaToChord"
import { CHORD_FORMULA_META_MAP } from "@chord-formula/static/chord-formula-data"
import {
  SKELETON_IDS,
  type T_SkeletonId,
  type T_TriadSkeletonId,
} from "@chord-formula/static/deriveSkeleton"
import { rotate } from "@common/keyMask"
import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"
import {
  PIANO_KEY_SYMBOLS,
  buildExcludedRootSet,
  normalizePianoKeyInputs,
  type T_PianoKeyInput,
  type T_PianoKeySymbol,
} from "./pianoKeyInput"

export type T_ChordNotesScope = "skeletons" | "all"

export interface I_FindNotesInChordsOptions {
  /**
   * 候选和弦池范围：
   * - "skeletons"（默认）：18 原子功能骨架 + "power5"（19 × 12 = 228）
   * - "all"：内部 97 全量和弦公式（97 × 12 = 1164）
   */
  scope?: T_ChordNotesScope
  /** 可选：精确限定参与匹配的 chordFormulaId 列表（含 "power5"，提供时优先于 scope；含未知 ID 抛 RangeError） */
  formulaIds?: readonly string[]
  /** 可选：显式排除的和弦根音数组 */
  excludeRoots?: readonly T_PianoKeyInput[]
  /** 单音输入（K === 1）时是否保留以该音自身为根音的和弦（默认 false） */
  includeOwnRoot?: boolean
}

export interface I_NoteInChordMatch {
  pianoKeyId: number
  pianoKeySymbol: T_PianoKeySymbol
  /** 距该和弦根音的正模半音距离：((pianoKeyId - rootPianoKeyId) + 12) % 12 */
  semitones: number
  /** 该音在和弦公式中的音程性质 */
  intervalType: T_IntervalType
  /** 该音在和弦公式中的度数（1/2/3/4/5/6/7/9/11/13） */
  intervalNum: number
}

export interface I_NotesInChordResult {
  rootPianoKeyId: number
  rootPianoKeySymbol: T_PianoKeySymbol
  formulaId: string
  skeletonId: T_SkeletonId | null
  triadSkeletonId: T_TriadSkeletonId | null
  /** rootPianoKeySymbol + formulaId（如 "Amin3"） */
  chordName: string
  /** 该和弦完整音集（度数序） */
  pianoKeyIds: number[]
  /** 按去重后的输入顺序排列，逐音给出在该和弦中的音程角色与半音距离 */
  matchedNotes: I_NoteInChordMatch[]
  /** 惰性构造并缓存的 Chord 实例（power5 返回 null） */
  readonly chord: Chord | null
}

interface I_ChordPoolEntry {
  rootPianoKeyId: number
  rootPianoKeySymbol: T_PianoKeySymbol
  formulaId: string
  skeletonId: T_SkeletonId | null
  triadSkeletonId: T_TriadSkeletonId | null
  chordName: string
  keyMask: number
  pianoKeyIds: number[]
  pkToInterval: Record<
    number,
    { intervalType: T_IntervalType; intervalNum: number }
  >
}

interface I_FormulaTemplate {
  formulaId: string
  skeletonId: T_SkeletonId | null
  triadSkeletonId: T_TriadSkeletonId | null
  baseKeyMask: number
  intervalList: readonly (readonly [T_IntervalType, number])[]
  semitonesList: readonly number[]
}

const buildPoolForTemplate = (tpl: I_FormulaTemplate): I_ChordPoolEntry[] => {
  const entries: I_ChordPoolEntry[] = []
  for (let root = 0; root < 12; root++) {
    const keyMask = rotate(tpl.baseKeyMask, root)
    const pkToInterval: Record<
      number,
      { intervalType: T_IntervalType; intervalNum: number }
    > = {
      [root]: { intervalType: "p", intervalNum: 1 },
    }
    const pianoKeyIds: number[] = [root]

    for (let i = 0; i < tpl.intervalList.length; i++) {
      const [intervalType, intervalNum] = tpl.intervalList[i]
      const semi = tpl.semitonesList[i]
      const pk = (root + semi) % 12
      if (!pianoKeyIds.includes(pk)) {
        pianoKeyIds.push(pk)
      }
      if (isNil(pkToInterval[pk])) {
        pkToInterval[pk] = { intervalType, intervalNum }
      }
    }

    const rootSym = PIANO_KEY_SYMBOLS[root]
    entries.push({
      rootPianoKeyId: root,
      rootPianoKeySymbol: rootSym,
      formulaId: tpl.formulaId,
      skeletonId: tpl.skeletonId,
      triadSkeletonId: tpl.triadSkeletonId,
      chordName: `${rootSym}${tpl.formulaId}`,
      keyMask,
      pianoKeyIds,
      pkToInterval,
    })
  }
  return entries
}

/**
 * 模块初始化期直接由第一层 97 公式 baseKeyMask 位旋转 12 根音 + power5 构建轻量位掩码池
 */
const { POOL_BY_FORMULA, SKELETON_POOL, ALL97_POOL } = (() => {
  const poolByFormula: Record<string, readonly I_ChordPoolEntry[]> = {}
  const all97Pool: I_ChordPoolEntry[] = []

  for (const meta of values(CHORD_FORMULA_META_MAP)) {
    const entries = buildPoolForTemplate({
      formulaId: meta.chordFormulaId,
      skeletonId: meta.skeletonId,
      triadSkeletonId: meta.triadSkeletonId,
      baseKeyMask: meta.baseKeyMask,
      intervalList: meta.intervalList,
      semitonesList: meta.semitonesList,
    })
    poolByFormula[meta.chordFormulaId] = entries
    all97Pool.push(...entries)
  }

  const power5Entries = buildPoolForTemplate({
    formulaId: "power5",
    skeletonId: null,
    triadSkeletonId: null,
    baseKeyMask: (1 << 0) | (1 << 7),
    intervalList: [["p", 5]],
    semitonesList: [7],
  })
  poolByFormula.power5 = power5Entries

  const skeletonPool: I_ChordPoolEntry[] = []
  for (const skelId of SKELETON_IDS) {
    skeletonPool.push(...poolByFormula[skelId])
  }
  skeletonPool.push(...power5Entries)

  return {
    POOL_BY_FORMULA: poolByFormula,
    SKELETON_POOL: skeletonPool,
    ALL97_POOL: all97Pool,
  }
})()

/**
 * 反查单个或多个音落在哪些和弦中及各自充当几度音（spec/06 §6.2）
 */
export const findNotesInChords = (
  notes: T_PianoKeyInput | readonly T_PianoKeyInput[],
  options?: I_FindNotesInChordsOptions,
): I_NotesInChordResult[] => {
  const { normalizedIds, inputMask } = normalizePianoKeyInputs(notes)
  const excludedRoots = buildExcludedRootSet(
    normalizedIds,
    options?.excludeRoots,
    options?.includeOwnRoot,
  )

  let candidates: readonly I_ChordPoolEntry[]
  if (isNotNil(options?.formulaIds)) {
    if (!isArray(options.formulaIds)) {
      throw new RangeError("formulaIds must be an array of chord formula IDs.")
    }
    const uniqueIds = uniq([...options.formulaIds])
    const selected: I_ChordPoolEntry[] = []
    for (const fid of uniqueIds) {
      if (!isString(fid) || isNil(POOL_BY_FORMULA[fid])) {
        throw new RangeError(`Unknown chord formulaId: "${String(fid)}".`)
      }
      selected.push(...POOL_BY_FORMULA[fid])
    }
    candidates = selected
  } else {
    const scope: T_ChordNotesScope = defaultTo(options?.scope, "skeletons")
    if (scope !== "skeletons" && scope !== "all") {
      throw new RangeError(
        `Invalid scope for findNotesInChords: "${String(scope)}" (expected "skeletons" or "all").`,
      )
    }
    candidates = scope === "skeletons" ? SKELETON_POOL : ALL97_POOL
  }

  const results: I_NotesInChordResult[] = []

  for (const entry of candidates) {
    if (excludedRoots.has(entry.rootPianoKeyId)) continue
    if ((entry.keyMask & inputMask) !== inputMask) continue

    const matchedNotes: I_NoteInChordMatch[] = normalizedIds.map(pk => {
      const info = entry.pkToInterval[pk]
      return {
        pianoKeyId: pk,
        pianoKeySymbol: PIANO_KEY_SYMBOLS[pk],
        semitones: (pk - entry.rootPianoKeyId + 12) % 12,
        intervalType: info.intervalType,
        intervalNum: info.intervalNum,
      }
    })

    let cachedChord: Chord | null | undefined
    results.push({
      rootPianoKeyId: entry.rootPianoKeyId,
      rootPianoKeySymbol: entry.rootPianoKeySymbol,
      formulaId: entry.formulaId,
      skeletonId: entry.skeletonId,
      triadSkeletonId: entry.triadSkeletonId,
      chordName: entry.chordName,
      pianoKeyIds: [...entry.pianoKeyIds],
      matchedNotes,
      get chord(): Chord | null {
        if (isUndefined(cachedChord)) {
          cachedChord =
            entry.formulaId === "power5"
              ? null
              : unpackFormulaToChord(entry.rootPianoKeyId, entry.formulaId)
        }
        return cachedChord
      },
    })
  }

  return results
}

export default findNotesInChords
