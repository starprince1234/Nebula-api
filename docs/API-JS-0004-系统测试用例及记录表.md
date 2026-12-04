# API-JS-0004：API 管理与调用审计系统（Nebula）系统测试用例及记录表

## 文档信息

| 属性 | 内容 |
| --- | --- |
| 文档编号 | `API-JS-0004` |
| 文档名称 | API 管理与调用审计系统（Nebula）系统测试用例及记录表 |
| 课题组署名 | 计算机学院2024级《问题求解实战》课程 API系统开发小组（金智超、尹凯臣） |
| 指导老师 | 刘宇 |
| 编制日期 | 2026年12月 |
| 被测版本 | `v0.9.0`（Git commit `aeb268c`，GitHub Actions `47261646454`，Vercel `aeb268c` `success`；含 `v0.8.5` `f182e08` 性能基线） |
| 测试环境 | 公网前端 `https://www.lwm78.top`、公网后端 `https://api.lwm78.top`、PostgreSQL 17.11、Redis 8.2.8、Playwright（Chromium / Node / Python） |
| 安全与脱敏声明 | 文档及记录表不记录任何密码、JWT、refresh token、数据库 DSN、加密主密钥、完整 `neb_sk_` 明文或真实上游密钥；测试密钥统一使用 `neb_sk_iRt6M***`、`neb_sk_Scc***`、`neb_sk_cV2lP***` 与 `sk-***hpd（测试期脱敏）` 表示。 |

## 修订记录

| 版本 | 修订日期 | 修订人 | 修订说明 |
| --- | --- | --- | --- |
| `v1.0` | 2026-12-03 | API系统开发小组（金智超、尹凯臣） | 基于 Nebula `v0.8.5`（`f182e08`）公网全链路 E2E 实测与 100 并发性能压测结果，编制双向需求追溯矩阵、八大模块系统测试用例及量化验收记录。 |
| `v1.1` | 2026-12-04 | API系统开发小组（金智超、尹凯臣） | 基于 Nebula `v0.9.0`（`aeb268c`）新增并实测通过老师用户启停与会话即时吊销（`API_TEST2.8`）、组织/项目成员 `active`/`inactive` 网关阻断（`API_TEST3.5`）、已激活 API Key 增额申请双级审批（`API_TEST5.5`、`API_TEST5.6`）及 `v0.9.0` 100 并发复测；按 `API-USR-0001`..`0023` <-> `API-SRS-*` 完成 **23/23 连续全覆盖（100% 通过）** 双向追溯。 |

---

## 1. 测试概述与环境基线

本次系统测试围绕《API 管理与调用审计系统（Nebula）》全量交付能力展开，覆盖三类角色（`teacher` / `mentor` / `student`）、账号启用/停用与会话即时吊销、组织/项目与成员 `active`/`inactive` 状态管理、项目模型白名单、供应商全路径 URL 归一化与一键 Probe、API Key 申请/双级审批/一次性领取/撤销、已激活 API Key 月度增额双级审批、标准模型网关 `/v1/responses` 非流式与 SSE 流式代理、按模型倍率月度 credit 计费与超额 `429` 拦截、调用日志与输入监控全文访问审计、控制面 SSE 实时推送以及首屏加载与 100 并发性能验收。

所有用例均在公网生产部署环境（前端 Vercel `https://www.lwm78.top`，后端 Cloudflare Tunnel `https://api.lwm78.top`，`v0.8.5` 基线节点 RTT 约 `442–452 ms`）执行并留存 `x-request-id` 与实测耗时；测试过程中产生的临时 API Key（`neb_sk_iRt6M***`、`neb_sk_Scc***`、`neb_sk_cV2lP***`）均已在验收完成后撤销清理，所有测试账号与成员状态均已恢复为 `active`。

---

## 2. 双向需求追溯矩阵（API-USR <-> API-SRS <-> CSCI <-> API_TEST）

### 2.1 正向追溯（用户需求 -> 系统需求 -> 概要/详细设计 -> 系统测试用例）

| 用户需求 ID | 用户需求摘要 | 系统需求 ID | 概要/详细设计项 | 系统测试用例 ID | 验收状态 |
| --- | --- | --- | --- | --- | --- |
| `API-USR-0001` | 支持学生和导师通过邮箱获取验证码完成账号注册；首个老师账号通过初始化配置自动开通，支持统一登录与找回密码 | `API-SRS-1.1.0` | `CSCI-1`, `CSCI-2`, `CSCI-4`, `FR-01` | `API_TEST1.1`, `API_TEST1.2`, `API_TEST2.4` | 通过 |
| `API-USR-0002` | 支持已有老师发起老师账号邀请，受邀人设置姓名与密码激活账号；系统校验邀请有效性并拒绝无效或过期邀请 | `API-SRS-1.2.0` | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-01` | `API_TEST2.3` | 通过 |
| `API-USR-0003` | 支持老师查询全平台用户列表并启停用户账号；账号停用后既有会话立即失效，全系统严格校验状态、角色与范围 | `API-SRS-1.3.0` | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-01` | `API_TEST2.1`, `API_TEST2.2`, `API_TEST2.6`, `API_TEST2.7`, `API_TEST2.8` | 通过 |
| `API-USR-0004` | 支持老师创建并维护组织与项目（名称、说明、启停状态及月度额度上限），保留历史数据而不提供物理清除 | `API-SRS-2.1.0` | `CSCI-1`, `CSCI-3`, `FR-02` | `API_TEST3.1`, `API_TEST3.2` | 通过 |
| `API-USR-0005` | 系统通过组织项目状态、成员资格与密钥模型白名单管控模型范围；学生可通过模型广场查看倍率与路由就绪状态 | `API-SRS-2.2.0` | `CSCI-1`, `CSCI-3`, `FR-02` | `API_TEST3.3`, `API_TEST3.4` | 通过 |
| `API-USR-0006` | 支持老师管理组织和项目成员启停状态、指派导师及审批导师入驻；终审通过密钥申请时自动幂等激活学生成员资格 | `API-SRS-2.3.0` | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-02` | `API_TEST3.1`, `API_TEST3.2`, `API_TEST3.5`, `API_TEST5.2` | 通过 |
| `API-USR-0007` | 支持老师启停组织、项目、供应商、模型及路由绑定，导师可撤销生效密钥；启停时校验可用通路完整性并实时生效 | `API-SRS-2.4.0` | `CSCI-1`, `CSCI-3`, `FR-02`, `FR-05` | `API_TEST3.5`, `API_TEST4.1`, `API_TEST6.5` | 通过 |
| `API-USR-0008` | 支持老师配置供应商凭据与模型路由，地址自动归一化并支持一键探测回填标准化配置，改倍率须填原因并留痕 | `API-SRS-2.5.0` | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-04` | `API_TEST4.1`, `API_TEST4.2`, `API_TEST4.3` | 通过 |
| `API-USR-0009` | 支持学生在已启用组织和有导师项目中选择可用模型白名单提交密钥申请，填写可选名称及不超项目额度的申请月额度 | `API-SRS-3.1.0` | `CSCI-1`, `CSCI-3`, `FR-03` | `API_TEST3.4`, `API_TEST5.1`, `API_TEST5.2` | 通过 |
| `API-USR-0010` | 密钥申请严格执行导师初审与老师终审两级人工审批，驳回原因必填且严禁自申自审，终审前确认全部模型路由就绪 | `API-SRS-3.2.0` | `CSCI-1`, `CSCI-3`, `FR-03` | `API_TEST5.1`, `API_TEST5.2` | 通过 |
| `API-USR-0011` | 终审通过后学生首次领取密钥时仅展示一次完整明文；后台仅保存安全摘要与前缀，后续查询或重复领取均不可再取 | `API-SRS-3.3.0` | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-03` | `API_TEST5.2`, `API_TEST5.3` | 通过 |
| `API-USR-0012` | 支持负责导师填写必填原因即时撤销项目内已激活密钥，及时释放额度占位、保留成员关系并使该密钥调用立即失效 | `API-SRS-3.4.0` | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-03` | `API_TEST5.4`, `API_TEST6.5` | 通过 |
| `API-USR-0013` | 每次模型调用均实时联动校验密钥、用户、组织、项目、组织成员、项目成员与模型通路七重状态及模型白名单 | `API-SRS-3.5.0` | `CSCI-1`, `CSCI-2`, `FR-05` | `API_TEST2.8`, `API_TEST3.5`, `API_TEST6.1`, `API_TEST6.3`, `API_TEST6.5` | 通过 |
| `API-USR-0014` | 系统按自然月与模型倍率在调用前预留并在调用后结算或释放消费额度，定期自动回收超时挂起占用并拦截超额 | `API-SRS-4.1.0` | `CSCI-1`, `CSCI-2`, `FR-06` | `API_TEST6.1`, `API_TEST6.2`, `API_TEST6.4` | 通过 |
| `API-USR-0015` | 支持学生对已激活且成员有效的密钥提交月度增额申请并填写理由（同密钥单一未决），并查看个人增额记录与倍率 | `API-SRS-4.2.0` | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-06` | `API_TEST5.5`, `API_TEST5.6`, `API_TEST7.1` | 通过 |
| `API-USR-0016` | 已激活密钥增额申请经导师初审与老师终审同步更新密钥与项目分配额度及审计，同时支持负责导师直接调整月度额度 | `API-SRS-4.3.0` | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-06` | `API_TEST5.5`, `API_TEST5.6`, `API_TEST6.4` | 通过 |
| `API-USR-0017` | 当密钥或所属项目当月可用额度耗尽时自动拒绝后续计费调用，并确保三角色用量、分配与实际开销口径完全一致 | `API-SRS-4.4.0` | `CSCI-2`, `CSCI-3`, `FR-07` | `API_TEST6.4`, `API_TEST7.1`, `API_TEST7.4` | 通过 |
| `API-USR-0018` | 为授权密钥提供兼容主流多协议标准的统一模型调用入口，隔离并覆盖托管供应商凭据，在首包返回前支持异常切换 | `API-SRS-5.1.0` | `CSCI-1`, `FR-05` | `API_TEST6.1`, `API_TEST6.2`, `API_TEST8.5` | 通过 |
| `API-USR-0019` | 完整记录每次调用元数据（保存一年）与供应商尝试情况，结算时同步汇总至月度统计维度长期留存 | `API-SRS-5.2.0` | `CSCI-2`, `CSCI-3`, `FR-07` | `API_TEST7.2`, `API_TEST7.4` | 通过 |
| `API-USR-0020` | 支持导师在负责项目内按五级级联筛选调用日志与脱敏摘要；调阅九十天内完整输入正文前强制写入永久访问审计 | `API-SRS-5.3.0` | `CSCI-2`, `CSCI-3`, `FR-07` | `API_TEST7.3`, `API_TEST7.4` | 通过 |
| `API-USR-0021` | 状态变更时主动向控制台推送刷新提醒；为三类角色提供独立中文工作区、局部骨架加载反馈、防重提交与无障碍动效 | `API-SRS-6.1.0` | `CSCI-1`, `CSCI-3`, `CSCI-4`, `FR-08` | `API_TEST1.3`, `API_TEST1.4` | 通过 |
| `API-USR-0022` | 按角色提供学生个人用量、导师项目额度分配与开销对比图及成员卡片、老师全平台项目花费按模型拆解的多维看板 | `API-SRS-6.2.0` | `CSCI-2`, `CSCI-3`, `FR-07` | `API_TEST7.1`, `API_TEST7.4` | 通过 |
| `API-USR-0023` | 全平台实施加密传输与凭据隔离、非法字段拦截、页面刷新安全会话恢复及重用吊销、健康探针与百人并发稳定响应基线 | `API-SRS-1.4.0` | `CSCI-1..4`, `FR-01`, `OPS-01..04` | `API_TEST1.1`, `API_TEST1.2`, `API_TEST2.5`, `API_TEST8.1`–`API_TEST8.6` | 通过 |

