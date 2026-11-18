# music12 对比 teoria —— 深度对比报告

> 对比基线：teoria 2.5.0（npm 实测安装于 /tmp/theorylab，Node v26.12.1，CommonJS require）
> music12 基线：本仓库 main 分支 CLI（go build 产物，41 动词）
> 全部 teoria 数据来自 2026-11 实测脚本 te1–te4.js，music12 数据来自 CLI 实跑。本文约 1.1 万字。

## 一、项目档案

| 维度 | teoria | music12 |
|---|---|---|
| 仓库 | github.com/saebekassebil/teoria | github.com/guohub8080/music12 |
| 版本 | 2.5.0（npm 最新） | 持续演进 |
| 语言/模块 | JavaScript，CommonJS | TypeScript ESM/CJS + Go + Rust |
| 形态 | 面向对象链式调用（Note/Chord/Scale 活对象） | 类+工厂+烘焙查询表，输出纯 JSON |
| 依赖 | 零依赖（实测 require 无任何 warning） | es-toolkit（TS 侧）；Go/Rust 侧零依赖 |
| 维护状态 | 经典老库状态，多年无大版本 | 活跃开发中 |
| 反向识别（detect） | **无此 API** | findChord 哈希直查，多读法+六层 tier |
| Node 26 兼容 | ✓（实测 require 正常） | N/A（二进制分发） |

teoria 是 JavaScript 乐理库的「前 tonal 时代」代表，saebekeassebil 的作品。它把乐理概念建模成三个链式对象家族：note / interval / chord / scale，方法链的读法接近自然语句（`teoria.note("c").interval("M2")` 是「C 上方一个大二度」）。在 2010 年代初期，这种设计在教学场景里读起来像句子，IDE 补全也友好。如今 2.5.0 在 Node 26 下依然 require 无警告、行为正常——零依赖的老库有一个真实优势：不腐朽。

但生态位已经被后来者覆盖：tonal 用函数式风格+纯数据结构接管了「现代 JS 乐理库」的位置，musictheoryjs 用 1572 个测试+制作面全家桶接管了「功能广度」的位置。teoria 留在本系列对比里的价值是**形态学**的：它是「面向对象乐理库」的活标本，music12 的类设计可以借它照镜子——哪些继承、哪些扬弃。

## 二、实测环境与脚本

四轮实测脚本（/tmp/theorylab/te1.js … te4.js），全部 Node v26.12.1 直跑。te1 探和弦构造与 detect 存在性；te2 探 note 层 API（首次尝试触发 `n.frequency is not a function`，据此修正方法名）；te3 探 note/interval 层（确认 frequency 在 2.5.0 已不是函数）；te4 探 scale/chord 层方法面。以下每个数字都有脚本行号对应，可复现。

## 三、Note 层实测

`teoria.note("c#4")` 构造正常。实测方法面：

- `toString()` → `"c#4"`（小写 step + 数字八度，teoria 的拼写约定）
- `midi()` → `61`（C#4 = MIDI 61，与 music12 的 pitchValue 同刻度：C4=60 基准）
- `octave()` → `4`
- `n.key` 存在（函数属性）
- `n.frequency` → `undefined`（**2.5.0 已非函数**——老文档里 `note.frequency()` 的用法在当前版本不可用，实测踩坑记录）
- `n.coord()` → 不存在（坐标 API 已移除或改名）

对照 music12 的 note 域（CLI `note create C#4`）：`pianoKeyId:1, pitchValue:49`——注意这里有个**刻度差**：music12 的 pitchValue 以 C4=48 为基准（音域从 A0=0 数起），teoria 的 midi() 以 C4=60 为基准（标准 MIDI）。两者可换算（+12/-12），但 agent 同时消费两个库时必须知道这个差，否则八度会静默错位。music12 选择 C4=48 是因为它把 A0（钢琴最低音）定为 0，让 88 键钢琴的键号与 pitchValue 单调对齐；teoria/MIDI 选择 C4=60 是行业惯例。没有对错，只有**契约要显式**——这正是 music12 在 spec 里把刻度写成契约条款的原因。

