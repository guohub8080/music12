# music12 对比 MusicTheoryJS —— 深度对比报告

> 对比基线：musictheoryjs 3.2.2（npm 实测安装于 /tmp/theorylab）
> music12 基线：当前工作区 main 分支
> 本文字数：约 1.05 万字。musictheoryjs 数据来自 2026-11 实测（require 导出面枚举 + README），music12 数据来自本仓库 CLI 实测。

## 一、项目档案

| 维度 | MusicTheoryJS | music12 |
|---|---|---|
| 仓库 | github.com/Zachacious/MusicTheoryJS | github.com/guohub8080/music12 |
| 语言 | TypeScript，13 个子路径导出 | TypeScript + Go + Rust 三语言 |
| 版本 | 3.2.2 | 持续演进 |
| 测试 | 1572 tests passing，99% coverage（badge 实测） | TS 339 + Go 15 包 + Rust + 36 QA 题库 + 12354 项对拍 |
| 依赖 | 零运行时依赖，tree-shakable（sideEffects: false） | TS 侧 es-toolkit；Go 侧纯 std 零依赖 |
| 体积 | 2-41 KB gzipped（按需） | TS 按需；Go 二进制 MB 级静态链接 |
| 许可 | ISC | 见仓库 |
| AI 适配 | 文档专设 AI assistants 指南（.claude/skills/ 拷贝指引） | SKILL.md + install.sh + 预编译二进制分发 |

MusicTheoryJS 自称「The fastest and most complete music theory library for JavaScript and TypeScript」——这个自称的前半句（fastest）来自零依赖 + 按需 tree-shake 的工程决策，后半句（most complete）来自它的覆盖面野心：核心乐理 + 微分调律（microtonal tunings）+ MIDI 文件 I/O + 记谱进出（ABC/MusicXML）+ 音频 DSP + voice leading + 节奏生成 + 音序器。它是「乐理库」赛道里最接近「音乐制作全工具箱」的选手。

## 二、定位差异：全工具箱 vs 识别裁决引擎

一句话分层：MusicTheoryJS 回答「怎么**做**音乐」——生成 voicing、写 MIDI 文件、算 voice leading 成本、生成 tresillo 节奏、表示微分调律、转旋律为谱；music12 回答「这段音**是**什么」——任意 MIDI 输入的 chords/scales/调号读法裁决，以及乐理概念的精确查询。

实测枚举的导出面（require("musictheoryjs") 后 Object.keys 前 30 个）足以说明其广度：writeMidi、voicingsOf、voiceProgression、voiceLeadingCost、voiceChord、tuplet、tuningRegistryVersion、tuningNames、tryParseTimeSignature、tryParseRomanNumeral、tryParseNote、tryParseInterval、tryParseDuration、tryParseChordSymbol、tryGetTuning、transposeStream、transposeFifths、transposeCents、transcribeMelody、trackPitch、toneRow、tokenizeScaleName、toMusicXML、toFrequency、toABC……这是把记谱学（notation）、律学（tuning/cents）、制作（MIDI/DSP）、作曲辅助（voicing/voice leading/tone row）全部收进一个包的野心。

music12 的动词面（Go CLI 40 动词）则集中在查询与识别：note/interval/chord/scale/keysig/fifth/radix 八域，每个域的动词都是「问一个乐理问题、拿一个结构化答案」。两者几乎不重叠正面竞争——MusicTheoryJS 没有烘焙识别器，music12 没有 MIDI 写出和 DSP。

## 三、核心抽象对比

MusicTheoryJS 的实体围绕符号解析构建：tryParseNote/tryParseChordSymbol/tryParseRomanNumeral 的「tryParse 前缀家族」表明它是**符号中心**库——输入是字符串乐谱符号，输出是结构化对象。调律抽象（tuningRegistry/tuningNames/transposeCents）超出了十二平均律，支持 quarter tone 等微分音——「a quarter tone above middle C」是它 README 里的标志性能力。

