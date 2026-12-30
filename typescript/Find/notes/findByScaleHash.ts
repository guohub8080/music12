import scaleHashJson from "@static-data/scale-hash.json"
import { defaultTo, isArray } from "es-toolkit/compat"
import { isNil, isNotNil } from "es-toolkit/predicate"
import { PianoKey } from "@pianokey"
import { Scale, type I_ScaleSpelling } from "@scale"
import {
  SCALE_MODE_META_MAP,
  SCALE_MODE_PROFILES,
} from "@scale-mode/static/scale-mode-data"
import type {
  I_ScaleProfile,
  T_ScaleDegreeNum,
  T_ScaleModeId,
  T_ScaleProfileId,
  T_ScaleTonicQuality,
} from "@scale-mode/static/types"
import type { T_PianoKeySymbol } from "./pianoKeyInput"
import {
  SCALE_SCOPE_MODE_MAP,
  getActiveProfileCnName,
  resolveScaleFilter,
  type T_ScaleScope,
} from "./scaleScopePool"

export type { I_ScaleSpelling } from "@scale"

/** 精简版 scale-hash.json 落盘条目（纯第二层身份索引，spec/06 §5.2） */
export interface I_ScaleHashEntry {
  rootPianoKeyId: number
  rootPianoKeySymbol: T_PianoKeySymbol
  scaleModeId: T_ScaleModeId
}

export interface I_FindByScaleHashOptions {
  /** 可选 7 档冷热范围预设（单值或数组并集；默认 "all"） */
  scope?: T_ScaleScope | readonly T_ScaleScope[]
  /** 可选精确限定调式/档案 ID 列表（兼容 45 结构 ID 与 63 档案 ID，提供时优先于 scope） */
  scaleModeIds?: readonly string[]
  /** 排除某音为根音的读法 */
  excludeAsRoot?: number
}

/** 运行时 O(1) 组装的调式哈希查询结果（含惰性 scale 与 spellings getter，spec/06 §5.2–§5.3） */
export interface I_ScaleHashResult extends I_ScaleHashEntry {
  activeProfileId: T_ScaleProfileId
  cnName: string
  tonicQuality: T_ScaleTonicQuality
  forte: string
  tags: readonly string[]
  profileIds: readonly T_ScaleProfileId[]
  profiles: readonly I_ScaleProfile[]
  pianoKeyIds: readonly number[]
  pianoKeyIdToDegree: Record<number, T_ScaleDegreeNum | null>
  degreeAlterations: readonly (number | null)[]
  /** 符号·中文名（如 "P·自然大调"） */
  scaleName: string
  /** 惰性构造并缓存的 Scale 实例 */
  readonly scale: Scale
  /** 惰性委托第三层 scale.getSpellings()（与 spec/05 §4.2 共用 I_ScaleSpelling） */
  readonly spellings: readonly I_ScaleSpelling[]
}

const TABLE = scaleHashJson as unknown as Record<string, I_ScaleHashEntry[]>

const hashKey = (ids: number[]): string =>
  [...new Set(ids)]
    .sort((a, b) => a - b)
    .map(i => PianoKey.SYMBOLS[i])
    .sort()
    .join("")

/**
 * 完整键集 → 全部客观调式结构读法（126 键集 O(1) 查表 + 第三层惰性拼写，spec/06 §5）
 */
export const findByScaleHash = (
  ids: number[],
  options?: I_FindByScaleHashOptions,
): I_ScaleHashResult[] => {
  const filter = resolveScaleFilter(options, "all")
  const entries = TABLE[hashKey(ids)]
  if (isNil(entries)) return []

  const results: I_ScaleHashResult[] = []

  for (const e of entries) {
    if (
      isNotNil(options?.excludeAsRoot) &&
      e.rootPianoKeyId === options.excludeAsRoot
    ) {
      continue
    }
    if (
      isNotNil(filter.allowedModes) &&
      !filter.allowedModes.has(e.scaleModeId)
    ) {
      continue
    }
    if (isNotNil(filter.contiguousSlice) && isNotNil(options?.scope)) {
      // 单档 scope 过滤（当 options.scope 非 "all" 时验证归属）
      const scopeAllowed = resolveAllowedSetForSingleScope(options.scope)
      if (isNotNil(scopeAllowed) && !scopeAllowed.has(e.scaleModeId)) {
        continue
      }
    }

    const meta = SCALE_MODE_META_MAP[e.scaleModeId]
    const profiles = SCALE_MODE_PROFILES[e.scaleModeId]
    const activeProfileId = defaultTo(
      filter.profileOverrideByMode.get(e.scaleModeId),
      e.scaleModeId as T_ScaleProfileId,
    )
    const cnName = getActiveProfileCnName(activeProfileId)

    const pianoKeyIds = meta.semitones.map(s => (e.rootPianoKeyId + s) % 12)
    const pianoKeyIdToDegree: Record<number, T_ScaleDegreeNum | null> = {
      0: null,
      1: null,
      2: null,
      3: null,
      4: null,
      5: null,
      6: null,
      7: null,
      8: null,
      9: null,
      10: null,
      11: null,
    }
    for (let d = 1; d <= 7; d++) {
      const semi = meta.degreeSemitones[d - 1]
      if (isNotNil(semi)) {
        pianoKeyIdToDegree[(e.rootPianoKeyId + semi) % 12] =
          d as T_ScaleDegreeNum
      }
    }

    let cachedScale: Scale | undefined
    const getOrCreateScale = (): Scale => {
      if (isNil(cachedScale)) {
        cachedScale = new Scale(e.rootPianoKeyId, activeProfileId)
      }
      return cachedScale
    }

    results.push({
      rootPianoKeyId: e.rootPianoKeyId,
      rootPianoKeySymbol: e.rootPianoKeySymbol,
      scaleModeId: e.scaleModeId,
      activeProfileId,
      cnName,
      tonicQuality: meta.tonicQuality,
      forte: meta.forte,
      tags: meta.tags,
      profileIds: meta.profileIds,
      profiles,
      pianoKeyIds,
      pianoKeyIdToDegree,
      degreeAlterations: meta.degreeAlterations,
      scaleName: `${e.rootPianoKeySymbol}·${cnName}`,
      get scale(): Scale {
        return getOrCreateScale()
      },
      get spellings(): readonly I_ScaleSpelling[] {
        return getOrCreateScale().getSpellings()
      },
    })
  }

  return results
}

const SINGLE_SCOPE_SETS: Partial<Record<T_ScaleScope, Set<T_ScaleModeId>>> = {
  major: new Set(SCALE_SCOPE_MODE_MAP.major),
  minor: new Set(SCALE_SCOPE_MODE_MAP.minor),
  majorMinor: new Set(SCALE_SCOPE_MODE_MAP.majorMinor),
  diatonic: new Set(SCALE_SCOPE_MODE_MAP.diatonic),
  western: new Set(SCALE_SCOPE_MODE_MAP.western),
  pentatonic: new Set(SCALE_SCOPE_MODE_MAP.pentatonic),
}

const resolveAllowedSetForSingleScope = (
  scope: T_ScaleScope | readonly T_ScaleScope[],
): Set<T_ScaleModeId> | null => {
  if (isArray(scope)) return null
  if (scope === "all") return null
  return defaultTo(SINGLE_SCOPE_SETS[scope as T_ScaleScope], null)
}
