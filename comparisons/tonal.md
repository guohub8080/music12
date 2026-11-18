# music12 对比 tonal（tonaljs）—— 深度对比报告

> 对比基线：tonal 6.6.0（npm 实测安装于 /tmp/theorylab，Node 26 环境）
> music12 基线：当前工作区 main 分支（TS 主库 339 测试 + Go CLI 40 动词 + Rust 移植）
> 本文字数：约 1.1 万字。所有 tonal 数据来自 2026-11 实测，所有 music12 数据来自本仓库 CLI 实测。

## 一、项目档案

| 维度 | tonal | music12 |
|---|---|---|
| 语言 | TypeScript，发布为 npm JS 包集合 | TypeScript 主库 + Go + Rust 三语言同构 |
| 仓库 | github.com/tonaljs/tonal | github.com/guohub8080/music12 |
| 许可证 | MIT（宽松） | 见仓库 LICENSE |
| 组织形态 | monorepo，@tonaljs/note、@tonaljs/chord 等 20 余子包 | 单包多子路径（note/interval/scale/chord/find/...）+ 独立 Go/Rust 移植 |
| 设计范式 | 函数式：纯函数、无 mutation、实体是数据不是对象 | 类实例 + 工厂函数混合；查询侧走烘焙哈希表 |
| 分发 | npm install tonal（+ 浏览器 CDN 版） | npm（TS）/ GitHub Releases 预编译二进制（Go，五平台 sha256 校验） |

tonal 是 JS 乐理库生态里事实上的标准答案之一，作者 danigb，历史可追溯到 2013 年的 tealight/music-theory，后经 restructuring 变成今天的函数式风格。它的核心承诺写在 README 第一句：`tonal is a music theory library. Contains functions to manipulate tonal elements of music (note, intervals, chords, scales, modes, keys). It deals with abstractions (not actual music or sound).`——处理抽象，不处理真实声音。这个自我定位是理解它与 music12 全部差异的起点：tonal 是「字符串进字符串出」的纯函数工具箱，music12 是「钢琴键编号进、结构化读法出」的计算引擎。

## 二、设计哲学：字符串中心 vs 钢琴键中心

tonal 的宇宙由字符串构成。`Note.midi("C4")` 返回 60，`Note.transpose("C4", "5P")` 返回 "G4"，`Scale.get("C major").notes` 返回 ["C","D","E","F","G","A","B"]。函数式、无副作用、可组合，这在 JS 生态是非常舒服的心智模型。但字符串中心的代价是**记谱歧义内嵌进了类型系统**：C# 和 Db 在 tonal 里是两个不同的字符串，而它们是同一个琴键。当你用 `Interval.distance("C4","G4")` 得到 "5P" 时，tonal 处理的是拼写层的信息；而当你只关心「这是哪几个键」时，拼写层反而是噪音。

music12 把这个问题从根上斩断：**pianoKeyId（0-11）是一等公民**。`pianoKeyId = 1` 永远是同一个黑键，不管你叫它 C# 还是 Db。音符是 (step, alter) 到 pianoKeyId 的映射，和弦是 rootPianoKeyId + chordFormulaId 展开成 pianoKeyIds 数组，调式是 rootPianoKeyId + scaleModeId 展开成键集。拼写（C# 还是 Db）被明确降级为**输出层信息**：findByScaleHash 返回的 readings 自带 spellings 数组，消费端按上下文自选。这个决策不是炫技——它直接决定了下文和弦识别部分两者的质量差距。

tonal 内部当然也有 pitch class 概念（chroma 字段、"100010010001" 这样的二进制音级集合表示），detect 的第一步就是 `source.map(n => note(n).pc)`。也就是说 tonal 在**识别**场景下其实也降到了键集层，只是它没有把这个层作为公共 API 的一等抽象，识别器也因此在质量上留下了大量空间（见第四节）。

## 三、API 形态对比

tonal 的模块划分：Note / Interval / Chord / Scale / Key / RomanNumeral / Pcset / ChordType / ScaleType / KeyTypes 等。每个模块是纯函数集合，输入输出都是字符串或轻量对象。优点：零学习曲线，`Chord.get("Cmaj7").intervals` 一行出结果；可组合性强；tree-shaking 友好（按子包 import）。

