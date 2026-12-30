import { defaultTo } from "es-toolkit/compat"
import { isNil, isNotNil, isNumber } from "es-toolkit/predicate"
import { Scale } from "@scale"
import type {
  I_ScaleProfile,
  T_ScaleDegreeNum,
  T_ScaleModeId,
  T_ScaleProfileId,
} from "@scale-mode/static/types"
import {
  PIANO_KEY_SYMBOLS,
  buildExcludedRootSet,
  normalizePianoKeyInputs,
  type T_PianoKeyInput,
  type T_PianoKeySymbol,
} from "./pianoKeyInput"
import {
  SCALE_POOL,
  getActiveProfileCnName,
  resolveScaleFilter,
  toScaleDegreeNum,
  type T_ScaleScope,
} from "./scaleScopePool"

export type { T_PianoKeyInput, T_PianoKeySymbol } from "./pianoKeyInput"
export type { T_ScaleScope } from "./scaleScopePool"

export interface I_FindNotesInScalesOptions {
  /**
   * 候选调式池冷热范围（默认 "majorMinor" 仅扫 24 条自然大小调）：
   * 支持传单值或数组并集（如 ["majorMinor", "pentatonic"]）
   */
  scope?: T_ScaleScope | readonly T_ScaleScope[]
  /** 可选：精确限定调式或档案 ID 列表（兼容 45 T_ScaleModeId 与 63 T_ScaleProfileId；提供时优先于 scope；含未知 ID 抛 RangeError） */
  scaleModeIds?: readonly string[]
  /** 可选：显式排除的调式主音数组 */
  excludeRoots?: readonly T_PianoKeyInput[]
  /** 单音输入（K === 1）时是否保留以该音自身为主音的调式（默认 false） */
  includeOwnRoot?: boolean
  /** 可选：最大返回条数上限（高频前置达到即 break 短路退出） */
  limit?: number
}

export interface I_NoteInScaleMatch {
  pianoKeyId: number
  pianoKeySymbol: T_PianoKeySymbol
  /** 距该调式主音的正模半音距离：((pianoKeyId - rootPianoKeyId) + 12) % 12 */
  semitones: number
  /** 在该调式中的级数（1..7） */
  degree: T_ScaleDegreeNum
  /** 该音级相对自然大调同度的半音变音偏移 */
  alter: number
}

export interface I_NotesInScaleResult {
  rootPianoKeyId: number
  rootPianoKeySymbol: T_PianoKeySymbol
  /** 45 个唯一客观音程结构 ID 之一 */
  scaleModeId: T_ScaleModeId
  /** 当前激活档案 ID（默认为主档案，若 scaleModeIds 显式指定某 profileId 则切为该档案） */
  activeProfileId: T_ScaleProfileId
  cnName: string
  /** rootPianoKeySymbol + "·" + cnName */
  scaleName: string
  /** 该唯一结构名下挂载的全部同构档案 ID 与档案卡列表 */
  profileIds: readonly T_ScaleProfileId[]
  profiles: readonly I_ScaleProfile[]
  /** 该调式完整音集（度数序） */
  pianoKeyIds: number[]
  /** 按去重后的输入顺序排列，逐音给出在该调式中的级数、变音与半音距离 */
  matchedNotes: I_NoteInScaleMatch[]
  /** 惰性构造并缓存的 Scale 实例（按 activeProfileId 构造） */
  readonly scale: Scale
}

/**
 * 反查单个或多个音落在哪些调式中及各自充当第几级（7 档冷热 scope + 轻量位掩码池，spec/06 §6.3）
 */
export const findNotesInScales = (
  notes: T_PianoKeyInput | readonly T_PianoKeyInput[],
  options?: I_FindNotesInScalesOptions,
): I_NotesInScaleResult[] => {
  const { normalizedIds, inputMask } = normalizePianoKeyInputs(notes)
  const excludedRoots = buildExcludedRootSet(
    normalizedIds,
    options?.excludeRoots,
    options?.includeOwnRoot,
  )

  const limit = options?.limit
  if (isNotNil(limit)) {
    if (!isNumber(limit) || !Number.isInteger(limit) || limit < 0) {
      throw new RangeError("limit must be a non-negative integer.")
    }
    if (limit === 0) return []
  }

  const filter = resolveScaleFilter(options, "majorMinor")
  const start = isNotNil(filter.contiguousSlice) ? filter.contiguousSlice[0] : 0
  const end = isNotNil(filter.contiguousSlice)
    ? filter.contiguousSlice[1]
    : SCALE_POOL.length

  const results: I_NotesInScaleResult[] = []

  for (let i = start; i < end; i++) {
    const entry = SCALE_POOL[i]
    if (
      isNotNil(filter.allowedModes) &&
      !filter.allowedModes.has(entry.scaleModeId)
    ) {
      continue
    }
    if (excludedRoots.has(entry.rootPianoKeyId)) continue
    if ((entry.keyMask & inputMask) !== inputMask) continue

    const activeProfileId = defaultTo(
      filter.profileOverrideByMode.get(entry.scaleModeId),
      entry.scaleModeId as T_ScaleProfileId,
    )
    const cnName = getActiveProfileCnName(activeProfileId)

    const matchedNotes: I_NoteInScaleMatch[] = normalizedIds.map(pk => ({
      pianoKeyId: pk,
      pianoKeySymbol: PIANO_KEY_SYMBOLS[pk],
      semitones: (pk - entry.rootPianoKeyId + 12) % 12,
      degree: toScaleDegreeNum(entry.pianoKeyIdToDegree[pk]),
      alter: entry.pianoKeyIdToAlter[pk],
    }))

    let cachedScale: Scale | undefined
    results.push({
      rootPianoKeyId: entry.rootPianoKeyId,
      rootPianoKeySymbol: entry.rootPianoKeySymbol,
      scaleModeId: entry.scaleModeId,
      activeProfileId,
      cnName,
      scaleName: `${entry.rootPianoKeySymbol}·${cnName}`,
      profileIds: entry.meta.profileIds,
      profiles: entry.profiles,
      pianoKeyIds: [...entry.pianoKeyIds],
      matchedNotes,
      get scale(): Scale {
        if (isNil(cachedScale)) {
          cachedScale = new Scale(entry.rootPianoKeyId, activeProfileId)
        }
        return cachedScale
      },
    })

    if (isNotNil(limit) && results.length >= limit) {
      break
    }
  }

  return results
}

export default findNotesInScales
