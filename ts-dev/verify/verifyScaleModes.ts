// @ts-nocheck
// scale-modes.json5 (45 唯一结构) & scale-profiles.json5 (63 档案) 独立第二重编译验证器
import { isNil, isNotNil } from "es-toolkit/predicate"
import { readFileSync } from "fs"
import { resolve, dirname } from "path"
import { fileURLToPath } from "url"
import JSON5 from "json5"

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = resolve(__dirname, "../..")
const modeSrc = JSON5.parse(readFileSync(resolve(ROOT, "ts-dev/raw-static/scale-modes.json5"), "utf-8"))
const modeDst = JSON.parse(readFileSync(resolve(ROOT, "static-data/scale-modes.json"), "utf-8"))
const profSrc = JSON5.parse(readFileSync(resolve(ROOT, "ts-dev/raw-static/scale-profiles.json5"), "utf-8"))
const profDst = JSON.parse(readFileSync(resolve(ROOT, "static-data/scale-profiles.json"), "utf-8"))
const intervals = JSON.parse(readFileSync(resolve(ROOT, "static-data/intervals.json"), "utf-8"))

const GAP: Record<string, number> = {}
for (const i of intervals) GAP[`${i.type}/${i.num}`] = i.semitoneGap
const MAJOR_BASE: Record<number, number> = { 1: 0, 2: 2, 3: 4, 4: 5, 5: 7, 6: 9, 7: 11 }
const VALID_ROLES = new Set(["tonic", "characteristic", "leading", "pillar", "normal", "passing"])

let pass = 0
let fail = 0
const errors: string[] = []
const check = (ok: boolean, msg: string) => {
  if (ok) pass++
  else {
    fail++
    errors.push(msg)
  }
}

check(Object.keys(modeSrc).length === 45 && Object.keys(modeDst).length === 45, `调式唯一结构数应为 45`)
check(Object.keys(profSrc).length === 63 && Object.keys(profDst).length === 63, `调式档案总数应为 63`)

const seenShapes = new Set<string>()
const seenMasks = new Set<number>()

for (const sid of Object.keys(modeDst)) {
  const s = modeSrc[sid]
  const d = modeDst[sid]
  check(isNotNil(s), `源缺 ${sid}`)
  check(d.scaleModeId === sid, `${sid} scaleModeId 不符`)
  check(d.name === s.name && d.tonicQuality === s.tonicQuality, `${sid} name/tonicQuality 不符`)
  check(["major", "minor", "halfdim7", "dim7"].includes(d.tonicQuality), `${sid} tonicQuality 越界`)
  check(d.degreeIntervals.length === 7 && JSON.stringify(d.degreeIntervals[0]) === JSON.stringify(["p", 1]), `${sid} 槽 0 应为 ["p",1]`)
  check(d.degreeSemitones.length === 7 && d.degreeSemitones[0] === 0, `${sid} degreeSemitones 槽 0 应为 0`)
  check(d.degreeAlterations.length === 7 && d.degreeAlterations[0] === 0, `${sid} degreeAlterations 槽 0 应为 0`)

  const shape = JSON.stringify(d.degreeIntervals)
  check(!seenShapes.has(shape), `${sid} interval 结构重复碰撞`)
  seenShapes.add(shape)
  check(!seenMasks.has(d.baseKeyMask), `${sid} baseKeyMask 重复碰撞`)
  seenMasks.add(d.baseKeyMask)

  let expectMask = 1
  const expectSemis = [0]
  for (let i = 0; i < 6; i++) {
    const deg = i + 2
    const item = s.intervalList[i]
    if (isNil(item)) {
      check(isNil(d.degreeIntervals[deg - 1]) && isNil(d.degreeSemitones[deg - 1]) && isNil(d.degreeAlterations[deg - 1]), `${sid} ${deg}度缺度非 null`)
    } else {
      const [t, n] = item
      check(n === deg, `${sid} 槽 ${deg} 度数不符`)
      const semi = GAP[`${t}/${n}`]
      expectSemis.push(semi)
      expectMask |= 1 << semi
      check(d.degreeSemitones[deg - 1] === semi, `${sid} ${deg}度 semitones`)
      check(d.degreeAlterations[deg - 1] === semi - MAJOR_BASE[deg], `${sid} ${deg}度 degreeAlterations`)
    }
  }
  check(JSON.stringify(d.semitones) === JSON.stringify(expectSemis), `${sid} semitones 紧凑列表不符`)
  check(d.notesNum === expectSemis.length, `${sid} notesNum 不符`)
  check(d.baseKeyMask === expectMask, `${sid} baseKeyMask 不符`)
  check(d.profileIds[0] === sid, `${sid} 主档案应排首`)
}

// 独立校验 63 张 ScaleProfile
for (const pid of Object.keys(profDst)) {
  const p = profDst[pid]
  const m = modeDst[p.canonicalModeId]
  check(isNotNil(m), `${pid} canonicalModeId=${p.canonicalModeId} 不存在`)
  check(m.profileIds.includes(pid), `${pid} 未反向注册进 ${p.canonicalModeId}.profileIds`)
  check(p.degrees["1"]?.role === "tonic", `${pid} 1 度非 tonic`)
  for (const [degStr, info] of Object.entries(p.degrees) as Array<[string, any]>) {
    const d = Number(degStr)
    check(VALID_ROLES.has(info.role), `${pid} ${d}度 role 非法`)
    check(isNotNil(m.degreeSemitones[d - 1]), `${pid} ${d}度在结构中为缺度`)
    if (isNotNil(info.tendencyTo)) {
      const sd = m.degreeSemitones[d - 1]
      const st = m.degreeSemitones[info.tendencyTo - 1]
      const dist = Math.min((sd - st + 12) % 12, (st - sd + 12) % 12)
      check(dist === 1, `${pid} ${d}→${info.tendencyTo} 半音距非 1`)
    }
  }
}

console.log("=== scale-modes (45) & scale-profiles (63) 独立编译验证 ===")
console.log(`断言: ${pass + fail} 通过: ${pass} 失败: ${fail}`)
if (fail > 0) {
  for (const e of errors.slice(0, 20)) console.log(`  ✗ ${e}`)
  process.exit(1)
}
console.log("全部一致 ✓ 45 唯一结构 + 63 文化角色档案全部校验通过")
