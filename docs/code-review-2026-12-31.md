# EmbyNext 代码审查报告

- 审查基线：`main` 分支 `5f824e3`（只读审查，未修改任何业务代码）
- 审查范围：`internal/`、`cmd/` 全部 Go 源码、`web/src` 全部 Vue/JS/CSS、测试与构建配置（约 1.4 万行 Go + 约 1.1 万行前端源码）
- 方法：静态通读 + 关键路径数据流/权限核对 + 对照此前真实服务与无头浏览器验收结果

## 总评

| 维度 | 评价 | 要点 |
| --- | --- | --- |
| 安全 | 中等偏上，有明确需修项 | SQL 全部参数化、管理接口统一鉴权、bcrypt 常量时间；但存在未认证写放大、登录无限流、合集全局可写、缺少安全响应头与 token 暴露面偏大 |
| 性能 | 中等 | `Items` 已用好 keyset 分页与二级索引；但 Facets/重复检测/状态轮询存在全表扫描与 N+1，前端无虚拟列表 |
| 正确性/健壮性 | 良好，有 2 个确定性缺陷 | 优雅关闭未等待、写队列忽略请求 ctx 且无 panic 恢复 |
| 结构优雅度 | 中上，后期需拆分与收口 | 分层清晰（store/scanner/emby/webui），但大文件与多处重复实现已开始累积 |
| 重复代码 | 存在明显重复 | 前端 4 处重复文案映射/分页骨架，后端人物读取三套实现，资源统计多套口径，`AdminResources.vue` 未迁移到新接口 |

---

## 一、安全漏洞与风险

### S1（高）未认证请求可放大写入 `compat_misses`，可打满写队列/磁盘

- 证据：`internal/emby/extensions.go:529-538`（`handleNotImplemented`/`handleUnmatched`）→ `internal/emby/server.go:239-265`（`recordMiss` 里 `go func() { db.Write(INSERT compat_misses...) }`）。
- 路径：任意未认证请求 `GET /emby/<随机路径>` 或未实现的播放接口都会命中 `handleUnmatched`/`handleNotImplemented`，每个请求启动一个 goroutine 排队进入唯一的写事务协程；`compat_misses` 没有行数上限、没有清理/归档、没有去重限流。`/emby` 前缀可绕过 API 前缀白名单。
- 影响：并发请求下 goroutine 与写队列（容量 128）迅速堆积，磁盘与 SQLite 单写者被占满，登录、收藏、扫描全部排队；可造成拒绝服务与磁盘写满。
- 建议：只对已认证请求记录（或按客户端/路径模板做有界采样，如每模板每分钟 N 条）；使用固定 worker + 有界队列 + 丢弃策略；`compat_misses` 加保留行数/时间清理；`handleUnmatched`/`handleNotImplemented` 不读取 body 时无需额外处理。

### S2（高）登录无速率限制，bcrypt 同步计算可被用来耗尽 CPU；`/Users/Public` 可无鉴权枚举用户名

- 证据：`internal/emby/auth.go:103-145`（登录每次执行 bcrypt，无 IP/用户名限流、无失败计数/锁定）；`store/users.go:152-176`（未知用户也跑一次 dummy bcrypt，但无法阻止并发 CPU 消耗）；`internal/emby/auth.go:53-64`（`GET /Users/Public` 无鉴权返回全部用户名）。
- 影响：撞库 + CPU DoS（`bcrypt.DefaultCost = 10` 在并发下是明显 CPU 放大）；用户名枚举降低撞库成本。
- 建议：登录按 IP + 用户名做令牌桶/滑动窗口与指数退避（例如每分钟 10 次、失败 5 次后延迟）；限制并发 bcrypt（信号量）；`/Users/Public` 增加配置开关或限流（保持 Emby 兼容的前提下）；考虑可选 2FA/首登改密，不改变现状 API 结构。

### S3（中高，需确认权限模型）合集是全局资源，但任何登录用户都可修改/删除

- 证据：`internal/emby/handlers_collections.go:164-290` 中创建、重命名、增删成员、删除合集全部只调用 `requireAuth`；`collections.created_by` 字段存在但未参与校验（`store/collections.go`）。
- 影响：普通账号可以删除/篡改管理员或其他成员创建的合集、批量改成员。若产品预期是“家庭共享片单可自由编辑”，需要明确；否则属于越权。前端普通用户也直接暴露了合集管理按钮。
- 建议：至少重命名/删除/增删成员校验 `auth.User.IsAdmin || c.CreatedBy == auth.User.ID`；或在 README 明确这是家庭共享语义并提供“只读成员”角色。

