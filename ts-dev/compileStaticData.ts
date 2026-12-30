// @ts-nocheck
// ↑ 暂时压制 VS Code 的 TS2591(同 verify/ 目录,详见 verifyScales.ts 头部说明)。
/**
 * static-data 编译器（gen:static-data 唯一数据编译入口，共 9 个定义表）
 *
 * 职责：把 ts-dev/raw-static/*.json5 源编译为 static-data/*.json 产物。
 *   pianokey.json5       → notes.json          回填 artName/mathName(由 step+alter)，透传其余
 *   interval.json5       → intervals.json      透传(纯复制)
 *   fifth.json5          → fifth.json          透传(纯复制)
 *   chord-formulas.json5 → chord-formulas.json 展开 $base/$set/$add；回填 chordFormulaId/
 *                                               skeletonId/triadSkeletonId/isSkeleton/decorations/
 *                                               semitonesList/baseKeyMask/notesNum/degreeToIntervalMap/tags/scoreDisplay
 *   scale-modes.json5    → scale-modes.json    45 唯一客观结构（1–7 度 7 槽对齐：degreeIntervals/
 *                                               degreeSemitones/semitones/notesNum/baseKeyMask/
 *                                               degreeAlterations/profileIds；强断言 45/45 零碰撞）
 *   scale-profiles.json5 → scale-profiles.json 63 张 1:N 文化与音级角色档案卡（强断言 6 类角色、
 *                                               tendencyTo 1-半音解决与中国七声二变偏音数学一致性）
 *   pcset-formulas.json5 → pcset-formulas.json 透传(纯复制)
 *   special-sets.json5   → special-sets.json   透传(纯复制)
 *   bake-rules.json5     → bake-rules.json     透传(纯复制)
 *
 * 用法：
 *   npx tsx ts-dev/compileStaticData.ts            # dry-run: 编译并对比现有产物，不写盘
 *   npx tsx ts-dev/compileStaticData.ts --write    # 写盘覆盖 static-data/
 */
import { uniq, defaultTo, isObject } from "es-toolkit/compat"
import { isNil, isNotNil } from "es-toolkit/predicate"
import { readFileSync, writeFileSync, existsSync, mkdirSync } from "fs"
import { resolve, dirname } from "path"
import { fileURLToPath } from "url"
import JSON5 from "json5"
import { deriveTags } from "../typescript/ChordFormula/static/deriveTags"
import {
  deriveSkeleton,
  serializeSkeletonDecorationKey,
} from "../typescript/ChordFormula/static/deriveSkeleton"

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = resolve(__dirname, "..")
const SRC_DIR = resolve(ROOT, "ts-dev/raw-static")
const OUT_DIR = resolve(ROOT, "static-data")
const WRITE = process.argv.includes("--write")

const readSrc = (name: string) =>
  JSON5.parse(readFileSync(resolve(SRC_DIR, name), "utf-8"))
const readDst = (name: string) => {
  const p = resolve(OUT_DIR, name)
  return existsSync(p) ? readFileSync(p, "utf-8") : "(不存在,首次生成)"
}

/**
 * 紧凑数组序列化：对象多行（2 空格缩进），≤80 字符的数组单行。
 * 避免 JSON.stringify 把 ["maj", 3] 炸成 6 行的默认行为。
 * 导出供烘焙器复用。
 */
export function pretty(value: unknown, indent: number): string {
  if (Array.isArray(value)) {
    if (value.length === 0) return "[]"
    const items = value.map(v => pretty(v, indent + 2))
    const oneLine = `[${items.join(", ")}]`
    if (oneLine.length <= 80) return oneLine
    const pad = " ".repeat(indent + 2)
    return `[\n${pad}${items.join(`,\n${pad}`)}\n${" ".repeat(indent)}]`
  }
  if (isNotNil(value) && isObject(value)) {
    const pad = " ".repeat(indent + 2)
    const entries = Object.entries(value as Record<string, unknown>)
      .map(([k, v]) => `${pad}${JSON.stringify(k)}: ${pretty(v, indent + 2)}`)
    if (entries.length === 0) return "{}"
    return `{\n${entries.join(",\n")}\n${" ".repeat(indent)}}`
  }
  return JSON.stringify(value)
}
export const serialize = (data: unknown) => pretty(data, 0) + "\n"

