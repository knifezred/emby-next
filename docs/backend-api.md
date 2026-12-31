# EmbyNext 补充后端接口说明（Admin / Extension API）

> 对应前端占位模块与 `docs/frontend-split-plan.md` 第 8 节接口清单。所有接口同时支持 `/emby` 前缀与无前缀，路径不区分大小写字段（JSON 响应统一 camelCase；请求体字段大小写不敏感，`Title` 与 `title` 均可）。
>
> - 权限：`/EmbyNext/Admin/*` 全部要求管理员会话（`requireAdmin`，非管理员 `403`）；`GET /EmbyNext/Facets`、`GET /Genres` 仅要求登录。
> - 未登录统一返回 `401`；不存在的资源 `404`；参数错误 `400`；名称冲突 `409`。
> - 本次**未修改数据库 schema**（仍为 v2），未改动已有 Emby 兼容接口的响应结构（`/Genres` 由空壳改为真实聚合结果）。

> **2026-12-31 安全与数据保护变更**
> - 登录接口对单用户名与单 IP 做失败次数限流，超限返回 `429 TooManyRequests` 与 `Retry-After`；不再接受 URL query 中的密码；密码至少 8 个字符。
> - 合集创建对登录用户开放，重命名/增删成员/删除仅允许创建者或管理员（其余 `403`）。
> - `compat_misses` 只记录已认证客户端的未支持请求，队列有界并按最近 2000 条滚动清理。
> - 元数据对象新增 `nfoDirty` 字段；`PATCH /EmbyNext/Items/{id}` 标记为 `true`，`WriteNFO` 清除。写回 NFO 前旧文件备份为 `<原名>.bak`。
> - 全站响应增加 CSP / nosniff / frame-ancestors / Referrer-Policy 等安全头。

## 1. Facets 与 Genres

### `GET /EmbyNext/Facets`

返回类型 / 标签 / 年份聚合计数与演员列表（演员分页）。查询参数：`Q`（演员名筛选）、`StartIndex`（默认 0）、`Limit`（默认 100，最大 500）。

```json
{
  "genres": [{ "name": "剧情", "count": 12 }],
  "tags": [{ "name": "高清", "count": 9 }],
  "years": [{ "year": 2024, "count": 4 }],
  "people": {
    "items": [{ "id": 1, "name": "演员甲", "movieCount": 3, "creditCount": 3, "kinds": ["Actor"] }],
    "total": 1, "start": 0, "limit": 100
  },
  "counts": { "genres": 2, "tags": 1, "years": 1, "people": 1 }
}
```

- `genres` / `tags` 按作品数降序、名称升序，最多各返回 500 项；`counts` 是去重后的总数。
- `years` 按年份降序，仅统计 `year > 0`。
- `people` 按作品数降序，`kinds` 为 `Actor`/`Director`/`Writer` 等去重列表。

### `GET /Genres`

Emby 兼容接口，返回真实类型列表：`{ "Items": [{ "Name": "剧情", "Id": "剧情", "Type": "Genre", "ChildCount": 12 }], "TotalRecordCount": 2, "StartIndex": 0 }`（最多 2000 项）。

## 2. 媒体资源总表

### `GET /EmbyNext/Admin/Resources`

影片维度资源汇总（管理员）。查询参数：

| 参数 | 说明 |
| --- | --- |
| `Q` | 标题 / 原名 / 番号 / NFO 番号 / 演员名模糊搜索 |
| `LibraryId` | 原始媒体库 ID（`libraries.id`，非视图 ID） |
| `MissingPoster` / `MissingNFO` / `HasAnomaly` | `true` / `false` 布尔筛选 |
| `SortBy` | `dateCreated`（默认）/ `title` / `code` / `year` / `rating` / `updated` / `versions` / `resources` / `files` / `anomalies` |
| `SortOrder` | `ascending` / `descending`（不区分大小写）；默认按入库时间降序 |
| `StartIndex` / `Limit` | 分页；`Limit` 默认 50，最大 200 |

响应：`{ "items": [ResourceItem], "totalRecordCount": 2, "startIndex": 0 }`，`ResourceItem` 字段：`id, title, originalTitle, code, nfoNum, year, rating, hasPoster, hasNfo, libraryId, libraryName, dirPath, createdAt, updatedAt, versions, resources, segmentedResources, files, anomalies, fileBytes`。

## 3. 文件管理

### `GET /EmbyNext/Admin/Files`

文件维度分页列表（管理员）。查询参数：`LibraryId`、`MovieId`、`ResourceId`（均为数字 ID）、`Status`（资源状态，如 `ok` / `needs_review`）、`Segmented`（`true`/`false`）、`Q`（文件名 / 完整路径 / 影片标题 / 番号）、`SortBy`（`movie` 默认 / `fileName` / `path` / `size` / `id`）、`SortOrder`、`StartIndex`、`Limit`（默认 50，最大 200）。