### S4（中）Web 安全基线不足：无安全响应头、token 暴露面偏大

- 证据：
  - `internal/emby/server.go` 与 `internal/webui/webui.go` 未设置 `Content-Security-Policy`、`X-Content-Type-Options`、`X-Frame-Options`、`Referrer-Policy`、`Permissions-Policy`。
  - `web/src/api/client.js` 将 token 存 `localStorage`（`TOKEN_KEY`），且 `imageURL` 把 `api_key` 拼进图片 URL；WebSocket URL 同样带 `api_key`（`web/src/api/client.js:118-158`）；后端 `tokenFromRequest` 支持 `api_key/X-Emby-Token/Token` 查询参数（`internal/emby/server.go:341-366`）。
  - 默认 token 有效期 365 天（`internal/config/config.go:54`），无刷新/轮换机制。
  - `/System/Info/Public` 返回的 `LocalAddress` 信任 `X-Forwarded-Host`/`X-Forwarded-Proto`（`internal/emby/system.go:131-151`）。
- 影响：一旦出现 XSS 即可直接取走长期 token；token 出现在图片 URL 中可能进入浏览器历史、Referer、反向代理访问日志；缺少 CSP 会让 XSS 防护少一层；Host 头反射在错误配置的反向代理下会污染返回地址。
- 建议：统一中间件加安全头（CSP 可按 Vue 无内联脚本构建收紧，`Referrer-Policy: no-referrer` 或 `same-origin`，`X-Content-Type-Options: nosniff`，`frame-ancestors 'none'`）；缩短默认 TTL 并提供滑动续期/主动吊销全部会话入口；图片接口除兼容 `api_key` 外支持短时效签名或 HttpOnly Cookie；反向代理场景仅信任显式配置的 `X-Forwarded-*`（或增加 `trusted_proxies` 配置）。

### S5（中）内部错误信息直接返回客户端

- 证据：大量处理器直接 `writeError(..., err.Error())`，如 `auth.go:115/422`、`extensions.go` 多个 `InternalError`、`admin_media.go`、`admin_system.go`、`handlers_collections.go`。数据库/文件系统错误信息（SQL、路径）会暴露给调用方。
- 建议：对外统一 `InternalError` 固定文案 + `requestId`，详细错误只写日志（可加 `s.log.Error`）。

### S6（低~中）其他安全细节

- 密码策略只校验“非空且 ≤72 字节”（`store/users.go:49/112`；`auth.go:466-489`），后台创建/重置可设置 `1` 位密码；建议至少 8 位 + 禁止与用户名相同。
- `parseLoginPayload` 允许把 `Username/Pw` 放在 URL query（`auth.go:179-184`，为兼容保留可理解），建议文档明示并仅在必要时启用。
- WebSocket `CheckOrigin` 恒为 `true`（`internal/emby/ws.go:128`）；建议允许无 Origin（原生客户端）或同源，其余拒绝。
- 数据目录创建权限 `0755`、日志文件 `0644`（`config.go:180-187`、`main.go:75`）；SQLite 文件默认也受 umask 影响，包含密码哈希与有效 token。建议数据目录/DB/日志收紧为 `0700/0600`。
- token 在 SQLite 中明文存储（`tokens.token` 主键），DB 泄露即可直接冒充；可存 SHA-256 摘要。非必须但属于低成本加固。
- 管理端修改元数据、NFO 落盘、重置密码、删除用户、修改设置均无审计日志；建议增加轻量 `audit_log` 表（操作者、动作、目标、时间、结果），便于事后追溯。

### 安全方面做得好的地方

- 全部 SQL 使用参数绑定，动态排序字段与 facet 列均经白名单/固定映射（`items.go`、`admin_media.go`、`admin_metadata.go`），未发现 SQL 注入。
- 所有 `/EmbyNext/Admin/*` 均调用 `requireAdmin`；用户路径接口经 `authorizeUserPath`/`effectiveUser` 校验本人或管理员；收藏/已看按用户隔离。
- 密码 bcrypt，token 32 字节随机；改密、删号、注销会吊销 token 并断开对应 WebSocket。
- 图片接口要求鉴权；NFO 写入路径来自数据库而非请求参数；NFO XML 使用 `encoding/xml` 转义；前端用户内容均由 Vue 模板转义（唯一的 `v-html` 在 `AppIcon.vue`，内容为静态图标表）。

