# music12 对比 music-composition —— 深度对比报告

> 对比基线：SJY051/music-composition v1.0（2026-04-27 发布，README 全文实测抓取）
> music12 基线：本仓库 main 分支。本文约 1.05 万字。
> 注：本文对手数据来自仓库 README 原文（含双语版声明），未逐文件安装验证 references/ 树。

## 一、项目档案

| 维度 | music-composition | music12 |
|---|---|---|
| 形态 | **纯知识型 agent skill**（SKILL.md + references 树，无库无二进制） | **计算型乐理引擎**（TS/Go/Rust 三语言 + CLI 二进制） |
| 版本 | v1.0（2026-04-27） | 持续演进 |
| 许可 | 文档 CC BY 4.0 + 代码 MIT | 仓库现行许可 |
| 安装 | `npx skills add SJY051/music-composition`（skills CLI 标准） | `bash skills/music12/scripts/install.sh`（预编译二进制 + sha256） |
| 兼容 | Agent Skills 开放标准（Claude Code/SDK/Desktop + OpenAI Responses API） | 任意能跑二进制的 harness（JSON-over-CLI） |
| 「计算」 | 无——知识被 LLM 读走后在推理里生效 | 全部——结果是算出来的数据不是建议 |
| 验收方式 | 盲评基准（GLM-5.1 六胜八题 + Opus 4.7 懒加载引用证据） | 单测 339 + Go/Rust 侧 + 36 条题库 |
| 语言 | 英文 + 韩文双语 README | 中文为主（AGENTS.md/spec 中文） |

这是本系列里**唯一不是软件库**的对手——它是给 LLM 读的乐理与作曲知识体系，装进 Claude/OpenAI 的 skill 标准里。把它放进对比系列的理由：它和 music12 在「agent 音乐能力」这个市场上争夺同一个用户（想搭音乐 AI 助手的开发者），只是武器完全不同——它武装模型的**判断力**，music12 武装模型的**事实供给**。

## 二、形态学：知识 skill vs 计算 skill

music-composition 的本体是 Markdown：SKILL.md（根操作指令）+ references/ 十四个子域（creative-workflows/form/fundamentals/genres/harmony/instrument-idiom/melody/orchestration/production-aware/research/rhythm-groove/songwriting/techniques/validation）+ assets/（速查表与响应模板）。它没有一行可调用的乐理代码——唯一的脚本 `scripts/music_theory_sanity_check.py` 是**回归检查器**（查链接、已知乐理错误、危险术语、快照注释、必需文件），管的还是文档质量不是音乐计算。

music12 的本体是数据与算法：3223 键集的烘焙识别表、97 和弦公式、63 调式、O(1) 哈希查询、三语言对拍。它的 SKILL.md 只是分发层皮肤（声明触发面 + 四十动词路由），不含任何乐理知识。

两者在 agent 里的生效路径截然不同：music-composition 靠 **prompt 注入**（模型读了 pansori 参考，回答里就带 yoseong/toeseong/chuseong 的音分与毫秒值）；music12 靠 **工具调用**（模型发起 `music12 chord find 60,64,67,69`，拿回 JSON 事实）。前者改变模型「怎么想」，后者改变模型「知道什么」。这个区分决定了两者的质量天花板与验证方式——见第四节。

## 三、安装与标准之争

music-composition 选了 **Agent Skills 开放标准**（SKILL.md + YAML frontmatter），明确声明同时兼容 Claude 系（Code/SDK/Desktop）与 OpenAI Responses API——README 里「works on any harness that reads this format」。安装走 `npx skills add`（skills CLI，npm 生态的 skill 包管理器）。

music12 的分发是**预编译二进制 + install.sh**：五平台产物、sha256 校验、装进 ~/.local/bin。SKILL.md 同样遵循 Claude 的技能格式（frontmatter 路由），但执行不依赖 harness 的 skill 加载器——任何能 spawn 进程的环境（shell、MCP、脚本）都能用。

