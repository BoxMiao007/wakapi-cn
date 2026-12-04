# Agent 开发约定(本 fork)

本文件面向在本仓库工作的 AI agent,由 fork 维护者维护,与上游无关。
上游同步合并时,本文件若与上游版本冲突,一律保留本文件版本,不要恢复上游内容。
本 fork 独立开发,对上游只读:只同步上游代码,不向上游推送分支、不提交 PR,也不参与上游贡献流程。

## 项目是什么

Wakapi 是一个极简、自托管、兼容 WakaTime 的编码统计后端。本 fork 在官方 `muety/wakapi` 基础上维护简体中文界面,面向希望自托管编码统计、但不读英文界面的中文用户;统计逻辑与 WakaTime API 兼容性保持与上游一致。

## 汉化原则

- 所有简体中文文案由本 fork 自行翻译,**不复制、不参考任何第三方中文 fork 的译文或代码**。
- 汉化采用**运行期 i18n 层**：上游 `views/` 与 `routes/` 保持原样，词典集中在 `internal/i18n/locales/zh-CN.json`；页面通过 `middlewares.NewLocalizeMiddleware` 翻译渲染后的 HTML/SVG，邮件在发送前翻译正文。新增或修改文案优先改词典，不把中文直接写回上游模板或路由消息；仅在格式化/展示逻辑确有必要时做最小代码改动，并记录在 `docs/decisions.md`。
- 专有名词(如 WakaTime、Wakapi、API、Prometheus)和配置键、环境变量、代码标识符保留原文,不强行翻译。

## 协作模式

- 用户的话按"需求与验收期望"理解,不是技术指令;技术选型、实现、文件组织由 agent 定。
- 方案不唯一且影响后续走向时,给 2~3 个带取舍的选项让用户选;能安全推断的直接做并说明取舍。
- 不问只有程序员才能答的判断题;必须拍板时一次问清并附默认建议。

## 完成定义(每次交付前核对)

1. 验证门通过:
   - 类型检查:`$env:CGO_ENABLED='0'; $pkgs = go list ./... | Where-Object { $_ -notmatch '/scripts$' }; go vet $pkgs`
   - 单元测试:同一 `$pkgs` 下执行 `$env:CGO_ENABLED='0'; go test $pkgs -run ./...`(来自 CI 的等价 PowerShell 写法)
   - Windows 本地已知:`repositories` 包可能因 SQLite 测试库 `TempDir RemoveAll` 清理失败而报错;排除该包复跑,并在交付说明中如实说明,不得把失败写成通过。
2. 功能跑通:用下面的方式启动并自测核心路径;有界面或输出变化,附截图或运行结果。
   ```powershell
   Copy-Item config.default.yml config.yml -ErrorAction SilentlyContinue
   go build -o wakapi.exe main.go
   .\wakapi.exe -config config.yml
   ```
   默认访问 `http://localhost:3000`;需要时先设置 `$env:WAKAPI_PASSWORD_SALT='dev-salt'`。
3. 交付说明讲给不写代码的人:做了什么、怎么看到结果、有什么限制;没完成或没把握的直说。

## 前端调试不干扰用户

前端调试一律后台化、非侵入:headless 浏览器、脚本/日志验证、dev server 后台。不自动开窗口、不抢焦点、不改剪贴板、不弹通知、不模拟键鼠;需要可视化先给截图/日志,确需另开浏览器用独立 profile 并先告知。

## 提交与推送

- 仓库既有约定优先。
- 每个需求验证通过后自动 `git commit`;提交信息用简体中文,写清"做了什么、为什么"。
- 不自动推送;用户明确说"推"时才 `git push origin <分支>`。推送目标始终是 `origin`(自己的 fork),**绝不向 `upstream` 推送**。
- 敏感内容不入库,凭据产物先写进 `.gitignore`。

## 版本与发布

- 版本号沿用本仓库既有方式(`version.txt` 与上游 tag),只在用户明确要发版时改。
- 发布闸门:改版本号、建本地 annotated tag 后**停下等用户批准**,批准后才推 tag、建 Release。

## 知识沉淀(保证新会话能接手)

- 重大技术决策在 `docs/decisions.md` 记一行:日期、决策、为什么、放弃什么。

## 分支模型

- `master` 是集成分支:只接受两类提交——合并上游 `upstream/master`、合并功能分支。全局文档改动(如本文件)可直接提交在集成分支。
- 新功能一律在 `feat/<功能名>` 短命分支上开发,完成后合回集成分支。
- 推送目标始终是 `origin`(自己的 fork),**绝不向 `upstream` 推送**;`upstream` 的推送地址已在本地禁用(`no_push`),只保留 fetch。
- 本 fork 独立开发,不向上游提交 PR,也不按上游贡献流程组织提交。

## 上游同步