---

## 二、性能瓶颈

### B1（高）Facets / 标签页 / 演员页每次请求做多次全表扫描

- 证据：`internal/emby/admin_media.go:79-142`（`collectFacetCounts` 把整列 `genres` 再扫一遍、`tags` 再扫一遍，在 Go 里切分聚合）；`GET /EmbyNext/Facets`（同文件 208-243）每次同时执行：2 次全表字符串扫描 + 年份 `GROUP BY` + 演员 `COUNT(*)` + 演员分页（含相关子查询）。前端 `TagsView.vue`、`PeopleView.vue`、`AdminPeople.vue:171` 每次进入页面都会触发；`/Genres` 又单独扫一次。
- 影响：10 万部影片时每次打开标签/演员/后台演员标签页都是数百毫秒~秒级全表扫描，且无法走索引；并发几个用户会同时压 SQLite 读连接。
- 建议：维护派生表（`movie_genres(movie_id, genre)`、`movie_tags`、`movie_years` 或 `facet_counts`），在扫描入库与元数据改写时增量更新；或至少按“数据版本号”做内存缓存（扫描/元数据/类型重命名后失效）；`/Genres` 与 `/Facets` 复用同一缓存。

### B2（高）重复检测接口：3 段全表 GROUP BY + 每组 N+1 查询

- 证据：`internal/emby/admin_media.go:695-890`。`duplicateCodeGroups`/`duplicateTitleGroups`/`duplicateFileGroups` 各自先 `COUNT(*)` 子查询再 `GROUP BY` 取 Top N，然后对每个分组再发一条明细查询（最多 `Limit` × 3 组 = 最多 300 条查询，默认 20 组也有 60 条），且 `lower(code)`/`lower(trim(title))` 表达式无法利用现有索引。
- 建议：一次加载或单条 CTE/临时表完成；分组明细用 `IN`/窗口函数一次取回；结果按数据版本缓存（重复检测是只读分析，允许短时缓存）；限制最大分组数并改为异步任务更佳。

### B3（高）管理概览轮询代价大：每 2.5 秒做一次缓存目录全量 `WalkDir` + 多次全表 COUNT

- 证据：`internal/emby/extensions.go:225-276`（`handleAdminStatus` 调 `s.img.Stats()` 与 `GlobalStats()` 8 条 COUNT、`ListScanRuns`、`compat_misses` COUNT）；`internal/images/cache.go:289-295`（`Stats` 对整个缓存目录 `os.ReadDir/WalkDir` 计数）；`web/src/views/admin/AdminOverview.vue:70-72` 在扫描期间每 2500ms 轮询一次；`AdminSettings`/`AdminStorage` 也各调一次 `Stats`。
- 影响：缓存文件几千~几万时，轮询期间管理器 CPU/磁盘 IO 持续升高，与扫描抢磁盘。
- 建议：缓存维护内存计数（启动时统计一次，新增/淘汰/清空/SetLimit 时原子更新）；`GlobalStats` 用单条 SQL 汇总或缓存统计；扫描进度可改 SSE/WebSocket，或把轮询周期放宽到 5~10s。

### B4（中高）搜索与过滤依赖前置通配 `LIKE '%x%'` 与 `instr()` 全表扫描

- 证据：`internal/emby/items.go:480-524`（SearchTerm 对 title/original_title/code/nfo_num/tags + 演员子查询 6 处 LIKE；Genres 用 `instr`）；`admin_media.go:321-324`（Resources Q 5 处 LIKE + 演员 EXISTS）、`515-519`（Files Q 4 处 LIKE）；`admin_metadata.go:848+`（facet 重命名 `instr` 扫描）。此前 7 万条基准搜索约 0.6s；10 万条线性增长，且后台页面 300ms 防抖输入会连续触发。
- 建议：引入 FTS5 trigram（中文二元/三元分词）或维护归一化搜索列；前端搜索防抖提高到 400~500ms 并在输入期间不并发旧请求；后台 `Q` 空时避免全表 `COUNT(*)` 之外的额外演员 EXISTS。