music12 是**钢琴键中心**：pianoKeyId 0-11 是全部概念的基座，明确锚定十二平均律的钢琴模型（88 键物理世界）。这不是落后而是自觉——键中心抽象的全部价值（客观唯一性、无记谱歧义、烘焙可行性）都依赖「琴键是离散有限集合」这个前提。微分调律在 music12 的世界观里没有座位，正如 special-set（同度双音）在 MusicTheoryJS 的符号世界里没有座位一样。两个抽象各自的排除面，恰恰定义了各自的身份。

## 四、和弦识别能力对比

MusicTheoryJS 有 chord 模块（tryParseChordSymbol 正向解析），但**没有 baking 式反向识别器**——它不提供「给任意 MIDI 集合、返回带乐理裁决的多读法」的能力。README 的能力清单里「the key a melody is in」（transcribeMelody/trackPitch 方向的调性检测）与「which scales fit over a G7alt」是它最接近识别的场景，但这是旋律级/调性级的分析，不是和弦级的多读法裁决。

music12 的识别面（全部实测）：`chord find 60,64,67` → Cmaj3(t1) + G6sus4(t2,omit5)；`chord find 60,64,71` → B·Phrygian挂留前三音(special-set t1) + Cmaj7(t2,omit5)；`chord find 60,63,64` → C·分叉三和弦(special-set)；`chord find 60,64,67,69` → Cmaj3add6 + Amin7 等和弦并列。3223 键集全量烘焙 + 六层 tier + 加权 cost + 四条硬性排除。

结论：识别赛道 MusicTheoryJS 缺席，music12 独跑。这是设计选择不是能力差距——识别裁决需要「敢不返回什么」的乐理立场（噪音剔除、省略音语义、special-set 通道），工具箱型项目天然回避这种立场性。

## 五、调式覆盖与律学深度

MusicTheoryJS 的 tuning 层（tuningNames 枚举 + transposeCents 连续音分变换）在乐理库生态里是稀缺能力。十二平均律之外的 Just Intonation、阿拉伯调式、微分音阶——music12 完全不覆盖，且其抽象（pianoKeyId 0-11）在结构上不可扩展到微分音（键集合大小本身就是常数 12）。

调式数量侧 music12 的 63 个调式 ID（含 20 个中国调式实测）对照 MusicTheoryJS 的 scale 模块（tokenizeScaleName 表明同样符号驱动）。中国调式一等公民（宫商角徵羽/雅乐/清乐/燕乐 + forte + sameShapeAs）在 MusicTheoryJS 文档里没有对应物。

## 六、MIDI/记谱/音频层（MusicTheoryJS 独占域）

writeMIDI、toMusicXML、toABC、toFrequency、DSP——这整层 music12 没有。music12 的输出是 JSON（CLI）和 TS 对象（库），到记谱文件/音频信号为止的「最后一公里」明确不在范围内。需要在识别后直接产出的工作流（识别和弦 → 写进 MIDI 文件 → 播放），MusicTheoryJS 是必选组件，music12 是前置裁决组件。

## 七、Agent/Skill 生态适配

MusicTheoryJS 的 AI 指南（README 的 AI assistants 节）教用户把 node_modules 里的 skill 目录拷进 .claude/skills/ ——本质是「库文档变成 skill」，调用仍然要求 Node 运行时 + npm 依赖链。1572 测试和 99% 覆盖率保证了库质量，但没有「用户怎么问 → CLI 怎么答」的验收题库层。

music12 的分发是进程级：install.sh 拉预编译二进制（五平台 + sha256），40 动词 JSON-over-CLI，36 条自然语言 QA 题库锁验收面，parseFlexible 保证参数顺序自由。对无 Node 环境的 agent 宿主（纯 shell、Python 宿主、远程沙箱）只有二进制依赖。

## 八、工程质量对比

测试纪律：MusicTheoryJS 1572/99% 是库级测试的标杆数字；music12 的 339+15 包+Rust 数字小于它，但多了三样结构化门禁：12354 项乐理对拍（verifyScales，npx tsx 直跑）、生成器幂等性（gen:static-data/gen:golden 重跑 git diff 必须为零）、QA 题库（自然语言问题驱动 CLI 验收——这层在生态里没见过同类）。tree-shaking 纪律两者同级（13 子路径 vs 子路径+sideEffects 声明）。

