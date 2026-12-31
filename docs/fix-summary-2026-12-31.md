# 代码审查整改记录（2026-12-31）

对应审查报告：`docs/code-review-2026-12-31.md`（基线 `5f824e3`）。

## 已修复

### 安全

| 编号 | 问题 | 处理 |
| --- | --- | --- |
| S1 | 未认证请求写放大 `compat_misses` | `recordMiss` 仅记录已认证请求；改为固定 worker + 有界队列（256，满则丢弃）；每 100 条清理到最新 2000 条；不再每请求起 goroutine。新增测试覆盖匿名不写入、已认证可写入。 |
| S2 | 登录无限流 / bcrypt CPU DoS / 用户名枚举 | 新增 `failureLimiter`：单用户名 5 分钟 10 次失败、单 IP 5 分钟 30 次失败后返回 429 + `Retry-After`；bcrypt 计算并发信号量 4；`/Users/Public` 单 IP 每分钟 120 次限流；密码策略提升为至少 8 个字符且 ≤72 字节（创建/改密/CLI 统一）。 |
| S3 | 合集全局可写 | `store.Collection` 增加 `CreatedBy`；重命名、增删成员、删除仅允许创建者或管理员，其他登录用户返回 403。新增所有权测试。 |
| S4 | 安全响应头 / Token 暴露面 | 全站响应加 `CSP`、`X-Content-Type-Options`、`X-Frame-Options: DENY`、`Referrer-Policy: same-origin`、`Permissions-Policy`；WebSocket 校验 Origin（允许无 Origin 的原生客户端或同 host）；移除登录 URL query 传密码；数据目录 0700、日志文件 0600；HTTP 服务增加 `ReadTimeout`/`WriteTimeout`。 |
| S5 | 内部错误透传 | 所有 500 默认改为 `writeInternalError`：服务端记录详细错误，客户端只得到 `internal server error`（NFO 写入失败仍保留明确 `WriteFailed` 供管理员排查）。 |
| S6 | 其他 | 见上；Token 默认 TTL 保持 365 天以兼容长期 Emby 客户端会话，后续可通过配置调整。 |

### 正确性与数据安全

| 编号 | 问题 | 处理 |
| --- | --- | --- |
| C1 | 优雅关闭未等待 | `main` 收到信号后先 `Shutdown` 等待在途请求，再取消/等待扫描协程（新增 `Scanner.Stop/Wait`），随后才关闭 DB/日志；`ListenAndServe` 放入单独 channel 管理。 |
| C2 | 写队列忽略 ctx、panic 不恢复 | `writeReq` 携带调用方 ctx；写单协程按请求 ctx 执行；panic 被 recover 并回滚当前事务（避免泄漏唯一连接），返回错误后继续处理后续写入；`ExecWrite` 统一走 `WriteCtx`。新增 panic 恢复与取消不提交测试。 |
| C3 | 元数据编辑后 NFO 状态不同步 | Schema v3 新增 `movies.nfo_dirty`（迁移兼容 v1/v2）；`PATCH /EmbyNext/Items/{id}` 置 1，扫描重读/写 NFO 后清 0；元数据接口返回 `nfoDirty`，管理端显示「NFO 待写回」标记。 |
| C4 | 写 NFO 覆盖无备份 | `WriteNFOFile` 替换前将旧文件保存为 `<原名>.bak`（如 `Movie.NFO.bak`），失败则不继续覆盖；无原文件时不创建备份。更新单测。 |
| C5 | 图片缓存并发淘汰竞争 | 新增 `Cache.GetOpen` 在缓存锁内打开文件句柄，HTTP 处理器直接使用打开的句柄；`evictIfNeeded`/`Clear` 删除文件持锁，避免路径已返回文件已被删的偶发 404；`If-None-Match` 改为精确 ETag 比较。 |
| C6 | 细节 | 空 provider key 防御；合并演员死读取清理；`ExecWrite` 上下文统一；`last_seen_at` 写入迁出请求路径（见性能）。 |

### 性能