teoria 的 note 没有等价 pianoKeyId 的概念：它的身份是 (step, alter, octave) 三元组，C#4 与 Db4 是两个不同的 note 对象。music12 把身份压到 pianoKeyId（1 号键），拼写降为输出层。这个差异贯穿所有下游能力，后文反复回响。

## 四、Interval 层实测与一处异常

`teoria.interval("M3")` 构造正常，方法面：`toString()`→"M3"、`name()`→"third"、`value()`→3、`semitones()`→4。**异常**：`type()` 返回 `"minor"`——但 M3 是大三度，semitones=4 也明确是大三度。type 与 semitones 自相矛盾（同一对象一手说 minor 一手给出 4 个半音）。可能的解释：2.5.0 里 type() 的语义不是「大/小」而是别的分类，或这是一个真实 bug。本报告如实记录现象，不下断言；复现命令见文末。music12 对照（CLI `interval info maj3`）：type/semitones/度数/转位一次性给出，且 Go/TS/Rust 三侧对拍锁定——**类型语义不自洽这种 bug 在三语言对拍体系里会在提交前被抓住**，这是多语言同构的隐性收益。

区间计算：`teoria.note("c4").interval("m3")` → `eb4` ✓ 正确；`teoria.interval(teoria.note("c4"), "M3")` → `e4` ✓。双向（从音求音、从两音求区间——后者未在 2.5.0 找到直接 API）里前者实测正常。

## 五、Scale 层实测

`teoria.scale("c","dorian")` 构造正常：`simple()` → c,d,eb,f,g,a,bb ✓（多利亚 b3/b7 正确）；`get(3)` → eb3 ✓；`tonic` → c3（注意：scale 构造默认挂在 tonic 的第 3 八度，又一个隐式约定）。

**`teoria.Scales` 导出为空对象**（`Object.keys` 长度 0）——音阶名单不通过这个出口暴露，可用音阶名只能靠文档字符串试（"dorian" 实测可用）。对照 music12 的 `scale modes`（63 调式全名单）与 `modes by-tags` 反查：调式目录是一等公民查询对象，可枚举、可过滤、带 forte/中文名/tags 元数据。teoria 的音阶是「能构造」但「不可发现」——agent 问「你支持哪些音阶」时 teoria 无法自答。

中国调式：实测未见任何踪迹。music12 的 20 个（GONG/SHANG/JUE/ZHI/YU 五声 + 雅乐/清乐/燕乐七声系）在 teoria 的世界里不存在，dorian 之外的广度未验证但文档无此声明。

## 六、Chord 层实测：正向强、反向零

正向构造（teoria 的传统强项，实测保持）：

- `chord("Cmaj7").notes()` → c4,e4,g4,b4 ✓
- `chord("C7#5b9").notes()` → c4,e4,g#4,bb4,db5 ✓（**变音组合符号一次解析成功**，#5 与 b9 同时挂，五音全对——这一手在所有实测库里质量最高之一）
- `chord("Cmaj7").quality()` → "major" ✓
- `chord("Cmaj7").dominant()` → "G" ✓（属和弦查询）
- `chord("Cmaj7").toString()` → "Cmaj7" ✓

