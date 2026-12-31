# EmbyNext

面向 Hills 和 VidHub 的独立 STRM 媒体服务器（Go + SQLite）。计划文档见 [EmbyNext-Plan-v3](./docs/EmbyNext-Plan-v3.md) 对应实现，当前阶段聚焦 **媒体库索引与浏览**。

> 当前阶段边界：扫描只登记 STRM 的文件名、相对路径和文件属性，读取同目录 NFO，关联本地图片。**不打开 STRM 正文、不探测远端、不做 302 跳转与在线转码**。播放协商/取流/播放上报接口显式返回 `501 NotImplemented` 并记录客户端版本与路径模板，不以空成功响应掩盖缺失。

## 已实现功能

| 模块 | 内容 |
| --- | --- |
| 连接与账号 | 系统信息/探测、公开用户、账号密码登录（JSON 或表单）、会话令牌持久化、注销/改密吊销旧令牌、重启后服务器 ID 不变 |
| 媒体库浏览 | 用户视图、影片列表、最近入库、继续观看、详情、搜索、搜索建议、资源数统计；同时支持 `/emby` 前缀与无前缀 |
| 索引模型 | 影片 → 版本 → 资源 → 文件（分段资源关联多个带段号文件）分层持久化，影片/资源 ID 重扫稳定 |
| 文件名识别 | 番号识别、`ltx` / `中文字幕` 等版本归组、`CD1/CD2` 分段合并、缺段/重复段/歧义标记“待核对” |
| 元数据 | `movie.nfo`：`num`、标题、发行日期、时长、评分（空评分保持为空）、演员/导演/编剧、标签与外部 ID（演员 ID 不混入影片） |
| 图片 | 本地 poster/thumb/fanart 登记，详情节按需读取 `extrafanart/`；缩略图磁盘缓存、解码并发 1、上限淘汰；缺失返回明确 404 JSON，Web 显示占位图 |
| 用户状态 | 收藏/取消、标记已看/取消；同账号跨端一致、不同账号隔离；重扫后保留；不会因浏览/详情/扫描写入播放记录 |
| 合集 | BoxSet 查询、创建、重命名、添加/移出成员、删除合集；移出成员不删除影片 |
| 增量扫描 | 目录签名比对跳过未变化目录、按 200～500 项批量提交、不可达或异常变空时保留原索引、单扫描队列 |
| Web 与管理 | 自建 Web 拆分为「影视媒体中心」（`#/`：沉浸式首页、电影、演员目录、标签目录、搜索、演员作品、详情、收藏/已看、合集）与「媒体管理中心」（`#/admin/*`：概览、媒体库、扫描任务、媒体资源、文件管理、重复文件、异常与兼容、元数据维护、演员与标签、存储与缓存、账号、系统设置、日志，全部接入真实接口）；Vue 3 + Vite，管理端按需加载 Naive UI |
| 兼容性观测 | 未实现路径按客户端/版本/路径模板/状态码写入 `compat_misses`，管理面板可查看 |
| 扩展 | WebSocket 状态通知（`UserDataChanged`/`LibraryChanged`）、`NextUp` 返回合法空结构 |

## 快速开始

### 本地运行

```bash
go build -o bin/emby-next ./cmd/emby-next

# 创建管理员（也可用环境变量 EMBYNEXT_ADMIN_USER / EMBYNEXT_ADMIN_PASSWORD 首次启动自动创建）
./bin/emby-next user add -name admin -password 'change-me' -admin -data ./data

# 扫描媒体库（也可以启动后在 Web 管理面板点“扫描媒体库”）
./bin/emby-next scan -data ./data -library '影片=D:/media/strm'

# 启动服务，默认监听 :8097
./bin/emby-next serve -data ./data -library '影片=D:/media/strm'
```

打开 `http://<服务器IP>:8097/` 进入「影视媒体中心」；管理员可通过头像菜单中的「媒体管理后台」进入 `#/admin/overview`（直接访问 `/admin` 也会落到后台）。第三方 App（Hills / VidHub）选择 Emby 类型，填写同一地址与新账号即可登录测试。

同一个数据目录会保留之前登记的媒体库。各库根目录不能相互包含，例如登记 `D:/media` 后不能再把 `D:/media/strm` 登记为另一个库。重叠时启动或扫描会报错，原索引保留。

