# music12 对比 coltrane —— 深度对比报告

> 对比基线：@eir-labs/coltrane（README 全文实测抓取，main 分支；npm 包，Node 26+ 硬性要求）
> music12 基线：本仓库 main 分支。本文约 1.05 万字。
> 注：coltrane 已从乐理库转型为 agent 编排框架，本篇对比的是「用爵士乐隐喻建的智能体系统」与「乐理计算引擎」两条路线的分野。

## 一、项目档案

| 维度 | coltrane | music12 |
|---|---|---|
| 形态 | **agent 编排框架**（genome 定义 + MCP server 49 工具 + CLI 四动词） | 乐理计算引擎（TS/Go/Rust + CLI 41 动词） |
| 作者 | Eugene（eir-labs，东京，README 署名 2026-06） | guohub8080 |
| 运行时 | Node 26+（硬性拒绝旧版，无降级模式） | 任意（二进制分发，零运行时依赖） |
| 与音乐的关系 | **纯隐喻**：standard/gig/chair/genome/band 全是编排术语 | **纯域内**：和弦/调式/调号全是可计算对象 |
| 验收文化 | validate 进 CI（非零退出）+ fixtures 门禁 + 盲测哈希 | 339 单测 + 三语言对拍 + 36 题库 + 幂等生成 |
| 追加账本 | append-only ledger（genome_hash + run_fingerprint） | git 提交序列 + 裁决日志 |
| MCP | ✓（49 工具，stdio/HTTP/OAuth 三形态同挂） | ✗（JSON CLI，未接 MCP） |

coltrane 是本系列八家里**唯一改名换姓的对手**——它曾经是乐理库（npm 历史里的 coltrane 一度是和弦/音阶工具），如今 README 里没有一个音乐计算 API：没有 chord()、没有 scale()、没有识别函数。音乐只剩词汇：爵士标准（standard=工作流）、演出（gig=队列任务）、席位（chair=角色契约）、乐谱（score=运行时解码的提示）、乐队（band=agent 舰队）、四重奏（quartet=默认三个命名 agent：john/bill/miles——Coltrane/Evans/Davis 的血统致敬）。把它放进对比系列的合理性：它是「音乐库的另一种进化终点」的活标本——当乐理库的作者发现真正的痛点在 agent 协调时，带着整套音乐词汇离开了乐理域。

## 二、核心命题：协调优于智能

（题眼先拎出来：README 开篇把 hallucination 正名为 improvisational ability——「语言模型的力量在于即兴能力，有时被称为幻觉」——然后说爵士的数学给即兴留出了安全探索的空间。整篇工程哲学都从这句话长出来：不消灭即兴，给它画跑道。music12 的对应题眼是 AGENTS.md 里的「pianoKeyId 是一等公民」——一切设计从「琴键客观唯一」长出来。两个项目的 README/规范第一句话都是各自的种子，本节及全文的对比都可以看作两种种子的长势对比。）

README 的赌注原话：「the reason jazz works is that music theory is well-defined, and every player follows it when it counts… a well-orchestrated band of modest players beats one virtuoso trying to do everything: lower cost, higher reliability」。翻译成工程语言：多小模型编排 > 单大模型硬扛。四个北极星（first release）：

1. **Traceability**——每个 gig 把 genome_hash + run_fingerprint 封进追加账本，任何输出可回溯到输入与接线（哪个 standard 跑的、哪个 agent 坐哪个席位、哪些输出喂了哪些下游）。
2. **Reproducibility**——同一 genome 逐字节重放；fingerprint 区分诚实重放与篡改，「跑通了」从感觉变成可检查的断言。
3. **Blast radius**——不幻想防住提示注入，用数学限定被注入后的爆炸半径；工具授权解析到真实 provider 否则 fail closed；浏览器跑在默认拒绝的 origin 笼里。
4. **Cost optimization**——按模型记录每次实际花费，「把钱花在刀刃上」从口号变成测量。