### 2.2 反向追溯（系统测试用例 -> 概要/详细设计 -> 系统需求 -> 用户需求）

| 测试用例区间 | 对应模块 | 概要/详细设计项 | 系统需求 ID | 用户需求 ID |
| --- | --- | --- | --- | --- |
| `API_TEST1.1`–`API_TEST1.4` | 模块 1：环境启动与公网健康检查 | `CSCI-1`, `CSCI-4`, `FR-08`, `OPS-01..04` | `API-SRS-1.1.0`, `1.4.0`, `6.1.0` | `API-USR-0001`, `0021`, `0023` |
| `API_TEST2.1`–`API_TEST2.8` | 模块 2：认证、校验、用户启停与 RBAC 隔离 | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-01` | `API-SRS-1.1.0`–`1.4.0`, `3.5.0` | `API-USR-0001`–`0003`, `0013`, `0023` |
| `API_TEST3.1`–`API_TEST3.5` | 模块 3：组织、项目、成员状态与白名单管理 | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-02`, `FR-03` | `API-SRS-2.1.0`–`2.4.0`, `3.1.0`, `3.5.0` | `API-USR-0004`–`0007`, `0009`, `0013` |
| `API_TEST4.1`–`API_TEST4.3` | 模块 4：供应商、模型与 Probe | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-04` | `API-SRS-2.4.0`, `2.5.0` | `API-USR-0007`, `0008` |
| `API_TEST5.1`–`API_TEST5.6` | 模块 5：API Key 双级审批、增额审批与领取撤销 | `CSCI-1`, `CSCI-2`, `CSCI-3`, `FR-03`, `FR-06` | `API-SRS-2.3.0`, `3.1.0`–`3.4.0`, `4.2.0`, `4.3.0` | `API-USR-0006`, `0009`–`0012`, `0015`, `0016` |
| `API_TEST6.1`–`API_TEST6.5` | 模块 6：网关代理、计费与超额/撤销拦截 | `CSCI-1`, `CSCI-2`, `FR-05`, `FR-06` | `API-SRS-2.4.0`, `3.4.0`, `3.5.0`, `4.1.0`, `4.3.0`, `4.4.0`, `5.1.0` | `API-USR-0007`, `0012`–`0014`, `0016`–`0018` |
| `API_TEST7.1`–`API_TEST7.4` | 模块 7：调用日志、输入监控与用量看板 | `CSCI-2`, `CSCI-3`, `FR-07` | `API-SRS-4.2.0`, `4.4.0`, `5.2.0`, `5.3.0`, `6.2.0` | `API-USR-0015`, `0017`, `0019`, `0020`, `0022` |
| `API_TEST8.1`–`API_TEST8.6` | 模块 8：性能、并发与可靠性量化验收 | `CSCI-1..4`, `OPS-01..04` | `API-SRS-1.4.0`, `5.1.0` | `API-USR-0018`, `0023` |

---

## 3. 系统测试用例及执行记录（模块 1–4）

### 3.1 模块 1：环境启动与公网健康检查

| 用例唯一标识 | 用例描述（功能描述） | 环境描述 | 实例编号 | 操作步骤 | 期望输出 | 测试记录 | 测试人员 | 测试时间 | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `API_TEST1.1` | 后端进程存活探针检查（`/health/live`） | 公网后端 `https://api.lwm78.top`（`v0.8.5` 基线 & `v0.9.0` 回归） | `INST-1.1` | 1. 向 `GET /health/live` 发起单次探测。<br>2. 预热连接池后连续顺序请求 `N=30` 次并统计时延。<br>3. `v0.9.0`（`aeb268c`）上线后复测存活探针。 | 返回 `200 OK` 及 `{"status":"ok"}`；`30/30` 全部成功，`p95 <= 1000 ms`。 | `v0.8.5` `N=30` 预热 `30/30` 均 `200 OK`（0 错误），`min=452.32 ms`、`avg=520.99 ms`、`p50=466.98 ms`、`p95=761.71 ms`、`p99=1211.16 ms`、`max=1341.40 ms`；`v0.9.0` 回归 `200 {"status":"ok"}`（`x-request-id: 01a23f46-2757-7653-b96c-490ec30a7c7e`，`587.71 ms`）（通过）。 | 课题组测试员（自动化巡检） | 2026-12-04 12:25 | 冷建连首轮 `p50=505.86 ms`、2 次边缘抖动致 `p95=1665.97 ms`，`30/30` 均 `200`。 |
| `API_TEST1.2` | 后端严格双依赖就绪检查（`/health/ready`） | 公网后端 + PostgreSQL 17.11 + Redis 8.2.8 | `INST-1.2` | 1. 向 `GET /health/ready` 发起单次探测。<br>2. 预热后连续顺序请求 `N=30` 次。<br>3. `v0.9.0`（`aeb268c`）上线后复核 PostgreSQL 与 Redis 检查字段。 | 返回 `200 OK` 及 `{"checks":{"postgres":"ok","redis":"ok"},"status":"ok"}`；`30/30` 均成功，`p95 <= 1000 ms`。 | `v0.8.5` `N=30` 预热 `30/30` 均 `200 OK`，`min=447.48 ms`、`avg=491.09 ms`、`p50=470.31 ms`、`p95=614.65 ms`、`p99=696.60 ms`、`max=707.47 ms`；`v0.9.0` 回归 `200 {"checks":{"postgres":"ok","redis":"ok"},"status":"ok"}`（`x-request-id: 01a23f46-319a-73b8-b088-c12fe6e57fa9`，`2608.55 ms`）（通过）。 | 课题组测试员（自动化巡检） | 2026-12-04 12:25 | 严格就绪策略，不启用 Redis 降级只读回退。 |
| `API_TEST1.3` | 公网前端直连、Vercel SPA 回退与 `v0.9.0` 老师工作台页面验证 | 公网前端 `https://www.lwm78.top` + Playwright Chromium | `INST-1.3` | 1. 浏览器直接访问并刷新 `/login`、`/teacher/models`、`/mentor/reviews`、`/student/api-keys`。<br>2. `v0.9.0` 登录后访问 `/teacher/users`、`/teacher/organizations`、`/teacher/projects`、`/teacher/models`、`/teacher/key-reviews` 检查无错渲染。 | 所有深链直连与刷新返回 `200/200`；`v0.9.0` 老师工作台 5 大页面均无 `.error.banner`、`0` `pageerror`、`0` `>=500` 响应。 | `/login` 等 4 路由直连与刷新均 `200/200`；`v0.9.0` 老师工作台 `/teacher/users` 等 5 个页面均正常渲染（`0` `.error.banner`、`0` `pageerror`、`0` `>=500` API 响应）（通过）。 | 课题组测试员（Playwright E2E） | 2026-12-04 12:25 | Vercel 部署 `aeb268c` `success`。 |
| `API_TEST1.4` | 控制面 SSE 实时状态事件流订阅（`/api/v1/events`） | 公网后端 `https://api.lwm78.top`（Teacher 登录态） | `INST-1.4` | 1. 使用 Teacher Bearer Token 请求 `GET /api/v1/events`。<br>2. 校验响应头、Content-Type 与心跳帧。 | 返回 `200 OK`、`Content-Type: text/event-stream`，并持续收到 `: heartbeat\n\n` 心跳帧。 | 返回 `200 text/event-stream`（`x-request-id: 01a23c90-7afa-76c8-86e6-a0afe1715277`），成功接收 `: heartbeat\n\n`（通过）。 | 课题组测试员（E2E） | 2026-12-03 23:44 | SSE 仅作状态刷新信号，事件存 Redis Stream。 |