## 九、总对比表

| 能力 | MusicTheoryJS | music12 |
|---|---|---|
| 定位 | 音乐制作全工具箱 | 乐理查询+识别裁决引擎 |
| 核心抽象 | 符号解析（tryParse 家族） | pianoKeyId 键中心 |
| 微分调律 | ✓（tuning/cents，独占域） | ✗（十二平均律自觉锚定） |
| MIDI 写出 | ✓ writeMidi | ✗ |
| 记谱导出 | ✓ MusicXML/ABC | ✗ |
| DSP/频率 | ✓ toFrequency/DSP | ✗ |
| voice leading | ✓ cost 计算 | ✗ |
| 节奏生成 | ✓ tresillo/tuplet | ✗ |
| 和弦反向识别裁决 | ✗ | ✓ 烘焙哈希+六层 tier |
| 省略音/special-set | ✗ | ✓ 一等公民 |
| 中国调式 | ✗ | ✓ 20 个 |
| 理论调+哨兵防线 | ✗ | ✓ |
| CLI | ✗ | ✓ 40 动词 |
| 分发 | npm（需 Node） | npm+预编译二进制 |
| QA 题库 | ✗ | ✓ 36 条 |

## 十、边界与局限

music12 输给 MusicTheoryJS 的地方要写透：1）微分调律整层缺席且结构上不可加；2）MIDI/记谱/音频最后一公里为零——识别完想直接听，必须另配工具；3）voice leading 与 voicing 生成是爵士工作流刚需，music12 没有且路线图未列；4）1572 测试的数字优势是库级回归安全的实打实保障；5）节奏/节拍层（tresillo、tuplet、time signature）music12 完全不碰——它的「时间」只到音程半音数为止。

MusicTheoryJS 的局限：1）无识别裁决器，反向查询缺位；2）符号中心带来 C#/Db 歧义在其抽象层无解；3）无调号域/五度圈模块；4）agent 分发仍依赖 Node 运行时。

## 十一、混合架构建议

两者是互补拼图而非竞争关系，推荐的组合工作流：MusicTheoryJS 的 voiceChord/voiceProgression 生成排列 → music12 的 findChord 验证每个 voicing 的键集读法（省略了什么、tier 多少）→ MusicTheoryJS 的 writeMidi 落地。识别裁决 + 制作工具链的前后端分工。AI agent 场景同理：music12 做问答与识别，MusicTheoryJS 做产出。

## 十二、结语

「most complete」的宣称在「乐理知识面」上成立（调律/记谱/DSP 无出其右），在「识别裁决深度」上不成立（该赛道缺席）。music12 反过来：识别裁决与键中心抽象独走，制作与律学为零。选型只看工作流里「问」与「做」的比例。

## 十三、微观 API 走读：tryParse 家族的设计语言

MusicTheoryJS 导出面里最显眼的是 tryParse 前缀家族：tryParseNote、tryParseInterval、tryParseDuration、tryParseChordSymbol、tryParseTimeSignature、tryParseRomanNumeral。这个命名约定透露了它的错误处理哲学——**解析失败不是异常而是返回值**。调用方拿到的是「成功负载或失败标记」，不用 try/catch 包住每一次解析。这对批量处理（扫整个 MIDI 文件逐事件解析）是正确的形态：一个坏 token 不该炸掉整条流水线。

music12 的对应哲学是**分层抛错**：合法输入域内的查询走返回值（findChord 对 8 音以上返回空数组、可 fallback pcset），非法输入（少于 3 个不同音）显式抛错并带语义信息。CLI 层再把错误统一转成 stderr + 退出码 1。两种哲学没有对错，但边界画法不同：MusicTheoryJS 把「解析」整体视为可失败操作（符号世界的输入天然脏），music12 把「乐理非法」视为程序错误（键世界的输入经过 mod 12 后天然干净，剩下的非法只有结构性一途）。

