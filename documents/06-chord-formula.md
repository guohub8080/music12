# 和弦公式图鉴（ChordFormula）

在 music12 中，**新建和弦**只需面向 18 个原子功能骨架（见 [Chord 文档](./05-chord.md)），而 `ChordFormula` 模块则作为**只读的 97 条标准和弦图鉴与逆向命名词典**存在，承担三项职责：

1. **哈希烘焙种子**：97 公式 × 12 根音 = 1,164 个基础实例，经烘焙管线生成 3–7 音 O(1) 反查哈希表；
2. **骨架逆向双射认亲**：每条公式都拥有全表唯一的 `(skeletonId, decorations)` 坐标，使 `Chord` 实例在组合变音/叠置后能以 O(1) 自动认出传统名称与紧凑记谱；
3. **多维标签图鉴检索**：支持按家族、性质、变音、结构等正交标签跨维度筛选和弦词条。

## 查询单条与全量公式元数据

```ts
import {
  CHORD_FORMULA_ID,
  SKELETON_IDS,
  TRIAD_SKELETON_IDS,
  getAllChordFormulaMetaList,
  getChordFormulaMetaById,
} from "music12/chord-formula"

// 18 个原子功能骨架与 6 个三音/挂留根基骨架常量
console.log(SKELETON_IDS.length)        // 18
console.log(TRIAD_SKELETON_IDS.length)  // 6

// 按规范 ID 查询词条元数据
const lydian7 = getChordFormulaMetaById(CHORD_FORMULA_ID["maj7#11"])
console.log(lydian7.cnName)           // "大七增十一"
console.log(lydian7.scoreDisplay)     // "maj7#11"
console.log(lydian7.skeletonId)       // "maj7"
console.log(lydian7.triadSkeletonId)  // "maj3"
console.log(lydian7.isSkeleton)       // false
console.log(lydian7.decorations)      // { "11": "aug" }
console.log(lydian7.intervalList)     // [["maj", 3], ["p", 5], ["maj", 7], ["aug", 11]]
console.log(lydian7.notesNum)         // 5
console.log(lydian7.baseKeyMask)      // 0x8D1（以 0 为根的 12-bit 位掩码）
console.log(lydian7.tags)             // ["chord7", "maj7", "altered", "sharp11"]

// 获取全部 97 条标准和弦词典
console.log(getAllChordFormulaMetaList().length) // 97
```

### 规范公式 ID 命名铁律

全部 97 条 `chordFormulaId` 严格遵循「**骨架前缀 + 显式修饰后缀**」的小写字母数字与 `#` 语法（`^[a-z][a-z0-9#]*$`），杜绝与乐谱展示字符串混同：

- **六和弦家族**：`maj6`（记谱 `"6"`）、`min6`（`"m6"`）、`maj6add9`（`"69"`）、`min6add9`（`"m69"`）
- **三和弦加音与变音**：`maj3b5`（记谱 `"(b5)"`，防止 `B` 根音拼成 `Bb5` 与 `B♭5` 强力和弦混淆）、`maj3add2`、`min3add2`、`maj3add9`、`min3add9`、`maj3add11`、`min3add11`、`maj3add#11`、`min3add#11`
- **挂留加六度**：`sus2add6`（记谱 `"6sus2"`）、`sus4add6`（记谱 `"6sus4"`）
- **七和弦变音与加音**：`maj7`（记谱 `"maj7"`）、`maj7#5`、`dom7add6`、`dom7add13` 等

## 多维标签系统（`T_ChordTag`）

每条公式的 `tags` 均由纯函数 `deriveTags(intervalList)` 在编译期从音程列表自动推导，分 5 个正交维度：

| 维度 | 可选标签（`T_ChordTag`） | 语义说明 |
|---|---|---|
| **家族** | `chord3` `chord7` `chord9` `chord11` `chord13` `sus` | 三度连续堆叠到达的最高层级（无三度归入 `sus`） |
| **挂留扩展** | `ext5` `ext7` `ext9` `ext13` | `sus` 家族扩展到的最高度数层级 |
| **核心性质** | `maj` `min` `dom` `maj7` `minmaj7` `dim` `halfdim` `aug` | 由三度、五度、七度共同决定的和声功能色彩 |
| **变音特征** | `altered` `sharp5` `flat5` `sharp9` `flat9` `sharp11` `flat13` | 含有的具体变化音程 |
| **附加结构** | `add` `add6` | 含跨级附加音（如 `add2`/`add9`/`add11`）或大六度（`maj6`/`min6`/`sus*add6`） |

```ts
import { deriveTags, getChordFormulaByTags } from "music12"

// 多标签交集查询（AND 语义）
getChordFormulaByTags(["dom", "altered"]) // 所有属功能变音和弦（dom7#5、dom7b9、dom9#11...）
getChordFormulaByTags(["sus", "ext13"])   // [dom13sus4, maj13sus4, maj13sus2]
getChordFormulaByTags(["add"])            // 所有含跨级 add 结构的公式（含 maj3add2、maj3add9 等）
getChordFormulaByTags([]).length          // 97（空条件返回全表）

// 对任意自定义音程列表现场推导标签
deriveTags([["maj", 3], ["aug", 5], ["min", 7], ["maj", 9]])
// ["chord9", "dom", "altered", "sharp5"]
```

## 97 条词典公式的 18 骨架归属分布

97 条公式全部无碰撞地落入 18 个原子骨架名下（编译期由 `verifyChordFormulas.ts` 做 1,504 项双射与位掩码不变量校验）：

| 骨架家族 | 包含原子骨架 | 挂载词典公式示例 |
|---|---|---|
| 三和弦根基 | `maj3` `min3` `dim3` `aug3` | `maj3b5`, `maj3add2`, `maj3add9`, `maj3add#11`, `min3add2`, `min3add9` |
| 挂留根基 | `sus2` `sus4` | `sus2add6` (`6sus2`), `sus4add6` (`6sus4`) |
| 六和弦四音骨架 | `maj6` `min6` | `maj6add9` (`69`), `min6add9` (`m69`) |
| 七和弦四音骨架 | `maj7` `dom7` `min7` `halfdim7` `dim7` `minmaj7` | `maj7#5`, `maj7#11`, `maj9..13`, `dom7b9`, `dom7#9`, `dom9..13`, `min9b5` (`halfdim7+9`), `minmaj9..13` |
| 挂留七四音骨架 | `dom7sus2` `dom7sus4` `maj7sus2` `maj7sus4` | `dom7sus4b9`, `dom9sus4`, `dom13sus4`, `maj9sus4`, `maj13sus4`, `maj13sus2` |