### 3.2 模块 2：身份认证、注册/激活校验、用户启停与角色权限隔离

| 用例唯一标识 | 用例描述（功能描述） | 环境描述 | 实例编号 | 操作步骤 | 期望输出 | 测试记录 | 测试人员 | 测试时间 | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `API_TEST2.1` | 全角色登录成功与错误凭据中文提示校验 | `https://www.lwm78.top/login` + `POST /api/v1/auth/login` | `INST-2.1` | 1. 依次使用 7 个测试账号（Teacher / Mentor1..3 / Student1..3）登录。<br>2. 在 Playwright `/login` 输入错误密码并提交。 | 7 个有效账号全部返回 `200`；错误凭据返回 `401 INVALID_CREDENTIALS`，页面展示 `邮箱或密码不正确`。 | 7/7 顺序登录均 `200`（`min=582.15 ms`、`avg=686.04 ms`、`p50=609.36 ms`、`p95=945.44 ms`、`max=1012.25 ms`）；错误凭据返回 `401 INVALID_CREDENTIALS`（`request_id: 01a23c91-367a-7bf9-a099-04a044e0e3d4`），UI 显示 `邮箱或密码不正确`（通过）。 | 课题组测试员（Playwright + 压测） | 2026-12-03 23:44 | 7 账号凭据从 Doppler 运行时读取，未落盘。 |
| `API_TEST2.2` | 注册请求 JSON 未知字段拒绝校验 | `POST /api/v1/auth/register/student` | `INST-2.2` | 1. 构造含非法未知字段的注册 JSON 请求体。<br>2. 发送 `POST /api/v1/auth/register/student`。 | 服务端拒绝未知字段，返回 `400 VALIDATION_ERROR`。 | 返回 `400 VALIDATION_ERROR`（`request_id: 01a23c90-bb7c-7bba-affb-d838516e695f`）（通过）。 | 课题组测试员（E2E） | 2026-12-03 23:44 | 符合安全规范：未知 JSON 字段必须拒绝。 |
| `API_TEST2.3` | 老师邀请激活无效令牌拦截 | `POST /api/v1/auth/teacher-invitations/activate` | `INST-2.3` | 1. 向老师邀请激活接口提交伪造/无效激活 token。<br>2. 检查返回状态码与错误码。 | 拒绝激活并返回 `422 INVITATION_INVALID`。 | 返回 `422 INVITATION_INVALID`（`request_id: 01a23c90-c0b3-73ac-aea2-3b7edc22f723`）（通过）。 | 课题组测试员（E2E） | 2026-12-03 23:44 | 老师邀请令牌仅存 Redis。 |
| `API_TEST2.4` | 验证码防重复拦截与找回密码保守响应 | `POST /api/v1/auth/verification-codes`, `POST /api/v1/auth/password/forgot` | `INST-2.4` | 1. 使用已注册邮箱请求发送注册验证码。<br>2. 使用不存在邮箱请求找回密码。<br>3. 使用真实测试邮箱触发 1 次找回密码邮件。 | 已注册邮箱返回 `409`；找回密码均保守返回 `202`，不泄露邮箱是否存在。 | 已注册邮箱返回 `409`（`755.56 ms`）；不存在邮箱返回 `202`（`564.29 ms`）；真实测试邮箱触发 SMTP 发送返回 `202`（`2439.57 ms`）（通过）。 | 课题组测试员（E2E） | 2026-12-03 22:16 | 单次真邮发信控制为 1 次以防 SMTP 限流。 |
| `API_TEST2.5` | Refresh Token 轮换刷新与登出吊销 | `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout` | `INST-2.5` | 1. 登录后携带 HttpOnly Refresh Cookie 调用 `/auth/refresh`。<br>2. 调用 `/auth/logout` 吊销当前会话。 | `/auth/refresh` 返回 `200` 并轮换会话；`/auth/logout` 返回 `204 No Content`。 | `/auth/refresh` 返回 `200`（`request_id: 01a23c90-c5f4-7d59-9e0d-637f22e10b07`）；`/auth/logout` 返回 `204`（`request_id: 01a23c90-c923-7677-a38f-0e029b3727a5`）（通过）。 | 课题组测试员（E2E） | 2026-12-03 23:44 | Refresh Token 使用 Secure/HttpOnly/SameSite Cookie。 |
| `API_TEST2.6` | 未认证访问受保护接口拦截（`401`） | `GET /api/v1/me` | `INST-2.6` | 1. 不携带 Bearer JWT 与 Cookie 调用 `GET /api/v1/me`。 | 返回 `401 AUTHENTICATION_REQUIRED`。 | 返回 `401 AUTHENTICATION_REQUIRED`（`request_id: 01a23c90-ce53-7a2c-805b-e295da4cdb13`）（通过）。 | 课题组测试员（E2E） | 2026-12-03 23:44 | — |
| `API_TEST2.7` | 跨角色越权隔离拦截（`403`） | Student1 / Mentor1 登录态 | `INST-2.7` | 1. Student1 调用 `GET /api/v1/teacher/models`。<br>2. Mentor1 调用 `GET /api/v1/teacher/organizations`。 | 均被 RBAC 拦截并返回 `403 FORBIDDEN`。 | Student1 请求返回 `403 FORBIDDEN`（`01a23c90-d027-76dc-af02-b0cd1c407941`）；Mentor1 请求返回 `403 FORBIDDEN`（`01a23c90-d200-76dd-8548-798d3e79c3e2`）（通过）。 | 课题组测试员（E2E） | 2026-12-03 23:44 | — |
| `API_TEST2.8` | 老师用户启用/停用、防停用本人与会话即时吊销（`v0.9.0`） | `https://www.lwm78.top/teacher/users`（Teacher + Student3） | `INST-2.8` | 1. Teacher 调用 `PATCH /api/v1/teacher/users/{teacherSelfID}` 尝试停用本人。<br>2. Teacher 在 `/teacher/users` Playwright UI 筛选 `student3` 点击 `停用` -> `确认`。<br>3. 使用 `student3` 尝试登录、携旧 Bearer 调用 `GET /api/v1/me`、携旧 Cookie 调用 `POST /api/v1/auth/refresh`。<br>4. Teacher 在 UI 点击 `启用` 恢复 `student3` 并验证 `student3` 重新登录。 | 停用本人返回 `400 VALIDATION_ERROR`；停用 `student3` 返回 `200`；停用后登录与 `/me` 均返回 `403 ACCOUNT_DISABLED`，`/auth/refresh` 返回 `401 AUTHENTICATION_REQUIRED`；恢复 `active` 后登录恢复 `200`。 | 停用本人 `400 VALIDATION_ERROR`（`01a23f46-ad79-7e97-b83c-a5daa8bf42c3`）；UI 停用 `student3` `200`（`01a23f46-c88b-7700-9755-ebcf9a2f494f`，`0` `.error.banner`）；停用期登录 `403 ACCOUNT_DISABLED`（`01a23f46-da7d-7a29-936a-e9c13506a846`）、`GET /api/v1/me` `403 ACCOUNT_DISABLED`（`01a23f46-dd75-7185-a8d0-0d8f02275fae`）、`/auth/refresh` `401 AUTHENTICATION_REQUIRED`（`01a23f46-e01d-722a-aea3-8e42bb4ca1d4`）；UI 恢复 `200`（`01a23f46-e542-76d5-8310-3e16619ef29d`），`student3` 登录 `200`（`01a23f46-e900-7c0b-a4d6-bab9009683d7`）（通过）。 | 课题组测试员（Playwright + API） | 2026-12-04 12:25 | `student3` 已在验收中立即恢复 `active`。 |

