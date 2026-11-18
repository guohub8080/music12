// @ts-nocheck
// 对照测试:同一批「无匹配」输入,mtkit(v1 引擎) vs music12 v4 各返回什么
// mtkit 是本机 v1 引擎,不在本仓库内:设 MTKIT_PATH 指向其入口后运行,
// 未设置时跳过 mtkit 列,仅输出 music12 v4 结果。
import { findChord as findV4 } from "../../../typescript/Find"

const cases: Array<[string, number[]]> = [
  ["D-E-F-F♯   (v4 无匹配案例1)", [2, 4, 5, 6]],
  ["E♭-E-F-A   (v4 无匹配案例2)", [3, 4, 5, 9]],
  ["C-E-G      (正常大三)", [0, 4, 7]],
  ["C-E-G-B    (maj7)", [0, 4, 7, 11]],
]

;(async () => {
const mtkit: any = process.env.MTKIT_PATH ? await import(process.env.MTKIT_PATH) : null
for (const [label, ids] of cases) {
  console.log(label)
  // mtkit: findChord(locationList, isStrictlyMatch=false 模糊, rootNoteLocation=undefined)
  let mtkResult: any[] = []
  try {
    mtkResult = mtkit?.chord?.findChord?.(ids, false) ?? []
  } catch (e) {
    console.log(`   mtkit 调用异常: ${(e as Error).message}`)
  }
  const v4 = findV4(ids.map(x => x + 60))
  console.log(`   mtkit 模糊层 → ${mtkResult.length} 个: ${mtkResult.slice(0, 4).map((x: any) => `${x.chordKey}@${x.rootNoteLocation}`).join(", ") || "(空)"}`)
  console.log(`   v4   两层   → ${v4.length} 个: ${v4.slice(0, 4).map(x => `${x.formulaId}@${x.pianoKeyIdRoot}`).join(", ") || "(空)"}`)
  console.log()
}
})()