- 上游只读:只执行 `fetch` 与 `merge`,不向上游推送分支、不提交 PR、不在上游发起讨论或贡献。
- 节奏:每 1~2 周或上游发版后同步一次,不长期积压。
- **合并前:**
  - 工作区必须干净;有未提交改动先提交或 stash,并向用户说明放到了哪里。
  - 显式 `git fetch upstream`,不用 `git pull`。
  - 先总结 `upstream/master` 新提交,并对照下方「功能清单」的功能说明,标注可能与本 fork 功能范围重叠的改动。
  - 若发现上游历史被重写(上次合并点不再是 `upstream/master` 的祖先),停下向用户确认,不强行合并。
- **合并中:**
  - 冲突逐个解决:先弄清两边意图再融合;本 fork 已有功能不可被丢弃或绕过;禁止为省事整体取单边。
  - 无法确定取舍时停下向用户确认,不猜。
  - 本文件(`AGENTS.md`)冲突一律保留本 fork 版本。
  - `README.md` 顶部的 `vibe-coding-declaration` 与 `vibe-feature-registry` 标记块一律整体保留,其余内容取上游。
  - 合并搞砸可 `git merge --abort` 完整回到合并前状态,已提交的内容不受影响。
- **合并后:**
  - 依赖文件有变更(`go.mod` / `go.sum`)先执行 `go mod download` 再验证;涉及前端资源(`package.json` / `yarn.lock`)时再执行 `npm install`(本机当前未装 yarn)。
  - 验证门:`$env:CGO_ENABLED='0'; $pkgs = go list ./... | Where-Object { $_ -notmatch '/scripts$' }; go vet $pkgs; go test $pkgs -run ./...`。全部通过才算完成。
  - `$env:CGO_ENABLED='0'; $env:GOEXPERIMENT='jsonv2'; go build -ldflags "-s -w" -o wakapi.exe main.go` 是完整打包(慢),只在需要产出二进制时执行,不作为每次同步的验证步骤。
  - 验证门通过后做功能巡检:用 `git diff <上一个 sync 标签>..upstream/master --name-only` 列出本次同步引入的上游改动,对照「功能清单」的功能说明判断波及哪些功能,输出受影响功能报告——判断依据、建议用户在应用里实际验证的点;没有历史标签时以本次合并的 merge-base 为基准。
  - 巡检完成后打标签 `sync/<YYYY-MM-DD>`;是否推送遵循「提交与推送」节策略,只能推 `origin`,绝不推 `upstream`。

## 发布与版本命名

fork 版本号 = 上游版本号 + `-fork.N`(N 为 fork 修改序号,纯同步沿用当前值,首个修改发布从 1 起);基于上游未发布代码的发布标 GitHub Pre-release,版本串加 `-pre.日期`(`-pre.YYYYMMDD`);Release 标题标 `（fork）`/`（upstream）` 区分来源,不进版本串。基于上游最新正式发布且无本 fork 修改时无内容可发,不发。

## 功能清单

本节是功能登记的**唯一事实源**:新功能合入集成分支时在此登记一条(`**功能名** — 一句话说明`),功能下线时移除。agent 需要了解本 fork 有哪些功能时只读本节即可,不要为读功能清单去打开 README(那里只是给人看的镜像)。代码演变见 git 历史(`git log upstream/master..master --no-merges`)。

- **简体中文界面** — 运行期 i18n 层将上游英文界面翻译为简体中文；词典位于 `internal/i18n/locales/zh-CN.json`，上游 `views/`、`routes/` 保持原样。
- **子用户（私有数据空间）** — 主账号下可创建多个子用户，各有独立 API Key 与隔离统计、不能登录且不进排行榜/公开徽章；设置页可增删改与复制 Key，顶栏「数据空间」下拉切换查看，共享同一套库按 `user_id` 隔离。
- **Timekeep 集成数据空间** — 新增 `POST /api/integrations/timekeep/heartbeat`，首个合法心跳把该用户标记为集成数据空间（建议只用一个专用子用户，不按程序建子用户）；其 duration 按 entity（程序名）独立计时，summary 绕过持久化汇总、保留程序明细且总时长为各程序之和；普通 `/api/heartbeat`、普通用户与子用户切换逻辑不变。

`README.md` 顶部的 `vibe-feature-registry` 标记块是本节给人看的镜像:登记/移除功能时,同一个动作里同步更新本节和该标记块,防止两处漂移。

## 降低合并冲突的约定

- 能通过新增文件接入的功能,不修改上游既有文件。
- 汉化改动集中在运行期 i18n 层与 `internal/i18n/locales/zh-CN.json`;上游 `views/`、`routes/` 保持原样,结构变化时按语义融合并保留中文词典。
- 提交信息写清改动意图(做什么、为什么),便于合并冲突时判断取舍。
- 本 fork 内提交信息用简体中文,写清改动意图;本 fork 不向上游提交 PR,上游的贡献约定不适用于本仓库。
