/**
 * 生成精简版音阶哈希表 static-data/scale-hash.json（纯第二层身份索引，spec/06 §5.2）
 *
 * v6.0 瘦身架构：
 *   - 键：126 个唯一键集（字母序单字母符号串 C P D Q E F X G Y A Z B，与 chord-hash 同构）
 *   - 值：Array<{ rootPianoKeyId, rootPianoKeySymbol, scaleModeId }>
 *   - 精确覆盖 45 唯一结构 × 12 根音 = 540 条唯一读法（零同形重复、零表内拼写冗余）
 *   - 运行时元数据（cnName/tonicQuality/forte/tags/profileIds）由第一层 SCALE_MODE_META_MAP O(1) 组装，
 *     五线谱拼写由第三层 scale.getSpellings() 按需推导。
 */
import { readFileSync, writeFileSync } from "fs"
import { resolve, dirname } from "path"
import { fileURLToPath } from "url"
import { serialize } from "./compileStaticData"

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = resolve(__dirname, "..")
const SYMBOLS = ["C", "P", "D", "Q", "E", "F", "X", "G", "Y", "A", "Z", "B"]

export interface I_SlimScaleHashEntry {
  rootPianoKeyId: number
  rootPianoKeySymbol: string
  scaleModeId: string
}

/** 主流程（供 build-all 函数式调用） */
export const generateScaleHash = (): Record<string, I_SlimScaleHashEntry[]> => {
  const modes: Record<string, { semitones: number[] }> = JSON.parse(
    readFileSync(resolve(ROOT, "static-data", "scale-modes.json"), "utf-8"),
  )

  const table: Record<string, I_SlimScaleHashEntry[]> = {}
  const seenPairs = new Set<string>()
  let readingsTotal = 0

  for (const [sid, m] of Object.entries(modes)) {
    for (let root = 0; root < 12; root++) {
      const keyIds = m.semitones.map(s => (root + s) % 12)
      const sorted = [...new Set(keyIds)].sort((a, b) => a - b)
      const key = sorted.map(i => SYMBOLS[i]).sort().join("")

      const pairKey = `${root}|${sid}`
      if (seenPairs.has(pairKey)) {
        throw new Error(`scale-hash 重复读法: ${pairKey}`)
      }
      seenPairs.add(pairKey)

      if (!table[key]) table[key] = []
      table[key].push({
        rootPianoKeyId: root,
        rootPianoKeySymbol: SYMBOLS[root],
        scaleModeId: sid,
      })
      readingsTotal++
    }
  }

  writeFileSync(resolve(ROOT, "static-data", "scale-hash.json"), serialize(table), "utf-8")

  const modeCount = Object.keys(modes).length
  const expected = modeCount * 12
  if (readingsTotal !== expected) {
    throw new Error(`scale-hash 覆盖不完整: ${readingsTotal}/${expected}`)
  }
  const keysetCount = Object.keys(table).length
  if (keysetCount !== 126) {
    throw new Error(`scale-hash 唯一键集数应为 126，实际 ${keysetCount}`)
  }

  console.log(`  ✓ scale-hash.json (${keysetCount} 键集, ${readingsTotal} 条唯一读法, 覆盖 ${modeCount}×12)`)
  return table
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  console.log("=== scale-hash 生成 ===")
  generateScaleHash()
}