命令行 `scan` 会输出各库的扫描结果。全部完成时退出码为 0，任一库中止或出错时为 1，参数或初始化配置错误时为 2。管理面板同一时间只接受一轮扫描，重复请求返回 HTTP 409。

Web 后台入口：`http://<host>:8097/#/admin/overview`（管理员头像菜单「媒体管理后台」或直接访问 `/admin`）。普通账号进入后台路由会看到无权限页面，后台接口层仍由 `requireAdmin` 校验。

### 前端开发（可选）

```bash
cd web
npm ci
npm run dev     # Vite 开发服务器 :5173，接口代理到 :8097
npm test        # Vitest 覆盖路由、搜索竞态、跨端同步与大列表窗口
npm run build   # 输出到 internal/webui/static（构建产物已提交，go build 直接可用）
```

- 影视媒体中心和管理控制台按路由分别加载布局和主题。前台按 `/` 聚焦搜索，后台按 `Ctrl+K` 或 `⌘K` 可跳转页面、查找影片和文件。
- 海报墙和列表根据可视范围请求数据。筛选与排序保存在 URL 中，返回时恢复位置。前台可以跨页勾选，后台仅批量处理当前页明确选中的项目。详见[前端重构说明](docs/frontend-media-center.md)。
- 两端共享同一 API 客户端、登录会话与 WebSocket；手写路由守卫拦截非管理员进入后台（服务端仍为最终权限边界）。
- 修改 `web/src` 后需重新 `npm run build` 并提交 `internal/webui/static` 构建产物，保证 `go build` / Docker 构建不依赖 Node。

### Docker Compose

```bash
EMBYNEXT_ADMIN_PASSWORD='change-me-now' \
EMBYNEXT_LIBRARIES='影片=/media/movies' \
EMBYNEXT_MEDIA_PATH=/mnt/nas/strm \
docker compose up -d --build
```

- 应用与 SQLite 位于同一容器，`mem_limit: 512m`，Go 软限制 `GOMEMLIMIT=256MiB`（同时 `EMBYNEXT_MEM_LIMIT_MB=256`）。
- `./data` 存放 `emby-next.db`（含 WAL）、`cache/images/`、`logs/emby-next.log`，请放在 NAS 本地盘，不要放在远程挂载点。
- 媒体目录以 `:ro` 只读挂载；`EMBYNEXT_LIBRARIES` 用逗号分隔多个库：`电影=/media/movies,动漫=/media/anime`。

### 配置项（flag / 环境变量）

| Flag | 环境变量 | 默认 | 说明 |
| --- | --- | --- | --- |
| `-addr` | `EMBYNEXT_ADDR` | `:8097` | 监听地址 |
| `-data` | `EMBYNEXT_DATA_DIR` | `./data` | 数据目录（SQLite/图片缓存/日志） |
| `-library` | `EMBYNEXT_LIBRARIES` | — | `name=path`，flag 可重复；env 逗号分隔 |
| `-server-name` | `EMBYNEXT_SERVER_NAME` | `EmbyNext` | 服务器显示名 |
| `-base-url` | `EMBYNEXT_BASE_URL` | 按请求 Host 推导 | 对外可达地址（反代场景） |
| `-mem-limit-mb` | `EMBYNEXT_MEM_LIMIT_MB` | `256` | Go 软内存限制（0 关闭） |
| `-image-cache-mb` | `EMBYNEXT_IMAGE_CACHE_MB` | `256` | 缩略图磁盘缓存上限 |
| `-image-max-dim` | `EMBYNEXT_IMAGE_MAX_DIM` | `480` | 缩略图默认最大边长 |
| `-scan-batch` | `EMBYNEXT_SCAN_BATCH` | `300` | 扫描批量提交目录数 |
| `-log-level` | `EMBYNEXT_LOG_LEVEL` | `info` | `debug/info/warn/error` |
| `-admin-user` / `-admin-password` | `EMBYNEXT_ADMIN_USER` / `EMBYNEXT_ADMIN_PASSWORD` | — | 首次启动自动创建管理员 |
| — | `EMBYNEXT_SCAN_ON_START=1` | 关闭 | 启动后后台扫描一次 |

## 媒体库规则与扫描验收

