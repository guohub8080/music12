// @ts-nocheck
/**
 * 基座数据生成器 —— 烘焙管线的第 3 步(本地版)
 *
 * 从 static-data/chord-formulas.json 出发,展开为 全部公式 × 12 根 实例,
 * 包含 pianoKeyIds 等全部音集字段。
 */
import { readFileSync, writeFileSync } from "fs"
import { resolve, dirname } from "path"
import { fileURLToPath } from "url"
import { isObject } from "es-toolkit/compat"

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = resolve(__dirname, "../..")
const SYMBOLS = ["C", "P", "D", "Q", "E", "F", "X", "G", "Y", "A", "Z", "B"]

function pretty(value, indent = 0) {
  const pad = " ".repeat(indent)
  if (Array.isArray(value)) {
    const items = value.map(v => pretty(v, indent + 2))
    const oneLine = `[${value.map(v => JSON.stringify(v)).join(", ")}]`
    if (oneLine.length <= 80) return oneLine
    return `[\n${pad}  ${items.join(`,\n${pad}  `)}\n${pad}]`
  }
  if (isObject(value)) {
    const entries = Object.entries(value)
      .map(([k, v]) => `${pad}  ${JSON.stringify(k)}: ${pretty(v, indent + 2)}`)
    return `{\n${entries.join(",\n")}\n${pad}}`
  }
  return JSON.stringify(value)
}

export function generateBaseInstances(): void {
  const formulas = JSON.parse(
    readFileSync(resolve(ROOT, "static-data/chord-formulas.json"), "utf-8"),
  )
  const instances = []
  for (const [formulaId, formula] of Object.entries(formulas)) {
    const { intervalList, semitonesList } = formula as any
    for (let root = 0; root < 12; root++) {
      const pianoKeyIds = [root]
      const pianoKeyIdToInterval = { [root]: { intervalType: "p", intervalNum: 1 } }
      const intervalToPianoKeyId = { 1: { intervalType: "p", pianoKeyId: root } }
      for (let i = 0; i < intervalList.length; i++) {
        const [intervalType, intervalNum] = intervalList[i]
        const semitone = semitonesList[i]
        const keyId = (root + semitone) % 12
        pianoKeyIds.push(keyId)
        pianoKeyIdToInterval[keyId] = { intervalType, intervalNum }
        intervalToPianoKeyId[intervalNum] = { intervalType, pianoKeyId: keyId }
      }
      instances.push({
        rootPianoKeyId: root,
        rootPianoKeySymbol: SYMBOLS[root],
        chordFormulaId: formulaId,
        pianoKeyIds,
        pianoKeySymbols: pianoKeyIds.map(k => SYMBOLS[k]),
        pianoKeyIdsSorted: [...pianoKeyIds].sort((a, b) => a - b),
        notesNum: intervalList.length + 1,
        pianoKeyIdToInterval,
        intervalToPianoKeyId,
      })
    }
  }
  const outPath = resolve(__dirname, "base-instances.json")
  writeFileSync(outPath, pretty(instances) + "\n", "utf-8")
  console.log(`基座数据生成完成:${instances.length} 个实例(${Object.keys(formulas).length} × 12)`)
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  generateBaseInstances()
}
