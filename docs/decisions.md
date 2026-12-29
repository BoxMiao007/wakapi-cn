# 决策记录

- 2026-12-29 — 同步上游 `2.20.1`（含 AI 心跳归一化迁移 `20261223_normalize_ai_heartbeats`） — 该迁移会改写 `(app, ai coding)` 心跳，上一轮按「只合已发布 tag」策略暂缓，本轮上游正式发版后按计划带上；部署前确保手机数据库已有当日备份并回滚二进制备份保留。 — 未发版代码已正式发布，功能与迁移经过上游发布验证。
- 2026-12-29 — 子用户昵称改用独立校验 `validateSubUserName`，不复用 `models.ValidateUsername` — 上游 2.20.1 将账号名校验收紧为 ASCII 正则（至少 3 字符），但子用户昵称仅用于展示（数据空间下拉），登录用内部 UUID，不能因同步导致中文/短昵称无法创建或重命名；规则保持非空、不含空白、最长 64 字符。 — 放弃跟随账号名规则，会破坏本 fork 中文昵称功能。
- 2026-12-29 — `repositories/key_value_test.go` 补齐 `t.Cleanup` 关闭 SQLite 连接 — 上游新增测试未关闭连接，Windows 下 `t.TempDir` 清理时报文件占用失败；Linux 上不受影响，属测试平台适配。 — 保证 fork 在 Windows 验证门的全量单测可稳定通过。

- 2026-12-28 — 同步只合并上游已发布 tag，不追未发布的 master 尾部提交 — 本次同步目标是 `2.20.0` tag，而非 `upstream/master`（其尾部 16 个未发布提交含 AI 心跳归一化数据迁移）。 — 未发版代码未经正式发布验证，迁移会改写生产心跳数据；待上游发版后下次同步再带上。

- 2026-11-30 — 建立 `wakapi-cn` fork 与中文维护框架 — 基于官方 `muety/wakapi` 的 `master` 建立；界面汉化由本 fork 自行翻译，不参考第三方中文分支 — 放弃直接使用现成第三方中文 fork，避免上游落后、来源不清与后续同步风险。
- 2026-11-30 — 汉化改为运行期 i18n 层 — 上游 `views/`、`routes/` 不写入中文；通过 `internal/i18n` + `middlewares.NewLocalizeMiddleware` 翻译渲染后的 HTML/SVG，邮件发送前翻译正文；词典 `internal/i18n/locales/zh-CN.json`。少量日期/时长/类型展示格式仍在代码中，作为数据格式化适配。 — 目标是让频繁同步上游时中文改动与上游模板/路由解耦，避免每次改 UI 都产生冲突。
- 2026-11-30 — 兼容 WakaTime API Key 的 403 校验 — WakaTime 对 API Key 调用 `GET /users/current` 现在返回 403 和 `API Keys are only for plugins`，Wakapi 原先把所有 4xx 当失败；现识别该特定响应为有效插件 Key（无效 Key 仍为 401），以恢复 WakaTime 集成。 — 上游 API 行为变化，不能靠用户换 Key 解决。
- 2026-12-01 — 动态词典支持多个占位符 — `compilePatterns` 按源文案中占位符类型的出现顺序分配捕获组，译文依次引用 `$1`、`$2`，支持 `%s`、`%d`、`%v` 混用。 — 原实现把所有占位符都替换为 `$1`，由模板变量拼成的多变量文案会错填，例如项目悬停提示。
- 2026-12-01 — fork 独立开发、上游只读 — 保留定期同步上游代码的能力，但不向上游推送分支、不提交 PR；本地把 `upstream` 的推送地址设为 `no_push`，只保留 fetch，防止误操作。 — 放弃向上游贡献与完全脱钩两种做法，既保持修复与安全更新，又确保所有改动只留在本 fork。
- 2026-12-04 — 子用户用「用户行 + parent_id」实现，而非独立实例/独立库/独立端口 — 主账号下可建多个子用户，每个子用户复用 `users` 表一行（`parent_id` 指向主账号、`nickname` 为显示名、独立 `api_key`），数据本就按 `user_id` 隔离，故共享一套库即可；子用户禁止登录、不进排行榜、无公开徽章，删除时显式清理各表数据（SQLite 不强制外键级联）。仪表盘顶部下拉切换通过 `wakapi_subuser` cookie 在 summary/projects 上把 principal 换成所选子用户；活动图/徽章放行「主账号查看自己的子用户」。 — 放弃每用户独立端口/独立数据库文件方案，复杂度与运维成本远高于收益。
- 2026-12-04 — Timekeep 集成模式用 `users.integration_mode` 标记，按 entity（程序名）独立计时 — 新增 `POST /api/integrations/timekeep/heartbeat`（鉴权沿用 API Key，请求体同普通 heartbeat）；首次上报自动把该用户标记为集成数据空间，建议只用一个专用子用户。集成模式下 `DurationService` 为每个 entity 分别维护「上一条心跳 + duration」，按原有 timeout 与跨天规则分段，summary 绕过持久化每日 summary 从 durations 现算并输出按程序（entity）分项，total 为各 entity 之和；普通 `/api/heartbeat` 与普通用户继续使用全局 latest 算法。 — 放弃按程序创建子用户（数量爆炸、无法汇总），也放弃全局改算法（会改变普通用户统计）。