目录约定（以计划第 3 节样本为例）：

```
影片库/
  日本有码/IPX/IPX-967/
    movie.nfo
    poster.jpg  thumb.jpg  fanart.jpg  extrafanart/
    IPX-967-ltx.strm
    IPX-967-ltx-2.strm
    IPX-967-中文字幕.strm
```

规则要点：

- **影片**：按“媒体库 + 影片目录”定位；番号优先取 `movie.nfo` 的 `num`，否则取目录名/文件名；不按相似名称跨目录合并。
- **版本**：识别 `<番号>-<版本>...` 中的已知版本（`ltx`→LTX、`中文字幕`/`中字`/`chs`/`chinese` 等），其余归为 `Default`。
- **资源**：无明确 CD 分段标记的每个 STRM 独立登记，保留后缀（`-2`、`(2)`、`Part2`、`2nd` 均只是资源名的一部分）。
- **分段**：只把**位于名称末尾**的 `CD<正整数>`（大小写兼容）视为分段标记；仅在同一影片、同一版本、去掉 CD 标记后其余名称一致时合并；`CD2`/缺号/重复段号/歧义标记为 `needs_review` 并在管理面板列出，绝不用其他资源补段。
- **增量**：按目录签名（文件名+大小+mtime）跳过未变化目录；新增/移除同版本资源时保留影片与其他资源 ID；根目录不可达、目录数为 0 或异常骤减时**中止并保留原索引**。
- **NFO 异常**　已有影片的 NFO 读取或解析失败时，保留上次索引并在下轮重试。首次发现的影片可先按文件名入库。暂时缺少 NFO 时保留已知外部 ID，防止后续重扫漏掉身份冲突。
- **移动和清理**　仅在旧目录确已消失、父分支仍有影片、外部 ID 能唯一匹配且番号没有冲突时自动迁移。疑似移动但缺少证据时，保留旧记录并在扫描记录中提示核对。补齐 NFO 或恢复挂载后重新扫描。扫描显示 `aborted` 时，其他已确认的变更可能已经提交，实际变更数见扫描记录。

第 3 节验收表已用单元测试覆盖（`internal/scanner/parse_test.go`）：

| 文件名后缀（省略 `IPX-967-` / `.strm`） | 结果 | 测试 |
| --- | --- | --- |
| `ltx`、`ltx-2`、`中文字幕` | 1 部影片，2 个版本，3 份资源，3 个文件，无分段 | ✅ |
| `ltx`、`ltx-2`、`ltx-3` | 1 个版本，3 份独立资源 | ✅ |
| `ltx-CD2`、`ltx-CD1` | 1 份资源，按 CD1、CD2 排序 | ✅ |
| `ltx-CD1`、`ltx-CD2`、`ltx-2-CD1`、`ltx-2-CD2` | 1 个版本，2 份资源，各 2 段 | ✅ |
| `ltx`、`ltx-CD1`、`ltx-CD2` | 1 份完整资源 + 1 份两段资源，共 3 个文件 | ✅ |
| `ltx-CD1`、`ltx-CD3`、`ltx-2` | 第一份缺 CD2 待核对，第二份独立 | ✅ |
| `ltx-2`、`ltx-Part2`、`ltx-2nd` | 3 份独立资源，均不识别为分段 | ✅ |

另有 `TestScanLifecycleAndStableIDs` 验证：重复扫描跳过且 ID 不变；新增 `ltx-3` 后资源数 3→4 而影片数/版本数不变且旧 ID 保持；移除后恢复；NFO 修改可增量更新；删除目录只移除对应影片；库为空/根不可达时索引保留。

## Emby 兼容 API 摘要

完整定义见 [docs/openapi.yaml](./docs/openapi.yaml)（OpenAPI 3.0.3）。所有路径均同时支持 `/emby` 前缀与无前缀。