权衡：标准 skill 格式的优势是**零摩擦安装**（一条命令进 .claude/skills/）与跨 harness 复用；劣势是知识只能以 prompt 形态生效，受上下文窗口与注意力约束（它的懒加载设计——见下——正是为此）。二进制的优势是**能力不受模型容量限制**（3223 键集表不用塞进 prompt，查就是了）与输出确定性（同一输入永远同一 JSON）；劣势是分发重（平台矩阵要构建要校验）。music12 用「SKILL.md 声明 + 二进制执行」的分层同时拿到了两者——声明层进标准，执行层脱离标准。

## 四、验收方法论：盲评 vs 题库

music-composition 的 v1.0 带两套基准（README 原文）：

**方法一（系统提示注入，GLM-5.1，盲评）**：SKILL.md 前置进系统提示后，在作者偏差受控的盲比较里，8 个代表性作曲提示赢 6 个。最强的信号来自边界测试（P8）：skill 版**明确拒绝**一个超出范围的混音问题，而基线版自由作答。

**方法二（原生懒加载，Claude Opus 4.7）**：装进 Claude Desktop 的 Skills 功能后模型按需读 references。最醒目的证据：pansori OST 建议引用了 yoseong/toeseong/chuseong 的音分与毫秒实现值——**这些值只存在于 references/genres/korean-traditional.md 里**，直接证明模型用了 skill 的完整内容而非只有 SKILL.md。

这是认真得罕见的 skill 工程——大多数 skill 仓库没有任何评测。但方法论上它与 music12 的验收是两个物种：盲评测的是「模型带着这份知识表现得更好吗」（统计性、有噪声、依赖评审者）；题库测的是「这个查询返回这个正确答案吗」（确定性、可回归、CI 门禁）。music12 的 36 条自然语言题库（qa_test.go）介于两者之间——用确定性的表驱动测试锁「agent 的问法能被 CLI 正确理解」，既测路由也测语义。三者并存才是完整的故事：**知识 skill 只能盲评（效果在模型行为里），计算引擎只能测试（效果在返回值里），CLI 的 agent 友好性靠题库**。

值得 music12 学的一点：P8 边界测试（「明确拒绝超出范围的问题」）是题库没有的维度——music12 的 CLI 对超范围输入（<3 音抛错、>7 音返回空）有明确契约，但「skill 的 SKILL.md 是否教会模型何时**不**调 music12」从未被测过。

## 五、设计哲学六条（README 原文归纳）

1. **作曲是决策，不是守规**——乐理是「可能效果的地图」不是「戒律清单」。
2. **给可执行的输出**——和弦图、音级旋律、律动素描、编配建议、修改块。
3. **保留用户选择权**——给选项、讲取舍、让用户选方向。
4. **只读需要的参考**——从 SKILL.md 进 00-navigation.md 路由，通常只加载 1–3 个文件。
5. **潮流当研究任务**——静态风格文件管稳定的手艺惯例，近期艺人/榜单/平台规范要现场 web 研究。
6. **拒绝浅薄文化捷径**——传统与地域音乐不许压缩成「风味」，要命名源传统、功能、语言、节奏体系、乐器法、协作需求。

对照 music12 的 AGENTS.md 文化：两边共享「决策显式化」的工程审美（它的六条哲学 vs music12 的裁决日志），但对象不同——它约束**模型行为**（怎么回答作曲问题），music12 约束**库行为**（什么输入什么输出什么错）。第 6 条（文化深度）与 music12 的中国调式工程是同一价值观的两种实践：它用文字防止模型把 pansori 说成「韩国风味」，music12 用 forte/tags/中文名让宫调体系在类型系统里不被稀释。

## 六、仓库治理文档：五件套

（先记五件套各自的角色分工，便于与 music12 的文档体系逐一对位：MAINTENANCE 面向贡献者（怎么改不破坏结构）、RELEASE-ROADMAP 面向用户（承诺什么不承诺什么）、KNOWN-LIMITATIONS 面向信任决策（什么时候别信我）、RELEASE-NOTES 面向升级者（这版变了什么）、VALIDATION 面向审计者（凭什么说有效）。music12 的对应物按角色对位是：AGENTS.md 面向贡献者、spec/ 面向审计者、git 裁决日志面向升级者——缺面向信任决策与面向用户的两格，本节末尾的可借鉴项正是这两格。）