### B5（中高）后台分页使用 OFFSET + 相关子查询；`AdminResources.vue` 仍走旧 `Items` 接口

- 证据：`admin_media.go:293-302`（`adminResourceSelect` 6 个相关子查询统计 versions/resources/anomalies/files/bytes）；`handleAdminResources` 使用 `LIMIT ? OFFSET ?` 且按计算列排序；`handleAdminFiles` 同样 OFFSET + 4 表 JOIN 的 `COUNT(*)`（524-585）；`queryPeople`（144-205）按 `movie_count` 排序时需先算全部人的子查询；前端 `web/src/views/admin/AdminResources.vue:56` 调用 `/Users/{uid}/Items`（旧 DTO），没有使用已存在的 `/EmbyNext/Admin/Resources`（`AdminMetadata.vue` 用了）。
- 建议：后台分页统一改为 keyset（可复用 `items.go` 的游标方案）；`AdminResources` 页面迁移到 `/EmbyNext/Admin/Resources`，获得缺海报/缺 NFO/异常筛选与资源计数，同时删除旧路径的重复逻辑；或保留旧接口仅做兼容层。

### B6（中高）单写者队列 + 长事务 + 鉴权路径同步写放大，容易互相阻塞

- 证据：
  - `internal/store/users.go:203-238`：`ValidateToken` 在每次请求鉴权时读 tokens+users；`last_seen_at` 超过 5 分钟就在请求路径里同步 `Write`（首次请求必写）。WS 写循环每条消息/30 秒心跳都调用 `ValidateToken`（`ws.go:186-201`）。
  - `store/db.go:94-141` 单写协程；长写事务包括：facet 全局重命名逐行更新整库（`admin_metadata.go:848-902`）、合集批量成员逐条查询/插入（`store/collections.go:90-200`）、扫描批次 300 部逐部多语句（`scanner.go:745-1030`）、元数据 PATCH 人员整表重建（`admin_metadata.go:405-465`）。
  - 冒烟测试时曾观察到：写入 NFO 触发重扫后，紧随其后的登录 POST + 元数据 GET 耗时异常（约 1 分钟）后才返回；尚不能确认是 bcrypt、写队列阻塞还是其他原因，建议做专项负载复现。
- 建议：`last_seen_at` 改为内存节流 + 后台批量落库；写入一律支持 ctx 取消并控制事务粒度（如 facet 重命名分页/分批、合集成员用一条 `INSERT ... SELECT`）；监控写队列长度；扫描批次与元数据编辑避免长时间占用唯一写者。

### B7（中）镜像缓存统计与淘汰是 O(N) 文件系统操作

- 证据：`internal/images/cache.go:237-285` `evictIfNeeded` 每次超限都 `WalkDir` 整个缓存目录 + 全量排序，然后逐个删除；`Stats`（289-295）每次全量 WalkDir；`Clear`（304-323）串行清空。
- 影响：缓存文件多时每次生成新缩略图都可能触发一次全目录扫描（限额设小或缓存临界时尤其明显）。
- 建议：内存维护 LRU 顺序（或访问时间索引）；淘汰时一次降到 90% 水位批量删除，避免每张图都全量 Walk；`Stats` 用内存计数 + 仅启动时核对一次。

### B8（中）扫描器与图片相关

- 扫描器 `NormalizeCode/ExtractCode/stripCode` 在每次调用内部 `regexp.MustCompile`（`internal/scanner/parse.go:64-130`），10 万文件全量扫描会重复编译正则，应提为包级变量或预编译表。
- 每部影片在 `applyMovie` 内多次查询 versions/resources/media_files 并逐条清理/写入（`scanner.go:745-1030`）；人员缓存只在单批次内有效，批次间重复查询；首次 10 万入库的 SQL 语句数会很可观，建议批量预取与跨批次人员缓存。
- `discoverLibrary` 每次扫描仍完整 `ReadDir` 整个目录树（仅跳过已变更目录的 DB 写入），10 万目录在 NAS 上耗时主要在遍历；可接受，但需明确这是“全量遍历 + 增量入库”，不要对外宣称扫描只读变化目录。
- 全量 `WalkDir` 期间签名对每个无关文件（非隐藏）只记名字；新增/删除无关文件也会改变签名触发该目录重新入库（`scanner.go:467-480`），会造成不必要 re-index，可考虑忽略常见无关扩展。