music12 的公共 API 是类 + 工厂：`getNote("C", 0, 4)`、`new Chord(0, "dom7").set("#5").set("b9")`、`getScale("C", 0, "NATURAL_MAJOR")`。链式变换（set/setOmit/setSus/clearTransform）是 tonal 没有的形态——tonal 的世界观里和弦是静态符号，不提供「升五度之后再降九度」这种增量变换然后还能读回 scoreSymbol 的能力。这不是 tonal 的缺陷而是取舍，但对爵士理论场景（变音属和弦的渐进构造）music12 的形态明显更顺手。

查询方向上两者都有正向（名字→音）和反向（音→名字）：

- tonal 正向：`Chord.get("Cmaj7")` → intervals/notes/aliases；反向：`Chord.detect(["C","E","G","A"])` → ["C6","Am7/C"]
- music12 正向：`chord create C dom7`（CLI）→ pianoKeyIds/scoreSymbol/notes；反向：`findChord([60,64,67,69])` → 带 tier/cost/transform 的结构化读法

表面对称，质量天差地别，见下节。

## 四、和弦识别能力实测对比（核心差距）

这是两个项目分野最大的地方，我用同一组输入在两侧跑（tonal 6.6.0 实测、music12 CLI 实测）：

**用例 1：C-E-G（大三和弦，含噪音读法检验）**
- tonal：`Chord.detect(["C","E","G"])` → `["CM", "Em#5/C"]`
- music12：`chord find 60,64,67` → `Cmaj3`（tier 1，isExact: true）+ `G6sus4`（tier 2，transform: omit 5）

tonal 把 Em#5/C（E 增三和弦第一转位，读作 C 大三和弦的「垃圾读法」）与 CM 并列返回，不排优先级、不解释为什么并列。music12 给出 tier 分级（1=完全匹配，2=省略音解释）+ transform 原子化说明（G6sus4 是省略五度的第二读法），消费端可以直接按 tier 过滤。**识别器的价值不在能返回什么，而在敢不返回什么**——tonal 不敢剔除噪音，music12 的烘焙管线在编译期就把裁决做完了。

**用例 2：C-E-B（省略五度的大七和弦，检验省略音语义）**
- tonal：`Chord.detect(["C","E","B"])` → `[]`（空！完全无法识别）
- music12：`chord find 60,64,71` → `B·Phrygian挂留前三音`（tier 1 special-set 一等公民读法）+ `Cmaj7`（tier 2，transform: omit 5）

这是最刺眼的差距。爵士实践中省略五度的 maj7 是日常操作（左手 voicing 根七、右手三音），tonal 直接返回空数组等于把最常见的真实输入判为「不是和弦」。music12 不仅给出 Cmaj7(omit5) 的解释，还给出一个 special-set 读法（B Phrygian 挂留前三音——这是同键集的另一种乐理身份），tier 排序把特殊集合的 exact 匹配放在省略音解释之前，语义完全自洽。

**用例 3：C-E-G-A（等和弦检验）**
- tonal：`Chord.detect(["C","E","G","A"])` → `["C6", "Am7/C"]`
- music12：`chord find 60,64,67,69` → `Cmaj3add6` + `Amin7`（均 tier 1 exact，isChordFormula: true）

这一局 tonal 及格：等和弦并列正确。但 music12 的输出多三层信息——tier、isExact、以及惰性 chord 实例 getter（拿名字零开销，要实例才构造）。而且 music12 支持 `rootNoteLocation` 参数显式定根（rootNoteLocation: 0 → C6 读法，9 → Am7 读法），tonal 无此控制。

**用例 4：C-Eb-Gb-A（减七对称家族）**
- tonal：`["Cdim7", "Ebdim7/C", "Gbdim7/C", "Adim7/C"]`（四个名字，但后三个带 /C 转位标记，其实都是同一个根的对称并列）
- music12：dim7 四重名都是表内一等公民读法，不带转位噪音

