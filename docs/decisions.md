# 决策记录

- 2026-11-30 — 建立 `wakapi-cn` fork 与中文维护框架 — 基于官方 `muety/wakapi` 的 `master` 建立；界面汉化由本 fork 自行翻译，不参考第三方中文分支 — 放弃直接使用现成第三方中文 fork，避免上游落后、来源不清与后续同步风险。
- 2026-11-30 — 汉化改为运行期 i18n 层 — 上游 `views/`、`routes/` 不写入中文；通过 `internal/i18n` + `middlewares.NewLocalizeMiddleware` 翻译渲染后的 HTML/SVG，邮件发送前翻译正文；词典 `internal/i18n/locales/zh-CN.json`。少量日期/时长/类型展示格式仍在代码中，作为数据格式化适配。 — 目标是让频繁同步上游时中文改动与上游模板/路由解耦，避免每次改 UI 都产生冲突。