music-composition 的根目录除了 SKILL.md 还有 MAINTENANCE.md / RELEASE-ROADMAP.md / KNOWN-LIMITATIONS.md / RELEASE-NOTES-v1.0.md / VALIDATION-v1.0.md——一个 v1.0 项目配齐了维护手册、路线图、已知局限、发布说明、验证报告五件治理文档。

对照 music12：AGENTS.md（开发规范+裁决日志）、spec/（形式化分册）、comparisons/（本系列）。music12 缺 KNOWN-LIMITATIONS 的对应物——已知局限散在 spec 的边界条款和 AGENTS 的「常见误区」里，没有独立成册。这个差距记下：知识型项目把「我知道我不知道什么」当产品的一部分（用户要靠它判断信任边界），计算型项目习惯把它埋进测试（测试过了就是没问题）。但盲评式的信任（它自己测过 6/8）与测试式的信任（339 绿）对用户的可读性不同——KNOWN-LIMITATIONS 单独成册的做法值得抄。

## 七、能力对照：完全互补，几乎不相交

（对照表的判分口径：✓ 表示该场景下「开箱即用且有质量承诺」，部分表示「能做但无建议能力」，✗ 表示「不做」。music-composition 的质量承诺来自其盲评与 references 深度；music12 的来自测试与题库。两列都不含「模型自由发挥碰巧做对」的情形——那不算库的能力。）

| 场景 | music-composition | music12 |
|---|---|---|
| 「副歌不够炸」 | ✓ 诊断清单+hook 写作参考 | ✗（无创作判断） |
| 「给我不落俗的悲伤进行」 | ✓ 功能/调式和声参考+进行目录 | 部分（all-chords 给全级选项，但不建议） |
| 「60,64,67,69 是什么和弦」 | ✗（无计算能力） | ✓ maj3add6/min7 并列 tier1 |
| 「宫调式和雅乐宫的区别」 | ✗（references 无中国深水区） | ✓ 20 调式+度变+forte |
| 「K-pop 桥段怎么写暗一点」 | ✓ genre 参考 | ✗ |
| 「这两个调是什么关系」 | ✗ | ✓ keysig 四查询 |
| 编曲/管弦乐法/乐器习语 | ✓ orchestration/instrument-idiom | ✗ |
| 识别/调式/调号代数 | ✗ | ✓ 全域 |

交集只在「和声参考」一条上浅浅重叠（它的 harmony/ 参考教模型理解功能进行，music12 的 all-chords 给出精确和弦域）。正确用法是叠加：music-composition 塑造模型的作曲决策，决策落地的每一步乐理事实查 music12。这个组合没有任何冲突面。

## 八、文化深度的处理：pansori vs 宫调

（另记一笔它处理「文化借用伦理」的方式：第五节第 6 条哲学要求模型「命名源传统与协作需求」——即建议用户咨询在传统的传承者，而不是让 AI 冒充权威。这种把文化谦逊写进操作指令的做法，在乐理计算库里没有对应物（music12 不产生创作建议，也就不产生冒充风险），但若未来 music12 的 skill 层加「调式推荐」类动词，同样的谦逊条款应该照抄——推荐 GONG 调式时提醒中国音乐语境的用法差异，比冷冰冰输出音集更负责任，也更准确。）

它的文化深度证据链（Opus 引用 yoseong/toeseong/chuseong 音分毫秒值）说明 references/genres/korean-traditional.md 是真材实料——韩国作者写韩国传统音乐，有语言与文献的在场优势。这与方法论注脚（pytheory 篇）互相印证：**文化深度的工程化跟着语言文献优势走**。music12 的中国调式同理（中文开发者的文献在场）。两者的对称性提示一个生态判断：每个音乐传统需要「在场的开发者」做深水区工程，通用库（tonal/music21）永远不会替你做——因为对他们那是「风味」，对在场者那是体系。

## 九、边界诚实清单

（诚实清单本身也按它自己的哲学写：只列本文实际做过的验证边界，不列装模作样的免责——它自己的 KNOWN-LIMITATIONS 就是这种文风的范本。）