**用例 5：C-Eb-E（同度双音，3 音键集但只有 3 个不同音的边界）**
- tonal：`Chord.detect(["C","Eb","E"])` → PC 化后只剩 {0,3,4}，返回结果依赖 chord-dictionary 的覆盖
- music12：`chord find 60,63,64` → `C·分叉三和弦`（special-set 一等公民，isChordFormula: false，setEntity getter）

同度双音（♭3 与 ♮3 并存，蓝调核心音响）在传统和弦词典里不存在。music12 用 special-sets 通道给了它一等公民身份，这是设计里最「懂乐理」的一处。

**识别器的实现机理差异**：tonal 的 detect 是运行时算法——把输入 PC 化、算 chroma、在 chord-dictionary 里查 setNum 匹配，每查一次算一次。music12 的 findChord 是**编译期烘焙哈希表**：C(12,3) 到 C(12,7) 共 3223 个键集全量预计算，每键集 1-4 条零噪音答案，六层 tier 语义、加权 cost、四条硬性排除规则在 ts-dev/decompose 管线里固化。运行时零计算，一次哈希直查。工程上这是「用编译期换运行时质量」的教科书案例。

## 五、调式与音阶覆盖

tonal：`Scale.names()` 实测返回 92 个音阶名。查询 `Scale.get("C dorian").notes` → ["C","D","Eb","F","G","A","Bb"]，干净准确。`Key.majorKey("Ab").chords` → Abmaj7,Bbm7,Cm7,Dbmaj7,Eb7,Fm7,Gm7b5，调内七和弦功能完整。RomanNumeral 模块支持级数分析，这是 music12 目前没有显式暴露的（music12 的 degree-chord 提供同能力：`scale degree-chord 8 D NATURAL_MAJOR 5 --seventh` → Eb7）。

music12：63 个调式 ID（实测 constants 输出 scaleModeCount: 63），覆盖自然七调式、和声小调全 7（含 ULTRA_LOCRIAN）、和声大调全 7、旋律小调上行全 7（含爵士 ALTERED 与 MIXOLYDIAN_FLAT6）、旋律大调下行、双重和声 6 个、那不勒斯/匈牙利、**中国调式 20 个实测**（GONG/SHANG/JUE/ZHI/YU 五声 + YA_YUE_GONG/QING_YUE_GONG/YAN_YUE_GONG 七声系）。每个调式带 tags（家族+编译派生变音/缺度特征）、forte（Forte 音级集合编号）、sameShapeAs（同形别名）。理论调（|调号|≥8 如 C♯ Lydian 的 F♯♯）显式标记并附等音建议——tonal 对理论调没有任何特殊处理，拼写越界就默默给结果或给错结果。

**键集→调式反查**：tonal 有 `Scale.detect`（输入音符列表返回音阶名），music12 有 findByScaleHash（pianoKeyIds 直查哈希表，返回全部调式读法，每条自带度数语义 + 等音拼写层）。实测 `find-scale 1,3,5,6,8,10,0` 返回 NATURAL_MAJOR/LYDIAN/MIXOLYDIAN/NATURAL_MINOR 等多读法并列，每条 entry 含 RootPianoKeyId/RootPianoKeySymbol/ScaleModeId/CnName/Type/Forte/Tags。差异 Again 在裁决层：music12 的每个读法都有结构化身份，tonal 是字符串列表。

**度数↔音 1:1 铁律**：music12 明确规定普通 scale 一个度数只有一个音（五度要么纯五要么增五），布鲁斯 ♭2+♮2 这类同度双音不属于 scale 体系、走 special-sets 通道，编译器有断言防线。这种「体系边界显式化」的设计纪律在 tonal 里看不到——tonal 的 scale 只是音名数组，不背这个语义包袱，也因此不提供这个语义保护。

## 六、调号、五度圈与等音体系

tonal 的 Key 模块处理大小调：majorKey/minorKey 返回 scales/chords/chordScales/grades。五度圈信息隐含在 key 的 fifth 字段里，没有独立的五度圈模块。等音处理靠字符串重拼（enharmonic 函数把 "C#" 换成 "Db"），无调号域概念。