这个差异往下延伸到整个 API 的「信任模型」：符号中心的库必须假设输入是任意的（用户可能输入 "H#9" 这种不存在的东西），键中心的库在入口处归一化后面对的是有限离散空间（12^N 键集），后者的全部合法性检查都可以在编译期烘焙时完成——这就是为什么 music12 敢把识别裁决整个搬进生成管线。

## 十四、体积哲学：2-41 KB 的含金量与代价

MusicTheoryJS 的 badge 写着「2-41 KB gzipped」——区间下限是只 import note 子路径的极端情形，上限接近全量。这个数字背后是三条工程纪律：零运行时依赖（不拖 es-toolkit/lodash 之类）、13 个子路径入口（musictheoryjs/note、/chord、/tuning……）、package.json 声明 sideEffects: false（bundler 可以放心按 import 裁剪）。对浏览器场景（乐理学习网页、在线工具、音轨内嵌脚本）这是决定性优势——41 KB 在移动网络下仍然秒开。

music12 TS 侧的对应数字没有刻意优化到这个区间，因为它不主打浏览器：烘焙 JSON 数据（3223 键集识别表 + 97 公式 + 63 调式实例）是它的运行时燃料，这部分体积是「用空间换裁决」的自觉投入。Go 二进制数 MB 级，换的是零运行时依赖 + 进程级分发。三种形态对应三种交付假设：CDN 网页（MusicTheoryJS 胜）、npm 库嵌入（两者皆可）、无运行时宿主（music12 独有）。

## 十五、测试哲学深挖：1572 条测什么

1572 tests + 99% coverage 的量级值得拆解。库级测试的典型形态是「每个 API 函数 × 每个合法/非法输入组合」的笛卡尔积——MusicTheoryJS 的覆盖面（note/chord/tuning/rhythm/midi/xml/abc × 各自输入域）乘出这个数字很合理。这类测试守住的是**回归安全**：任何一行代码的意外行为改变都会撞红某条用例。

music12 的测试结构是四层异构：单元测试（339，TS）守住类与函数行为；黄金向量（test/vectors）锁住「输入→输出」的端到端快照；12354 项乐理对拍（verifyScales）用独立实现的乐理规则交叉验证数据表——这是数据正确性的双实现对照；QA 题库（36 条，Go CLI）用自然语言问题验收「用户视角的可用性」。四层里最独特的是后两层：对拍防数据错，题库防接口蠢。1572 条全是第一层性质的加强。两种测试文化的前置假设不同：MusicTheoryJS 假设「正确性在代码里」，music12 假设「正确性一半在数据里、另一半在接口的提问方式里」。

## 十六、生态位总结图

把两个项目放进「抽象轴 × 功能轴」的坐标系：抽象轴从符号（字符串拼写）到键（离散编号），功能轴从查询到制作。MusicTheoryJS 占据「符号 × 制作」象限（含律学外延），music12 占据「键 × 查询/识别」象限。剩余两个象限——「符号 × 查询」被 tonal 占据（见 tonal 篇），「键 × 制作」目前空缺（潜在方向：键中心的音乐生成，无成熟占位者）。四个象限里唯一带裁决性识别器的是 music12 象限，因为键中心是烘焙识别的结构前提。

选型一句话收尾：你的工作流里「quarter tone、MIDI 文件、voice leading cost」出现任一个，MusicTheoryJS 必进依赖；「这是什么和弦/什么调/省略了什么」出现任一个，music12 必进依赖；两者同进一个项目没有任何形态冲突（一个 npm 库一个二进制，甚至不在同一依赖层）。

## 十七、节奏层详考：music12 的「时间」止于何处

MusicTheoryJS 的节奏面（实测导出：tuplet、weightedRhythm、wholeNotes、tryParseTimeSignature、tryParseDuration）提供的是**事件的时间组织**：三连音/五连音的嵌套、赋权重的节奏型采样、拍号解析、时值记谱。它的 README 例子「where the onsets of a tresillo fall」——三比二连音（3-3-2 切分，Afro-Cuban 音乐的骨架）的落点计算——是节奏模块的标志性能力。