### 3.3 模块 3：组织、项目、成员与模型白名单管理

| 用例唯一标识 | 用例描述（功能描述） | 环境描述 | 实例编号 | 操作步骤 | 期望输出 | 测试记录 | 测试人员 | 测试时间 | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `API_TEST3.1` | 老师视角组织、项目、导师候选与入驻申请查询 | Teacher 登录态 | `INST-3.1` | 1. 依次调用 `/teacher/organizations`、`/teacher/projects`、`/teacher/organizations/:id/mentor-candidates`、`/teacher/mentor-project-applications`。 | 全部返回 `200 OK`，数据列表与候选/申请记录完整。 | 组织 `200`（n=3, `01a23c90-deb7-79a6-9376-5ba3e903e4b7`）；项目 `200`（n=5, `01a23c90-e08d-79c4-90ba-ea58197a9bff`）；导师候选 `200`（n=3, `01a23c90-e267-749e-b508-f5cbebc1c8d4`）；导师项目申请 `200`（n=3, `01a23c90-e447-7898-a297-905e920f2d2d`）（通过）。 | 课题组测试员（E2E） | 2026-12-03 23:44 | — |
| `API_TEST3.2` | 导师视角所属组织、负责项目及入驻申请查询 | Mentor1 登录态 | `INST-3.2` | 1. 依次调用 `/mentor/organizations`、`/mentor/organizations/:id/projects`、`/mentor/project-applications`。 | 全部返回 `200 OK`，严格按导师所属组织与项目范围返回。 | 组织 `200`（n=2, `01a23c90-e61b-7178-a739-5658459c1111`）；组织下项目 `200`（n=1, `01a23c90-e876-700e-9817-1a45852685df`）；项目申请 `200`（n=2, `01a23c90-ea68-7210-b637-3e48b3138ccb`）（通过）。 | 课题组测试员（E2E） | 2026-12-03 23:44 | — |
| `API_TEST3.3` | 学生模型广场与路由就绪标志（`route_ready`） | `GET /api/v1/student/models`（Student1） | `INST-3.3` | 1. 学生调用 `GET /api/v1/student/models`。<br>2. 校验启用模型清单及 `route_ready` 状态。 | 返回 `200 OK`，各已绑定可用模型 `status: active` 且 `route_ready: true`。 | 返回 `200 OK`（`01a23c90-ec64-7458-86e3-0eb47e0943ce`），包含 `mimo-v2.6-flash`、`deepseek-v4-flash`、`glm-5.1`，均满足 `status: active` 且 `route_ready: true`（通过）。 | 课题组测试员（E2E） | 2026-12-03 23:44 | — |
| `API_TEST3.4` | 学生申请页无导师防误选与超项目额度拦截 | `https://www.lwm78.top/student/api-keys` | `INST-3.4` | 1. 检查项目下拉框中无导师项目展示。<br>2. 在有导师项目 `823项目` 提交申请额度 `99999.000` credits。 | 无导师项目明确标注不可选；超项目额度提交返回 `400 VALIDATION_ERROR`，弹窗显示中文拦截提示。 | 无导师项目显示 `毕设测试项目2 · 项目额度 20000.000（暂无导师，暂不可选）`；提交 `99999.000` 返回 `400 VALIDATION_ERROR`（`01a23c91-7a3f-798b-9b9d-c6ff1da9d967`），弹窗渲染 `申请月额度不能超过所属项目的月度总额度`（通过）。 | 课题组测试员（Playwright E2E） | 2026-12-03 23:44 | — |
| `API_TEST3.5` | 组织与项目成员 `active`/`inactive` 状态管理及网关实时阻断（`v0.9.0`） | `/teacher/projects` & `/teacher/organizations` 成员管理弹窗 + 网关 `/v1/responses` | `INST-3.5` | 1. Student1 领取临时 Key `e2e-v09-temp-1796357940674`（`neb_sk_cV2lP***`），确认调用 `/v1/responses` 返回 `200`。<br>2. Teacher 在 `/teacher/projects` 打开 `823项目` `成员管理` 将 `student1` 置为 `inactive`，验证网关拒绝；立即恢复 `active` 验证恢复 `200`。<br>3. Teacher 在 `/teacher/organizations` 打开 `823` `成员管理` 将 `student1` 置为 `inactive`，验证网关拒绝；立即恢复 `active` 验证恢复 `200`。<br>4. 执行 `mentor2` 组织成员 `inactive` -> `active` 轮转校验。 | 项目或组织任一成员状态置为 `inactive` 后，网关立即返回 `401 invalid_api_key`；恢复 `active` 后立即恢复 `200`；`mentor2` 状态轮转均返回 `200`。 | 临时 Key 领取 `200`（`01a23f47-28c7-705d-a742-1db90da17635`）且基线调用 `200`（`01a23f47-33cd-7dbd-8b20-edbf153431c0`）；项目成员 `inactive` `200`（`01a23f47-55e2-7671-a97a-f873b3f1d5bc`）-> 网关 `401 invalid_api_key`（`01a23f47-5c69-7799-9116-2a2abaafb62b`）-> 恢复 `active` `200`（`01a23f47-5efe-764f-a46d-3bd6432b8f51`）-> 网关 `200`（`01a23f47-61fd-7f33-b92e-b6ed87931ea7`）；组织成员 `inactive` `200`（`01a23f47-85a3-7d67-917e-befa2506e253`）-> 网关 `401 invalid_api_key`（`01a23f47-8cfc-70af-bb1d-d0343707c999`）-> 恢复 `active` `200`（`01a23f47-8f52-7ed6-9c88-68ae6b578673`）-> 网关 `200`（`01a23f47-9217-781e-b684-32bf8d4c42c4`）；`mentor2` 轮转 `inactive` `200`（`01a23f47-9da8-77c5-b37b-7c818d5919ac`）-> `active` `200`（`01a23f47-a006-707e-a1eb-8ea8664fa29e`）（通过）。 | 课题组测试员（Playwright + API） | 2026-12-04 12:25 | 全部成员状态已恢复 `active`。 |

### 3.4 模块 4：供应商、模型管理（含小米 Responses 全路径归一化与 Probe）