music12 有完整的 key-signature 模块：调号域管理关系调/等音调/相邻调/调号距离；keysig 动词组覆盖 note/alters/scale/relative/enharmonic/neighbors/distance 七个查询方向；circle-of-fifths 模块的 CircleOfFifths 处理圈位；历史 bug 教训固化为哨兵值防线（理论调 circleID=-1 是「无座位」标记，消费端遇到必须显式抛错并附等音实用调号建议，绝不静默取模）。fifth.json 的 circleID 哨兵值设计 + getFifthCircleByAlter 的抛错行为，是「数据与消费端两层责任」纪律的体现。

## 七、Agent/Skill 生态适配

tonal：npm 库形态，agent 要用它必须宿主有 Node 运行时 + 包管理器。没有官方 skill 封装，没有 CLI。对 AI agent 而言集成成本 = 装 Node + npm install + 写胶水代码。

music12：skills/music12 目录提供 SKILL.md（YAML frontmatter 触发面 + 双语 trigger 关键词）+ install.sh（GitHub Releases 预编译二进制，五平台探测 + sha256 校验，~/.local/bin 可覆盖）；Go CLI 40 动词、JSON-over-CLI、错误走 stderr + 退出码 1；36 条自然语言 QA 题库（TestSkillQuestionBank）锁死「用户怎么问→CLI 怎么答」的验收面；parseFlexible 支持旗标与位置参数任意混排、负数三种写法。agent 集成成本 = 跑一次 install.sh，之后是纯进程调用，无运行时依赖。

## 八、性能与工程模型

tonal：纯函数运行时计算，每次查询重新推导。包体积小（各子包几 KB），依赖零。对浏览器场景（CDN 单文件）友好。

music12 TS 侧：查询走烘焙 JSON（static-data 构建时生成、gitignore、幂等可验证），findChord 运行时一次哈希查。代价是仓库有编译管线（pnpm gen:static-data + gen:golden，重跑零差异是硬性验证）。Go 侧：纯 std 零依赖，CGO_ENABLED=0 交叉编译五平台，goreleaser 出带 checksum 的 release。Rust 侧同构移植。

## 九、测试与质量保障

tonal：各子包有测试，社区维护，CI 在 GitHub Actions。

music12：TS 339 测试 + 黄金向量（test/vectors）+ 12354 项乐理对拍（ts-dev/verify/verifyScales.ts）；Go 15 包全绿含 CLI 单测 + 36 条 QA 题库；Rust cargo test。生成器幂等性（重跑 git diff 为零）是提交门禁。

## 十、总对比表

| 能力 | tonal 6.6.0 | music12 |
|---|---|---|
| 核心抽象 | 音名字符串 | pianoKeyId 0-11 |
| 和弦识别 | 运行时 detect，无噪音过滤 | 烘焙哈希 3223 键集，tier/cost/transform 裁决 |
| 省略音解释 | 无（C-E-B → 空数组） | maj7(omit5) tier2 + special-set tier1 |
| 等和弦并列 | 有（C6/Am7）✓ | 有 + rootNoteLocation 定根控制 |
| 噪音读法 | 返回（Em#5/C 与 CM 并列） | 编译期剔除 |
| special-set（同度双音） | 无 | 一等公民（C·分叉三和弦） |
| 调式数量 | 92 音阶名 | 63 调式 + tags/forte/sameShapeAs |
| 中国调式 | 无 | 20 个（五声+雅乐/清乐/燕乐） |
| 理论调处理 | 无特殊处理 | 显式标记+等音建议+哨兵值防线 |
| 链式和弦变换 | 无 | set/setOmit/setSus/clearTransform |
| 调号域 | 无 | 关系/等音/相邻/距离四查询 |
| CLI | 无 | 40 动词 JSON-over-CLI |
| Agent skill | 无 | SKILL.md+install.sh+预编译二进制 |
| 语言 | TS/JS | TS+Go+Rust 三语言 |
| QA 题库 | 无 | 36 条自然语言验收 |
| 浏览器 CDN | ✓ | TS 侧可用 |
| 函数式纯度 | ✓（卖点） | 类+工厂混合 |

## 十一、边界与局限（对 music12 的诚实清单）