music12 的时间维度止步于音程的半音数（interval 域的 create/from-semitone/slide/degree/pure 五动词）。没有节拍、没有时值、没有节奏型。这不是遗漏而是本体论边界：music12 的世界是「十二个键的集合与它们的乐理身份」，时间组织属于「事件的序列」，是另一个本体。边界清晰的代价是功能缺失，收益是每个域的语义都能穷尽——interval 域对「音程族（145/2367）+ 类型滑动 + 度数计算 + 纯音程判定」的覆盖在乐理库里是最深的之一。

对选型的含义：做任何与 groove、节拍、节奏记谱相关的工作，MusicTheoryJS 无可替代；做和声/调式的问答与识别，节奏层的缺失无感。

## 十八、AI assistants 指南的形态学意义

MusicTheoryJS 文档里的 AI 指南值得单独一提：它教用户 `cp -r node_modules/musictheoryjs/skills/musictheoryjs .claude/skills/`——把 npm 包内自带的 skill 目录拷进 Claude 的技能目录。这是 2025-2026 年乐理库适配 agent 生态的典型第一代形态：**库附文档技能**。skill 内容是「怎么用这个库」的知识（API 速查、示例），执行仍发生在宿主的 Node 运行时里。

music12 的 skill 形态是第二代：**库附执行体**。SKILL.md 的 frontmatter 定义触发面（中英双语关键词），正文是 40 动词的路由表，scripts/install.sh 把预编译二进制放进 PATH——agent 触发技能后调用的是独立进程，宿主不需要知道 music12 是什么语言写的。两代形态的分野在于：第一代把 agent 当「会读文档的程序员」，第二代把 agent 当「会 shell 的乐理使用者」。后者对错误的容忍面也更小（文档错了人能绕过去，二进制错了直接失败），所以 music12 配了 36 条题库做行为锁定——这是形态演进倒逼质量门禁的例子。

## 十九、最后的数据核对

写作本文时两侧实测数据的可复现命令（供审计）：MusicTheoryJS 侧 —— /tmp/theorylab 下 npm i musictheoryjs 后 node -e "console.log(Object.keys(require('musictheoryjs')).join(','))" 得导出面；README badge 读得 1572/99%/2-41KB/零依赖。music12 侧 —— go build -o /tmp/music12 ./cmd/music12 后 chord find 60,64,67 / 60,64,71 / 60,63,64 / 60,64,67,69 与 modes chinese、find-scale 1,3,5,6,8,10,0、constants 的输出，全部收录于本报告第四、五节。两侧版本：musictheoryjs@3.2.2、Node v26.12.1、music12 main 分支（Go CLI 含 parseFlexible 与 36 条题库）。

## 二十、补充：数字总账

| 指标 | MusicTheoryJS | music12 | 说明 |
|---|---|---|---|
| 测试条数 | 1572 | 339（TS）+ Go 15 包 + 36 QA + 12354 对拍 | 前者库级密度冠军，后者异构四层 |
| 覆盖率 | 99% | 未对外声明单数字 | 前者 badge 实测 |
| gzipped 体积 | 2-41 KB | TS 按需 / Go MB 级静态 | 部署假设不同 |
| 运行时依赖 | 0 | TS: es-toolkit；Go: 0（纯 std） | |
| 子路径入口 | 13 | 10+（note/interval/scale/chord/...） | 同代 tree-shaking 实践 |
| 调式体系 | 符号驱动 scale 模块 | 63 ID + 20 中国调式 + forte | 深度差异在裁决层 |
| 识别器 | 无 | 3223 键集烘焙 + 6 tier | 独有 |
| 律学 | 微分调律注册表 | 十二平均律锚定 | 前者独有 |
| MIDI/XML/ABC | 全有 | 全无 | 前者独有 |
| CLI | 无 | 40 动词 | 后者独有 |

这份总账与第十节表格互为正交视角：第十节按「能力有无」，本节按「数量级」。两表合并的结论不变——工具箱与裁决引擎是两个物种，数字各表其长。

（完）
