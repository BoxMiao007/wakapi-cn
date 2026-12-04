# Timekeep 集成数据空间

本 fork 为 Timekeep 提供一个独立的上报端点与「按程序计时」模式。普通 WakaTime / Wakapi 心跳、普通用户统计和现有子用户功能都不受影响。

## 端点

```
POST /api/integrations/timekeep/heartbeat
```

- 鉴权：沿用现有 API Key 中间件，与普通 heartbeat 相同（`Authorization: Basic base64(<api_key>)` 或 `Bearer ...`，也支持 `?api_key=`）。
- 请求体：与 `POST /api/heartbeat` 相同，支持单个对象或数组：

  ```json
  {
    "entity": "notepad.exe",
    "type": "app",
    "category": "Timekeep",
    "project": "Timekeep",
    "branch": "Timekeep",
    "language": "Timekeep",
    "time": 1764816000,
    "is_write": false,
    "machine": "my-pc"
  }
  ```

  `entity`（程序名）和 `time`（Unix 秒）必填；其余字段与普通 heartbeat 一致。
- 响应：与普通 heartbeat 相同。全部插入成功返回 `201`，整体格式错误返回 `400`。
- 该端点不会转发到 WakaTime（这是 Timekeep 私有的数据空间，不是 WakaTime relay）。

## 集成模式

- 某个用户（建议：一个专用的子用户，作为唯一的 Timekeep 数据空间）第一次通过该端点上报时，会被自动标记为集成数据空间，字段为 `users.integration_mode`。
- 集成数据空间内，duration 按 entity（程序名）分别计算：
  - 每个程序各自维护「上一条心跳」和累计 duration，不使用全局 latest；
  - 同一程序相邻心跳按该用户的 `heartbeats_timeout`（默认 10 分钟）累加；
  - 超过 timeout 或跨自然日时重新分段。
- 集成数据空间的 summary 在 `Retrieve` 时绕过持久化的每日 summary，始终从 durations 现算，并包含 `entities`（按程序）分项；总时长等于各程序 duration 之和。多个程序并行运行时，总时长可能大于实际流逝时间，这是按程序累加的预期结果。`Aliased` 的请求级缓存仍按原有逻辑工作。
- 普通用户仍使用原有的全局 latest 算法；普通 `/api/heartbeat` 不会触发集成模式。

## 使用建议与限制

- **设置 → 集成**页有独立的 Timekeep 卡片：显示当前状态、上报端点和已标记为集成数据空间的子用户（及其 API 密钥复制按钮）。未配置时会引导前往「子用户」页创建专用子用户。
- 请使用**新建的专用子用户**（设置 → 子用户 → 创建，复制其 API Key 填入 Timekeep）。同一个子用户就是唯一的 Timekeep 数据空间，不要按程序创建多个子用户。
- 不要把已有普通数据的用户切换到集成模式：历史 durations 不会自动回算，需要在该用户设置页执行「重新生成汇总」（regenerate summaries）后才会统一为按程序计时。
- 集成模式下 summary 不使用持久化的每日 summary（但 `Aliased` 缓存仍生效），因此没有历史持久化 summary 的捷径；数据量通常不大，开销可接受。