响应：`{ "items": [FileItem], "totalRecordCount": 4, "startIndex": 0 }`；`FileItem`：

```json
{
  "id": 12, "movieId": 1, "movieTitle": "示例影片", "code": "IPX-967",
  "libraryId": 1, "libraryName": "影片",
  "versionId": 2, "versionName": "ltx",
  "resourceId": 5, "resourceLabel": "ltx", "resourceStatus": "ok", "anomalyReason": "",
  "segmented": false,
  "fileName": "IPX-967-ltx.strm", "relativePath": "日本有码/IPX/IPX-967/IPX-967-ltx.strm",
  "path": "/media/movies/日本有码/IPX/IPX-967/IPX-967-ltx.strm",
  "segment": 0, "sizeBytes": 0
}
```

### `GET /EmbyNext/Admin/Files/{id}`

返回单个 `FileItem`（归属影片 / 版本 / 资源 / 异常信息）；不存在返回 `404`。

## 4. 重复文件检测

### `GET /EmbyNext/Admin/Duplicates?Limit=20`

只读检测，返回三类分组（`Limit` 为**每类**最大分组数，默认 20，最大 100）：

```json
{
  "generatedAt": "2026-12-30T09:00:00.000Z",
  "limit": 20,
  "code":  { "totalGroups": 1, "groups": [{ "type": "code", "key": "ipx-967", "count": 2, "items": [DupMovie] }] },
  "title": { "totalGroups": 0, "groups": [] },
  "file":  { "totalGroups": 1, "groups": [{ "type": "file", "key": "abc.strm", "count": 2, "items": [DupFile] }] }
}
```

- `code`：`lower(code)` 相同且 `code <> ''` 的影片分组（`DupMovie`：`movieId, title, code, year, libraryName, path`）。
- `title`：`lower(trim(title)) + COALESCE(year,0)` 相同的影片分组，另带 `year`。
- `file`：`lower(file_name) + size_bytes` 相同且分属不同资源（`COUNT(DISTINCT resource_id) > 1`）、`size_bytes > 0` 的文件分组；`DupFile` 另含 `fileId, version, resource, resourceStatus, fileName, relativePath, path, segment, sizeBytes`。
- 每组最多返回 20 条明细；`totalGroups` 为完整分组数。检测基于索引元数据（不读取 STRM 正文，不做内容哈希）。

## 5. 元数据维护

### `GET /EmbyNext/Admin/Metadata/{id}`

返回影片完整可编辑元数据（管理员）：

```json
{
  "id": 1, "libraryId": 1, "libraryName": "影片", "code": "IPX-967", "nfoNum": "IPX-967",
  "title": "...", "originalTitle": "...", "sortTitle": "...", "overview": "...",
  "year": 2024, "premiered": "2024-03-15", "runtimeMinutes": 120, "rating": 7.5,
  "officialRating": "", "studio": "...", "genres": ["剧情"], "tags": ["高清"],
  "people": [{ "id": 1, "name": "演员甲", "role": "角色A", "type": "Actor", "order": 0, "externalIds": { "imdb": "nm0001" } }],
  "providerIds": { "tmdb": "123456" }, "dirPath": "/media/...", "nfoPath": "/media/.../movie.nfo",
  "hasNfo": true, "nfoDirty": false, "createdAt": "...", "updatedAt": "..."
}
```

### `PATCH /EmbyNext/Items/{itemId}`

局部更新元数据（管理员）。仅提交需要修改的字段：

| 字段 | 类型 | 规则 |
| --- | --- | --- |
| `title` | string | 非空，≤300 字符；修改后 `sortTitle` 自动同步为小写标题（除非同时提供 `sortTitle`） |
| `originalTitle` / `sortTitle` / `officialRating` / `studio` | string | 允许清空，≤300 字符 |
| `overview` | string | 允许清空，≤20000 字符 |
| `year` | int | `0` 清除；否则 1800–2200 |
| `premiered` | string | 空或 `YYYY-MM-DD` |
| `runtimeMinutes` | int | `0` 清除；否则 0–100000（存为 ticks） |
| `rating` | float | `0` 清除；否则 0–10 |
| `genres` / `tags` | string[] | 去空、去重（大小写不敏感），最多各 100 项，单项 ≤100 字符 |
| `people` | object[] | `{ name, role, type }`；整表替换；`type` 为 `Actor`（默认）/ `Director` / `Writer`（大小写不敏感）；最多 300 条 |