### B9（中）前端：无虚拟列表，无限滚动累积全部 DOM；批量操作逐条请求

- 证据：`web/src/components/media/MovieBrowser.vue:146`（每页 `state.items.push(...list)`）、`:512/:522` 直接 `v-for="item in state.items"` 渲染全部已加载卡片/行；`web/src/views/media/PeopleView.vue:49/151` 同理；`applyBulk`（`MovieBrowser.vue:300-335`）对每个选中项单独发请求（并发 4），无批量 API。
- 影响：10 万级库中用户持续下滑时 DOM 节点与 Vue 响应式对象线性增长，滚动、选择模式、图片解码压力持续上升；全选/批量操作会产生数百个 HTTP 请求。当前“服务端 60/页 + IntersectionObserver + AbortController”是正确的起点，但缺少窗口化（virtual grid/windowing）或“加载上限 + 继续分页”策略。
- 建议：实现虚拟网格（固定行高/列数，只渲染可视区 ±1 屏）；或至少限制内存中最多保留 500~1000 条并回退为分页/加载更多按钮；后端提供批量收藏/已看接口（如 `POST /Users/{id}/UserData/Batch`）或限制单次批量上限；`user-data` 事件在批量操作期间合并刷新，避免每个事件触发一次 `reload()`（`MovieBrowser.vue:343-360`）。

### B10（低~中）其他性能点

- 静态资源未压缩且缓存策略偏保守：`webui.go:27-33` 对 `/static/*` 统一 `Cache-Control: public, max-age=300`（Vite 产物是内容哈希，应该 `immutable, max-age=31536000`），且 Go 直接提供原始 JS/CSS（约 500KB 未压缩），建议 gzip/br 或预压缩文件 + 正确的 immutable 缓存，能明显改善首次后台加载。
- `handleAdminLogs`（`admin_system.go:356-460`）每次读取最多 2MiB 日志进内存并 `strings.Split` 全量扫描，前端 5s 自动刷新时重复执行；改为从文件尾反向读取直到收集到 `tail` 条匹配行即可。
- 列表请求带 `Fields=People` 时 `serveMovieList` 对每行调用一次 `loadPeople`（`handlers_items.go:150-160`），属于 N+1；可批量查 `movie_people`。
- `/EmbyNext/Admin/Status` 一次合并了 8 条 COUNT + 目录遍历，建议拆分轻量状态与详细诊断。

---

## 三、正确性与健壮性缺陷

### C1（高）优雅关闭没有等待 `Shutdown` 完成，可能带着进行中的请求关闭 DB

- 证据：`cmd/emby-next/main.go:155-182`。收到信号后 `go func(){ httpSrv.Shutdown(ctx) }()`；`ListenAndServe` 在 Shutdown 开始时立刻返回 `ErrServerClosed`，`runServe` 随即返回，`defer db.Close()` / `closeLog()` 在活跃请求尚未结束时就执行，随后 `os.Exit` 直接终止进程。
- 影响：正在写入元数据/收藏/扫描的请求可能半途中止或遇到已关闭的 DB；日志尾部可能被截断。
- 建议：用 `shutdownDone := make(chan struct{})`，信号协程里 `Shutdown` 完成后关闭该 channel，`main` 在 `ListenAndServe` 返回后等待 `shutdownDone`（带超时）再关闭 DB；或把 `ListenAndServe` 与信号等待放同一控制流。

### C2（高）单写者队列：忽略请求上下文、panic 不恢复、“返回失败但已提交”

- 证据：`internal/store/db.go:94-141`：`writerLoop` 用 `context.Background()` 执行 `req.fn`，未把调用方 ctx 传入；`WriteCtx` 在等待 `done` 时若 `ctx.Done()` 先返回，调用方收到错误，但写事务仍会执行并提交；`writerLoop` 没有 `recover()`，任何写回调 panic 会使唯一写协程永久退出，后续所有写（登录、收藏、扫描）无限阻塞。`ExecWrite`（`schema.go:266-271`）还混用了 `Write` 与外部 ctx 的 `tx.ExecContext`。
- 建议：`writeReq` 带 ctx 并让 `writerLoop` 使用它（或明确记录“已取消但已执行”的语义）；`WriteCtx` 等待阶段保留请求结果语义，至少日志记录；`writerLoop` 用 `recover` 保护并把 panic 作为错误返回给调用方后继续循环；`ExecWrite` 统一走 `WriteCtx`。

