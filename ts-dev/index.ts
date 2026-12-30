/**
 * music12 数据生产入口 (pnpm gen:static-data)
 *
 * v6.0 三层架构：彻底废除 chord-instances / scale-instances 巨表，
 * 仅从 ts-dev/raw-static/*.json5 编译 9 张定义表至 static-data/：
 *   notes(35) / intervals(39) / fifth(42) / chord-formulas(97) /
 *   scale-modes(45) / scale-profiles(63) / pcset-formulas / special-sets(117) / bake-rules
 */
import { mkdirSync } from "fs"
import { resolve, dirname } from "path"
import { fileURLToPath } from "url"
import { compileAll } from "./compileStaticData"

const __dirname = dirname(fileURLToPath(import.meta.url))
const OUT_DIR = resolve(__dirname, "../static-data")

mkdirSync(OUT_DIR, { recursive: true })

/** 数据生产主流程（供 build-all 函数式调用与直接执行共用） */
export const generateAll = () => {
  console.log("=== music12 数据生产（9 张定义表编译） ===")
  console.log(`输出目录: ${OUT_DIR}\n`)
  compileAll(true)
  console.log("\n✅ 全部 9 张定义表编译完成。JSON 已写入 static-data/")
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  generateAll()
}