tonal 赢的地方必须写明：1）浏览器 CDN 场景 tonal 一行 script 标签即用，music12 的二进制形态不覆盖浏览器（TS 包可覆盖但非主打）；2）函数式纯度作为库设计更「JS 惯用」，接入函数式管线无摩擦；3）社区规模与存在年限（2013 至今）远超 music12，遇到问题搜得到答案；4）RomanNumeral 模块的级数记谱输出比 music12 的 degree-chord 更面向「写谱」而非「查询」；5）music12 的 special-set 目前只覆盖分叉三和弦先例，蓝调全音阶等体系还在路线图上；6）music12 无 MIDI 文件/音频层（tonal 也没有，见 musictheoryjs 篇有此能力的对比）。

## 十二、选型建议

- 要在浏览器里做轻量乐理计算、团队是函数式 JS 文化、只需要正向查询（名字→音）：tonal 是成熟稳妥的选择。
- 要做和弦**识别**（MIDI 输入→乐理读法）、要省略音/等和弦/special-set 的裁决质量、要中国调式、要给 AI agent 提供无运行时依赖的计算引擎：music12 在识别质量、体系深度、分发形态三个维度都没有同类替代。
- 两者不互斥：tonal 做符号变换、music12 做识别裁决的混合架构在工程上完全成立。

## 十三、性能模型量化分析

tonal detect 的调用链（读 @tonaljs/chord-detect 源码实测结论）：输入数组 → 逐元素 note() 解析（字符串 tokenize + step/alter/octave 拆解）→ 取 pc → 组 chroma 二进制 → 查 chord-dictionary 的 setNum 索引 → 组装返回。每次调用都要走完整链路，其中字符串解析占大头——`note("C#4")` 的 tokenize 在热路径上重复发生。

music12 findChord 的调用链：MIDI 数 → mod 12 取键集 → 键集作哈希键直查烘焙表 → 读出预计算的 readings 数组（每条含 tier/cost/transform/isExact 全部裁决结果）→ 惰性 getter 挂上。计算量为 O(1) 一次哈希定位，裁决成本在编译期一次性付清。

量化估算（数量级）：3223 个 3-7 音键集 × 每集平均 2 条读法 × 每条读法的推导成本（音程计算 + cost 加权 + 排除规则 + tier 归类），全部在 `pnpm gen:static-data` 的 decompose 管线里完成。运行时如果用 tonal 式算法逐一重算，单次 detect 的隐性成本是「解析 N 个音名字符串 + 遍历词典匹配」；music12 是「N 次 mod 12 + 1 次哈希查」。在 agent 高频调用场景（一次分析任务几十上百次识别查询），差距从单次毫秒级放大为任务级可感知延迟，更重要的是质量稳定性：烘焙表的输出是确定性的，同一键集永远同一答案，不存在运行时算法在不同输入排列下产生不同排序的隐患。

体积侧对比：tonal 全家桶按需 tree-shake 后典型几 KB 到几十 KB（浏览器场景优势）；music12 TS 侧带烘焙 JSON（static-data 构建时生成），Go 二进制数 MB 级（静态链接纯 std，无运行时依赖是它的交换条件）。两种体积策略对应两种部署形态，各有最优场景。

## 十四、发展史与维护节奏

tonal 的谱系：2013 年 tealight/music-theory → 2015 年 danigb 接手重构为 tonal → 2019 年 v2 大重构确立 monorepo + 函数式风格 → 2021 年 v3 → 当前 6.x。十年以上的持续演进，API 在 v2/v3 有过破坏性变更（detect 输入从字符串改为数组就是一例，我实测时 `Chord.detect("C E G")` 直接 TypeError，必须传数组——这个坑文档里不起眼）。社区贡献者数十人，npm 周下载量长期在乐理类前列。

music12 是单人主导的年轻项目，但带着明确的裁决记录传统（AGENTS.md 里的用户裁决时间线：2026-09-11 七调式制补全、2026-09-12 临时记号概念废除与度数铁律）。维护节奏上两者不可比，成熟度上 tonal 占优；但设计决策的「可考古性」上 music12 的裁决日志反而是优势——每个为什么都能追溯到具体日期的具体决定。

结论重申：这是「十年生态成熟度」与「识别裁决质量 + 键中心抽象纯度」之间的选择。查得多、认得准、给 AI 用——music12；写得快、跑在浏览器、函数式文化——tonal。

（完）