### C3（中）编辑元数据后 `has_nfo` 不同步，UI 状态可能与磁盘不一致

- 证据：`PATCH /EmbyNext/Items/{id}`（`admin_metadata.go:326-480`）只更新 movies 表字段，不改 `has_nfo`；`loadAdminMetadata` 单独用 `SELECT has_nfo`（`admin_metadata.go:84-86`）。编辑已有 NFO 的影片后，元数据页仍显示“已有 movie.nfo”，实际上磁盘 NFO 已过时；没有任何 dirty/stale 标记提醒用户写回。
- 建议：增加 `nfo_updated_at`/`nfo_dirty` 字段或在 `GET Metadata` 中比较 `movies.updated_at` 与 NFO 文件 mtime，编辑保存后提示“数据库已更新，NFO 待写回”；一键写出时按此展示。

### C4（中）写 NFO 为破坏式覆盖，无备份/预览

- 证据：`internal/scanner/nfo_write.go:125-160` 原子替换，但 `RenderNFO` 只输出索引建模字段（标题/原名/年份/类型/标签/演员等）；`docs/backend-api.md` 已说明未建模字段不会保留，管理 UI 仅有文字提醒。
- 影响：一部手工维护了 Kodi 扩展字段的 `movie.nfo` 被写回后丢失非建模字段且不可恢复（除非外部备份）。属于高风险数据操作。
- 建议：写入前自动保留一份 `.movie.nfo.bak-<时间戳>`（或提供“预览差异/仅新增不覆盖”模式）；管理端确认弹窗显示将覆盖的字段摘要；至少保留最近一份备份。

### C5（中）图片缓存返回路径后可能被并发淘汰/清空，产生偶发 404

- 证据：`internal/emby/handlers_images.go:105-130` 从 `Cache.Get` 拿到 `res.Path` 后再 `os.Stat`/`os.Open`；`cache.go:237-285`（evict）与 `304-323`（Clear）在另一协程删除文件，两步之间没有引用保护。
- 影响：高并发 + 缓存接近上限或管理员清空缓存时，少量请求会拿到已删文件返回 404 `ImageNotFound`。
- 建议：`Cache.Get` 直接返回打开的文件句柄/缓冲数据，或缓存内部加引用计数（Get 时 +1，handler 关闭后 -1，淘汰跳过引用中的条目）；`Clear` 同理。另 `If-None-Match` 用 `strings.Contains` 匹配 ETag（`handlers_images.go:88`）不够严谨，应做完整 ETag 比较。

### C6（低）其他细节

- `items.go:128` `k[:1]` 对空/非 ASCII provider key 不安全（当前 NFO 解析会过滤空 key，但防御性写法应改为 `strings.ToUpper(k[:1])` 前判空或使用 unicode）。
- `admin_system.go:122-190` 设置更新分 3 次独立写事务（每个 `SetSetting` 一次），中途失败会部分生效；应合并为单事务。
- `admin_metadata.go:664-668` 合并演员时读取了 `sourceName` 但未使用（死读取）。
- `store/library.go:20-84` 会永久保留历史库根；`scanAll` 遍历数据库中全部 libraries，不再在配置中的根目录若仍存在仍会继续扫描并暴露给客户端。若这是刻意的“不静默删库”策略，需要提供后台禁用/移除历史库的显式操作。
- `main.go:232-262` `runUserCommand` 创建了未使用的 `FlagSet`（`_ = fs`），手动解析与标准 flag 重复。
- `adminStorage` 的 `buildSettingsResponse` 等会同步触发 `img.Stats()`（WalkDir）；见 B3。

---

## 四、实现优雅度与重复代码

### 4.1 后端