// ==================== pianokey → notes ====================
const SIGN: Record<string, string> = { "1": "♯", "-1": "♭", "2": "♯♯", "-2": "♭♭" }
function compilePianokey(): unknown[] {
  const src = readSrc("pianokey.json5") as any[]
  return src.map(r => {
    const sign = defaultTo(SIGN[String(r.alter)], "")
    const mathSign = r.alter > 0 ? `+${r.alter}` : r.alter < 0 ? `${r.alter}` : ""
    return {
      artName: r.step + sign,
      step: r.step,
      alter: r.alter,
      semitone: r.semitone,
      stepId: r.stepId,
      fifthValue: r.fifthValue,
      pianoKeyId: r.pianoKeyId,
      pianoKeySymbol: r.pianoKeySymbol,
      isNormal: r.isNormal,
      isBlack: r.isBlack,
      mathName: r.step + mathSign,
    }
  })
}

// ==================== interval / fifth / pcset / special-sets / bake-rules ====================
function compilePassThrough(name: string): unknown {
  return readSrc(name)
}

// ==================== 音程半音辅助（直接从源表读取，零静态产物前置依赖） ====================
let SIMPLE_GAP_CACHE: Record<string, number> | null = null
const simpleGap = (): Record<string, number> => {
  if (isNil(SIMPLE_GAP_CACHE)) {
    const ivs = readSrc("interval.json5") as Array<{ type: string; num: number; semitoneGap: number }>
    const m: Record<string, number> = {}
    for (const i of ivs) m[`${i.type}/${i.num}`] = i.semitoneGap
    SIMPLE_GAP_CACHE = m
  }
  return SIMPLE_GAP_CACHE
}
const gap = (t: string, N: number) =>
  simpleGap()[`${t}/${((N - 1) % 7) + 1}`] + 12 * Math.floor((N - 1) / 7)