- 本文对手数据 100% 来自 README 原文抓取（英文版全文）；references/ 十四子域的内容深度未逐文件验证——pansori 音分值的存在性采信其评测报告的间接证据（Opus 引用）。
- `scripts/music_theory_sanity_check.py` 的检查能力按 README 表格描述记录，未运行。
- GLM-5.1 盲评 6/8 与 Opus 懒加载结论均来自其 benchmarks/ 目录的自报数据，本文未独立复现；「作者偏差受控」的具体方法未审计。
- 韩文版 README（README.ko.md）未读，语言覆盖声明以英文版自述为准。
- music12 侧为仓库内实测，对照维度是能力有无级，无同输入 diff（两者输出类型不同构：建议 vs JSON）。
- 第十六节的合成测试是纸面推演，无集成环境执行；「GONG vs YU 的 degreeAlterations 差异可读出暗色」是设计推断，具体数值对比未跑。
- references/ 十四子域的文件数量与平均篇幅未统计（仓库树只在 README 里以结构图出现），本文对其规模的描述限于子域名清单。

## 十、复现命令

（阅读顺序建议：先看它的 SKILL.md 本体感受路由层怎么写，再对照 music12 的 skills/music12/SKILL.md——两份路由层都是几百行，一个路由到 Markdown，一个路由到子命令，并排读最能看出两种生态位的形态差。）

```bash
npx skills add SJY051/music-composition    # 标准 skill 安装
curl -s https://raw.githubusercontent.com/SJY051/music-composition/main/README.md | head -100
```

music12 侧：`go build -o /tmp/music12 ./go/cmd/music12 && /tmp/music12 modes chinese && /tmp/music12 chord find 60,64,67,69`。

## 十一、结语：两个物种，一个生态位

（本篇先记一笔系列内的位置：八个对手里它是唯一无执行体的知识体，其余七家——tonal/musictheoryjs/music21/teoria/gingo/pytheory/coltrane——都是或曾是代码库。把它放在倒数第二位次写，是因为对比到此处，「agent 音乐能力」的市场地图才完整：代码库们争夺计算的准确与广度，它争夺判断的质量，music12 两头都只取一角——计算的最深处（识别裁决）与接入的最薄处（JSON CLI）。）

把本篇放在系列末段的意义：它是最纯粹的「知识路线」样本，与 music12 的「计算路线」构成 agent 音乐能力的两极。知识路线的天花板是模型容量与注意力（所以它做懒加载、做导航路由），下限受文档质量保护（所以它做盲评、做 sanity 检查）；计算路线的天花板是契约覆盖面（所以 music12 做三语言对拍、做幂等生成），下限受测试保护（339+36 全绿）。music12 的 skill 分发层（SKILL.md + install.sh）实际上是把计算路线伪装成知识路线的安装体验——这是本系列对比里最值得记住的架构姿势：**声明走标准，执行走二进制，验收走测试**。

## 十二、检索路由的工程细节

它把「模型怎么找知识」当作一个显式设计问题：SKILL.md 不堆内容，只做路由——用户请求先经过 `references/00-navigation.md`（导航地图），再定位到最小可用文档集（README 的建议是 1–3 个文件）。README 里给出了具体的路由示例表：「给我一个悲伤但不落俗的进行」→ harmony/functional-harmony.md + harmony/modal-harmony.md + assets/progressions-catalog.md；「副歌不炸」→ assets/diagnostic-checklists.md + songwriting/hooks-and-memorability.md + production-aware 系。

这个「导航层 + 惰性加载」的结构，和 music12 的 skill 分发层（SKILL.md frontmatter 触发面 → 41 动词路由表）是同构的工程问题——上下文预算下的检索效率。差异在粒度：它路由到 Markdown 文档（模型读了才生效），music12 路由到子命令（执行即返回数据）。前者的路由质量影响回答深度，后者的路由质量影响调用成功率——music12 的 36 条题库锁的就是后者（问法→正确子命令→正确旗标），而它的盲评锁前者（问题→正确文档→更好的答案）。两个验证面没有交集，再次印证互补。

## 十三、「不是什么」的域界声明

README 有一段罕见清醒的否定式定位：它**不是** DAW、音频引擎、MIDI 生成器、转写引擎、法律服务、也不替代文化特定传统的人类专家——「It is a structured reference and workflow layer for an AI assistant」。这种「不是什么」的声明与 music12 的 spec 边界条款（临时记号不存在、special-set 不入 scale 体系、发声/渲染划出核心域）共享同一种工程克制：把能力边界写成产品的一部分，而不是留给用户踩坑后发现。