1. **大文件混合职责**：`internal/emby/admin_media.go`（894 行）同时包含 Facets、Genres、Resources、Files、Duplicates；`admin_metadata.go`（902 行）混合元数据读写、People、Facets 重写；`scanner.go`（1070 行）同时负责发现、聚类、入库、移动身份、清理。建议按领域拆文件/服务（如 `facets.go`、`admin_files.go`、`duplicates.go`、`scanner/apply.go`），降低后续改动的回归面。
2. **人物读取逻辑三套实现**：`internal/emby/items.go:143`（`loadPeople`，DTO 输出）、`admin_metadata.go:84-108`（元数据表单）、`admin_metadata.go:405-447`（people 替换时保留 externalIds 的读取/解析）分别手写 SQL + JSON 解析。建议在 `store` 提供 `ListMoviePeople(ctx, queryer, movieID)` / `ReplaceMoviePeople(...)`，统一 externalIds 合并策略。
3. **统计口径四套实现**：`store/library.go:112-151` 的 `GlobalStats`（8 条 COUNT）、`extensions.go:260-300` 的 Storage 库内统计子查询、`admin_media.go:293-302` 的 `adminResourceSelect` 子查询、`handlers_items.go:180-205` 的 View 计数，各写各的 SQL，字段口径（如 missingNfo 与 has_nfo、PosterVer）容易漂移。建议抽 `store.Stats` 统一表达式/视图或派生统计表。
4. **重复“存在性校验 + 写入”模板**：`store/state.go` 的 `SetPlayed`/`SetFavorite` 都先 `SELECT COUNT(*) FROM movies` 再 upsert；`store/collections.go` 每个方法都要先查 collection 存在性再循环校验/操作；扫描 `applyMovie` 与元数据 PATCH 各有一份“按字段更新 movies”逻辑，列清单与清空语义重复。建议共享 `ensureMovie`、`updateMovieFields`。
5. **管理 API 写响应模板重复**：`requireAdmin` + parse + validate + `writeError` 样板在每个 handler 重复；可考虑统一请求绑定/校验辅助（保持当前显式风格也可，但至少抽错误响应 helper）。
6. **无用的残留**：`admin.css` 中 `.ad-planned*`、`.ad-shortcuts`、`.ad-nav-badge`、`.ad-mt` 重复定义等前端死样式；后端 `dir_state.last_scan_id` 恒写 0、`var _ = http.StatusOK` 之类占位；`sourceName` 死读取等。

### 4.2 前端

1. **文案/状态映射重复**：`versionText/resourceText/statusText` 在 `AdminFiles.vue:129-141` 与 `AdminDuplicates.vue:58-70` 完全重复；`kindLabels/kindText` 在 `AdminPeople.vue:10-14` 与 `PeopleView.vue:21-25` 重复。应抽到 `web/src/utils/format.js` 或 `constants.js`。
2. **分页/加载骨架重复**：`const pagination = computed(...)` 在 `AdminResources/AdminFiles/AdminMetadata/AdminPeople` 出现 4 次；`loadSeq` + `debounceTimer` + `loading/error` + `load()` 模式在 4 个后台列表页重复；前端应提供 `usePagedList`/`useDebouncedSearch` composable（或 `useAsyncState`）。
3. **页面状态块重复**：几乎所有 media 页面与后台页面各自手写 loading 骨架、`mc-empty`/`ad-error-block`、重试按钮，建议封装 `EmptyState`、`ErrorState`、`SkeletonGrid` 组件，统一可访问性与文案。
4. **无限滚动状态机重复**：`MovieBrowser.vue` 与 `PeopleView.vue` 各自实现 `loadMore/reload/seq/AbortController/IntersectionObserver`（后者改为按钮加载）；可抽 `useInfiniteList(fetcher)`。
5. **弹窗/确认流重复且两套组件并存**：媒体端用 `AppModal`/`SideDrawer`，后台用 Naive UI `NModal`/`NDrawer`（主题隔离可理解）；但 `CollectionsView`、`CollectionDetailView`、`DetailView` 及 `AdminUsers`、`AdminPeople` 各写一份确认/重命名状态机，可抽 `useConfirmDialog`。
6. **API 调用分散**：约 30+ 处 `/EmbyNext/Admin/...` 字面量直接散落在各 `.vue`；建议集中 `web/src/api/admin.js`（`adminApi.files.list(params)` 等），避免接口路径/参数名改动时全局搜索。
7. **旧接口重复使用导致的实现分叉**：`AdminResources.vue` 使用 Emby `Items` 接口（`/Users/{uid}/Items`）而 `AdminMetadata.vue` 使用 `/EmbyNext/Admin/Resources`；同一“电影列表/资源列表”在后端有 `BaseItemDto` 与 `adminResourceItem` 两套字段/统计，前端也维护两套表头。建议后台统一迁移到 `/Admin/Resources`（或统一到 Items 扩展字段并废弃另一套）。
8. **前端测试覆盖偏薄**：Vitest 仅 12 个用例（路由守卫/路由表、`MovieBrowser` 竞态与 WebSocket 同步、演员/标签目录渲染）；后台 6 个真实页面、元数据编辑校验/差量 PATCH、设置保存、日志过滤、文件/重复分页筛选均无自动化测试（仅本次人工冒烟）。建议补关键组件测试，尤其 `AdminMetadata` 的 `buildPatch` 纯函数逻辑可提取测试。
9. **构建/工具链**：前端无 ESLint/TypeScript 检查（Vue SFC 运行时类型错误只能在构建或人工发现），Go 只跑 `vet`，建议 CI 增加 `staticcheck`/`govulncheck`（可选）与 `npm run lint`；`admin.css`、`media.css` 体积已 ~100KB，可清理死样式。

