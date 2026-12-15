# 国研智研体 · WeKnora OEM 桌面版改造交付文档

> **产品名**：国研智研体（BRAND.name）
> **基座**：腾讯 [WeKnora](https://github.com/Tencent/WeKnora) v0.9.0（MIT）源码裁剪改造，RAG / 向量库 / 模型网关 / 插件 / Wiki / 沙箱能力**复用不重写**
> **唯一交付形态**：桌面应用（Wails v2 壳 + 内嵌 Go 后端 + 本地 SQLite）。macOS arm64 为已交付并实测的平台，Windows/Linux 走同一套脚本
> **已移除**：Docker 私有化部署形态（compose / 镜像 / 反代配置与构建脚本已删除，不再作为交付物）
> **v3.65（专家包检索范围与专家标签）**：岗位专家包默认检索范围从「全部知识库」改为「仅本会话选中的库」（YAML 三个专家包 + `ExpertPackService.Save` 新建默认值），选专家后新对话不再被预设拽出「已绑定 XXX」；对话页在回答落库前写回本轮执行者（SSE 不携带 `agent_id`），回答上方即时出现「专家名 · 以该专家身份作答」，无需刷新。回归：`TestExpertPackCreateAndResolve` 断言 `selected`、`TestDefaultAssistantsDoNotBindAllKnowledgeBases`。
>
> **v3.66（对话问答不再强制关联项目）**：侧栏「对话问答」直接进入也能提问。新建会话页的项目选择改为可选——顶部提示「项目可不选：直接提问会作为临时对话出现在左侧最近对话」，下方同时给「选择本地目录创建项目」与「不关联项目，直接提问（临时对话）」两个入口；发送时只有选了项目才带 `project_id` 与项目目录。后端 `ProjectService.ResolveForSession` 第 3 条从 `ErrProjectRequired` 改为 `(nil, nil)`，会话创建接口不再 400；无项目会话 `project_id`/`host_workspace_dir` 为空，侧栏归入「最近对话」，会话页顶栏显示「临时对话」标识。回归：`TestResolveForSessionAllowsNoProject`、`TestCreateSessionWithoutProjectDirLeavesItEmpty`（既有用例，未受影响）。
>
> **v3.67（对话页项目选择条）**：新建会话页顶部的项目按钮墙改为独立于对话区的一条「项目范围」栏：左显示当前项目或「临时对话」，右侧一个下拉（默认项目优先、其余按名称排序，底部「设为临时对话」）加「新建项目」按钮，项目再多也不会把输入框挤下去；新建项目直接调起目录选择，建完自动聚焦输入框。
>
> **v3.68（菜单与项目栏文案）**：①补 `menu` 命名空间下 `selectProject/switchProject/newProject/useTemporary` 五个语种缺失键（zh-CN/zh-TW 已有、en-US/ja-JP/ko-KR/ru-RU 缺失，缺键时 vue-i18n 回落英文），防止其他语言界面回落英文；②未选项目时提示由「请从左侧「项目」中新建会话」改为「请先选择一个项目，或直接提问（临时对话）」，与不再强制关联项目的规则一致；③项目下拉把「临时对话」固定到最后并加分隔线，任何项目数下都能直接看到退出项目的入口。
>
> **v3.69（项目栏按钮文案）**：对话页项目栏的两个按钮原先取 `menu.*` 命名空间的键，若该命名空间在运行时缺失就直接显示 `project.selectProject` 这样的原始键名（比回落英文更难发现）。改为取 `project.*` 命名空间下新增的 `selectAction/switchAction/newAction/goTemporary`，六个语种齐全，与项目栏其余文案同源。
>
> **v3.70（项目下拉自渲染）**：t-dropdown 的 options 无法表达「只画分隔线」的条目，改为 t-popup 自渲染菜单：分隔线是独立 div 且 role="separator"，不参与点击与键盘焦点。
>
> **v3.71（岗位专家包迁出系统设置）**：菜单逻辑上，专家包属于「对话里选什么角色」，与自建智能体同类，因此并入「助手 / 智能体」页作第二页签；`platform` 分组回到只放配置包与关于。为避免迁移后无入口，`agents` 菜单对 Admin 恒显示（功能位仍关闭自建智能体与编排接口）。
>
> **v3.72（专家包编辑器全屏化）**：原 720px 对话框在工具多、提示词长时会被视口截断。改为复用 AgentEditorModal 范式：左侧分区导航 + 可滚动内容列 + 固定底栏，字段语义不变。
>
> **文档版本**：v3.72 / 2026-12-14（**默认助手不再预绑全部知识库**：`config/builtin_agents.yaml` 的 `builtin-main-assistant` 与 `builtin-weknora-assistant` 由 `kb_selection_mode: all` 改为 `selected`——新建对话不再把工作区全部知识库写进系统提示，检索范围只来自当前对话的显式选择（输入框知识库胶囊 / @提及）；`assistant_knowledge_scope_test.go` 相应改为「页面单独出现不选中任何库」）；v3.63 / 2026-12-14（**会话级检索范围不再落盘**：知识库/文件/标签的选择只存在于当前对话的内存与会话记录里，不再写入全局设置 `WeKnora_settings`；新对话进入时清空，旧版本写进去的值在加载时丢弃；会话自身的范围仍由 `last_request_state` 恢复）；v3.62 / 2026-12-14（**对话页「默认助手」= 不指定智能体**：顶部下拉的默认项从「主助手 id」改为「不指定」，请求不再携带 agent_id，由 `/api/v1/agent-chat` 在缺省时补成产品主助手；只有显式选择岗位专家或自建智能体才带 id。同时补「这轮是谁在答」的可视证据：选中专家后输入区常驻「以「X」身份回答」提示条，每条专家回答上方标注执行者（读消息行上的 `agent_id`，默认助手不标注））；v3.61 / 2026-12-14（**修好选专家包对话必报"chat model is not configured"**：专家包在 YAML 里从不写 `model_id`（同一包要跟不同租户的模型走），但 `UsesWorkspaceModelFallback` 只给四个硬编码内置 id 开了口子，选中 `builtin-expert-*` 时 `resolveChatModelID` 直接报错；现改为「`builtin-expert-` 前缀的包一律走工作区模型回退」，并补 `internal/types/expert_pack_model_fallback_test.go` 5 例）；v3.60 / 2026-12-14（岗位专家包新增「系统设置 → 岗位专家包」管理界面：内置包可直接改提示词/工具/检索参数（覆盖行，删除即恢复默认），也可新建自定义包，保存后对话页「岗位专家包」分组与自动化「执行智能体」下拉立即可选，不再需要改 YAML 重新打包；新增表 `expert_packs`（迁移 000058）；对话侧只拿名称/说明/图标，管理侧才下发提示词）；v3.59 / 2026-12-14（**修好对话页助手下拉的文案与入口**：v3.56 给下拉加了「岗位专家包 / 我的智能体」分组，但 i18n 键被写进了 `modelSettings.chat.expertPack`，模板读的是 `chat.expertPack`，于是下拉里直接显示`chat.expertPack.roleGroup` 这样的原始键名；同时一个自建智能体都没有时，「我的智能体」分组整块不出现，用户只能看到三个专家包，误以为自建的智能体用不上。现在键位归到 `chat.expertPack`（六语种），并在无自建智能体时显示一条「还没有自建智能体，点这里去新建」的入口，点击直达 `/platform/agents`，不改动当前选择）；v3.58 / 2026-12-14（**自动化列表直接标出「谁在跑、检索哪儿」**：v3.57 让自动化能绑定执行智能体与知识库，但列表卡片只给名字与计划，看不出这个任务是内置助手跑的、还是绑了某个人智能体，也不知道它每次检索几个库，于是同一个账号下五六个「周报」长得一模一样。现在卡片在计划描述下多一行：左边是执行智能体名，右边是「N 个知识库」，悬停可看库名；智能体被删掉时显示黄色「智能体已删除」而不是空白。名字来自一次列表拉取并缓存，失败只影响这一行，不阻塞卡片其他信息；六语种文案）；v3.57 / 2026-12-14（**自动化可以指定「谁来跑、检索哪儿」**：此前每次运行都固定交给内置 WeKnora 助手，检索范围也由助手默认决定，于是「让合同审阅 agent 每周一审这批投标文件」只能把要求写进指令里碰运气，换个模型或换个库就得重写指令。现在编辑器的「基本信息」多了两项：**执行智能体**（自建智能体，按它的提示词、知识库绑定、工具与 MCP 配置运行；不选仍是内置助手）与**检索范围**（多选知识库，限定每次运行检索哪些库）。改动点：`automations` 新增 `agent_id` / `knowledge_base_ids`（迁移 000057），保存时做去重、上限 10 个、校验智能体存在且模式合法；任务会话的 `last_request_state.agent_id` 记录真实执行者，回放能看到是谁跑的；自建智能体不要求持有 `operation_catalog`（只读场景也能无人值守跑），内置助手仍保留原有校验。人工运行与定时运行走同一条装配路径，所以权限、审批与产物都一致）；v3.56 / 2026-12-14（**对话页可以选「我的智能体」了**：v3.48 的顶部下拉只认岗位专家包与默认助手，自建智能体虽然在编辑器里配好了提示词、知识库、MCP 与技能，发消息时仍被替换成 `BUILTIN_MAIN_ASSISTANT_ID`，表现为「配了不等于能用」。现在下拉按「默认助手 / 岗位专家包 / 我的智能体」三组展示，发送前用 `resolveAssistantId()` 再校验一次（智能体被删、换机器、旧版本遗留的 `builtin-quick-answer` 一类 ID 都会回落到默认助手，不会带着不存在的 agent_id 打后端）；当前空间里停用的智能体不进下拉；会话回放时选择器随 `last_request_state.agent_id` 回显。注意：`views/chat/index.vue` 的 `<script setup>` 是纯 JS，不能写 TS 注解或 `import type`——`vue-tsc` 能过但 `vite build` 会直接失败）；v3.55 / 2026-12-14（**前端入口按授权位放开：买了就要真的看得见**——v3.50 做的是「没买就隐藏」，但忘了「买了就放开」：客户端侧栏白名单 `OEM_MENU_WHITELIST` 是静态的，`agents`/`automations` 不在里面，`Toolbox.vue` 的 `OEM_TOOLBOX_TABS` 也写死只有 `skills`，所以九位全开的授权码导入并重启后，后端 `/api/v1/agents` 等路由已注册、`/system/capabilities` 已返回 `supported:true`，界面依旧只有四个菜单。根因是「授权位只做减法不做加法」。现在补一条加法通道 `OEM_ENTITLED_MENU_FEATURE`：白名单之外，功能位可用（`license.canUse`）才放行 `agents`/`automations`；插件市场的 MCP 页签随 `mcp` 位出现；前端 `LICENSE_FEATURES` 从四项补齐到九项，授权页能列出 agent/mcp/datasource/automation/browser 的真实中文名。注意：仍要**重启客户端**才能看到入口（路由与能力快照在启动时装配），且旧客户端只认四项功能位——换了新码没重启、或客户端版本早于 v3.50，都会表现为「导入成功但什么都没变」）；**v3.54 / 2026-12-14（**发码端补齐「重签」：作废与再签发合成一个动作**——此前后台只有两条路：去台账详情里单张作废，或勾「强制签发」再签一张新的；后者只签不作废，于是同一台机器越攒越多张 active 码（我们自己台账里就有两张同 MAC 同时 active，客服既不敢删也不知道让客户填哪张）。现在三处一起补：①**发码页**勾「强制签发」后出现子选项「同时作废该机现有有效码」（默认勾选），签发即作废旧码，结果里列出被作废的序列号；②**台账每行新增「重签」**，弹窗预填剩余天数、功能位、使用人与单位，提交后该机所有有效码作废并按新条件签发，旧记录保留为「已作废」、新码挂 `parent_id` 链接；③**新增 `POST /api/entries/{id}/reissue`**（指针字段区分未传与传空，重签默认沿用剩余有效期，永久码保持永久）。只有「重复码」报错时才提示重签还不够——那等于让用户先撞墙再回头，所以把入口前置到行内。）；**v3.53 / 2026-12-14（**签发端补齐九个功能位，并写清「改授权要重启」**——授权管理界面此前硬编码四项（kb/chat/ocr/office），即使客户端 v3.50 已支持 agent/mcp/datasource/automation/browser，签发页也勾不出来；现在签发页、列表与详情统一展示九项，与 `license.AllFeatures` 同序。顺带确认了一条容易踩的时序：路由与能力清单在**启动时**按当时快照装配（`applyLicenseUnlocks` 只在 `NewRouter` 里调一次），所以**换码必须重启客户端**才能看到新入口，导入接口本身不会热更新路由。旧码（v3.50 之前签发、功能列表里没有新位）不会因为升级客户端而自动获得新能力，必须重签。分发用的授权管理 .app 必须用 v3.53 之后的构建，12-11 之前打的包不带新勾选项。）；**v3.52 / 2026-12-14（**v3.52 收齐后三项：数据源、定时自动化、本机浏览器**——`datasource`/`automation`/`browser` 三个授权位对应能力全部接通。数据源此前只有路由可开，现在补上「能力键 + 入口」：新增 `settings.datasource` 与 `settings.automation` 两个能力位（前后端键表同步，`TestDeploymentCapabilityKeysMatchFrontend` 钉住顺序），知识库编辑器里的「数据源」分组与 `/automations` 路由都由能力位决定是否出现——没有授权位时不是「点进去 404」，而是入口根本不渲染。更要紧的是**无人值守路径的收紧**：数据源同步与自动化任务都跑在后台 cron 里，HTTP 闸门管不到，现在两处调度器在每轮 tick 前都查 `licenser.FeatureGranted`，授权过期降级后不再认领到期任务、不再为历史配置起 cron；本机浏览器工具在上一版已按位摘除。前端另修三处陈旧类型：`ModelConfig.type` 补 `TTS`、`ModelSettings` 的两个类型映射补齐 `tts`（v3.38 加类型时漏改，`vue-tsc` 一直报但 `vite build` 不检查所以没暴露）、目录同步页把 `WithStatus` 返回值当 `{data}` 取。**GraphRAG 仍不做**；五项全部默认关闭，未导入授权码时行为与 v3.49 一致）；**v3.51 / 2026-12-14（**v3.51 智能体与 MCP 按授权位开放，进程内工具同步收紧**——按「公共链路 → 自建智能体 → MCP → 数据源 → 自动化 → 本机浏览器」的顺序落地前两项：含 `agent` 位的授权码导入并重启后，「我的智能体」页面与 `/api/v1/agents` 路由同时出现（前端菜单本来由 `/system/capabilities` 驱动，不需要改一行前端）；含 `mcp` 位时 MCP 服务/端点/OAuth 三组路由与设置页一并放开。同时补上授权链此前的一个结构性缺口：**HTTP 闸门只挡接口，挡不住工具调用**——智能体在进程内直接调 MCP 与浏览器工具，于是「管理接口 403、对话照旧调外部服务」会同时成立。现在 `licenser` 维护一份进程内授权快照（`FeatureGranted`，由每次状态判定刷新），`session_agent_qa` 在装配每轮工具时按位收紧：无 `mcp` 位则 `MCPSelectionMode=none`、清空服务列表；无 `browser` 位则关掉本机浏览器。过期降级（readonly）因此对工具调用同样生效，最多滞后一个判定周期。未初始化授权服务的构建（非 OEM / 单测）默认放行，不制造额外约束。§5.15 的判定链与四条约束不变）；**v3.50 能力授权解锁：五项从编译期裁剪改为授权位决定**——v3.49 写的「明确不做」里，智能体管理 / MCP / 数据源同步 / 定时自动化 / 浏览器自动化五项在代码里一直完整存在，只是被 `FeatCut*` 编译期常量跳过注册，客户既不能买也不能开。现在判定链改成三段与：**编译期支持 && 授权位 && 前端 capabilities**——五项默认仍全关（没有授权码的机器行为与 v3.49 完全一致），导入含对应功能位的授权码并重启后，路由注册、能力清单、菜单入口同时打开；未授权与过期降级状态下请求统一 403 `feat_denied`，由闸门兜底而不是靠「路由没注册」。发码端勾选项自动跟上新功能位（`agent`/`mcp`/`datasource`/`automation`/`browser`）；旧版客户端会拒收含新功能位的码（fail-closed）。GraphRAG 仍不做。详见 §5.15）；**v3.49 明确不做清单与复审条件**——P1 最后一项。单机产品最大的风险不是功能少，而是「什么都想做」：编排平台、MCP、浏览器自动化、GraphRAG，每一项都能讲出客户场景，每一项都会把维护成本与信任边界同时放大三倍，而买单的人只关心「我的文件能不能被答对」。这一版把六件事写成**明确不做**，并给出「什么时候重新考虑」的三条量化门槛——写进文档不是为了限制开发，而是为了让销售在客户问「你们能不能接 MCP」时有一句不用现场编的答复。代码侧对应 `internal/router/router.go` 的 `FeatCut*` 常量（全部为 true），新增守卫测试把它们钉住：任何一项被翻回 false，先红测试再谈改文档。详见 §2.25）；（**v3.48 岗位专家包：让不会写提示词的人也能按岗位干活**——P1「不能按岗位预置专家」的落地。现场最常见的反馈不是「模型不强」，而是「我不知道该怎么让它按我们的规矩写」。写提示词这件事，使用者不该被要求会。现在内置三个岗位专家：**政策研究员**（每条结论落到文件名+条款号，原文没有就明说「未找到依据」，对比新旧版逐条列增删改）、**公文写作**（先确认文种/对象/时限，缺哪问哪，成稿按「标题→主送→正文→落款」写入工作区 `草稿/` 并回对话摘要）、**合同审阅**（逐条读，问题写成「条款号→原文→风险等级→建议改法」，专查六类常见缺失，结论只给「可签/修改后可签/不建议签」）。对话页顶栏多出一个「专家」下拉，选一次之后本会话每轮都按该岗位的提示与工具白名单执行，**不需要用户写一个字**；选择记在本机，切回「默认助手」随时退出。实现走 `config/builtin_agents.yaml` 的内置智能体机制（i18n 名称/说明/图标 + `system_prompt` + `allowed_tools` + 检索口径），新增岗位包只需在 YAML 加一段、**不改代码**；对外只开只读端点 `GET /api/v1/expert-packs`，提示词与工具白名单不下发——OEM 把智能体管理整组裁掉了（`FeatCutAgents=true`），但「按岗位干活」是产品能力而不是管理能力，所以这条路由不受裁剪开关影响。详见 §2.24）；（**v3.47 集中配置包：一次配好，导入到另外 29 台**——P1「单机无网络效应」的正面回应。单机产品的软肋是「30 个部门就是 30 个孤岛」，而客户真实的痛点是**部署**：模型 Base URL、Key、嵌入维度、并发、SSRF 白名单，每台都要重敲一遍，30 台三天，还必然抄错几台。现在设置页多出「配置包」一页：**导出**把本机模型清单（含 Base URL、类型、维度、并发等非敏感参数）与三项白名单运维设置（`ssrf.whitelist`/`model.max_concurrency`/`conversation.max_answer_tokens`）打成一份 JSON；**默认不含任何密钥**，勾选「包含 API Key」后必须设 ≥8 位口令，凭证以 scrypt(N=2^15)+AES-256-GCM 加密进 `secrets` 段，口令只在一次请求里参与计算、不落盘不写日志。**导入**分两步：先「预览」拉 dry-run 报告（每个模型/设置将 create / update / unchanged / skipped，以及告警），确认后才「应用」——现场不会因为点错把好配置覆盖掉。合并规则刻意保守：按「类型 + 名称」匹配，**包里空着的字段不覆盖本机**（只补本机为空的 API Key，不动已经自测通的 Base URL），内置模型与受管模型一律跳过；设置只白名单三项，非法值只记告警不中断导入。端点 `POST /api/v1/settings-bundle/export|import`，均 Admin+（导出带密钥等于交出可用凭据，导入等于一次批量改配置）。详见 §2.23）；（**v3.46 Windows 敢装：只读命令白名单、真机回归表、签名安装包**——P1 清单第二项落地。此前 Windows 上有两处「看起来能用、实际不敢装」：①主机命令执行在 Windows 上是**显式不可用**——`winhost.New()` 直接返回 `ErrUnsupportedPlatform`，模型调 `shell_exec` 得到一句「需要远端沙箱」，于是「让助手看看这个目录里有什么」这类最基础的操作在 Windows 客户机上全灭；②交付物没有任何签名与自查凭据，客户装完只能问「这个包是不是你们的」。现在两处都补上，且**不假装 Windows 有 Seatbelt**：命令面收窄为只读 PowerShell 白名单（`Get-ChildItem`/`Get-Content`/`Select-String`/`Test-Path`/`Get-FileHash`/`Get-Date` 等与若干别名），**不允许**管道、重定向、分号、反引号、子表达式 `${}`、绝对路径、`..` 穿越与 `\` 网络路径；写操作动词（`Remove-Item`/`Set-Content`/`New-Item`/`Copy-Item`/`Invoke-*`/`Start-Process` 等）与 `cmd.exe`/`powershell`/`pwsh`/`python`/`node` 等入口一律 `ErrDeniedToken`；命令不拼接进 `cmd /c` 字符串，而是作为 PowerShell argv 末位下发，`-NoProfile -NonInteractive -ExecutionPolicy Bypass -OutputFormat Text`，子进程环境变量脱敏（只留 PATH/SystemRoot/TEMP/USERPROFILE 等启动必需项），窗口隐藏，超时杀整棵进程树；PowerShell 不存在时明确报「powershell.exe not found」而不是静默降级。平台层新增 `shellArgv()` 构建标签分流：Windows 走 PowerShell，其余仍走 `bash --noprofile --norc`，`Run`/`Start` 两条路径共用同一套筛选。②签名与自查：`package-windows.ps1` 新增 `-SignCertPath`（pfx）/`-SignCertThumbprint`/`SignCertSubject` 三条签名入口，密码只从 `WIN_SIGN_PFX_PASSWORD` 读（不进命令行、不进日志），**先签 exe 再打安装包**（安装包里封的就是签名后的主程序），签完回读 `Get-AuthenticodeSignature` 打印发布者与 Valid/NotSigned，并输出 `SHA256SUMS.txt`（安装包与主程序哈希，客户可自证字节未变）；不传证书时明确打印「跳过签名（SmartScreen 会提示未知发布者）」而不是假装签过。③真机回归表：新增 `docs/windows-regression-checklist.md`，7 组 43 条（安装启动/授权/知识库与目录同步/受限命令执行/模型对话/预览导出/窗口快捷键），明确环境矩阵（1809～23H2、普通用户、中文用户名、纯内网、管控机器、非系统盘）、每条判定的「通过/失败/阻塞」口径、失败取证路径（`logs/launcher.log`、`logs/boot.log`、诊断 exe、manifest），并给出 15 条**硬门槛**（任一失败不出包）。Windows 产物仍需 Windows+UCRT64 构建（v3.19 结论不变），本机只验证了策略层跨平台测试与 PowerShell 脚本语法）；（**v3.45 目录增量同步：知识从「手工上传」变成「绑个目录自己长**——P1「知识进不来、更新不了」的第一刀。单机产品里客户的知识源头不是浏览器上传框，而是共享盘或项目目录：每周几十份新文件，靠人一份份拖进来，等于让使用者当人肉同步器。现在知识库设置多出「目录同步」：填绝对路径或点「浏览…」走系统目录选择，绑定即后台扫一次；文件变动由 fsnotify 触发 2 秒防抖扫描，另有每 10 分钟的整目录兜底扫描（网络盘、事件丢失、关机期间的变化靠它收口），也可随时点「立即扫描」。关键在判定而不是遍历：内容哈希（sha256）是身份，路径只是位置——所以**改名不会重复入库**（只把索引指向既有文档，不重新解析），**删除是可撤销的**（路径消失先登记、等改名认领完才软删，索引行保留，文件回来同内容立即复活）；同一份内容出现在两个目录时，识别为「已存在」并复用既有条目，而不是让第二次导入失败后每次扫描都重试。导入复用 `CreateKnowledgeFromFile`（channel=dirsync，metadata 带 `source_path`/`content_hash`/`folder_path`），所以解析、分块、嵌入、失败重试全套既有逻辑都生效，扫描器只负责「决定哪些文件该入库」。边界写清楚：只读用户文件（不写、不删、不改 mtime）；链接不跟（`os.ModeSymlink` 直接跳过，防环也防绕出目录）；只入库白名单扩展名（PDF/Office/文本/Markdown/CSV/HTML/JSON/常见图片/EPUB/RTF），其它类型直接忽略；单文件 ≤200 MiB、单次扫描 ≤20000 个文件（超了整次扫描报错并提示拆子目录，不静默截断）；`.git`/`node_modules`/`dist`/`__pycache__` 等依赖与缓存目录不递归；网络盘不保证 fsnotify 事件，靠 10 分钟兜底扫描补上延迟；绑定/扫描需库级写权限。详见 §2.21）；（**v3.44 效果可证明：知识库自带「检索质量评测」，首答路径自带埋点**——P0 清单里「客户问『你怎么证明效果』我们只能讲原理」这一项落地。评测集不调生成模型：每个问题跑一次 `HybridSearch`，只回答「gold 片段有没有进 top-k、排第几」，所以 20 题只花 20 次检索、结果可复现，命中率与 MRR 能在 POC 现场当场算出来；判分三条规则按优先级固定为 gold 片段 id → gold 知识库 id → 标准答案文本包含。入口在知识库「管理」分组下的「检索评测」：录入/导入问题集（整表替换）、选 top-k（3/5/10）、点「开始评测」后异步逐题检索（同库已有运行中任务会被拒），结果落 `knowledge_eval_runs/items` 两张表，页面显示命中率、MRR、逐题排名与「实际检索到」，并可导出带 BOM 的 UTF-8 CSV 交付给客户。第二块是首答埋点：`first_run_events` 只记安装维度的事件流（向导开始/每屏/测试连接/建模型/建示例库/完成/跳过/第一次提问），不收问题、不收文档、不收 Key，`install_id` 是前端随机 UUID；`GET /api/v1/first-run/summary`（Admin）给出近 30 天安装数、向导完成/跳过、首答中位数与 P90、以及**按最后停留屏归因的 step_drops**——「卡在哪一屏」从此是数据而不是印象。详见 §2.20）；（**v3.43 首启向导：把「装完到第一个带引用的答案」压成三屏**——此前新机器要依次经过「登录/绑码 → 设置 → 模型管理 → 建知识库 → 上传文档 → 回对话页 → 选项目 → 提问」七步，客户现场第一次演示多半卡在「模型配置成功但不知道下一步」或「模型名手抄错，首次提问才 400」。现在本机没有任何模型配置时，落地页自动换成 `/welcome` 三屏向导：①**连接模型**——四个厂商模板（自定义 OpenAI 兼容 / DeepSeek / 阿里百炼 / 硅基流动）预填 Base URL，填 Key 后「测试连接」直接调 `POST /api/v1/models/discover` 让上游报出模型清单，对话模型与嵌入模型从下拉里点选（也可手填），Key 只在建模型时提交一次；嵌入模型建好后立刻用 `POST /api/v1/models/:id/debug` 探测真实向量维度并 `PUT` 回写，避免「配好了、首次检索才报维度不匹配」。②**工作目录 + 示例知识库**——调系统目录选择框建项目，再一键建「示例知识库」并上传随前端生成的 `features.txt`（产品定位/授权/知识库/常见问题四段），保证第一问能命中并给出引用。③**第一个问题**——默认预填「授权过期后还能继续使用吗？」，发送后自动带上示例知识库。跳过入口常驻；判定只看「本机有无模型」，老机器升级不会被拦一次，探测失败一律放行（向导是引路不是门禁）。详见 §2.19**）；（**v3.42 授权口径对齐：按库数卖的授权真的会拦、过期降级不再自相矛盾**——此前 §5.2 里写的 `lim.kb`/`lim.seat` 只解析不执行（全仓库除了载荷定义没有任何引用），等于合同上写了「最多 5 个知识库」，产品实际上不限；同时只读期只拦 `office`，用户照样能 OCR 解析新扫描件、能新建知识库，和状态页写的「只读」互相打脸。四项一起改：①**库数上限执行**——授权闸门放行后把 `lim` 塞进请求上下文，`knowledgeBaseService.CreateKnowledgeBase` 在写库前按租户计数，`已用 ≥ 上限` 返回 `400 / code=2500`「当前授权最多允许创建 N 个知识库，已达上限；如需扩容请联系发码方」，软删除的库不占额度（删掉再建不白占），`0` 仍是「不限」（老码行为不变）；②**席位不再冒充配额**——`lim.seat` 改为保留字段，签发端不再写入，客户端读到 `>1` 只打一条 warn，不再假装能限制并发登录；③**只读期补拦 OCR 与新建**——闸门从 `Gate(path)` 升级为 `GateFor(method, path)`：`/knowledge/ocr`、`/knowledge/image` 在只读期关掉；`POST /knowledge-bases` 及其 `/copy`、`/duplicate` 后缀一律拒（检索用的 `POST /knowledge-bases/{id}/hybrid-search` 不受影响，这正是当初只按路径判断会出事的地方）；④**发码端与 CLI 同步**——发码表单新增「知识库上限（0 = 不限）」，批量发码继承同一字段，台账显示「≤N 库」，`lic issue -max-kb` 支持脚本签发；前端在只读期点「新建知识库」直接给续期提示而不是等 403。详见 §5.14**）；（**v3.41 TTS 音色可配置 + 实测结论**：阿里云 token-plan 网关（`token-plan.cn-beijing.maas.aliyuncs.com`）**不代理任何 `/audio/speech` 路径**——`/compatible-mode/v1/audio/speech`、`/v1/audio/speech`、`/audio/speech`、原生 `/api/v1/services/aigc/…` 全部 400 `InvalidParameter: url error`；它只提供 `qwen-audio-3.0-tts-plus` 等三个音频模型，且合成的入口是 `/compatible-mode/v1/chat/completions`，不带音色或带任意常见音色名一律 400 `Request voice is invalid!`，说明音色必须是该套餐控制台分配的音色 ID。因此 TTS 客户端现在从模型 `extra_config.voice` 读取音色（请求级 voice 优先），并把这个特定错误翻成「网关拒绝了音色」的提示**；**v3.40 修 TTS 合成地址的重复 `/v1`**：`openaitts` 原先一律 `baseURL + "/v1/audio/speech"`，而阿里云百炼给的 Base URL 已经带 `/compatible-mode/v1`，拼出来是 `.../compatible-mode/v1/v1/audio/speech`，DashScope 对该路径回 400 `InvalidParameter: url error, please check url`。改为 `speechURL(baseURL)`——末尾已是 `/v1` 或 `/v1beta` 时只拼 `/audio/speech`，否则才补 `/v1`，并补 `TestSpeechURLKeepsVendorVersionSegment` 六个用例**；**v3.39 补上 TTS 的「测试连接」**：v3.38 加了类型，但编辑弹窗里的「测试连接」走的是另一套开关，`case 'tts'` 缺失时落进 `default`，直接提示「不支持的模型类型」——这正是保存前点测试报的错，和 v3.38 修的 `/models/:id/debug` 不是同一条路径。现在新增 `POST /api/v1/initialization/tts/check`：用 `buildTestModel` 造临时模型，`openaitts.Client` 合成「你好，这是一段语音合成测试。」，成功回报格式与字节数，失败按 401/403/超时/404/连不上/模型不存在分档给原因。前端 `checkTTSModel` + 编辑弹窗 `case 'tts'` 接线。详见 §2.18**；**v3.38 TTS 成为可选模型类型**：此前 TTS 只在后端有常量，模型管理页没有这个类型，用户只能把 TTS 端点加成「语音(ASR)」，于是点「模型测试」走的是 `/audio/transcriptions`，对只有 `/audio/speech` 的网关必然 404。现在模型管理的类型列表、类型徽章、编辑弹窗、模型测试抽屉都加了 TTS：编辑时与 ASR 共用占位提示；`POST /models/:id/debug` 新增 TTS 分支，用 `openaitts.Client` 合成一句示例（输入为空时用「你好，这是一段语音合成测试。」），返回文本、格式、字节数与时长，不回传音频本身。详见 §2.18**；**v3.37 TTS 集成真实服务调用**：`StreamSynthesis` 不再返回占位符错误，改为从 `ctx.Value(types.TenantInfoContextKey)` 取 tenant，按 `model_id` 或自动找第一个 `ModelTypeTTS` 模型，用 `openaitts.NewClient` 创建客户端并行调用 `Synthesize`，成功则 base64 编码音频通过 SSE 推送；前端 `useStreamingTTS` 支持 `modelId` 选项透传到后端。详见 §2.18**；**v3.36 消息气泡支持流式朗读**：助手消息右侧新增朗读按钮，点击后后端按句子边界把文本切成 ≤300 字符的块，并行（最多 3 块）调 OpenAI 兼容的 `/v1/audio/speech` 合成音频，通过 SSE 推送到前端，前端用 Web Audio API 按顺序缓冲播放，边收边播；朗读过程中按钮变暂停图标，可暂停/恢复/停止；合成前先去掉 Markdown 格式（代码块/加粗/链接/标题/引用），避免把标记符念出来；文本超长（>10000 字符）时拒合成并提示用户。详见 §2.18**；**v3.35 长文档先给目录再跳读**：v3.34 把单页放大到 12000 字符只是把翻页次数减半，根子在于模型「不知道该跳到哪一页」——181 个分块的文档，它只能从头往下翻。现在 `read_document` 在首次按序读取（`offset=0`、无 query、文档超过 20 个分块）时先返回 `<outline>` 章节骨架：连续同标题的分块折叠成一段，写成 `- 2 授权范围 (chunks 15-29, read with offset=15)`，模型可以直接按 `offset` 或 `id=chunk://N` 跳到相关章节，只需几轮就能定位并作答，而不是 46 轮翻完整篇。骨架最多 40 行 / 2400 字符，超出的段落改为「还有 N 段，用 query 定位」，避免骨架自己变成新的上下文负担。详见 §2.17**；**v3.34 大文档不再被逐页啃完**：v3.33 之后那轮（47 轮、6 分 45 秒）压缩只剩 1 次（28 秒），说明压缩的病治好了；但时间换了个地方花——模型在读一篇 181 个分块的文档，每轮读 13 个分块（`offset 20 → 33 → 46 …`），47 轮里 46 轮都是 `read_document`，每轮 prompt 约 21.5k token、completion 只有 39 token，即**每轮 7–8 秒基本都花在重新 prefill 这 21.5k 上**（`cache_read=0`，网关没开前缀缓存），整轮 371 秒里 93% 是 prefill。两个改动：单页预算 6000 → 12000 字符（同规模文档的翻页轮次直接减半），并在每页输出末尾追加 `<reading_note>`：告诉模型已读到第几块、逐页读完整篇每页都要多付一次全量 prefill，问的是主题就用 `query` 直接跳、读到的内容够答就现在作答。详见 §2.16**；**v3.33 压缩不再「思考」，重复调用不再重跑**：v3.32 之后现场又跑了两轮（第一轮 50 次工具调用、10m14s；「继续」那轮 24 轮、14 分钟仍未答完）。日志指向两个新事实：①**压缩本身开着思考**——每次压缩 2 次 LLM 调用，每次 55 秒里有 50 秒在写 reasoning（`First reasoning chunk … preview="We"`），7 次压缩共 14 次调用、约 727 秒，占总时长 83%；②**模型在做同一次检索**——50 轮全是 `read_document`，正文 0 字符，参数几乎相同（`query=7.1/7.3/7.4`），工具一直回「无匹配」，模型一直重试。两处一起改：压缩请求显式关掉思考（`Thinking: false`，摘要只需转写不需要推理），冷却从 3 轮延长到 6 轮；新增重复调用守卫（同一工具 + 完全相同的参数，第 3 次重复开始不再执行、改为回一条「已用同样参数调用过 N 次，结果不会变，请换参数、整篇阅读或直接作答」的说明，第 6 次起改为「停止调用工具，立刻作答」；只统计成功返回的调用，失败调用的既有重试与转向逻辑保持不变）。详见 §2.15**；**v3.32 压缩放在该放的位置，作答不再把工具调用当正文**：v3.31 之后现场再测，一个 6 次工具调用的问题仍用了 7 分 55 秒——日志拆开看，三次压缩合计 **432 秒（占 91%）**，而模型推理只有约 14 秒；更糟的是最终回答的正文是 `<tool_call><function=read_document>…`，前端把它渲染成一行「936062c9-… 100 66」，用户看到的是「跑完了但什么都没有」。四处一起改：①**中间轮次不再预留整份作答预算**——阈值算出来是 `window 32768 − reserved 20480 = 12288`，即一个 32k 模型只有 12k 给历史，3k 的保留窗口之外几乎每轮工具结果都会把它顶过去；现在 ReAct 轮次的输出预算封顶 4096（一轮只需要写一次工具调用或一句思考），预留下限由 16384 托底，阈值回到 `32768 − 16384 = 16384`。②**先裁剪再摘要**：超阈值先裁过大的工具结果（零生成成本），裁完仍超才付费摘要。③**压缩单次化**：摘要本来 4 次调用（历史 + 分轮前缀，各自因撞上 1024 token 上限被判「不完整」再重试一次），现在接受「被上限截断但仍够长」的摘要（≥200 字符），并把小分轮前缀（≤1500 token）改为直接存档——多数压缩只剩 1 次调用。④**作答文本净化**：最终作答请求不带 tools 且 `ToolChoice: none`，模型仍习惯性把工具调用当正文吐出；现在在流头部做探测，命中 `<tool_call` / `<function=` 等形状即整段丢弃，并补一条诚实说明（「本轮已执行 N 步，需要更完整内容可回复继续」），不再把 URI 与参数当答案。详见 §2.14**；**v3.31 一次 13 分钟的问答被拆开看，90% 的时间花在「上下文压缩」上**：现场同一问题跑了 6 轮工具、5 次工具调用，总共 786 秒，其中 7 次压缩调用占约 709 秒、正常推理只有 75 秒、工具执行 0.6 秒。三个原因叠加：①估算比 provider 实测低 40% 以上，压缩按估值判定超阈值，压完又立刻被下一次工具结果顶回去，于是每轮都压；②每次压缩本身就是一次最长 3000 token 的长文本生成，而该网关实测约 18 token/s（2654 token 用了 144 秒）；③`read_document` 每次回 20k 字符，同一篇文档还被反复读了三遍。现在三处一起改：**压缩降频**——阈值压缩成功后冷却 3 轮，冷却期内只做「裁剪过大的工具结果」（零生成成本），并把「压出太少（<10%）就不再压」的门槛从 5% 提到 10%，溢出修复不受冷却限制；**摘要瘦身**——单次摘要上限从「训练预算」压到 1024 token（下限 512），摘要只保留用户要求与未完成事项，近期历史仍由保留窗口原文承担；**工具结果截断**——单页 `read_document` 上限 6000 字符（超了给 `next_offset` 继续读），同一会话重复读同一页改为返回指针而不是再发一遍 20k 字符。详见 §2.13**；**v3.30 回答不再空白，且工具跑完后不再「只剩步骤没有结论」**：v3.29 之后现场又报「思考过程提示完成，但没有输出任何结果」。日志给出两条独立故障：①最终作答请求被上游拒成 `400 System message must be at the beginning` —— OpenAI 兼容层把每次请求的运行时提示（`RuntimeNotice`）当成**独立 system 消息追加在消息数组末尾**，严格网关（vLLM + Qwen）只允许 system 出现在第 0 条，于是整轮作答直接失败；现在提示折叠进首条 system 指令（无 system 时补在第 0 条），多模态 `parts` 形态同样追加成 text 片段。②学到 32768 窗口后，重试又发 `16384` 输出预算 —— 预算按「估算输入」算，而估算对中文历史与工具输出系统性偏低，provider 已在拒绝里明说「prompt contains at least 16385 input tokens」，代码却没用这个数；现在把 provider 报的输入 token 记为本轮下限（`recordOverflowSizing`），预算按 `窗口 − max(估算, 上报值) − 4096` 收敛，压缩把历史明显缩小后自动撤掉该下限。另补出口：整轮失败且从未流出任何回答文本时，服务层补发一条诚实的兜底回答（说明原因、保留上方检索步骤、建议重试或换更大窗口的模型），不再出现「有步骤、无回答、刷新后空白」的哑状态。详见 §2.12**；**v3.29 小窗口模型不再「一问就 400」：现场用 32k 上下文的 `srit-qwen3.6-35B-A3B`，全新对话里问一句「关于 ADI-PIA 协议具体有什么作用？」直接被上游拒绝——`This model's maximum context length is 32768 tokens. However, you requested 24576 output tokens and your prompt contains at least 8193 input tokens`。根因不是知识库检索太长，而是**输出预算与上下文窗口各算各的**：智能推理模式的每轮预算默认 24576（给长报告与写文件留的），窗口取模型行的 `context_window`，而远程自定义模型的这一列默认是 0，于是回落到假设值 200000 —— 32k 的模型被当成 200k 用，压缩永远不触发，第一次调用就把 24k 输出预算写进请求。现在三处一起改：①每轮输出预算除受模型 `max_output_tokens` 约束外，再受「窗口的一半」约束（32k → 16384，200k → 仍是 24576，兜底 1024 防止极小窗口把预算压成碎片）；②上游若在拒绝文案里报了窗口（`maximum context length is N`），`compaction.ParseContextWindow` 解析出 N，本轮立即把窗口改小、压缩预留随之下调，然后重试一次——这一轮用户能直接拿到答案，而不是先看到一次红色报错；③跑完把 N 写回模型行的 `context_window`（只写更小的值，不覆盖运维显式配置），下次对话一开始就按真实窗口规划。详见 §2.11**；**v3.28 嵌入模型可切换，代价是索引作废与显式重建**：此前知识库有文件后 `embedding_model_id` 一律 400 拒改，想换模型只能新建库重传。现在改为「破坏性但可控」：请求需带 `allow_embedding_model_change=true` 才放行；切换成功后按文档类型删掉旧向量与分块、把每条文档置为新状态 `unparsed`、并把 `embedding_model_id` 一并写新，任一步失败则模型回滚（不留「写着新模型、向量还是旧的」的哑状态）；`unparsed` 不在 housekeeping 扫描范围内，所以不会被 2 小时超时误判失败。重建不自动跑：保存后弹一次「现在/稍后」，知识库页顶部常驻「N 个文档等待重建」横幅与一键重建（二次确认，确认后走既有 `rebuild-index`，卡片置回 pending 由列表轮询接管，计数归零横幅消失）。详见 §2.10**）；**v3.27 内网模型网关放行有了界面：v3.26 的「获取模型列表」在内网地址上直接撞 SSRF 防护——`outbound request blocked by SSRF policy: direct IP address access is not allowed`，而白名单唯一的入口是 v2.8 起就隐藏的「系统设置」，现场只能去改启动脚本的环境变量。现在设置页多出「网络访问」一页（数据与扩展分组，Admin+）：用标签编辑放行名单，保存即生效（后端 PUT 后立刻 `SetSSRFWhitelistFromRaw`，不重启），支持 `域名` / `*.域名` / `CIDR` / 裸 IP 四种写法；同时在添加模型的对话框里，一旦探测被策略拦下，不再只弹一行红字，而是问「是否放行 <host> 并重试」——确认后写入名单并立即重试探测。内网与本机地址默认不放行是**防恶意链接把请求引向内网**的护栏，所以白名单页把「放行后该主机跳过内网检查」的风险写在页面上，并只对 Admin 开放**）；**v3.26 模型名称自动发现：添加远程模型时，填好 Base URL 与 API Key 即可让上游自己报出模型清单，点选即填——此前只能手工抄模型名，抄错要等到第一次调用才暴露。后端新增 `POST /api/v1/models/discover`，与推理共用同一条 SSRF 安全通道（API Key 不经浏览器直发第三方），自动补 `https://`、剥掉误粘进来的 `/chat/completions` 尾巴，并在 `<base>/models` 返回 404/405 时回退到 `<base>/v1/models`；编辑态不传明文 Key，改用 `model_id` 由后端取已存凭据。错误按原因分档（凭据被拒 / 无 `/models` 路由 / 上游 5xx / SSRF 白名单未放行），不再只有一句「请求失败」。详见 §2.8**；**v3.25 Windows 补启动器，把「双击没反应」变成「带错误码的失败」**：现场是装了第三方安全软件/企业终端管控的机器——52.6 MB 安装包能落盘、快捷方式能建，但 242 MB 主程序一被拉起就无声消失，`%APPDATA%\国研智研体\logs\` 连目录都没有。这在定义上就说明**进程从未被创建**：主程序的第一行日志在 `main()` 里，进程没起来，任何进程内日志都不可能写出来。所以取证手段不能放在被取证对象里——新增 `cmd/wklaunch`（纯 Go、`CGO_ENABLED=0`、GUI 子系统、约 2 MB、导入表只有 `kernel32.dll`），安装后快捷方式指向它：它先写 `logs\launcher.log`，再 `CreateProcess` 拉起主程序；拉起失败时把 Win32 错误码翻译成人话（225 被安全软件阻止 / 5 拒绝访问 / 1260 组策略禁止 / 740 需提权…）落盘并弹原生对话框。退出码只在崩溃类（`>=0xC0000000`）才弹窗，普通关闭静默——否则用户会学会无视弹窗，取证手段反而失效。同批补三件配套：CI 缺启动器直接失败并校验 PE 头是 `amd64/GUI`；交付批次附最小探针 `国研智研体-诊断.exe`（不依赖业务代码，专门回答「这台机器能不能跑我们的产物」）；流水线生成 `manifest.json` + `SHA256SUMS.txt`（版本/提交/构建时间/安装目录/入口文件名/四个哈希），让「这个包是哪次构建」不必再问人。签名仍不是前提：未签名程序在 Windows 上可以正常运行，签名只提高通过率；验收基线是**可白名单化 + 可自证**；**v3.24 Windows 修「双击没反应」：状态目录改到 `%APPDATA%\\国研智研体`（不再写只读的安装目录）、补 Windows 日志与启动日志 `logs/boot.log`、`wails.Run` 失败时弹窗、非 macOS 平台改用系统配置目录；安装包顺带装 WebView2**；**v3.23 Windows 交付物补齐运行时：上一版 exe 的动态导入表里带 `libstdc++-6.dll` / `libgcc_s_seh-1.dll`，在没装 MinGW 的客户机上双击就弹「由于找不到 libstdc++-6.dll，无法继续执行代码」——这是 MinGW 默认动态链接 C++ 运行时的结果。现在 Windows 目标改为**全静态链接**（`CGO_LDFLAGS` 追加 `-static -static-libgcc -static-libstdc++`），实测 exe 的导入表只剩系统 UCRT 的 `api-ms-win-crt-*` 与 `kernel32/ntdll`；同时安装目录兜底附带三个 MinGW 运行时 DLL，就算换工具链也不会再出现这个弹窗。同一轮还修了安装包文件名的编码问题：NSIS 在 `Unicode true` 下按 UTF-8 **BOM** 识别脚本，PowerShell 7 的 `-Encoding UTF8` 不写 BOM，导致 `OutFile` 里的中文被当 ANSI 读、产物名变成乱码且 `Test-Path` 匹配不到自己；现改为显式写带 BOM 的 UTF-8**；**v3.22 Windows 端首次出包并跑通 CI：`desktop-windows.yml` 在 windows-latest + MSYS2 UCRT64 上从第 19 次运行起稳定产出三件套（`国研智研体.exe` 230MB、自研 NSIS 安装包 52MB、wails 自带安装包 69MB），本轮踩掉的坑都已固化进脚本：`wails build` 必须加 `-skipembedcreate`（它内部用 `packages.Load("./...")` 做类型检查，不看 `-tags` 也不带目标平台 cgo 环境，会误报 `package "…/neo4j" without types was imported`）、`sqlite3.h` 垫片的 `-I` 路径要经 `cygpath -m` 转成 `D:/…`（MinGW gcc 不认 `/d/…`）、`go list` 在空缓存 runner 上要先 `go mod download`、vite 需 `NODE_OPTIONS=--max-old-space-size=6144`、`wails -o` 不自动补 `.exe` 且改名必须在 `popd` 之后、NSIS 的 `OutFile` 必须是绝对路径（相对路径会落进 staging 随后被 `Remove-Item $stage` 一起删掉，表现为「编译成功但没有安装包」）、`choco` 装的 `makensis` 要手动加进 `PATH`。**Windows 侧禁用 DuckDB**（`-tags noduckdb`）：duckdb 官方 Windows 静态库是用 clang 模拟 TLS 编的，引用 `__emutls_v._ZSt11__once_call` 等控制块，而 MSYS2 UCRT64 的 GCC 16 用原生 TLS、`libgcc` 也不带 emutls 运行时，这个符号无论怎么补链接参数都对不上（clang 重编、`--whole-archive`、compiler-rt 三条路都试过）；代价是 Windows 版没有对话内 Excel 数据分析与 xlsx 表格摄取，其余功能一致（§8.2 能力边界）**；**v3.21 客户端补齐系统快捷键：v3.20 只修了发码端的原生窗口，主客户端（Wails 壳）同样是「⌘M / ⌘W 按了没反应」——Wails 默认只装配 App 与 Edit 两段菜单，`View` 是自己加的、`Window` 从来就没有，于是这两个按键在 `NSApp.mainMenu` 里没有对应 keyEquivalent，一个 action 都派发不出去（`⌘Q` 有菜单项所以正常）。现在补 `Window` 菜单：Minimize ⌘M（`runtime.WindowMinimise`）/ Zoom（在最大化与还原间切换）/ Close Window ⌘W；并把 Quit 与 Close Window 收敛到同一条收尾路径（先停后端再退出，另加 6 秒看门狗——桌面端正常收尾要等 drain/cleanup 预算，某一环卡住时用户看到的就是「按了没反应」）。⌘W 走退出而不是只关窗，是因为本应用单窗口、无托盘，窗口关掉后进程留在后台等于隐形僵尸。实测踩坑：验证快捷键不能用 AppleScript 的 `keystroke "w"`（它按「字符」走输入法层，菜单 keyEquivalent 匹配不到，会误判成快捷键失效），必须用 `key code 13 using command down` 这类按键码派发**）；**v3.20 发码端原生窗口补上系统菜单：v3.13 交付时窗口里 ⌘Q / ⌘W / ⌘M 全无反应——根因不是窗口漏听键盘，而是 macOS 的快捷键由 NSApplication 拿到按键后去 `NSApp.mainMenu` 里找匹配的 keyEquivalent、找到了才把 action 发出去，而 `webview_go` 只创建窗口、不创建菜单，那一层根本没有东西可匹配；同一个缺席还让 WKWebView 输入框拿不到 ⌘C / ⌘V。新增 `cmd/licadmin/native_menu_darwin.go`（cgo + `-framework Cocoa`，构建标签 `licadmin_native && darwin`）装三段菜单：应用（关于 / 隐藏 ⌘H / 隐藏其他 ⌥⌘H / 显示全部 / 退出 ⌘Q）、编辑（撤销 ⌘Z / 重做 ⇧⌘Z / 剪切 ⌘X / 拷贝 ⌘C / 粘贴 ⌘V / 全选 ⌘A，target 为 nil 走响应链交给第一响应者）、窗口（最小化 ⌘M / 缩放 / 关闭窗口 ⌘W）。两个容易被「优化」掉的细节：①⌘Q 走「关窗」而不是 `[NSApp terminate]`，关窗让 `Run()` 返回，`runAppMode` 里停监听、关库的那条正常收尾路径才跑得到（关不掉时 400ms 后兜底 terminate）；②装完当场递归回查 `NSApp.mainMenu`，启动日志打印「已安装系统菜单 N 项…快捷键回查：⌘Q ⌘W ⌘M ⌘C ⌘V」——「装上了」和「系统认得」是两件事。验证用 AppKit 自己的派发入口 `-[NSMenu performKeyEquivalent:]` 合成一次 ⌘M：先断言事件被菜单认领，再断言窗口 `isMiniaturized` 为真；自检代码由 `licadmin_menu_selftest` 标签隔离，交付包不含**）；**v3.19 写死 Windows 工具链约束并实测「从 macOS/Linux 交叉编译不可行」：在 Linux 容器里跑同一套脚本，先是容器 OOM（加 `GOFLAGS=-p=2` 后通过编译），再用 Debian 的 MSVCRT/win32 MinGW 链接时报 `undefined reference to pthread_mutex_*`（duckdb 预编译库按 winpthreads 编），换 `gcc-mingw-w64-x86-64-posix` 解决 pthread 后又因 UCRT/libstdc++ ABI 报 `__stdio_common_vsnprintf_s`、`__imp___timezone`、`std::basic_streambuf<...>::seekpos(std::fpos<_Mbstatet>, ...)` 未定义；换 zig 只会带 libc++（duckdb 要 GNU libstdc++）。结论：**Windows 产物必须在 Windows + UCRT64 上构建**。`scripts/oem-build-lite.sh` 现在会识别 Windows 宿主（MINGW/MSYS/CYGWIN）直接用 `gcc`/`g++` 并要求 UCRT64（此前硬编码 `x86_64-w64-mingw32-*` 前缀，原生 Windows 上没有这个名字）；CI workflow 改用 `msys2/setup-msys2` 的 `UCRT64` 工具链，并加 `gcc -dM -E` 检查 `_UCRT` 的硬性把关。另确认 CI 无法从本机推送：`origin` 指向上游 `Tencent/WeKnora`（无写权限），本机无 `gh`、无 SSH key、无 GitHub 凭据**）；**v3.18 授权信任链整改：打包脚本原先优先读「发码端运行目录」里的 `public.key`，而发码端换过一次数据目录、并在私钥缺失时**静默新生成了密钥对**——于是同一天打出的客户端悄悄换了公钥，历史授权码在客户端上全部变成「授权码无效或已被篡改」；同时回滚水位（`MaxExpSeen`）把新签的短期码也拦死，页面同时显示两条互斥提示。整改六项：①公钥升级为**版本库资产** `config/license/public.key`，打包脚本只认它，缺失即失败（内部构建须显式 `LICENSE_ALLOW_UNSIGNED=1`），并与发码端当前公钥做 KID 交叉校验，不一致同样失败；②回滚水位只在**现存授权码仍能验签**时生效，换钥后旧水位自动作废；③载荷新增 `rst` 复位位，仅持私钥方可签发「复位码」清空水位，客户端审计留痕 `license_horizon_reset`；④载荷新增 `kid` 签发者指纹，拒绝文案带上两侧到期日，客户端入口页与发码台账都显示 KID；⑤新增 `scripts/check-license-keys.sh` 三方一致性体检（版本库 / 发码端 / 安装包）；⑥发码端缺私钥不再静默生成，需显式 `-init-key`，双击版改为确认框**）；**v3.17 打通 Windows 桌面构建与安装包：`scripts/oem-build-lite.sh` 新增目标平台映射（`TARGET=windows/amd64` → MinGW + `CGO_ENABLED=1` + Rust `x86_64-pc-windows-gnu`）、`sqlite3.h` 垫片、按平台校验 anydoc 静态库（此前用 `find *.a` 会把 macOS 的库误判成已存在）；`scripts/build-anydoc-lib.sh` 支持 `x86_64-pc-windows-gnu`；`winhost` 改为显式降级（无命令执行/无脚本产物，绝不无沙箱跑命令），新增能力位 `settings.projectdir` 让项目与沙箱解耦，Windows 上项目栏照常出现；`package-windows.ps1` 重写 NSI（WebView2 检测、版本资源、图标、`/S` 静默、卸载保留用户数据）、公钥查找补 `%APPDATA%`，安装包改名为 `-windows-amd64-Setup.exe` 以匹配更新器的 `findBestAsset`；新增 CI `.github/workflows/desktop-windows.yml`。**本机（macOS 沙箱）无法完成交叉编译验证——`/opt/homebrew` 不可写装不了 mingw，改用 Homebrew bottle 解包后其 `crt*.o` 被 binutils 判为坏文件，因此 Windows 产物以 CI / Windows 机器构建为准**）；**v3.16 总览卡片等高与文字对齐：上一版三张状态卡各写各的高度（授权卡 3 行、技能卡 3 行但换行次数不同），一行里三张卡高矮不齐、下半区动态卡与快捷卡也一长一短，看着就是「没排过版」。现在三张状态卡统一成 3 条单行数据（值不换行、超长按 ellipsis 截断、完整值放 `title`），网格改 `align-items: stretch` + 卡片 `display:flex` 让同行等高；下半区改成 `.grid-2--fill`，快捷项按剩余高度均分成四条。顺带修掉一个真实缺陷：网格里的卡片会继承「堆叠卡片」的 `.card + .card { margin-top: 14px }`，stretch 会把这个 margin 从行高里扣掉，结果同一行第一张高 14px、后两张矮 14px——只调 `align-items` 根本看不出来，必须把网格内卡片的 `margin-top` 显式归零。实测 1440 宽下六张 KPI 全 107px、三张状态卡全 164px、下半区两张 425/425，标签行高全 20px 且无截断**；**v3.15 发码端总览改成「三条线」：原来只讲授权（累计签发/有效/到期/作废 + 最近签发 + 发码须知），技能与版本在总览里完全看不到。现在 KPI 六项覆盖三条线（授权三项 + 已发布技能 + 已发布版本 + 已作废），下面三张状态卡分别回答「授权与续期 / 技能分发 / 版本与更新」，每张卡写清发布比例、最近一次动作、客户端怎么拿到；「最近动态」把签发、技能上传/发布、安装包上传/发布合并成一条时间线排序，运营看到的是「最近做了什么」而不是「哪个模块做了什么」；四个快捷操作也换成跨模块的（签发码 / 导入技能 / 上传发布包 / 备份数据）。三个接口各自兜底，某一条取不到不会让整页空白**；**v3.14 发码端补上应用图标：此前 `.app` 在 Finder 与 Dock 里都是系统占位图标，现在用界面左上角那个品牌标记（绿色圆角块 + 白色双六边形）做成 1024 图标，`sips` + `iconutil` 生成十档 `AppIcon.icns`，`Info.plist` 的 `CFBundleIconFile=AppIcon` 指向它；源码图是 `weknora_src/assets/icon/logo.png`，打包脚本本来就有这段逻辑、只是目录里一直没图**；**v3.13 发码端新增「原生窗口版」交付形态：同一个本地服务与同一份前端资产，双击后不再跳浏览器，而是在独立窗口（系统 WKWebView）里打开 `http://127.0.0.1:8091`，关窗即退出。没有沿用客户端的 Wails 壳，因为自定义 scheme 上 Cookie 不生效，而管理端身份是 HttpOnly 会话 Cookie；改用 `webview_go` 把窗口直接指向真实 http 源，认证代码一行未改（实测窗口内 `POST /api/auth/login` → `GET /api/system/status` 200）。窗口版另修两件事：①备份下载改由 Go 直接落盘到 `~/Downloads`（WKWebView 无下载代理时 `<a download>` 静默失效）；②双击第二次不再默默起在 8092 写同一份台账，改为探测首页标题并提示「已经在运行」。构建方式 `NATIVE=1 bash scripts/package-licadmin.sh`，`webview_go` 由构建标签 `licadmin_native` 隔离，默认构建不受影响**；**v3.12 发码端「单条发码 / 批量发码」合并为一页两模式：后端两条路径本来就都走 `Service.Issue`，签出的码格式、台账记录、校验方式完全一致，差别只有「一次几台机器」和几个单台独有字段（使用人 / 序列号 / 备注 / 强制签发），拆两页等于把同一份表单维护两遍；合并后导航的授权管理组从 5 条降到 4 条，`#/batch` 老书签仍能打开并自动切到批量模式。同时修掉两个真实缺陷：①批量行的功能位分隔符不认 `+`，而页面示例就写 `kb+chat`，照着填必报「未知功能」；②表单输入框只占 169px 宽（浏览器默认宽度），字段右边大片留白，现在 `.field` 内的输入框/文本域铺满，并去掉深色主题下数字框步进按钮的白斑**；**v3.11 补 §9.7 预览回归矩阵：12 种格式 × 4 个入口 48 格全部实测通过，`.html` 仅产物入口允许执行脚本**；**v3.11 大文件预览走 Range 分段：项目文件面板里超过 80MB 的 PDF 不再整份下载，改为先 0-0 探测总长度，再由 pdf.js 的 `PDFDataRangeTransport` 按需拉字节区间（实测 88MB 文件只发 3 个 Range 请求、零全量下载、页面正常渲染），抽屉头部显示「按需加载」小标；超过 80MB 的 Word/Excel/PPT 仍然只给下载（解析器需要整份字节）**；**v3.10 客户端预览补齐旧版 Office 与「交给系统」：`.doc/.dot/.ppt/.pot` 不再只提示下载，改为走服务端 anydoc 转 Markdown（新增 `POST /api/v1/documents/convert`，64MB 上限、.docx/.pptx/.xls 仍走各自解析器）；项目文件预览抽屉在桌面壳内多出「用系统应用打开」「在文件管理器中显示」两个按钮（Wails 绑定 `App.OpenInSystemApp` / `App.RevealInFinder`，Go 侧 `resolveApprovedPath` 只放行已授权项目目录内的路径）**；**v3.9 收口：修「双击 .app 没反应、8091 连不上」：Finder 启动只执行 `Contents/MacOS/licadmin` 且不传任何参数，`-app-mode` 默认 false 于是走了命令行分支——它去 `/` 下 `mkdir licadmin-data`，权限拒绝后静默 exit 1（stdout 指向 /dev/null，界面上看不到任何东西）；现在按可执行文件路径自动判定 `.app` 内启动（`isAppBundlePath`）并进入双击模式，启动早期事件另写 `/tmp/licadmin-boot.log`，失败弹框附上该日志路径；同时把「授权管理端改原生窗口（Wails 壳）」作为后续需求记入待办，不本轮实现**；**v3.8 发码端导航层级重做：总览独立成一级入口置顶，「授权管理 / 技能管理 / 版本管理 / 系统管理」降为分组标题——去掉图标、11.5px 次级标签 + 发丝线分区，二级条目缩进 6px 并加左侧引导线，两级标题与条目不再是「同款行」；总览页面包屑只显示一级**；**v3.7 发码端界面重构：左侧导航按「授权管理 / 技能管理 / 版本管理 / 系统管理」四组折叠（图标 + 文字，可收起成 64px 图标栏、⌘/Ctrl+B 切换），顶栏改为「分组 / 页面」面包屑；整份样式重写为云平台后台风格（双主题变量、网格底纹、KPI 卡图标位、卡片标题绿条、快捷操作磁贴）；原先塞在技能页与版本页里的说明卡拆成「包格式与校验」「更新通道」两个独立页面**；v3.6 发码端「系统」页落地：数据位置自检、备份下载与「重启生效」的恢复包、按用途签发的访问令牌（licenses/skills/releases 三档，明文只回一次）、运行日志尾行；同时修掉双击版漏装配技能库与发布库导致的两页 404、`-data` 换目录后私钥找不到、签发接口 `macs` 只收字符串三个真实缺陷**；v3.5 项目文件面板可直接预览；v3.4 PDF 预览改走 pdf.js；v2.0 同日上午 / v2.1 删除 Docker 交付并修复两个 P0；v2.2 解掉本机路径依赖、补齐 Windows/Linux 授权公钥注入；v2.3 取消独立授权页，授权绑定统一收敛到登录页；v2.4 在系统设置新增「授权」分区，已登录用户可查状态与续期；**v2.5 授权码成为唯一进入凭证，账号密码登录、注册、找回密码与相关会话逻辑全部移除**；**v2.6 后端账号密码认证面整组关闭，`/auth/login`、`/auth/register`、OIDC 与改密一律 404 `AUTH_ENDPOINT_DISABLED`**；**v2.6.1 修 macOS 交付包「双击打不开」——注入资源后重新 ad-hoc 签名、zip 改用 ditto 生成，并补 `integrations.browserskill` 能力位；`CFBundleIdentifier` 由 `com.wails.国研智研体` 改为 `com.srit.knowledge-workbench`（ASCII，公证/权限持久化必需）**；**v2.7 删掉界面上所有账号概念——侧栏底部的头像/用户名/工作空间/退出登录整块移除，改为一行授权状态入口；设置页删「个人资料」分区与改密后端接口**；**v2.8 设置页只留「授权信息」「版本信息」两项系统级入口，「系统设置」（SSRF 白名单 / 对话最大回答长度）隐藏，菜单项「授权」更名「授权信息」**；**v2.9.5 修「脚本/命令产物从不进产物面板」——shell 写入改为按 mtime 扫项目根（跳过 venv/site-packages 等），不再依赖恒为 true 的 `inspected` 分支**；**v2.9 授权与版本合并成一张「关于」页——卡片式排版（授权状态 / 授权详情 / 本机标识 / 软件版本 / 续期），系统分组只剩「关于」一项，版本信息只保留应用版本、构建时间、构建标识、数据库版本**；**v3.0 发码端（授权管理 app）重构：总览/台账/发码/验签/设置六个视图 + 浅色·深空双主题，新增续期链（新码挂 `parent_id`、旧码自动作废）、台账分页与详情、作废原因，静态资源改为 `go:embed` 内嵌，`/api/entries` 增加 `offset/total`、`/api/entries/{id}` 详情与 `POST /api/entries/{id}/renew`**；**v3.1 发码端补齐账号体系：单账号（SQLite `admin_user`，`CHECK (id = 1)`）+ scrypt 存密码 + HMAC 签名会话 Cookie（12 小时、余 6 小时自动续期）+ 失败锁定（5 次锁 60 秒、之后翻倍封顶 15 分钟、跨解锁累计）+ 操作审计（签发/续期/作废/导出/登录），首启引导创建管理员；自动化令牌降级为「只能发码查台账，不能改账号看审计」；交互动效与双主题覆盖到登录闸门**；**v3.2 技能分发打通：发码端新增「技能管理」（上传 zip → 校验流水线 → 入库/发布/撤回/导出发布包，同名只保留一个已发布版本），客户端启动时把安装包里 `Resources/skills/<name>/` 按版本树装进 `~/.weknora/skills`（已装过的跳过，不覆盖用户改过的脚本）；三平台打包脚本支持 `SKILLS_BUNDLE=<zip>` 注入技能包**；**v3.3 版本发布打通：发码端托管安装包与版本元数据（`/api/releases/*` 上传/发布/撤回/删除，同平台·架构·通道只保留一个已发布版本），客户端新增公开更新通道 `/api/updates/latest` + `/api/updates/download/{id}`（不再依赖 GitHub，服务端与客户端双重 semver 校验，`UPDATE_BASE_URL` 打包注入、`WK_UPDATE_BASE_URL`/`WK_UPDATE_CHANNEL` 运行时覆盖），管理端新增「版本发布」视图**）

---

## 0. 文档说明

### 0.0 文档位置与路径约定

本文档自 v3.27 起纳入版本库，位于 **`weknora_src/docs/WeKnora-OEM-交付文档.md`**（GitHub：`iamzhangdejian/srit-iassistant`，分支 `main`）。

文中的相对路径一律以「交付工作目录」`srit-gyw-resource/` 为根，而不是以 git 仓库根为根，例如：

| 文中写法 | 实际位置 |
|---|---|
| `weknora_src/...` | 源码仓库（git 根目录，`origin` = `srit-iassistant`） |
| `dist_install/...` | 打包产物与发布用交付目录（**不进版本库**） |
| `_license_reset_backup_*`、`weknora_src-git-*.bundle` | 本地备份，不进版本库 |
| 本文档 | `weknora_src/docs/WeKnora-OEM-交付文档.md` |

因此从 GitHub 上单独 clone 仓库时，只有 `weknora_src/` 里的内容存在；`dist_install/` 与备份目录是打包机本地的，文档里出现的这些路径用于说明「产物应该长什么样、放在哪」，不是仓库内容。

### 0.1 本文档的核查口径

本文档基于 `weknora_src/` **当前工作区的真实代码**重新核对，不沿用旧结论。核查方式：

| 方式 | 覆盖范围 |
|---|---|
| 逐文件读码 | 路由裁剪、授权（license/licenser/middleware）、项目层（project/hostdir）、桌面端 cmd/desktop、构建脚本、前端 oem.ts/菜单/路由/登录页授权卡片 |
| `git diff --stat` / `git status` | 改动规模与文件清单（§4） |
| 单元测试 | `go test ./internal/license/... ./internal/licenser/...` 通过（约 0.45s/包） |
| 交付包实物检查 | `dist_install/国研智研体-0.9.0-macOS-arm64.zip`、`.app/Contents/Resources` 内容与 `数据/` 目录结构 |

> **未做**：2026-11-20 未重新跑浏览器端到端回归。§9 验收表里标注了「沿用 11-14 实测」与「本次代码确认」两类来源，请勿把两者混为一谈。

### 0.2 相对 v1 文档的主要更正（重要）

v1 文档（2026-11-14）的多条结论已经**不再成立**，新读者请以本文档为准：

| v1 结论 | 当前真实状态 |
|---|---|
| 「27 个文件修改 + 8 个新增」 | **130 个 tracked 文件修改（+5995 / −7905）+ 65 项新增**（含 3 个新子系统） |
| 品牌「知识工作台」 | 品牌已定为**国研智研体**（`BRAND.name`、`wails.json`、打包脚本默认名、交付 zip 名） |
| 左侧菜单 4 项，第 4 项「模型管理」 | 第 4 项是**「系统设置」**（`OEM_MENU_TITLES.settings`），且侧栏「系统设置」下方新增**项目树** |
| 沙箱面板保留「产物 + 交互终端」 | 实际为**「产物 + 项目文件」**，终端与桌面 Tab 均已移除 |
| `POST /api/v1/agent-chat/*` → 404 | **已放开**（`FeatCutAgentChat = false`）。桌面版要让模型真正写文件，必须走 Agent 管线 |
| 网页搜索 404 | **已放开**（`FeatCutWebSearch = false`），输入框有「联网搜索」开关，默认关闭，需先配搜索引擎 |
| 「前后端双重禁用」靠 `FEATURES` | `FEATURES` 是**死配置**（无引用）。真正生效的是：后端 `FeatCut*` + 菜单白名单 + `deploymentCapabilities` + 授权功能位 |
| 交付形态只有 Docker | **桌面端是唯一交付形态**；Docker 形态（compose/镜像/反代/构建脚本）已于 v2.1 整体移除 |
| 自动更新指向腾讯上游仓库 | 已改为**可配置更新源、默认关闭**（`-ldflags main.updateRepo` 或 `WK_UPDATE_REPO`），见 §7.6 |
| 授权公钥损坏时静默放行 | 已改为 **fail-closed**：进入失败态授权服务，只放行登录页，见 §5.8 |
| `frontend/index.html` 仍是「知识工作台」 | 已替换为「国研智研体」；脚本默认应用名同步统一 |
| 无授权体系 / 无项目层 / 无桌面壳 | 三者均为本次新增子系统：§5 授权、§6 项目与本机沙箱、§7 桌面端 |
| `go.mod` 带本机依赖替换，客户源码包编不过 | 已改为**仓库内置补丁**（`third_party/go-m1cpu`），`replace` 指向仓库内相对路径，随源码包一起交付 |
| Windows/Linux 打包不注入授权公钥 | 三个平台脚本现在**同一套公钥查找与注入逻辑**；Linux AppImage 与 Windows 安装目录都能被程序自动发现（§8.2） |
| 授权是独立页面 `/license`，与登录页各有一套绑定 UI | 两套 UI 已合并：v2.3 删除独立授权页，绑定收敛到登录卡片；v2.4 起已登录用户在「系统设置 → 授权」查状态与续期（§2.5/§2.6）；v2.5 起登录卡片的账号密码表单也已移除 |
| 用户用邮箱密码登录，注册/找回密码各一套流程 | **授权码是唯一进入凭证**（v2.5）：入口页只有「网卡 + 指纹 + 授权码 + 绑定并进入」，校验通过后由桌面桥静默建立本机会话并直接进入系统，见 §2.6 |
| 后端仍保留 `/auth/login`、`/auth/register`、OIDC 接口（只删了前端入口） | **v2.6 后端整组关闭**：路由不注册，请求在 `middleware.Auth` 里直接 404 `AUTH_ENDPOINT_DISABLED`；`/auth/config` 回报 `password_login_enabled=false`、`registration_mode="closed"`，见 §5.5 |

### 0.3 目录

1. [交付概览](#1-交付概览)
2. [产品形态与界面](#2-产品形态与界面)
3. [本地开发环境](#3-本地开发环境)
4. [源码改造清单](#4-源码改造清单)
5. [授权体系](#5-授权体系)
6. [项目层与本机沙箱](#6-项目层与本机沙箱)
7. [桌面端实现](#7-桌面端实现)
8. [构建与发布（桌面）](#8-构建与发布桌面)
9. [验收清单](#9-验收清单)
10. [OEM 换标指引](#10-oem-换标指引)
11. [已知问题与待办](#11-已知问题与待办)
12. [故障排查](#12-故障排查)
13. [附录](#13-附录)

---

## 1. 交付概览

### 1.1 一句话形态

**一台 Mac、双击即用**的桌面知识库应用：内嵌后端 + 本地 SQLite 数据库 + 本地目录作为工作区，
模型走 Ollama / 远程 API；离线可用、数据不出机；授权码按机器绑定、按功能位售卖。

### 1.2 总体架构

```mermaid
flowchart LR
  subgraph Desktop["国研智研体.app（Wails v2）"]
    Webview["WebView<br/>frontend/dist（内嵌）"]
    Shell["Go 壳 cmd/desktop<br/>端口/菜单/目录选择/审批/更新"]
    HTTP["内嵌 HTTP 服务<br/>127.0.0.1:8740（可改/可 LAN）"]
    Webview -->|"HTTP + 原生 bridge"| Shell
    Webview -->|"/api/v1/*"| HTTP
  end

  HTTP --> MW["middleware.Auth"]
  MW --> LIC["middleware.License<br/>（仅桌面，有公钥时启用）"]
  LIC --> ROUTER["Gin 路由（FeatCut 裁剪后）"]
  ROUTER --> SVC["application services"]
  SVC --> SQLITE[("SQLite<br/>sqlite-vec + FTS5")]
  SVC --> LS["localsandbox<br/>macOS Seatbelt + 审批"]
  LS --> PROJ["用户项目目录<br/>（原生选择框授权）"]
  SVC --> LLM["Ollama / OpenAI 兼容 API"]
```

### 1.3 版本与产物

| 项 | 值 | 位置 |
|---|---|---|
| 产品版本 | **0.9.0** | `VERSION`、`cmd/desktop/VERSION.embedded`、`frontend/package.json` |
| Wails 元数据版本 | 0.9.0（已同步） | `cmd/desktop/wails.json:productVersion` |
| 桌面交付包 | 国研智研体-0.9.0-macOS-arm64.zip（**v3.18 重建**，85 MB；旧 142 MB 包已移入备份目录） | `dist_install/` |
| 已安装形态 | `国研智研体.app`（可执行 341 MB，含前端/配置/迁移/许可清单） | `dist_install/国研智研体.app` |
| 便携启动器 | `启动国研智研体.command`（设 `WK_PORTABLE_DIR=./数据`） | `dist_install/` |
| 运行时数据 | `dist_install/数据/`（data、files、logs、license、prefs、signing.key） | 同上 |
| 发码管理端 | `国研智研体授权管理.app`（**v3.18 重建**：新增 `-init-key` 守卫、发码页「复位码」折叠块、KID 展示、台账「签发密钥」；已签名、可双击；zip 4.7 MB） | `dist_install/`（构建产物同时留在 `cmd/licadmin/build/`） |

`国研智研体.app/Contents/Resources/` 实际包含：

```
.env                 # 桌面运行配置（SQLite / memory stream / Ollama / graph off）
VERSION              # 0.9.0
public.key           # 授权验签公钥（打包期注入，来源 config/license/public.key，KID 见 §5.13）
web/                 # 前端静态资源（frontend/dist）
config/config.yaml   # 主配置（max_answer_tokens / cross-tenant 等 OEM 改动）
migrations/          # 内嵌迁移（sqlite/postgres）
licenses/            # 第三方许可清单
THIRD_PARTY_NOTICES.md
LICENSE
iconfile.icns
```

### 1.4 改动规模（相对上游）

```
git diff --stat : 140 files changed, +30198 / −35017
git status      : 222 项变更（含 82 项新增源码/脚本/迁移/内置依赖；v2.1 删除 Docker 相关 5 个未跟踪文件后）

其中约 2.4 万行来自六份 i18n locale 文件在 v3.10 被重建：`npm run regenerate-i18n-locales`
按「源码静态引用」重写六语文件（键排序、单引号、裁掉未被引用的 464 个键），属于格式化+
裁剪，不含语义改动；品牌文案（「国研智研体」）在重建后保留，`npm run check-i18n` 16 项全过。
**注意：这个脚本会重排整份文件，日常加 key 不要跑它，手写插入 + `check-i18n` 即可。**
```

新增了三个**独立子系统**，不是零散改动：

| 子系统 | 代码位置 | 说明 |
|---|---|---|
| 授权（License） | `internal/license/`（含 `licadmin/`、`liccmd/`）、`internal/licenser/`、`internal/middleware/license.go`、`cmd/lic`、`cmd/licadmin` | Ed25519 离线授权码 + 四功能位 + 三态降级 + 发码管理端 |
| 项目（Project） | `internal/types/project.go`、`internal/hostdir/`、`internal/handler/project.go`、`internal/application/{repository,service}/project.go`、`internal/router/routes_project.go`、4 个迁移 | 「工作空间 → 项目 → 会话」三层，项目绑定一个经用户授权的本地目录 |
| 桌面端 | `cmd/desktop/`（main/app/prefs/update/license/reveal/desktop_*）、`scripts/oem-build-lite.sh`、`package-*.sh` | Wails 壳、内嵌服务、便携模式、免密建号、目录选择、本机沙箱开关、自动更新 |
| 交付依赖内置 | `third_party/go-m1cpu/`（v2.2 新增）、`third_party/anydoc-go/` | 解掉本机路径依赖，客户源码包可直接编译；`go.mod` 两条 replace 都是包内相对路径 |

### 1.5 能力矩阵（当前真实开关）

后端开关在 `internal/router/router.go:32-80`，语义：`FeatCutX = true` 表示**裁剪掉**。
前端入口在 `frontend/src/config/oem.ts`（菜单白名单 + 授权功能位）+ `deploymentCapabilities`。

| 能力 | 后端 | 前端入口 | 备注 |
|---|---|---|---|
| 对话问答（RAG） | ✅ `/api/v1/knowledge-chat` | ✅ 主视图 | 主链路 |
| 项目 / 项目文件 | ✅ `/api/v1/projects`、`/system/project-*` | ✅ 侧栏项目树 + 沙箱 Tab | 新增 |
| 知识库（文档/FAQ/Wiki） | ✅ | ✅ | Wiki 视图 Tab 保留 |
| 知识图谱**检索** | ❌ `FeatCutGraph=true` | 无独立入口 | Wiki 的「图谱」可视化走 `/knowledgebase/:id/wiki/graph`，**未受影响** |
| 插件市场（技能） | ✅ `RegisterSkillRoutes` | ✅ 仅「技能管理」 | 手动勾选可用 |
| Agent 对话管线 | ✅ `FeatCutAgentChat=false` | 无 agent 选择器 | 写文件的唯一通道 |
| 智能体管理 | ❌ `FeatCutAgents=true` | 无 | 前端固定传内置 agent |
| 联网搜索 | ✅ `FeatCutWebSearch=false` | ✅ 输入框开关，默认关 | 需在系统设置配 Brave/Tavily/SearXNG |
| MCP / 数据源 / 自动化 / 组织成员 / 审计 / 记忆 / 浏览器 | ❌ 全部 `true` | 无 | 能力清单同步 false |
| 沙箱「桌面」Tab | ❌ `FeatCutSandboxDesktop=true` | 无 | 只留产物 + 项目文件 |
| 本机命令执行 + 审批 | ✅ 仅 `desktop` 构建 | 会话内审批卡 | 非 macOS 无后端实现 |

---

## 2. 产品形态与界面

### 2.1 左侧导航（登录后）

```
[Logo｜国研智研体]
  对话问答          /platform/creatChat        ← 首页，OEM_HOME_ROUTE
  知识库            /platform/knowledge-bases
  插件市场          /platform/toolbox/skills
  系统设置          /platform/settings
  ───────────────
  项目树            （挂在「系统设置」下方，项目可展开显示会话）
  ───────────────
  历史会话          按日期分组
  ───────────────
  授权状态条        一行「已授权 / 剩余 N 天」，点进「系统设置 → 授权」
```

> **交付形态没有账号概念**（v2.7）：侧栏底部不再有头像、用户名、工作空间切换、
> 个人资料与退出登录；设置页也不再出现「个人资料」分区。界面上唯一与身份相关的
> 东西是「授权状态」——授权码就是凭证，换码即换身份。

规则来源：

- 白名单 `OEM_MENU_WHITELIST = ['creatChat','knowledge-bases','toolbox','settings']`，底部 `OEM_MENU_BOTTOM = []`（v2.7 删掉 `logout`）；
- 标题覆盖 `OEM_MENU_TITLES`：对话问答 / 知识库 / 插件市场 / **系统设置**；
- 过滤链（`frontend/src/stores/menu.ts:88-121`）：
  `OEM_MENU_ALL` 白名单 → lite 隐藏项（`logout`、`organizations`）→ organizations 仅 admin → `deploymentCapabilities.isSupported` → 授权功能位 `canUse`
- v2.7 起菜单里已没有 `logout`：桌面端不提供退出登录，会话由本机授权码 + 自动建会话维持。

### 2.2 对话页

| 区域 | 现状 |
|---|---|
| 顶部项目目录条 | 仅桌面（`settings.sandbox.host` 能力为真）显示；未绑定项目时提示选择目录；**创建会话必须有项目** |
| 输入框 | 附件、图片、@ 引用（项目文件/知识）、插件选择（`OemPluginPicker`）、召回参数（已并入输入框浮层第三 Tab；原 `OemRecallPicker.vue` 已内联，文件保留但无任何引用）、联网搜索开关（默认关）、模型选择 |
| 右侧沙箱面板 | Tab = 产物 / 项目文件（`OEM_SANDBOX_TABS=['artifacts','projectFiles']`） |
| 引用抽屉 | 文档 / Wiki / 网页 / 工具分类；Wiki 由「kb_id → kb_type」二次标注 |

> `OemChatToolbar.vue`（v1 文档里的顶部工具条）**已不存在**。它的职责拆成了输入框里的两个浮层组件，
> 工作空间切换原在用户菜单子菜单里，v2.7 随用户菜单一并移除（交付形态单工作空间）。

### 2.3 知识库

- 列表页保留搜索、类型筛选、创建；`KnowledgeBaseList.vue:1303` 仍留有提到 `TenantSelector` 的注释
  （组件本身已无模板挂载点，见 §11 P2；`oem.ts:62` 也还留着一句提到它的样式说明）；
- 详情页 Tab：**文档 / Wiki / 图谱 / 图库**（`KnowledgeBase.vue:100`）；
  图谱 Tab 调用 `/api/v1/knowledgebase/:id/wiki/graph`，不受 `FeatCutGraph` 影响；
- 引用来源里 Wiki 单独分区（`frontend/src/utils/referenceSources.ts`，fail-open 归文档）。

### 2.4 插件市场

`Toolbox.vue:93`：`OEM_TOOLBOX_TABS = new Set(['skills'])` —— 只保留「技能管理」，
浏览器连接等 Tab 已隐藏。技能浏览/安装/配置/手动勾选均正常。

### 2.5 系统设置

`Settings.vue` 的 `OEM_SETTINGS_SECTIONS` 真实分区，共 6 个（**与 `oem.ts` 的 `OEM_SETTINGS_ALLOWED_TABS` 无关，后者是死配置**）。v2.7 删掉「个人资料」，v2.8 再删「系统设置」（`system-global`），**v2.9 把「授权信息」与「版本信息」合并成一张「关于」**：

| 分区 | 内容 |
|---|---|
| 模型 | 模型接入、连通性测试 |
| 网页搜索 | 联网搜索服务商配置（Brave / Tavily / SearXNG 等） |
| 向量存储 | 检索后端配置 |
| 文档解析 | 解析器与 OCR 相关 |
| 存储 | 本地/对象存储后端 |
| **关于** | 五张卡片：①授权状态（状态点 + 剩余天数 + 一句说明 + 「有效期至 / 已开通 N 项 / 序列号」事实条）②授权详情（序列号、使用人、单位、有效期、已开通功能药丸）③本机标识（机器指纹与物理网卡同一行样式、三列对齐，均带复制）④软件版本（应用版本 + edition 标签、构建时间、构建标识、数据库版本）⑤续期/更换授权码（v2.9 合并；设计见 `views/settings/AboutSettings.vue`） |

> v2.7 之前这里还有一个「个人资料」分区（ID / 用户名 / 邮箱 / 注册时间）。交付形态没有账号体系，
> 该分区与 `views/settings/UserProfile.vue`、`settingsAccess` 的 `userprofile` 映射一并删除。
>
> 「系统设置」（`system-global`：SSRF 白名单、对话最大回答长度）按交付要求隐藏，代码仍在
> `views/settings/SystemSettings.vue`；要放开内网模型/自建检索服务时，把 `'system-global'`
> 加回 `OEM_SETTINGS_SECTIONS` 与 `navGroups.platform` 的 `pickItems([...])` 即可。
>
> 「关于」页只渲染有值的字段：序列号/使用人/单位/有效期任一为空就不出现该行，
> 未开通的功能不显示药丸，前端版本仅在和后端版本不一致时出现（带「与后端不一致」警告标签）。
>
> v2.8 隐藏了「系统设置」（`system-global`：SSRF 白名单、对话最大回答长度）。它的模板块还在
> `Settings.vue` 里，只是被白名单挡住；`?section=system-global` 这类手输 URL 也会被查询兜底
> 重定向回第一个分区，不会绕过菜单。要恢复入口：把 `'system-global'` 加回 `OEM_SETTINGS_SECTIONS`
> 与 `navGroups` 的 `platform` 组即可（内网 vLLM 之类仍可用启动期环境变量配 SSRF 白名单）。

「关于」分区没有走后端能力位（后端 `deployment_capabilities` 没有 license 这一项）：`Settings.vue` 的
`isSectionSupported()` 对 `about` 单独判断 `useLicense().enabled`，纯 server 形态整块不显示
（没有授权服务）。角色门槛 `settingsAccess.ts` 里由 `license: 'viewer'` 承担同一角色语义。

### 2.6 授权：唯一入口页

**唯一入口页，没有账号密码。** v2.5 起系统不再有「登录」这个动作：进入系统只需要一张授权码。`views/auth/Login.vue` 现在是纯授权闸门（`/login` 路由保留，但内容已无登录表单）：

| 授权状态 | 入口页显示 |
|---|---|
| `missing` / `invalid` | 「绑定授权」：「本机标识」区把**网卡与机器指纹放在同一个列表里用同一套行样式**（标签列 128px、地址列等宽省略号、复制按钮定宽靠右，三者竖排严格对齐）→ 授权码输入框（`WNL1.…`，Ctrl/Cmd+Enter 提交）→「绑定并进入」；`invalid` 时把后端原因（换机器 / 时间回拨 / 签名错）摊在标题下 |
| `valid` / `grace` / `readonly` | 不显示任何表单：挂载即「正在进入系统…」，通过桌面桥静默建会话后 `router.replace` 到对话页（无有效工作空间时去 `/onboarding/workspace`）；建会话失败才显示「无法建立本机会话」+ 重试 + 「请通过桌面版应用启动」 |

进入链路（`frontend/src/utils/desktopSession.ts`，入口页与路由守卫共用同一实现）：

```
ensureLicenseStatus()  →  authorized?
                         ├─ 否 → 绑定卡 → bindLicense() → 重新取状态
                         └─ 是 → ensureDesktopSession()
                                  ├─ store 里已有会话 → 直接进
                                  ├─ localStorage 有 token → /auth/me 复原 → 进
                                  └─ 桌面桥 GetAutoSetupToken() → POST /api/v1/auth/auto-setup
                                       → persistLoginResponse() + setLiteMode(true) → 进
```

- 授权码通过校验这件事本身**就是**身份校验：能拿到码的人已经由运维核对过机器与单位，再让用户记一套账号密码没有意义；
- 会话仍然存在（JWT），但用户全程看不到：它由 Go 壳的一次性令牌换取，前端只负责落地（`persistLoginResponse`）；
- 没有注册、没有邀请注册、没有找回密码：`/register` 路由、`registrationPolicy.ts`、登录页的 OIDC / 密码规则一并删除；`views/settings/UserProfile.vue` 的「修改密码」行与弹窗也删除；
- 守卫把未授权访问统一送到 `/login`（`to.path !== '/login'` 一律重定向），且 `ensureDesktopSession` 失败时同样回 `/login`；
- 无物理网卡（虚拟机常见）时提示联系运维用「自定义 MAC 锚点」签发；
- 矮窗口（≤700px 高）自动压缩留白、隐藏说明文字、把授权码输入框降到 56px：9 个常见尺寸实测均无滚动条，`绑定并进入` 始终在视口内。

已进入系统后**不需要退出再登录**：系统设置里有「授权」分区，展示同一份状态的只读视图（状态徽标、序列号、使用人、单位、有效期、已开通功能、机器指纹与逐条网卡），底部带续期输入框，导入后立即刷新全局状态，菜单与接口权限同步生效。入口页与这里的授权分区读的是同一个 `useLicense()` 单例，不存在两套判定。

> **v2.6 起后端也不再有账号密码入口**：`POST /api/v1/auth/login`、`/auth/register`、
> `/auth/register-by-invite`、`/auth/invitations/lookup`、`/auth/change-password`、
> `/auth/oidc/{config,url,start,callback}` 这些路由**不再注册**，并且 `middleware.Auth` 会对它们
> 直接返回 `404 {"code":"AUTH_ENDPOINT_DISABLED"}`——这样即使请求落进前端静态资源的 catch-all，
> 也不会被误报成 401「没登录」或 403 `LICENSE_MISSING`。
> 交付形态里唯一的会话建立路径是桌面令牌换取的 `POST /api/v1/auth/auto-setup`。
>
> 需要恢复账号密码登录（仅本地多人权限调试）时：把 `internal/middleware/auth.go` 的
> `PasswordAuthDisabled` 改为 `false` 重新编译，路由与 `/auth/config` 会一起恢复。

### 2.7 桌面端体验细节

- 无系统标题栏文字（`hiddenInset`），标题由前端 `document.title = BRAND.name` 设置；
- 支持自定义窗口拖动区（`dragHandlerJS`，区分内嵌标题栏模式 `__WK_EMBEDDED_TITLEBAR__`）；
- 首次启动自动建会话（`admin@weknora.local`，用户无感知），自动提升为系统管理员；
- 原生目录选择框只能经 Go 侧调用，网页端无法伪造；
- 命令执行前有审批卡（删除 / 越权 / 写文件三类原因），阈值模式 `ask`/`auto` 可切；
- 系统菜单四段（v3.21）：应用（关于 / 检查更新 / 退出 ⌘Q）、Edit（撤销重做剪切拷贝粘贴全选）、View（重载 ⌘R / 全屏 ⌃⌘F）、Window（最小化 ⌘M / 缩放 / 关闭窗口 ⌘W）。菜单不是观感问题——没有对应 keyEquivalent 的菜单项，按键在 `NSApp.mainMenu` 里匹配不到，就表现为「快捷键坏了」。

### 2.8 模型名称自动发现（v3.26）

添加远程模型时，操作员不必再去翻厂商文档抄模型名：填好 Base URL 与 API Key 后点「获取模型列表」，对话框弹出上游自己报出的模型清单，点一条即写入模型名（双击直接确认）。

- **接口**：`POST /api/v1/models/discover`（Admin+，登记在 `internal/router/routes_infra.go` 的 models 组），body `{base_url, api_key, model_id?}`，返回 `{models: [{id, owned_by}], endpoint}`；`endpoint` 是真正应答的地址，界面会显示出来。
- **为什么走后端**：探测与推理共用同一条 SSRF 安全通道（`internal/models/api/transport.go` 的 `HTTPClient`），API Key 不会由浏览器直接发给第三方端点，也不受 CORS 限制；内网模型网关能不能连通，探测与对话得到的是同一个答案。
- **地址容错**：`api.openai.com` 自动补 `https://`；末尾的 `/chat/completions`、`/completions`、`/models` 会被剥掉；URL 里的 `user:pass@`、查询串、fragment 一律丢弃（避免密钥进日志）。先试 `<base>/models`，只有返回 404/405 才再试 `<base>/v1/models`——厂商对「`/v1` 要不要写进 Base URL」并不统一；401/403 不重试，直接把上游错误原文带回来（压空白、截 240 字）。
- **编辑已有模型**：对话框里拿不到明文 Key（它在 `/credentials` 子资源后面），此时只传 `model_id`，后端用 `GetModelByID` 取已存凭据——探测能力在编辑态同样可用。
- **选择结果**：写入模型名后仍会触发 `handleCatalogModelChange`，名字正好是内置目录里的模型时照旧补齐上下文窗口等参数；显示名称为空时一并填成模型名。
- **错误分档**：上游拒绝凭据 / 该地址没有 `/models` 路由 → 400 并带上游原文；上游 5xx 或连接失败 → 503；被 SSRF 策略拦下（内网/本机地址不在白名单）→ 400 并明确提示 `SSRF_WHITELIST`。**内网模型网关、本机 vLLM 这类地址要先把主机名或 IP 加进 `SSRF_WHITELIST`，与对话推理的约束完全一致。**
- **代码位置**：`internal/handler/model_discover.go`（探测、地址归一化、响应解析、错误分档）、`internal/handler/model_discover_test.go`（14 例，覆盖列表/`/v1` 回退/401 不重试/编辑态复用凭据/SSRF 拒绝）、`frontend/src/api/model/index.ts` 的 `discoverModels()`、`frontend/src/components/ModelEditorDialog.vue` 的按钮与选择弹窗、六个 locale 的 `model.editor.fetchModels*` / `model.editor.modelPicker.*` / `error.model.discoverFailed`。

### 2.9 网络访问白名单（v3.27）

内网模型网关、本机 vLLM / Ollama 的地址默认**不放行**：`internal/utils/security.go` 的 SSRF 校验会拒绝「直接访问 IP」「环回地址」「内网域名后缀（`.internal` / `.local` / `.lan` 等）」，因为这层护栏的目的是防止一条恶意链接把请求引向本机或内网服务。放行是显式动作，走白名单。

- **入口**：设置 → 数据与扩展 → **网络访问**（`frontend/src/views/settings/NetworkAccessSettings.vue`）。只对 Admin 显示（`SETTINGS_SECTION_MIN_ROLE.network = 'admin'`），因为放行会降低本机的出站防护强度。
- **四种写法**（与后端 `parseSSRFWhitelistRaw` 一致，逗号分隔、大小写不敏感）：
  | 写法 | 例 | 匹配范围 |
  |---|---|---|
  | 精确主机 | `api.internal.example.com` | 只有这一个名字 |
  | 通配后缀 | `*.corp.example.com` | 该后缀下任意子域（只支持 `*.` 前缀，中间带 `*` 会被忽略） |
  | CIDR | `10.0.0.0/8` | 该网段任意 IP（`net.ParseCIDR` 解析失败会被丢弃并打日志） |
  | 裸 IP | `192.168.10.240` | 只有这一个地址 |
- **保存即生效**：写 `PUT /api/v1/system/admin/settings/ssrf.whitelist`（registry 里已存在的键，值类型 `string_list`），后端 `dispatchSideEffects` 会立刻 `applySSRFWhitelist` → `utils.SetSSRFWhitelistFromRaw` 并清掉主机校验缓存，**不需要重启**。
- **与环境变量叠加**：生效名单 = DB 里的值 ∪ `SSRF_WHITELIST` ∪ `SSRF_WHITELIST_EXTRA`。启动脚本里那份是「部署级」的，界面里这份是「运维随时可改」的，两者不冲突；页面底部会把两者都说明清楚。
- **一键放行**：添加/编辑模型的对话框里，探测被策略拦下时（错误文案含 SSRF）不再只 `MessagePlugin.error`，改为弹确认框「是否放行 `<host>` 并重试」——确认后调用 `appendSsrfWhitelistEntry(host)` 写名单，再立刻重跑一次 `fetchModelList(true)`。这样现场不需要先知道「白名单」这个名词。
- **风险提示**：白名单命中后该主机**跳过**内网/环回检查，因此不要把 `*.example.com` 这类宽泛后缀随手加进去，也只应放行自己运维的网关地址。页面用警示条写明这一点。
- **原「系统设置」页仍是隐藏状态**：该页里还有 `sandbox.docker_enabled`、`conversation.max_answer_tokens` 等平台级开关，单机交付形态用不到；本轮只把 `ssrf.whitelist` 单独摊开，不是把它整页放回来。
- **代码位置**：`frontend/src/api/system/index.ts`（`SSRF_WHITELIST_KEY` / `getSsrfWhitelistEntries` / `appendSsrfWhitelistEntry`）、`frontend/src/views/settings/NetworkAccessSettings.vue`、`frontend/src/views/settings/Settings.vue`（`OEM_SETTINGS_SECTIONS` 增 `network`、nav 与渲染分支）、`frontend/src/components/ModelEditorDialog.vue`（`hostOfBaseUrl` / `offerWhitelist`）。

---

### 2.10 切换嵌入模型与重建索引（v3.28）

知识库一旦有文件，原先会**永久锁死**嵌入模型：`UpdateKnowledgeBase` / `UpdateKnowledgeBaseConfig` 见到 `embedding_model_id` 变化且有文档就直接 400。理由是对的——用模型 A 建的向量，用模型 B 的查询去比是无效的——但把出路也一起焊死了：想换模型只能新建知识库、重新上传全部文件。

换模型本身不是错误，**换模型但不重建索引才是**。现在把这条限制改成「破坏性操作 + 显式重建」：

- **切换要显式同意**：`PATCH /api/v1/knowledge-bases/:id` 的请求体新增 `allow_embedding_model_change: true`。不带这个标志、且库里已有文件时仍然 400，文案变成「knowledge base has N document(s); switching the embedding model discards every chunk and requires a rebuild — resend with `allow_embedding_model_change=true` to accept that」。接口层不静默改数据，任何调用方都得自己承担这一步。
- **切换时旧索引立即作废**：保存成功后 `invalidateIndexAfterEmbeddingChange` 做三件事——按文档类型分组删掉检索器里的向量与 `chunks` 行（用旧模型维度定位旧向量表，取不到维度只告警、不阻断）、把每条文档置为**新状态 `unparsed`**、把文档的 `embedding_model_id` 记成新模型。任一步失败则把知识库的 `EmbeddingModelID` 回滚成旧值并返回错误，避免出现「库里写着新模型、向量还是旧的」这种既查不到也看不出错的状态。
- **`unparsed` 是休息态，不是队列态**：housekeeping 的 `runSweep` 只回收 `pending / processing / finalizing`，`unparsed` 不在其中——不会被 2 小时超时判成失败。只有用户点重建才会离开这个状态。
- **不自动重建**：重建的耗时与模型吞吐、文档量强相关，自动触发会让「点一下保存」变成不可预期的大动作。保存后弹一次「现在重建 / 稍后重建」，取消也不丢：知识库页顶部常驻横幅「有 N 个文档等待重建索引」+「重建知识库」按钮。
- **二次确认 + 进度**：横幅按钮走 `DialogPlugin.confirm`（写清会重新解析 N 个文档、期间检索结果不完整），确认后调用既有的 `POST /api/v1/knowledge-bases/:id/rebuild-index`（返回 `document_count` 与 `task_ids`），卡片被乐观置回 `pending`，随后由列表已有的状态轮询接管，横幅计数随解析推进递减，归零后横幅消失。
- **编辑嵌入模型选择器**：`KBModelConfig.vue` 不再 `disabled`，提示文案从「无法修改」改为「切换会清空这个知识库现有的索引，所有文档将变为『未解析』」（警示色）。
- **代码位置**：后端 `internal/types/knowledge.go`（`ParseStatusUnparsed`）、`internal/types/knowledgebase.go`（`AllowEmbeddingModelChange`）、`internal/application/service/knowledgebase.go`（`validateEmbeddingModelChange` / `invalidateIndexAfterEmbeddingChange`）、`internal/handler/knowledgebase.go`（PATCH DTO）、`internal/handler/initialization.go`（PUT 配置 DTO）；前端 `frontend/src/views/knowledge/settings/KBModelConfig.vue`、`frontend/src/views/knowledge/KnowledgeBaseEditorModal.vue`（`confirmEmbeddingSwitch` / 触发重建）、`frontend/src/views/knowledge/KnowledgeBase.vue`（`unparsedCount` / `handleRebuildUnparsed` / 横幅）。
- **回归测试**：`internal/application/service/knowledgebase_embedding_switch_test.go` 六项——缺标志时 400 且模型不动、空库无需标志、带标志时删向量+置 `unparsed`+改 `embedding_model_id`、删索引失败时模型回滚、`unparsed` 文档同样计入拦截、`unparsed` 不算 in-flight。

### 2.11 上下文窗口自适应（v3.29）

模型行里的 `context_window` 决定两件事：对话历史攒到多少要压缩，以及每轮能给模型留多少输出预算。远程自定义模型（OpenAI 兼容网关、vLLM、Ollama）出厂时这一列是空的，于是回落到假设值 200000，而「猜大」是危险方向——压缩永远不触发，直到上游把请求打回来。

现场就是这样：32k 的 `srit-qwen3.6-35B-A3B` 被当成 200k，智能推理的每轮预算 24576 原样发出去，加上 8k 的提示词（系统提示 + 工具 schema + 检索上下文）正好越过 32768，于是最简单的一句提问也 400。

现在的行为：

- **预算受窗口约束**：`completionTokenBudgetFor` 在原有「不超过模型 `max_output_tokens`」之外，再取「不超过窗口的一半」（`maxCompletionWindowShare = 2`，下限 `minCompletionBudget = 1024`）。32k 窗口 → 16384 输出预算；200k 窗口仍是 24576，大模型行为不变。
- **从拒绝里学习**：上游报错时若带有 `maximum context length is N`（vLLM / LM Studio / OpenAI 兼容网关的通用措辞），`internal/agent/compaction.ParseContextWindow` 抽出 N；`AgentEngine.AdoptLearnedContextWindow` 只接受更小的值，本轮立即改小窗口、压缩预留随之收紧，然后走既有的「压缩 + 重试一次」路径。用户看到的是答案，不是红字。
- **写回模型行**：`AgentQA` 在 `engine.Execute` 之后读 `engine.LearnedContextWindow()`，把 N 记进该模型的 `context_window`（仅当现值更大或为空；写入失败只告警——内置模型需要系统管理员权限）。下次对话从一开始就按真实窗口规划，不再重复踩同一颗雷。
- **为什么不在上游探测**：OpenAI 兼容协议没有「报一下你的窗口」的端点。`/models` 只回 id 与 owned_by；`max_context_length` 这类字段只有部分网关给，且不在规范内。所以只能在下发后从错误里学——这也解释了为什么要把这一步做进引擎，而不是让前端在模型表单里赌一个数字。
- **代码位置**：`internal/agent/compaction/overflow.go`（`ParseContextWindow`）、`internal/agent/const.go`（`completionTokenBudgetFor` 的窗口上限、`AdoptLearnedContextWindow`、`LearnedContextWindow`）、`internal/agent/think.go`（溢出分支先学再压缩）、`internal/types/interfaces/agent.go`（接口新增 `LearnedContextWindow`）、`internal/application/service/session_agent_qa.go`（`persistLearnedContextWindow`）。
- **回归测试**：`TestParseContextWindow`（现场原文 → 32768、`of N` / `(N)` 两种写法、无数字 → 0、非溢出文案里出现窗口数字 → 0）、`TestCompletionTokenBudgetRespectsContextWindow`（32k → 16384、200k → 24576、4k → 2048、模型自报上限优先）、`TestAdoptLearnedContextWindow`（只接受更小值、0 忽略）、`TestClampCompletionBudgetToContext`（32k 窗口下不再保持 24576）。

---

### 2.12 作答失败的两条成因与兜底（v3.30）

现象：智能推理跑完工具（检索、读文档），时间线显示「完成」，回答区空白；刷新后该条助手消息也是空的。服务端日志里同时出现两个 400：

```
Round-3: This model's maximum context length is 32768 tokens. However, you requested 16384
         output tokens and your prompt contains at least 16385 input tokens ...
[Agent][FinalAnswer] Final answer generation failed: 400 {"error":{"message":
         "System message must be at the beginning.","type":"BadRequestError"}}
```

| 成因 | 位置 | 处理 |
| --- | --- | --- |
| 运行时提示被当成独立 system 消息追加在末尾，严格网关拒绝 | `internal/models/api/openaicompletions/request.go` `buildBody` | `attachRuntimeNotice` 把它折进首条 system/developer 指令；无指令时放在第 0 条；`parts` 形态追加 text 片段 |
| 重试预算仍按估算输入计算（估值偏低，provider 报的 16385 未采纳） | `internal/agent/const.go` `clampCompletionBudgetToContext`、`think.go` 溢出分支 | 新增 `recordOverflowSizing` 记录 provider 上报的提示词大小作为下限；预算 = 窗口 − max(估算, 上报) − `contextSafetyTokens`；压缩明显缩小后自动撤掉下限 |
| 失败后没有任何可见输出 | `internal/application/service/session_agent_qa.go` | 订阅 `EventAgentFinalAnswer` 判断本轮是否流出过文本；没有则补发 `agentFailureNotice(err)`（原因 + 保留步骤 + 重试建议） |

回归：`TestParseOverflowInputTokens`、`TestClampCompletionBudgetUsesProviderPromptSize`、`TestAttachRuntimeNoticeKeepsSystemFirst`（含无 system 与 `parts` 两例）；`go test ./internal/agent/... ./internal/handler/ -count=1` 全绿。

### 2.13 长问答的时间去哪了：压缩降频、摘要瘦身、工具结果截断（v3.31）

一次 13 分 6 秒的问答（同一问题、6 轮、5 次工具调用）按日志拆开：

| 阶段 | 次数 | 耗时 | 占比 |
| --- | --- | --- | --- |
| 上下文压缩（LLM 摘要） | 7 | 约 709s | 90% |
| 正常推理轮次（LLM） | 6 | 约 75s | 10% |
| 工具执行（检索 / 读文档） | 5 | 0.6s | <0.1% |

原因不是「模型慢」一句话能概括的，而是三件事互相放大：

1. **估值偏低让压缩每轮都触发**：日志反复报 `estimate is 40% below the provider's count (predicted=9971 actual=16646)`。压缩按估算判定「超阈值」，压完 10576 → 9971（只释放 5.7%），下一轮工具又塞回约 8k token，于是再压。
2. **每次压缩都是一次长文本生成**：completion 1000～3072 token，而该网关实测约 18 token/s，单次压缩 55～166 秒。
3. **工具结果过大且重复**：`read_document` 单次回 20k 字符，同一篇文档在第 3/4/5 轮被分别以 `offset=42`、`offset=83` 重读。

改动：

| 优化 | 位置 | 做法 |
| --- | --- | --- |
| 压缩降频 | `internal/agent/observe.go` | 新增 `coolingDown` + `compactionCooldownRounds = 3`：阈值压缩成功后 3 轮内不再压，只走 `trimToolResults`（不产生任何生成）；`minFreedFraction` 20 → 10（压出不足 10% 视为没压动）；`ReasonOverflow`（上游拒绝）不受冷却限制 |
| 摘要瘦身 | `internal/agent/compaction/settings.go` | `summaryBudgetCeiling = 1024`、`summaryBudgetFloor = 512`：单次摘要上限从「预留预算」压到 1024 token，近期历史仍由 `KeepRecentTokens` 原文承担 |
| 工具结果截断 | `internal/agent/tools/read_document.go` | `readDocumentPageBudget = 6000`（单页字符上限，超了给 `next_offset`）；`alreadyReturned` 按会话记录 (文档, offset)，重复读返回 `<already_read/>` 指针；按 query 检索的结果保持原上限（已是命中片段，不含整页） |

回归：`TestCoolingDownSkipsConsecutiveThresholdCompactions` / `TestCoolingDownNeverDefersOverflowRepair` / `TestCoolingDownBeforeAnyCompaction`、`TestSummaryBudgetIsCapped` / `TestSummaryBudgetFloorOnSmallWindows`、`TestReadDocumentPageStaysWithinPageBudget` / `TestReadDocumentRepeatPageIsSuppressed`；`go test ./internal/agent/... ./internal/handler/ ./internal/application/service/ -count=1` 全绿。

预期效果：同规模问答的压缩次数从 7 次降到 1–2 次，单次压缩从 100～150 秒降到 40～60 秒；工具执行仍是秒级。注意**前端等网关侧还有一件事可做**：vLLM 未开 `--enable-prefix-caching` 时 `cached_tokens` 恒为 0，每轮都重新 prefill 15k token，这部分优化不在本仓。

### 2.14 压缩成本与作答净化（v3.32）

v3.31 之后同一台机器再测一轮（问题「CRADA 协议具体指的什么内容，请进行总结」，6 次工具调用）：

| 阶段 | 次数 | 耗时 | 占比 |
| --- | --- | --- | --- |
| 上下文压缩 | 3 次（共 10 次 LLM 调用） | 158s + 163s + 111s = 432s | 91% |
| 正常推理轮次 | 7 | 约 14s | 3% |
| 工具执行 | 6 | 约 2s | <1% |
| 最终作答 | 1 | 7.9s | 2% |

三个成因：

1. **阈值被作答预算挤低了**：日志 `Context at 16861 tokens, over the 12288 threshold (window=32768, reserved=20480)`——预留 20480 是按「最终作答要 24576」算的，可一轮 ReAct 只需要写一次工具调用。
2. **压缩先付费、后考虑裁剪**：每轮都先花一次生成，再考虑裁工具结果；而这次的历史里几乎全是工具结果。
3. **一次压缩要 4 次调用**：历史摘要与分轮前缀各一次，又各自撞上 1024 token 上限被判「不完整」而重试一次，最后仍 `degraded=true` 回退原始存档——钱花了，摘要还被丢弃。

改动：

| 优化 | 位置 | 做法 |
| --- | --- | --- |
| 轮次预算封顶 | `internal/agent/const.go`、`internal/agent/think.go` | `roundOutputTokenCeiling = 4096`：ReAct 轮次取 `min(配置预算, 窗口一半, 4096)`，最终作答仍用完整预算；`reserveTokensFor` 改用轮次预算（16384 下限托底），32k 模型阈值 12288 → 16384 |
| 先裁剪再摘要 | `internal/agent/observe.go` | `manageContextWindow` 超阈值时先 `trimToolResults`，裁完低于阈值就直接返回；仍超才 `runCompaction` |
| 压缩单次化 | `internal/agent/compaction/compactor.go` | `validateSummary` 接受被 token 上限截断但 ≥200 字符的摘要（不再重试）；`smallTurnPrefixTokens = 1500` 以下的 split-turn 前缀直接存档，不再单独生成 |
| 作答净化 | `internal/agent/finalize.go` | `answerLeakProbe` 在流头探测 `<tool_call` / `<function=` / `<|tool_call` / `<|python_tag|>`；命中则整段丢弃，流结束仍无正文时发 `leakedToolCallNotice`（说明已执行步数并提示回复「继续」） |

回归：`TestContextCompactionThresholdReservesRoomForTheReply`（阈值 = 窗口 − 16384）、`TestStreamThinkingToEventBus_SetsCompletionTokenBudget`（轮次预算 4096）、`TestContextCompactionDoesNotRunEveryRound`（先裁剪、零 LLM 调用）、`TestAnswerLeakProbeDropsAToolCallAtTheHead` / `TestAnswerLeakProbePassesProseThrough` / `TestAnswerLeakProbeKeepsMarkupThatOnlyLooksLikeATag`、`TestOverflowRecoveryLearnsContextWindow`（轮次预算恒定 4096，作答预算随窗口收敛到 16384）；`go test ./internal/agent/... ./internal/handler/ -count=1` 全绿。

预期效果：同规模问答的压缩次数从 3 次（10 次调用）降到 0–1 次（1–2 次调用），压缩耗时从 432s 降到 0–60s 量级；即使模型再次把工具调用当正文，用户看到的也是说明而不是一串 URI。

### 2.15 压缩为什么还在花时间、调用为什么停不下来（v3.33）

v3.32 之后的两轮现场（同一问题「CRADA 协议具体指的什么内容」）：

| 轮次 | 工具调用 | 总时长 | 压缩次数 / 压缩调用 | 结果 |
| --- | --- | --- | --- | --- |
| 第一轮 | 50 次（上限） | 10m14s | — | 触顶后合成，合成又吐工具调用 → 兜底说明 |
| 「继续」那轮 | 24 轮 | 14m36s 仍在跑 | 7 次 / 14 次 LLM 调用 | 未答完 |

两条新原因：

1. **压缩开着思考**。日志每次压缩都先出现 `[LLM Stream] First reasoning chunk … preview="We"`，然后约 55 秒才出第一个摘要字符——1024 token 的 reasoning 在 18 token/s 的网关上就是 55 秒。一次压缩 2 次调用（历史 + 分轮前缀），7 次压缩 = 14 次调用 ≈ 727 秒，占 83%。
2. **模型在原地打转**。50 轮全是 `finish=tool_calls, content=0 chars, tools=[read_document]`，参数几乎相同（`query: "7.1"`/`"7.3"`/`"7.4"`），工具回「无匹配」，模型换个节号再试。没有任何机制指出「这个文档里没有这些节号」。

改动：

| 优化 | 位置 | 做法 |
| --- | --- | --- |
| 压缩关闭思考 | `internal/agent/compaction/compactor.go` | 摘要请求 `Thinking: &false`（`ReasoningOff`）：摘要是转写不是推理，之前每个摘要都在写一段 reasoning 再写结论 |
| 冷却延长 | `internal/agent/observe.go` | `compactionCooldownRounds` 3 → 6：每次压缩至少让模型用满它买来的空间 |
| 重复调用守卫 | `internal/agent/act.go`、`engine.go` | `noteSuccessfulCall` 记录已成功返回的「工具 + 规范化参数」；`noteRepeatedCall` 在第 3 次重复时拒绝执行并回「已运行 N 次，结果不会变，请换参数/整篇阅读/直接作答」，第 6 次改为「停止调用工具，立刻作答」。只统计成功调用，失败调用的重试与转向逻辑不受影响 |

回归：`TestNoteRepeatedCallRefusesIdenticalCalls`、`TestNoteRepeatedCallTellsTheModelToStopAtTheLimit`、`TestCanonicalCallArgsIgnoresKeyOrder`（参数顺序不同不算新调用）、`TestCoolingDownSkipsConsecutiveThresholdCompactions`（按常量断言冷却终点）；`go test ./internal/agent/... ./internal/handler/ -count=1` 全绿。

预期：单次压缩从约 55 秒降到 5–10 秒，压缩总耗时从 727 秒降到 60 秒量级；同一检索的第 4 次起不再执行，模型会被明确要求作答，不再出现「50 次工具调用却没有任何正文」。

### 2.16 逐页读大文档：prefill 才是这轮的开销（v3.34）

v3.33 之后现场（correlation `poP7FYPUyDlj`，15:12:08 → 15:18:53）：

| 项目 | 数值 |
| --- | --- |
| 总时长 | 6 分 45 秒（405s，47 轮） |
| 压缩 | **1 次，28 秒**（v3.33 生效：思考已关、冷却 6 轮） |
| 工具调用 | 46 次 `read_document`，1 次检索 |
| 每轮 prompt | 21.5k–21.7k token |
| 每轮 completion | 39 token |
| 每轮耗时 | 6–10 秒 |
| 缓存命中 | `cache_read=0`（50 次调用全为 0） |

也就是说：**这一轮的时间几乎全是「把 21.5k 的提示词重新喂一遍」**。模型在读一篇 181 个分块的文档，每页 13 个分块（`offset: 20 → 33 → 46 …`），46 轮才读完；每读完一页，这一页就永久留在上下文里，下一轮的 prefill 又要把它算一遍。45 次 trim 已经在压缩工具结果，但上下文的下限仍是「已读的全部内容 + 工具 schema（17 个）」。

改动：

| 改动 | 位置 | 做法 |
| --- | --- | --- |
| 单页预算 6000 → 12000 字符 | `internal/agent/tools/read_document.go` | 同规模文档的翻页轮次减半，等于把「每页一次全量 prefill」的次数减半 |
| 翻页提示 | 同上 | 每页末尾追加 `<reading_note>`：已读 x/total 块、逐页读完整篇每页都多付一次全量 prefill、按主题问就用 `query` 直接跳、够答就现在作答 |

回归：`go test ./internal/agent/tools/ -count=1` 全绿（含 `TestReadDocumentPageStaysWithinPageBudget`、`TestReadDocumentRepeatPageIsSuppressed`）。

剩下的最大一项不在本仓：网关未开 `--enable-prefix-caching`，`cache_read` 恒为 0，同一份 21.5k 前缀每轮都重新 prefill。开启后这类多轮检索的耗时通常能降一半以上（前缀命中后每轮只算新增部分）。

### 2.17 按需阅读：先给目录，再跳读（v3.35）

v3.34 之后的事实：单页 12000 字符把 46 轮减到二十几轮，但每轮仍是 21.5k 前缀的全量 prefill。模型慢的根本原因是**不知道该读哪一页**——181 个分块只能从头翻。

做法（`internal/agent/tools/read_document.go`）：

| 环节 | 实现 |
| --- | --- |
| 触发条件 | 首次按序读取：`offset == 0`、无 `query`、文档分块数 > 20 |
| 骨架来源 | 逐块取标题：块内容首个 Markdown 标题行 → 索引期 `ContextHeader` 的最后一级 → 无标题则不参与 |
| 折叠 | 连续同标题的分块合并成一段，渲染成 `- 2 授权范围 (chunks 15-29, read with offset=15)` |
| 上限 | 最多 40 行 / 2400 字符；超出部分写成「还有 N 段未列出，用 query 定位」，防止骨架本身变成新的上下文负担 |
| 后续页 | 只在第一页给骨架；翻到第 2 页以后不再重复（页内已在某节中） |

回归：`TestReadDocumentFirstPageOffersASectionOutline`（骨架含四节标题、`chunks 15-29` 折叠正确、给出 `offset=45` 跳转位）、`TestReadDocumentLaterPageSkipsTheOutline`、`TestReadDocumentShortDocumentHasNoOutline`；`go test ./internal/agent/... ./internal/handler/ -count=1` 全绿。

预期：一份 181 分块的长文档，从「46 轮翻完」变成「1 轮拿骨架 + 2～4 轮跳读」；按每轮 8 秒算，从约 6 分钟降到 30 秒上下（若网关开启前缀缓存还会更快）。

### 2.18 TTS 流式朗读（v3.36 / v3.37 集成）

助手消息气泡右侧新增朗读按钮（`sound` 图标），点击后把消息文本转成语音，边合成边播放。

**后端**（`internal/handler/session/tts.go`）：

| 环节 | 实现 |
| --- | --- |
| 接口 | `POST /api/v1/sessions/synthesize-stream`，请求体 `{ text, model_id?, voice?, speed? }` |
| 模型解析 | `resolveTTSModel(ctx, modelID)`：从 `ctx.Value(types.TenantInfoContextKey)` 取 tenant；若 `model_id` 非空则按 ID 查找并校验类型为 `TTS`；否则自动找该 tenant 下第一个 `ModelTypeTTS` 模型 |
| 客户端 | `openaitts.NewClient(ttsModel.Parameters.BaseURL, ttsModel.Parameters.APIKey, ttsModel.Name, ttsModel.ID)` 创建 OpenAI 兼容 TTS 客户端 |
| 文本预处理 | `tts.StripMarkdown` 去掉代码块/加粗/链接/标题/引用/水平线，避免把标记符念出来 |
| 分块 | `tts.SplitTextForTTS` 按句子边界（。！？.!?）→ 逗号（，,;；）→ 空格断句，每块 ≤300 字符 |
| 合成 | 并行最多 3 块，调 `client.Synthesize(ctx, &SynthesisRequest{Text, Voice, Speed, Format})`，走 SSRF 安全通道 |
| 推送 | SSE 三事件：`chunk`（base64 音频 + index/total/format）、`error`（单块失败，`recover=true` 表示后续块仍会继续）、`done`（总时长 + 总块数） |
| 限制 | 文本 >10000 字符时返回 400；单块合成超时 30s |

**前端**（`frontend/src/composables/useStreamingTTS.ts`）：

| 环节 | 实现 |
| --- | --- |
| 接收 | `fetch` + `ReadableStream` 读 SSE，按 `event:` / `data:` 解析 |
| 播放 | `AudioContext.decodeAudioData` 解码 → 队列缓冲 → `AudioBufferSourceNode` 顺序播放，边收边播 |
| 状态 | `idle` / `connecting` / `playing` / `paused` / `ended` / `error`，按钮图标随状态切换 |
| 控制 | 播放中点按钮暂停（`AudioContext.suspend`），再点恢复（`resume`）；停止则清空队列 + 关闭 AudioContext + abort 请求 |
| 进度 | `progress = (已播放块数 / 总块数) × 100`，`totalDuration` 为合成总时长 |
| 模型 | `StreamingTTSOptions` 增 `modelId?: string`，透传到后端 `model_id` 字段 |

**集成**（`frontend/src/views/chat/components/botmsg.vue`）：

- 复制按钮后增朗读按钮，`ttsState === 'playing' || 'connecting'` 时显示暂停图标
- `handleTTS` 取 `props.content` 或 `props.session.content`，去 Markdown 后调 `ttsSynthesize`
- 完成弹 `MessagePlugin.success`，失败弹 `MessagePlugin.error`

**类型扩展**（`internal/types/model.go`）：新增 `ModelTypeTTS = "TTS"`、`ModelUsageBindingTTSModel = "tts_model"`。

**i18n**：六语言（zh-CN/zh-TW/en-US/ja-JP/ko-KR/ru-RU）在 `chat` 下增 `tts: { play, pause, noText, ended, error, connecting, playing, progress }`。

**安全**：合成请求走 `api.HTTPClient`（SSRF 安全通道），内网/本机地址需加入 `SSRF_WHITELIST` 才能调用。

**使用前提**：在模型管理页添加一个类型为 `TTS` 的模型（类型下拉里选「语音合成 / TTS」；Base URL 指向 OpenAI 兼容的 TTS 端点，填入 API Key 或 AppKey），内网/本机地址还要在「设置 → 数据与扩展 → 网络访问」里放行。保存前点「测试连接」（走 `POST /initialization/tts/check`）或保存后在「模型测试」里选 TTS 页签，输入一段文字点运行：后端会调 `/audio/speech` 合成并回报格式、字节数、时长（不回传音频），用来确认端点和凭据可用。

**预期**：一条 500 字的助手消息，从点击到开始播放约 1～2 秒（首块合成 + 网络），整体播放时长约 30～40 秒（正常语速）。

### 2.19 首启向导：三屏走完「从装好到问出第一句」（v3.43）

新装机器原来的第一步是一条七步长链：绑授权码 → 进设置 → 模型管理 → 新建知识库 → 上传文档 → 回对话页 → 选项目提问。现场最常见两种卡法：模型配好后不知道下一步该去哪；模型名手工抄错，直到第一次提问才吃 `400 model not found`。

向导把这条链压成三屏，落地判据是**本机没有任何模型配置**（`shouldShowFirstRun()` → `GET /api/v1/models` 为空且 `localStorage` 未记过完成）。判定失败一律放行——后端不可用时反而应该让用户用原界面自查，向导不能变成新的门禁。

| 屏 | 做什么 | 关键取舍 |
|---|---|---|
| ① 连接模型 | 选厂商模板预填 Base URL → 填 Key →「测试连接」拉起 `POST /api/v1/models/discover` → 从上游清单里点选「对话模型 / 嵌入模型」 | 只走 OpenAI 兼容一条路；模板只预填地址，不引入厂商 SDK 分支。模型名来自上游 `/models`，点选而不是手打 |
| ② 工作目录 | 系统目录选择框建项目 →「创建示例知识库」→ 上传前端生成的四段示例文档 | 示例库保证第一问一定能命中；用户也可以先跳过、之后自己建库 |
| ③ 第一个问题 | 预填「授权过期后还能继续使用吗？」→ 发送时自动带上示例库与项目 | 发送后立刻体验「回答 + 引用角标」，而不是让用户先去找自己的文件 |

两处容易漏的实现细节：

1. **嵌入维度必须当场探测**。远端嵌入模型创建时只落库不调用，`embedding_parameters.dimension` 默认 `0`；不探测的话要等到知识库第一次检索才报维度不匹配，那时用户已经以为装好了。向导在建模型后用 `debugModel(id, { input })` 取 `observations.dimension`，非零则 `PUT /api/v1/models/{id}` 回写。
2. **Key 只在创建时过一遍浏览器**。模型行保存后 `api_key` 不再回传（§2.8 同理），向导因此只允许「测试 → 创建」一次完成，不提供「稍后回填 Key」。

跳过入口（`稍后配置`）与「已是老用户」的情况都会写 `localStorage.oem_first_run_done_v1`，之后不再触发；刷新页面不会重复弹向导。

验收：

- 干净 profile 启动 → 绑码后落在 `/welcome` 第 1 屏；断开网络时「测试连接」给出分档错误而不是白屏；
- 用 DeepSeek / 硅基流动真实 Key 走完三屏 → 首次提问命中示例文档并带引用角标；
- 跳过向导 → 回对话页，模型管理里能看到手工创建的模型；
- 已有模型的机器升级后直接进对话页，`/welcome` 只有手动访问才出现。

### 2.20 检索质量评测与首答埋点（v3.44）

**要回答的问题**：客户在 POC 现场问「你怎么证明这套东西找得到答案」，此前的回答只有原理（向量检索 + 重排 + 引用），拿不出数字。

**为什么只测检索、不测生成**：生成侧每跑一次要付一次模型调用，结果还会随温度与模型版本漂移；同一份 20 题今天 70% 明天 65%，客户只会认为产品不稳定。检索侧的命中是确定性的——同一个 top-k、同一份索引，跑两次结果一模一样。所以 v3.44 先把「召回」钉死，生成侧的引用准确率留到下一版。

**评测集（`knowledge_eval_*` 三张表）**

```text
knowledge_eval_questions   每题：question / gold_answer / gold_chunk_ids / gold_knowledge_ids / note
knowledge_eval_runs        每次运行：status(running|done|failed) / top_k / total / hits / mrr
knowledge_eval_items       每题结果：hit / rank / matched_chunk_id / matched_title / top_titles
```

判分按优先级固定三条：**gold 片段 id 命中**（最可信）→ **gold 知识库 id 命中**（回答"哪个文档"）→ **标准答案文本包含**（normalize 后忽略空白与大小写，兜底）。命中率 = 命中题数 / 总题数；MRR = Σ(1/rank) / 总题数（未命中记 0，分母含全部题，不虚高）。

**接口**（`internal/handler/knowledge_eval.go`）

| 方法 | 路径 | 权限 | 说明 |
|---|---|---|---|
| GET | `/api/v1/knowledge-bases/:id/eval/questions` | Viewer | 取问题集 |
| PUT | `/api/v1/knowledge-bases/:id/eval/questions` | Contributor | 整表替换（拒空题、拒重复题、≤200 题） |
| POST | `/api/v1/knowledge-bases/:id/eval/runs` | Contributor | 启动一次评测（0 题 400；同库已有 running 400） |
| GET | `/api/v1/knowledge-bases/:id/eval/runs` | Viewer | 历史运行 |
| GET | `/api/v1/knowledge-bases/:id/eval/runs/:run_id` | Viewer | 运行详情 + 逐题结果 |
| GET | `/api/v1/knowledge-bases/:id/eval/runs/:run_id/export` | Viewer | CSV（BOM，Excel 直接打开不乱码） |

评测是异步的：`POST runs` 立刻返回 `running` 记录，后台 goroutine 逐题 `HybridSearch`，前端每 2 秒轮询直到 `done/failed`。任务在 `context.Background()` 上携带租户与用户身份运行——请求上下文一断（用户切页）不应把评测掐死。

**前端**：知识库编辑弹窗「管理」分组新增「检索评测」（`views/knowledge/settings/KBQualityEval.vue`）。表格直接编辑问题/答案/gold id（chunk id 以 `ch-` 开头，其余按知识库 id），也支持粘贴 JSON 数组整批导入；运行后显示命中率、MRR、命中数/总数、逐题排名与「实际检索到」；CSV 导出走新标签页，浏览器自带会话。

**首答埋点（`first_run_events`）**

只收安装维度：「向导开始 / 每屏浏览 / 测试连接 / 建模型 / 建示例库 / 完成 / 跳过 / 第一次提问」。三条硬约束：不收问题内容、不收文档名、不收模型 Key；前端 fire-and-forget（1.5 秒批量、失败静默丢弃），后端 allow-list 校验（未知事件直接丢弃）、单批 ≤50 条、`detail` 截 512 字符。`install_id` 是前端生成的随机 UUID，卸载重装即换新，不做设备指纹。

`GET /api/v1/first-run/summary`（Admin）聚合近 30 天：

- 安装数 / 向导开始 / 完成 / 跳过 / 问出第一句的安装数；
- **首答耗时中位数与 P90**（`first_question_sent − wizard_started`）；
- **`step_drops`**：向导开始了却没问出第一句的安装，按最后停留的那一屏归因——这是「卡在哪」最有用的一列；
- 最近 20 条原始事件（排障用）。

**验收**：`go test ./internal/handler -run 'TestEval|TestFirstRun'` 8 个用例全过（重复题拒绝、rank=2 命中且 MRR=0.25、空白无关的文本包含匹配、无题 400、CSV 表头、未知事件丢弃、300 秒中位数、step_drops 归因）；前端 `vue-tsc` 0 错、i18n 六语言 key 齐平（`localeKeyAudit` 16 项通过）。

### 2.21 目录增量同步（v3.45）

**为什么做**：知识库的检索质量取决于「新文档进没进来」。手工上传适合一次性导入，不适合周更目录；而 POC 现场最常被问的一句话就是「我有二十万份文件在一个共享盘上，怎么进」。v3.45 给的是最小闭环：绑定目录 → 后台扫描 → 新增/更新入库、改名去重、删除可撤销。

**界面**：知识库编辑弹窗「存储与数据」分组新增「目录同步」。绑定行显示路径、状态（同步中/已同步/异常）、上次扫描的「文件 N / 新增 N / 更新 N / 删除 N」与错误原因；操作只有「立即扫描」与「解除绑定」。扫描是后台任务，页面每 3 秒轮询状态，扫完自动停。

**判定规则**（`internal/application/service/dirsync_service.go`；`dirSyncDebounce=2s`、`dirSyncScanInterval=10m`）：

1. **收集**：沿目录走，跳过符号链接、超过 512MB 的文件与超过 20000 个文件的目录；每个文件算 `sha256`，相对路径作为键。
2. **登记消失**：本次没见到的活动路径先记进 `missing`，**不立刻删**——它可能只是改了名。
3. **逐文件判定**：未见过 → 导入并记索引；见过但哈希/大小/时间变了 → 重新导入并覆盖索引指向；路径消失但哈希命中另一活跃路径或历史删除行 → 视为**改名**，只改索引路径（`moved.Path` 被认领）。
4. **收尾删除**：没人认领的 `missing` 才软删知识，索引行留 `state=deleted`——文件原样回来时，同哈希直接复活，不重新解析。

**去重**：`CreateKnowledgeFromFile` 返回 `DuplicateKnowledgeError` 时，索引直接指向既有条目，而不是每轮扫描都报错重试。

**不做什么**：不写、不删、不改用户文件；不做双向同步；不做目录级 ACL。绑定与扫描需要库级写权限，读取用户文件用当前进程权限——所以「这台机器能读到的目录」才绑得上。

**验收**：`go test ./internal/application/service -run TestDirSync` 6 个用例全过（新增导入、同路径改内容重导、改名不重复、删除可撤销、只读文件跳过计数、重复内容复用既有条目）；前端 `vue-tsc` 0 错、`localeKeyAudit` 16 项通过。

### 2.22 Windows 受限命令执行、真机回归表与签名安装包（v3.46）

Windows 不能照搬 macOS 的 Seatbelt（`sandbox-exec` 是 macOS 独有），所以这里的选择是：**收窄命令面，而不是假装隔离**。

| 维度 | Windows 实现 | macOS 对照 |
|---|---|---|
| 隔离机制 | 无 OS 级沙箱；只读白名单 + 参数筛选 | Seatbelt profile（文件/网络/进程限制） |
| 能做什么 | 列目录、读文本、grep、取文件元信息、算哈希、查时间 | 同一套工具的全部能力 + 写入工作区 |
| 不能做什么 | 写文件、删文件、执行任意程序、访问工作区外路径、管道/重定向/脚本拼接 | 白名单目录外写入、联网 |
| 拒绝时机 | `Spawn` 之前（命令根本不会启动） | `Prepare` 阶段编译 profile |
| 失败语义 | `Err-denoted-*` 明确说明「为什么不允许」，不是「执行失败」 | 进程被内核拒绝，返回沙箱拒绝原因 |

实现位置：
- `internal/localsandbox/winhost/policy.go`：`ScreenCommand` 规则表（操作符、写动词、路径逃逸、白名单首词）+ `PowerShellArgv()`；无构建标签，可在任意平台跑单测。
- `internal/localsandbox/winhost/backend.go`：`//go:build windows` 的 `core.Backend` 实现（`Name() = windows-powershell-restricted`）；`Prepare` 只产出指纹，`Spawn` 先筛后跑。
- `internal/localsandbox/winhost/proc_windows.go`：窗口隐藏、进程树终止（`taskkill /T /F`）。
- `internal/localsandbox/shell_windows.go` / `shell_other.go`：平台 shell 分流；`NewService` 不再硬编码 bash。

签名与自查链路：

```powershell
# 已导入证书（推荐，密码不进命令行）
pwsh -File scripts/package-windows.ps1 -AppName "国研智研体" -Version "0.9.0" -SignCertThumbprint $env:WIN_SIGN_THUMBPRINT

# pfx 文件（密码走环境变量）
$env:WIN_SIGN_PFX_PASSWORD = "..."
pwsh -File scripts/package-windows.ps1 -SignCertPath .\certs\srit.pfx

# 校验交付物
Get-AuthenticodeSignature .\国研智研体-0.9.0-windows-amd64-Setup.exe | Format-List Status, SignerCertificate
Get-FileHash .\国研智研体-*.exe -Algorithm SHA256   # 与 SHA256SUMS.txt 对得上
```

真机回归表在 `docs/windows-regression-checklist.md`，每次出包整表跑；**15 条硬门槛**任一失败就不出包。表里刻意包含「普通用户 + 中文用户名 + 纯内网 + 企业管控软件」四种现场最常见的失败组合——这四种组合通过后，才有资格说「敢装」。

### 2.23 集中配置包：导出/导入模型与运维设置（v3.47）

**问题**：客户有 30 个部门、30 台机器，每台都要配模型（Base URL / Key / 类型 / 嵌入维度 / 并发）与 SSRF 白名单。没有批量手段时，交付现场是「人肉抄 30 遍」，3 天起步，且必然有抄错的机器在首次调用时才暴露。

**做法**：设置页新增「配置包」（平台分组，Admin+），导出/导入一份 JSON。

- **导出** `POST /api/v1/settings-bundle/export`：`{include_secrets, password}`。默认不含密钥；含密钥时口令必须 ≥8 位。
- **导入** `POST /api/v1/settings-bundle/import`：`{bundle, password, dry_run}`。dry-run 只输出报告不写库。
- **格式**：`format: "weknora-config-bundle"`、`version: 1`，`models[]` 记录非敏感参数与 `has_api_key` 布尔，`secrets` 段为 `{alg:"scrypt-aes256gcm", salt, nonce, data}`。
- **合并规则**：按 `type + name` 匹配；已存在则**只补空字段**（`mergeBundleModel`：空字符串/零值一律不覆盖本机），凭证只在本机 API Key 为空时补；`IsBuiltin` 或 `ManagedBy != ""` 的模型跳过；设置只认 `ssrf.whitelist`、`model.max_concurrency`、`conversation.max_answer_tokens` 三项，`normalizeSettingValue` 收敛 JSON 数字/逗号串，非法值记告警不中断。
- **加密**：scrypt（N=2^15, r=8, p=1, keyLen=32）+ AES-256-GCM；口令错一律「口令错误或配置包已损坏」，不区分。
- **前端**：`SettingsConfigBundle.vue` —— 导出卡（下载 `srit-config-bundle-<时间>.json`）、导入卡（选文件 → 校验 `format` → 预览 → 应用，变更表按模型/设置分组）。

**文件**：`internal/types/settings_bundle.go`、`internal/application/service/settings_bundle.go`、`internal/handler/settings_bundle.go`、`internal/router/routes_infra.go`（`RegisterSettingsBundleRoutes`）、`frontend/src/api/settingsBundle/index.ts`、`frontend/src/views/settings/SettingsConfigBundle.vue`。

**单测**（`internal/application/service/settings_bundle_test.go`，9 例全绿）：加密回环、错口令、缺口令报错、空字段不覆盖、补 Key 不清 URL、normalize、dry-run 不写、真实导入写入、拒异格式/高版本/列表失败。

### 2.24 岗位专家包：预置提示词与工具，选一次即生效（v3.48）

**问题**：客户现场最常听到的一句是「模型能用，但我不知道怎么让它按我们岗位的规矩干活」。写提示词、调温度、挑工具、调检索阈值，这些都被要求给了使用者——而他们要的只是「一个懂公文的人」。

**做法**：把「角色 + 规矩 + 工具口径」固化成内置岗位专家包，对话页顶栏选一次，本会话每轮按它执行。

| 包 | id | 干什么 |
|---|---|---|
| 政策研究员 📜 | `builtin-expert-policy` | 结论必须落到「（依据：文件名 第X条）」；检索不到就说没有依据并指出缺哪类文件；对比新旧版逐条列增/删/改；有效期、适用对象、审批层级原样引用 |
| 公文写作 📝 | `builtin-expert-draft` | 先确认文种/对象/时限（缺哪问哪、一次一问），按「标题→主送→正文→落款」成稿，`write_file` 落到 `草稿/日期-文种-主题.md`，对话里给摘要 |
| 合同审阅 ⚖️ | `builtin-expert-contract` | 逐条读，问题写成「条款号→原文摘录→风险等级→建议改法」；专查六类常见缺失（争议解决、违约责任对等、保密与知识产权、付款验收节点、不可抗力、解除条件）；结论只给三档 |

**机制**：
- 数据源 `config/builtin_agents.yaml`，复用既有内置智能体机制（i18n 名称/说明/图标、按租户解析、不入库也能用）。**新增岗位包只加 YAML 一段，不改代码**——`id` 以 `builtin-expert-` 开头即自动进入专家包列表，顺序即文件顺序。
- 端点 `GET /api/v1/expert-packs`（Viewer）：只返回 `id/name/description/avatar`；**提示词、工具白名单、检索参数一律不下发**（它们是服务端行为，下发只会让「改个包」变成改两处）。
- 路由单独注册、不受 `FeatCutAgents` 影响：OEM 裁掉的是智能体**管理**，不是「按岗位干活」。
- 前端：`chat/index.vue` 顶栏「专家」下拉（默认助手 + 各专家包），选择存 `localStorage`，发送时只接受**本次已加载列表里**的 id（防历史脏值指向已废弃助手），否则回退智研助手。

**边界**：专家包只改提示与工具口径，不改模型、不改知识库范围（仍按用户所选库检索）；技能类产出（PPT/Word）仍走技能包，专家包只负责「怎么说、怎么判」。

**验证**：`go test ./internal/types/ -run TestBuiltinAgentsYAMLIsValid`（YAML 可解析、每个专家包有名称/说明/提示词、必须是 smart-reasoning、至少三包）、`go test ./internal/handler/ -run TestListExpertPacks`（列表只含专家包、提示词不泄露、无租户不 500）、`vue-tsc` 0 错、`vite build` 18.40s。

### 2.25 明确不做的能力与复审条件（v3.49）

产品线只有一条：**单机、内网、可解释的文档问答与写作助手**。凡是把「单机」变成「平台」的能力，一律不做。

| 能力 | 当前实现状态 | 为什么不做 | 替代路径 |
|---|---|---|---|
| 多步骤工作流 / 定时自动化（编排平台） | `FeatCutAutomation = true`，路由不注册，前端无入口 | 单机用户的工作流是「打开文档、问一句」，不是画 DAG；编排意味着运行态、重试、监控、可视化四套系统，维护成本超过整个产品 | 岗位专家包把「步骤」写进提示词；确实要批处理的，用目录同步 + 命令行 |
| MCP（MCP Server / 端点 / OAuth） | `FeatCutMCP = true`，`/api/v1/mcp*` 不注册，能力位 `settings.mcp` 报 `route_not_registered` | MCP 的价值在「接外部工具生态」，而客户环境是纯内网、工具是本地文件；开放等于把任意工具调用引入内网，信任边界没法讲清 | 内置技能（office-docs 等）+ 目录同步 + 受限命令执行 |
| 浏览器自动化技能 | `FeatCutBrowserSkill = true`，`/api/v1/me/browser` 等不注册 | 需要常驻浏览器与登录态，单机交付无法保证客户内网可达；失败模式（弹窗、验证码）不可解释 | 联网搜索（只读、走白名单）+ 用户手动下载后入库 |
| 知识图谱 / 多跳检索（GraphRAG） | `FeatCutGraph = true` | 构建成本（实体抽取、图谱存储、路径规划）与单机知识库的规模（几万份文档）不匹配，收益在 POC 里几乎测不出来 | 混合检索 + 分块重排 + 文档目录骨架（v3.35） |
| 第三方数据源同步（爬虫、SaaS 连接器） | `FeatCutDataSource = true` | 每个连接器都是一份凭证管理与限流逻辑，还要跟着对方 API 改；单机客户要的是「把我共享盘里的文件变成知识」 | 目录增量同步（v3.45）覆盖 90% 场景 |
| 自建智能体管理（CRUD 智能体） | `FeatCutAgents = true`，管理接口不注册 | 让客户自己配提示词＝把提示词工程转嫁给不会写提示词的人，最后都配成一句「你是助手」 | 岗位专家包（v3.48），出厂即用、要新品就加 YAML |

**三条复审条件**（同时满足才重新评估，缺一条都不启动）：

1. **付费证据**：≥3 个客户在合同里为该项单独列预算（不是口头说「以后可能要」）。
2. **可度量价值**：能在客户现场用 20 题评测集证明该项把命中率或完成时间改善了 ≥30%（沿用 §2.20 的评测口径）。
3. **维护预算**：该项上线后每年可分配的维护人力 ≥0.5 人，且不依赖单点专家。

**客户话术**（现场直接可用）：

- 「我们不做 MCP 和工作流编排，是因为这套东西的价值在『接一堆外部系统』，而您这里的系统都在内网、也没有对外开放的 API；真接了，出了问题我们没法替您定位。」
- 「您要是需要『按合同模板审一遍』『按公文格式起草』，我们有岗位专家包，选一下就是那个岗位的做法，不用您写提示词。」
- 「图谱和多跳我们评估过，在您这个文档量级上收益不明显、构建成本很高，我们把预算放在检索准确率和引用可核验上。」

**代码守卫**：`internal/router/product_boundary_test.go` 断言七个 `FeatCut*` 常量保持 true，并断言每个开关都真正被路由或能力位引用（防止「以为关了其实没关」）。要把任何一项翻回来，必须先改本节与 `router.go`，测试会拦住静默放开。

### 2.26 岗位专家包的维护方式（v3.60）

v3.48～v3.58 的专家包只存在于随包分发的 `config/expert-packs/builtin_agents.yaml`：改一句提示词要改 YAML、重新打 280MB 安装包、客户重装才能生效。v3.60 把「改包」变成系统设置里的一个表单动作。

**两种包的规则不同，这是设计上的取舍而不是漏做**：

| 包类型 | 存放 | 能改什么 | 删除的含义 |
|---|---|---|---|
| 出厂内置包（4 个） | YAML 仍是默认值，改了写一行覆盖 | 名称、说明、图标、提示词、工具白名单、知识库范围、检索参数、启停、排序 | 删掉覆盖行 → 恢复成 YAML 出厂值 |
| 界面新建包 | `expert_packs` 表 | 同上，id 形如 `builtin-expert-<随机 8 位>` | 真删除，对话页与自动化下拉立即消失 |

**仍保留 YAML 的三个理由**：

1. 新客户首装要有 4 个开箱可用的岗位，不能指望实施同学先点进去配。
2. YAML 包随版本升级可带默认值更新；覆盖行只存差异，升级不会被旧值卡住。
3. 客户现场常见「把我们的包复制一份改成他们的措辞」——表单做这个比 YAML 快；但把成品包分发给另一台机器，YAML 更稳（配置包导出只带模型与运维设置，不带专家包，避免把某个客户的定制泄露给另一个客户）。

**两条分发路径别混用**：对话页拿 `GET /api/v1/expert-packs`（id/name/description/avatar，任何登录用户可见），管理页拿 `/api/v1/expert-packs/admin*`（Admin，带提示词与全部参数）。提示词不进对话侧响应，避免普通用户在浏览器里看到内部话术。

**生效边界**：编辑只影响之后新建的会话与自动化记录；已经开着的会话用的是会话创建时解析好的执行者，不会中途换提示词——这条要写进实施说明，否则客户会以为「我改了提示词，正在聊的窗口怎么没变」。

**自动化里绑定专家包的行为**：自动化执行者下拉同时列出自建智能体与全部专家包；绑定后由服务端 `ResolveExpertPackAgent` 解析成完整智能体，停用或删除包会让该自动化在下次运行时回落默认助手（与「智能体已删除」同一条路径）。


## 3. 本地开发环境

### 3.1 工具链

| 工具 | 版本要求 | 本机实际 |
|---|---|---|
| Go | **1.26.x**（`go.mod`） | `tools/go`（1.26.0） |
| Node.js | ≥ 22（构建）/ 24.x 推荐 | `tools/node24` |
| pnpm | 10.x | 全局或 `corepack` |
| Wails CLI | **v2.12.0** | 仅桌面构建需要 |
| Rust | stable | 仅编译 `anydoc` 解析库需要（首次 10~20 分钟） |
| Xcode CLT | 最新 | macOS 桌面构建（cgo / sqlite3 / seatbelt） |

### 3.2 必设编译环境变量（**踩过的坑，100% 复现**）

本机 shell 可能带 `GO111MODULE=off`，且默认缓存目录不可写：

```bash
export GO111MODULE=on
export GOPROXY=https://goproxy.cn,direct
export GOCACHE=$PWD/../tools/gocache
export GOMODCACHE=$PWD/../tools/gomodcache
```

典型报错：

```
cannot find package "github.com/Tencent/WeKnora/..."
failed to initialize build cache at .../Library/Caches/go-build: operation not permitted
go: could not create module cache: mkdir /Users/xxx/go: operation not permitted
```

> ⚠️ `go.mod` 末尾当前**仍带本地 replace**：
> ```
> replace github.com/shoenig/go-m1cpu => ../tools/go-m1cpu-patched
> ```
> 它让本机能绕过 `go-m1cpu` 在受限环境的 SIGSEGV，但**脱离本仓库 `tools/` 目录就编译不了**。
> 交给客户或 CI 之前，必须删除该行（或恢复上游依赖），否则 `go build` 直接找不到模块。

### 3.3 获取源码

```bash
git clone --depth 1 https://gh-proxy.com/https://github.com/Tencent/WeKnora.git weknora_src
cd weknora_src
git checkout cbdceba        # 本次改造的基线提交
# 然后把本仓库 weknora_src/ 的改造覆盖进来（或直接使用交付源码包）
```

### 3.4 本地起后端（SQLite，与桌面交付一致）

桌面交付与本地开发共用同一套存储：本地 SQLite（`sqlite-vec` + FTS5 全文索引）+ 本地文件目录，
不需要 Postgres / Redis / Qdrant。当前 `weknora_src/.env.lite` 就是这一套：

```bash
DB_DRIVER=sqlite
DB_PATH=/abs/path/weknora_lite_home/data/weknora.db
RETRIEVE_DRIVER=sqlite          # sqlite-vec + FTS5 全文索引
STORAGE_TYPE=local
LOCAL_STORAGE_BASE_DIR=/abs/path/weknora_lite_home/data/files
STREAM_MANAGER_TYPE=memory      # 无 Redis
OLLAMA_BASE_URL=http://127.0.0.1:11434
ENABLE_GRAPH_RAG=false
```

```bash
go build -tags "sqlite_fts5" -o /tmp/weknora-app ./cmd/server
ENV_FILE=.env.lite /tmp/weknora-app
curl -s http://127.0.0.1:8080/health      # {"status":"ok"}
```

> `sqlite_fts5` tag 不能省：全文索引依赖它，缺了会在建表/检索时报错。
> `.env.lite` 里没有 `SERVER_PORT`，默认 **8080**；与前端 `vite` 默认代理目标一致。
>
> 这条 `cmd/server` 路径只用于本地开发与接口调试；**对外交付只有 `.app`**。
> 历史上那套 Postgres + Redis + Qdrant 的 Docker 联调栈已随 Docker 形态一并移除。

### 3.5 前端开发服务器

```bash
cd frontend
pnpm install --registry=https://registry.npmmirror.com
VITE_DEV_PROXY_TARGET=http://127.0.0.1:8080 \
  node_modules/.bin/vite --port 5173
```

`vite.config.ts:51-54` 的默认目标是 `http://localhost:8080`；后端换端口时必须用环境变量覆盖，否则 `/api` 全部 502。

### 3.6 初始化账号（不需要手工创建）

交付形态里**没有注册也没有登录**：首次启动时前端通过 Go 壳拿一次性令牌，
调 `POST /api/v1/auth/auto-setup`（头 `X-WeKnora-Desktop-Token`）静默建出本机账号，
固定 `admin@weknora.local`，随后被提升为系统管理员。入口页能进入的前提是**授权码已绑定**（见 §2.6）。

- 该接口只对 `Edition == "lite"` 开放，非桌面进程调用返回 403；
- 同一个前端在浏览器里直接打开（`cmd/server` 开发形态）拿不到 Go 壳令牌，因此会停在入口页并提示「请通过桌面版应用启动」；
- 若确实需要在开发形态里验证业务页面，可以在浏览器控制台伪造 `window.go.main.App.GetAutoSetupToken`，
  或直接用 `curl` 调一次 `/api/v1/auth/auto-setup` 后把返回的 `token` 写进 `localStorage.weknora_token`；
- **v2.6 起没有「用账号密码登录 cmd/server」这条路了**：密码登录/OIDC/注册接口整组关闭（§5.5）。
  想在 `cmd/server` 上做多人权限验证，把 `internal/middleware/auth.go` 的
  `PasswordAuthDisabled` 改成 `false` 重新编译即可（该开关同时决定路由是否注册与 `/auth/config` 的返回值）。

### 3.7 桌面端本地开发

```bash
cd cmd/desktop
wails dev            # 前端热重载 + Go 壳
# 或直接构建交付包：
bash ../../scripts/oem-build-lite.sh
```

`wails dev` 下没有 `.app` 包，`configureDesktopStorage` 不会重定向路径，
所以数据库/文件目录由当前 `.env` / `.env.lite` 决定。想模拟交付结构，用
`WK_PORTABLE_DIR=/tmp/portable` 让所有状态落到同一目录。

---

## 4. 源码改造清单

### 4.1 后端新增

```
cmd/desktop/            Wails 壳（license.go、reveal.go、desktop_version.go、desktop_webdir.go、desktop_env.go、VERSION.embedded）
third_party/go-m1cpu/   上游 v0.1.6 的纯 Go 补丁版（去 cgo init），随源码包交付（v2.2）
cmd/lic/                授权码 CLI（keygen / sign / verify）
cmd/licadmin/           发码管理端进程（私钥只存在于此）
internal/license/       码格式、Ed25519 签名、载荷（含 kid/rst）、状态机、存储、审计、liccmd、licadmin（HTTP+UI）
config/license/public.key       授权公钥（**版本库资产**，打包期注入客户端；v3.18）
scripts/license-key.sh          公钥取用/校验/注入的唯一实现，被两个打包脚本 source（v3.18）
scripts/check-license-keys.sh   三方 KID 一致性体检（版本库 / 发码端 / 安装包）（v3.18）
cmd/licadmin/keys.go            启动时打印公钥指纹与可粘贴的公钥 base64（v3.18）
internal/licenser/      运行时服务：缓存、定时重判、Gate() 单一闸门、HTTP handler
internal/middleware/license.go   请求级授权中间件（Auth 之后）
internal/hostdir/       已授权目录清单与严格匹配
internal/router/routes_project.go
internal/handler/project.go
internal/handler/host_project_picker.go     原生目录选择框桥接（仅桌面注入）
internal/handler/host_project_files.go      项目文件树（5000 条/6 层/200MB 边界）
internal/handler/session/project_file_ref.go
internal/handler/document_convert.go            旧版 Office → Markdown 转换端点（v3.10，anydoc）
internal/router/routes_document_convert.go
internal/handler/testdata/legacy/               .doc/.ppt 转换测试样例（v3.10）
internal/application/repository/project.go
internal/application/service/project.go
internal/application/service/artifact_turn_writes.go
internal/agent/tools/turn_write_hook.go
internal/types/project.go
internal/types/interfaces/project.go
migrations/versioned/000137_project_entity.{up,down}.sql
migrations/sqlite/000053_project_entity.{up,down}.sql
```

### 4.2 后端修改（按主题归并）

| 主题 | 文件 | 关键改动 |
|---|---|---|
| 裁剪开关 | `internal/router/router.go` | 新增 `FeatCut*` 常量组 + 条件注册；CORS 放行 `X-WeKnora-Desktop-Token`；lite/`WEKNORA_WEB_DIR` 下托管前端静态资源 |
| 裁剪能力清单 | `internal/router/deployment_capabilities.go` | 各项与 `!FeatCut*` 做与运算 |
| 启动自检 | `internal/router/operations.go` | `oemCutOperationDomains` / `oemCutOperationIDs` 豁免；`web_search_provider` **已移出豁免**（已放开） |
| Agent 管线 | `internal/router/routes_chat.go` | `/agent-chat/:session_id` 由 `FeatCutAgentChat` 控制（当前放开） |
| 授权接入 | `internal/router/routes_auth_tenant.go` | `RegisterLicenseRoutes` 恒注册；目录选择/项目文件路由 |
| 授权注入 | `internal/container/container.go` | `licenseServiceOverride` / `SetLicenseServiceOverride`；`authHandler.SetLicenseService`；`SetRuntimeSettingService` |
| 授权失败态 | `internal/licenser/service.go`、`cmd/desktop/license.go` | 新增 `licenser.NewFailed(reason)`：公钥损坏/授权目录不可用时进入「启用但不可校验」的失败态，业务接口全拒，不再退化成无限制运行 |
| 自动更新 | `cmd/desktop/update.go` | 更新源从写死的上游仓库改为可配置（`-ldflags main.updateRepo` 或 `WK_UPDATE_REPO`），默认关闭并明确提示 |
| 本机沙箱 | `internal/container/sandbox_host.go`、`sandbox_host_stub.go` | `desktop` 构建注入 host 后端；其他构建返回 nil，绝不无沙箱执行 |
| 会话 | `internal/handler/session/handler.go` | 创建会话时强制 `ResolveForSession`，项目目录覆盖客户端 `project_dir` |
| 认证 | `internal/handler/auth.go`、`internal/middleware/auth.go` | 桌面免密建号 + 授权闸门二次判定；桌面令牌头；v2.6 关闭账号密码认证面（`PasswordAuthDisabled` → 未注册 + 404 短路，`/auth/config` 回报 closed） |
| 配置 | `internal/config/config.go`、`config/config.yaml` | `conversation.max_answer_tokens`；`tenant.enable_cross_tenant_access` |
| 运行时设置 | `internal/application/service/system_setting.go` | 新增 `conversation.max_answer_tokens` 热更新项 + `ResolveIntSetting` 包级访问器 |
| 产物 | `internal/application/service/artifact_collector.go` | 桌面 host 沙箱下只收集「本轮写过的文件」 |
| 工具 | `internal/agent/tools/shell_exec.go`、`sandbox_write.go` | 写入路径上报、shell 串行化 |
| 提示词 | `config/builtin_agents.yaml`、`config/prompt_templates/*` | 内置 agent 与系统提示按 OEM 调整（写文件能力相关） |

> `go.mod` 的两处 replace：`firecrawl/anydoc/go => ./third_party/anydoc-go`（上游未发版，正常），
> `shoenig/go-m1cpu => ../tools/go-m1cpu-patched`（**仅本机，发布前删**）。

### 4.3 前端新增

```
src/config/oem.ts                     ★ 品牌/菜单/首页/授权位映射（前端单一配置源）
src/config/menuFeature.test.ts
src/api/{license,project,projectFiles}.ts
src/composables/useLicense.ts         模块级单例（路由守卫先于 Pinia 初始化）
src/stores/project.ts
src/components/ProjectTree.vue         侧栏项目树
src/components/chat/OemPluginPicker.vue
src/components/chat/OemRecallPicker.vue
src/views/project/ProjectList.vue
src/views/settings/AboutSettings.vue    系统设置「关于」页（v2.9，授权 + 版本合并）
src/views/chat/components/ChatProjectFilesPanel.vue
src/api/documentConvert.ts          旧版 Office 转换（v3.10）
src/composables/useDesktopFiles.ts   系统应用打开 / 文件管理器显示（v3.10，Wails 桥）
src/utils/artifactPanelMerge.ts + .test.ts
src/assets/img/project.svg / project-green.svg
public/oem/                           logo.svg / logo.png / logo-icon.png（无 favicon.ico；网站图标走 public/favicon.ico）
```

### 4.4 前端修改（主要）

| 文件 | 改动量级 | 说明 |
|---|---|---|
| `components/Input-field.vue` | +1101/− | 输入框重排：模型/召回/插件/联网/引用，移除项目下拉 |
| `components/menu.vue` | +596 | 项目树挂载、会话行复用、lite 隐藏项 |
| `views/creatChat/creatChat.vue` | +302 | 项目目录条、发送前项目校验、`project_id` 传递 |
| `views/auth/Login.vue` | **+313 / −1791** | v2.5 重写为唯一入口页（授权闸门 + 静默建会话），邮箱密码、注册、OIDC、忘记密码、密码规则、Swiper 全部删除 |
| `views/settings/UserProfile.vue` | **−292** | 删除「修改密码」行、弹窗与随之而来的强制重登逻辑 |
| `utils/desktopSession.ts` | 新增 86 行 | `persistLoginResponse` / `hydrateSessionFromToken` / `ensureDesktopSession`，入口页与守卫共用 |
| `components/SidebarLicenseBar.vue` | 新增 | v2.7 侧栏底部唯一入口：一行「已授权 / 剩余 N 天」，点进「系统设置 → 授权」；替代原 `UserMenu.vue` |
| `views/auth/Login.mobile.test.mjs`、`views/auth/registrationPolicy.ts`、`views/auth/registrationPolicy.test.ts` | 删除 | 断言的旧登录布局与注册策略已不存在 |
| `components/SessionSidebarRow.vue` | +174 | 会话行动作/置顶/重命名/批量 |
| `views/settings/Settings.vue` | +160 | 设置分区收敛；v2.4 注册「授权」分区（`isSectionSupported` 对 license 单独判断） |
| `config/settingsAccess.ts` | +4 | `license: 'viewer'` 角色门槛 |
| `i18n/locales/*.ts`（6 个） | 各 ~230 | 品牌与文案；**键名未动** |
| `router/index.ts` | +128/− | `/platform/projects`、授权闸门守卫、v2.5 删除 `/register` 并把会话逻辑收敛到 `desktopSession` |
| `stores/menu.ts` | +29 | 白名单 + 能力 + 授权位过滤 |
| `components/chat/SandboxSidePanel.vue` | +68 | Tab 收敛为产物/项目文件 |
| `views/chat/index.vue`、`ChatArtifactsPanel.vue`、`ChatReferencesDrawer.vue`、`useChatSandboxPanel.ts`、`artifactPanelMerge.ts` | 中等 | 沙箱、产物、引用、项目联动 |
| `utils/referenceSources.ts` | +54 | 新增 `wiki` 分类 |
| `utils/desktopProjectDir.ts` | +49 | 原生选择框封装 |
| `index.html` | 6 行 | 标题/描述/关键词/favicon 改为「国研智研体」；`lang` 改 `zh-CN` |
| `utils/request.ts` | 中等 | v3.11 新增 `getRangeChunk()`：带 `Range` 头取二进制；拦截器对 `arraybuffer` 响应补挂 `__weknoraStatus` / `__weknoraHeaders`（否则读不到 `Content-Range`） |
| `api/projectFiles.ts`、`views/chat/components/ChatProjectFilesPanel.vue`、`components/source-preview/PdfSourceViewer.vue`、`components/document-preview.vue` | 中等 | v3.11 大文件预览：`fetchProjectFileRange()` / `probeProjectFileSize()`、面板超 80MB 的 PDF 改走 Range、`PdfSourceViewer` 新增 `rangeSource` prop（`PDFDataRangeTransport`）、`DocumentPreview` 新增 `pdfRange` 透传 |
| `App.vue` | **−144** | `document.title = BRAND.name`；v2.6 删除 OIDC 回调处理（`decodeOIDCResult`/`persistOIDCLoginResponse` 等，接口已关闭） |

### 4.5 迁移

| 数据库 | 文件 | 内容 |
|---|---|---|
| PostgreSQL | `migrations/versioned/000137_project_entity.up.sql` | `projects` 表；`uq_projects_tenant_dir(tenant_id, host_dir) WHERE deleted_at IS NULL`；`uq_projects_default_per_tenant(tenant_id) WHERE is_default`；`sessions.project_id` + 索引 |
| SQLite | `migrations/sqlite/000053_project_entity.up.sql` | 同上（SQLite 部分唯一索引） |

> 项目是「归属于工作空间（tenant）」的资源，`TenantID` 即 workspace ID，沿用上游隔离模型。

---

## 5. 授权体系

### 5.1 设计目标与信任边界

- **离线可用**：客户内网没有授权服务器，用非对称签名做「离线激活」；
- **私钥不出厂**：签名私钥只存在于发码管理端（`cmd/licadmin`），客户端只带公钥；
- **机器绑定**：授权码写死机器指纹（物理网卡 MAC 聚合哈希），复制到别的机器直接失效；
- **按功能售卖**：四个功能位独立开关，菜单与 API 双层过滤；
- **失败可解释**：每种拒绝都有原因码 + 中文提示，避免「打不开又不知道为什么」。

### 5.2 授权码格式

```
WNL1.<base64url(payload_json)>.<base64url(ed25519_signature)>
```

- 前缀 `WNL1` 是**格式版本**，与载荷里的 `v` 独立（`v` 目前恒为 1）；
- base64url 无填充；复制时允许夹带换行/空格（`stripSpace` 容错）；
- 签名覆盖 payload_json 原始字节，改一个字段即签名失效。

载荷字段（`internal/license/license.go`）：

| 字段 | JSON key | 含义 |
|---|---|---|
| V | `v` | 载荷结构版本 |
| SN | `sn` | 授权序列号（发码台账主键） |
| FP | `fp` | 机器指纹（SHA-256 聚合） |
| MAC | `mac` | 绑定的物理网卡 MAC 列表（人工核对用） |
| IAT | `iat` | 签发时间（Unix 秒） |
| EXP | `exp` | 到期时间（Unix 秒；`0` 表示永久） |
| Feat | `feat` | 功能位：`kb` / `chat` / `ocr` / `office` |
| Lim | `lim` | 限额：`kb`（知识库数，v3.42 起**真实执行**，见 §5.14）、`seat`（保留字段，v3.42 起签发端不再写入），`0` = 不限 |
| Org | `org` | 单位（可选，展示用） |
| User | `user` | 使用人（可选，展示用） |
| KID | `kid` | 签发者指纹（v3.18）：公钥 SHA-256 前 8 字节的十六进制，16 字符。只用于排障与比对，不参与任何判定 |
| RST | `rst` | 复位位（v3.18）：`true` 表示这是「复位码」，客户端导入时丢弃历史到期水位。只有持私钥方签得出来 |

示例（结构示意，非真实码）：

```json
{"v":1,"sn":"SN-2026-0001","fp":"3f9c…","mac":["3c:22:fb:dd:ee:01"],
 "iat":1760000000,"exp":1791536000,"feat":["kb","chat","ocr","office"],
 "lim":{"kb":20},"org":"某某研究院","user":"张三",
 "kid":"c876a5dc4c5808c9"}
```

### 5.3 机器指纹

- 取**全部物理网卡** MAC（排除虚拟/回环），排序后聚合哈希；
- 载荷同时存 MAC 列表，用于人工核对与「换网卡不换机器」的客服判断；
- 判定优先用 MAC 列表匹配，指纹只作兜底；
- 网卡热插拔立即生效：每次判定现取 `CollectLocalMACs()`，不缓存。

### 5.4 状态机

`internal/license/state.go`（`GracePeriod = 7 * 24h`）：

| 状态 | 触发条件 | 行为 |
|---|---|---|
| `valid` | 未到期（或永久） | 全功能 |
| `grace` | 到期后 7 天内 | 全功能 + 提示续期 |
| `readonly` | 到期超过 7 天 | 停「产生新内容」的写入类：office 功能位、**OCR 解析（v3.42）**、**新建知识库（v3.42）**；状态里的功能位收敛为 `kb`+`chat`（OCR/office 从功能位移除），已有知识库的查看与检索照常可用 |
| `missing` | 无授权文件/无记录 | 业务接口全拒（入口页 `/login` 及其授权接口放行） |
| `invalid` | 机器不符、签名错、时钟回拨 | 同 missing，但原因更具体 |

补充规则：

- **永久授权**跳过时间判定；
- **时钟回拨**（当前时间早于历史最大观测时间 − 24h 容忍值）判 invalid，提示校准时钟而不是直接报废；
- **回滚防护（v3.18 重做）**：新导入的码若到期时间早于已用过的码，`CheckRollback` 在**保存前**拒绝。
  但「历史水位」只在**它确实还代表本机信任过的一张码**时才算数，判定拆成三步：
  1. `RecordTrusted(record, publicKey)` —— 用当前内置公钥去验现存记录里的那张码。
     验签通过 = 水位可信；验签失败（典型场景是客户端换了公钥）= 水位作废，新码直接放行，
     并把「旧授权码在当前公钥下已无法验签，历史水位作废」写进审计
     （`license_horizon_reset`，带原水位与新码到期日）；
  2. 载荷带 `rst: true`（发码方主动复位）时，无条件丢弃水位，同样记审计，
     原因写「导入复位码，发码方主动清空历史水位」；
  3. 其余情况照旧拦：`RollbackError{Horizon, Incoming}` 由 `internal/licenser/service.go`
     格式化成「这张授权码于 X 到期，早于本机已用过的授权（Y），无法导入」——
     **两侧日期都要写出来**，否则运维只知道被拒、不知道被哪个水位拒的；
- **审计**：每次应用/拒绝都写 `license-audit.jsonl`（含时间、动作、序列号、原因）。

### 5.5 生效点与 HTTP 语义

`internal/licenser.Service.GateFor(method, path)` 是唯一判定出口（`Gate(path)` 是它不区分方法的简写），被三处共用：

1. `middleware.License`（挂在 `Auth` 之后）；
2. 登录 `POST /api/v1/auth/login`——**v2.6 起该路由不再注册**（请求在 `middleware.Auth` 就 404），保留判断只为将来把 `PasswordAuthDisabled` 关掉时不漏闸；
3. 桌面静默建号 `POST /api/v1/auth/auto-setup`（v2.5 起这是交付形态里唯一的会话建立路径）。

挂载在 Auth 之后、返回 **403**（不是 401）——避免前端 401 拦截器把用户踢回入口页形成死循环。

| 原因码 | 场景 | 前端表现 |
|---|---|---|
| `LICENSE_MISSING` | 无授权，**以及 `invalid` 状态**（机器不符/签名错/时钟异常；原因写在 message 里） | 跳入口页并显示具体原因 |
| `LICENSE_EXPIRED` | readonly 下调用生成类接口 | 提示续期 |
| `LICENSE_FEATURE_DENIED` | 授权里没有该功能位 | 提示「当前授权未包含「X」功能」 |

只读期被拒的文案会带上具体功能（「授权已过期，OCR 识别 功能已停用，续期后可恢复。已有资料仍可查看。」），
不再只有一句「已过期」；限额被拒走的是业务 400 而不是闸门 403，见 §5.14。

> `CodeLicenseInvalid = "LICENSE_INVALID"` 只是**定义了但当前没有任何分支返回**。
> 机器不符、签名错、时钟回拨都走 `default` 分支，返回 `LICENSE_MISSING` + `describeBlock(ev)`
> 的详细文案。前端如果按 code 做分支，不要假设 `LICENSE_INVALID` 会出现。

无需授权也放行（严格等值匹配）：`/api/v1/license`、`/api/v1/auth/{login,auto-setup,config,refresh,logout,me,oidc/config}`、`/health`。

> 其中 `login` / `oidc/config` 在 v2.6 已被整组关闭（404），白名单条目保留是为了「开关改回 false 后」语义不变。

功能位与路径前缀：

| 功能位 | 拦截前缀 | 中文名 |
|---|---|---|
| `kb` | `/api/v1/knowledge-bases`、`/api/v1/knowledge` | 知识库 |
| `chat` | `/api/v1/agent-chat`、`/api/v1/knowledge-chat` | 对话问答 |
| `ocr` | `/api/v1/knowledge/image`、`/api/v1/knowledge/ocr` | OCR 识别 |
| `office` | `/api/v1/artifacts`、`/api/v1/skills` | 文档生成（PPT/Word/Excel） |

会话管理接口不受功能位限制（否则授权降级后连历史都打不开）。

> **注意**：`readonly` 状态仍是**负面清单**（停写入类），而不是白名单。
> 理由：白名单要枚举几十个接口，漏一个就让老用户打不开自己的资料；负面清单漏一个只是「过期后某项还能用」。
>
> v3.42 之前这个负面清单只显式拦 `FeatureOffice`，OCR 与「新建知识库」在只读期实际仍会放行
> ——用户在过期的机器上还能解析新扫描件、还能建库，与状态页写的「只读」互相矛盾。
> 现在由 `license.ReadOnlyAllows(feature)` 统一决定：`kb`/`chat` 放行，`ocr`/`office` 拒绝；
> 另加一条**方法级**规则 `IsKnowledgeBaseCreation(method, path)`：`POST /api/v1/knowledge-bases`
> 及其 `/copy`、`/duplicate` 后缀在只读期拒绝，而同一前缀下的
> `POST /api/v1/knowledge-bases/{id}/hybrid-search` 照常放行——**只看路径会把检索误伤成写操作**，
> 这是把它做成 `GateFor(method, path)` 而不是继续加路径前缀的原因。

### 5.6 前端行为

- `useLicense` 是**模块级单例**（不落 Pinia）：路由守卫在 store 初始化之前就会读它；
- `enabled=false`（非桌面/无公钥）时 `canUse()` 恒真、`blocked=false`，界面与普通版一致；
- `state` 默认 `'valid'`，避免首帧闪出「绑定授权」卡片；
- 菜单过滤调用 `canUse(feature)`：知识库→`kb`、对话→`chat`、插件市场→`office`；
- `remainingDays`：永久授权返回 `-1`。

### 5.7 发码端

#### licadmin（图形化，私钥唯一存放处）

```bash
./licadmin -data ./licadmin-data -addr 127.0.0.1 -port 8091
# 首次部署（私钥不存在）必须显式生成：
./licadmin -data ./licadmin-data -init-key
# 打包成 .app：
bash scripts/package-licadmin.sh   # → 国研智研体授权管理.app
```

> **私钥缺失不再自动生成（v3.18）**：以前启动时若找不到 `private.key`，程序会**静默**生成一对新密钥、
> 只在 stderr 打一行提示。2026-11 的事故就是这么来的——数据目录一换，签发的码与客户端内置的公钥
> 当场对不上，而界面上看不出任何异常。现在缺私钥直接 `exit 2` 并打印补救步骤；
> 确实要新建身份必须显式传 `-init-key`（或双击版里点「生成新密钥」确认框，
> 默认按钮停在「取消」）。私钥已存在时 `-init-key` 会被忽略——**绝不覆盖**。
>
> 无论走哪条路径，启动/生成后都会打印 **公钥指纹（KeyID）** 与公钥 base64，
> 提示把它写入客户端 `config/license/public.key`。指纹是 16 位十六进制，比整段 base64 好抄、好比对。

导航是「一级入口 + 四个分组」的两层结构（v3.8）：**总览**是独立一级入口，置顶、不带分组；
其下「授权管理 / 技能管理 / 版本管理 / 系统管理」是分组标题，每组可点击标题折叠（折叠状态存
`localStorage.gy_admin_nav_groups`），切页时自动展开当前页所在分组。点品牌右侧的按钮
（或 `⌘/Ctrl + B`）把侧栏收成 64px 图标栏，图标栏下仍保留同一个按钮，不会出现「收起来就回不去」。

| 分组 | 视图 | 功能 |
|---|---|---|
| （一级，置顶） | 总览（v3.15 覆盖三条线） | KPI 六项：累计签发 / 当前有效 / 30 天内到期 / 已发布技能 / 已发布版本 / 已作废；三张状态卡：授权与续期（有效数、最近签发、续期规则）、技能分发（发布比例、最近发布、客户端从 `Resources/skills` 首启装到 `~/.weknora/skills`）、版本与更新（发布比例、最新版本与通道、`GET /api/updates/latest` 参数）；最近动态把签发与发布混排成时间线；四个跨模块快捷操作（签发码 / 导入技能 / 上传发布包 / 备份数据） |
| 授权管理 | 授权台账 | 关键词（序列号/使用人/单位/机器指纹）与状态筛选、分页（每页 20 条）、详情抽屉（含完整授权码、续期链）、作废（必填原因）、续期、导出 CSV |
| 授权管理 | 发码（v3.12 合并，v3.54 加重签） | 一页两模式：**单台** 粘 MAC（多行/分号分隔）→ 使用人 / 单位 / 天数 / 功能位 / 序列号 / 备注 / 强制签发（其下可勾「同时作废该机现有有效码」，默认勾选）→ 生成并复制；**批量粘贴** 每行 `MAC[,使用人,单位,天数,功能]`（功能用 `+` 连接，MAC 列可 `;` 并列多块网卡）→ 逐行结果 + 复制成功码。两种模式签出的码完全一致 |
| 授权管理 | 台账行内「重签」（v3.54） | 任意一条记录点「重签」→ 预填剩余天数/功能位/使用人/单位 → 提交即作废该机全部有效码并签发新码；新码 `parent_id` 指向旧码，旧码保留为「已作废」。重复码报错时也会直接给「作废旧码并重签」入口 |
| 授权管理 | 客户端入口按授权位放开（v3.55） | 客户端的 OEM 白名单此前是**静态**的：侧栏只认「对话 / 知识库 / 插件市场 / 设置」，`agents` 与 `automations` 永远进不来，`mcp` 页签也被写死隐藏。所以九位全开的授权码导入并重启后，后端路由已放、能力清单已是 true，界面却一点变化都没有——用户看到的是「买了没用」。现在白名单之外再判一层「授权位放开的菜单」：`agents`→`agent`、`automations`→`automation`，功能位可用才渲染；插件市场的「MCP 服务」页签同样随 `mcp` 位出现。没买仍不显示，买了解锁即出现 |
| 授权管理 | 验签自检 | 粘贴授权码 → 校验签名并回查台账（是否本系统签发）→ 定位「为什么客户说无效」 |
| 技能管理 | 技能库（v3.2） | 上传 `.zip` → 校验（路径安全 / 体积 / frontmatter / Python 语法 / 危险命令）→ 入库；列表 + 详情（findings 逐条）+ 发布 / 撤回 / 删除；「导出发布包」产出 `skills-bundle-YYYYMMDD-HHMM.zip` |
| 技能管理 | 包格式与校验（v3.7） | 技能包目录结构与 `SKILL.md` frontmatter、校验规则的 error / warn / info 三档、包体上限、发布语义——原来挤在技能库里的一张卡，独立成页 |
| 版本管理 | 发布包（v3.3） | 上传安装包（darwin/windows/linux × arm64/amd64/universal × stable/beta）→ 草稿 → 发布；同平台/架构/通道只保留一个已发布版本；撤回、删除、下载、版本说明 |
| 版本管理 | 更新通道（v3.7） | 客户端接入参数（打包期 `UPDATE_BASE_URL`、运行期 `WK_UPDATE_BASE_URL`/`WK_UPDATE_CHANNEL`）、`/api/updates/latest` 与下载接口的字段与状态、公开接口「不鉴权」的边界说明 |
| 系统管理 | 账号与安全 | 当前账号与登录方式、修改密码（改密即踢掉其他浏览器会话）、操作审计（谁在什么时候发了/续了/作废了哪张码） |
| 系统管理 | 系统与备份（v3.6） | 数据位置（各文件存在性与大小、技能包/发行包占用）、备份下载（可选含发行包）、上传恢复包（重启后生效，原数据自动留档 `backup-before-restore-<时间>/`）、访问令牌（新建/撤销，按用途签发）、运行日志（尾 200/500/1000 行）、客户端公钥 |

界面支持浅色/深空双主题（顶栏切换、`⌘/Ctrl + J` 快捷切换，偏好存浏览器 `localStorage`）。

#### 界面体系（v3.7 重构）

发码端是不带构建链的静态页（`go:embed` 内嵌 `assets/`），所以改样式只要改三份文件再加一次
`go build ./cmd/licadmin`——没有 npm、没有产物目录，也不会有「忘了重新打包前端」的坑。

| 层 | 落点 | 说明 |
|---|---|---|
| 壳层 | `internal/license/licadmin/assets/index.html` | `.app > aside.sidebar + .workspace`；侧栏 = 品牌区（内联 SVG 标识 + 收起按钮）→ `nav#nav`（JS 渲染）→ 底部「本地部署 · 授权服务」状态条；工作区 = 顶栏（面包屑 + 访问令牌 + 主题切换 + 账号）→ 滚动区 `main#view` |
| 导航 | `app.js` 的 `ICONS` / `NAV_GROUPS` / `renderNav()` / `groupOfRoute()` / `paintCrumb()` / `applyRail()` | 四组 11 个页面，图标是内联 SVG（不引图标字体，离线可用）；`currentRoute()` 正则放宽到 `[a-z-]+`，因为新增了 `skill-spec` 这种带连字符的路由 |
| 视觉 | `assets/app.css` | 单份 CSS 两套变量（`html[data-theme=a\|b]`）；主色 `#05b25c` / 深空 `#2ae08d`；内容区 48px 网格底纹 + 顶部双径向光晕；卡片 13px 圆角、标题前 3px 绿条；KPI 卡右上角图标位与局部辉光；按钮与输入统一 34px、圆角 8、focus 3px 光环 |

导航的两层是**结构性差异**，不是调颜色（v3.8）：

| 层 | 元素 | 视觉规范 |
|---|---|---|
| 一级入口 | `.nav-top` 下的 `.navlink` | 单独一块，下方一条发丝线与分组隔开；与二级条目同款行高，靠位置与分隔线表达「这是入口」 |
| 一级标签 | `.nav-group__head` | **不画图标**、11.5px、`--text-2`、`.06em` 字距、行高 30；分组之间用 `--sidebar-line` 发丝线分区；右侧小箭头只承担折叠 |
| 二级条目 | `.nav-group__items` 里的 `.navlink` | 整体缩进 6px，左侧一条引导线（`border-left`）表明归属；13px + 16px 图标 + 悬浮浅底 + 激活绿条 |

面包屑跟着层级走：总览这类一级入口只显示页面名（`#crumb-sep` 隐藏），分组内的页面才显示
「分组 / 页面」。左侧导航的数据源是 `app.js` 里的 `NAV_TOP`（一级）与 `NAV_GROUPS`（分组）。

三条踩过的坑，写在这里省得下次再犯：

- **中文字不能套「等宽 + 大写 + 大字距」的标签样式**：`letter-spacing: .16em` 会把「授权管理」排成散字，`text-transform: uppercase` 还会把 `licadmin.db` 显示成 `LICADMIN.DB`——文件名和界面上写的不是一回事。标签统一改为系统 sans + `.06em`。
- **视图里的 `<label>` 没写 class**：`<div class="field"><label>…</label><input>` 这种写法若只给 `.field__label` 设 `display: block`，标签会保持行内、和输入框挤在同一行互相压字。所以 `.field > label` 必须一起兜住。
- **分组标题不能和条目长得一样**：v3.7 的分组标题也带图标、也是 13px，结果「授权管理」和「授权台账」看起来是同一级，用户第一眼找不到层级。层级要靠「去掉图标 + 缩小字号 + 发丝线 + 条目缩进」四件事一起做，单改颜色没有用。
- **收起态必须留出口**：`.app.rail` 下把收起按钮一起 `display: none`，用户只能靠记住快捷键才能展开。现在收起态把品牌区改成竖排（图标在上、按钮在下），按钮始终可见。

**登录（v3.1，阶段 2）**：发码端不再是「一把口令走天下」，而是单账号密码登录：

- 首次启动进入「创建管理员账号」引导；密码至少 10 位且含字母与数字（不强制符号——强制符号只会让人写在便签上）。
- 密码用 scrypt（N=2¹⁵）存哈希，会话是 HttpOnly + SameSite=Strict 的签名 Cookie，有效期 12 小时、剩余不足 6 小时自动续期。
- 连续输错 5 次锁定 60 秒，之后每次翻倍、上限 15 分钟；锁定跨解锁累计，登录成功才清零。
- 改密会轮换会话密钥，其他浏览器的会话立刻失效；忘记密码可删 `licadmin.db` 重新初始化（台账 `ledger.json` 与私钥不受影响）。
- `-token` / 自动化令牌只给脚本用：能发码、能查台账，但**不能**改账号、看审计（否则令牌泄漏等于账号被接管）。
- 所有签发/续期/作废/导出/登录动作都写进 `licadmin.db` 的审计表，界面「账号与安全」页可查最近 100 条。
**续期**是新增能力：新码沿用旧码的网卡/功能/使用人，到期日从原到期日顺延（未到期不吞剩余天数、过期补续从今天算），
新码写入 `parent_id` 后旧码自动标记「已续期」作废，台账里能顺着链路追到最初那张码。

#### 系统页与访问令牌（v3.6，阶段 4 P4）

「系统」页把运维动作收进管理端，不用再让人去翻目录拷文件：

| 能力 | 行为 | 关键实现 |
|---|---|---|
| 数据位置 | 列出 `licadmin.db` / `ledger.json` / 私钥 / 公钥 / 令牌文件的存在性、大小、修改时间，以及技能包与发行包的占用 | `GET /api/system/status` |
| 下载备份 | 打包 db + 台账 + 密钥 + 技能（勾选后含发行包） | `GET /api/system/backup?include=releases`；db 用 `VACUUM INTO` 导出快照，**不能直接拷 `licadmin.db`**——WAL 里未检查点的事务会丢 |
| 上传恢复 | 只暂存，**重启管理端时生效**；启动瞬间把将被覆盖的顶层条目整体挪到 `backup-before-restore-<时间>/` 再解包 | `POST /api/system/restore` → `.pending-restore/` + `READY`；`ApplyPendingRestore` 在开库之前执行 |
| 恢复包校验 | 白名单顶层名（db / 台账 / 密钥 / skills / releases / README / manifest / VERSION），拒绝绝对路径、`..`、符号链接、`__MACOSX/`、`.DS_Store` | `ValidateRestoreZip`；恢复包是外部输入，不能变成读任意文件的通道 |
| 访问令牌 | 按用途签发 `gyt_` 前缀令牌：`licenses`（发码/查台账）、`skills`（技能只读）、`releases`（发行包只读）；明文只显示一次，库里存 SHA-256 | `token.go`；撤销幂等（连点不报错） |
| 运行日志 | 尾部 200/500/1000 行（尾 64 KB 反向扫描，大文件不整读） | `GET /api/system/logs?lines=`；`LogTail` |

令牌的能力边界（**刻意的不对称**）：带令牌可以发码、可以读技能与发行包，但
改密码、看审计、备份恢复、管令牌一律只认登录会话。理由很简单——令牌能给自己再签一把，
就等于无限续命；而恢复是能整体替换数据目录的动作，不该由脚本触发。
缺用途时返回 403 并带上令牌名称与缺的用途（「令牌「CI 技能同步」没有「licenses」用途…」），
让人一眼知道该去「系统 → 访问令牌」重新签发，而不是对着 401 猜。

管理员账号口令与私钥都在这台机器上，所以「备份 + 恢复」的默认预期是**同一台机器搬数据**：
换机器恢复时如果新机器的 `session_key` 不同，浏览器需要重新登录（这是设计，不是故障）。

数据目录默认 `~/Library/Application Support/国研智研体授权管理/licadmin-data/`：
`private.key`、`public.key`、`ledger.json`（台账）、`licadmin.db`（账号与审计）、`自动化令牌.txt`，
以及恢复时产生的 `backup-before-restore-<时间>/`（原数据留档，确认无误后可自行删除）。
升级自旧版本时，旧的 `访问口令.txt` 会继续被读取（整份文件只有一行十六进制时才认）。

> 🔐 **私钥安全**：`private.key` 一旦泄露，等于所有人可自签授权。
> 仓库里 `.gitignore` 已用 `*.key` 忽略，但仍建议把 `licadmin-data/` 放到仓库外，
> 并只把 `public.key` 随客户端发布。当前仓库根目录存在 `licadmin-data/private.key`（未提交），**请勿误提交**。

#### lic CLI（脚本化）

```bash
go run ./cmd/lic keygen -out ./keys            # 生成密钥对（-force 覆盖，会让已发出的码全部失效）
go run ./cmd/lic sign  -key ./keys/private.key -mac 3c:22:fb:dd:ee:01 \
                       -days 365 -feat kb,chat,ocr,office -user 张三 -org 某某研究院
go run ./cmd/lic verify -pub ./keys/public.key -code 'WNL1....'
```

`sign` 的真实 flag：`-key`（必填）、`-mac`（必填，逗号分隔，不是 `-macs`）、`-days`（默认 365，`0` = 永久）、
`-feat`（默认 `kb,chat,ocr,office`，不是 `-features`）、`-user`、`-org`、`-sn`（留空自动生成）、
`-rst`（v3.18，签「复位码」：客户端导入时丢弃历史到期水位）。

签出的码里会带 `kid`（签发者指纹），`sign` 的输出也会打印「签发者 KID」与「复位码 是/否」：

```bash
# 帮客户解「到期早于已用过的授权」死锁（动作会在客户端审计里留痕）
go run ./cmd/lic sign -key ./keys/private.key -mac fc:b2:14:ba:44:f0 -days 365 -rst
```

> `-rst` 的定位要写清楚：它是**排障手段**，不是常规发码选项。勾了它那台机器就少一层回滚防护——
> 客户如果把一张长码导进机器再导一张短码，客户端会接受。只在确认「历史水位确实该作废」时用。

### 5.8 启用方式与公钥注入

**只有桌面端会启用授权**（`cmd/desktop/license.go`），解析顺序：

1. 环境变量 `WK_LICENSE_PUBLIC_KEY`（公钥 base64 字符串本身，**不是文件路径**；最高优先级）；
2. 编译期 `-ldflags -X main.licensePublicKey=...`；
3. `.app/Contents/Resources/public.key`（**正式发布走这条**）。

打包期的公钥来源只有一处——**版本库里的 `config/license/public.key`**（v3.18 起）：

```bash
# 正常打包：什么都不用传，脚本自己注入 config/license/public.key
bash scripts/oem-build-lite.sh

# 临时/离线构建：显式指定另一份公钥（会与发码端当前公钥交叉校验）
LICENSE_PUBLIC_KEY_FILE=/path/to/public.key bash scripts/package-macos.sh
```

`scripts/license-key.sh` 被 macOS / Linux 打包脚本共同 source，做三件事：
`license_key_resolve`（取哪一份）→ `license_key_validate`（base64 严格解码 + 必须 32 字节，算出 KID）
→ `license_key_cross_check`（与发码端运行目录的 `public.key` 比 KID）。

- **找不到公钥时打包直接失败**（v3.18 收紧，旧行为是打警告继续）：
  `✗ 未找到授权公钥 config/license/public.key`。内部测试构建必须显式
  `LICENSE_ALLOW_UNSIGNED=1`，此时打印「本次打包不含授权公钥，客户端不启用授权闸门（仅限内部测试）」；
- **公钥与发码端不一致时打包同样失败**：打印注入 KID 与发码端 KID，并说明「这样打出来的客户端
  会拒绝该发码端签发的所有授权码」。确认是有意换钥才设 `LICENSE_ALLOW_KEY_MISMATCH=1` 跳过；
- 运行时仍旧宽松：`Resources/public.key` 缺失时日志
  `[license] no public key available (WK_LICENSE_PUBLIC_KEY / -ldflags / Resources/public.key), running unrestricted`；
- `WK_LICENSE_DISABLE=1` 强制关闭闸门（排障用，勿随发布），日志 `[license] disabled by WK_LICENSE_DISABLE, running unrestricted`；
- 启用后的启动日志（`cmd/desktop/license.go`）：

  ```
  [license] audit file: <数据目录>/license/license-audit.jsonl
  [license] state=<valid|grace|readonly|missing|invalid> fp=<指纹> macs=[...] license_dir=<数据目录>/license
  [license] reason=<非空时打印>
  ```

> ✅ **硬错误已改为 fail-closed（v2.1 修复）**：`Resources/public.key` 损坏、或授权目录无法解析
> （如家目录不可写）时，`setupDesktopLicense()` 不再返回零值 `Service`，而是返回
> `licenser.NewFailed(reason)`——一个 `Enabled() == true` 但没有 `store` 的失败态服务：
>
> - 状态固定为 `invalid` 并带上原因，所有业务接口 403（只放行入口页/健康检查）；
> - 入口页显示「授权服务不可用：授权公钥无效（…），请联系运维重新打包」；
> - 日志同时打印 `[license] invalid public key, refusing to start without license: …`。
>
> 这样打包失误不会静默关掉授权保护，用户和运维都能看到原因。
> 实现要点：`internal/licenser/service.go` 的 `Enabled()` 只认 `enabled` 标志（不再要求 `store` 非空）；
> `Refresh()` 在无 store 时保留失败原因（否则每小时重判会把它冲成「无授权」）；
> `Apply()` 返回 403 并说明原因，而不是 500。

> **`cmd/server`（本地开发）形态不启用授权**（`licenseServiceOverride` 恒为 nil），这是设计：
> 授权只约束桌面客户端。本地用 `cmd/server` 调接口不会被授权闸门挡住。

### 5.9 本地文件

| 路径 | 内容 | 权限 |
|---|---|---|
| `<数据目录>/license/license.json` | 当前授权记录（含最近观测时间，用于回拨检测） | 0600 |
| `<数据目录>/license/license-audit.jsonl` | 审计日志，追加写 | 0600 |
| `<数据目录>/license/license.json.tmp` | 原子写入临时文件（rename 前） | — |
| `Resources/public.key` | 验签公钥 | 只读 |

存储细节：`NewStore` 不读盘，`Evaluate` 时才加载；JSON 损坏按「无授权」处理但**不删除文件**，
方便人工修复；保存走「临时文件 + rename」原子落盘。

### 5.10 技能分发（v3.2）

技能是给模型「按需加载的操作说明 + 脚本」。分发链分三段，缺一段技能就到不了客户机器：

```
发码端「技能管理」               客户端安装包                    客户端运行时
上传 zip → 校验 → 入库 → 发布  →  Resources/skills/<name>/  →  ~/.weknora/skills/<name>（版本树 + 符号链接）
        ↓ 导出                                                  ↑ 启动时安装，已装过的跳过
  skills-bundle-YYYYMMDD-HHMM.zip
```

**技能包格式**：`zip` 里一个技能一个目录，目录内必须有 `SKILL.md`（frontmatter 写 `name`/`description`，
可选 `title`）；建议附 `manifest.json`（`name`/`title`/`description`/`version`/`author`），没有则版本记 `0.0.0`。

**校验流水线**（`internal/license/licadmin/skill.go` 的 `ValidateSkillZip`，只做静态检查、不执行脚本）：

| 检查 | 判定 |
|---|---|
| zip 完整性、文件数 ≤ 400、单文件 ≤ 8 MB、解包 ≤ 64 MB、压缩包 ≤ 32 MB | error |
| 绝对路径、`../`、反斜杠、符号链接、层级 > 6 | error（直接拒绝，不落到磁盘） |
| `SKILL.md` 缺失 / frontmatter 未闭合 / manifest JSON 非法 | error |
| 脚本含 `sudo`、`rm -rf /` | error |
| 脚本含 `curl`/`wget`/`chmod 777`/`\| sh`/`\| bash`/`/Users/`、`/home/` 绝对路径 | warn |
| Python 语法（`python3 -m py_compile`；没有 python3 时降级为 warn） | error |

**发布语义**：**同一技能名只保留一个已发布版本**——发布新版本会把同名的旧版本自动退回草稿，
导出包（`/api/skills/bundle`）里因此只有一份 `SKILL.md`。校验未通过的包可以入库留档（便于排查客户报障），但**不能发布**；
已发布的技能不能直接删除，必须先撤回。导出包内附 `.manifest.json`（`generated_at` + 每个技能的 `name`/`version`/`sha256`），
打包脚本会在注入时删掉它，避免被当成技能名。

**客户端安装**（`cmd/desktop/skills_boot.go` + `internal/localsandbox/skilltree/install.go`）：

- 启动时读 `Resources/skills/` 下带 `SKILL.md` 的子目录，逐个 `InstallFromDir`：建新版本目录 → 复制 → 切换符号链接 → 清理旧版本；
- **已安装过的同名技能直接跳过**——用户可能改过脚本，启动时覆盖等于悄悄回滚他的修改；
- 安装目标是 `~/.weknora/skills`（与沙箱 `defaultHostSkillsRoot` 同一个函数 `container.DefaultHostSkillsRoot`，
  两处共用一处定义，避免「装到 A、沙箱读 B」）；
- 技能目录以用户数据形式存在，安装包升级不会直接改写它；装坏了删掉对应目录即可，下次启动会重新装入。

**打包时注入**：三个平台脚本都认 `SKILLS_BUNDLE`（缺省找仓库根的 `skills-bundle.zip`）：

```bash
SKILLS_BUNDLE=/path/skills-bundle-20261123-1402.zip \
  APP_NAME=国研智研体 bash scripts/oem-build-lite.sh
```

不传就不注入（内部构建、以及「技能还在打磨先不发」的版本都合法），日志会明确打印注入了几个技能。

### 5.11 版本发布与更新通道（v3.3）

客户现场是内网，GitHub 既不可达也不该成为依赖，所以**更新服务由发码端自己承担**：
安装包与版本元数据都在管理端，客户端只认一个 base URL。

```
发码端「版本发布」                        客户端
上传安装包 → 草稿 → 发布            ←  GET  /api/updates/latest?platform=&arch=&channel=&current=
   ↓ 文件名落盘                      →  {update_available, latest{version,notes,sha256,url}}
<数据目录>/releases/<平台>/<架构>/<通道>/     ↓ 有更新
                                     GET  /api/updates/download/<id>  →  装到临时目录 → 走既有安装流程
```

**元数据规则**：`platform ∈ darwin|windows|linux`、`arch ∈ arm64|amd64|universal`、`channel ∈ stable|beta`；
版本号允许 `0.9.0` / `v0.9.0` / `1.2.3.4` / `0.9.1-beta.1`（预发布小于同号正式版）。
唯一键是 `(platform, arch, channel, version)`，重复上传会被拒绝并清掉落盘文件。

**发布语义**：同一 `(平台, 架构, 通道)` 只保留**一个**已发布版本——发布新版本时同组的旧版本自动退回草稿，
所以客户永远只会拿到「当前该通道最新且唯一」的那个包；撤回（unpublish）后该通道立刻变为「还没有已发布版本」，
`/api/updates/latest` 会带 `reason` 说明，客户端据此显示「暂无可用版本」而不是报错。

**客户端行为**（`cmd/desktop/update_channel.go`）：

- 启动后**静默**检查一次（不弹「连不上」的框——内网离线是常态，自动检查失败只写日志）；
- 用户点「检查更新」时才提示失败原因；
- 服务端已比较过版本，客户端**再比一次** `semver`，避免服务端脏数据把用户绕进「永远提示有新版」；
- 下载走 `/api/updates/download/<id>`，文件落系统临时目录，沿用既有 `.dmg/.zip/.exe` 安装逻辑；
- 运行时可用 `WK_UPDATE_BASE_URL`、`WK_UPDATE_CHANNEL=beta` 临时覆盖，不必重新打包。

**打包时注入**（`scripts/oem-build-lite.sh`）：

```bash
UPDATE_BASE_URL=http://192.168.1.9:8091 \
  APP_NAME=国研智研体 bash scripts/oem-build-lite.sh
# 等价于 -ldflags "-X main.updateBaseURL=http://192.168.1.9:8091"
```

不传就回落到 `UPDATE_REPO`（GitHub，仅供开发自测）；两者都不配时客户端只提示「请联系管理员获取新版本」。
脚本会打印 `→ 更新通道：<base>（/api/updates/latest）` 或 `→ 自动更新：未配置`。

> ⚠️ **`/api/updates/latest` 与 `/api/updates/download/{id}` 是公开接口（不鉴权）**，这是刻意的：
> 安装包里没有可信账号，要求令牌就只能把令牌硬编码进包，泄漏等于对全客户公开；
> 所以只暴露版本号、说明、sha256 与包体本身，**不含台账、授权码或账号信息**。
> 因此管理端只应监听回环或内网地址；要放到公网，请在前面加一层反向代理与访问控制。
> 下载响应带 `X-Content-SHA256` 与 `X-Release-Version`，便于脚本校验。

### 5.12 发码端的窗口形态（v3.13）

发码端交付两种形态，**服务端与前端资产完全相同**，区别只在「界面装在哪」：

| 形态 | 构建命令 | 双击之后 | 适用 |
|---|---|---|---|
| 浏览器（默认） | `bash scripts/package-licadmin.sh` | 起本地服务，再用系统默认浏览器打开 `127.0.0.1:8091` | 运维自己在同一台机器上用，想借浏览器的书签与 DevTools |
| 原生窗口 | `NATIVE=1 bash scripts/package-licadmin.sh` | 起本地服务，在独立窗口里打开同一个地址 | 交付给非技术用户，「像一个软件」而不是一个网页 |

窗口版的几个关键决定（`cmd/licadmin/native.go`，构建标签 `licadmin_native`）：

| 决定 | 为什么 |
|---|---|
| 不用客户端的 Wails 壳 | Wails 通过自定义 scheme `wails://wails/` 加载页面，**自定义 scheme 上 Cookie 不生效**，而管理端身份是 HttpOnly 会话 Cookie。要么把会话搬到请求头/localStorage（动已审计的鉴权面），要么换一个能把窗口指向真实 http 源的壳——选后者 |
| 用 `webview_go`（系统 WKWebView） | 窗口直接导航到 `http://127.0.0.1:<port>`，会话、上传、Cookies 全部按真实网站处理，认证代码一行未改 |
| 构建标签 `licadmin_native` 隔离依赖 | 默认构建（命令行 / CI / `CGO_ENABLED=0`）不受影响，产物也不多背一个 WebKit 依赖 |
| 备份下载改由 Go 落盘 | WKWebView 没有下载代理时 `<a download>` 点了没反应也不报错。窗口版检测 `window.__licadminNative`，改调绑定 `licadminSaveBackup`，复用同一个 `BuildBackup` 写到 `~/Downloads/licadmin-backup-<时间>.zip`，并回显路径 |
| 启动先探测单实例 | 双击第二次会起第二个进程写同一份 `licadmin.db`（恢复包、备份、审计互相打架）。现在先 GET 首页看标题是否为 `国研智研体 · 授权管理`（`probeExistingInstance`），是则弹「已经在运行」并退出；端口被别的软件占用时才继续顺延 |

验证口径（都在本机实测过）：

- 窗口内登录闭环：在 WKWebView 里执行 `POST /api/auth/login` 得 200，紧接 `GET /api/system/status` 也得 200，`document.cookie` 为空（HttpOnly 生效），说明会话确实建立在这块 WebView 的 Cookie 罐里；
- JS 绑定：`licadminSaveBackup(true)` 返回落盘路径，传 `false` 时按拒绝处理（错误信息能回到前端）；
- 关窗即退：关掉最后一个窗口后进程退出，日志有「原生窗口已关闭，正在停止服务」，8091 端口释放；
- 包体从 8.2 MB 增到 9.0 MB（多了一个窗口实现），`codesign --verify --deep --strict` 通过。

已知短板（不影响交付，记在 `管理端改造方案.md` 的遗留里）：窗口尺寸与位置不记忆。**没有菜单栏、⌘Q 不生效这一条已在 v3.20 修掉**（见下）。

`Info.plist` 为此多了 `NSAppTransportSecurity → NSAllowsLocalNetworking`——ATS 默认拦明文 http，加载本地回环要显式放行。

**应用图标（v3.14）**：图标直接取自界面左上角那个品牌标记（`.brand__glyph` 的绿色圆角块 + 白色双六边形），
源图 `weknora_src/assets/icon/logo.png`（1024×1024、透明底、圆角 185≈macOS 网格）。
`scripts/package-licadmin.sh` 里本来就有图标逻辑——找 `assets/icon/logo.png` → `sips` 生成 16/32/128/256/512 与各自 @2x
→ `iconutil -c icns` 出 `AppIcon.icns` → `Info.plist` 的 `CFBundleIconFile=AppIcon`；之前目录里没有图，所以一直显示系统占位图标。
补上之后 Finder 列表与 Dock 显示一致（同一个 icns，没有第二处来源），包体从 3.7 MB 增到 4.9 MB（十档位图）。

**系统菜单与快捷键（v3.20）**：窗口版的第一个反馈就是「⌘Q、⌘W、⌘M 按了没反应」。
原因不在窗口：macOS 的快捷键是 NSApplication 收到按键后，去 `NSApp.mainMenu` 里找 keyEquivalent 匹配的条目，找到才把 action 发出去；
`webview_go` 只创建窗口、不创建菜单，所以系统那一层没有东西可匹配。同一个缺席还带来一个不显眼的缺陷——
没有 Edit 菜单时，WKWebView 里的输入框拿不到 ⌘C / ⌘V，而发码、令牌、搜索全是输入框。

`cmd/licadmin/native_menu_darwin.go`（构建标签 `licadmin_native && darwin`，cgo + `#cgo LDFLAGS: -framework Cocoa`）装三段菜单：

| 菜单 | 条目 |
|---|---|
| 应用 | 关于 / 隐藏 ⌘H / 隐藏其他 ⌥⌘H / 显示全部 / 退出 ⌘Q |
| 编辑 | 撤销 ⌘Z / 重做 ⇧⌘Z / 剪切 ⌘X / 拷贝 ⌘C / 粘贴 ⌘V / 全选 ⌘A（target 为 nil，走响应链交给第一响应者） |
| 窗口 | 最小化 ⌘M / 缩放 / 关闭窗口 ⌘W |

两个必须写下来的细节：

1. **⌘Q 走「关窗」而不是 `[NSApp terminate]`**：关窗会让 `Run()` 返回，`runAppMode` 里那条「原生窗口已关闭，正在停止服务」的正常收尾路径（停监听、关库）才能跑到；
   `terminate` 是直接杀进程。只有在关窗没能让进程退出时，才 400ms 后兜底 terminate。
2. **装完当场回查**：`menuShortcutMask()` 递归遍历 `[NSApp mainMenu]`，确认 ⌘Q / ⌘W / ⌘M / ⌘C / ⌘V 五个 keyEquivalent 真的在里面，
   启动日志打印「已安装系统菜单 28 项…快捷键回查：⌘Q ⌘W ⌘M ⌘C ⌘V」。「装上了」和「系统认得」是两件事，日志里要能分辨；
   打包 app 里 28 项比自检程序里 21 项多，是因为 `setMainMenu` 后 AppKit 会往应用菜单里补 Services / 全屏 / 听写等标准条目。

验证方式：`CGO_ENABLED=1 go test -tags "licadmin_native licadmin_menu_selftest" -run XXX -v ./cmd/licadmin/` 的 `TestMain` 用 AppKit 自己的派发入口
`-[NSMenu performKeyEquivalent:]` 合成一次 ⌘M——这条路径和用户按键时 `NSApplication.sendEvent` 走的是同一条，不需要辅助功能权限；
先断言事件被菜单认领（返回 YES），再断言窗口 `isMiniaturized` 为真，输出「自检通过：⌘M 被主菜单认领，窗口已最小化」。
本机 `osascript` 的 System Events 被沙箱拒绝（`A privilege violation occurred. (-10004)`），所以没有用「模拟按键」那套外部验证。
自检文件（`native_menu_selftest_test.go` + `native_menu_selftest_darwin.go`）由 `licadmin_menu_selftest` 标签隔离，交付包不含
（已用字节计数确认二进制里没有自检文案）。

### 5.13 签发密钥管理与换钥纪律（v3.18）

这一节是 2026-11 那次「授权码全部失效」事故的直接产物。事故链条很短，但三个环节各自都「看起来没问题」：

1. 发码端换数据目录（`weknora_src/licadmin-data/` → `~/Library/Application Support/国研智研体授权管理/licadmin-data/`），
   新目录里没有私钥 → **程序静默生成了一对新密钥**，只在 stderr 打一行；
2. 打包脚本的公钥查找顺序把「发码端运行目录」排在第一位 → 当天打出的客户端**内置了新公钥**；
3. 客户手里 11-20 签发的码是老私钥签的 → 客户端验签失败 → 「授权码无效或已被篡改」+「本机尚未授权」。

复盘结论不是「某个脚本写错了」，而是**信任锚没有版本控制**：公钥跟着某台机器的运行目录漂移，
没有任何一处会因为「锚变了」而报错。整改后的纪律如下。

#### 唯一信任锚：`config/license/public.key`

- 这是**版本库资产**，随源码交付、随每次打包注入 `.app/Contents/Resources/public.key`；
- `.gitignore` 里 `*.key` 会误伤它，因此显式加了 `!config/license/public.key`（已验证 `git add` 可入库）；
- 换钥只有一种正当理由：私钥泄露或客户要求轮换。换钥必须**同时**改 `config/license/public.key`
  并重打所有客户端；只改一边等于制造下一次事故。

#### 三方一致性体检

```bash
bash scripts/check-license-keys.sh                     # 自动探测已构建的 .app
bash scripts/check-license-keys.sh /Applications/国研智研体.app
```

输出三行 KID（版本库 / 发码端运行目录 / 安装包），任何一行分叉都 `exit 1` 并说明后果。
脚本还会提示仓库里是否残留旧密钥目录 `licadmin-data/`（已 `.gitignore`，历史那份已移到备份目录）。

#### 指纹（KID）

`KID = hex(sha256(公钥)[:8])`，16 个字符。它出现在四个地方，目的都是「一眼看出是不是同一把钥」：

| 位置 | 字段/命令 | 用途 |
|---|---|---|
| 授权码载荷 | `kid` | 每张码自带签发者身份 |
| 客户端授权页 | `GET /api/v1/license` 的 `key_id` / `code_key_id` | 本机当前信任的钥 vs 现存记录里的钥，不一致就说明「这张码是旧钥签的」 |
| 发码端 | 启动日志、`/api/meta` 的 `key_id`、总览「客户端公钥」卡、台账详情「签发密钥」 | 运维核对 |
| CLI | `lic sign` 输出、`licadmin -init-key` 输出 | 脚本化核对 |

入口页在两者不一致时会直接写出结论：「本机信任的签发密钥 A，但现有授权码记录的签发密钥是 B ——
两者不一致，说明这张码是用旧密钥签发的，请向运维索取用新密钥重签的授权码。」

#### 换钥 / 迁移 SOP

```bash
# 1) 确认现在到底有几把钥（版本库、发码端、已装客户端）
bash scripts/check-license-keys.sh

# 2) 决定唯一正式密钥：把它的公钥写进版本库
cp "<发码端数据目录>/public.key" config/license/public.key
git add config/license/public.key config/license
git commit -m "license: pin public key (KID xxxx)"

# 3) 重打客户端（公钥在打包期注入，必须重打，不能只换文件）
bash scripts/oem-build-lite.sh

# 4) 重打完再体检一次，并重新签发授权码（旧钥签的码在新客户端上必然无效）
bash scripts/check-license-keys.sh
```

> 私钥的存放纪律没变：只在发码端，离线备份，**不进仓库**。仓库里的 `licadmin-data/` 已整体移出。

---


### 5.14 授权配额执行：本来写了、但没人执行的 `lim`（v3.42）

**问题**：§5.2 的载荷里从 v1 起就有 `lim.kb` / `lim.seat`，发码端也一直在填，
但客户端只有「解析」没有「执行」——`grep` 全仓库，`Lim.KB` 的读取点为零。
后果是按库数卖的合同（「最多 5 个知识库」）在机器上完全拦不住，台账与产品能力对不上账；
`lim.seat` 更无处执行：单机是「一台机器一份授权」，并发账号本来就只有一个。

**现在怎么执行**（三处改动，缺一不可）：

1. **闸门把上限送进请求上下文**（`internal/middleware/license.go`）：
   `GateFor` 放行后写 `license.WithLimits(ctx, payload.Lim)`。
   走 context 而不是让 service 依赖 `licenser.Service`，是为了不把授权包塞进业务层依赖图——
   业务层只认 `license.Limits` 这个纯数据类型。
2. **创建时按租户计数**（`knowledgeBaseService.enforceKnowledgeBaseQuota`，在 `CreateKnowledgeBase` 写库前）：
   - 上限 `0` = 不限 → 老授权码、未启用授权的构建行为完全不变；
   - 计数用 `ListKnowledgeBasesByTenantID`，天然排除软删除的库——**删掉再建不白占额度**；
   - 达到上限返回 `400` + `code=2500`（`ErrKnowledgeBaseLimitReached`），
     `error.details = {limit, current}` 方便前端做提示与运维核对；
   - 上限来自授权码，**改库里的租户设置没用**：这是合同条款，不是产品配置。
3. **只读期不再能绕过**：`readonly` 下 `POST /knowledge-bases` 先被 `GateFor` 拦掉，
   所以「过期后先建库、再续期」这条绕过路径不存在。

**席位（`lim.seat`）的处理**：保留字段、不再签发。已经在客户手上的老码若带 `seat > 1`，
客户端只在应用成功时打一条 warn（`授权声明 5 个席位，桌面版按单机单用户执行`），
不改变任何行为——与其做一个「看起来能限制并发登录」的假开关，不如明说它不适用。

**发码端与 CLI**：
- 发码表单新增「知识库上限（0 = 不限）」，写进 `lim.kb`；批量发码的每一行继承该值；
- 台账与详情显示「知识库 · 对话，≤20 库」，合同核对时不用再翻原始码；
- 脚本签发：`lic issue -max-kb 20 …`；续期沿用旧码的上限（`Renew` 复制 `MaxKB`），
  避免「续期时忘了填」把客户从 20 个库悄悄降到不限或 0。

**自查**（发码方、交付方都适用）：

```bash
# 客户端当前授权是否带上限
curl -s -H "Authorization: Bearer <session>" http://127.0.0.1:<port>/api/v1/license \
  | jq '{state, max_kb: .payload.lim.kb}'

# 直接看发码台账
sqlite3 <licadmin-data>/licadmin.db "select serial, max_kb from entries order by issued_at desc limit 5;"
```

**已知边界**：
- 上限只约束「新建」。把 `lim.kb` 从 20 降到 5 不会删库，已有 20 个库照常可用，
  第 21 个建不了——这与「降级不清数据」的整体原则一致，但**不能**用来做「必须删到 5 个」的合规动作；
- 共享/复制接口（`/copy`、`/duplicate`）按创建处理，但它们是**同步复制**入口，
  被复制库的内容不占新额度之外的空间；
- 若将来做集中管理端，「按租户配额 + 续期」应以服务端为准，客户端这份执行只作为离线兜底。

### 5.15 能力授权解锁：五项从「编译期砍掉」变成「授权位决定」（v3.50）

v3.49 把六项能力写成「明确不做」，其中五项（智能体管理、MCP、数据源同步、定时自动化、
浏览器自动化）在代码里其实一直完整存在，只是被 `internal/router/router.go` 的 `FeatCut*`
**编译期常量**整组跳过注册。要在一份安装包上按客户授权解锁，判定链必须是三段与：

```
编译期支持（本版本有代码） && 授权位含对应 feat && 前端 capabilities 说可用
```

落地方式：

| 层 | 改动 | 位置 |
|---|---|---|
| 授权 | 新增五个功能位 `agent` / `mcp` / `datasource` / `automation` / `browser` | `internal/license/license.go` |
| 闸门 | 路由前缀 → 功能位映射，未授权请求 403 `feat_denied` | `internal/licenser/service.go` `featurePrefixes` |
| 开关 | `FeatCut*` 由常量改为变量，启动时 `applyLicenseUnlocks` 按授权位打开 | `internal/router/router.go` |
| 能力 | `/system/capabilities` 与开关做与运算，前端菜单自动出现/隐藏 | `internal/router/deployment_capabilities.go` |

四条必须遵守的约束：

1. **默认仍然全关**：没有任何授权码的机器上五项保持裁剪，单机默认关闭的承诺不变；
   只有 `state ∈ {valid, grace}` 且载荷含该功能位才打开。过期降级（readonly）一律退回关闭，
   由 `TestExpiredLicenseKeepsEverythingCut` 钉住。
2. **授权位只决定能不能用，不改变形态**：解锁后追加的是入口与路由，不引入服务端、
   账号体系或联网依赖；单机「零外发」在未开启对应能力时仍然成立。
3. **旧版客户端会拒收新码**：`license.Validate` 对未知功能位报 `unknown feature`，
   所以含新功能位的授权码只能被 v3.50 及以上版本导入——发码前先确认客户版本。
4. **解锁在启动期生效**：`applyLicenseUnlocks` 在 `NewRouter` 里执行，导入授权码后
   **需要重启应用**才出现新入口（与「授权状态实时刷新」不同，入口注册是启动期一次性的）。

发码端无需额外配置：`license.AllFeatures` 增加五项后，发码表单的勾选项与
`lic issue -features` 的可选值自动跟上；台账 `features` 列如实显示已授权项。

**已知边界**：解锁的是「能力入口」，不包含运维兜底——单机被解锁 MCP 后，用户填的外部
地址由用户自己负责，产品侧只保留工具审批与本地凭证加密两条护栏。
**落地进度（v3.51 / v3.52）**：五项已全部接通——`agent` 位打开「我的智能体」（管理接口 +
菜单 + 对话内选择），`mcp` 位打开 MCP 管理三组路由与设置页，`datasource`/`automation` 由
新增的 `settings.datasource`/`settings.automation` 能力位控制入口，`browser` 位打开本机浏览器
配对与工具。**工具调用比接口多一道闸**：
`licenser.FeatureGranted` 维护进程内授权快照，智能体装配每轮工具时按位收紧（无 `mcp` 位
摘掉 MCP 工具、无 `browser` 位关本机浏览器），过期降级同样生效。剩余三项（数据源、自动化、
本机浏览器）沿用同一套判定，不另立机制。

## 6. 项目层与本机沙箱

### 6.1 三层结构

```
工作空间（tenant，即 Workspace）
  └── 项目（project）
        └── 会话（session）
```

- 项目绑定**一个**本地目录（`host_dir`），会话创建时继承到 `sessions.host_workspace_dir`；
- 沙箱授权链因此只需读一列：`hostdir.MatchApproved → sessions.host_workspace_dir → ProjectDirForSession`；
- 项目是工作空间级资源，`tenant_id` 即 workspace ID，权限用现有 RBAC（读 Viewer、写 Admin）。

### 6.2 项目 CRUD 规则

| 操作 | 路由 | 权限 | 规则 |
|---|---|---|---|
| 列表 | `GET /api/v1/projects` | Viewer | 带会话数/最近会话时间统计 |
| 详情 | `GET /api/v1/projects/:id` | Viewer | |
| 新建 | `POST /api/v1/projects` | Admin | 目录必须**已被原生选择框授权**；名称空则取目录名；同目录不可重复关联；首个项目自动设为默认 |
| 改名/描述/排序 | `PUT /api/v1/projects/:id` | Admin | **不能改目录**（会把已有会话丢在原路径） |
| 设默认 | `PUT /api/v1/projects/:id/default` | Admin | 每工作空间唯一默认 |
| 删除 | `DELETE /api/v1/projects/:id` | Admin | 会话处理三选一：`refuse`（默认，有会话则拒）/ `move`（迁移到目标项目）/ `delete`；**本地目录永不删除** |

约束：名称 ≤ 200 字、描述 ≤ 2000 字、目录 ≤ 1024 字；目录必须是绝对路径；
`hostdir.MatchApproved` 用 `filepath.Clean` 后**严格等值**比较，**子目录不认**。

### 6.3 目录授权链（为什么网页端做不了）

```mermaid
sequenceDiagram
  participant U as 用户
  participant FE as 前端
  participant Go as Wails 壳
  participant BE as 后端
  U->>FE: 点击「选择项目目录」
  FE->>Go: PickProjectDir()
  Go-->>U: 系统原生选择框
  U-->>Go: 选定 /Users/x/proj
  Go->>Go: 写入 prefs.project_dirs（白名单）
  Go-->>FE: 返回路径
  FE->>BE: POST /api/v1/projects {host_dir}
  BE->>BE: hostdir.MatchApproved(host_dir)
  alt 在白名单
    BE-->>FE: 201 + project
  else 不在白名单
    BE-->>FE: 403「目录未获得访问授权…」
  end
```

- 新增只能经原生选择框（`PickProjectDir` 是唯一入口）；撤销走
  `POST /api/v1/system/project-dirs/revoke`（Wails 侧对应 `RemoveProjectDir`）；
- `GET /api/v1/system/project-dirs` 读白名单，`POST .../reveal` 在 Finder 中打开；
- 网页端（非桌面）这些路由**存在但返回 404**（`{"message":"host project picker is not available"}`）：
  注入点只有 Wails 壳——`cmd/desktop/main.go:301-302` 装目录白名单 Loader，
  `:336-342` 装 picker/store/revealer。

### 6.4 会话归属规则（**当前最容易踩的约束**）

- 新建会话**必须带项目**：`project_id` 显式传，或 `project_dir` 能反查到项目；
- 后端 `ResolveForSession` 的优先级：
  1. 显式 `project_id`；
  2. 拥有该 `host_dir` 的项目；
  3. 否则 `ErrProjectRequired` → HTTP 400；
- **没有默认项目回落**：这是刻意移除的。输入框项目下拉已删除，若静默落到默认项目，
  用户会在不知情时把不同工作目录的上下文混在一个项目里；
- 前端在发送前就拦截：`creatChat.vue:344-353`，没有 `activeProjectId` 直接 warning，不发请求；
- 项目绑定后，会话的 `project_dir` 以项目 `host_dir` 为准，客户端传的路径被覆盖。

### 6.5 项目文件面板

- 沙箱 Tab「项目文件」：`ChatProjectFilesPanel.vue`，未关联项目时**不发请求**；
- 后端 `GET /api/v1/system/project-files`：
  - 最多 5000 个条目、最深 6 层；
  - `downloadable` 的判定是**单文件 ≤ 200MB**（`projectTreeMaxBytes = 200 << 20`），不是整棵树的累计上限；
  - 跳过 `.git`、`node_modules`、`.venv`、`venv`、`__pycache__`、`.next`、`dist`、`build`、`.cache`、`.idea`、`.DS_Store`；
  - 返回 `{path, rel, name, kind, depth, size, mod_time, downloadable}`；
- 单文件下载：`GET /api/v1/system/project-files/download`（Viewer，仅桌面）；
- 支持搜索、刷新、全量展开、`@` 引用挂入输入框；
- **直接预览**（v3.5）：可识别的文件行悬停出现「预览」按钮，点开是一个右侧抽屉
  （`min(900px, 92vw)`），内容由 `DocumentPreview` 渲染，与产物面板共用同一条链路
  ——PDF 走 pdf.js、Word/Excel/PPT 走各自解析器、图片/文本/HTML/Markdown 走原生渲染；
  抽屉头部有文件名、类型图标和「下载」按钮；
  - 数据来源仍是上面那个 download 接口（axios 带 token 取 Blob），不额外开后端接口；
  - 超过 **80MB** 的文件不做内存预览，提示后让用户直接下载（后端上限 200MB）；
  - 取不到字节时抽屉里显示「预览加载失败 + 重试」，不会留白；
  - 软链接（`downloadable=false`）与无法识别的扩展名不出现预览按钮。
- **旧版 Office（v3.10）**：`.doc` / `.dot` / `.ppt` / `.pot` 是 OLE2 二进制，前端解析器读不了，改为
  `POST /api/v1/documents/convert`（multipart 上传，`anydoc` 引擎转 Markdown，64MB 上限）后复用 Markdown 通道渲染，
  顶部有一条「已转换为纯文本预览，原文档的版式与格式可能被简化」的提示条；
  `.docx` / `.pptx` 仍走 `docx-preview` / `@vue-office/pptx`，`.xls` 仍由 SheetJS 直接读（BIFF 解析是它的强项）；
  anydoc 不可用（未带 `anydoc` 构建标签）时接口返回 **501**，前端落到统一「加载失败 + 重试」；
- **大文件按需加载（v3.11）**：超过 **80MB** 的 PDF 不再 `download` 整份，而是
  ①先发一次 `Range: bytes=0-0` 拿到 `Content-Range` 里的真实总长度（列表里的 `size` 可能是旧的），
  ②把长度交给 pdf.js 的 `PDFDataRangeTransport`，`requestDataRange(begin, end)` 转成
  `fetchProjectFileRange()`（`Range: bytes=begin-(end-1)`，仍走同一个 download 接口，带 token），
  ③抽屉头部出现「按需加载」小标；`disableAutoFetch` / `disableStream` 为真，不会顺手把整份拉下来。
  实测 88MB 的 PDF 只发 3 个请求（1B 探测 + 64KB 头部 + 66KB 尾部），零全量下载，页面照常渲染；
  Word/Excel/PPT 的解析器要整份字节，超过 80MB 仍然提示「文件太大，跳过预览」；
- **交给系统（v3.10）**：桌面壳内抽屉头部还有两个图标按钮——「用系统应用打开」（`open`）与「在文件管理器中显示」（`folder`），
  浏览器形态不渲染（`hasDesktopFileBridge()` 为假）。Go 侧两个绑定都先过 `resolveApprovedPath`：
  必须是绝对路径、软链接解析后落在 `LoadProjectDirs()` 某个已授权目录之下，否则报「路径不在已授权的项目目录内」。

### 6.6 产物收集：为什么不能扫目录

桌面 host 沙箱的 `OutputDir == Root`（就是用户项目目录）。若沿用「跑完扫输出目录」的逻辑，
会把用户源码当产物上传。现在的机制：

- 文件工具每写一个文件就调用 `NoteTurnWrite(absPath)` 上报；
- 命令的产物无法预知，所以 `shell_exec` 跑完后按**修改时间**扫一遍项目根
  （`adapter.FilesWrittenSince`，v2.9.5）：只取「命令开始之后被动过」的普通文件，
  跳过 `.git`、`node_modules`、`*venv`/`.env`、`site-packages`、`dist-info`、
  `__pycache__`、`.pytest_cache`、`target`、`Library` 等依赖与缓存目录，
  单次上限 2000 条，并按时间倒序上报（交付物通常是最后写的那个）；
- `ArtifactCollector` 只收集「本轮写过的路径集合」；
- 上限：256 个跟踪会话、每轮 200 个写入；
- 上报串行化（`shellWriteMu`），避免同一会话两条并发命令互相串味；
- 收集时**逐个 `StatSessionFile`** 解析记录下来的绝对路径（`resolveWrittenEntries`），
  拿到权威 size/mtime 后只读这一个文件；只有拿不到单文件元数据时才退回
  `ListSessionFiles` 递归列举（该列举有 500 条上限）。

> 这一节修过两次，两个坑都要知道：
>
> 1. **v2.9.4**：收集时只走递归列举、上限 500 条，项目文件数超过 500 时本轮
>    生成的 PDF 排在 500 名之后 → `PickWrittenEntries` 匹配不到 → 日志
>    `written paths not found … written=2 listed=500`，产物面板空白而文件已在磁盘。
>    现在先 stat 记录路径，绕开列举上限。
> 2. **v2.9.5**：比上面更根本——**shell 写出的文件从来没被记录过**。上报逻辑要求
>    `inspected == false` 才去快照项目根，而 host 适配器实现了 `ListSessionFiles`，
>    `inspected` 恒为 true，于是「命令产出的文件」这条分支永远不执行；只有文件工具
>    写的 md 进了产物。现在改成跑完按 mtime 扫一次（`FilesWrittenSince`）并逐条
>    `noteTurnWrite`，与列举上限彻底解耦。

### 6.7 本机命令执行与审批

| 项 | 值 |
|---|---|
| 后端 | `internal/localsandbox`：macOS **Seatbelt**（`sandbox-exec`）；Windows 有独立实现；**Linux 无实现**（`ErrUnsupportedPlatform: only macOS is supported today`） |
| Shell | `/bin/bash --noprofile --norc -c` |
| 超时 | 默认 120s，硬上限 10 分钟 |
| 输出上限 | 每流 1MB（模型可见切片另有 64KB 上限） |
| 审批原因 | `delete`（删除）、`sandbox_denied`（越权被拦后请求放宽）、`file_write`（文件工具写到会话范围外） |
| 审批模式 | `ask`（默认，逐次确认）/ `auto`（自动放行，仍受策略约束） |
| 构建隔离 | `internal/container/sandbox_host.go` 带 `//go:build desktop`；web/server 用 stub，**绝不**在无沙箱时执行命令 |
| 审批回执接口 | `POST /api/v1/agent/tool-approvals/:pending_id`（`approve`/`reject` + `scope`），由 `RegisterAgentApprovalRoutes` 无条件注册；**不能**跟着 MCP 开关走（v2.9.2 之前挂在 `RegisterMCPServiceRoutes` 里，`FeatCutMCP=true` 时点「允许一次 / 拒绝」直接 404） |

策略由 `PolicyBuilder` 从「工作空间根 + App 数据目录 + skills 目录」编译；
文件工具不走 OS 沙箱（WeKnora 本身持有用户权限），由 `PathGuard` 限制在会话范围。

---

## 7. 桌面端实现

### 7.1 架构

- **Wails v2**（v2.12.0）壳：`cmd/desktop/main.go`（`//go:build !bindings`）；
- Go 进程内起 **Gin HTTP 服务**，WebView 通过 `http://127.0.0.1:<port>/` 加载；
- 端口：默认 **8740**，被占用则退化为随机端口；用户可在设置里改，也可开启 `http_bind_public` 做局域网访问；
- 前端资源：开发期由 Vite 提供；打包后从 `Contents/Resources/web` 读取（`desktop_webdir.go`）；
- 自定义窗口拖动 JS 注入（处理内嵌标题栏与红黄绿按钮避让）：`cmd/desktop/main.go:55` 给 `<html>` 打 `wails-desktop` 类，前端所有避让规则都挂在 `html.wails-desktop` 下；折叠侧栏时 `.main` 还会带 `is-sidebar-collapsed`。折叠态侧栏宽度在桌面端改为 **92px**（`components/menu.vue` 的 `.aside_box--collapsed` 内 `html.wails-desktop &` 覆盖，浏览器仍是 48px）：左右对称留白，内容中心正好是 46px —— 与 macOS 红黄绿按钮带中心一致（展开态 `.sidebar_winctl__spacer` 76px = 左 20 + 三颗 12 + 两处 8，按钮带 20~72，中心 46），所以竖排图标与红黄绿同处一条竖线，右缘还多出 20px 余量，右侧内容（从 92px 起）不贴按钮带（见 §9.6）。折叠态图标同时放大一档（`--sidebar-icon-size: 20px`、命中区 36px）。

### 7.2 启动顺序（`cmd/desktop/main.go`）

> 入口先经过启动器（Windows 安装版）：`国研智研体-启动器.exe` → 主程序。启动器不属于业务，
> 只做两件事——**先留证据，再拉起**。它存在的原因见 §12.16.3：主程序若在 `CreateProcess`
> 阶段就被安全软件拦掉，进程根本不存在，主程序自己的 `boot.log` 一行都不会有。

```
# 第 0 步（安装版的快捷方式指向它）：cmd/wklaunch
launch: version=0.9.0 os=windows/amd64 exe=…\国研智研体-启动器.exe
target: …\国研智研体.exe exists=true size=242294272
spawn: ok pid=…                        → 进入下面的主程序启动顺序
# 失败时：spawn: failed code=225 (0x000000E1) 被安全软件阻止 …
```

> 资源根解析：优先 `WEKNORA_RESOURCE_ROOT`（Linux AppImage 由 AppRun 导出），其次 macOS `.app` 的
> `Contents/Resources`，最后从可执行文件向上找 `config/config.yaml`；找到后 `chdir` 过去，
> `.env`、`config/`、`public.key`、`web/` 都以它为基准（`desktopConfigRoot`）。

```
ensureDesktopLiteEdition()        → handler.Edition = "lite"（免密建号/能力清单依赖）
configureDesktopStorage()          → DB 路径重定向到 App Support（便携模式走 WK_PORTABLE_DIR）
configureDesktopFileStorage()      → 上传目录（默认 ~/.weknora/data/files，便携模式 <portable>/files）
configureDesktopSSRFWhitelist()    → 未显式设置时 SSRF_WHITELIST_EXTRA = 127.0.0.1,localhost,::1
ensureDesktopSigningKey()          → 本地令牌签名密钥（首次生成）
SetHostApprovalModeLoader()        → 审批模式（ask/auto）
SetHostProjectDirsLoader()         → 已授权目录白名单
setupDesktopLicense()              → 公钥 → licenser.Service
BuildContainer()                   → DI 容器（注入上面的 service / 目录 Loader）
promoteDesktopDefaultAdmin()       → 首个 admin@weknora.local 提权
NewApp() / HTTP server / webview
SetHostProjectPicker/SetHostProjectDirStore/SetHostProjectDirRevealer  → 在 NewApp 之后安装
```

### 7.3 数据目录

Windows 上 `%APPDATA%\国研智研体\logs\` 有两个文件，排查时**先看前者**：

| 文件 | 谁写 | 判读 |
|---|---|---|
| `launcher.log` | 启动器（`cmd/wklaunch`） | 有 `spawn: ok pid=…` = 主程序进程已被创建；有 `spawn: failed code=225` = 被安全软件/组策略拦在创建阶段，**此时 `boot.log` 必然不存在**，不是 bug 是证据 |
| `boot.log` | 主程序（`cmd/desktop/bootlog.go`） | 有 = 进程起来了；末尾有 `PANIC:` = 业务初始化失败 |

`launcher.log` 只有安装版才有；绿色版单文件与 macOS/Linux 都不经过启动器（见 §11 P2 已知问题）。

| 模式 | 位置 |
|---|---|
| 常规 | `~/Library/Application Support/国研智研体/`（prefs、license、signing.key）<br/>数据库 `…/国研智研体/data/weknora.db`；上传 `~/.weknora/data/files`；日志 `~/Library/Logs/国研智研体/国研智研体.log`（lumberjack 轮转：50MB × 3 份，保留 28 天） |
| 便携（`WK_PORTABLE_DIR`） | 该目录下：`data/`、`files/`、`jobs/`、`logs/desktop.log`、`signing.key`、`desktop-prefs.json`、`license/` |
| Windows（v3.24） | `%APPDATA%\国研智研体\`：`data/weknora.db`、`data/files/`、`logs/desktop.log`、`logs/boot.log`、`signing.key`、`desktop-prefs.json`、`license/`。**不再写安装目录**：`C:\Program Files\…` 只读，早期版本把相对路径的 `DB_PATH` 解析到那里，sqlite 打不开就 panic，而 Windows 没有控制台 ⇒ 表现为「双击没反应」 |

交付包里的 `启动国研智研体.command` 就是便携模式：

```bash
export USE_PORTABLE=1
export WK_PORTABLE_DIR="$SCRIPT_DIR/数据"
export SSRF_WHITELIST="coding.dashscope.aliyuncs.com,dashscope.aliyuncs.com,*.aliyuncs.com"
xattr -dr com.apple.quarantine 国研智研体.app
open 国研智研体.app
```

`desktop-prefs.json` 结构（节选）：

```json
{"http_port":8740,"http_bind_public":false,
 "project_dirs":["/Users/x/proj"],"approval_mode":"ask"}
```

### 7.4 静默建会话（v2.5：授权码是唯一凭证）

用户侧没有「登录」，但后端接口仍挂在 JWT 上，所以壳必须替用户完成一次会话建立：

- 壳暴露 `GetAutoSetupToken()`（进程内随机令牌，经 `X-WeKnora-Desktop-Token` 头传回）；
- 前端 `utils/desktopSession.ts` 的 `ensureDesktopSession()` 统一处理三种情况：已有会话 → 用存量 token 走 `/auth/me` 复原 → 调 `autoSetup()` 建号；入口页与路由守卫共用它；
- 后端校验：`Edition == "lite"` + 令牌常量时间比较 + 授权闸门（无有效授权时同样 403）；
- 默认账号 `admin@weknora.local`；启动时若已是唯一系统管理员候选则提权（已有其他管理员时不抢权限）；
- 失败时的表现：入口页显示「无法建立本机会话」+ 重试，并提示「请通过桌面版应用启动」，不再退回任何登录表单。

### 7.5 端口与局域网

- 默认端口 **8740**（`desktopDefaultHTTPPort`，`cmd/desktop/main.go:784`）；被占用则自动回落随机端口；
- 设置里可改端口（`Get/SetDesktopHTTPPortSetting`，写入 `desktop-prefs.json`，1–65535 生效）；
- 开启 `Get/SetDesktopHTTPBindPublicSetting` 后监听 `0.0.0.0`，`GetAPILanBaseURL()` 返回可分享地址；
- 局域网访问仍受登录与（若启用）授权约束；`SSRF_WHITELIST_EXTRA` 默认只放行本机回环。

### 7.6 更新通道（v3.3：自有服务优先，GitHub 仅兜底）

更新检查分两条通道，**自有通道优先**：

| 通道 | 配置方式 | 用途 |
|---|---|---|
| 自有（推荐） | `UPDATE_BASE_URL=http://<管理端>:8091 bash scripts/oem-build-lite.sh`（等价 `-X main.updateBaseURL=…`）；运行期 `WK_UPDATE_BASE_URL` 可覆盖 | 内网/离线交付的正式通道，包与元数据都在发码端 |
| GitHub | `UPDATE_REPO=<owner>/<repo>`（等价 `-X main.updateRepo=…`）；运行期 `WK_UPDATE_REPO` 可覆盖 | 仅开发自测，客户现场不可达 |
| 都不配 | — | 「检查更新」提示「这个安装包没有配置更新服务…」，不发起网络请求 |

```bash
# 正式发行：指向客户内网的授权管理端
UPDATE_BASE_URL=http://192.168.1.9:8091 APP_NAME=国研智研体 bash scripts/oem-build-lite.sh
```

- 自有通道的检查逻辑见 §5.11：`GET /api/updates/latest?platform&arch&channel&current`，
  只有服务端判断「有更新」**并且**客户端 semver 复核通过才提示；下载走 `/api/updates/download/{id}`；
- 启动时静默检查（失败只写日志，不弹框——内网离线是常态），用户手动点「检查更新」才提示失败原因；
- `WK_UPDATE_CHANNEL=beta` 可切到预发布通道，无需重新打包；
- GitHub 通道若要用私有/内网镜像，仍需改 `checkUpdate` 里的 URL 前缀（当前为公共 API）。

> 为什么默认不填：填错仓库比关闭更危险——它会把客户引导到别人的安装包；
> 关闭至少是「明确告诉用户去问管理员」。自有通道同理，base URL 必须指向客户自己的管理端。

### 7.7 打包脚本（桌面）

| 脚本 | 作用 |
|---|---|
| `scripts/oem-build-lite.sh` | 统一构建入口：写 `VERSION.embedded` → 准备 anydoc → `wails build` → 调平台打包 |
| `scripts/package-macos.sh` | 给 `.app` 注入 `config/config.yaml`、`migrations/`、`.env`、`VERSION`、`web/`、`public.key`、许可清单；可选签名/公证；生成 DMG |
| `scripts/package-linux.sh` | AppImage（需 `libwebkit2gtk-4.1-0`、`libgtk-3-0`，`webkit2_41` tag） |
| `scripts/package-windows.ps1` | NSIS 安装包 |
| `internal/localsandbox/winhost/` | Windows 受限 PowerShell 后端（v3.46） |
| `internal/types/settings_bundle.go`、`internal/application/service/settings_bundle.go`、`internal/handler/settings_bundle.go` | 集中配置包（v3.47） |
| `config/builtin_agents.yaml`（岗位专家包段）、`internal/types/expert_pack.go`、`internal/handler/expert_pack.go` | 岗位专家包（v3.48） |
| `frontend/src/api/expertPack/index.ts`、`views/chat/index.vue` 顶栏专家下拉 | 专家包选择（v3.48） |
| `frontend/src/api/settingsBundle/index.ts`、`views/settings/SettingsConfigBundle.vue` | 配置包导出/导入页（v3.47） |
| `docs/windows-regression-checklist.md` | Windows 真机回归表（v3.46） |
| `scripts/package-licadmin.sh` | 授权管理端 `.app`（`CGO_ENABLED=1`，SQLite 需要；`NATIVE=1` 出原生窗口版，见 §5.12） |
| `scripts/package-mac-app.sh`、`package-lite.sh` | 上游遗留，OEM 不使用 |
| `scripts/check-license-bundle.sh` | 校验 GPL 转换依赖（opencc/cedar）未回流、许可清单完整 |

构建标签：`desktop production sqlite_fts5`（默认再加 `anydoc`，`SKIP_ANYDOC=1` 可跳过）。
`production` 让前端从内嵌资源加载；`sqlite_fts5` 启用全文索引；`desktop` 打开本机沙箱。

---

## 8. 构建与发布（桌面）

> 本章只讲桌面端。Docker 形态已移除，`cmd/server` 仅用于本地开发与接口调试（见 §3.4）。

### 8.1 发布前检查清单

```bash
# 1) 依赖替换必须都是「仓库内相对路径」，否则客户源码包/CI 编译失败
grep -n "^replace" go.mod
# 期望恰好两行，且都以 ./ 开头：
#   replace github.com/firecrawl/anydoc/go => ./third_party/anydoc-go
#   replace github.com/shoenig/go-m1cpu => ./third_party/go-m1cpu
grep -rn "\.\./tools" go.mod go.sum           # 期望：无输出

# 2) 版本号三处一致
cat VERSION                                   # 0.9.0
grep productVersion cmd/desktop/wails.json    # 0.9.0
grep '"version"' frontend/package.json        # 0.9.0

# 3) 品牌与更新源残留（详见 §10）
grep -rn "知识工作台" frontend/index.html scripts/*.sh scripts/*.ps1   # 期望：无输出
grep -rn "Tencent/WeKnora/releases" cmd/desktop                      # 期望：无输出

# 4) 授权公钥（缺失时打印警告，客户端将不启用闸门）
ls licadmin-data/public.key

# 5) 许可清单（GPL 转换依赖不得回流）
bash scripts/check-license-bundle.sh

# 6) 单元测试（授权 + 桌面壳资源解析）
go test ./internal/license/... ./internal/licenser/... ./cmd/desktop/
```

### 8.2 桌面构建（三平台）

**macOS arm64（主交付平台，已实测）**

```bash
export GO111MODULE=on GOPROXY=https://goproxy.cn,direct
export GOCACHE=$PWD/../tools/gocache GOMODCACHE=$PWD/../tools/gomodcache
export PATH="$PWD/../tools/go/bin:$PWD/../tools/node24/bin:$PATH"

# 默认 APP_NAME 已是国研智研体；如需覆盖：APP_NAME=... bash scripts/oem-build-lite.sh
# 需要更新通道时追加其一（脚本会拼进 -ldflags）：
#   UPDATE_BASE_URL=http://<客户管理端>:8091    ← 正式交付（自有通道，见 §5.11）
#   UPDATE_REPO=srit/knowledge-workbench        ← 开发自测（GitHub）
bash scripts/oem-build-lite.sh
```

脚本会往 `-ldflags` 里塞两套版本信息，缺一套就会出现「应用里版本号是 unknown」：

| 变量 | 作用 |
|---|---|
| `main.version` | 窗口标题/更新检查用的应用版本 |
| `internal/handler.Version` / `.CommitID` / `.BuildTime` / `.GoVersion` | 「关于」页「软件版本」卡读的后端版本信息 |
| `main.updateBaseURL` | 自有更新通道 base URL（`UPDATE_BASE_URL` 注入，v3.3） |
| `main.updateRepo` | GitHub 更新通道 `owner/repo`（`UPDATE_REPO` 注入，仅自测） |

`CommitID` 取 `git rev-parse --short HEAD`，工作区有未提交改动时自动加 `-dirty` 后缀
（交付现场看到 `cbdceba-dirty` 就知道不是干净 tag 打的包）。注意这段在 `pushd cmd/desktop`
之后执行，脚本里用的是 `${repo_root}` 而不是相对路径——早期写成 `$(dirname "$0")/..`
时 cwd 已切走，`CommitID` 会静默变成 `unknown`。

构建脚本的行为：写 `cmd/desktop/VERSION.embedded` → 准备 anydoc Rust 静态库（首次 10~20 分钟，
之后命中缓存；`SKIP_ANYDOC=1` 跳过）→ `wails build -tags "desktop production sqlite_fts5 anydoc"`
→ 调 `package-macos.sh` 注入资源并生成 DMG。

> `wails build` 带了 `-m`（跳过 `go mod tidy`）。原因：本仓库把 `GOMODCACHE` 放在
> `<repo>/tools/` 下，`go mod tidy` 会把 module cache 里的 `@version` 目录误当模块内包遍历，
> 直接报 `import path ... should not have @version`。`go.mod` 本身是完整的，跳过 tidy 不影响构建。

产物（`cmd/desktop/build/bin/`）：

```
国研智研体.app
国研智研体-0.9.0-macOS-arm64.dmg      # hdiutil 不可用时回退同名 .zip
```

> DMG 生成依赖 `hdiutil`；在受限环境/无窗口会话下会报 `OSStatus error 1`，脚本自动回退同名 `.zip`
> 并仍以 0 退出（v2.1 修过一个 DMG 失败导致脚本误报错的 `ls` 通配问题）。

> **注入资源后必须重新签名（v2.6.1 修复）**：`wails build` 产出的是 ad-hoc 签名，随后
> `package-macos.sh` 会往包里写 `Resources/web`、`public.key`、`config/`、`migrations/`、`.env`
> 并用 PlistBuddy 改 `Info.plist`，签名当场失效。命令行直接执行 `Contents/MacOS/国研智研体`
> 仍能跑，但**双击会被 LaunchServices 拒绝**（提示「应用已损坏」或点了没反应）。脚本现在
> 固定执行 `codesign --force --deep --sign - <app>`，校验方式是：
>
> ```bash
> codesign --verify --deep --strict dist_install/国研智研体.app   # 必须无输出
> open dist_install/国研智研体.app                                # 必须能起进程
> ```
>
> 有正式证书时用 `SIGN_IDENTITY="Developer ID Application: ..."`，脚本改为走 Developer ID，
> 再配 `NOTARY_PROFILE` 公证。

> **zip 用 ditto 生成（v2.6.1 修复）**：早期用 `zip -qry .`，有两个坑——① Info-ZIP 写中文名
> 常不带 UTF-8 标记，macOS 解压后目录名变成 `???.app`，而 `Info.plist` 里 `CFBundleExecutable`
> 仍是中文，解压出来照样打不开；② zip 源是 DMG 暂存目录，会把 `ln -s /Applications` 一起打进包。
> 现在改为 `ditto -c -k --sequesterRsrc --keepParent <app> <zip>`，解压后是单个 `国研智研体.app`
> 且签名保持有效。注意 `unzip -l` 查看这类归档时**可能仍显示乱码**，那是 Info-ZIP 列表的老问题，
> 用 `ditto -x -k <zip> .` 或访达双击解压即可。

> `dist_install/` 里的是人工从该目录归集的交付副本，不是脚本输出目录；两者内容应一致。
> 旧包统一移到 `dist_install/_旧构建备份-<日期>/`，发版时注意别拿旧副本。

**Windows / Linux**

```bash
# Windows（PowerShell，在 Windows 上执行）：只做资源注入 + NSIS 安装包，exe 由 wails 产出
pwsh -File scripts/package-windows.ps1 -AppName 国研智研体 -Version 0.9.0

# Linux：AppImage，需 libwebkit2gtk-4.1-0 / libgtk-3-0，构建带 webkit2_41 tag
bash scripts/package-linux.sh 国研智研体 0.9.0
```

**Windows 桌面版构建（v3.17）**

Windows 包有两条路，脚本都支持：

```bash
# 路线 A：在 macOS 上交叉编译（需要 MinGW-w64 + Rust 的 windows-gnu target + makensis）
brew install mingw-w64 makensis
rustup target add x86_64-pc-windows-gnu
TARGET=windows/amd64 bash scripts/oem-build-lite.sh

# 路线 B（推荐）：在 Windows runner / Windows 机器上原生构建
#   依赖：Go 1.26、Node 22、Wails v2.12、MinGW-w64（gcc/g++）、Rust + x86_64-pc-windows-gnu、NSIS
MINGW_CC=gcc MINGW_CXX=g++ TARGET=windows/amd64 bash scripts/oem-build-lite.sh
# 仓库内置 CI：.github/workflows/desktop-windows.yml（windows-latest，产物 desktop-windows-amd64）
```

脚本在 windows 目标下会额外做四件事，缺一件就会在编译或运行期暴露：

| 动作 | 原因 |
|---|---|
| 强制 `CGO_ENABLED=1` 并把 `CC`/`CXX` 指向 MinGW（`MINGW_CC`/`MINGW_CXX` 可覆盖） | sqlite3 / sqlite-vec / duckdb / anydoc 全是 cgo；wails 只设 `GOOS/GOARCH`，不装编译器 |
| 写一个 `sqlite3.h` 垫片到 `tools/cgo-include/` 并加进 `CGO_CFLAGS` | `sqlite-vec` 的 cgo 写的是 `#include "sqlite3.h"`：macOS 由 SDK 提供，MinGW 的 sysroot 没有 |
| 只按目标平台查 anydoc 静态库（`third_party/anydoc-go/lib/windows_amd64/libanydoc_go.a`） | 旧逻辑用 `find` 找任意 `.a`，会把 macOS 的库误判成「已存在」而跳过编译，最后链接失败 |
| anydoc 用 `TARGET=x86_64-pc-windows-gnu` 编（Rust 侧链路也指向 MinGW） | Go 侧是 `-lanydoc_go`；用 MSVC 的 `.lib` 与 MinGW 的 `libstdc++` 对不上 |

**工具链必须是 UCRT64 + posix 线程模型**（v3.19 实测结论，最容易踩的坑）。duckdb 的
`duckdb-go-bindings/lib/windows-amd64` 预编译静态库是 UCRT + winpthreads 编出来的：

| 用了错的工具链 | 报错 |
|---|---|
| MSVCRT（Chocolatey 默认的 mingw、Debian 的 `gcc-mingw-w64-x86-64`） | `undefined reference to __stdio_common_vsnprintf_s`、`__imp___timezone`、`__imp___tzname`、`std::basic_streambuf<...>::seekpos(std::fpos<_Mbstatet>, ...)` |
| win32 线程模型 | `undefined reference to pthread_mutex_init/lock/unlock/destroy`（来自 `libparquet_extension.a`） |

所以：Windows 原生构建请用 **MSYS2 UCRT64** 终端（`pacman -S mingw-w64-ucrt-x86_64-gcc`），
CI 里用 `msys2/setup-msys2` 的 `msystem: UCRT64`（workflow 已按此配置，并加了
`gcc -dM -E` 检查 `_UCRT` 的硬性把关）。

**从 macOS/Linux 交叉编译到 Windows 目前走不通**（v3.19 在 Linux 容器里验证过）：
Debian 的 MinGW 只有 MSVCRT 版本（装 `gcc-mingw-w64-x86-64-posix` 能解决 pthread，
但 UCRT / libstdc++ ABI 仍对不上 duckdb 的预编译库），换 zig 也只会带 libc++
（duckdb 要 GNU libstdc++）。结论：**Windows 产物必须在 Windows（或 Windows runner）上出**，
macOS 本机只保留脚本守卫。

产物：

```
cmd/desktop/build/bin/国研智研体.exe
cmd/desktop/build/bin/国研智研体-0.9.0-windows-amd64-Setup.exe   # 有 makensis 时
```

安装包名改成 `-windows-amd64-Setup` 是刻意的：客户端更新器 `cmd/desktop/update.go` 的
`findBestAsset` 按 `win` + `amd64` 匹配资产名，旧的 `-windows-x64-Setup.exe` 匹配不上，
会在「检查更新」时永远判定为最新。

**Windows 版的能力边界（重要）**：`internal/localsandbox/winhost/backend.go` 目前是**显式降级**，
`New()` 返回 `core.ErrUnsupportedPlatform` + `ErrFilesOnlyScope`（日志级别是 Warn，不是 Error）。
连带效果：

| 能力 | Windows | 说明 |
|---|---|---|
| 知识库问答、模型、插件 | 可用 | 全走 HTTP + 内嵌前端 |
| 项目 / 项目目录授权 / 项目文件 | 可用 | 目录选择走原生选择框；新增能力位 `settings.projectdir` 与沙箱解耦（v3.17） |
| 文件预览（PDF/Office/图片…） | 可用 | 预览走 `GET /api/v1/system/project-files/download` |
| 「命令执行」沙箱面板 | 不可用 | `settings.sandbox.host` 被清空 → 前端隐藏面板，绝不无沙箱执行 |
| 脚本产物自动进产物面板 | 不可用 | 产物依赖 shell 执行；文件工具写的文件仍可进产物 |

> 如果客户需要 Windows 上跑命令，得先实现 winhost（受限令牌 + Job Object + 目录授权），
> 这是独立工作量，不在本轮范围。

三个平台的脚本现在做**同一件事**：注入 `config/`、`migrations/sqlite/`、`.env`、`web/`、
`public.key`、`VERSION`、`LICENSE`、`THIRD_PARTY_NOTICES.md`、`licenses/`。公钥的三级查找顺序一致：
`LICADMIN_PUBLIC_KEY` 环境变量 → `~/Library/Application Support/国研智研体授权管理/licadmin-data/public.key`
→ 仓库 `./licadmin-data/public.key`；找不到只警告不中断（内部构建允许无闸门）。

**CI 实测（2026-11-25，`iamzhangdejian/srit-iassistant`，workflow `desktop-windows.yml`）**

第 19 次运行（commit `715dbef`）成功产出三件套，artifact `desktop-windows-amd64`（188.2 MB）：

| 产物 | 体积 | 形态 | 说明 |
|---|---|---|---|
| `国研智研体.exe` | 230 MB | PE32+ x86-64 GUI | 主程序；`web` 资源已由 wails 内嵌，但 `config/`、`migrations/`、`public.key` 仍需同级目录（安装包会一起放） |
| `国研智研体-0.9.0-windows-amd64-Setup.exe` | 52 MB | NSIS | **推荐交付**：WebView2 检测与静默安装、版本资源、图标、`/S` 静默、卸载保留用户数据 |
| `国研智研体-amd64-installer.exe` | 69 MB | NSIS | wails 模板自带安装包，仅作对照，不含我们的 WebView2/版本资源逻辑 |

> **架构与安装器外形（容易看错）**：三件产物里主程序是 **x86-64（amd64）**，PE 头 `machine=0x8664`、`PE32+`，可在任何 64 位 Windows 上跑；两个安装包本身是 `PE32 / i386`（`machine=0x014c`），这是 NSIS 安装器 stub 的固有形态——32 位 stub 同时能在 32/64 位 Windows 上运行，安装进去的 payload 仍是 64 位主程序。**不要因为 `file` 显示 `Intel 80386` 就以为装的是 32 位版本**。产物名里的 `amd64` = x86_64（Windows 的 arm64 会显示 `0xaa64`，我们没有出 arm64 包）。

构建链关键点（都已写进脚本，别「优化」掉）：

| 环节 | 做法 | 不加会怎样 |
|---|---|---|
| wails 构建 | `wails build … -skipembedcreate -m` | `-m` 避免 go mod tidy 扫 `tools/gomodcache` 里的 `@version` 目录；`-skipembedcreate` 避免 `packages.Load` 误报 `… without types was imported` |
| sqlite 头 | 写 `tools/cgo-include/sqlite3.h`（`#include "sqlite3-binding.h"`），`-I` 用 `cygpath -m` | `sqlite-vec.h: sqlite3.h: No such file or directory`（MinGW 不认 `/d/…`） |
| 模块缓存 | `go list` 失败先 `go mod download github.com/mattn/go-sqlite3` | 空缓存 runner 上垫片定位失败，直接退出 |
| 前端 | `NODE_OPTIONS=--max-old-space-size=6144` | `FATAL ERROR: Reached heap limit` |
| 产物命名 | 先编 `weknora-desktop-tmp`，`popd` 后改名成 `国研智研体.exe` | `-o` 只当文件名用、不补 `.exe`，`out/` 收集不到 |
| 安装包 | NSI 里 `OutFile "<repo>\cmd\desktop\build\bin\…-Setup.exe"` 绝对路径 | 相对路径落到 `windows_staging`，随后被清理，日志是「编译完成 + 安装包未生成」 |
| NSIS | `echo "C:/Program Files (x86)/NSIS" >> $GITHUB_PATH` | choco 装的 `makensis` 不在 PATH，静默跳过安装包 |


由于本机只有 macOS 工具链，Windows/Linux 用「只组装、不生成安装包」的模式做了**资源注入实测**
（不需要目标平台的编译器）：

```bash
# Linux：只组装 AppDir，跳过 appimagetool
STAGE_ONLY=1 LICADMIN_PUBLIC_KEY=/path/to/public.key \
  bash scripts/package-linux.sh 国研智研体 0.9.0
# → cmd/desktop/build/AppDir/usr/share/国研智研体/{config,migrations,web,public.key,...}

# Windows：只组装安装目录，跳过 makensis
pwsh -File scripts/package-windows.ps1 -AppName 国研智研体 -Version 0.9.0 -StageOnly
# → cmd/desktop/build/windows_staging/{国研智研体.exe,config,web,public.key,...}
```

两条链路注入的 `public.key` 与源文件 **md5 一致**（`f9dc0aac…`），`AppRun` 在随机挂载点下仍能定位资源
（实测把 AppDir 复制成 `/tmp/appimage-sim` 后执行，输出的 `WEKNORA_RESOURCE_ROOT`、`public.key`、`config` 全部正确）。

**三平台的资源布局与查找方式**（`cmd/desktop` 的 `desktopConfigRoot` / `readBundledPublicKey`）：

| 平台 | 资源位置 | 程序如何找到 |
|---|---|---|
| macOS `.app` | `<app>/Contents/Resources/` | 按可执行文件路径推 `Contents/Resources`（`public.key` 同目录） |
| Windows 安装目录 | 与 `.exe` 同级 | 向上查找 `config/config.yaml`；`public.key` 先看 `exe` 同目录 |
| Linux AppImage | `<mount>/usr/share/国研智研体/` | `AppRun` 导出 `WEKNORA_RESOURCE_ROOT`，程序优先采用它；`public.key` 走 `./public.key`（启动时已 chdir 到资源根） |
| 三平台（技能） | `Resources/skills/` · `<安装目录>/skills/` · `usr/share/<app>/skills/` | 启动时按 `Resources/skills/<name>/SKILL.md` 发现，装进 `~/.weknora/skills`（见 §5.10） |

> 真实的 NSIS 安装包与 AppImage 仍需在目标系统上生成（需要 `makensis` / `appimagetool` + WebKitGTK）。
> 本机验证到「资源注入 + 路径解析」为止；目标平台的运行时依赖见 §12。

> Windows 需 WebView2 Runtime（Win10 1809+ 自带），Linux 需 `libwebkit2gtk-4.1-0` / `libgtk-3-0`。

**构建标签的含义**

| tag | 作用 |
|---|---|
| `desktop` | 打上 Wails 壳所需代码，并启用本机沙箱（`sandbox_host.go`）；非 desktop 构建走 stub，绝不无沙箱执行命令 |
| `production` | 前端从内嵌静态资源加载，而不是 dev server |
| `sqlite_fts5` | 启用 SQLite 全文索引（缺了建表/检索会报错） |
| `anydoc` | 内链 Rust 文档解析（`third_party/anydoc-go`） |

### 8.3 发版与交付物

| 交付物 | 来源 | 说明 |
|---|---|---|
| `国研智研体.app` | `cmd/desktop/build/bin/` | 完整应用（可执行 + Resources） |
| `国研智研体-<ver>-macOS-<arch>.dmg`（或 `.zip`） | 同上 | 分发用；未签名/未公证时客户需 `xattr -dr com.apple.quarantine` |
| `启动国研智研体.command` | 手工维护 | 便携模式启动器（`WK_PORTABLE_DIR=./数据`），与 `.app` 一起交付 |
| `国研智研体授权管理.app` | `cmd/licadmin/build/` | **只给发码方**，绝不随客户端分发（内含私钥） |
| `国研智研体-启动器.exe` | `cmd/desktop/build/bin/` | Windows 安装版入口（约 2 MB）。桌面与开始菜单快捷方式都指向它；它再拉起 `国研智研体.exe`。**必须与主程序同目录** |
| `诊断/国研智研体-诊断.exe` | CI 现编（`./cmd/windiag`） | 最小探针，约 2 MB，不依赖业务代码与 CGO。客户机上双击一次即可区分「机器跑不了」与「软件初始化失败」 |
| `manifest.json` / `SHA256SUMS.txt` | CI 生成（不可手填） | 版本、源提交、构建时间、安装目录、入口文件名 + 每个文件的 SHA-256。白名单申报与「这个包是哪次构建」都用它 |

发版步骤：

1. 改仓库根 `VERSION`（同时决定 `VERSION.embedded` 与 DMG 名）；
2. 跑 §8.1 清单，确认没有 `go-m1cpu` replace、版本三处一致、品牌/更新源无残留；
3. `bash scripts/oem-build-lite.sh`；
4. 把 `cmd/desktop/build/bin/` 下的 `.app` + `.dmg`（或 `.zip`）+ 启动脚本归集到 `dist_install/`；
5. 客户机上双击验证一次：首次启动停在入口页（显示网卡与指纹）→ 粘贴授权码「绑定并进入」→ 自动建会话进对话页 → 选项目目录 → 对话 → 产物。

签名与公证（可选，客户机无 Gatekeeper 警告时需要）：

```bash
SIGN_IDENTITY="Developer ID Application: 你的公司 (TEAMID)" \
NOTARY_PROFILE="notary-profile-name" \
bash scripts/package-macos.sh 国研智研体 0.9.0
```

### 8.4 发码端构建

```bash
bash scripts/package-licadmin.sh
# → cmd/licadmin/build/国研智研体授权管理.app
#   以及 cmd/licadmin/build/国研智研体授权管理-1.0.0-macOS.zip
```

发码端首次启动会自动生成 Ed25519 密钥与访问口令，写在自己的数据目录
（`~/Library/Application Support/国研智研体授权管理/licadmin-data`），并打开浏览器。
**私钥只存在这里**；客户端只带 `public.key`。

---

## 9. 验收清单

> 标注「代码确认」= 本次读码可证；「11-14 实测」= 旧版浏览器/接口实测，本次未复跑；「待测」= 需要补跑。

### 9.1 界面与路由

| # | 验收项 | 期望 | 来源 |
|---|---|---|---|
| 1 | 访问 `/` | 跳 `/platform/creatChat` | 代码确认 |
| 2 | 页面标题 | 国研智研体（`App.vue` 运行时设置） | 代码确认 |
| 3 | 侧栏 4 项 | 对话问答 / 知识库 / 插件市场 / 系统设置 | 代码确认 |
| 4 | 项目树 | 位于「系统设置」下方，可展开会话 | 代码确认 |
| 5 | 无 agent 选择器 | 输入框无 agent 入口 | 代码确认 |
| 6 | 沙箱 Tab | 产物 / 项目文件（无终端/桌面） | 代码确认 |
| 7 | 设置分区 | 6 个分区（§2.5）；系统分组只有「关于」一项，桌面发行版才出现 | 代码确认 |
| 8 | 授权入口 | 三处：未授权时入口页的「绑定授权」卡片、侧栏底部授权状态条、进入系统后「系统设置 → 授权」分区（状态 + 续期） | v2.3–v2.7 代码确认 |
| 9 | 无账号概念 | 侧栏底部只有一行授权状态；菜单无「退出登录」；设置页无「个人资料」；页面无头像/用户名/邀请铃铛 | v2.7 代码确认（截图 `_sidebar_preview/`） |
| 9 | 无登录表单 | 入口页与设置页均无邮箱/密码/注册/找回密码入口 | v2.5 代码确认 |
| 10 | 密码接口已关闭 | `curl /api/v1/auth/login` 返回 404 `AUTH_ENDPOINT_DISABLED`；`/auth/config` 回报 `password_login_enabled=false` | v2.6 实测 |

### 9.2 接口

**第一步：不需要 token 就能验的「认证面已关闭」**

```bash
# 9 条都应 404，且 body 带 AUTH_ENDPOINT_DISABLED（v2.6 实测通过）
for p in auth/login auth/register auth/register-by-invite auth/invitations/lookup \
         auth/change-password; do
  printf '%-34s ' "$p"
  curl -s -o /tmp/b -w '%{http_code} ' -X POST "http://127.0.0.1:8080/api/v1/$p"
  grep -o 'AUTH_ENDPOINT_DISABLED' /tmp/b || echo '(no code)'
done
for p in auth/oidc/config auth/oidc/url auth/oidc/start auth/oidc/callback; do
  printf '%-34s ' "$p"
  curl -s -o /tmp/b -w '%{http_code} ' "http://127.0.0.1:8080/api/v1/$p"
  grep -o 'AUTH_ENDPOINT_DISABLED' /tmp/b || echo '(no code)'
done

# 仍应 200，且明确回报「密码登录已关闭」
curl -s http://127.0.0.1:8080/api/v1/auth/config
# {"complex_password_enabled":false,"oidc_enabled":false,"password_login_enabled":false,
#  "registration_mode":"closed","success":true}
```

**第二步：带 token 的路由裁剪回归**

v2.6 起没法再用 `/auth/login` 换 token。两种做法：

- 临时把 `internal/middleware/auth.go` 的 `PasswordAuthDisabled` 改 `false` 重编 `cmd/server`，
  跑下面这段；验完改回来；
- 或直接在桌面 `.app` 里进入系统，从浏览器 DevTools 的 `localStorage.weknora_token` 取值。

```bash
TOKEN=<上一步得到的 token>

# 应 404（已裁）
for p in agents automations mcp-services datasource organizations \
         tenants/current/members; do
  curl -s -o /dev/null -w "$p %{http_code}\n" -H "Authorization: Bearer $TOKEN" \
    "http://127.0.0.1:8080/api/v1/$p"
done

# 应 200（保留）
for p in knowledge-bases skills models auth/me projects system/capabilities \
         web-search-providers license; do
  curl -s -o /dev/null -w "$p %{http_code}\n" -H "Authorization: Bearer $TOKEN" \
    "http://127.0.0.1:8080/api/v1/$p"
done
```

> 审计日志的正确路径是 `/api/v1/tenants/<tenant_id>/audit-log`（`routes_auth_tenant.go:156`，受 `FeatCutAuditReport` 裁剪）。
> 不要用 `/api/v1/audit-log` 去探测，那条路径本来就不存在，404 不能证明裁剪生效。

| 断言 | 期望 | 来源 |
|---|---|---|
| `POST /api/v1/agent-chat/:session_id` | **不再 404**（路由存在；参数错返回 400；需 `session_id`） | 代码确认，接口待实测 |
| `GET /api/v1/web-search-providers` | **存在**（可能因未配置返回空列表） | 代码确认 |
| `GET /api/v1/license` | 200；`enabled` 桌面为 true、server 为 false | 代码确认 |
| `POST /api/v1/projects`（`cmd/server` 开发形态） | 403 目录未授权（有意设计，交付只用 `.app`） | 代码确认 |
| 无授权时业务接口 | 403 + `LICENSE_MISSING` | 代码确认 |

### 9.3 授权链路（桌面）

| # | 场景 | 期望 |
|---|---|---|
| 1 | 无授权码启动 | 停在入口页，「绑定授权」卡片显示网卡与指纹 |
| 2 | 导入本机授权码 | 自动建会话并进入系统（不出现任何账号密码表单），菜单按功能位显示 |
| 3 | 导入他机授权码 | 拒绝：「这张授权码不是发给本机的」 |
| 4 | 授权到期 3 天 | 可正常使用 + 宽限期提示 |
| 5 | 授权到期 10 天 | 只读模式：文档生成 403，其余可用 |
| 6 | 进入系统后看「系统设置 → 授权」 | 显示状态徽标、序列号/使用人/单位/有效期、已开通功能（未开通为灰色）、机器指纹与逐条网卡 |
| 7 | 在该分区粘贴新授权码并导入 | 立即生效（无需重启、无需重新进入），设置页与菜单权限同步刷新 |
| 8 | 手工把系统时间提前 | 判 invalid 并提示校准时钟 |
| 9 | 导入更早到期的码 | 拒绝（回滚防护） |
| 10 | 未绑定授权时直接访问 `/platform/creatChat` | 被守卫送回入口页，不出现登录表单 |
| 8 | 功能位缺 `chat` | 对话菜单隐藏 + 接口 403 `LICENSE_FEATURE_DENIED` |
| 11 | 换钥后导入旧钥签的码（v3.18） | 拒绝「授权码无效或已被篡改」，入口页同时显示「本机信任的签发密钥 X」，若记录里还有旧码的 `key_id` 则明确写出「两者不一致，请索取用新密钥重签的码」 |
| 12 | 旧码验签失败后导入新码（v3.18） | **导入成功**，审计写 `license_horizon_reset`（原因「旧授权码在当前公钥下已无法验签，历史水位作废」），不再被历史水位拦住 |
| 13 | 旧码仍可验签时导入更早到期的码（v3.18 回归） | 仍拒绝，提示带两侧日期：「这张授权码于 2026-12-01 到期，早于本机已用过的授权（2027-11-20），无法导入…」 |
| 14 | 导入 `rst` 复位码（v3.18） | 通过，审计写 `license_horizon_reset`（原因「导入复位码，发码方主动清空历史水位」），之后水位以新码为准 |
| 15 | 发码端缺私钥启动（v3.18） | 命令行：打印「未找到私钥…不会自动生成密钥」并退出码 2；双击版：弹确认框，取消即退出，绝不静默换钥 |

### 9.4 项目与沙箱（桌面）

| # | 场景 | 期望 |
|---|---|---|
| 1 | 首次进入对话页 | 提示选择项目目录 |
| 2 | 选择目录 → 建项目 | 项目出现在侧栏，目录名作默认名 |
| 3 | 未选项目点发送 | 前端拦截，不发请求 |
| 4 | 在项目下新建会话 | 会话落到该项目节点；从消息菜单「分支」出来的会话也留在同一项目节点下（v2.9.3） |
| 5 | 项目文件 Tab | 列出文件，可 @ 引用 |
| 6 | 让模型写 md | 产物出现在「产物」Tab，且不包含用户其他源码 |
| 7 | 模型执行 `rm` | 弹出审批卡（ask 模式）；点「允许一次」命令真的执行、点「拒绝」命令不执行且卡片标注已拒绝（v2.9.2 之前两者都报 404） |
| 8 | 删除有会话的项目 | 默认拒绝（refuse），可选迁移/级联删 |
| 9 | 删除项目 | 本地目录仍在磁盘上 |

### 9.5 桌面壳

| # | 场景 | 期望 |
|---|---|---|
| 1 | 双击 .app（已授权） | 自动建会话，直接进对话页，无登录步骤 |
| 2 | 顶部窗口 | 无系统标题栏文字，无遮挡红黄绿按钮 |
| 3 | 改端口重启 | 新端口生效，页面正常 |
| 4 | 开启 LAN | 另一台机器可访问入口页（未授权时显示绑定卡，已授权时进系统） |
| 5 | 检查更新 | 未配置更新源时提示「联系管理员」，不发网络请求；配置后只查自有仓库（§7.6） |
| 6 | 系统菜单与快捷键（v3.21） | 菜单栏四段「国研智研体 / Edit / View / Window」；⌘M 最小化、⌘W 关闭并退出、⌘Q 退出、⌘C/⌘V 在输入框生效 |

### 9.6 构建

| 断言 | 来源 |
|---|---|
| `go build -tags "sqlite_fts5" ./cmd/server` 通过（24.1s） | **11-20 实测** |
| `go build -tags "desktop sqlite_fts5" ./cmd/desktop` 通过（15.8s） | **11-20 实测** |
| `vue-tsc --noEmit -p tsconfig.app.json` 全项目 0 错误 | **11-20 实测**（命令无输出、exit 0） |
| `npm run build`（vite build）成功 | v2.1 实测（14.6s，dist/index.html 已是国研智研体） |
| `go test ./internal/license/... ./internal/licenser/...` | **11-20 实测通过**（含新增 `TestFailedServiceBlocksBusiness`） |
| `go test ./cmd/desktop/ -run TestResolveUpdateRepo` | v2.1 实测通过 |
| `go build` 三处（server / desktop / licadmin） | v2.1 复跑通过（改动后） |
| `go build -tags "desktop ... anydoc"` | 需 `CGO_LDFLAGS="-framework UniformTypeIdentifiers"`（Wails 2.12 引入 UTType；`wails build` 会自动追加，裸 `go build` 需手工加） |
| 打包产物冒烟：`/health` 200；`/` 返回 `<title>国研智研体</title>` | v2.1 实测（直接跑 `.app/Contents/MacOS/国研智研体` + `curl`） |
| 公钥损坏启动：`/api/v1/license` 返回 `enabled:true/state:invalid` 带中文原因；自动建号被拒 | v2.1 实测（`WK_LICENSE_PUBLIC_KEY=not-a-valid-key`） |
| `bash scripts/oem-build-lite.sh` 退出码 0；DMG 不可用时回退 zip | v2.1 修复后实测；v2.2 重新构建 85 MB（含内置 go-m1cpu） |
| `bash scripts/check-license-bundle.sh` | v2.1 实测通过（无输出即通过） |
| 管理端界面回归（11 个路由 + 分组折叠 + 图标栏 + 主题持久化） | v3.7 实测：`navlink` 11 个、分组 4 个；折叠「技能管理」后分组高度 101px → 29px 且 `localStorage.gy_admin_nav_groups={"skills":true}`；`#/skill-spec` 面包屑「技能管理 / 包格式与校验」；图标栏 64px、按钮 30×26 仍在（`top:52`）；刷新后 `data-theme=b`、`body` 背景 `rgb(7, 12, 20)` |
| `node --check app.js`、`go vet ./internal/license/licadmin/ ./cmd/licadmin/`、`go test ./internal/license/licadmin/` | v3.7 实测全绿（2.17s） |
| `grep -rn "go-m1cpu-patched"` / `grep -n "\.\./" go.mod go.sum` / `git grep "/Users/…"` | **v2.2 实测全为 0 命中**（仓库无本机路径依赖） |
| `go test ./cmd/desktop/` | **v2.2 实测通过**（资源根覆盖 + 公钥候选路径共 6 个新用例） |
| Linux 资源注入：`STAGE_ONLY=1 bash scripts/package-linux.sh` | **v2.2 实测**：AppDir 含 config/migrations/web/.env/licenses/public.key，公钥 md5 与源一致 |
| Windows 资源注入：`pwsh -File scripts/package-windows.ps1 -StageOnly` | **v2.2 实测**：windows_staging 同上，公钥 md5 一致 |
| AppRun 挂载点无关性 | **v2.2 实测**：AppDir 复制为 `/tmp/appimage-sim` 后执行，`WEKNORA_RESOURCE_ROOT`/`public.key`/`config` 全部命中 |
| `WEKNORA_RESOURCE_ROOT` + 资源根公钥被发现 | **v2.2 实测**：`/api/v1/license` 返回 `enabled:true/state:missing`（有公钥、未导入码） |
| v2.5 入口页重写后 `vue-tsc` / `npm run build` | **11-20 实测**：type-check 0 错误（exit 0 无输出）、vite build 15.05s |
| `go test ./internal/license/... ./internal/licenser/...`（v3.0） | **11-23 实测**：新增 `renew_test.go` 三用例（续期顺延与链路 / 永久·已作废·不存在三类拒绝 / 分页 total）全绿 |
| 续期接口行为 | **11-23 实测**：`POST /api/entries/6/renew {days:365}` → 新记录 `parent_id=6`、到期日从原到期日顺延（1797996252 → 1829532252）、旧码状态 `revoked` 且原因「已续期」 |
| 台账分页 | **11-23 实测**：`GET /api/entries?limit=3&offset=0` 返回 `{entries,total:7,...}`，第二页续接且不重复 |
| 管理端静态资源内嵌 | **11-23 实测**：`go build ./cmd/licadmin` 后 `/`、`/assets/app.css`、`/assets/app.js` 均 200；删除 `index_html.go` 后无残留引用 |
| `bash scripts/package-licadmin.sh` | **11-23 实测**：编译（v3.1 起 `CGO_ENABLED=1`，SQLite 需要）+ 签名 + `codesign --verify --deep --strict` 通过 + `ditto` 打包 3.2 MB；`ditto -x -k` 解出的 app 名称为中文正常、签名仍有效 |
| `go test ./internal/license/... ./internal/licenser/...` | **11-23 实测**：license / licenser / licadmin 三个包全绿（licadmin 含续期链、分页、账号、锁定、会话、审计共 11 个用例） |
| 发码端导航层级（v3.8） | **11-23 实测**：`NAV_TOP` 1 项 + `NAV_GROUPS` 4 组 10 页；总览页面包屑只显示「总览」（分隔符隐藏）；分组标题无图标、11.5px、发丝线分区；折叠「技能管理」后分组高度 101px→29px 且 `localStorage.gy_admin_nav_groups={"skills":true}`；`⌘/Ctrl+B` 收起后侧栏 64px、分组间仍留分隔线；`node --check app.js`、`go vet`、`go test ./internal/license/licadmin/` 1.95s 全绿 |
| 发码端总览覆盖三条线（v3.15） | **11-24 实测**：`#/overview` 渲染 6 张 KPI（授权 3 + 技能 1 + 版本 1 + 作废 1）、3 张状态卡、6 条混排动态；演示库（3 张授权 + `office-docs` 1.2.0 已发布 + `0.9.1 darwin/arm64 stable` 已发布）下「最近动态」首条是「发布版本 0.9.1」；技能/版本接口单独 403 时（令牌无对应用途）页面其余部分照常渲染；`node --check app.js`、`go vet`、`go test ./internal/license/licadmin/ ./cmd/licadmin/` 全绿（2.26s / 0.38s） |
| 总览卡片等高与对齐（v3.16） | **11-24 实测**（CDP `getBoundingClientRect`，1440/1180/1040 三档）：六张 KPI 均 107px、三张状态卡均 164px、下半区两卡 425/425（≤1180 折叠成单列后各自独立）；`.kv--rows` 九条 `dt` 行高全 20px、`dd` 无 `scrollWidth > clientWidth`；修复前同一行 KPI 为 `[121,107,107]`——差 14px 正是被 stretch 扣掉的 `margin-top` |
| 原生窗口系统菜单与快捷键（v3.20） | **11-25 实测**：打包 app 启动日志「已安装系统菜单 28 项（⌘Q 退出 / ⌘W 关闭 / ⌘M 最小化 / 编辑快捷键），快捷键回查：⌘Q ⌘W ⌘M ⌘C ⌘V」；`go test -tags "licadmin_native licadmin_menu_selftest"` 输出「自检通过：⌘M 被主菜单认领，窗口已最小化」；`go test ./cmd/licadmin/ ./internal/license/licadmin/` 全绿（0.38s / 1.91s），`CGO_ENABLED=1 go vet -tags licadmin_native ./cmd/licadmin/` 通过 |
| 对话页助手下拉文案与空态（v3.59） | **12-14 实测**：`vue-tsc --noEmit` 0 错、`vite build` 15.05s、`oem-build-lite.sh` 打包通过；包内 `chat.expertPack` 键位已归正 |
| 岗位专家包管理界面（v3.60） | **12-14 实测**：`go test ./internal/application/service/ -run TestExpertPack` 4 例全绿；`vue-tsc --noEmit` 0 错；`vite build` 14.44s；`oem-build-lite.sh` 打包通过；新建/覆盖/停用/删除四条路径均由服务层测试覆盖 |
| 专家包对话模型回退（v3.61） | **12-14 实测**：`go test ./internal/types/ -run TestExpertPackUsesWorkspaceModelFallback` 5 例全绿；重新打包后选中「合同审阅」发消息不再报 model 未配置，按对话栏所选模型/工作区默认模型执行 |
| 默认助手不指定 / 专家标注（v3.62） | **12-14 实测**：`vue-tsc --noEmit` 0 错、`vite build` 15.14s、打包通过；默认项发消息体无 `agent_id`（后端 `AgentQA` 补主助手），选专家后请求带 `builtin-expert-*` 且答案上方出现执行者标签 |
| 会话间检索范围隔离（v3.63） | **12-14 实测**：`tsx --test` 16 例（含「旧版本落盘 KB 在加载时被丢弃」）全绿、`vue-tsc --noEmit` 0 错；新对话 `clearChatReferences` 后请求体无 `knowledge_base_ids`，A 对话绑定 KB 不影响 B |
| 默认助手检索范围（v3.64） | **12-14 实测**：`go test ./internal/application/service -run TestAssistantPageContextDoesNotSelectKnowledgeScope` 通过；新建对话（无 `knowledge_base_ids`）的日志为 `KBSelectionMode=selected` 且无 `Agent configured with 1 knowledge base(s)` 行（=0 个库），系统提示中 `<knowledge_bases />` 为空；`TestDefaultAssistantsDoNotBindAllKnowledgeBases` 钉住两个默认助手的模式 |
| 自动化列表展示绑定（v3.58） | **12-14 实测**：`vue-tsc --noEmit` 0 错、`vite build` 16.03s、`oem-build-lite.sh` 打包通过 |
| 自动化绑定智能体与知识库（v3.57） | **12-14 实测**：`go test ./internal/application/service -run TestAutomation` 全绿（3 个新增：保存去重、未知 agent 拒绝、运行期用到配置的 agent 与 KB 范围）；`go test ./internal/handler -run Automation` 通过；`vue-tsc --noEmit` 0 错、`vite build` 15.23s；服务器 `go build ./cmd/server` 通过 |
| 对话页助手选择（v3.56） | **12-14 实测**：`tsx --test src/views/chat/assistantPicker.test.ts` 4/4；`vue-tsc --noEmit` 0 错；`vite build` 16.13s、dist 内 `我的智能体`/`岗位专家包` 命中；打包后 `codesign --verify --deep --strict` 通过；下拉分三组，ID 失效/列表缺失回落默认助手 |
| 岗位专家包迁移（v3.71） | 从「系统设置 → 平台」整体迁到侧栏「助手 / 智能体」页的第二页签；设置里的入口与分组项已删除；对话页岗位专家下拉底部加「管理岗位专家」直达；该菜单对 Admin 恒显示，不再依赖 agent 功能位 | 设置里无 expert-packs；`/platform/agents?view=expert-packs` 直达专家包页签 |
| 项目下拉菜单（v3.70） | 菜单为自渲染 DOM：项目项带目录提示、当前项高亮，分隔线为独立元素不可选中/不可聚焦；「改为临时对话」固定在分隔线下方 | 手测：键盘 Tab 不落在分隔线上 |
| 对话页项目选择条（v3.67） | 下拉能选已有项目、底部切「临时对话」；「新建项目」弹目录选择，建完自动聚焦输入框；项目名过长省略显示且悬浮可看全 | 手测 |
| 无项目直接对话（v3.66） | 侧栏点「对话问答」→ 不选任何项目直接发问：会话创建成功（无 `project_id`），左侧「最近对话」出现该会话，会话页顶栏显示「临时对话」；选项目再发问仍挂到项目节点下 | 单测 + 手测 |
| 专家包检索范围与专家标签（v3.65） | 选 `builtin-expert-policy` 新发一问：日志 `KBSelectionMode=selected: using 0 configured knowledge bases`，回答不提库名；回答上方出现「政策研究员 · 以该专家身份作答」 | 代码 + 日志 |
| 客户端系统菜单与快捷键（v3.21） | **11-25 实测**：打包后菜单栏为「Apple / 国研智研体 / Edit / View / Window」四段，AX 读取 `Window` 段为 `Minimize(M) / Zoom / Close Window(W)`；AppleScript `key code 46 using command down` → 窗口 `AXMinimized=true`；`key code 12`（⌘Q）与 `key code 13`（⌘W）均让进程退出、`:8740/health` 立刻返回 000；点击菜单项 `Close Window` 同路径退出。踩坑：用 `keystroke "w"`（按字符走输入法层）测不出来，会误判快捷键失效 |
| 发码端账号链路 | **11-23 实测**：首启 `/api/auth/status` → `setup_required:true`；弱密码 400；setup 后下发 Cookie、`/api/stats` 200；匿名 401；连错 5 次 423 + `Retry-After: 60`；改密后旧会话立刻 401；令牌可发码但 `/api/audit` 401 |
| 打包产物冒烟 | **11-23 实测**：`HOME=/tmp/la-home` 下 `-app-mode` 启动，数据目录自动生成 `licadmin.db`/`private.key`/`public.key`/`自动化令牌.txt`/`licadmin.log`，status 提示初始化，setup 后带 Cookie 访问正常 |
| PDF 预览走 pdf.js（v3.4） | **11-23 实测**：临时 harness 以 `source-blob` 挂载 `document-preview.vue`，1200×900 下读 DOM 得 `{"label":"1 / 1","canvasW":2256,"canvasH":3192,"error":null,"iframes":0}`——页码条出现、canvas 已绘制、页面里不再有 `.pdf-iframe`；`vue-tsc` exit 0、`npm run build` 16.75s；包内 `Resources/web/assets/` 含 `PdfSourceViewer-*.js` 与 `pdf-*.js` 分块 |
| PDF 预览（打包冒烟） | **11-23 实测**：`dist_install/国研智研体.app` 重签后 `codesign --verify --deep --strict` 通过、`/health` 200、`<title>国研智研体</title>` |
| Office 三格式预览（v3.4） | **11-23 实测**：python-docx/openpyxl/python-pptx 生成样例后逐个挂载 —— docx `sections:1`（标题/项目符号/表格均正常）、xlsx `sheets:2` 且无「SheetJS Table Export」残留、pptx `pptxReady:true` 且 4 个 canvas/svg 节点含两页标题 |
| 项目文件预览抽屉（v3.5） | **11-23 实测**：mock `project-files` 列表 + 真实下载，1280×860 下点「报告/季度交付说明.pdf」的预览键 → 抽屉标题正确、`.preview-pdf canvas` 计数 1、页码 `1 / 1`；切 docx 得 `sections:1`、无错误态；`data.bin`（未知扩展）与目录不出现预览按钮 |
| 预览失败态（v3.5） | **11-23 实测**：把下载接口打成 500 后抽屉显示「预览加载失败 / 重试」，重试按钮可再次请求，不留白屏 |
| `go test ./internal/localsandbox/skilltree/`（v3.2） | **11-23 实测**：安装/同名清旧版本/缺 `SKILL.md` 拒绝/非法名拒绝/`BundledNames` 过滤 5 个用例全绿 |
| `go test ./internal/license/licadmin/`（技能，v3.2） | **11-23 实测**：校验 6 类用例 + 导入发布导出 + 校验失败不可发布 + 同名单版本 + manifest 一致性，与原有 11 个账号用例一起全绿 |
| `go test ./cmd/desktop/ -run 'TestInstallSkillsInto'`、`TestBundledSkillsDir` | **11-23 实测**：首次装 1 个、重复调用装 0 个（已装跳过）、源目录缺失装 0 个 |
| 技能上传→发布→导出（端到端） | **11-23 实测**：`POST /api/skills/upload`（multipart）→ `checked_ok:true`、`findings:[]`；`POST /api/skills/1/publish` → `status:published`；`GET /api/skills/bundle` → 1000 字节 zip（`office-docs/` + `.manifest.json`，含 sha256） |
| 技能注入（Linux/Windows stage） | **11-23 实测**：`SKILLS_BUNDLE=/tmp/skills-bundle.zip STAGE_ONLY=1 bash scripts/package-linux.sh` → `AppDir/usr/share/国研智研体/skills/office-docs/{SKILL.md,manifest.json,scripts/}`；`pwsh -File scripts/package-windows.ps1 -StageOnly` → `windows_staging/skills/office-docs/…` |
| 技能标题优先级 | **11-23 修复并实测**：frontmatter 只有 `name` 时标题不再抢过 `manifest.json` 的 `title`（上传后 title 为「文档生成」而非 `office-docs`） |
| 交付包内含技能并首启安装（v3.2） | **11-23 实测**：`SKILLS_BUNDLE=/tmp/skills-bundle.zip bash scripts/oem-build-lite.sh` 产出的 `.app/Contents/Resources/skills/office-docs/{SKILL.md,manifest.json,scripts/}`；`HOME=/tmp/sk-home2 WK_PORTABLE_DIR=/tmp/sk-port2` 启动后日志 `[skills] 已安装 1 个内置技能到 /tmp/sk-home2/.weknora/skills`，`~/.weknora/skills/office-docs` 就位 |
| 交付 zip 可解压且签名有效（v3.2） | **11-23 实测**：`ditto -x -k 国研智研体-0.9.0-macOS-arm64.zip` 解出中文名 `.app`，`Contents/Resources/skills` 存在，`codesign --verify --deep --strict` 通过（89,499,042 B） |
| v2.5 入口页 9 个窗口尺寸无滚动条 | **11-20 实测**：1440×900 / 1280×800 / 1024×700 / 900×700 / 860×620 / 760×620 / 760×560 / 700×560 / 640×600 全部 `scrollHeight == clientHeight`，授权按钮均在视口内 |
| v2.5 授权后自动进入 | **11-20 实测**（headless Chrome 注入 `window.go` 桥）：`/login` → `localStorage.weknora_token` 写入 → 落地 `/platform/creatChat`，全程无表单 |
| v2.5 打包产物含新入口页 | zip 85 MB（89,423,902 B）；`Resources/web/assets/Login-*.js` 内可 grep 到「绑定并进入」「正在进入系统」 |
| v2.6 认证面关闭 | 9 条路径全部 404 + `AUTH_ENDPOINT_DISABLED`；`/auth/config`、`/api/v1/license`、`/health` 仍 200；`/auth/auto-setup` 无令牌仍 403 |
| v2.6 单元测试 | `go test ./internal/middleware/... ./internal/router/... ./internal/license/... ./internal/licenser/...` 全通过；新增 9 个 404 子用例 + `/auth/config` 放行断言 |
| v2.6 前端复检 | `vue-tsc --noEmit -p tsconfig.app.json` exit 0；删除 `App.vue` OIDC 回调后无残留引用 |
| v2.6.1 交付包可双击启动 | **11-20 实测**：`codesign --verify --deep --strict` 无输出（此前报 `invalid Info.plist (plist or signature have been modified)`）；`open dist_install/国研智研体.app` 起进程、`/health` 200、`<title>国研智研体</title>` |
| v2.6.1 zip 可正常解压 | `ditto -c -k --sequesterRsrc --keepParent` 生成；`ditto -x -k` 解出 `国研智研体.app` 且签名校验通过，归档内不再含 `Applications` 软链 |
| v2.6.1 浏览器轮询已收口 | 新增能力位 `integrations.browserskill`（`supported:false`），`Input-field.vue` 只在支持时才 `watchStatus()`；日志中 `/api/v1/me/browser` 404 从「每 30 秒一条」降为启动后 0 条 |
| 评测接口六条路由：questions GET/PUT、runs GET/POST、run 详情、CSV 导出全部注册且 RBAC 正确（PUT/POST 需 Contributor，GET 需 Viewer） | **12-11 实测**（`go vet ./internal/handler ./internal/router` 无输出） |
| `go test ./internal/handler -run 'TestEval\|TestFirstRun'` 8 用例全过：重复题 400、rank=2 命中且 MRR=0.25、空白无关的文本包含匹配、无题 400、CSV 表头、未知事件丢弃、300 秒中位数、step_drops 归因 | **12-11 实测**（1.334s） |
| `go test ./internal/application/service -run TestDirSync` 6 用例全过（新增导入 / 改内容重导 / 改名不重复 / 删除可撤销 / 不可读跳过 / 重复内容复用既有条目） | **12-11 实测**（1.125s） |
| 目录同步六条路由：GET/POST sync-dirs、DELETE、POST scan、GET files 全部注册且 RBAC 正确（写需 Contributor，读需 Viewer） | **12-11 实测**（`go build -tags sqlite_fts5 ./cmd/server` 通过） |
| 前端 `vue-tsc --noEmit` 与 `npx vite build` | **12-11 实测**：tsc exit 0；`vite build` 18.77s，chunk `KBDirSync` 进入 dist |
| 前端 `vue-tsc --noEmit` 0 错、`vite build` 17.9s、`node --test src/i18n/localeKeyAudit.test.ts` 16 项通过（六语言 key 齐平） | **12-11 实测** |
| `go build -tags "sqlite_fts5" ./cmd/server` 通过（仅 ld 警告 `ignoring duplicate libraries: '-lc++'`） | **12-11 实测** |
| 包内可检索到评测与埋点路由（`strings Resources/web/assets/*.js | grep -c 'knowledge-bases/.*/eval'` ≥1、`grep -c 'first-run/events'` ≥1） | **12-11 实测** |
| v2.7 无账号概念 | **11-20 实测**（mock + headless Chrome，1440×900）：侧栏底部只剩一行「已授权 剩余 320 天」，`document.querySelector('.user-avatar, .menu_bottom img')` 为 null；菜单无「退出登录」；设置页导航只剩 模型管理 / 网络搜索 / 向量数据库引擎 / 解析引擎 / 存储引擎 / 授权 / 版本信息 / 系统设置 |
| v2.7 前端校验 | `vue-tsc --noEmit -p tsconfig.app.json` exit 0；`npm run build` ✓ 16.06s；全仓库 grep `UserMenu\|UserProfile\|userprofile\|TenantSelector\|GlobalInvitationBell` 只剩注释 |
| v2.7 后端测试 | `go test ./internal/handler/... ./internal/application/service/ ./internal/application/service/chat_pipeline/ ./internal/middleware/... ./internal/router/... ./internal/license/... ./internal/licenser/... ./cmd/desktop/` 全绿；`DeploymentCapabilityKeys` 与前端 key 列表对齐（新增 `integrations.browserskill`） |
| v2.7 打包 | zip 85 MB；`codesign --verify --deep --strict` 通过；`open dist_install/国研智研体.app` 起进程、`/health` 200；包内 `web/assets/platform-*.js` 含「剩余 N 天」文案 |
| v2.8 设置页收敛 | **11-20 实测**（mock + headless Chrome）：导航只剩 模型管理 / 网络搜索 / 向量数据库引擎 / 解析引擎 / 存储引擎 / **授权信息** / 版本信息；`?section=system-global` 被查询兜底重定向，面板不会出现 |
| v2.8 打包 | zip 85 MB（89,485,680 B）；`codesign` 通过；`open` 启动 `/health` 200；包内 `platform-*.js` 含「授权信息」文案 |
| v2.9 关于页 | **11-21 实测**（mock + headless Chrome）：1440×1000 与 1160×820 两档均为卡片式布局，状态卡/详情卡同行、本机标识/软件版本同行、续期卡整行；无空字段（序列号等为空时整行不渲染）；`?section=about` 直达，旧 `?section=license` 经查询兜底回退 |
| v2.9 校验与打包 | `vue-tsc --noEmit -p tsconfig.app.json` exit 0；`npm run build` ✓ 16.28s；`LicenseSettings.vue` 与 `SystemInfo.vue` 已删除且无残留引用 |
| v2.9 折叠侧栏底栏 | 折叠态放不下「已授权 · 剩余 N 天」时自动退化为居中状态点（`.license-bar--icon`），`title` 给出「授权状态与续期 · 已授权 · 剩余 320 天」，点开仍进「设置 → 关于」；状态点与上方图标同处 x=46 |
| v2.9 折叠侧栏对齐 | 折叠后侧栏原为 48px，顶栏从 x=48 起、标题 left=68 落在红黄绿按钮（20~76）下，且竖排图标中心 x=30 与按钮中心 x≈46 错位。桌面端折叠宽度改 **92px**（对称留白，内容中心 46）、图标放大到 20px、命中区 36px 后：竖排图标中心 x=**46**（与红黄绿同一条竖线）、底栏状态点同在 46、栏右缘到 92（比按钮带多 20px 余量），聊天页顶栏 left=92、标题 left=112、工具箱页 header left=120，展开态不受影响 |
| v2.9 本机标识行 | 入口页 `.gate-host` 与「关于」页 `.about-host` 两处共用一套行结构；`getBoundingClientRect` 实测 1122×1146：标签 x=322、地址 x=460、复制右边缘 x=800；760×620：127 / 241 / 633，四处列全部对齐，页面无滚动 |
| v2.9 版本注入 | 打包后 `strings` 校验二进制含 `0.9.0`、`2026-11-21T01:xx:xxZ`、`cbdceba-dirty`；`GET /api/v1/system/info` 的 `version/commit_id/build_time` 不再是 `unknown`；`codesign --verify --deep --strict` 通过、`open` 启动后 `/health` 200 |
| v3.0 发码端重构 | **11-23 实测**：`go test ./internal/license/... ./internal/licenser/...` 全绿（含 `TestRenewChainsAndRevokesOld`、`TestListPagePagination`）；`POST /api/entries/6/renew {days:365}` 返回 `parent_id:6` 且到期日 `1797996252 → 1829532252`、旧码 `revoked`+原因「已续期」；`GET /api/entries?limit=3&offset=0` 返回 `total` 且分页续接；`.app` 内 `/`、`/assets/app.css`、`/assets/app.js` 均 200 |
| v3.1 账号体系 | 端到端：`/api/auth/status` → `setup_required:true`；匿名 `/api/stats` 401；弱密码 400；第 5 次错密码 423 + `Retry-After: 60`；改密后旧会话立即 401；自动化令牌 `/api/audit` 401。`go test ./internal/license/licadmin/` 11 用例全绿 |
| v3.2 技能分发 | `go test ./internal/localsandbox/skilltree/ ./internal/container/ ./cmd/desktop/` 全绿；上传 `office-docs` zip → `checked_ok:true`、`findings:[]` → 发布 → `GET /api/skills/bundle` 内含 `SKILL.md`/`manifest.json`/`scripts/make_docx.py`/`.manifest.json`；首启日志 `[skills] 已安装 1 个内置技能到 ~/.weknora/skills` |
| v3.3 版本发布 | **11-23 实测**（`/tmp/licadmin-rel` + 假包 171 B）：上传 → 草稿 → 发布；`latest?current=0.8.0` → `update_available:true`、`latest.url:/api/updates/download/1`；`current=0.9.0` / `0.10.0` → `false`；未发布时带 `reason`；`windows/amd64` → reason；下载 200 且 `X-Content-Sha256` 与 `shasum -a 256` 一致、`X-Release-Version: 0.9.0`；`go test ./cmd/desktop/ -run 'TestFetchUpdateLatest\|TestUpdateLatestURL\|TestCompareVersion'` 全绿 |
| v3.3 更新通道注入 | `UPDATE_BASE_URL=http://127.0.0.1:8098` 打包后二进制内可 `grep` 到该地址，脚本打印 `→ 更新通道：http://127.0.0.1:8098（/api/updates/latest）`；不带该变量时打印 `→ 自动更新：未配置` |
| v3.3 客户端闭环 | 交付包（不带 base URL）启动日志 `Auto update skipped: WK_UPDATE_BASE_URL / -ldflags main.updateBaseURL 与 main.updateRepo 都没设置`；`WK_UPDATE_BASE_URL=http://127.0.0.1:8098` 覆盖后同一包实测：`发现新版本 0.9.1（当前 0.9.0，stable，sha256=a9c053981f9b），下载地址 http://127.0.0.1:8098/api/updates/download/2` → `Starting download … /T/国研智研体-0.9.1-darwin.zip` → `Download completed successfully` |
| 系统页与令牌（v3.6） | **11-23 实测**（`/tmp/licadmin-p4 -data /tmp/p4-data -log …`）：`/api/system/status` 列出 `licadmin.db 56.0 KB`、`ledger.json`、`private.key 88 B`、`public.key 44 B`；备份 zip 4 个条目（`licadmin.db/private.key/public.key/README.txt`，`X-Backup-Entries: 4`）；上传恢复 → `pending_restore:true`（4 条目）→ 重启日志「已应用待生效的恢复包，原数据已备份到 /tmp/p4-data/backup-before-restore-20261123-153926」，重启后 `pending_restore:false` 且 `ledger.json/db` 均为新内容；日志接口 `lines=6` 可读。令牌 e2e：建 `scopes:["skills"]` 令牌读 `/api/skills` 200、读 `/api/entries` 403（`令牌「CI 技能同步」没有「licenses」用途…`）、`/api/audit` 401；`/api/tokens` 只认会话（令牌 401） |
| 打包 app 装配（v3.6） | **11-23 实测**：打包后的 `国研智研体授权管理.app` 内二进制以 `-app-mode -port 8097` 启动，用其 `自动化令牌.txt` 里的令牌访问 `/api/skills`、`/api/releases` 均 **200**（修复前因 `-app-mode` 自带一套漏配装配，这两页是 404）；`/api/system/status`、`/api/tokens` 对令牌 401（会话专属）；`codesign --verify --deep --strict` 通过 |
| 签发接口兼容性（v3.6） | **11-23 实测**：`macs` 传数组 `["da:04:60:20:27:2e"]` → `serial: SN-20261123-272E`；传多行字符串同样通过；早前只收字符串时数组写法返回「请求体不是合法 JSON」（误导性报错，已修） |
| 大文件 Range 预览（v3.11） | **11-23 实测**（mock 支持 Range 的 88MB PDF，含 `Content-Range`）：点预览只发 3 个请求 —— `bytes=0-0`（1B 探测，读到总长 92,275,426）、`bytes=0-65535`、`bytes=92209152-92275425`；服务端日志 `FULL` 计数 **0**；DOM 得 `canvas:1`、文本层含页面文字、抽屉头部「按需加载」；同目录 3KB 小 PDF 仍走整份 Blob（无 chip）；89MB 的 `.docx` 点预览只弹「文件太大（超过 80MB），已跳过预览」，不打开抽屉 |
| 旧版 Office 转换（v3.10） | **11-23 实测**：`go test -tags anydoc -run TestConvert ./internal/handler/` 4 例通过——`sample.doc` → 200 / `format:"doc"` / `engine:"anydoc"`，`sample.ppt` → `format:"ppt"`，`.docx` → 415 `conversion_type_unsupported`，缺文件 → 400；前端走 mock 全链路（GET download → POST convert → 渲染）：提示条文案正确、转换出的列表 2 项、无错误态 |
| 系统应用打开（v3.10） | **11-23 实测**：浏览器形态抽屉头部仅「下载」1 个按钮；注入 `window.go.main.App.{OpenInSystemApp,RevealInFinder}` 后变 3 个，title 依次「用系统应用打开」「在文件管理器中显示」「下载」 |
| Windows 交叉编译实测（v3.19） | **11-24 实测（Linux arm64 容器，挂载同一份代码）**：`debian:bookworm-slim` + `gcc-mingw-w64-x86-64`(12-win32) + Go 1.26.0 + wails v2.12.0，`wails build -platform windows/amd64 -tags "desktop production sqlite_fts5"`：首次编译期被 OOM `Killed`（容器 7.8G），加 `--memory=7g GOFLAGS=-p=2 GOMAXPROCS=2` 后编译通过；链接阶段报 `undefined reference to pthread_mutex_init/lock/unlock/destroy`，换 posix 线程变体（`gcc-mingw-w64-x86-64-posix`）后 pthread 消失，改报 UCRT/libstdc++ ABI 未定义（`__stdio_common_vsnprintf_s`、`__imp___timezone`、`__imp___tzname`、`std::basic_streambuf<...>::seekpos(std::fpos<_Mbstatet>, ...)`）；结论：Debian 的 MinGW 只有 MSVCRT 变体，交叉编译到 Windows 对本项目的 duckdb 预编译库不可行；zig 只带 libc++ 同样不可行 |
| Windows 宿主识别（v3.19） | `scripts/oem-build-lite.sh`：`uname -s` 为 `MINGW*/MSYS*/CYGWIN*` 时用 `gcc`/`g++`（UCRT64）并提示不要用 MSVCRT；其它宿主仍走 `x86_64-w64-mingw32-*` 交叉前缀。`bash -n` 通过；CI 已改为 `msys2/setup-msys2`（msystem: UCRT64）+ `_UCRT` 宏检查，`actionlint v1.7.12` 无告警 |
| Windows 构建脚本守卫（v3.17） | **11-24 实测**：`TARGET=windows/amd64 bash scripts/oem-build-lite.sh` 在无 MinGW 的 PATH 下立即打印「✗ 交叉编译 Windows 需要 MinGW-w64：brew install mingw-w64」并退出；传入 `MINGW_CC` 后继续走到 `wails build -platform windows/amd64` |
| Windows 资源注入（v3.17） | **11-24 实测**：`pwsh -File scripts/package-windows.ps1 -AppName 国研智研体 -Version 0.9.0 -StageOnly` 退出码 0，staging 目录含 `.env`(4140B) / `public.key`(44B) / `config` / `migrations` / `web` / `licenses` / `VERSION` / `THIRD_PARTY_NOTICES.md`；`icon.ico` 缺失时按设计降级为 NSIS 默认图标并告警 |
| Windows CI 出包（v3.22） | **11-25 实测**：run 45560297786（commit 715dbef）成功，artifact `desktop-windows-amd64` 188.2 MB，内含 `国研智研体.exe` 230 MB（PE32+ x86-64）、`国研智研体-0.9.0-windows-amd64-Setup.exe` 52 MB（NSIS）、`国研智研体-amd64-installer.exe` 69 MB；二进制内可检出 `AUTH_ENDPOINT_DISABLED`、`DuckDB is not compiled into this build`、品牌名 |
| Windows 运行时静态化（v3.23） | **11-25 实测**：run 45576174561（commit 29155dd）产出的 `国研智研体.exe`（231 MB）导入表仅剩 `KERNEL32.dll`、`ntdll.dll`、`bcryptprimitives.dll` 与 `api-ms-win-crt-*`（UCRT 系统库），**不再出现 `libstdc++-6.dll` / `libgcc_s_seh-1.dll` / `libwinpthread-1.dll`**；打包日志「✓ Windows 打包完成：…-Setup.exe（52.5 MB）」且文件名保持中文（此前因缺 BOM 变成 `å›½ç ”…`） |
| Windows 启动修复（v3.24） | **11-26 实测**：CI run 45590780986（commit d07232b）产出 `国研智研体.exe`（231 MB，`machine=0x8664`，导入表无任何 MinGW DLL）；二进制内含 `boot.log`、`storage db_path=`、`wails.Run failed`、`国研智研体启动失败` 等新诊断字符串；macOS 本机以 `WK_PORTABLE_DIR` 跑同源代码，`logs/boot.log` 记录到 `config root` 与 `storage db_path=/tmp/…/data/weknora.db`，说明路径改写链路生效 |
| Windows 链接库（v3.22） | Windows 版走 `-tags noduckdb` 后，只保留 `-lsynchronization -lntdll -lmingwex -lws2_32 -lrstrtmgr -lole32 -luserenv -lbcrypt -lshlwapi -lwinpthread` 这组导入库（按 `gcc -print-file-name=libX.a` 存在性注入 `CGO_LDFLAGS`），emutls 符号随之消失 |
| v3.3 交付包 | zip 89,521,786 B（含 `Resources/skills/office-docs`）；两个 `.app` 的 `codesign --verify --deep --strict` 均通过；包内 `CFBundleIdentifier=com.srit.knowledge-workbench`、`CFBundleShortVersionString=0.9.0`；首次启动 `[skills] 已安装 1 个内置技能到 ~/.weknora/skills`、`/health` 200、`/api/v1/license` `enabled:true` |
| 授权信任链整改回归（v3.18） | **11-24 实测**：`go test ./internal/license/... ./internal/licenser/` 全绿，新增 `TestKeyID`、`TestNextRecordDropsPeak`、`TestStoreApplyAfterKeyRotation`（换钥后 `Current()` 为 invalid、新短期码导入成功且 `outcome.Reason=untrusted_record`、`HorizonFrom` 等于旧峰值）、`TestStoreApplyStillBlocksRollback`（旧码可验签时仍 `ErrRollback`）、`TestStoreApplyIssuerReset`（`rst` 码通过、`outcome.Reason=issuer_reset`） |
| 公钥资产化与打包 fail-closed（v3.18） | **11-24 实测**：`bash scripts/oem-build-lite.sh` 打印 `✓ 已嵌入授权公钥（KID c876a5dc4c5808c9，来源 config/license/public.key）`；把 `config/license/public.key` 临时挪走后打包退出码 1（不再只是警告）；注入旧钥（KID `2e81738f2bcd0381`）而发码端为新钥时 `license_key_inject` 拒绝并打印两侧 KID |
| 三方 KID 体检（v3.18） | **11-24 实测**：`bash scripts/check-license-keys.sh "cmd/desktop/build/bin/国研智研体.app"` 输出版本库 / 发码端 / 安装包三行全为 `c876a5dc4c5808c9` |
| 发码端缺私钥守卫（v3.18） | **11-24 实测**：`licadmin -data /tmp/empty-dir` 退出码 2 并打印「不会自动生成密钥…首次部署请显式执行 -init-key」；加 `-init-key` 才生成并打印公钥 base64 与 KID；私钥已存在时 `-init-key` 被忽略且提示「绝不覆盖现有密钥」 |
| 前端 KID 提示（v3.18） | **11-24 实测**：`vue-tsc --noEmit` exit 0；`vite build` 15.60s；`frontend/dist/assets/Login-*.css` 与包内 `Resources/web/assets/Login-*.js` 均含 `gate-keyhint` |
| 客户端/发码端重打包（v3.18） | **11-24 实测**：`oem-build-lite.sh` exit 0，`国研智研体.app` + `国研智研体-0.9.0-macOS-arm64.zip` 85M，`codesign --verify --deep --strict` 通过；`NATIVE=1 bash scripts/package-licadmin.sh` 出 4.7M zip，二进制含 `-init-key` |
| **注意：wails.json 无前端构建命令** | `oem-build-lite.sh` 日志为 `No Build command. Skipping.`，改前端后必须手工 `./node_modules/.bin/vite build` 再打包，否则包内仍是旧 `frontend/dist`（11-24 踩过一次） |
| 裸 `go build ./cmd/desktop` 不可用 | `-tags "desktop production sqlite_fts5 anydoc"` 直接编会 `ld: unknown file type in .../000000.o`；桌面目标只能用 `oem-build-lite.sh` / `wails build`（缺 `-Wl,-no_warn_duplicate_libraries` 等 Wails 注入参数） |
| Windows 启动器（v3.25） | 2026-11-26T08:29:43Z 实测：run 45779762459（commit 213529b）产出 `国研智研体-启动器.exe` 2040320 B，PE 头 `machine=0x8664`/`subsystem=2`（amd64 GUI）；本机交叉编译同源验证：`go test ./cmd/wklaunch/` 16 用例全过、`gofmt -l` 干净、`GOOS=windows go vet` 通过、解析导入目录仅 `kernel32.dll`；darwin 冒烟（`WK_PORTABLE_DIR`）写出 4 行 `launcher.log` 并打印完整失败文案；CI 守卫双向实测（有文件 exit 0 / 缺文件 exit 1 + 中文 `::error::`） |
| 网络访问白名单（v3.27） | **12-02 实测**：`go test ./internal/handler/ -run 'Discover' -count=1` 全绿，其中 `TestDiscoverModelsHonoursWhitelist` 用真实 `api.HTTPClient` 跑通「未放行 → 400 且文案含 SSRF」→ `utils.SetSSRFWhitelistFromRaw("127.0.0.1")` → 「放行后同一请求成功解析出模型」，即界面「放行并重试」走的正是这条路径；`vue-tsc --noEmit` exit 0、`vite build` 16.43s；打包后 `dist_install/国研智研体.app` 的 `Resources/web` 与 `frontend/dist` 逐文件 `diff -rq` 无差异，chunk 内含 `whitelistPrompt` / `networkAccess` 键；app 启动 4s 就绪、`codesign --verify --deep --strict` 通过；设置页新增分区「网络访问」（数据与扩展组，Admin+），保存后 `SetSSRFWhitelistFromRaw` 立即生效、无需重启 |
| 压缩降频 / 摘要瘦身 / 工具结果截断（v3.31） | **12-02 实测**：`go test ./internal/agent/ -run 'TestCoolingDown' -count=1` 通过（3 轮内跳过、第 4 轮放行、溢出不受限）；`go test ./internal/agent/compaction/ -run 'TestSummaryBudget' -count=1` 通过（大窗口下摘要预算 = 1024、小窗口落在 512～1024）；`go test ./internal/agent/tools/ -run 'TestReadDocumentPageStaysWithinPageBudget\|TestReadDocumentRepeatPageIsSuppressed' -count=1` 通过（单页 ≤ 6000+1000 字符且带 `next_offset`；同会话重复页返回 `already_read`，另一会话不受影响）；`go test ./internal/agent/... ./internal/handler/ ./internal/application/service/ -count=1` 全绿；`go build -tags "sqlite_fts5" ./cmd/server` 通过 |
| 压缩降频 / 摘要瘦身 / 工具结果截断 + 轮次预算与作答净化（v3.31–v3.32） | **12-02 实测**：`go test ./internal/agent/... ./internal/handler/ -count=1` 全绿（agent 10.2s、tools 7.0s、handler 2.7s）；`TestContextCompactionThresholdReservesRoomForTheReply` 断言阈值 = 窗口 − 16384；`TestStreamThinkingToEventBus_SetsCompletionTokenBudget` 断言轮次预算 4096（含 sandbox 与显式 64000 两种入参）；`TestContextCompactionDoesNotRunEveryRound` 断言超阈值先裁剪且 `llm.calls == 0`；`TestAnswerLeakProbeDropsAToolCallAtTheHead` 用现场 `936062c9` 那段 `<tool_call>` 原文验证整段丢弃；`bash scripts/oem-build-lite.sh` exit 0，`dist_install/` 已替换并 `codesign --verify --deep --strict` 通过 |
| 上下文窗口自适应（v3.29） | **12-02 实测**：`go test ./internal/agent/compaction/ -run ParseContextWindow -count=1` 通过（现场 400 原文 → 32768；`of 131072` → 131072；`(262144)` → 262144；无数字、非溢出文案 → 0）；`go test ./internal/agent/ -run 'CompletionTokenBudgetRespectsContextWindow\|AdoptLearnedContextWindow\|ClampCompletionBudgetToContext' -count=1` 通过（32k → 16384、200k → 24576、4k → 2048、`ModelMaxOutputTokens=4096` 优先；采纳 32768 后 200000 的声明被拒；0 忽略）；`go test ./internal/agent/... -count=1` 全绿；同轮修掉 v3.28 引入的接口方法导致 `internal/agent/tools` 假实现编译失败（`stubKnowledgeBaseService` 补 `InvalidateIndexForEmbeddingChange`） |
| 嵌入模型切换与重建（v3.28） | **12-02 实测**：`go test ./internal/application/service/ -run 'EmbeddingSwitch|EmbeddingModelChange|ParseStatusUnparsed' -count=1` 六项全绿（缺 `allow_embedding_model_change` → 400「… resend with allow_embedding_model_change=true」且模型不动；空库无标志可切；带标志时 chunk 删除名单 = 全部文档、每行 `parse_status=unparsed` / `embedding_model_id=新` / `processed_at=null`；删索引失败 → 模型回滚旧值且报错原样透出；`unparsed` 文档同样计入拦截；`unparsed` 不算 in-flight）；`go test ./internal/handler/ -count=1` 8.786s ok；`go build -tags "sqlite_fts5" ./cmd/server` 通过；`vue-tsc --noEmit` exit 0、`vite build` 16.07s；打包 `dist_install/国研智研体.app` 的 `Resources/web` 与 `frontend/dist` `diff -rq` 无差异、chunk 内含 `embeddingSwitchConfirmTitle` / `unparsedBannerTitle`，`codesign --verify --deep --strict` 通过。注：同一轮 `go test ./internal/application/service/ -count=1` 里 `TestDataTableSummaryHandleProcessesLiveKnowledgeAfterResourcePreparation` 失败，在干净 `git worktree`（HEAD，不含本轮改动）上复现，属既有问题、与本轮无关 |
| 模型名称自动发现（v3.26） | **12-02 实测**：`go test ./internal/handler/ -run 'Discover\|NormalizeDiscover\|ParseDiscovered\|ErrorSnippet' -count=1` 全绿（14 例：列表解析、`/models`→`/v1/models` 回退、401 不重试、编辑态复用已存凭据、SSRF 拒绝映射 400、错误分档 400/503/500）；`go build -tags "sqlite_fts5" ./cmd/server` 通过；`vue-tsc --noEmit` exit 0、`vite build` 15.36s；打包后 `dist_install/国研智研体.app` 内二进制含 `WeKnora-ModelDiscovery/1.0` 与 `this endpoint has no /models route:`，前端 chunk 含 `fetchModelsHint`/`fetchModelsNeedKey` 等键；app 启动 7s 就绪、`codesign --verify --deep --strict` 通过 |
| TTS 流式朗读（v3.36/v3.37） | **12-08 实测**：v3.36 框架 `go build -tags "sqlite_fts5" ./internal/models/tts/ ./internal/models/providers/openaitts/ ./internal/handler/session/` 通过；v3.37 集成 `go build -tags "sqlite_fts5" ./internal/handler/session/` 通过（`resolveTTSModel` + `openaitts.NewClient` + `client.Synthesize`）；`vue-tsc --noEmit` exit 0、`vite build` ✓ 16.49s；`bash scripts/oem-build-lite.sh` exit 0，产物 `国研智研体-0.9.0-macOS-arm64.zip` 89,565,346 B；`dist_install/` 已替换、`codesign --verify --deep --strict` 通过；包内 `Resources/web` 与 `frontend/dist` 逐文件 `diff -rq` 无差异，chunk 含 `useStreamingTTS`/`tts.play`/`tts.pause` 键；后端 `POST /api/v1/sessions/synthesize-stream` 路由已注册，`resolveTTSModel` 从 `ctx.Value(types.TenantInfoContextKey)` 取 tenant 并自动找第一个 `ModelTypeTTS` 模型 |
| 授权配额执行（v3.42） | **12-11 实测**：`go test ./internal/license/ -count=1`（`TestMaxKnowledgeBasesFromLimits`、`TestWithLimitsRoundTrip` 等 4 例）通过；`go test ./internal/application/service/ -run KnowledgeBaseLimit -count=1` 通过（上限 1 时第 2 个库返回 `400/2500`、`details.{limit,current}` 正确，`0` 不限）；`go test ./internal/licenser/ -run 'ReadOnly\|MaxKnowledgeBases' -count=1` 通过（只读期拒 OCR 两路径、建库三路径、artifacts、skills；放行 `GET /knowledge-bases`、`POST /knowledge-bases/x/hybrid-search`、`GET /knowledge/x`、`POST /knowledge-chat`——方法级区分生效）；`go build -tags "sqlite_fts5" ./cmd/server` 27s 通过 |
| 授权配额交付包（v3.42） | **12-11 实测**：`vite build` 20.03s；`oem-build-lite.sh` exit 0，`国研智研体-0.9.0-macOS-arm64.zip` 89,582,085 B；二进制 `LC_ALL=C grep` 命中 `当前授权最多允许创建`（2500 文案）与 `enforceKnowledgeBaseQuota`；`Resources/web/assets/KnowledgeBaseList-*.js` 含 `readonlyCreateBlocked`（只读期前端直接提示）；`NATIVE=1 package-licadmin.sh` exit 0（4,939,060 B zip，二进制含 `max_kb`）；两个 `.app` 的 `codesign --verify --deep --strict` 均通过；`dist_install/` 已替换（旧构建移至 `_旧构建备份-20261211-*`） |

| v3.47 集中配置包 | **12-11 实测**：`go test ./internal/application/service/ -run TestSettingsBundle` 9 例全绿（加密回环/错口令/空字段不覆盖/补 Key 不清 URL/dry-run）；`vue-tsc` 0 错误、`vite build` 17.66s、`go build ./cmd/server` 通过；设置页「配置包」仅 Admin+ 可见；导出默认无密钥，勾选含密钥时口令 <8 位被前端拦下 |
|| v3.48 岗位专家包 | **12-11 实测**：`TestBuiltinAgentsYAMLIsValid` 通过（3 个包均有 i18n 名称/说明/`system_prompt`，且为 smart-reasoning）；`TestListExpertPacks` 通过（只列 `builtin-expert-*`、`system_prompt` 不下发、无租户上下文仍 200）；`GET /api/v1/expert-packs` 路由注册在 `RegisterExpertPackRoutes`，不受 `FeatCutAgents` 影响；`vue-tsc` 0 错、`vite build` 18.40s |
### 9.7 预览回归矩阵（格式 × 入口）

预览只有一个渲染器（`components/document-preview.vue`），差异全在「字节从哪来」：四个入口分别走
`sourceBlob`（项目文件面板/直接 Blob）、`downloadArtifact`（产物抽屉/面板）、`previewKnowledgeFile`（知识库文件）、
`previewTemporaryAttachment`（会话附件）。下表是 12 种格式 × 4 个入口的实测结果（v3.11，浏览器内核 + mock 字节源），
右列是打包产物里的分块校验。

| 格式 | 项目文件（blob） | 产物（artifact） | 知识库文件 | 会话附件 | 渲染方式 | `.app` 包内 |
|---|---|---|---|---|---|---|
| `.pdf` | ✓ | ✓ | ✓ | ✓ | pdf.js canvas（WKWebView 也走这条，v3.4 起不再用 iframe） | `pdf-*.js` / `PdfSourceViewer-*.js` / `PDFDataRangeTransport` 命中 |
| `.docx` | ✓ | ✓ | ✓ | ✓ | `docx-preview`，项目符号走符号体修正（v3.5） | `docx-preview-wrapper` 命中 1 个分块 |
| `.xlsx` | ✓ | ✓ | ✓ | ✓ | `xlsx` + `sheetTableHtml()`（不再冒出「SheetJS Table Export」） | `SheetJS` 命中 1 个分块 |
| `.pptx` | ✓ | ✓ | ✓ | ✓ | `@vue-office/pptx`（逐页 canvas/svg） | `vue-office` 命中 2 个分块 |
| `.csv` | ✓ | ✓ | ✓ | ✓ | 同 Excel（SheetJS 直接读文本） | 同上 |
| `.md` | ✓ | ✓ | ✓ | ✓ | `marked` → `.markdown-body` | `hljs` / markdown 分块命中 |
| `.txt` | ✓ | ✓ | ✓ | ✓ | 代码高亮（`hljs`）纯文本 | `hljs` 命中 5 个分块 |
| `.html` | ✓ 源码视图 | ✓ **渲染**（iframe sandbox） | ✓ 源码视图 | ✓ 源码视图 | **只有产物入口允许执行脚本**：`allowsHtmlScriptPreview() = getPreviewSourceKey().startsWith('artifact:')`，其余入口落 `htmlViewMode='source'` 只显示源码，避免用户上传的 HTML 在应用内执行 | 无额外分块（iframe + 高亮） |
| `.png` / 图片 | ✓ | ✓ | ✓ | ✓ | `<img>` + 缩放/拖拽 | 原生 |
| `.doc` / `.ppt`（旧二进制） | ✓ | ✓ | ✓ | ✓ | 服务端 `POST /api/v1/documents/convert`（anydoc）转 Markdown，顶部提示「已转换为纯文本预览…」 | `已转换为纯文本预览` / `preview-legacy` 命中 1 个分块 |
| `.bin` 等未知 | ✓ 不支持 | ✓ 不支持 | ✓ 不支持 | ✓ 不支持 | `.preview-unsupported` 明说「不支持预览」并保留下载 | 原生 |
| >80MB 的 `.pdf` | ✓ 按需加载 | —（产物走整份下载） | — | — | 见 §6.5「大文件按需加载」 | `按需加载` 文案命中 1 个分块 |
| `go test ./internal/localsandbox/winhost/`（任意平台） | **12-11 实测**：6 组用例（白名单/操作符/写动词/路径逃逸/空命令/argv）0.4s 全通过 |
| `package-windows.ps1` 语法 | **12-11 实测**：`pwsh -NoProfile` Parser 解析 0 错误（本机无 makensis，未跑完整打包） |
| Windows 真机回归表 | `docs/windows-regression-checklist.md` 7 组 43 条、硬门槛 15 条 |
| 签名链路 | `-SignCertPath/-SignCertThumbprint/-SignCertSubject` 三入口 + `Get-AuthenticodeSignature` 回读 + `SHA256SUMS.txt`（需证书环境实测） |

读法：

- **四个入口的渲染结果一致**，没有出现「某入口能看、某入口白屏」的差异；唯一有意的差异是 `.html` 的脚本执行策略（只有产物入口渲染）。
- `.app` 一列是**分块校验**（`Resources/web/assets/*.js` 里能否找到对应渲染库的标识串）＋ 与浏览器同一份前端产物。WKWebView 特有的差异只有内联 PDF 一处，已在 v3.4 用 pdf.js 消掉；其余渲染器都是纯 DOM/SVG/Canvas，不依赖浏览器插件。
- 复现方式：`public/fixtures/` 放 12 个样例、`/__matrix.html?entry=<blob|artifact|knowledge|attachment>&f=<文件名>` 挂载同一个 `DocumentPreview`、mock 提供 `knowledge/:id/preview`、`sessions/:s/:m/artifacts/:i/download`、`sessions/:s/attachments/:a/preview`、`documents/convert` 四个字节源，用 CDP 逐格读 DOM 判定渲染类型（这套 harness 只用于验证，未进仓库）。

---

## 10. OEM 换标指引

### 10.1 品牌替换点（**必须同时改**）

| 位置 | 当前值 | 说明 |
|---|---|---|
| `frontend/src/config/oem.ts` → `BRAND.*` | 国研智研体 | 运行时品牌源（标题、登录页、版权、副标题） |
| `cmd/desktop/wails.json` → `name/outputfilename/companyName/productName` | 国研智研体 | 决定 .app 名与 Bundle 显示名 |
| `scripts/package-macos.sh` → `APP_NAME` | 国研智研体 | 打包默认名 |
| `frontend/src/i18n/locales/*.ts`（6 个） | 已替换 | 只改引号内的值，**不要动键名** |
| `frontend/index.html` → `<title>` / description / keywords | 国研智研体 | 首屏闪烁时可见；`lang` 已改 `zh-CN`，favicon 指向 `/favicon.ico` |
| `scripts/oem-build-lite.sh:35` → `APP_NAME` | 国研智研体 | 默认值已统一，可用环境变量覆盖 |
| `scripts/package-linux.sh` / `package-windows.ps1` | 国研智研体 | 默认值已统一 |
| `cmd/desktop/main.go` → 菜单 About / 提示文案 | 国研智研体 | 已移除「Open GitHub」上游外链 |
| `cmd/desktop/update.go` → `updateRepo` | 空（不启用） | 不再写死上游仓库；`-ldflags` / `WK_UPDATE_REPO` 指定自有源 |
| `frontend/public/oem/` | `logo.svg` / `logo.png` / `logo-icon.png`（**没有 favicon.ico**） | 实际被引用的是 `logo-icon.png`（`BRAND.logo`/`logoCollapsed`）与 `logo.png`（登录页）；`logo.svg` 未被引用，见 §11 P1 |
| `cmd/desktop/main.go` → `appName` / `desktopDefaultAdminEmail` | 国研智研体 / admin@weknora.local | 数据目录名也由 appName 决定 |
| `cmd/desktop/license.go` 日志与提示 | 中文 | 可选 |

> ⚠️ **血的教训**：批量 `sed -i 's/WeKnora/新品牌/g'` 会改坏键名（如 `searchWeKnoraDocs`），
> 导致 esbuild 报 `Expected "}" but found "..."`、页面白屏。只替换引号内的字符串值。

```bash
# 只替换 i18n 里的品牌文案值（示例）
python3 - <<'PY'
import re, pathlib
old = '国研智研体'; new = '你的品牌名'
for p in pathlib.Path('frontend/src/i18n/locales').glob('*.ts'):
    s = p.read_text(encoding='utf-8')
    s = re.sub(r"(:\s*'[^']*?)" + re.escape(old), lambda m: m.group(1) + new, s)
    p.write_text(s, encoding='utf-8')
PY
```

### 10.2 版本号

三处必须一致：仓库根 `VERSION`、`cmd/desktop/wails.json:productVersion`、
`frontend/package.json:version`。构建脚本会从 `VERSION` 写入 `VERSION.embedded` 并用
`-ldflags -X main.version` 覆盖。`productVersion` 已同步为 **0.9.0**，无需再手工改。

### 10.3 Logo 规格

当前代码**实际引用**的只有两个文件：

| 文件 | 实际用途 | 规格要求 |
|---|---|---|
| `logo-icon.png` | `BRAND.logo` / `BRAND.logoCollapsed`：侧栏顶部（纯图形，不带文字） | 正方形，≥ 128px（2x） |
| `logo.png` | `BRAND.logoPng`：登录页（当前素材 462×508 竖版） | 宽度 ≥ 256px（2x） |

以下两处目前是**未生效的配置**，换标时不要被误导：

- `frontend/public/oem/logo.svg` 存在，但没有任何代码引用；
- `BRAND.favicon` 字段已改为 `/favicon.ico`（指向真实存在的 `frontend/public/favicon.ico`），
  但**没有任何代码读取这个字段**；标签页图标实际由 `index.html` 的 `<link rel="shortcut icon">` 决定。

如果要把 favicon 纳入品牌配置，正确做法是：把图标放到 `frontend/public/oem/favicon.ico`，
并把 `index.html` 的 `<link rel="shortcut icon">` 指向 `/oem/favicon.ico`（而不是只改 `BRAND.favicon`）。

`BRAND.logoAspectRatio` 当前 `'228 / 202'`，换图后按实际比例调整，否则侧栏会留白或裁切。

### 10.4 主题与密度

- 主题：改 `frontend/src/styles/*.less` 中的 `--td-brand-color-*` 变量；
- 侧栏密度：`SIDEBAR_DENSITY`（compact/regular/relaxed）+ `pickSidebarDensity()`，
  三档控制图标 16/18/20、行高 32/34/38、Logo 高 30/34/38。

### 10.5 恢复被裁剪的能力

1. 后端：把 `internal/router/router.go` 对应 `FeatCutXxx` 改为 `false`，重新编译；
2. 前端：菜单项加回 `OEM_MENU_WHITELIST`，并在 `OEM_MENU_TITLES` 给标题；
3. 能力清单自动跟随（`deployment_capabilities.go` 已与开关做与运算）；
4. 若该能力受授权功能位控制，同步 `OEM_MENU_FEATURE` 与 `LICENSE_FEATURES`。

---

## 11. 已知问题与待办

> v2.2 已修掉原有唯一 P0：`go-m1cpu` 从「本机路径 replace」改为**仓库内置补丁**
> （`third_party/go-m1cpu`，相对路径替换，随源码包交付），客户源码包可直接编译；
> 同时 Windows/Linux 打包脚本补齐授权公钥注入（§8.2）。

### P0（阻断交付）

**当前无 P0。** 三项历史 P0 的处置留档：

| 原 P0 | 处置 | 说明 |
|---|---|---|
| Docker/Web 形态无法新建会话 | 移除 Docker 形态 | 项目层强依赖原生目录选择框，网页端本就做不了（§6.3） |
| 自动更新指向腾讯上游 | 改为可配置、默认关闭 | `-ldflags main.updateRepo` / `WK_UPDATE_REPO`（§7.6） |
| 授权公钥损坏静默放行 | 改为 fail-closed | 进入失败态授权服务，只放行入口页/授权接口（§5.8） |
| `go.mod` 带本机 `go-m1cpu` replace | 内置补丁版 | 上游 v0.1.6 在 init 里走 IOKit，受限环境会 SIGSEGV；补丁版纯 Go，只影响主频/缓存展示（§12.17） |

### P1（发布前应修）

| # | 问题 | 位置 |
|---|---|---|
| 2 | 死配置：`FEATURES`、`OEM_SETTINGS_ALLOWED_TABS` 无任何引用；`public/oem/logo.svg` 未被引用；`BRAND.favicon` 字段无代码读取 | `frontend/src/config/oem.ts`、`frontend/public/oem/` |
| 3 | 过时注释：`oem.ts:180` 仍写「模型管理」；`SandboxSidePanel.vue:126` 仍写「artifacts + terminal」；`oem.ts` 注释仍提 `TenantSelector` 样式变量 | 前端 |
| 6 | 仓库根存在 345MB 二进制：`desktop` **未**被 `.gitignore` 忽略；`server` 已被 `/server` 忽略 | 清理并补忽略规则 |
| 7 | ~~`licadmin-data/private.key` 位于仓库目录内~~ **v3.18 已处置**：目录整体移到仓库外的备份目录，`.gitignore` 增 `licadmin-data/` | 发码端私钥只在数据目录与离线备份里 |
| 8 | `internal/hostdir` 无单元测试 | 补 `MatchApproved` 等值/子目录/相对路径用例 |
| 9 | `OemRecallPicker.vue` 已并入输入框浮层，但文件仍保留且无引用 | 删除或标注 deprecated |
| 10 | 授权管理端 app 的版本默认值仍写死 `1.0.0`（与客户端 0.9.0 不同步，属独立产品，需在发版说明中写清） | `scripts/package-licadmin.sh` |
| 11 | ~~Windows 产物尚未产出~~ → **已产出（v3.22）**：CI（windows-latest + MSYS2 UCRT64）run 45560297786 出齐 exe + 自研安装包 + wails 安装包，见 §8.2「CI 实测」。剩余风险：**尚未在真机 Windows 上安装运行验证**（只做了 PE 头与字符串校验） | — |

### P2（可接受，需在交付说明中讲清）

| # | 事项 | 说明 |
|---|---|---|
| 11 | 浏览器直接打开前端无法进入系统 | 设计如此：会话靠 Go 壳的一次性令牌换取，浏览器里没有 `window.go`；页面会提示「请通过桌面版应用启动」 |
| 12 | `cmd/server`（本地开发）不启用授权，且账号密码登录接口已关闭 | 设计如此：授权只约束桌面客户端；v2.6 把 `/auth/login`、注册、OIDC、改密整组关掉后，本地要账号密码验证需临时把 `PasswordAuthDisabled` 改 `false` 重编（§3.6） |
| 13 | 本机命令执行仅 macOS 有完整后端 | Linux 返回 `ErrUnsupportedPlatform`；**Windows 也是降级态**（`winhost` 显式返回不支持，v3.17）：没有命令执行面板、脚本产物不会进产物面板；知识问答/项目/项目文件/预览不受影响（§8.2） |
| 15 | 桌面默认 `SSRF_WHITELIST_EXTRA` 只放行回环 | 客户用 `127.0.0.1` 的 Ollama 正常；跨机 Ollama 需自行加白名单 |
| 16 | 授权与机器网卡绑定（任一绑定 MAC 仍在本机即通过） | 新增 USB 网卡不影响；整机更换或绑定的网卡全部不在时判「机器不一致」，需重新发码；发码端保留 MAC 列表供人工核对 |
| 17 | 授权管理端是「本地服务 + 浏览器页面」，双击后由系统默认浏览器打开 `127.0.0.1:8091`，没有独立客户端窗口 | **v3.13 已实现**：`NATIVE=1 bash scripts/package-licadmin.sh` 产出窗口版，独立窗口（系统 WKWebView）加载同一地址、关窗即退；因自定义 scheme 上 Cookie 不生效，没用 Wails 而用 `webview_go` 直连 http 源（详见 §5.12）。默认构建仍是浏览器形态 |

- **绿色版单文件没有启动器（v3.25）**：242 MB 的 `国研智研体.exe` 直接双击时，若被安全软件拦在进程创建阶段，仍然「无反应、无日志」。启动器只随 `-Setup.exe` 安装包落地（快捷方式指向它）。给受管控机器交付时**不要发绿色版**，或明确告知客户这一差异。

### 已修复（v2.1–v3.20，留档备查）

| 问题 | 修复方式 |
|---|---|
| Docker 形态无法新建会话（原 P0） | Docker 交付形态整体移除；桌面端是唯一交付物，项目层与原生目录授权天然匹配 |
| 自动更新指向 `Tencent/WeKnora` releases（原 P0） | 先改为 `updateRepo` 可配置并默认关闭（v2.1）；**v3.3 新增自有更新通道**：发码端托管安装包，客户端 `updateBaseURL`（`UPDATE_BASE_URL` / `WK_UPDATE_BASE_URL`）走 `/api/updates/latest`，GitHub 仅在未配置时兜底 |
| 公钥损坏导致授权 fail-open（原 P1 #12） | 新增 `licenser.NewFailed(reason)`；硬错误进入失败态闸门，业务接口全拒，只放行入口页/授权接口 |
| 已登录用户看不到授权状态、无法自助续期（原 P1 #4） | v2.4 新增「系统设置 → 授权」分区：状态/序列号/使用人/单位/有效期/已开通功能/机器指纹与网卡 + 续期导入 |
| `index.html` 与脚本默认名仍是「知识工作台」 | 已统一为「国研智研体」；`package-linux.sh` / `package-windows.ps1` / `oem-build-lite.sh` 默认值同步 |
| **换钥事故：历史授权码全部「无效或已被篡改」（v3.18）** | 公钥升级为版本库资产（`config/license/public.key`）+ 打包 fail-closed + KID 交叉校验；发码端缺私钥不再静默生成（需 `-init-key`）；详见 §5.13 |
| **回滚水位把新签的短期码拦死，且无出口（v3.18）** | 水位只在现存码仍能验签时生效；新增 `rst` 复位码；拒绝文案带两侧日期；审计记 `license_horizon_reset`；详见 §5.4 |
| **入口页同时显示「授权码无效」与「到期早于已用过的授权」两条互斥提示（v3.18）** | 前者是验签失败、后者是水位拦截，根因（换钥）已消除；同时入口页新增 KID 比对提示，两条同时出现时直接指出「这张码是旧钥签的」 |
| `wails.json:productVersion=1.0.0` 与 `VERSION=0.9.0` 不一致 | 已改为 0.9.0 |
| `About` 菜单「Open GitHub」跳上游仓库 | 已移除该按钮，只保留版本信息 |
| `.env` 模板带上游 Lite 文案、`WEKNORA_SANDBOX_MODE` 是死开关（原 P1 #6） | `.env.lite.example` 已改为国研智研体文案；死开关替换为「审批模式」说明（v2.2） |
| 批量发码的功能位不认 `+`（v3.12） | 页面示例写 `kb+chat`，解析器只按 `, ; \|` 与空格切分，照示例填必报「未知功能 "kb+chat"」；`parseFeatures` 补上 `+`，并加 `TestIssueBatchAcceptsPlusSeparatedFeatures` 回归 |
| 视图里的输入框只占 169px 宽（v3.12） | 表单兜底样式只对齐了高度/边框/圆角，没给宽度，浏览器默认 `input` 约 169px、`textarea` 一列 20 字符，604px 的字段里只显示一小条；现按 `.field` 自适应铺满，两列字段靠 `.field.grow` 平分 |
| 原生窗口里 ⌘Q / ⌘W / ⌘M / ⌘C / ⌘V 全部无效（v3.20） | 根因是快捷键由 `NSApp.mainMenu` 的 keyEquivalent 派发，`webview_go` 不建菜单；新增 `native_menu_darwin.go` 装应用/编辑/窗口三段菜单，⌘Q 走关窗以保留正常收尾，并在启动日志里回查五个快捷键；详见 §5.12「系统菜单与快捷键」 |
| 客户源码包依赖本机路径、Windows/Linux 不注入公钥（原 P0） | `third_party/go-m1cpu` 内置 + 两平台脚本补齐公钥注入（v2.2，见 §8.2） |
| Windows 产物无法交叉编译（原 P1 #11） | 改为 CI 原生构建（MSYS2 UCRT64）；Windows 版 `-tags noduckdb` 绕开 duckdb 预编译库的 emutls 依赖，v3.22 已出三件套（§8.2） |
| 入口仍是账号密码登录 + 注册/找回密码（v2.5 需求） | 入口页重写为授权闸门：授权码是唯一凭证，绑定后由桌面桥静默建会话直接进系统；`/register` 路由、`registrationPolicy.ts`、登录表单一并删除；`UserProfile` 的改密入口同步移除 |
| 侧栏底部仍有账号体系（头像/用户名/工作空间/退出登录） | v2.7 整块移除：删 `UserMenu.vue`、`GlobalInvitationBell.vue`(+test)、`TenantSelector.vue`；底部只留 `SidebarLicenseBar.vue` 一行授权状态；`OEM_MENU_BOTTOM` 置空 |
| 客户现场无法升级（无 GitHub、无发布托管） | v3.3：发码端「版本发布」托管安装包与元数据，`/api/updates/latest` + `/api/updates/download/{id}` 公开只读；同平台·架构·通道只保留一个已发布版本，撤回后客户端显示「暂无可用版本」 |
| 技能/版本都没有管理面（G7） | v3.2 技能库（上传→校验→发布→导出包，客户端启动安装）；v3.3 版本发布（上传→发布→客户端检查更新）。发码端四阶段至此全部落地 |
| 设置页仍有「个人资料」分区与改密接口 | v2.7 删 `views/settings/UserProfile.vue`、`Settings.vue` 的 `userprofile` 分区与导航项、`settingsAccess` 映射；后端删 `POST /auth/change-password` 路由、`AuthHandler.ChangePassword`、`userService.ChangePassword` 及相关测试 |
| `api/auth` 里留着无调用方的登录/注册/OIDC/改密函数 | v2.7 一并删除（`LoginRequest/RegisterRequest/OIDC*` 等类型同步清理），`vue-tsc` 通过 |
| 设置页系统级入口过多（授权 / 版本信息 / 系统设置） | v2.8 隐藏「系统设置」并改名「授权信息」；v2.9 进一步把授权与版本合并成「关于」，`OEM_SETTINGS_SECTIONS` 收敛到 6 项 |
| 版本信息页信息冗余（Go 版本、docreader、启动时间、uptime、各引擎探测器等） | v2.9 只保留应用版本、构建时间、构建标识、数据库版本；`SystemInfo.vue` 删除 |
| 「关于」页版本显示 `unknown` | v2.9 打包脚本补 `internal/handler.Version/CommitID/BuildTime/GoVersion` 四个 `-X`；`CommitID` 检测改用 `${repo_root}`（原来 `pushd` 之后相对路径失效，静默变成 unknown） |
| 输入框按退格会删掉已选的知识库（v2.9.1） | `Input-field.vue` 的 `onKeydown` 里原有一条隐藏捷径：`query === ''` 且光标在 0 且有选中项时，Backspace 直接 `removeSelectedItem(最后一项)`。chip 渲染在 textarea **之外**（`.selected-tags-inline`），按退格删它没有任何焦点提示，而且 `settingsStore.removeKnowledgeBase` 立刻写 localStorage —— 删完连刷新都救不回来。该分支已删除，chip 只保留 × 按钮（补 `role="button" tabindex="0"` + 回车/空格 + `:focus-visible` 焦点环），键盘仍可删但必须显式聚焦到 × |
| 审批卡「允许一次 / 拒绝」点了报 `404 page not found`（v2.9.2） | 根因是 `/api/v1/agent/tool-approvals/:pending_id`、`/agent/prompts/:id`、`/agent/grants` 原先注册在 `RegisterMCPServiceRoutes` 里，`FeatCutMCP=true` 时整组不注册 → 本机沙箱的「删除前确认」永远答不了。现拆出 `RegisterAgentApprovalRoutes` 并在 `router.go` 无条件调用（MCP OAuth 解析仍按 `oauthHandler!=nil` 条件注册），补 `internal/router/agent_approval_routes_test.go` 两条回归 |
| 分支出来的会话不带项目归属，掉进历史区「未归属项目」列表（v2.9.3） | `SessionForkService` 复制 `HostWorkspaceDir` 却漏了 `ProjectID`（host 模式与共享机模式两处 `&types.Session{...}` 都没有该字段），而项目树只看 `project_id`；前端分叉后的乐观插行也没带 `project_id`。现在两处 fork 都继承 `source.ProjectID`，`chat/index.vue` 的乐观行带当前会话的 `project_id`，并补了 `TestForkWithoutProjectStaysUnassigned`（老数据无项目时不会凭空造项目） |
| 产物/附件里的 PDF 点开是白屏，Markdown 却正常（v3.4） | 预览组件对 `pdf` 走的是 `<iframe src="blob:...">`，交给 WebView 内置 PDF 插件渲染；macOS 的 WKWebView（桌面壳）不画子框架里的 PDF，所以只有 md（纯 DOM）能看。现在 `document-preview.vue` 的 pdf 分支无条件走 `PdfSourceViewer`（pdf.js canvas 逐页渲染，与引用来源共用），pdf.js 报错会落到统一的「加载失败 + 重试」而不是留一块空白；顺带删掉 `.pdf-iframe` 的死样式 |
| shell/脚本写出的文件从不进入「产物」面板，只有文件工具写的 md 能进（v2.9.5） | 比 v2.9.4 更根本：`shell_exec` 上报写入的分支要求 `inspected == false`，而 host 适配器实现了 `ListSessionFiles`，`inspected` 恒为 true，于是「命令产出的文件」这条路径**从未执行**——模型用脚本渲染的 PDF 从头到尾没被记录过。现在改为命令结束后按 mtime 扫项目根（`adapter.FilesWrittenSince`：跳过 `*venv`/`site-packages`/`node_modules`/`.git` 等依赖与缓存目录、单次上限 2000、时间倒序），逐条 `noteTurnWrite`；无扫描能力的执行器退回「列举 + 时间过滤」。补 `host_shell_writes_test.go` 3 例与 `files_written_since_test.go` 3 例 |
| 生成的文件（如 PDF）没进「产物」面板，却能在项目目录里找到（v2.9.4） | 产物收集只靠 `ListSessionFiles` 递归列举项目根，硬上限 `maxListSessionFiles = 500`；项目文件数超过 500 时本轮写入的 PDF 排在后面 → 匹配不到 → 只留一条 `written paths not found … listed=500` 日志。现在 `resolveWrittenEntries` 先用 `StatSessionFile` 逐个解析记录过的绝对路径（`PinnedSessionSandbox` 补了 stat 转发），列举动作为无元数据时的兜底；新增 5 个单测覆盖「超出列举上限」「无 stat 接口」「stat 失败」「越界路径」「目录」 |

| 交付包双击打不开（签名被资源注入破坏） | v2.6.1 在 `package-macos.sh` 注入资源后固定 `codesign --force --deep --sign -`，并把 `codesign --verify --deep --strict` 纳入 §9.6 验收 |
| 发码端 `.app` 双击没反应、浏览器连不上 8091（v3.9） | Finder 只执行 `Contents/MacOS/licadmin`、**不传参数**，而 `-app-mode` 默认 `false`，于是走进命令行分支：`MkdirAll("licadmin-data")` 相对 Finder 给的 `/` 失败 → `exit 1`，输出进了 `/dev/null`。现改为 `flag.Bool("app-mode", runningFromAppBundle(), …)`，由 `isAppBundlePath(exe)` 判断路径是否含 `.app/Contents/MacOS/`（纯函数 + 6 条回归用例）；`runAppMode` 首个动作写 `/tmp/licadmin-boot.log`（数据目录建不起来时唯一留痕处），`appModeFail` 把日志路径附进弹框 |
| zip 解压后 app 名乱码、包内混入 `/Applications` 软链 | v2.6.1 改用 `ditto -c -k --sequesterRsrc --keepParent` 生成 zip |
| 包标识符含中文（`com.wails.国研智研体`） | v2.6.1 在 `cmd/desktop/build/darwin/Info.plist` 固定 `com.srit.knowledge-workbench`，顺带把麦克风用途描述改成中文品牌 |
| Excel 预览每个工作簿上方多一行「SheetJS Table Export」（v3.4 加固） | `XLSX.utils.sheet_to_html` 返回的是整份 HTML 文档（`<title>SheetJS Table Export</title>`），当片段注入后标签被 sanitize 掉、标题文字却留下。现在 `sheetTableHtml()` 用 `DOMParser` 只取 `<table>`，工作表名走 `escapeHtml` |
| 预览区出现蓝色焦点环，像边框坏了（v3.4 加固） | `.docx-container` / `.excel-container` 被程序化聚焦（为了支持键盘滚动）触发 UA 的 `:focus` 蓝环。`.preview-container()` 加 `&:focus { outline: none }`——这两个是滚动面不是控件 |
| Word 的项目符号渲染成方块（v3.4 加固） | docx-preview 用 Symbol 字体的私有区字符 U+F0B7 画项目符号，macOS/无 Office 字体的环境缺字形。`.docx-container` 内覆盖为 `content: '•'`、`font-family: inherit` |
| 双击版授权管理 app 里「技能管理」「版本发布」两页全 404（v3.6） | `-app-mode` 自己写了一套装配（只建授权库），发布版走的却是共享 `buildServer`——命令行能用的页面打包后就 404。现在 `cmd/licadmin/serverbuild.go` 的 `buildServer` 是唯一装配点，命令行与双击版都走它（`store`/`skill`/`release`/`token` 一次性建齐），并加 `-app-mode` 冒烟验证 |
| 换 `-data` 目录后报「找不到私钥」（v3.6） | 原来 `-key` 默认值写死 `licadmin-data/private.key`，只改 `-data` 时私钥仍指向当前工作目录。现在 `-key` 缺省为 `<data>/private.key`，不存在时自动生成密钥对并提示离线备份 |
| 脚本用数组传 `macs` 签发，返回「请求体不是合法 JSON」（v3.6） | DTO 里 `MACs` 是 `string`，数组会直接触发 JSON 解码错误，且报错指向 JSON 格式而非字段类型。现在 `macList` 自定义 `UnmarshalJSON` 同时收字符串与数组，统一拼成分隔符串 |
| 令牌用途不足时只回 401，分不清「没登录」还是「用途不够」（v3.6） | `requireScope` 对「令牌存在但缺用途」返回 403 且带令牌名与缺的用途，401 只留给完全没有凭证；界面提示「去系统 → 访问令牌重新签发」 |
| 项目文件面板只能看文件名，点不开内容（v3.5） | 面板原来没有预览入口。现在可识别的文件行悬停出「预览」，点开右侧抽屉复用 `DocumentPreview`（PDF→pdf.js、Word/Excel/PPT→各自解析器），头部带下载；数据走已有的 `project-files/download`（带 token 取 Blob），>80MB 不做内存预览，失败显示「预览加载失败 + 重试」 |
| `.doc` / `.ppt` 旧版 Office 只能下载、不能预览（v3.10） | 这几种是 OLE2 二进制（OLE 复合文档），`docx-preview` / `@vue-office/pptx` 只解析 OOXML，所以 `KIND_BY_EXT` 故意没注册它们。现在服务端提供 `POST /api/v1/documents/convert`：白名单 `doc/dot/ppt/pot/xls`、64MB 上限、`anydoc` 转 Markdown，前端拿到 markdown 后复用 Markdown 渲染通道，并在顶部提示「版式与格式可能被简化」；anydoc 不可用时返回 501，前端落到统一失败态而不是白屏 |
---

## 12. 故障排查

### 12.1 编译：`cannot find package "github.com/Tencent/WeKnora/..."`

全局 `GO111MODULE=off`。`export GO111MODULE=on`。

### 12.2 编译：`replacement directory ... does not exist`

`go.mod` 里的 replace 指向了源码包外/本机不存在的目录。当前仓库两条 replace 都是**包内相对路径**
（`./third_party/anydoc-go`、`./third_party/go-m1cpu`），正常源码包不会触发；报错说明 replace 指向了
`../tools/...` 之类的包外目录，改回包内路径或把该目录随包交付。
> v2.2 起 `go-m1cpu` 已随仓库内置（`third_party/go-m1cpu`），本机路径 replace 已删除；若仍看到该报错，说明拿的是旧源码包。
### 12.3 启动 panic：`agent operations point at unregistered routes`

裁了路由但没豁免自检。检查 `internal/router/operations.go` 的
`oemCutOperationDomains` / `oemCutOperationIDs` 是否覆盖被裁域；
放开某项能力后，记得把对应域**移出**豁免（`web_search_provider` 就是这样处理的）。

### 12.4 启动 SIGSEGV：`signal arrived during cgo execution` 于 `go-m1cpu.init.0()`

`go-m1cpu@v0.1.6` 在 `init()` 里调 IOKit/CoreFoundation 探测主频，受限环境直接崩。
用 `tools/go-m1cpu-patched`（sysctl + `runtime.NumCPU`）替换，**仅本机**。

> v2.2 处置：上游 v0.1.6 的 `init` 走 IOKit 探测主频，在文件沙箱/无窗口 CI 里必然 SIGSEGV。
> 仓库改为内置纯 Go 补丁版（`third_party/go-m1cpu`，删除 cgo init、主频/缓存返回 0），
> 通过 `replace github.com/shoenig/go-m1cpu => ./third_party/go-m1cpu` 生效，随源码包交付。

### 12.5 前端 502 / `/api` 请求失败

`VITE_DEV_PROXY_TARGET` 没设，默认指向 `http://localhost:8080`。
启动时加 `VITE_DEV_PROXY_TARGET=http://127.0.0.1:<后端端口>`。

### 12.6 菜单缺项 / 路由已砍但菜单还在

能力清单与路由不同步。检查 `internal/router/deployment_capabilities.go` 是否每项都 `&& !FeatCutXxx`：

```bash
curl -s http://127.0.0.1:8080/api/v1/system/capabilities \
  -H "Authorization: Bearer $TOKEN" | python3 -m json.tool
```

### 12.7 入口页/设置页显示「本机尚未获得有效授权」但刚导入过

按顺序排查：

1. `Resources/public.key` 是否存在、是否与发码端 `public.key` 一致 —— **先跑 `bash scripts/check-license-keys.sh`**，
   它会直接给出三个位置的 KID 并指出哪一处分叉；
2. 日志里是否有 `[license] no public key available`（说明闸门没启用，或公钥丢失）；
3. `license.json` 是否损坏（损坏会被当作无授权，但文件保留）；
4. 提示是否为「不是发给本机的」——MAC 列表与当前机器不符；
5. 系统时间是否被调早（时钟回拨判定）。

### 12.7.1 提示「授权码无效或已被篡改」，同时下面还有「到期时间早于已用过的授权」

这两条是**两种不同的失败**被先后命中，不要当成一个错：

1. **上一条是验签失败**（`ErrBadSignature`）：这张码不是本机内置公钥对应的私钥签的。
   典型原因是**客户端换过公钥**（打包时注入了别的 `public.key`），而不是码本身坏了。
   入口页现在会显示两行指纹：「本机信任的签发密钥 A」与「现有授权码记录的签发密钥 B」，
   `A ≠ B` 就是确证 —— 向运维索取用当前密钥重签的码，或把客户端换回对应公钥那一版。
2. **下一条是回滚水位拦截**（`RollbackError`）：本机历史上用过的码到期更晚。
   v3.18 起，只有当现存记录里那张码**在当前公钥下仍能验签**时水位才算数；换钥后旧水位自动作废。
   若确认需要越过水位（例如客户手里那张长码已经作废），让发码方用 `-rst` 签一张复位码。

排查命令：

```bash
# 客户端认哪把钥、码里写的是哪把钥
curl -s http://127.0.0.1:<port>/api/v1/license | jq '{key_id, code_key_id, state, reason}'

# 码本身是否由 dev/public.key 签出（与客户端无关的独立判断）
go run ./cmd/lic verify -pub config/license/public.key -code 'WNL1....'

# 客户端审计里那次拒绝的完整原因
tail -5 ~/Library/Application\ Support/国研智研体/license/license-audit.jsonl
```

### 12.8 授权过期后「文档生成」不可用

这是设计行为（readonly 只关 office）。续期导入后立即恢复，无需重启。

### 12.9 新建对话报 400「项目必须关联本地目录」/「请先选择项目」

- 桌面端：先在顶部选择项目目录，再发送；
- `cmd/server`（网页开发形态）：目录白名单只能由 Wails 壳写入，普通 server 下 `approvedDirs == nil`，
  项目创建必 403、会话创建必 400。这是**有意设计**，不是交付缺陷——对外只交付 `.app`。

### 12.10 项目创建 403「目录未获得访问授权」

目录没有经过原生选择框。必须走「选择项目目录」，手输路径无效；
子目录也不行（`MatchApproved` 严格等值）。

### 12.11 命令执行被拒 / 弹审批

`ask` 模式下删除、越权、写会话范围外都会弹审批。
切 `auto` 仍受 Seatbelt 策略约束；Linux 机器没有后端实现。

### 12.12 桌面版打开是空白页 / `{"error":"Unauthorized: missing authentication"}`

前端资源没注入（`Resources/web` 缺 `index.html`），或静态路由没注册。
重新打包，确认 `package-macos.sh` 打印了「已注入前端静态资源」。

### 12.13 桌面端数据「丢了」

先看是哪种模式启动：

- 双击 `.app`：`~/Library/Application Support/国研智研体/data/`
- `.command` 便携启动：`<安装目录>/数据/data/`

两种模式数据**不互通**。客户换启动方式后看到空库，通常是这个原因。

### 12.14 接口全部 401，无法判断路由是否存在

未带 token 时 `/api/v1/*` 先被认证中间件拦截。先登录拿 token 再验证（见 §9.2）。

### 12.15 双击 `.app` 没反应，或提示「应用已损坏，无法打开」

用 `codesign --verify --deep --strict 国研智研体.app` 检查：若报
`invalid Info.plist (plist or signature have been modified)`，说明打包后注入资源把签名弄坏了。
`package-macos.sh` 现在会固定执行 `codesign --force --deep --sign -`（v2.6.1 起），重新打包即可：

```bash
cd weknora_src && bash scripts/package-macos.sh 国研智研体 0.9.0
codesign --verify --deep --strict dist_install/国研智研体.app   # 无输出 = 正常
```

临时应急：`xattr -dr com.apple.quarantine 国研智研体.app` 只解决隔离属性，**修不了坏签名**，
不要把它当成修复手段。

### 12.16 解压 zip 后得到乱码目录名（`???.app`），点了打不开

旧包用 `zip -qry` 生成，中文名没带 UTF-8 标记。现在的包用 `ditto` 生成，请用访达双击或
`ditto -x -k 包名.zip .` 解压；不要用 Info-ZIP 的 `unzip`（它列目录时仍可能显示乱码）。

### 12.16.2 Windows：双击 exe 弹「由于找不到 libstdc++-6.dll，无法继续执行代码」

这是 **v3.22 及更早** 的 Windows 包：用 MinGW 编译时 C++ 运行时默认是动态链接，exe 的导入表里会带 `libstdc++-6.dll`、`libgcc_s_seh-1.dll`，
而客户机没装 MinGW 就没有这两个 DLL。v3.23 起改为全静态链接，且安装目录里也会附带这三个 DLL（`libstdc++-6.dll` / `libgcc_s_seh-1.dll` / `libwinpthread-1.dll`）。

自查方法：右键盘 exe → 属性 → 大小约 **231 MB**（静态版）而不是 230 MB；或 `dumpbin /dependents` 里不应再出现 `libstdc++-6.dll`。
仍报错说明跑的还是旧 exe，先用新 `Setup.exe` 覆盖安装。

### 12.16.1 直接在沙箱/受限终端里跑二进制：`chmod ~/.weknora/jobs: operation not permitted`

现象：从被沙箱限制的终端（例如某些 agent 的 bash 工具、`sandbox-exec` 包裹的 shell）直接执行
`.app/Contents/MacOS/国研智研体`，启动阶段 panic：

```
panic: could not build arguments ... newShellJobService: chmod /Users/<你>/.weknora/jobs: operation not permitted
[desktop] write sanity: FAILED writing /Users/<你>/.weknora/.write-sanity-probe
```

原因是子进程继承了父 shell 的沙箱策略，家目录不可写；**不是安装包坏了**。
换成双击，或 `open 国研智研体.app`（走 LaunchServices，脱离当前 shell 的沙箱）即可。
写 sanity 失败时应用不会静默降级——它会在日志里明说技能安装与 `shell_exec` 会报错。

### 12.16.3 Windows：双击 exe / 快捷方式完全没反应

先分清是**哪个阶段**没起来，这决定看哪个日志：

| 症状 | 说明 | 看哪里 |
|---|---|---|
| `logs\launcher.log` 里 `spawn: failed code=225` | 被安全软件/EDR 拦在进程创建阶段，主程序进程根本没被创建 | 拿 §8.3 的 `manifest.json` 走白名单报白 |
| `launcher.log` 有 `spawn: ok pid=…`，但 `boot.log` 没有 | 主程序进程起来了、在 Go 代码之前就死了（DLL 解析、加载器） | 事件查看器 → Windows 日志 → 应用程序 |
| `boot.log` 末尾有 `PANIC:` | 业务初始化失败 | 按栈信息定位，常见是 DB 路径不可写 |
| `boot.log` 有 `wails.Run failed: …WebView2…` | 缺 WebView2 运行时 | 装 WebView2（安装包会顺带装） |
| 两个日志都没有 | 跑的是 v3.25 之前的包，或绿色版单文件 | 换安装版；绿色版无启动器，这一缺口见 §11 |

历次修过的两个原因（v3.24）：

1. **数据库落在只读安装目录**（v3.23 及更早）：`.env` 里 `DB_PATH=./data/weknora.db` 是相对路径，进程 `chdir` 到 `C:\Program Files\国研智研体` 后解析到这里；普通用户无写权限 → sqlite 打开失败 → 启动 panic。Windows 是 GUI 子系统、没有控制台，panic 无处可去，于是「没反应」。
2. **缺 WebView2 运行时**：`wails.Run` 初始化 WebView2 失败会返回 error，旧代码只 `println`，同样是「没反应」。

v3.24 起状态目录改到 `%APPDATA%\国研智研体`，启动即写 `logs/boot.log`（含版本、配置根、DB 路径，panic 时附栈），`wails.Run` 失败落盘并弹原生对话框。

v3.25 起多一层启动器：**只要进程被创建过，`launcher.log` 必有一行；被拦在创建阶段，`launcher.log` 会写下具体 Win32 错误码并弹窗。** 因此「双击后既无日志又无弹窗」这个状态，在安装版上不再可能出现——出现就说明跑的是旧包或绿色版。

白名单申报四要素（客户 IT 一次报白可覆盖后续小版本，因为安装路径与入口文件名不变）：

| 要素 | 取值 |
|---|---|
| 安装目录 | `%PROGRAMFILES64%\国研智研体` |
| 入口文件名 | `国研智研体-启动器.exe`（快捷方式目标）、`国研智研体.exe`（真正的进程） |
| SHA-256 | 见同目录 `SHA256SUMS.txt` |
| 版本号 | 见同目录 `manifest.json` 的 `version` |

> 注意：只放行哈希的报白在升级后立刻失效，**按路径报白**才稳定。

### 12.17 调 `/auth/login` 得到 404 `AUTH_ENDPOINT_DISABLED`

这不是 bug：v2.6 起账号密码认证面整组关闭（`internal/middleware/auth.go` 的 `PasswordAuthDisabled`）。
桌面形态只认授权码 + 桌面令牌。需要临时开回来做本地多人权限调试时，把该常量改成 `false` 重编，
路由与 `/auth/config` 的 `password_login_enabled` 会一起恢复。

---

## 13. 附录

### 13.1 关键文件索引

| 主题 | 路径 |
|---|---|
| 裁剪开关 | `weknora_src/internal/router/router.go` |
| 能力清单 | `weknora_src/internal/router/deployment_capabilities.go` |
| 启动自检豁免 | `weknora_src/internal/router/operations.go` |
| 授权码格式 | `weknora_src/internal/license/license.go` |
| 授权状态机 | `weknora_src/internal/license/state.go` |
| 授权存储 | `weknora_src/internal/license/store.go` |
| 授权闸门 | `weknora_src/internal/licenser/service.go` |
| 资源根与公钥发现 | `weknora_src/cmd/desktop/desktop_env.go`、`license.go` |
| 内置 go-m1cpu 补丁 | `weknora_src/third_party/go-m1cpu/`（含 `NOTICE.md`） |
| 授权中间件 | `weknora_src/internal/middleware/license.go` |
| 认证面开关 | `weknora_src/internal/middleware/auth.go`（`PasswordAuthDisabled` + 404 短路） |
| 发码端 | `weknora_src/internal/license/licadmin/`、`cmd/licadmin/` |
| 发码端界面 | `weknora_src/internal/license/licadmin/assets/{index.html,app.css,app.js}`（一级入口 `NAV_TOP`、分组 `NAV_GROUPS`、渲染 `renderNav()`、面包屑 `paintCrumb()`、图标栏 `applyRail()`、视图 `viewSystem`/`viewSkillSpec`/`viewChannel`） |
| 发码端原生窗口与系统菜单 | `weknora_src/cmd/licadmin/native.go`（窗口、备份绑定、单实例探测）、`native_menu_darwin.go`（应用/编辑/窗口菜单、`menuShortcutMask` 回查）、`native_menu_other.go`（非 darwin 空实现）；快捷键自检 `native_menu_selftest_test.go` + `native_menu_selftest_darwin.go`（标签 `licadmin_menu_selftest`） |
| 项目服务 | `weknora_src/internal/application/service/project.go` |
| 目录白名单 | `weknora_src/internal/hostdir/hostdir.go` |
| 桌面壳 | `weknora_src/cmd/desktop/` |
| 本机沙箱 | `weknora_src/internal/localsandbox/` |
| 前端配置源 | `weknora_src/frontend/src/config/oem.ts` |
| 授权前端 | `weknora_src/frontend/src/composables/useLicense.ts`、`views/auth/Login.vue`（入口页/绑定卡）、`views/settings/AboutSettings.vue`（设置「关于」页）、`components/SidebarLicenseBar.vue`（侧栏底部状态条） |
| 会话建立 | `weknora_src/frontend/src/utils/desktopSession.ts`（`ensureDesktopSession`） |
| 项目前端 | `weknora_src/frontend/src/stores/project.ts`、`components/ProjectTree.vue` |
| 桌面构建 | `weknora_src/scripts/oem-build-lite.sh`、`package-macos.sh` |
| 更新通道 | `weknora_src/cmd/desktop/update_channel.go`（`updateBaseURL` / `WK_UPDATE_BASE_URL` / `updateLatestURL`）、`update.go`（GitHub 兜底 `updateRepo`） |
| 版本发布（发码端） | `weknora_src/internal/license/licadmin/release.go`（`ReleaseStore` / `compareVersion`）、`release_http.go`（`/api/releases/*`、`/api/updates/*`） |
| 版本发布界面 | `weknora_src/internal/license/licadmin/assets/app.js` 的 `viewReleases` |
| 技能库与校验 | `weknora_src/internal/license/licadmin/skill.go`（`ValidateSkillZip` / `SkillStore`）、`skill_http.go` |
| 技能管理界面 | `weknora_src/internal/license/licadmin/assets/`（`app.js` 的 `viewSkills`） |
| 技能安装与版本树 | `weknora_src/internal/localsandbox/skilltree/install.go`（`InstallFromDir` / `BundledNames`）、`weknora_src/cmd/desktop/skills_boot.go` |
| 技能树路径 | `weknora_src/internal/container/skills_root.go`（`DefaultHostSkillsRoot` / `HostSkillsRoot`） |
| 系统页（v3.6） | `weknora_src/internal/license/licadmin/system.go`（`BuildBackup` / `ValidateRestoreZip` / `StageRestore` / `ApplyPendingRestore` / `LogTail`）、`system_http.go` |
| 访问令牌（v3.6） | `weknora_src/internal/license/licadmin/token.go`（`TokenStore` / `Create` / `Lookup` / `Revoke`）、`auth_http.go` 的 `requireScope` |
| 系统页界面 | `weknora_src/internal/license/licadmin/assets/app.js` 的 `viewSystem` |
| 发码端统一装配 | `weknora_src/cmd/licadmin/serverbuild.go`（`buildServer`：命令行与双击版共用一份装配） |
| 发码端原生窗口（v3.13） | `weknora_src/cmd/licadmin/native.go`（构建标签 `licadmin_native`：`runNativeShell` / `licadminSaveBackup`）、`appmode.go` 的 `probeExistingInstance`（单实例探测）、`scripts/package-licadmin.sh` 的 `NATIVE=1` 分支 |
| 发码端应用图标（v3.14） | `weknora_src/assets/icon/logo.png`（1024 源图）→ `scripts/package-licadmin.sh` 的 `sips`/`iconutil` 流水线 → 包内 `Contents/Resources/AppIcon.icns` |
| 发码端总览（v3.15） | `assets/app.js` 的 `viewOverview` / `buildFeed` / `feedList` / `pickNewest` / `uniqueKeys`，样式 `.kpis--3` / `.grid-3` / `.feed*` 在 `assets/app.css` |

### 13.2 新增/变更接口速查

| 方法 | 路径 | 权限 | 说明 |
|---|---|---|---|
| GET | `/api/v1/license` | 免授权 | 授权状态 + 机器指纹 |
| POST | `/api/v1/license` | 免授权 | 导入授权码 |
| GET | `/api/v1/projects` | Viewer | 项目列表（含统计） |
| GET | `/api/v1/projects/:id` | Viewer | 项目详情 |
| POST | `/api/v1/projects` | Admin | 新建（需已授权目录） |
| PUT | `/api/v1/projects/:id` | Admin | 改名/描述/排序 |
| PUT | `/api/v1/projects/:id/default` | Admin | 设为默认 |
| DELETE | `/api/v1/projects/:id` | Admin | 删除（会话 refuse/move/delete） |
| POST | `/api/v1/system/host-project-dir` | Viewer（JWT） | 打开原生目录选择框（仅桌面） |
| GET | `/api/v1/system/project-dirs` | Viewer（JWT） | 已授权目录列表（仅桌面） |
| POST | `/api/v1/system/project-dirs/revoke` | Viewer（JWT） | 撤销授权（仅桌面） |
| POST | `/api/v1/system/project-dirs/reveal` | Viewer（JWT） | Finder 中打开（仅桌面） |
| GET | `/api/v1/system/project-files` | Viewer（JWT） | 项目文件树（仅桌面） |
| GET | `/api/v1/system/project-files/download` | Viewer（JWT） | 下载单个项目文件（仅桌面；> 200MB 返回 413） |
| POST | `/api/v1/documents/convert` | Viewer（JWT） | 旧版 Office（doc/dot/ppt/pot）转 Markdown，64MB 上限（v3.10） |
| POST | `/api/v1/auth/auto-setup` | 桌面令牌 | 免密建号（仅 lite） |

**发码端（`cmd/licadmin`，默认 `127.0.0.1:8091`）**：

| 方法 | 路径 | 权限 | 说明 |
|---|---|---|---|
| GET | `/api/health` | 免鉴权 | 存活检查 |
| GET | `/api/meta` | 免鉴权 | 公钥、功能位、`auth_enabled` / `token_enabled` |
| POST | `/api/auth/setup` | 免鉴权（仅一次） | 创建管理员（≥10 位、含字母与数字） |
| POST | `/api/auth/login` | 免鉴权 | 登录，下发 HttpOnly 会话 Cookie；锁定返回 423 |
| POST | `/api/auth/logout` | 会话 | 退出 |
| POST | `/api/auth/password` | 会话 | 改密（轮换会话密钥，其它会话立即失效） |
| GET | `/api/auth/status` | 免鉴权 | 是否已初始化、当前会话是否有效 |
| GET | `/api/entries` | 会话/令牌 | 台账（`keyword`/`status`/`limit`/`offset`，返回 `total`） |
| GET | `/api/entries/{id}` | 会话/令牌 | 单条详情（含完整授权码、续期链） |
| POST | `/api/entries/{id}/renew` | 会话/令牌 | 续期（`{days,note}`），旧码自动作废 |
| POST | `/api/entries/{id}/revoke` | 会话/令牌 | 作废（`{reason,note}`） |
| POST | `/api/issue`、`/api/issue/batch` | 会话/令牌 | 签发 |
| GET | `/api/stats`、`/api/export`、`/api/inspect` | 会话/令牌 | 统计 / CSV 导出 / 验签 |
| GET | `/api/audit` | **仅会话** | 操作审计（令牌不可读） |
| GET | `/api/skills`、`/api/skills/validate`、`/api/skills/bundle` | 会话/令牌 | 技能列表 / 校验 / 导出发布包 |
| POST | `/api/skills/upload`、`/api/skills/{id}/publish`、`/unpublish`、`/delete` | **仅会话** | 技能入库与发布（令牌只能读） |
| GET | `/api/releases`、`/api/releases/{id}` | 会话/令牌 | 发布包列表与详情 |
| POST | `/api/releases/upload`、`/api/releases/{id}/publish`、`/unpublish`、`/delete` | **仅会话** | 上传/发布/撤回/删除 |
| GET | `/api/updates/latest` | **公开** | 客户端检查更新（`platform`/`arch`/`channel`/`current`） |
| GET | `/api/updates/download/{id}` | **公开** | 下载已发布安装包（带 `X-Content-SHA256`） |
| GET | `/api/system/status` | **仅会话** | 数据目录自检（各文件存在性/大小、技能包与发行包占用、待生效恢复包） |
| GET | `/api/system/backup` | **仅会话** | 下载备份 zip（`?include=releases` 含发行包；db 走 `VACUUM INTO`） |
| POST | `/api/system/restore` | **仅会话** | 上传恢复包 → 暂存，**重启后生效**，原数据留档 `backup-before-restore-<时间>/` |
| GET | `/api/system/logs` | **仅会话** | 运行日志尾行（`?lines=` 默认 200、上限 2000） |
| GET | `/api/tokens` | **仅会话** | 令牌列表（含用途、创建/最近使用时间，不回明文） |
| POST | `/api/tokens` | **仅会话** | 新建令牌（`{label,scopes}`），明文仅本次响应返回 |
| DELETE | `/api/tokens/{id}` | **仅会话** | 撤销令牌（幂等；连点不报错） |

### 13.3 术语

| 术语 | 含义 |
|---|---|
| Workspace / 工作空间 | 上游的 tenant，数据隔离单位 |
| 项目 / Project | 本次新增：工作空间内的分组，绑定一个本地目录 |
| 会话 / Session | 一次对话，归属且必须归属于某个项目（当前版本） |
| 功能位 / Feature | 授权里的 `kb`/`chat`/`ocr`/`office` 四项 |
| 宽限期 / Grace | 到期后 7 天，功能可用但提示续期 |
| 只读模式 / ReadOnly | 到期超 7 天，只停生成类能力 |
| FeatCut | 后端裁剪开关，`true` = 关闭该能力 |
| 便携模式 | `WK_PORTABLE_DIR` 指定所有可写状态目录 |

### 13.4 目录结构（工作区）

```
srit-gyw-resource/
├── WeKnora-OEM-交付文档.md            # 本文档
├── weknora_src/                       # 改造源码（111 改 + 61 新增）
│   ├── cmd/desktop/                   # ★ Wails 桌面壳
│   ├── cmd/lic/  cmd/licadmin/        # ★ 发码 CLI / 管理端
│   ├── internal/license/ licenser/    # ★ 授权
│   ├── internal/hostdir/              # ★ 目录白名单
│   ├── internal/application/.../project.go   # ★ 项目层
│   ├── internal/localsandbox/         # 本机沙箱（desktop 构建启用）
│   ├── frontend/src/config/oem.ts     # ★ 前端配置源
│   ├── scripts/oem-build-lite.sh      # ★ 桌面统一构建
│   └── scripts/package-*.sh|ps1       # ★ 平台打包（macOS/Linux/Windows/licadmin）
├── tools/                             # Go 1.26 / Node 24 / go-m1cpu 补丁 / cargo
├── dist_install/                      # ★ 桌面交付包（zip / .app / 启动器 / 数据）
├── weknora_lite_home/                 # 本地 SQLite 联调数据
└── licadmin-data/                     # ⚠️ 发码私钥与台账（勿提交）
```

---

**文档维护约定**：任何改动涉及「裁剪开关 / 授权功能位 / 项目归属规则 / 打包脚本默认值」时，
必须同步更新本文档 §1.5、§5、§6.4、§8.1、§11 中对应条目，否则下次交付会再次出现
「文档说 404、实际 200」这类偏差。

### 12.18 「关于」页版本显示 `unknown` / 构建标识空白

- 现象：设置 → 关于 → 软件版本只剩「数据库版本」，应用版本、构建时间、构建标识都没有；
  `GET /api/v1/system/info` 返回 `version:"unknown"`。
- 原因：交付包不是用 `scripts/oem-build-lite.sh` 打的，缺 `-ldflags -X ...internal/handler.Version=...`
  等四个注入；或者用脚本但 `git` 不可用导致 `CommitID=unknown`。
- 处理：重新用脚本打包；校验 `strings <app>/Contents/MacOS/国研智研体 | grep -E "0\.9\.0|T0[0-9]:"`，
  能看到版本号与 ISO 构建时间即注入成功。