- 连接：`GET /System/Info/Public`、`GET /System/Info`、`GET /System/Ping`、`POST /Users/AuthenticateByName`、`GET /Users/Public`、`GET /Users/Me`、`GET /Users/{id}`、`POST /Sessions/Logout`、`GET /Sessions`
- 媒体库：`GET /Users/{userId}/Views`、`GET /Users/{userId}/Items`、`GET /Users/{userId}/Items/Latest`（**直接返回数组**）、`.../Resume`、`.../Counts`、`GET /Users/{userId}/Items/{itemId}`、`GET /Items`、`GET /Items/{itemId}`、`GET /Search/Hints`
- 图片：`GET /Items/{itemId}/Images/{imageType}[/{imageIndex}]`（`Primary`/`Thumb`/`Backdrop`，支持 `maxWidth`/`maxHeight` 与 ETag）
- 状态：`POST|DELETE /Users/{userId}/PlayedItems/{itemId}`、`POST|DELETE /Users/{userId}/FavoriteItems/{itemId}`
- 合集：`GET /Collections`（及 `/BoxSets`）、`POST /Collections?Name=`、`POST /Collections/{id}?Name=`（重命名）、`GET|POST|DELETE /Collections/{id}/Items?Ids=`、`DELETE /Collections/{id}`
- 认证：接受 `X-Emby-Token`、`X-MediaBrowser-Token`、`X-Api-Key`、`Authorization` / `X-Emby-Authorization` 中的 `Token=`，以及查询参数 `api_key`；识别 `Client/Device/DeviceId/Version` 元数据
- 分页：`StartIndex` + `Limit`；排序按 `SortBy`（`SortName`/`DateCreated`/`ProductionYear`/`PremiereDate`/`CommunityRating`/`Runtime`/`Random`）并始终以 ID 作为最后排序键；大页内部按 1000 行 keyset 分块读取，起始偏移用 `OFFSET` 一次定位，不截断大页
- 静态优先：`/Users/Public`、`/Users/Me`、`/Users/{id}/Items/Latest|Resume|Counts` 均先于可变 ID 匹配
- 空结果：列表返回 `{"Items":[],"TotalRecordCount":0}`，`Latest` 返回 `[]`，注销返回 `204` 空正文

### 扩展接口（Web/管理用，非 Emby 标准）

| 接口 | 说明 |
| --- | --- |
| `GET /EmbyNext/Items/{itemId}/Resources` | 详情：版本 → 资源 → 文件（原文件名、相对路径、CD 段号、分段状态与异常原因）与图片可用性 |
| `GET /EmbyNext/Items/{itemId}/Collections` | 影片所属合集 ID 列表 |
| `GET /EmbyNext/Admin/Status` | 扫描状态、统计（影片/版本/资源/文件/分段异常）、运行内存、缓存、最近扫描 |
| `POST /EmbyNext/Admin/Scan` | 触发全量增量扫描（并发 1，运行中返回 409） |
| `GET /EmbyNext/Admin/{ScanRuns,Anomalies,CompatMisses,Libraries,Users}` | 管理面板数据 |
| `POST|DELETE /EmbyNext/Admin/Users[/{id}]`、`POST /EmbyNext/Admin/Users/{id}/Password` | 账号管理 |
| `POST /EmbyNext/Admin/Cache/Clear` | 清空缩略图缓存 |
| `GET /EmbyNext/Facets`、`GET /Genres` | 类型 / 标签 / 年份聚合计数与演员分页；`/Genres` 返回真实类型列表（登录即可） |
| `GET /EmbyNext/Admin/Resources` | 影片维度资源总表（资源数 / 文件数 / 缺海报 / 缺 NFO / 异常 / 大小，支持筛选排序分页） |
| `GET /EmbyNext/Admin/Files[/{id}]` | 全局文件列表与详情（按媒体库 / 影片 / 资源 / 状态 / 分段 / 关键词过滤） |
| `GET /EmbyNext/Admin/Duplicates` | 重复检测：番号、标题+年份、同文件名+大小文件三类分组 |
| `GET|PATCH /EmbyNext/Admin/Metadata/{id}`、`PATCH /EmbyNext/Items/{id}` | 读取与局部更新元数据（标题、简介、年份、时长、评分、分级、片商、类型、标签、演员；保留演员外部 ID） |
| `POST /EmbyNext/Admin/Metadata/WriteNFO` | 将数据库元数据原子写回 `movie.nfo`，可选异步触发增量重扫 |
| `GET /EmbyNext/Admin/People`、`PATCH /EmbyNext/Admin/People/{id}` | 演员列表 / 搜索 / 重命名 / 合并 |
| `POST /EmbyNext/Admin/Facets/{Rename,Delete}` | 类型 / 标签的全局重命名（含合并去重）与删除 |
| `GET /EmbyNext/Admin/Storage` | 媒体库磁盘容量、索引计数、图片缓存、数据库与日志目录占用 |
| `GET|PUT /EmbyNext/Admin/Settings` | 运行时设置：服务名（立即生效）、图片缓存上限（立即生效）、启动扫描（下次启动生效） |
| `GET /EmbyNext/Admin/Logs` | 日志尾部查询（`tail` / `level` / `q`，只读末尾 2 MiB） |