| 编号 | 问题 | 处理 |
| --- | --- | --- |
| B1 | Facets 全表扫描 | 新增 60 秒 TTL 的 facet 快照缓存（genres/tags/years），扫描、元数据 PATCH、演员/合集变更、facet 重命名/删除后立即失效；`/EmbyNext/Facets` 与 `/Genres` 共享缓存。 |
| B2 | 重复检测 3×全表 + 每组 N+1 | 三类检测合并为分组窗口查询（`COUNT(*) OVER()` 一次取总数）+ 单条窗口函数明细查询（每组最多 20 条），查询数由最多约 300 条降至 6 条；增加 30 秒结果缓存与失效。 |
| B3 | 状态轮询全量 WalkDir | 图片缓存大小/文件数改为内存计数（启动时统计一次，新增/淘汰/清空/调整上限时更新）；`GlobalStats` 8 条 COUNT 合并为单条 SQL；新增缺失海报/缺失 NFO/分段资源部分索引；概览与扫描页轮询间隔 2.5s → 5s。 |
| B6 | 写队列阻塞 | `last_seen_at` 改为内存节流 + 写协程每 30 秒批量落库；设置更新改为单事务 `SetSettings`；合集批量加入改为单条 `INSERT...SELECT`、移除改为单条 `DELETE...IN`；WS 每次写循环改用轻量 `TokenActive`（仅查 token 状态，不联表、不写时间戳）。 |
| B7 | 缓存淘汰 O(N) | 缓存统计不再 WalkDir；淘汰按 90% 低水位批量删除；新文件与淘汰均在锁内协调。 |
| B8 | 扫描正则重复编译 | `fallbackCodeRe`/`codeTokenRe`/`datePrefixRe` 预编译；`stripCode` 改为字符串前缀匹配，不再逐文件编译正则。 |
| B10 | 静态资源无压缩/缓存短 | `/static/assets/*` 改为 `max-age=31536000, immutable`；嵌入 JS/CSS/SVG/JSON 等按需 gzip（结果内存缓存，`Vary: Accept-Encoding`，Range 请求跳过）。新增测试校验 gzip 解压一致与缓存头。 |

### 前端

- 新增 `web/src/utils/labels.js`：统一 `versionLabel` / `resourceLabel` / `resourceStatusLabel` / `personKindLabel` / `scanStatusLabel` / `pager`，替换 `AdminFiles`、`AdminDuplicates`、`AdminPeople`、`PeopleView` 及 4 个后台表格中的重复实现。
- 新增 `web/src/utils/metadata.js`：将 `AdminMetadata` 的差量 PATCH 校验提取为纯函数 `buildMetadataPatch`，补充 5 个 Vitest 用例（未修改、清空数值语义、去重与人员重建、范围校验、工具函数）。
- `AdminResources.vue` 迁移到 `/EmbyNext/Admin/Resources`：展示番号/版本/资源/文件/大小/异常/缺海报/缺 NFO/媒体库，支持按资源/文件/异常排序。
- 元数据编辑抽屉新增「NFO 待写回」提示，写 NFO 成功后清除；账号管理新增密码至少 8 位前端校验。
- `media.css` 为海报卡片、列表行、演员卡增加 `content-visibility: auto` 与 `contain-intrinsic-size`，降低长列表离屏渲染成本；清理 `admin.css` 死样式（规划中徽章/占位页/重复 `.ad-mt`）。

## 部分完成 / 后续项

- **B4 搜索仍基于 `%LIKE%`/`instr`**：未引入 FTS5（涉及中文分词、迁移与搜索语义兼容，风险较高），后续可单独评估。
- **B5 后台分页仍为 OFFSET**：`Admin Resources/Files/People` 未改为 keyset；`AdminResources.vue` 已迁至新接口。
- **B9 前端未实现完整虚拟列表**：已用 `content-visibility` 降低离屏渲染成本，但 `MovieBrowser`/`PeopleView` 仍在内存中累积数据与 DOM；批量收藏/已看仍逐条请求（4 并发）。
- **B6 长事务**：facet 全局重命名仍为单事务原子更新（保证一致性），超大库上会短暂占用唯一写者；扫描首次入库仍是每片多语句。
- **B10 日志接口**：仍读取末尾 2MiB 后过滤，未改为反向读取；`Fields=People` 列表仍为逐行查询。
- **安全增强遗留**：token 仍明文存 SQLite（可改为摘要存储）；默认 TTL 365 天未调整；管理操作审计日志表未实现；历史库根默认保留（需显式管理入口）。