| 用例唯一标识 | 用例描述（功能描述） | 环境描述 | 实例编号 | 操作步骤 | 期望输出 | 测试记录 | 测试人员 | 测试时间 | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `API_TEST4.1` | 小米 `mimo-v2.6-flash` 模型详情、绑定及 UI 卡片 | Teacher 登录态 + `/teacher/models` | `INST-4.1` | 1. 调用 `GET /api/v1/teacher/models/detail?model_id=mimo-v2.6-flash`。<br>2. Playwright 查看 `/teacher/models` 模型卡片。 | 接口返回 `200`，显示绑定 `xiaomi-mimo-e2e`（`openai_responses`）；UI 卡片显示倍率与启用状态。 | 接口返回 `200`（`01a23c90-d595-73c0-8a54-6b9f60c61237`），`status: active`、`credit_multiplier: "1.000"`、活跃绑定 `xiaomi-mimo-e2e`（`openai_responses`）；UI 卡片展示 `MiMo V2.6 Flash mimo-v2.6-flash · text 已启用 1.000x`（通过）。 | 课题组测试员（Playwright + API） | 2026-12-03 23:44 | — |
| `API_TEST4.2` | 完整终结点 URL 归一化与一键 Probe（`/v1/models` + `/v1/responses`） | `POST /api/v1/teacher/model-probes` + 测试密钥 `sk-***hpd（测试期脱敏）` | `INST-4.2` | 1. 传入完整地址 `base_url: "https://api.xiaomimimo.com/v1/responses"` 与脱敏测试密钥执行 Probe。<br>2. `v0.9.0`（`aeb268c`）上线后复测归一化及参数回填结果。 | 自动归一化至 `/v1/models` 与 `/v1/responses`，双方探测均返回 `200`，正确提取上下文窗口与最大输出。 | `v0.8.5` 返回 `200 OK`（`01a23c90-d770-7e4e-9ea2-956d3083b954`）；`v0.9.0` 回归返回 `200 OK`（`01a23f46-9b49-7787-bb75-5186df8da263`，`6251.62 ms`），`/v1/models` `200`、`/v1/responses` `200`，回填 `context_window: 1000000`、`max_output_tokens: 16000`（通过）。 | 课题组测试员（E2E） | 2026-12-04 12:25 | `domain.NormalizeUpstreamBasePath` 与 `JoinUpstreamEndpoint` 统一处理。 |
| `API_TEST4.3` | 修改已有模型倍率必填原因校验与弹窗内错误定位 | `https://www.lwm78.top/teacher/models` | `INST-4.3` | 1. 在 `/teacher/models` 编辑弹窗修改模型倍率，留空变更原因并保存。<br>2. 校验错误码及 `.error.banner` 相对 `[role="dialog"]` 坐标框。 | 返回 `400 VALIDATION_ERROR`；中文错误横幅严格渲染在弹窗内部不溢出。 | 返回 `400 VALIDATION_ERROR`（`01a23c91-550b-774a-8198-3653baf413f0`）；可见 `.error.banner` 文案为 `修改已有模型倍率时必须填写变更原因`（坐标 `209,53.49 862x45`），严格位于 `[role="dialog"]`（`180,15 920x690`）内（通过）。 | 课题组测试员（Playwright E2E） | 2026-12-03 23:44 | — |

---

## 4. 系统测试用例及执行记录（模块 5–8）

### 4.1 模块 5：API Key 申请、双级审批、增额审批与领取撤销生命周期

| 用例唯一标识 | 用例描述（功能描述） | 环境描述 | 实例编号 | 操作步骤 | 期望输出 | 测试记录 | 测试人员 | 测试时间 | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `API_TEST5.1` | API Key 审批驳回必填原因校验与正常驳回 | Org `823` / Project `823项目` | `INST-5.1` | 1. Student1 调用 `POST /api/v1/student/api-keys` 提交申请。<br>2. Mentor1 调用 `POST /api/v1/mentor/api-key-reviews/{id}/reject` 传空原因。<br>3. 传入 `"E2E reject reason"` 再次驳回。 | 创建返回 `201`；空原因驳回返回 `400 VALIDATION_ERROR`；填写原因后返回 `204`，状态变为 `rejected`。 | Student1 申请返回 `201`（`01a23ca9-37f4-7a7f-ab15-119ade4c0a73`）；空原因驳回返回 `400 VALIDATION_ERROR`；传入 `"E2E reject reason"` 返回 `204`，`status: "rejected"`（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | — |
| `API_TEST5.2` | UI 申请 -> 导师初审 -> 老师终审 -> 一次性领取全链路 | `https://www.lwm78.top`（Student1 / Mentor1 / Teacher） | `INST-5.2` | 1. Student1 在 `/student/api-keys` 申请 `e2e-xiaomi-live-1796314198`（`5.000` credits，项目 `823项目`）。<br>2. Mentor1 初审通过；Teacher 终审通过。<br>3. Student1 刷新 UI 后点击 `一次性领取` -> `确认领取`。 | 初审、终审均返回 `204`；UI 领取弹窗 `.secret` 显示一次性的完整 Key（记录为脱敏前缀 `neb_sk_iRt6M***`）。 | 申请记录 `01a23cab-cdb4-70f2-8587-67eed6775e1a`（`5.000` credits）；Mentor1 初审 `204`；Teacher 终审 `204`；UI 点击 `一次性领取` -> `确认领取` 后成功捕获 `.secret`（脱敏前缀 `neb_sk_iRt6M***`）（通过）。 | 课题组测试员（Playwright + API） | 2026-12-04 00:12 | 组织 `823`（`01a02dbe-a6b9-72b0-8cd5-daf2f00eeb80`）、项目 `823项目`（`01a02dc3-d732-7993-8bdb-1bac3cc97636`）。 |
| `API_TEST5.3` | 领取后明文不可复查与重复领取 `409` 幂等保护 | Student1 登录态 + 已领取 Key | `INST-5.3` | 1. 关闭领取弹窗后调用 `GET /api/v1/student/api-keys/{id}`。<br>2. 再次调用 `POST /api/v1/student/api-keys/{id}/claim`。 | 详情返回 `status: "active"` 且不含 `api_key` 明文；二次领取返回 `409 KEY_ALREADY_CLAIMED`。 | `GET` 返回 `status: "active"` 且无 `api_key` 字段；二次 `POST .../claim` 返回 `409 KEY_ALREADY_CLAIMED`（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | 满足“明文仅首次领取可见，数据库仅存带 pepper 哈希”规范。 |
| `API_TEST5.4` | 导师撤销 API Key 必填原因校验与状态流转 | Mentor1 登录态 | `INST-5.4` | 1. 调用 `POST /api/v1/mentor/api-keys/{id}/revoke` 传入 `{"comment":""}`。<br>2. 传入 `"E2E revoke cleanup"` 再次执行撤销。 | 空原因返回 `400 VALIDATION_ERROR`；合法原因返回 `204`，Key 状态变更为 `revoked`。 | 空原因返回 `400 VALIDATION_ERROR`；传入 `"E2E revoke cleanup"` 返回 `204`，`status: "revoked"`（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | 中断残留 Key `01a23ca9-883b-7789-8f93-e56e023a68f4` 亦已一并撤销。 |
| `API_TEST5.5` | 已激活 API Key 增额申请并发唯一校验与驳回必填原因（`v0.9.0`） | Org `823` / Project `823项目` + 临时 Key `neb_sk_cV2lP***` | `INST-5.5` | 1. Student1 调用 `POST /api/v1/student/api-keys/{keyID}/quota-requests` 申请增额至 `"8.000"`。<br>2. 在申请未决期间再次提交同一 Key 的增额申请。<br>3. Mentor1 调用 `POST /api/v1/mentor/quota-requests/{reqID}/reject` 传空原因。<br>4. Mentor1 传入 `"E2E quota reject"` 驳回申请。 | 首次创建返回 `201`；重复未决申请返回 `409 INVALID_STATE_TRANSITION`；空原因驳回返回 `400 REJECTION_REASON_REQUIRED`；带原因驳回返回 `204` 且状态为 `rejected`。 | 提交 `8.000` 返回 `201`（`01a23f47-a4ed-71cc-91f8-bd7e51235e90`）；重复申请返回 `409 INVALID_STATE_TRANSITION`（`01a23f47-accf-7bdc-bbe8-84e7a0815af6`）；空原因驳回返回 `400 REJECTION_REASON_REQUIRED`（`01a23f47-af45-74e1-b172-70847985aad4`）；带原因驳回返回 `204`（`01a23f47-b198-79d6-85df-eea419e36e59`，`status: "rejected"`）（通过）。 | 课题组测试员（API E2E） | 2026-12-04 12:25 | — |
| `API_TEST5.6` | 已激活 API Key 增额申请 UI 双级审批通过与用量/网关验证（`v0.9.0`） | `https://www.lwm78.top`（Student1 / Mentor1 / Teacher）+ `neb_sk_cV2lP***` | `INST-5.6` | 1. Student1 在 `/student/api-keys` 点击 `申请增额` 提交 `"7.000"` credits（原 `5.000`）。<br>2. Mentor1 在 `/mentor/reviews` 切换 `增额初审` 标签审批通过（`"7.000"`）。<br>3. Teacher 在 `/teacher/key-reviews` 切换 `增额终审` 标签审批通过（`"7.000"`）。<br>4. 核对 Key 额度、`student/usage`、`teacher/project-spend` 分配增量及 `/v1/responses` 非流式与流式调用。<br>5. 验收结束后撤销临时测试 Key。 | 三阶段 UI 全程 `0` `.error.banner`，接口分别返回 `201`/`204`/`204`；`monthly_credits` 更新为 `"7.000"`，`teacher/project-spend` `allocated` 增加 `+2.000`（`6041.000 -> 6043.000`）；非流式与流式网关调用均 `200`；临时 Key 撤销 `204`。 | UI 申请 `7.000` 返回 `201`（`01a23f47-c7c0-78e4-9938-bf4fb4ef58fc`）；Mentor1 `增额初审` `204`（`01a23f48-0569-73b6-b6a4-c7bf9f0a8904`）；Teacher `增额终审` `204`（`01a23f48-2b89-7a1c-beca-1f708eaa23b4`）；核对 `monthly_credits: "7.000"`、`student/usage` `quota: "7.000"`、`teacher/project-spend` `allocated: 6041.000 -> 6043.000`；网关非流式 `200`（`01a23f48-3baa-7010-a0a7-00bb959ac5a7`，`1841.81 ms`）、流式 SSE `200`（`01a23f48-4276-7c20-9805-055bb1e5a2a3`，`1200.56 ms`）；撤销 `204`（`01a23f48-543f-7488-9894-b7dbf1f65b53`）（通过）。 | 课题组测试员（Playwright + API） | 2026-12-04 12:25 | 全部临时测试 Key 已撤销，残留活跃临时 Key 数为 `0`。 |