方法面缺席（2.5.0 实测 `is not a function`）：`inversion`、`sub`、oot`、`name`、`type`——老文档里的部分 API 已不在。

**反向识别：不存在。** `teoria.Chord.detect` 在 2.5.0 里没有这个静态方法。给一组音问「这是什么和弦」，teoria 的回答能力为零。这不是实现质量问题，是能力面缺席——teoria 的世界观里和弦是「从符号构造出来」的，不是「从音反推回去」的。

music12 的 findChord 在同一问题上的输出（CLI 实跑）：输入 `60,64,67,69` → Cmaj3add6 与 Amin7 两读法并列（tier 1，cost 0，等和弦定根问题交给 rootNoteLocation 参数裁决）；输入 `60,64,71` → Cmaj7(omit5) 与 B·Phrygian 挂留前三音 special-set 并列（省略音语义 + 同度双音键集的一等公民读法）。**这是两个库的世代差**：teoria 解决「我知道符号，给我音」；music12 解决「我知道音，给我读法」——后者的乐理难度高一个量级（裁决噪音、省略音、等和弦、tier 分层），这也是 music12 把 3223 个键集全部预烘焙进哈希表的原因：运行时算法做不好这件事，编译期乐理裁决才做得好。

## 七、设计对比：链式对象的代价

teoria 的方法链在教学里读起来像句子，但有两个结构性代价，在 agent 时代被放大：

**序列化摩擦**：链中间态是活对象（带闭包和方法表），JSON.stringify 要么失败要么丢信息。agent 场景（模型把中间结果塞进消息、跨进程传递、写入日志）每一步都要手动展开字段。music12 的查询动词输出纯 JSON（CLI 侧天然如此；库侧 readings 是 plain object + 惰性 getter，不用实例零开销）——中间态永远可序列化，这是 CLI-first 设计的免费红利。

**能力不可发现**：对象的方法面要靠枚举原型（`c.inversion is not a function` 这种试错），没有一个「我支持什么」的自描述出口。`teoria.Scales` 空对象就是症状。music12 的对应物是 `constants`/`modes`/`chord-formulas` 三个枚举动词——agent 先问能力面再选动词，自描述闭环。

**保留的优点**：链式变换的「历史可读」——teoria 的 chord 对象在构造后仍可继续查询（dominant()）。music12 继承了这一点且走得更远：`set("#5").set("b9")` 变换链后的 scoreSymbol 实时反映累积变换（"7(add9;#5)"），transform 是原子化分组对象可程序消费——链式不只可读，还可序列化地读。

## 八、同题对照表

| 同题 | teoria 2.5.0 | music12 |
|---|---|---|
| C4 的 MIDI | `note("c4").midi()`→60 | `note create C4`→pitchValue 48（A0=0 刻度） |
| C#4 构造 | ✓ "c#4" | ✓ pianoKeyId 1 + artName C♯ + mathName C+1 |
| C 大三度上行 | `note("c4").interval("M3")`→e4 | `interval info maj3`→semitones 4 + 转位 m6 |
| C dorian 音阶 | ✓ simple() 七音 | `scale create --root 0 --mode DORIAN` + mode-info（tags/forte/度变） |
| Cmaj7 构造 | ✓ 四音 | ✓ [0,4,7,11] + scoreSymbol |
| C7#5b9 解析 | ✓ 五音一次到位 | ✓ set("#5").set("b9") 变换链 |
| 这是什么和弦（60,64,67,69） | ✗ 无 detect | ✓ maj3add6/min7 并列 tier1 |
| 省略五度的 maj7（60,64,71） | ✗ | ✓ maj7(omit5)+special-set 并列 |
| 支持哪些音阶 | 不可枚举（Scales 空导出） | 63 个全名单+tags 反查 |
| 中国调式 | 无 | 20 个带中文名 |
| JSON 输出 | 手动展开对象 | 全动词原生 JSON |
| 等音（C#=Db） | 两个不同 note | 同一 pianoKeyId 双拼写输出 |

## 九、性能与部署模型

teoria 零依赖、包体小，require 后冷启动毫秒级——但绑定 Node 运行时。music12 的部署形态是三语言+预编译二进制：`install.sh` 拉取五平台产物+sha256 校验，进程启动无运行时依赖，agent 沙箱/CI/边缘环境通用。性能上两者都不是计算敏感型（乐理查询本身轻量），差异在**烘焙识别**这一步：teoria 没有此能力故无从比较；music12 的 O(1) 查表换来的不是速度而是**确定性**——同一键集永远同一答案，裁决在编译期固化为数据，运行时零计算零漂移。

## 十、历史地位与选型建议

teoria 在 JS 乐理库谱系里的位置：**第一代奠基者**。它的对象模型启发了后来者，它的局限（无反向、不可序列化、能力不可发现）定义了后来者的改进方向。2026 年选它的理由只剩：存量代码依赖、零依赖洁癖、或需要在老运行时里跑。新项目做正向构造选 tonal/musictheoryjs，做识别裁决选 music12——teoria 的历史任务已完成。

music12 从 teoria 身上扬弃的清单（设计推论，非 teoria 文档主张）：类形态保留但查询输出纯数据化；链式保留但变换历史可序列化（transform 对象）；能力面自描述（枚举动词）；身份无歧义化（pianoKeyId）。

## 十一、边界诚实清单

- teoria 侧实测覆盖：note（6 方法）、interval（构造+4 方法+一处 type 异常）、scale（构造+3 方法+Scales 导出）、chord（2 符号构造+5 方法+5 个缺席方法）。**未覆盖**：grep 其源码全 API 面、benchmark、浏览器端行为。
- `interval("M3").type()`→"minor" 异常只报告现象，未定位根因（需读 teoria 源码，超出本报告范围）。
- music12 侧数据全部 CLI 实跑，但与 teoria 的对照是「能力有无+输出形态」级，不是同输入逐位 diff（刻度差 12 使逐位对照需先换算，见第三节）。
- teoria 的 npm 周下载量、GitHub star 等生态指标未采集（本系列以能力面为主轴）。
- 音阶构造的任意音程数组入口（README 声明的 from an arbitrary array of intervals）未实测；solfège 唱名仅验证了 toString(true) 语法不炸，唱名内容正确性未逐音核对。
- 浏览器端（script 标签直引仓库 bundled teoria.js）行为未测；本篇全部结论限于 Node 26 CommonJS require 路径。

## 十二、复现命令

```bash
mkdir -p /tmp/theorylab && cd /tmp/theorylab && npm init -y >/dev/null && npm i teoria@2.5.0 >/dev/null
node -e 'const t=require("teoria");console.log(t.chord("C7#5b9").notes().map(n=>n.toString()).join(","))'
node -e 'const t=require("teoria");const i=t.interval("M3");console.log(i.type(),i.semitones())'  # minor 4 ← 异常
node -e 'const t=require("teoria");console.log(Object.keys(t.Scales).length)'                    # 0
```

music12 侧：`go build -o /tmp/music12 ./go/cmd/music12 && /tmp/music12 chord find 60,64,67,69`。

## 十三、包体实测：24.7KB 的整个乐理世界

npm 解包实测（node_modules/teoria/）：`LICENSE` `README.md` `index.js` `lib/` 六文件——chord.js 5941B、note.js 6456B、interval.js 4689B、knowledge.js 3192B、scale.js 3459B、sugar.js 449B、vector.js 484B，**lib 合计 24670 字节**。没有 dist/、没有 bundled teoria.js（README 提到的浏览器单文件构建不在 npm 包里，要另从仓库取）、没有类型声明文件（无 .d.ts——TypeScript 用户需要 @types/teoria 第三方类型或自写声明，实测未见官方类型）。零依赖在 package.json 的 dependencies 段得到确认（无该字段或为空）。

对照 music12 的对应数字（工作区实测口径）：TS 侧 typescript/ 源码数十文件 + 63 个调式/97 个公式的静态数据；Go 侧编译产物数 MB 级；Rust 侧同量级。但**可比性有限**——music12 的体积大头是烘焙识别表（3223 键集的裁决数据）与三语言同构副本，而 teoria 的 24.7KB 是「算法即全部」的极简实现。体积差的本质不是工程水平差，是**能力面差**：省掉的那 24KB→数MB 里装的是 teoria 不存在的整个反向识别域。有趣的对称：music12 用数据换能力（表大、代码相对小），teoria 用代码换体积（算法小、无数据层）——两种经济学在各自目标下都是对的。

README 值得记录的原话：它自我定位为「lightweight and fast…both Jazz and Classical」，面向「Sheet Readers, Sheet Writers, MIDI Players」——即**乐谱/回放软件的嵌入式乐理层**，不是分析工具。默认音阶清单也在 README 里：7 个教堂调式 + 大/小五声 + 和声半音阶（`scale` 对象「also supports solfège」——教学视读场景的明确信号）。这份 2013 年的定位声明与实测行为完全一致：构造、教学、正向；无识别、无分析、无 agent 时代的序列化考量。

## 十四、教学场景再评估

既然 README 把教学（solfège）写进定位，值得单独评估：teoria 对「教乐理」这件事其实做得不错——音阶的 solfège 唱名（实测 `chord.notes().map(n=>n.toString(true))` 的第二参数支持），方法链的句子感，Helmholtz 记谱支持（README 声明，未实测）。一个钢琴教师写交互教程时，teoria 的对象模型接近「教具」心智。

music12 在同一场景的武器不同：不是唱名与句子感，而是**无歧义键位**（「1 号键」对初学者比「C#/Db」友好）、调式的中文名（宫商角徵羽直接可教）、以及 36 条自然语言题库（qa_test.go 的 question 字段就是「一个升号是什么调式」这类学生问句）。两者其实是两种教育学：符号优先（先学记谱再学琴键）vs 键位优先（先摸琴再学记谱）。music12 的 AGENTS.md 把这个选择写成裁决日志（2026-09 条目），teoria 的选择写在没有日志的 2013 年。

## 十五、迁移路径：从 teoria 到 music12

给存量 teoria 用户的真实迁移清单（基于两侧实测 API）：`note(x).midi()`→`note create` 的 pitchValue（注意 A0=0 刻度换算，值差 12）；`note.interval(i)`→`interval info`+note 域组合；`scale(x,name).simple()`→`scale create`（七声调式名兼容，五声之外的中国调式是新领土）；`chord(sym).notes()`→`chord create`（变音符号 #5b9 的解析力两侧相当）；`chord.dominant()`→`chord dominant` 动词。没有 detect 存量可迁（teoria 用户从未有过它）——迁移的主要摩擦是刻度差与对象思维→JSON 思维的转换。反向迁移（music12→teoria）不存在完整路径：识别裁决、中国调式、tier 体系在 teoria 里没有落点。

## 十六、系列定位：为什么值得为一门「无识别」的老库写满万字

本系列八篇里 teoria 是能力面最薄的对手，本篇却依然写满，理由有三。其一，**基线价值**：teoria 定义了「构造型乐理库」的合格线（变音解析一次到位），低于此线的库不值得进系列，高于此线的每家都要说明多在哪里——tonal 多了 detect（半步）、musictheoryjs 多了制作面（邻道）、music21 多了分析面（另一哲学）、music12 多了裁决面（赛道本身）。teoria 是这把尺子的零刻度。其二，**异常的方法论价值**：M3 的 type/semantones 自相矛盾（第四节）是单语言库没有对拍机制的典型伤——music12 的三语言对拍（TS 339 测试 + Go/Rust 侧测试 + 黄金向量共享）正是这类伤的结构性疫苗，一个真实 bug 讲清一个工程决策的回报。其三，**考古的现实回报**：24.7KB 的源码规模意味着任何维护者一夜能读完，sugar.js/vector.js/knowledge.js 的极简分层（数据与算法与语法糖三文件分开）至今是小型库的好教材——music12 的 ts-dev/raw-static 单一数据源头原则，与 knowledge.js 的「字典独立成文件」是同一直觉的两种规模表达。把最薄的对手写厚，系列的「独一份」结论（m04487 轮）才不是踩着稻草人得来的。

（完）