- 至少提供一个字段，否则 `400`；空对象或非法值 `400`；影片不存在 `404`。
- `people` 替换时保留同名同类型演职人员的 `externalIds`（先精确匹配角色，再按姓名+类型回退），不会丢失 NFO 中的演员外部 ID。
- **只更新数据库**，不自动改写磁盘 NFO；需要落盘时显式调用下方 `WriteNFO`。返回更新后的完整元数据对象（结构同 GET）。

### `POST /EmbyNext/Admin/Metadata/WriteNFO`

将当前数据库元数据写回 `movie.nfo`（管理员）。请求体：

```json
{ "movieId": 1, "rescan": true }
```

- `movieId` 必填（也支持查询参数 `?movieId=`）；`rescan` 默认 `true`。
- 目录中已有 `movie.nfo`（大小写不敏感，如 `Movie.NFO`）时原地替换；否则新建 `movie.nfo`。采用同目录临时文件 + 原子重命名；媒体目录只读或不存在时返回 `500 WriteFailed`，不会留下临时文件。
- 写入内容覆盖：标题、原标题、排序标题、年份、发行日期、时长（分钟）、评分（为空则不写）、分级、片商、番号（`nfo_num`）、类型、标签、外部 ID、演员（含 `<uniqueid>` 与顺序）、导演（`<director>`）、编剧（`<credits>`）。**已有 NFO 中未被索引模型覆盖的字段不会保留**（索引即写入源）。
- 成功后把 `has_nfo` 置为 1；若 `rescan=true` 且扫描器空闲，会异步触发一次全库增量扫描（`rescanStarted: true`），若已有扫描在运行则返回 `rescanStarted: false`。
- 响应：`{ "movieId": 1, "path": "/media/.../movie.nfo", "bytes": 812, "writtenAt": "...", "rescanStarted": true }`。

## 6. 演员与标签维护

### `GET /EmbyNext/Admin/People`

查询参数：`Q`（姓名模糊）、`Kind`（`Actor`/`Director`/`Writer`）、`SortBy`（`name` 默认 / `movies` / `credits` / `id`）、`SortOrder`、`StartIndex`、`Limit`（默认 50，最大 200）。响应：`{ "items": [{ "id": 1, "name": "...", "movieCount": 3, "creditCount": 4, "kinds": ["Actor"] }], "totalRecordCount": 1, "startIndex": 0 }`。

### `PATCH /EmbyNext/Admin/People/{id}`

请求体 `{ "name": "新名字" }`、`{ "mergeIntoId": 5 }` 或两者同时提供（合并后再重命名目标）。

- 重命名：目标姓名不能与其他人物冲突（`409 PersonExists`）；同名仅大小写不同视为冲突。
- 合并：把源人物的所有影片关联（`movie_people`）迁移到目标人物（重复的「影片+类型+角色」保留目标记录，目标 `external_ids` 为空时继承源记录），随后删除源人物；同一影片的重复关联自动折叠。
- 校验：不能合并到自身（`400`）；目标不存在 `404`；空对象 `400`。
- 响应：`{ "id": 目标 ID, "merged": true, "mergedFromId": 源 ID, "name": "..." }`（未合并时无 `mergedFromId`；未改名时无 `name`）。
- **只改数据库**；磁盘 NFO 中的旧姓名在下次 NFO 变化触发重扫时可能重新出现，可通过 `WriteNFO` 重写受影响影片的 NFO（当前逐片调用）。

### `POST /EmbyNext/Admin/Facets/Rename`

请求体 `{ "kind": "genre" | "tag", "from": "爱情", "to": "浪漫" }`（`kind` 也接受 `genres`/`tags`）。精确匹配 `from` 并在所有影片中替换为 `to`；若影片已含 `to` 则合并去重；`from == to` 或空值返回 `400`。响应：`{ "kind": "genre", "from": "爱情", "to": "浪漫", "moviesUpdated": 1 }`。

### `POST /EmbyNext/Admin/Facets/Delete`

请求体 `{ "kind": "genre" | "tag", "name": "高清" }`，从所有影片中移除该值。响应：`{ "kind": "tag", "name": "高清", "moviesUpdated": 1 }`。

> 标签/类型值是 films 表的 `\x1f` 分隔字段，重命名/删除为数据库级操作，不自动写回 NFO。

## 7. 存储管理

### `GET /EmbyNext/Admin/Storage`