补充接口的请求/响应与约束见 [docs/backend-api.md](./docs/backend-api.md)。

## 安全与数据保护

- 登录按用户名 / IP 做失败限流（429 + `Retry-After`），bcrypt 计算并发受限；密码至少 8 个字符；`/Users/Public` 有每 IP 频率限制。
- 管理接口全部要求管理员；合集仅创建者或管理员可修改/删除；WebSocket 校验同源 Origin。
- 全站安全响应头（CSP、nosniff、frame-ancestors、Referrer-Policy）；数据目录 0700、日志 0600。
- 写回 `movie.nfo` 前自动备份为 `<原名>.bak`；元数据编辑会标记 `nfoDirty`，管理端显示「NFO 待写回」。

## 架构与资源控制

- **存储**：SQLite WAL（`modernc.org/sqlite` 纯 Go 驱动），写入经单 goroutine 队列串行执行；读连接池 2 个；每连接 `cache_size=-8192`（8 MiB）；`busy_timeout=8000`、`synchronous=NORMAL`、`foreign_keys=ON`。
- **索引**：覆盖库/类型/入库时间/标题/番号/年份/评分/时长/演员/用户状态/合集成员；`sort_title` 以小写存储配合 `(sort_title, id)` 等复合索引支持稳定分页。
- **批量**：扫描每 300 个目录提交一次事务；用户状态、合集写入均单条事务。
- **图片**：按需生成 JPEG 缩略图（解码并发 1，`ApproxBiLinear`），磁盘缓存按最近访问时间淘汰；缺失或无法解码返回明确 404（`ImageNotFound`/`ImageUnsupported`）。
- **内存**：`debug.SetMemoryLimit` 默认 256 MiB，Compose 容器上限 512 MiB；日志、图片缓存均可配置。

### 7 万部影片模拟实测（开发机）

命令：`EMBYNEXT_PERF=1 go test ./internal/emby -run TestBrowseSeventyThousandMovies -v -count=1`

测试直接写入 70,000 条影片（含版本记录、最近 200 条续播状态），经完整 HTTP 登录后请求：

| 场景 | 最近一次耗时 |
| --- | --- |
| `StartIndex=59950&Limit=100`（第 6 万条附近） | ~70–330 ms（机器负载有波动） |
| 相邻页 `StartIndex=60050&Limit=100`，与上一页无重复/遗漏 | ~12–40 ms |
| 末页 `StartIndex=69950&Limit=100`（返回 50 条） | ~50–360 ms |
| `Latest?Limit=30` | ~3–9 ms |
| `Resume?Limit=30` | ~6–14 ms |
| 搜索 `SearchTerm=性能测试影片 0600` | ~0.6 s（全表 LIKE + 演员子查询，无 FTS） |
| 浏览后 Go 堆 | `Alloc` < 1 MiB、`Sys` ~15–45 MiB（不含测试夹具本身） |

> 说明：以上为开发机数据（32 位 Go 工具链、波动较大），**不是** NAS 上 512 MiB 容器内的实测读数。容器内存上限、交换、Hills/VidHub 实机跨页与登录验证仍需按计划第 4 节清单在目标环境执行。

### 待实机验证项（计划第 4 节）

- [x] 第 3 节文件名用例全部通过；扫描与浏览不读取 STRM 正文、不发起远程媒体请求（代码中无 STRM 打开路径，扫描仅 `ReadDir`/`Stat`）
- [x] 缺图片/评分/分段时仍可检索；重复扫描 ID 稳定；异常空目录不清库
- [ ] Hills 与 VidHub 实机登录、关闭重开、搜索并浏览第 6 万条附近影片（需要目标 App 与 NAS）
- [ ] Web 与支持写回的客户端状态一致性的实机核对（已用自动化测试覆盖服务端跨账号/跨会话一致性）
- [ ] Docker 512 MiB 容器内空闲/冷启动/全量扫描/增量扫描/双端翻页 15 分钟/扫描时浏览的内存曲线与交换记录