对比之下值得记录的差异：music12 的边界有编译器/测试兜底（防线断言拒绝同度双音入 scale、12354 项乐理对拍），它的边界只有文字声明（模型读了 KNOWN-LIMITATIONS 才知道）。知识路线的边界执行天然是软的——这既是它的弹性（模型可以酌情越过）也是它的风险（越界没有报错，只有静默的胡说）。计算路线的边界是硬的——3 音以下抛错就是抛错，agent 必须处理。软硬边界各有适用面：创作决策要软（艺术没有非法输入），乐理事实要硬（C-E-B 就是 maj7(omit5)，没有酌情余地）。

## 十四、版本治理的时间线观察

v1.0 的发布日期是 2026-04-27，README 声明当前 release 就是 v1.0——一个 2026 年的新项目从第一天就带着 RELEASE-ROADMAP（路线图）和 VALIDATION（验证报告）出场，说明作者把「可持续维护」当成了 v1.0 的验收条件而非未来功能。对照 music12 的演进（AGENTS.md 里按日期累积的裁决日志——2026-09-11 七调式制补全、2026-09-12 临时记号裁决与度数铁律——加上 1190d59/734a2b1/6720b0b 这类提交序列），两种项目记忆的形态不同：它把治理写成**并行的五份文档**（维护/路线/局限/说明/验证各一份，读者按需取阅），music12 把治理写成**单一规范的时间线**（AGENTS.md 按日期追加，spec/ 按域分册）。并行文档对外部贡献者更友好（找 KNOWN-LIMITATIONS 不用读开发史），时间线对维护者更诚实（每个裁决带动机与验证记录）。理想形态或许是两者的乘积：裁决日志照记，另出一份静态的 KNOWN-LIMITATIONS 汇总——这条已在前文记为可借鉴项，这里补的是它为什么成立：知识型项目的用户是「要判断可信度的模型/人」，静态汇总的检索成本远低于考古式日志。

## 十五、双语 README 的信号

README 顶部一行语言切换：English | 한국어。作者（推定韩语背景——pansori 测试用例、korean-traditional.md 的深水区）给知识库做了双语门面。这与 music12 的中文为主文档形成对照：中文是 music12 的文献在场优势（宫调体系的一手术语），韩文是它的在场优势（pansori 的 yoseong/toeseong 技法术语）。语言选择不是国际化姿态，是**知识源头的坐标**——用一手语言的术语写深水区，二手翻译必然损耗（「摇声」译成任何欧洲术语都会丢掉装饰音体系的时值细节）。music12 若未来出英文文档，中国调式章节应保留中文术语原文+注音+直译三层，这正是从它的双语实践里能学到的具体做法。

## 十六、合成测试：把两者叠起来用一次

设计一个假想的 agent 会话来检验互补性的成色。用户说：「用宫调式写一段副歌前的桥段，要暗一点，最后落到属七。」纯 music12 供给事实：`scale create --mode GONG` 给出宫调式的音集与度变，`all-chords` 给出该调式每级可用和弦，`chord create dom7` 确认属七的键集——但「暗一点」它无法理解（无情绪语义），「桥段」它不知道是什么（无曲式概念）。纯 music-composition 供给判断：references/form/ 有桥段曲式的惯例、harmony/ 有「暗」的和声手段（小调借用/半音下行/低音区密集排列）——但它不知道宫调式的音集是什么（references 无中国深水区），编出来的「宫调式」可能是模型幻觉的五声音阶。

叠加后：music-composition 的曲式与和声判断选中「借用同主音羽调式色彩+下属方向离调」的方案，music12 验证每个和弦的键集与调内合法性（`find`+ `find-scale`），「暗」落在可查的度变事实上（GONG vs YU 的差异可从 mode-info 的 degreeAlterations 读出）。这个合成测试未执行（无集成环境），但推演已经暴露分工线：**判断可错、事实不可错**——所以判断交给会学习的模型+知识库，事实交给不会错的计算引擎。music12 的位置就在「不可错」那一侧，这是它在 agent 生态里的锚点。

（完）