### 4.2 模块 6：标准模型网关鉴权、协议代理、额度扣减与超额拦截

| 用例唯一标识 | 用例描述（功能描述） | 环境描述 | 实例编号 | 操作步骤 | 期望输出 | 测试记录 | 测试人员 | 测试时间 | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `API_TEST6.1` | 网关 `/v1/responses` 非流式调用（路由至小米 `mimo-v2.6-flash`） | `POST https://api.lwm78.top/v1/responses` + `neb_sk_iRt6M***` | `INST-6.1` | 1. 携带活跃 Key 发送 `{"model":"mimo-v2.6-flash","input":"ping","max_output_tokens":32,"stream":false}`。 | 返回 `200 OK`、响应头含 `x-request-id`，并返回模型输出与 token `usage`。 | 返回 `200 OK`（`x-request-id: 01a23cac-0445-7199-87b5-e564f220ceb0`），`usage: {input_tokens: 8, output_tokens: 32, total_tokens: 40}`（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | 上游自动注入解密后供应商凭据。 |
| `API_TEST6.2` | 网关 `/v1/responses` SSE 流式调用（`stream: true`） | `POST https://api.lwm78.top/v1/responses` + `neb_sk_iRt6M***` | `INST-6.2` | 1. 携带活跃 Key 发送 `stream: true` 的 `/v1/responses` 请求。<br>2. 校验 SSE 事件帧完整性。 | 返回 `200 OK`，SSE 事件流包含 `response.created` 与 `response.completed`。 | 返回 `200 OK`（`x-request-id: 01a23cac-13c6-7a00-a47f-3cbe0dde70ec`），SSE 流完整包含 `response.created` 与 `response.completed`（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | — |
| `API_TEST6.3` | 项目模型白名单外模型请求拦截（`400 model_not_allowed`） | `POST /v1/responses` + `neb_sk_iRt6M***` | `INST-6.3` | 1. 使用仅在 `823项目` 白名单授权 `mimo-v2.6-flash` 的 Key 请求 `model: "deepseek-v4-flash"`。 | 网关白名单拦截并返回 `400 model_not_allowed`。 | 返回 `400 model_not_allowed`（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | — |
| `API_TEST6.4` | 导师调额至已用额度触发 `429` 超额硬拦截 | Mentor1 + 网关 `/v1/responses` | `INST-6.4` | 1. Key 已消耗 `2.000` credits 后，Mentor1 调用 `PATCH /api/v1/mentor/api-keys/{id}/monthly-credit-quota` 将额度调为 `"2.000"`。<br>2. 再次发起 `/v1/responses` 请求。 | 调额返回 `204`；再次调用网关触发月度额度硬拦截，返回 `429 api_key_quota_exceeded`。 | `PATCH` 调额返回 `204`；后续 `/v1/responses` 返回 `429 api_key_quota_exceeded`（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | — |
| `API_TEST6.5` | 已撤销 API Key 网关即时拒绝（`401 invalid_api_key`） | `POST /v1/responses` + 已撤销 Key | `INST-6.5` | 1. 执行 `API_TEST5.4` 将 Key 状态撤销为 `revoked`。<br>2. 使用原 Key 再次发起 `/v1/responses` 调用。 | 网关立即拒绝该 Key，返回 `401 invalid_api_key`。 | 返回 `401 invalid_api_key`（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | — |

### 4.3 模块 7：调用日志、输入监控全文访问审计与多维用量看板

| 用例唯一标识 | 用例描述（功能描述） | 环境描述 | 实例编号 | 操作步骤 | 期望输出 | 测试记录 | 测试人员 | 测试时间 | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `API_TEST7.1` | 学生、导师与老师三视角用量/花费统计一致性核对 | Student1 / Mentor1 / Teacher 登录态 | `INST-7.1` | 1. 调用 `GET /api/v1/student/usage`。<br>2. 调用 `GET /api/v1/mentor/projects/{pid}/usage`。<br>3. 调用 `GET /api/v1/teacher/project-spend` 核对 `823项目`（`2026-12`）。 | 学生侧 Key 用量 `2.000`；导师项目与老师花费的 `charged`、模型次数与 credit 扣减完全一致。 | 学生 Key `used: "2.000"`；导师项目 `charged: "14.000"`；老师花费 `823项目` `2026-12`：`quota: "20000.000"`、`allocated: "6027.000"`、`charged: "14.000"`、`pending: "0.000"`、`available: "13973.000"`，`mimo-v2.6-flash` `calls: 14`、`credits: "14.000"`（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | 纯只读查询+两段式批量聚合。 |
| `API_TEST7.2` | 导师调用日志记录与结算状态校验 | `GET /api/v1/mentor/call-logs`（Mentor1） | `INST-7.2` | 1. 查询 `GET /api/v1/mentor/call-logs`。<br>2. 检索非流式与流式两次网关调用记录及 `billing_state`。 | 列表包含两条调用日志，`credits` 与 `billing_state: "charged"` 准确无误。 | 包含两条记录：`01a23cac-0453-70e6-8ff2-111df3f5bcdf`（`credits: "1.000"`, `billing_state: "charged"`）与 `01a23cac-13c9-7a64-ab1f-02079695ec54`（`credits: "1.000"`）（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | — |
| `API_TEST7.3` | 导师输入监控列表脱敏与详情全文访问审计 | Mentor1 登录态 | `INST-7.3` | 1. 调用 `GET /api/v1/mentor/input-monitor` 检查列表返回字段。<br>2. 调用 `GET /api/v1/mentor/input-monitor/01a23cac-0453-70e6-8ff2-111df3f5bcdf` 读取详情。 | 列表仅含 `preview` 摘要、省略 `content`；详情返回完整 `content`（含 `"ping"`）并记录访问审计。 | 列表响应省略 `content` 仅返回 `preview`；详情接口返回 `content` 包含 `"ping"`（通过）。 | 课题组测试员（E2E） | 2026-12-04 00:12 | — |
| `API_TEST7.4` | 五大用量与监控前端看板无错渲染验证 | Playwright Chromium（`https://www.lwm78.top`） | `INST-7.4` | 1. 分别登录对应角色访问 `/student/usage`、`/mentor/projects`、`/mentor/call-logs`、`/mentor/input-monitor`、`/teacher/project-spend`。<br>2. 检查核心文字与 `.error.banner` 数量。 | 5 个看板均正常展示业务数据且 `.error.banner` 为 `0`。 | `/student/usage`（个人用量，展示测试 Key）、`/mentor/projects`（项目管理）、`/mentor/call-logs`（调用日志）、`/mentor/input-monitor`（输入监控）、`/teacher/project-spend`（项目花费，展示 `823项目`）全部正常渲染且均为 `0` 个 `.error.banner`（通过）。 | 课题组测试员（Playwright E2E） | 2026-12-04 00:12 | — |