## 测试

```bash
go test ./... -count=1                 # 单元测试 + HTTP 集成测试
go vet ./...
cd web && npm ci && npm test           # 前端 Vitest
cd web && npm run build                # 重新生成内嵌静态资源
EMBYNEXT_PERF=1 go test ./internal/emby -run TestBrowseSeventyThousandMovies -v -count=1   # 7 万条基准
```

前端测试覆盖：路由守卫（未登录跳转、普通账号访问后台被拦截、安全 `next` 校验）、后台真实页面路由表、搜索请求竞态（旧响应不覆盖新结果）、收藏/已看列表跨设备 WebSocket 状态同步、演员目录与标签目录渲染及跳转、十万条结果的窗口边界、缓存淘汰后的选择保留与后台过滤竞态。另 `internal/webui` 测试校验内嵌静态资源与 chunk 依赖完整（防止 `_` 开头 chunk 被 `go:embed` 遗漏）。CI 在 Ubuntu 与 Windows 双矩阵执行前端测试与构建、`go mod verify`、`go vet` 与全部 Go 测试。

测试覆盖：文件名归组全部用例、NFO 解析（空评分/演员外部 ID 隔离/容错）、增量扫描 ID 稳定性与异常保护、双前缀路由、登录（JSON/表单）、错误密码、注销后令牌失效、服务器 ID 重启不变、列表分页（7 条一页全量遍历无重复/无遗漏、大页 200 条不截断、稳定排序）、搜索、Latest 数组/空数组、Resume 空结构、Counts、详情与 MediaSources、资源扩展、图片与缺失状态、收藏/已看幂等与跨账号隔离、重扫保留状态、合集全生命周期（移出成员不删影片）、WebSocket 通知与未鉴权拒绝、兼容缺失记录。

## 目录结构

```
cmd/emby-next/          入口：serve / scan / user / version
internal/config/        配置解析（flag/env/JSON）
internal/store/         SQLite 存储：单写队列、读池、迁移、用户/会话、状态、合集
internal/scanner/       目录发现、文件名归组、NFO 解析、本地图片定位、增量扫描
internal/images/        缩略图磁盘缓存与并发/容量控制
internal/emby/          Emby 兼容 API、WebSocket、扩展与管理接口
internal/webui/         内嵌 Web：serve index + /static 构建产物（由 web/ 构建生成）
web/                    前端源码（Vue 3 + Vite + Vue Router + Naive UI 管理端）
  src/layouts/          MediaLayout（影视媒体中心）与 AdminLayout（媒体管理中心）
  src/views/media/      前台页面：首页、电影/搜索/收藏/已看、演员目录/作品、标签目录、详情、合集、登录
  src/views/admin/      后台页面：概览、媒体库、扫描、媒体资源、文件、重复、元数据、演员与标签、异常、存储、账号、设置、日志
  src/components/       影视组件（海报卡片/行、人物卡片）与通用浮层
  tests/                Vitest 测试
docs/frontend-split-plan.md   前后台拆分方案与确认决策
docs/architecture-split-log.md 拆分实施日志
docs/backend-api.md    补全的后台 / 扩展接口说明（Facets、资源、文件、重复、元数据、演员标签、存储、设置、日志）
docs/openapi.yaml       OpenAPI 3.0.3 接口草案（已实现 + 暂缓的播放接口标记）
Dockerfile / docker-compose.yml / Makefile
```

## 与 go-emby 的关系

本项目按其目标独立实现 Go + SQLite 版本，未复制 `go-emby` 源码（其 PostgreSQL 专用查询/索引不可等价迁移）；仅参考了其登录/探测测试思路与异常目录保护理念。

## 后续阶段（不在本阶段）

- 播放协商、取流与播放上报（含 STRM 地址解析、302、范围请求、跨设备续播）
- 旧 Emby 只读导入工具（按用户导出已看/进度/收藏/合集，按归一化路径与外部标识匹配，幂等导入）
- Hills / VidHub 真机请求补齐与扩展兼容项