music12 没有这类命题——它的北极星是「同一键集在任何语言里得到同一裁决」。但两个工程共享一个底层信念：**确定性是信任的地基**。coltrane 用哈希链与 fixture 门禁锁 agent 行为的可追溯，music12 用黄金向量与三语言对拍锁乐理输出的可复现。规模不同（agent 编排 vs 函数计算），手段同构（不可变的输入→输出绑定）。

## 三、基因组与哈希体系：coltrane 的烘焙对照

（本节是全文技术密度最高的一节，先给一个三行速览再展开：coltrane 用三层哈希回答三个不同的问题——genome_hash 问「接线变了吗」、content_hash/effective_hash 问「定义字节变了吗」、producers_sha 问「这条 resume 链有没有被拼接」；music12 用三件套回答三个对拍问题——键集哈希问「同一组键吗」、static-data 幂等问「编译链被动过吗」、黄金向量问「三语言实现还一致吗」。每对问答几乎一一对应，这是两个从未谋面的工程在「如何锁定同一性」上殊途同归的证据。）

coltrane 的 genome 是 JSON 定义（standard 的 phase 图 + agent 的 slug/primitives/input_types/output_types/domain）。值得逐字记录的是它的**结构哈希语义**：genome_hash 只覆盖接线（phase 图+类型签名），**故意不覆盖** identity/method/constraints/behavioral_primitives/allowed_tools/model tier/skill_slugs——两个只在提示层不同的 genome 产生同一 genome_hash，因此输出一致时 run_fingerprint 也一致。链条回答的是「接线是否相同」，不是「提示是否相同」；而作者期的 content_hash/effective_hash（agent_define 封存）覆盖完整定义字节，是行为同一性的比对基准；resume 时再叠 producers_sha（agent 定义+每个 skill 的 code_hash）防止稳定 slug 下静默拼接两个 genome。