```json
{
  "time": "...",
  "libraries": [{
    "id": 1, "name": "影片", "path": "/media/movies", "type": "movies", "exists": true,
    "movies": 120, "versions": 130, "resources": 140, "files": 150, "indexedFileBytes": 4096,
    "disk": { "totalBytes": 1000204886016, "freeBytes": 500000000000, "usedBytes": 500204886016 }
  }],
  "cache": { "dir": "/data/cache/images", "files": 12, "bytes": 123456, "limitBytes": 268435456 },
  "database": { "path": "/data/emby-next.db", "bytes": 1048576, "walBytes": 4096, "shmBytes": 32768 },
  "logs": { "dir": "/data/logs", "files": 1, "bytes": 2048 },
  "totals": { "movies": 120, "versions": 130, "resources": 140, "files": 150, "indexedFileBytes": 4096 }
}
```

- `disk` 在媒体库路径存在时返回（Linux `statfs` / Windows `GetDiskFreeSpaceEx`）；不可达时省略 `disk` 且 `exists=false`，`disk.error` 记录采集失败原因。
- `indexedFileBytes` 是已索引文件（主要是 STRM 文本）的大小之和，不代表远端实际媒体体积。

## 8. 系统设置

### `GET /EmbyNext/Admin/Settings`

```json
{
  "serverName": "EmbyNext",
  "imageCacheLimitMB": 256,
  "scanOnStart": false,
  "editable": ["serverName", "imageCacheLimitMB", "scanOnStart"],
  "system": {
    "serverId": "...", "version": "4.8.8.0", "address": ":8097", "dataDir": "/data",
    "logLevel": "info", "imageCacheLimitBytes": 268435456, "imageCacheMaxDimension": 480,
    "memLimitBytes": 268435456, "scanBatchSize": 300, "libraryCount": 1
  }
}
```

### `PUT /EmbyNext/Admin/Settings`

请求体可包含任意子集：`{ "serverName": "我的影院", "imageCacheLimitMB": 512, "scanOnStart": true }`。

- `serverName`：去首尾空白后 1–80 字符；持久化到 `settings.server_name`，**立即生效**于 `/System/Info/Public`、`/System/Info`、`/System/Configuration`、`/Branding/Configuration` 与 Web 标题，重启后保持。
- `imageCacheLimitMB`：8–16384 的整数；持久化到 `settings.image_cache_limit_mb`，**立即**更新缓存上限并触发 LRU 淘汰，重启后由服务启动时自动应用。
- `scanOnStart`：持久化到 `settings.scan_on_start`，**下次启动生效**（`cmd/emby-next` 启动时优先读取该设置，未设置时回退到环境变量 `EMBYNEXT_SCAN_ON_START`）。
- 空对象或非法值返回 `400`；响应结构与 GET 一致。其余启动项（监听地址、内存软限制、扫描批量、媒体库根目录等）仍由启动参数/环境变量控制，不在后台修改。

## 9. 日志查询

### `GET /EmbyNext/Admin/Logs`

查询参数：`tail`（返回最后 N 条匹配行，默认 300，最大 2000）、`level`（`debug` / `info` / `warn` / `error`，可选，匹配 slog 的 `level=XXX`）、`q`（关键词，大小写不敏感，≤200 字符，可选）。

```json
{
  "path": "/data/logs/emby-next.log",
  "sizeBytes": 12000,
  "scannedBytes": 12000,
  "truncated": false,
  "tail": 300,
  "matched": 4,
  "lines": ["time=... level=ERROR msg=\"scan failed\" ..."]
}
```

- 只读取日志末尾最多 2 MiB（`truncated=true` 表示文件更大、未读取更早内容）；`lines` 按时间正序，`matched` 为过滤后、截取 `tail` 前的数量。
- 文件不存在时返回 `200` 空 `lines`（不算错误）。不支持读取其他文件（无路径参数，避免目录穿越）。

## 10. 测试覆盖

`internal/emby/admin_ext_test.go` 覆盖：

- 所有新增管理接口对普通账号返回 `403`，Facets 未登录 `401`；
- Facets / Genres 聚合计数、演员搜索与分页；
- Resources 过滤（缺海报/缺 NFO/异常/媒体库/搜索）、排序分页与计数；
- Files 筛选、分页、详情与 `404`；
- Duplicates 三类分组、数量与实际明细（通过构造重复番号/标题/文件验证）；
- Metadata GET / PATCH 字段、校验、清空语义、`people` 替换保留演员外部 ID、磁盘 NFO 写回与解析回读；
- People 重命名、冲突、合并与合并后作品数、Facets 重命名/合并/删除；
- Storage 媒体库容量与索引计数、Settings 运行时生效与跨 Server 实例持久化、Logs 尾部读取/过滤/缺文件；
- `internal/scanner/nfo_write_test.go` 覆盖 NFO 渲染与解析往返、大小写文件名替换、临时文件清理与失败路径。

运行：`go test ./... -count=1`。