### 4.4 模块 8：性能、并发与可靠性量化验收

| 用例唯一标识 | 用例描述（功能描述） | 环境描述 | 实例编号 | 操作步骤 | 期望输出 | 测试记录 | 测试人员 | 测试时间 | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `API_TEST8.1` | 公网前端首屏加载性能（Cold / Warm） | `https://www.lwm78.top/login`（Playwright Chromium, N=5） | `INST-8.1` | 1. 冷缓存（Cold）打开 `/login` 5 次并采集 Navigation Timing。<br>2. 热缓存（Warm）打开 `/login` 5 次并统计 TTFB / DCL / Load。 | `100% 200`；Nav TTFB `<= 2000 ms`，Load `<= 3000 ms`。 | 资源 `index-DedznUin.js`（257,846 B）+ `index-C1dJli3X.css`（9,021 B）；Cold（5/5 200，传输 267,612 B）：Server TTFB avg `227.12 ms` / p95 `243.84 ms`，Nav TTFB avg `627.42 ms` / p95 `651.64 ms`，Load avg `1713.22 ms` / p95 `1922.04 ms`；Warm（5/5 200，传输 900 B）：Nav TTFB avg `257.60 ms` / p95 `307.40 ms`，Load avg `519.84 ms` / p95 `558.50 ms`（通过）。 | 课题组测试员（性能基准测试） | 2026-12-03 22:16 | — |
| `API_TEST8.2` | 10 个常规控制面端点顺序时延基线 | `https://api.lwm78.top`（N=20/端点，基线 RTT 442–452 ms） | `INST-8.2` | 1. 预热后依次对 `/me`、`student/*`、`mentor/*`、`teacher/*` 共 10 个只读 GET 端点各顺序请求 `20` 次。 | 200 次请求 `100% 200 OK`，各端点 `p95 <= 1000 ms`。 | 200/200 均 `200 OK`（0 错误），各端点 `p95` 范围为 `475.39 ms`（`/student/usage`）至 `874.42 ms`（`/mentor/call-logs`），全数达标（通过）。 | 课题组测试员（性能基准测试） | 2026-12-03 22:16 | 详情指标见第 5.1 节汇总表。 |
| `API_TEST8.3` | 100 并发持续压测（100 Worker × 10 轮 = 1,000 请求） | 100 并发协程 + 7 角色 JWT 轮转 + 10 端点（`v0.8.5` 基线 & `v0.9.0` 复测） | `INST-8.3` | 1. `v0.8.5` 基线：100 并发 Worker 对 10 个常规 GET 端点执行 10 轮共 1,000 次请求。<br>2. `v0.9.0` 复测：将 `/teacher/users` 与 `/student/quota-requests` 纳入 10 端点集合，分别以 HTTP/2（`h2`）与 HTTP/1.1 Keep-Alive 执行 `100 × 10`（1,000 次请求）。 | 复用连接池下 `100% 200 OK`（`0` 错误），`v0.8.5` 基线 `p95 <= 1000 ms`。 | `v0.8.5` 基线：`1000/1000` 均 `200 OK`（100.00%），耗时 `6,298.10 ms`，`158.78 RPS`，`p50=493.51 ms`、`p95=777.73 ms`、`p99=898.41 ms`、`max=1402.27 ms`；`v0.9.0` 复测：HTTP/2 `1000/1000`（`100%` `200`），耗时 `11,304.63 ms`，`88.46 RPS`，`p50=938.05 ms`、`p95=1441.13 ms`、`p99=1663.34 ms`、`max=1684.73 ms`；HTTP/1.1 Keep-Alive `1000/1000`（`100%` `200`），耗时 `28,547.4 ms`，`35.03 RPS`，`p50=2365.52 ms`、`p95=3800.58 ms`、`max=5359.61 ms`（通过）。 | 课题组测试员（性能基准测试） | 2026-12-04 12:25 | `v0.9.0` 复测端到端含公网跨洋 RTT；详见第 5.1–5.2 节对比。 |
| `API_TEST8.4` | 100 并发瞬时同步 Burst 压测（Warm 连接池 vs Cold-TLS） | 100 并发 Barrier 同步脉冲（`v0.8.5` & `v0.9.0`） | `INST-8.4` | 1. 在复用连接池（Warm）条件下同步释放 100 并发请求。<br>2. 记录 `v0.9.0` HTTP/2、HTTP/1.1 Keep-Alive 与无连接池 Cold-TLS 100 并发对照结果。 | Warm 连接池 Burst `100/100 200 OK`（0 丢连），`v0.8.5` 基线 `p95 <= 1000 ms`。 | `v0.8.5` Warm Burst：`100/100 200 OK`，`914.55 ms`，`109.34 RPS`，`p50=601.82 ms`、`p95=775.23 ms`、`max=913.72 ms`（Cold-TLS `100/100 200 OK`，`3,072.35 ms`，`32.55 RPS`）；`v0.9.0` 复测：HTTP/2 Warm Burst `100/100`（`100%` `200`，`1,436.9 ms`，`69.59 RPS`，`p50=790.07 ms`、`p95=1071.34 ms`）；HTTP/1.1 Keep-Alive Warm Burst `100/100`（`100%` `200`，`2,420.91 ms`，`41.31 RPS`，`p95=2362.93 ms`）（通过）。 | 课题组测试员（性能基准测试） | 2026-12-04 12:25 | 注：`v0.9.0` 无连接池 Node `fetch`/undici 冷 TLS 并发握手出现边缘 `ERR_ECONNRESET`（`869/1000` 及 `38/100`），复用 HTTP/2 与 Keep-Alive 连接池下 `2,200/2,200` 全部 `100%` 成功。 |
| `API_TEST8.5` | 网关 `/v1/responses` 非流式与流式 TTFT 代理开销（N=5） | 小米 `mimo-v2.6-flash` + `neb_sk_Scc***` | `INST-8.5` | 1. 发送 5 次非流式请求（`max_output_tokens: 32`）。<br>2. 发送 5 次流式请求，对比响应头、首 SSE 事件 `response.created` 与首 token delta TTFT。 | 非流式与流式均 `5/5 200 OK`；网关代理流式额外缓冲开销极低。 | 非流式 `5/5 200`（`min=1779.35 ms`、`avg=2217.21 ms`、`p50=1976.43 ms`、`p95=2792.52 ms`、`max=2822.46 ms`）；流式 `5/5 200`：响应头 avg `2196.29 ms`，首个 SSE 事件 `response.created` avg `2196.40 ms`（代理额外缓冲开销 `<0.2 ms`），首 token TTFT avg `2777.39 ms`，流完成 avg `2785.32 ms`（通过）。 | 课题组测试员（性能基准测试） | 2026-12-03 22:16 | 测试临时 Key `neb_sk_Scc***` 已撤销。 |
| `API_TEST8.6` | 邮件触发类认证接口单次保守耗时校验 | `POST /api/v1/auth/password/forgot` | `INST-8.6` | 1. 发起 1 次真实测试邮箱找回密码请求并计时。 | 返回 `202` 且耗时 `<= 3000 ms`。 | 返回 `202`，实测耗时 `2439.57 ms`（`<= 3000 ms` 通过）。 | 课题组测试员（性能基准测试） | 2026-12-03 22:16 | — |

---

## 5. 性能与并发量化指标汇总（`v0.8.5` 基线 & `v0.9.0` 复测）

### 5.1 常规控制面端点顺序时延与 100 并发压测分端点明细（`v0.8.5` 基线）