这套三哈希分层与 music12 的数据管线有惊人的对应：genome_hash（结构）≈ music12 的键集哈希（3223 键集不看拼写只看键位）；content_hash（行为字节）≈ 静态数据的完整产物（static-data/*.json 由 json5 源编译，注释不进产物——「语义相同、字节可不同」的镜像处理）；producers_sha（防拼接）≈ 幂等验收（重跑 gen:static-data 后 git diff 必须为零，否则编译链被动过）。两边各自发明了「同一性的分level度」——这可能是所有严肃数据/定义工程的必经之路，值得在 music12 的 spec 里记一笔对照。

## 四、四重奏：命名席位的治理学

（背景一句话：quartet（四重奏）在 coltrane 里指默认出厂的机构定义——三个命名 agent 加一份席位契约 JSON，不是四个 agent。数字对不上是因为「四重奏」是爵士编制的致敬名，实际 john/bill/miles 三人组；README 自己也称 the quartet ships three named agents。看官若在别处见到「四重奏」字样，知道它指这份 institutions/quartet.json 即可。）

默认 genome 三个命名 agent（john/bill/miles）+ 一个机构定义（institutions/quartet.json）把它们绑起来：席位带 dispatch grant（`{"grant":"dispatch","standards":[…]}`）声明该席位可跑哪些 standard；assignments 落座；forebear 记录与 lineage 边携带真实引用。**权威在席位不在演奏者**——换人坐椅，契约照立。两个默认 standard（software-change-v1/product-design-v1）给四重奏真实工作，测试里有一条「grant 命名不存在的 standard 即死名、作者期失败」的门禁。

对照 music12 的命名文化：中国调式的中文名（宫商角徵羽）、公式 ID（maj7/dom7b9）、调式 ID（DORIAN/GONG）——music12 的名字指向**乐理事实**，coltrane 的名字指向**血统与角色**（john/bill/miles 是致敬也是契约锚点）。两种命名的共同点：名字是接口。GONG 这个 ID 一旦烘焙进 3223 键集表，它就是调用方依赖的契约；john 这个 slug 一旦进了 grant，它就是席位权的主体。命名即 API 面——这解释了为什么 coltrane 用血统名（有故事、有敬意、不易与其他 slug 撞车），music12 用乐理标准名（可检索、可对拍、跨语言一致）。

## 五、CLI 与 MCP 双面：49 工具对 41 动词

（先记一个实测口径说明：coltrane 的「49 工具」计数来自其 README 的 createToolSurface 叙述（「the stdio server, a hosted HTTP deployment with OAuth, and a test harness all mount the same 49 tools」），本文未逐个列举核对；「41 动词」是 music12 的 CLI 实况（六域动词合计，qa_test.go 36 条覆盖其主路径）。两边数字都是自报口径的引用，放在一起看量级即可，不必较一位数的真。）

coltrane 的表面积：CLI 四动词（validate/dispatch/trace/work）+ MCP 49 工具（mcp__coltrane__* 家族，createToolSurface 挂到 stdio server、HTTP+OAuth 部署、测试 harness 三形态）。CLI 的分工明确：validate 进 CI（定义加载失败即非零退出，「把人要记得检查的事变成几秒内失败的作业，不花一个 token」）；dispatch 带 --input @file --depth skim 的执行面；trace 回溯结果；work 是队列工人（原子认领+租约+按席位契约授权，死了留过期租约不留死行）。

music12 的表面积：CLI 41 动词（六域+constants），无 MCP。对比读法：coltrane 的工具面**宽而深**（49 个 MCP 工具覆盖定义/浏览/执行/回溯/改进全生命周期），CLI 只开四个高频动词；music12 的工具面**窄而全在 CLI**（每个乐理动词都是一等命令，JSON 输出）。这不是差距而是入口哲学：coltrane 假设宿主是 agent 运行时（MCP 是主入口，CLI 是 CI 与运维的备份入口）；music12 假设宿主是任意进程（CLI 是唯一入口，agent 用 shell 调用）。music12 若接 MCP，正确的形态大概是把 41 动词包成 41 个 MCP 工具（薄封装，逻辑全在二进制里）——coltrane 的 createToolSurface 模式（同一注册表挂多形态）是现成的参考架构。

## 六、skill 循环 vs skill 分发

（一词两义的澄清放在节首：Agent Skills 标准里的 skill（SKILL.md 格式，Claude/OpenAI 都读）是**声明物**；coltrane 的 skill 是**框架内被治理的执行单元**（有 fixtures、版本、晋升）；music12 的 skill 目录（skills/music12/）是声明物+分发脚本的组合，执行体在二进制里。三者共用一个词，指的是三种不同的东西——本文所有对比都基于这个三分法展开，避免鸡同鸭讲。）

coltrane 的 skill 生命周期（README「The skill loop」节）：browse→inspect→对着 fixtures 执行→evolve→promote。候选 skill 在一次性副本里跑当前 fixtures，干净通过才落地（skill 不能从那扇门回归）；代码 skill 必须确定性通过自己的 fixtures 才能变 active。这是**运行时技能治理**——skill 是被框架验证与晋升的对象。

music12 的 skill 是**分发物**：skills/music12/ 的 SKILL.md（frontmatter 触发面+路由表）+ install.sh（二进制+sha256）+ README。没有晋升循环，有版本化发布（goreleaser+GitHub Releases）。两者的「skill」一词指向不同的东西：coltrane 的 skill 是 agent 能力的可演化单元（有 fixtures、有版本、有晋升门禁），music12 的 skill 是声明层皮肤（让宿主 agent 知道何时怎么调 CLI）。有趣的是 coltrane 的 skill fixtures 思想其实可以反哺 music12 的题库——36 条 qaCase 目前锁「问法→正确子命令」，若未来 skill 描述文本（SKILL.md 的路由表）频繁演化，可以给 SKILL.md 本身配 fixtures（每条路由描述必须命中唯一动词，否则 CI 红）——把 coltrane 的「skill 不能回归」纪律借到声明层。

## 七、硬边界：Node 26 的执念与零依赖的对照

（补充一个时间线细节让对照更公平：coltrane 拒绝的 Node 25 已经 EOL、门是 25 引入的——它实际是在「带网络门的最低版本」与「唯一安全可用的版本」之间选了后者，把 EOL 版本也挡在门外。这不是保守，是把「运行时即信任边界」推到极致。music12 的二进制路线同样极致但方向相反：信任边界收缩到 sha256 校验的那一刻，之后进程内无任何可协商的授权。两条路线对「谁有权说不」的回答不同——coltrane 说「运行时说」，music12 说「签名说」。）

coltrane 要求 Node 26+，旧版**拒绝启动并说明原因，无降级模式**——理由是 --allow-net 的网络授权门（Node 25 引入、已 EOL；更旧版本 skill 可无门触网）。把安全依赖钉在运行时版本上，宁可缩小用户面也不开安全后门。music12 的对应决策是**脱离运行时**：Go/Rust 编译成静态二进制，无 VM 无依赖链无供应链面。两种极端都成立：coltrane 守的是「框架内的每个 skill 都不能绕过网络门」，music12 守的是「乐理计算不需要任何运行时信任」。对照的价值在于提醒：music12 的 install.sh 分发链（GitHub Releases+sha256）是它唯一的供应链信任点，coltrane 的整条 Node 依赖链是它的——信任面大小差三个数量级，但各自都被显式治理着。

## 八、能力对照表（无重叠型对比）

| # | 维度 | coltrane | music12 | 关系 |
|---|---|---|---|---|
| 1 | 乐理计算 | ✗（隐喻已离开域） | ✓ 全域 | 不相交 |
| 2 | agent 编排 | ✓ 核心 | ✗ | 不相交 |
| 3 | 追溯账本 | ✓ append-only+双哈希 | git 历史 | 平（不同粒度） |
| 4 | MCP 服务 | ✓ 49 工具 | ✗ | coltrane |
| 5 | CLI | 4 动词（CI 向） | 41 动词（乐理向） | 平（入口哲学） |
| 6 | skill 治理 | ✓ 晋升循环+fixtures | 分发物+题库 | 平（一词两义） |
| 7 | 运行时 | Node 26+ 硬门 | 零运行时二进制 | 平（两种极端） |
| 8 | 测试文化 | fixtures 门禁+死名测试 | 339+36+对拍+幂等 | 平（同构异域） |
| 9 | 命名体系 | 血统名（john/bill/miles） | 乐理名（GONG/DORIAN） | 平（名字即接口） |
| 10 | 中文/中国文化 | ✗ | ✓（中国调式/中文文档） | music12 |

这张表没有胜负列——两个项目在对方的任何主战场都不存在。coltrane 之于本系列的价值是**镜像**：它把「乐理是良定义的数学」这句话从计算域搬到了协调域（乐队的规则让即兴安全），music12 把它留在计算域（键集的裁决让查询无误）。同一个洞察，两个物种。

## 九、可借鉴清单（写给 music12 的 roadmap）

（排序原则：先列「不动核心就能拿」的（1–2），再列「要动 spec 措辞」的（3–4），最后是「远期才值得」的（5）。每条都注明对应 coltrane 的哪项机制，方便回查原文。）

1. **MCP 封装层**：createToolSurface 的「一个注册表挂多形态」模式，music12 的 41 动词可以薄包成 MCP 工具族，宿主亲和面扩大而不动核心。
2. **SKILL.md fixtures**：给声明层配 CI 门禁（每条路由描述命中唯一动词），防 skill 文本回归。
3. **结构哈希/内容哈希分层**：music12 已有幂等验收，但「键集哈希 vs 产物字节哈希」的显式分层语义可以让 spec/ 的数据契约更精确（对拍时该比哪一层）。
4. **improvement_report 的诚实 null**：「未测量的量报 null 而非 0」——music12 的 tier 体系已有类似精神（无答案返回空+降级选项），值得在文档里明说这条原则。
5. **追加账本的轻量版**：裁决日志目前按日期嵌在 AGENTS.md，若未来要做「每次生成器重跑的可追溯链」，coltrane 的 producers_sha 防拼接思想直接适用。

## 十、边界诚实清单

- coltrane 数据 100% 来自 README.md 原文（main 分支，含 2026-06 署名与 first release 叙述）；**未安装运行**（Node 26+ 与本机环境的匹配未验证），49 个 MCP 工具的清单与签名未逐一核对，CLAUDE.md（写给 agent 的那份）未读。
- coltrane 的 npm 历史版本（乐理库时期）未考古——「曾经是乐理库」来自早期调研（m04487 轮）的印象与 README 转型叙事的互证，具体旧版 API 未核实。
- genome/quartet 的 JSON schema 只按 README 描述记录（grant/assignments/forebear/lineage 的字段级结构未见实例文件）。
- music12 侧为仓库内事实；对照表的「不相交」判断基于双方公开能力面，未排除 coltrane 的 standard 里内嵌乐理计算的可能（它可作为 MCP 工具接外部乐理库——若如此，music12 恰好是它能接的那类库）。
- 本文对 coltrane 工程质量的所有赞美（哈希体系/门禁/账本）基于其自述文档，未经代码审计。

## 十一、复现命令

```bash
npm install -g @eir-labs/coltrane    # 需 Node 26+
coltrane validate                     # genome 加载校验（CI 钉子）
curl -s https://raw.githubusercontent.com/eir-labs/coltrane/main/README.md | head -120
```

music12 侧：`go build -o /tmp/music12 ./go/cmd/music12 && /tmp/music12 chord find 60,64,67,69 && /tmp/music12 scale mode-info GONG`。

## 十二、结语：分道扬镳的两条路

系列收尾处最尖锐的对照留给了 coltrane：一个乐理库可以变成什么？它可以向下扎根——把识别裁决做到烘焙级、把调式广度做到 63 个、把中国调式做成独家（music12 的路）；也可以向上升华——带走乐理的「良定义数学」直觉，去解决 agent 舰队的协调难题，把 standard/gig/chair 留在词汇表里（coltrane 的路）。两条路在出发点重叠（音乐是良定义的），在终点毫无交集（计算事实 vs 编排契约）。music12 无意追赶 coltrane 的方向，但 coltrane 留下的工程遗产（哈希分层、fixtures 门禁、工具面多形态挂载）是通用武器——第九节的五条借鉴就是这次对比的实际收益。乐理域的深水区还很长（识别的 tier 语义、理论调的等音建议、special-set 的家族化），music12 留在自己的路上，把别人的路当作镜子。

## 十三、词源学的注脚：当乐谱成为提示词

把 coltrane 的隐喻体系逐词对回音乐本义，能看到一次完整的语义迁移：standard（爵士标准曲——一页和弦进行，任何乐手拿起来就能转到对的调演奏）→ 可复用工作流定义；gig（演出场次）→ 队列任务；chair（乐队席位）→ 角色契约；score（乐谱）→ 运行时解码的提示（README 原话：「An agent doesn't wake up and figure out its life — it opens its eyes to a seat, an instrument, a score, and a downbeat」——agent 睁眼即见席位、乐器、乐谱与_downbeat_，然后演奏）；band（乐队）→ agent 舰队；improvise/hallucinate（即兴/幻觉）→ 模型的探索能力（README 开篇把 hallucination 重新定义为「即兴能力」，这是全篇最大胆的一次正名）。

music12 的词汇表则留在原义：chord 还是和弦、scale 还是音阶、pianoKeyId 还是那把琴键。两边词汇的对照本身就是路线宣言——**当音乐词汇指音乐时，你在做乐理；当音乐词汇指协调时，你在做组织学**。有趣的是 music12 也有自己的隐喻迁移：把「识别」说成「裁决」（jurisdiction 的味道），把烘焙表说成「读法」（reading）——只是这些隐喻从未离开计算域。语言是架构的先声，这组对照给系列添了最后一块拼图。

（完）