const FORMULA_ID_RE = /^[a-z][a-z0-9#]*$/

// ==================== chord-formulas（97 条展开 + 18 骨架双射 + baseKeyMask） ====================
function compileChordFormulas(): Record<string, unknown> {
  const src = readSrc("chord-formulas.json5") as Record<string, any>
  const out: Record<string, any> = {}
  const bijectionSeen = new Map<string, string>()

  const expand = (cid: string, trail: string[] = []): [string, number][] => {
    if (trail.includes(cid)) throw new Error(`基座环: ${[...trail, cid].join(" → ")}`)
    const f = src[cid]
    if (isNil(f.$base)) return f.intervalList
    let list = expand(f.$base, [...trail, cid])
    if (f.$set) list = list.map(([t, n]) => [defaultTo(f.$set[String(n)], t), n])
    if (f.$add) list = [...list, ...f.$add]
    return [...list].sort((a, b) => a[1] - b[1])
  }

  for (const cid of Object.keys(src)) {
    if (!FORMULA_ID_RE.test(cid)) {
      throw new Error(`[chord-formulas] "${cid}" 违反 spec/01 §4.2 ID 语法铁律`)
    }
    const f = src[cid]
    const intervalList = expand(cid)
    const degreeToIntervalMap: Record<string, string> = {}
    for (const [t, n] of intervalList) degreeToIntervalMap[String(n)] = t

    const skel = deriveSkeleton(intervalList as any)
    const bKey = serializeSkeletonDecorationKey(skel.skeletonId, skel.decorations)
    const prev = bijectionSeen.get(bKey)
    if (isNotNil(prev)) {
      throw new Error(`[chord-formulas] 骨架+装饰双射碰撞: "${prev}" 与 "${cid}" 同为 ${bKey}`)
    }
    bijectionSeen.set(bKey, cid)

    for (const decVal of Object.values(skel.decorations)) {
      if (decVal === "omit") {
        throw new Error(`[chord-formulas] "${cid}" 预置词典不得含 omit 装饰 (${bKey})`)
      }
    }

    const semitonesList = intervalList.map(([t, n]) => gap(t, n))
    let baseKeyMask = 1 // 根音 0 恒在位 0
    for (const s of semitonesList) {
      baseKeyMask |= 1 << (((s % 12) + 12) % 12)
    }

    out[cid] = {
      chordFormulaId: cid,
      skeletonId: skel.skeletonId,
      triadSkeletonId: skel.triadSkeletonId,
      isSkeleton: skel.isSkeleton,
      decorations: skel.decorations,
      cnName: f.cnName,
      scoreDisplay: defaultTo(f.scoreDisplay, ""),
      intervalList,
      tags: deriveTags(intervalList as any),
      degreeToIntervalMap,
      notesNum: intervalList.length + 1,
      semitonesList,
      baseKeyMask,
      name: f.name,
    }
  }
  return out
}

// ==================== scale-modes (45 唯一结构) & scale-profiles (63 档案) ====================
const MAJOR_DEGREE_SEMITONES: Record<number, number> = {
  1: 0, 2: 2, 3: 4, 4: 5, 5: 7, 6: 9, 7: 11,
}
const VALID_TONIC_QUALITIES = new Set(["major", "minor", "halfdim7", "dim7"])
const VALID_DEGREE_ROLES = new Set(["tonic", "characteristic", "leading", "pillar", "normal", "passing"])
const VALID_SCALE_SYSTEMS = new Set([
  "western_tonal",
  "western_modal",
  "western_symmetric",
  "chinese_pentatonic",
  "chinese_yayue",
  "chinese_qingyue",
  "chinese_yanyue",
  "world_other",
])

const CHINESE_GONG_OFFSET: Record<string, number> = {
  GONG: 0,
  SHANG: 2,
  JUE: 4,
  ZHI: 7,
  YU: 9,
}
const CHINESE_ZHENG_LABEL: Record<number, string> = {
  0: "宫",
  2: "商",
  4: "角",
  7: "徵",
  9: "羽",
}
const CHINESE_PIAN_RULE: Record<number, { label: string; targetRel: number }> = {
  5: { label: "清角", targetRel: 4 }, // → 角
  6: { label: "变徵", targetRel: 7 }, // → 徵
  10: { label: "闰", targetRel: 9 },   // → 羽
  11: { label: "变宫", targetRel: 0 }, // → 宫
}

function compileScaleModesAndProfiles(): {
  modes: Record<string, any>
  profiles: Record<string, any>
} {
  const modeSrc = readSrc("scale-modes.json5") as Record<string, any>
  const profileSrc = readSrc("scale-profiles.json5") as Record<string, any>

  const modeKeys = Object.keys(modeSrc)
  if (modeKeys.length !== 45) {
    throw new Error(`[scale-modes] 唯一结构总数应为 45，实际为 ${modeKeys.length}`)
  }

  // 先建立 canonicalModeId → profileIds（确保主档案 profileId === canonicalModeId 排首）
  const profileIdsByMode = new Map<string, string[]>()
  for (const sid of modeKeys) profileIdsByMode.set(sid, [])

  const profileKeys = Object.keys(profileSrc)
  if (profileKeys.length !== 63) {
    throw new Error(`[scale-profiles] 档案总数应为 63，实际为 ${profileKeys.length}`)
  }

  for (const pid of profileKeys) {
    const p = profileSrc[pid]
    const cid = p.canonicalModeId
    if (!profileIdsByMode.has(cid)) {
      throw new Error(`[scale-profiles] "${pid}" 的 canonicalModeId="${cid}" 不属于 45 唯一结构`)
    }
    const list = profileIdsByMode.get(cid)!
    if (pid === cid) {
      list.unshift(pid)
    } else {
      list.push(pid)
    }
  }

  const modes: Record<string, any> = {}
  const seenIntervals = new Map<string, string>()
  const seenMasks = new Map<number, string>()

  for (const sid of modeKeys) {
    const m = modeSrc[sid]
    if (!VALID_TONIC_QUALITIES.has(m.tonicQuality)) {
      throw new Error(`[scale-modes] ${sid}: 非法 tonicQuality="${m.tonicQuality}"`)
    }

    const rawList = m.intervalList as unknown[]
    if (!Array.isArray(rawList) || rawList.length !== 6) {
      throw new Error(`[scale-modes] ${sid}: intervalList 长度必须为 6（对应 2..7 度）`)
    }

    // 1–7 度 7 槽统一对齐（槽 0 恒为 ["p", 1] / 0 / 0）
    const degreeIntervals: Array<[string, number] | null> = [["p", 1]]
    const degreeSemitones: Array<number | null> = [0]
    const semitones: number[] = [0]
    const degreeAlterations: Array<number | null> = [0]
    let baseKeyMask = 1

    for (let i = 0; i < 6; i++) {
      const deg = i + 2
      const item = rawList[i]
      if (isNil(item)) {
        degreeIntervals.push(null)
        degreeSemitones.push(null)
        degreeAlterations.push(null)
        continue
      }
      // 度数↔音 1:1 铁律防线断言：拒绝数组槽或非二元组
      if (
        !Array.isArray(item) ||
        item.length !== 2 ||
        typeof item[0] !== "string" ||
        Array.isArray(item[0]) ||
        item[1] !== deg
      ) {
        throw new Error(
          `[scale-modes] ${sid} 槽 ${deg} 违反度数↔音 1:1 铁律: ${JSON.stringify(item)}`,
        )
      }
      const [t, n] = item as [string, number]
      const semi = gap(t, n)
      if (!Number.isInteger(semi) || semi <= 0 || semi >= 12) {
        throw new Error(`[scale-modes] ${sid} ${deg}度半音 ${semi} 越界`)
      }
      degreeIntervals.push([t, n])
      degreeSemitones.push(semi)
      semitones.push(semi)
      baseKeyMask |= 1 << semi
      degreeAlterations.push(semi - MAJOR_DEGREE_SEMITONES[deg])
    }

    // 45/45 结构唯一零碰撞硬断言
    const shapeKey = JSON.stringify(degreeIntervals)
    if (seenIntervals.has(shapeKey)) {
      throw new Error(
        `[scale-modes] 客观音程结构碰撞: "${seenIntervals.get(shapeKey)}" 与 "${sid}" 同形 ${shapeKey}`,
      )
    }
    seenIntervals.set(shapeKey, sid)

    if (seenMasks.has(baseKeyMask)) {
      throw new Error(
        `[scale-modes] baseKeyMask 碰撞: "${seenMasks.get(baseKeyMask)}" 与 "${sid}" 同掩码 ${baseKeyMask}`,
      )
    }
    seenMasks.set(baseKeyMask, sid)

    // 七声 tonicQuality 校验
    if (!degreeSemitones.includes(null)) {
      const s3 = degreeSemitones[2]
      const s5 = degreeSemitones[4]
      const s7 = degreeSemitones[6]
      const expect =
        `${s3},${s5},${s7}` === "3,6,9"
          ? "dim7"
          : `${s3},${s5},${s7}` === "3,6,10"
            ? "halfdim7"
            : s3 === 4
              ? "major"
              : "minor"
      if (m.tonicQuality !== expect) {
        throw new Error(
          `[scale-modes] ${sid}: tonicQuality=${m.tonicQuality} 与主和弦结构(${s3},${s5},${s7})不符，应为 ${expect}`,
        )
      }
    }

    // 编译派生特征标签
    const feat: string[] = []
    for (let d = 2; d <= 7; d++) {
      const da = degreeAlterations[d - 1]
      if (isNil(da)) feat.push(`no${d}`)
      else if (da === -2) feat.push(`bb${d}`)
      else if (da === -1) feat.push(`b${d}`)
      else if (da === 1) feat.push(`#${d}`)
    }
    const notesNum = semitones.length
    feat.push(notesNum === 5 ? "pentatonic" : notesNum === 6 ? "hexatonic" : "heptatonic")

    const profileIds = profileIdsByMode.get(sid)!
    if (profileIds.length === 0 || profileIds[0] !== sid) {
      throw new Error(
        `[scale-modes] ${sid}: 主档案必须存在且位于 profileIds[0] (实际: ${JSON.stringify(profileIds)})`,
      )
    }

    modes[sid] = {
      scaleModeId: sid,
      name: m.name,
      tonicQuality: m.tonicQuality,
      degreeIntervals,
      degreeSemitones,
      semitones,
      notesNum,
      baseKeyMask,
      degreeAlterations,
      forte: m.forte,
      tags: uniq([...defaultTo(m.tags, []), ...feat]),
      profileIds,
    }
  }

  // 编译并强校验 63 张 ScaleProfile
  const profiles: Record<string, any> = {}
  for (const pid of profileKeys) {
    const p = profileSrc[pid]
    if (!VALID_SCALE_SYSTEMS.has(p.system)) {
      throw new Error(`[scale-profiles] ${pid}: 非法 system="${p.system}"`)
    }
    const mode = modes[p.canonicalModeId]
    if (isNotNil(p.ascendingModeId) && isNil(modes[p.ascendingModeId])) {
      throw new Error(`[scale-profiles] ${pid}: ascendingModeId="${p.ascendingModeId}" 不存在`)
    }
    if (isNotNil(p.descendingModeId) && isNil(modes[p.descendingModeId])) {
      throw new Error(`[scale-profiles] ${pid}: descendingModeId="${p.descendingModeId}" 不存在`)
    }

    const degreesOut: Record<string, any> = {}
    const validDegrees: number[] = []
    for (let d = 1; d <= 7; d++) {
      if (isNotNil(mode.degreeSemitones[d - 1])) validDegrees.push(d)
    }

    const rawDegrees = p.degrees as Record<string, any>
    const rawDegNums = Object.keys(rawDegrees).map(Number).sort((a, b) => a - b)
    if (JSON.stringify(rawDegNums) !== JSON.stringify(validDegrees)) {
      throw new Error(
        `[scale-profiles] ${pid}: degrees 键 [${rawDegNums}] 与结构 ${p.canonicalModeId} 有效度 [${validDegrees}] 不一致`,
      )
    }

    for (const d of validDegrees) {
      const degObj = rawDegrees[String(d)]
      if (!VALID_DEGREE_ROLES.has(degObj.role)) {
        throw new Error(`[scale-profiles] ${pid} ${d}度: 非法 role="${degObj.role}"`)
      }
      if (d === 1 && degObj.role !== "tonic") {
        throw new Error(`[scale-profiles] ${pid}: 第 1 级 role 必须为 "tonic"，实际 "${degObj.role}"`)
      }
      if (d !== 1 && degObj.role === "tonic") {
        throw new Error(`[scale-profiles] ${pid}: 非 1 级 (${d}) 不得标为 "tonic"`)
      }

      if (isNotNil(degObj.tendencyTo)) {
        const targetDeg = degObj.tendencyTo
        if (degObj.role === "tonic" || degObj.role === "pillar") {
          throw new Error(`[scale-profiles] ${pid} ${d}度 (${degObj.role}) 不得标注 tendencyTo`)
        }
        const targetObj = rawDegrees[String(targetDeg)]
        if (isNil(targetObj) || (targetObj.role !== "tonic" && targetObj.role !== "pillar")) {
          throw new Error(
            `[scale-profiles] ${pid} ${d}度 tendencyTo=${targetDeg} 必须指向有效 tonic/pillar`,
          )
        }
        const sd = mode.degreeSemitones[d - 1]
        const st = mode.degreeSemitones[targetDeg - 1]
        const dist = Math.min((sd - st + 12) % 12, (st - sd + 12) % 12)
        if (dist !== 1) {
          throw new Error(
            `[scale-profiles] ${pid} ${d}度→${targetDeg}度半音距离为 ${dist}，必须严格等于 1`,
          )
        }
      }

      const cleanDeg: Record<string, unknown> = { role: degObj.role }
      if (isNotNil(degObj.label)) cleanDeg.label = degObj.label
      if (isNotNil(degObj.tendencyTo)) cleanDeg.tendencyTo = degObj.tendencyTo
      degreesOut[String(d)] = cleanDeg
    }

    // 中国五声 / 七声（雅/清/燕）正音与二变偏音数学一致性硬校验
    if (
      p.system === "chinese_pentatonic" ||
      p.system === "chinese_yayue" ||
      p.system === "chinese_qingyue" ||
      p.system === "chinese_yanyue"
    ) {
      const suffix = pid.split("_").pop()!
      const deltaGong = CHINESE_GONG_OFFSET[suffix]
      if (isNil(deltaGong)) {
        throw new Error(`[scale-profiles] ${pid}: 无法识别中国调式主音阶名后缀`)
      }
      // 反查各绝对阶位所在度数
      const relToDegree = new Map<number, number>()
      for (const d of validDegrees) {
        const rel = (mode.degreeSemitones[d - 1] + deltaGong) % 12
        relToDegree.set(rel, d)
      }
      let passingCount = 0
      for (const d of validDegrees) {
        const rel = (mode.degreeSemitones[d - 1] + deltaGong) % 12
        const degObj = degreesOut[String(d)]
        if (isNotNil(CHINESE_ZHENG_LABEL[rel])) {
          const wantRole = d === 1 ? "tonic" : "pillar"
          if (degObj.role !== wantRole || degObj.label !== CHINESE_ZHENG_LABEL[rel] || isNotNil(degObj.tendencyTo)) {
            throw new Error(
              `[scale-profiles] ${pid} ${d}度(rel=${rel}) 正音断言失败: ${JSON.stringify(degObj)}`,
            )
          }
        } else if (isNotNil(CHINESE_PIAN_RULE[rel])) {
          const rule = CHINESE_PIAN_RULE[rel]
          const wantTarget = relToDegree.get(rule.targetRel)
          passingCount++
          if (
            degObj.role !== "passing" ||
            degObj.label !== rule.label ||
            degObj.tendencyTo !== wantTarget
          ) {
            throw new Error(
              `[scale-profiles] ${pid} ${d}度(rel=${rel}) 偏音断言失败: got=${JSON.stringify(degObj)}, want label=${rule.label} tendencyTo=${wantTarget}`,
            )
          }
        } else {
          throw new Error(`[scale-profiles] ${pid} ${d}度 出现非法中国调式半音位 rel=${rel}`)
        }
      }
      const wantPassing = p.system === "chinese_pentatonic" ? 0 : 2
      if (passingCount !== wantPassing) {
        throw new Error(`[scale-profiles] ${pid}: 偏音数应为 ${wantPassing}，实际 ${passingCount}`)
      }
    }

    const entry: Record<string, unknown> = {
      profileId: pid,
      canonicalModeId: p.canonicalModeId,
      cnName: p.cnName,
      system: p.system,
    }
    if (isNotNil(p.description)) entry.description = p.description
    if (isNotNil(p.ascendingModeId)) entry.ascendingModeId = p.ascendingModeId
    if (isNotNil(p.descendingModeId)) entry.descendingModeId = p.descendingModeId
    entry.degrees = degreesOut
    profiles[pid] = entry
  }

  return { modes, profiles }
}

// ==================== 主流程：编译 + 对比/写盘 ====================
export function compileAll(write: boolean): boolean {
  let allSame = true
  if (write) mkdirSync(OUT_DIR, { recursive: true })

  console.log(`=== static-data 编译器(${write ? "写盘模式" : "dry-run 对比"}) ===\n`)
  let cachedScaleData: { modes: Record<string, any>; profiles: Record<string, any> } | null = null
  const getScaleData = () => {
    if (isNil(cachedScaleData)) cachedScaleData = compileScaleModesAndProfiles()
    return cachedScaleData
  }

  const targets: Array<{ srcFile: string; dstFile: string; compile: () => unknown }> = [
    { srcFile: "pianokey.json5", dstFile: "notes.json", compile: compilePianokey },
    { srcFile: "interval.json5", dstFile: "intervals.json", compile: () => compilePassThrough("interval.json5") },
    { srcFile: "fifth.json5", dstFile: "fifth.json", compile: () => compilePassThrough("fifth.json5") },
    { srcFile: "chord-formulas.json5", dstFile: "chord-formulas.json", compile: compileChordFormulas },
    { srcFile: "scale-modes.json5", dstFile: "scale-modes.json", compile: () => getScaleData().modes },
    { srcFile: "scale-profiles.json5", dstFile: "scale-profiles.json", compile: () => getScaleData().profiles },
    { srcFile: "pcset-formulas.json5", dstFile: "pcset-formulas.json", compile: () => compilePassThrough("pcset-formulas.json5") },
    { srcFile: "special-sets.json5", dstFile: "special-sets.json", compile: () => compilePassThrough("special-sets.json5") },
    { srcFile: "bake-rules.json5", dstFile: "bake-rules.json", compile: () => compilePassThrough("bake-rules.json5") },
  ]

  for (const { srcFile, dstFile, compile } of targets) {
    const produced = serialize(compile())
    const existing = readDst(dstFile)
    const same = produced === existing

    if (!same) allSame = false
    console.log(`${same ? "✓ 零差异" : "△ 有差异"}  ${srcFile} → ${dstFile}  (${(produced.length / 1024).toFixed(1)}KB)`)

    if (!same) {
      let a: any
      let b: any
      try {
        a = JSON.parse(produced)
        b = JSON.parse(existing)
      } catch {
        a = b = null
      }
      if (isNotNil(a) && isNotNil(b)) {
        const isArr = Array.isArray(b)
        const keysA = new Set<string>()
        const keysB = new Set<string>()
        if (isArr) {
          for (const r of a) Object.keys(r).forEach(k => keysA.add(k))
          for (const r of b) Object.keys(r).forEach(k => keysB.add(k))
        } else {
          for (const r of Object.values(a)) Object.keys(r).forEach(k => keysA.add(k))
          for (const r of Object.values(b)) Object.keys(r).forEach(k => keysB.add(k))
        }
        const added = [...keysA].filter(k => !keysB.has(k))
        const removed = [...keysB].filter(k => !keysA.has(k))
        const lenA = isArr ? a.length : Object.keys(a).length
        const lenB = isArr ? b.length : Object.keys(b).length
        console.log(`    条目: ${lenA} vs 现有 ${lenB}`)
        if (added.length) console.log(`    新增字段: ${added.join(", ")}`)
        if (removed.length) console.log(`    移除字段: ${removed.join(", ")}`)
        if (!added.length && !removed.length && lenA === lenB) {
          console.log("    (字段集相同——差异为格式/顺序/值级)")
        }
      }
    }
    if (write) writeFileSync(resolve(OUT_DIR, dstFile), produced, "utf-8")
  }

  console.log(`\n${allSame ? "全部 9 个定义表与现有产物一致" : "存在差异(见上)"}`)
  if (write) console.log("已写入 static-data/")
  return allSame
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  compileAll(WRITE)
}