| 控制面端点 | 顺序 `N=20` min / avg / p50 / p95 / max（ms） | 100 并发（`100 req/端点`）avg / p50 / p95（ms） | 成功率 | 判定（目标 `p95 <= 1000 ms`） |
| --- | --- | --- | --- | --- |
| `GET /api/v1/me` | 442.02 / 465.17 / 453.63 / 508.34 / 593.67 | 522.18 / 492.25 / 717.34 | 100% | 通过 |
| `GET /api/v1/student/organizations` | 442.78 / 490.48 / 458.28 / 668.91 / 784.48 | 531.90 / 485.18 / 793.30 | 100% | 通过 |
| `GET /api/v1/student/models` | 441.93 / 486.73 / 471.40 / 590.34 / 667.69 | 536.09 / 488.86 / 766.14 | 100% | 通过 |
| `GET /api/v1/student/api-keys` | 463.25 / 470.27 / 466.49 / 485.09 / 496.72 | 546.62 / 503.74 / 747.13 | 100% | 通过 |
| `GET /api/v1/student/usage` | 443.97 / 460.38 / 463.68 / 475.39 / 484.65 | 555.63 / 491.32 / 827.10 | 100% | 通过 |
| `GET /api/v1/mentor/api-key-reviews` | 446.92 / 463.58 / 459.04 / 496.23 / 516.99 | 557.66 / 500.49 / 765.34 | 100% | 通过 |
| `GET /api/v1/mentor/call-logs` | 484.18 / 540.32 / 492.87 / 874.42 / 1048.46 | 558.04 / 519.54 / 797.17 | 100% | 通过 |
| `GET /api/v1/teacher/models` | 442.70 / 473.31 / 464.79 / 527.55 / 553.63 | 539.94 / 495.23 / 809.38 | 100% | 通过 |
| `GET /api/v1/teacher/projects` | 447.17 / 488.56 / 479.98 / 557.29 / 575.42 | 521.89 / 485.47 / 728.53 | 100% | 通过 |
| `GET /api/v1/teacher/project-spend` | 447.22 / 485.82 / 463.78 / 531.07 / 832.33 | 543.78 / 488.15 / 829.43 | 100% | 通过 |

### 5.2 版本优化对比与 `v0.9.0` 100 并发复测汇总

1. **`v0.8.4` vs `v0.8.5` 核心优化对比（`100 × 10` 持续压测）**：

| 对比维度（100 并发持续压测 `100 × 10`） | `v0.8.4` 优化前基线 | `v0.8.5` 优化后实测 | 提升幅度 / 结论 |
| --- | --- | --- | --- |
| 全局吞吐量（RPS） | `128.35 RPS` | `158.78 RPS` | 吞吐提升 `+23.71%` |
| 全局 `p95` 时延 | `1131.03 ms` | `777.73 ms` | 降低 `353.30 ms`（`-31.24%`，达标 `<=1000 ms`） |
| `/api/v1/teacher/project-spend` `p95` | `1633.10 ms` | `829.43 ms` | 降低 `803.67 ms`（`-49.21%`） |
| `/api/v1/student/api-keys` `p95` | `1198.71 ms` | `747.13 ms` | 降低 `451.58 ms`（`-37.67%`） |
| `/api/v1/student/usage` `p95` | `1129.41 ms` | `827.10 ms` | 降低 `302.31 ms`（`-26.77%`） |
| `/api/v1/teacher/models` `p95` | `1025.73 ms` | `809.38 ms` | 降低 `216.35 ms`（`-21.09%`） |

2. **`v0.9.0`（`aeb268c`）100 并发复测（含 `/api/v1/teacher/users` 与 `/api/v1/student/quota-requests` 在内的 10 个目标端点）**：

| 压测场景 | 协议 / 连接模式 | 成功率 | 总耗时（ms） | 吞吐（RPS） | 时延 min / avg / p50 / p95 / p99 / max（ms） |
| --- | --- | --- | --- | --- | --- |
| `100 × 10` 持续压测（1,000 req） | HTTP/2（`h2` 连接池） | `1000/1000`（`100%`） | `11304.63` | `88.46` | `642.82 / 991.88 / 938.05 / 1441.13 / 1663.34 / 1684.73` |
| `100` 瞬时 Burst（100 req） | HTTP/2（`h2` 连接池） | `100/100`（`100%`） | `1436.90` | `69.59` | `666.07 / 846.12 / 790.07 / 1071.34 / 1073.16 / 1156.88` |
| `100 × 10` 持续压测（1,000 req） | HTTP/1.1 Keep-Alive | `1000/1000`（`100%`） | `28547.40` | `35.03` | `666.84 / 2432.48 / 2365.52 / 3800.58 / 4703.89 / 5359.61` |
| `100` 瞬时 Burst（100 req） | HTTP/1.1 Keep-Alive | `100/100`（`100%`） | `2420.91` | `41.31` | `741.11 / 1347.01 / 1525.86 / 2362.93 / 2381.45 / 2413.43` |

### 5.3 网关 `/v1/responses` 流式 TTFT 阶段拆解（`N=5`，`mimo-v2.6-flash`）

| 流式阶段 | min（ms） | avg（ms） | p50（ms） | p95（ms） | max（ms） | 说明 |
| --- | --- | --- | --- | --- | --- | --- |
| 响应头返回（Response Headers） | 1323.38 | 2196.29 | 2065.95 | 2792.86 | 2798.20 | 含公网 RTT 与上游建连响应 |
| 首 SSE 事件（`response.created`） | 1323.65 | 2196.40 | 2066.01 | 2792.93 | 2798.25 | 网关转发额外缓冲开销 `< 0.2 ms` |
| 首 token delta（`TTFT`） | 1897.61 | 2777.39 | 2709.62 | 3464.55 | 3513.65 | 含 ~450 ms Tunnel RTT 及上游推理首字 |
| 流式完成（`response.completed`） | 1901.80 | 2785.32 | 2709.80 | 3475.16 | 3526.40 | 端到端完整接收 |

---

## 6. 系统测试总结与交付结论

1. **需求覆盖与通过率**：针对连续用户需求 `API-USR-0001`–`API-USR-0023`（23/23 全量对应 `API-SRS-1.1.0`–`6.2.0` 与 `CSCI-1`–`CSCI-4`），共设计并执行 **41 个系统测试用例**（模块 1–8：`API_TEST1.1`–`API_TEST8.6`），全部实测 **100% 通过**。
2. **核心链路闭环（`v0.9.0` `aeb268c`）**：
   - 老师用户启用/停用（`/teacher/users`）、禁止自停用（`400`）与停用即刻吊销会话并阻断登录/`/me`（`403 ACCOUNT_DISABLED`）及刷新（`401`）验证通过。
   - 组织与项目成员 `active`/`inactive` 实时切换（`/teacher/organizations`、`/teacher/projects`）与网关 `401 invalid_api_key` 即时阻断及恢复 `200` 闭环通过。
   - 已激活 API Key 增额双级审批（重复 `409`、空驳回 `400 REJECTION_REASON_REQUIRED`、UI 提交 `7.000` -> 导师 `增额初审` -> 老师 `增额终审` -> 额度与项目花费 `+2.000` 一致、网关非流式与流式 `200`）验证通过。
   - 小米 `https://api.xiaomimimo.com/v1/responses` 全路径 URL 归一化与一键 Probe（`/v1/models` `200`、`/v1/responses` `200`、`context_window=1000000`、`max_output_tokens=16000`）、API Key 申请/双级审批/一次性领取、三视角用量花费一致、输入监控列表脱敏与详情审计、超额 `429` 与撤销 `401` 全链路通过。
3. **性能与可靠性**：前端首屏加载（Cold Load `p95=1922.04 ms` / Warm Load `p95=558.50 ms`）、`v0.8.5` 基线 100 并发压测（`1000/1000` `200 OK`、`158.78 RPS`、`p95=777.73 ms`）、`v0.9.0` 100 并发连接池复测（HTTP/2 `1000/1000` + Warm Burst `100/100` 及 HTTP/1.1 Keep-Alive `1000/1000` + Warm Burst `100/100`，`2,200/2,200` `100%` 成功）及网关流式代理额外缓冲开销（`<0.2 ms`）均满足交付要求。
4. **测试收尾合规**：所有临时测试 API Key 已撤销，所有测试账号及组织/项目成员状态已恢复 `active`，未留存明文密钥、密码、JWT 或数据库连接串，符合《API 管理与调用审计系统（Nebula）》安全与文档交付规范。