---

## 五、做得好的地方

- 数据层分层清楚（`store` / `scanner` / `emby` / `images` / `webui`），单写队列 + 两读连接 + WAL 是有意识的 SQLite 资源模型。
- `Items` 列表使用 keyset（游标）分页 + 组合索引 + 分块读取，避免深 OFFSET，并处理了重复/遗漏与随机排序；这是本项目最扎实的性能设计之一。
- 扫描器设计围绕“绝不误删/误转用户历史”：外部 ID 匹配移动、无法确认时 `needs_review`、空库/不可达/骤减保护、批次事务、CAS 扫描锁，测试覆盖了全部文件名归组用例和迁移/身份冲突。
- 图片缓存并发解码 1、原子替换、LRU 容量控制、缺图明确 404；NFO 写入原子替换并在只读目录失败时清理临时文件。
- 前端已做路由懒加载（Naive UI 仅后台加载）、图片懒加载、请求取消（AbortController）、WebSocket 状态实时同步（且按用户隔离）、`prefers-reduced-motion` 降级、空/错/骨架态统一；安全头之外未见明显 XSS 注入点。
- 测试与文档：后端覆盖扫描、API、权限、迁移、性能基准、WebUI 嵌入完整性测试；文档（README、OpenAPI、backend-api、拆分方案/日志）较完整。

---

## 六、建议整改优先级

### P0（立即处理，1~2 天）

1. **修复 S1**：`recordMiss` 仅记录认证请求或做有界采样/限流，`compat_misses` 加清理与容量上限，禁止每个未匹配请求起 goroutine。
2. **修复 S2**：登录限流/退避 + 并发 bcrypt 限制；密码策略补最小长度。
3. **修复 C1**：优雅关闭等待 `Shutdown` 完成再关 DB/日志。
4. **修复 C2**：`writerLoop` panic recover + 请求 ctx 语义；`ExecWrite` 统一。
5. **修复 S3**：确认合集权限模型并补 owner/admin 校验（或明确文档承诺）。

### P1（短期，约一周内）

1. **B3 + B9**：缓存/状态内存计数替代 WalkDir；概览轮询降频或事件化；`MovieBrowser`/`PeopleView` 加窗口化或加载上限。
2. **B1 + B2**：Facets 派生表/缓存；重复检测单次查询 + 缓存。
3. **B6**：`last_seen_at` 内存节流后台落库；facet 重命名/人员替换/合集批量拆分事务或批处理。
4. **S4 + S5**：安全响应头、CSP、Referrer-Policy；静态资源 immutable + gzip；错误信息脱敏。
5. **C3 + C4**：元数据 dirty 标记；NFO 写回前自动备份/差异提示。
6. **AdminResources.vue 迁移 `/Admin/Resources`**，消除双接口分叉；补后台关键页面测试。

### P2（结构治理，按迭代推进）

1. 拆分 `admin_media.go`/`admin_metadata.go`/`scanner.go`；抽人物读取、统计口径、movie 更新等共享 store 方法。
2. 前端抽 `utils/format` 映射、`usePagedList`、`useInfiniteList`、`EmptyState/ErrorState`；集中 `api/admin.js`。
3. 搜索 FTS5、后台分页 keyset、WS token 校验缓存、图片 LRU 批量淘汰、日志反向读取、缓存引用保护、审计日志。
4. 清理死代码/死样式；CI 增加静态检查与 `-race` 关键测试。
