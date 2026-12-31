# EmbyNext 前后台拆分实施日志

> 对应方案：`docs/frontend-split-plan.md`。确认决策：不需要电视剧；允许 Vue + UI 框架；首期仅使用现有 API、其余占位；详情页技术信息保留在底部。

## 阶段 0：前端工程与共享核心（2026-12-30）

**新增 / 修改文件**
- `web/package.json`、`web/package-lock.json`、`web/vite.config.js`、`web/index.html`、`web/.gitignore`：Vue 3 + Vue Router + Vite 8 + Vitest；构建 `base: /static/`、输出 `internal/webui/static`；管理端依赖 Naive UI 随路由懒加载。
- `web/src/main.js`、`web/src/App.vue`、`web/src/router/index.js`：hash 路由表、`/admin` 直达改写到 `#/admin/overview`、纯函数 `resolveGuard`（登录 / 管理员校验 / 安全 `next`）、页面标题。
- `web/src/api/client.js`、`web/src/stores/events.js`、`web/src/stores/toast.js`、`web/src/utils/format.js`：共享 `api`（`X-Emby-Token`、401 清理跳登录、403 保留）、会话持久化、WebSocket 重连与 `UserDataChanged` / `LibraryChanged` 事件总线、请求取消信号透传。
- `web/src/components/common/`：`AppIcon`（内联 SVG 图标集）、`AppModal`、`SideDrawer`、`ToastHost`（淡入缩放、右侧滑入、Esc 关闭、focus 处理）。
- `web/src/styles/tokens.css`：共享 reset、字体、缓动/时长变量、`prefers-reduced-motion` 降级、共享页面切换动画。

**说明**
- 未改任何 Go 代码；旧静态资源在集成提交中替换。

## 阶段 1：影视媒体中心（前台）

**新增文件**
- `web/src/layouts/MediaLayout.vue`、`web/src/styles/media.css`：悬浮顶部导航（透明 → 滚动玻璃态）、移动端抽屉导航、移动端搜索浮层、用户菜单（管理员可见「媒体管理后台」入口）、`/` 快捷键聚焦搜索。
- `web/src/views/media/HomeView.vue`：沉浸式 Hero（最近入库 backdrop、精选切换、收藏操作）、统计、媒体库卡片（合集卡跳转合集管理）、最近入库海报墙。
- `web/src/components/media/MovieBrowser.vue`、`PosterCard.vue`、`MovieRow.vue`、`web/src/views/media/BrowseView.vue`：电影 / 媒体库 / 搜索 / 收藏 / 已看 / 演员作品共用；媒体库切换、搜索、收藏/已看/未看筛选、排序、海报墙/列表双视图（localStorage 持久化）、60/页无限滚动、AbortController + 序号防竞态、批量选择与并发 4 的收藏/已看操作、骨架屏与统一空状态、WebSocket 实时同步（含收藏/已看列表成员变化自动重载）。
- `web/src/views/media/DetailView.vue`、`web/src/components/media/PersonCard.vue`：backdrop Hero + 海报、元数据胶囊、收藏/已看、合集管理抽屉（勾选加入移出、新建并加入）、演员卡片（点击进入演员作品页）、剧照网格；**版本 / 资源 / 文件 / CD 分段核对完整保留在页面底部「技术信息」**，并展示番号、影片 ID、目录路径、入库时间、外部 ID、ETag。
- `web/src/views/media/CollectionsView.vue`、`CollectionDetailView.vue`：卡片式合集列表、渐变小 Hero、搜索添加、成员移出、重命名/删除统一使用 `AppModal`。
- `web/src/views/media/LoginView.vue`、`ForbiddenView.vue`、`MediaPlaceholderView.vue`：沉浸式登录、无权限说明、404 与未接入说明页。
- 路由：`#/`、`#/movies`、`#/library/:id`、`#/search`、`#/favorites`、`#/watched`、`#/person/:personId`、`#/item/:id`、`#/collections`、`#/collection/:id`、`#/login`；未添加电视剧；`#/people`、`#/tags` 仅作占位。

## 阶段 2：媒体管理中心（后台）

**新增文件**
- `web/src/layouts/AdminLayout.vue`、`web/src/styles/admin.css`：独立 `AdminLayout`（固定侧栏分组导航 + 吸顶顶栏面包屑 + 后台快速搜索 + 用户菜单 + 返回媒体中心）、石墨灰紧凑主题、`NConfigProvider` 深色主题覆盖、移动端抽屉导航；仅管理员可进入（路由守卫 + 独立 403 页），接口校验由后端保持。
- `web/src/views/admin/AdminOverview.vue`：12 项指标卡片、运行状态 KV、扫描告警条、分段异常/兼容缺失提醒、近期扫描、触发扫描并自动轮询（完成后 toast）。
- `web/src/views/admin/AdminLibraries.vue`：媒体库列表（名称、路径、类型、影片数、在线状态）。
- `web/src/views/admin/AdminScans.vue`：最近 50 次扫描记录（耗时计算、计数、说明）、触发扫描、运行中自动轮询。
- `web/src/views/admin/AdminResources.vue`：服务端分页（50/页）媒体资源表（搜索防抖、排序字段、升降序、缺海报标记）、点击行打开 Naive UI 资源抽屉（版本/资源/文件/CD 分段/异常原因、媒体中心详情跳转）。
- `web/src/views/admin/AdminIssues.vue`：分段待核对与兼容性缺失两个数据表 Tab。
- `web/src/views/admin/AdminUsers.vue`：账号表 + 新增 / 重置密码 / 删除统一使用 `NModal` 表单与危险确认。
- `web/src/views/admin/AdminStorage.vue`：图片缓存用量条与清空确认、运行内存 KV、媒体库挂载状态、磁盘容量缺接口说明。
- `web/src/views/admin/PlannedModule.vue`：文件管理、重复文件、元数据维护、演员与标签、系统设置、日志 6 个「规划中」占位页，展示模块目标与所需后端接口，不伪造数据。
- 路由：`#/admin` → `#/admin/overview`；可用页面 7 个 + 规划中 6 个；直接访问 `/admin` 路径会落到后台概览。

## 阶段 3：测试、验收与文档

**测试**
- 删除旧 `internal/webui/app.test.cjs`；新增 `web/tests/router.test.js`（5 个守卫用例）、`web/tests/movie-browser.test.js`（搜索竞态 1 个 + 收藏/已看跨端同步 2 个）。
- `cd web && npm test`：8/8 通过。

**构建与集成**
- `npm run build` 输出到 `internal/webui/static/`（`index.html` + `assets/*`）；删除旧 `app.js`、`style.css`；`webui.go` 未改，`/`、`/index.html`、`/admin`、`/static/*` 继续可用。
- `go vet ./...`、`go build ./...` 通过。

**Headless Chrome 走查（1440×960、390×844）**
- 登录页、首页、电影海报墙与列表、详情页及底部技术信息、合集列表与新建弹窗、后台概览、媒体库、扫描任务、媒体资源与资源抽屉、异常与兼容、账号管理、存储与缓存、规划中占位、`/admin` 直达、移动端首页/电影/导航、普通账号访问后台被拦截（403 页，无后台外壳）、普通账号继续浏览前台正常。
- 交互检查：账号新增成功（重复用户名错误提示并保持弹窗）、资源搜索、批量选择浮条显示与退出。
- 全程控制台 JS 异常为 0。

**文档与流水线**
- 更新 `README.md`（前后台说明、前端开发命令、测试命令、目录结构）、`docs/frontend-split-plan.md`（确认决策 + 实施结果）、`.github/workflows/test.yml`（前端 `npm ci` / `npm test` / `npm run build` + Go 校验）、`Makefile`（`web-install` / `web-build` / `web-test` / `web-dev` / `check`）、`.dockerignore`（排除 `web/node_modules`）。

**遗留问题**
- 6 个规划中后台模块与磁盘容量统计依赖后端新接口；当前仅占位并列出接口清单。
- 演员/标签目录仍缺后端枚举接口；详情页演员可跳到演员作品页。
- 未执行 Docker 512 MiB 容器内存曲线与 Hills/VidHub 真机回归（本轮未改后端与索引逻辑）。
- 批量选择仅作用于已加载到当前列表的影片，超大列表批量操作前需注意滚动加载范围（与旧版行为一致）。

## 阶段 4：补全后端接口（2026-12-30）

**新增 / 修改文件**
- `internal/emby/admin_media.go`：Facets / Genres 聚合、Admin Resources 总表、Admin Files 列表与详情、Duplicates 三类重复检测。
- `internal/emby/admin_metadata.go`：`GET /EmbyNext/Admin/Metadata/{id}`、`PATCH /EmbyNext/Items/{id}`、`POST /EmbyNext/Admin/Metadata/WriteNFO`、Admin People 列表/重命名/合并、Facets 重命名与删除。
- `internal/emby/admin_system.go` + `storage_disk_unix.go` / `storage_disk_windows.go`：Storage、Settings（运行时生效并持久化）、Logs 尾部查询与跨平台磁盘容量采集。
- `internal/scanner/nfo_write.go`：`RenderNFO` / `WriteNFOFile`（原子写入、保留已有 `movie.nfo` 文件名大小写）。
- `internal/images/cache.go`：`SetLimit` 运行时调整缓存上限并触发 LRU 淘汰；`Stats` 加锁读取上限。
- `internal/emby/server.go`、`system.go`、`routes.go`、`handlers_items.go`、`cmd/emby-next/main.go`：路由注册、服务名原子覆盖、启动扫描设置优先读取 DB、`/Genres` 接入真实聚合。
- 测试：`internal/emby/admin_ext_test.go`（6 组管理接口测试）、`internal/scanner/nfo_write_test.go`（NFO 写回往返）。
- 文档：`docs/backend-api.md`、README 扩展接口表。

**完成内容**
- 之前占位页面列出的全部后端接口均已实现：文件、重复文件、元数据读写与 NFO 写回、演员/标签维护、存储、设置、日志；另补 `/EmbyNext/Facets`、`/EmbyNext/Admin/Resources`、`/EmbyNext/Admin/Metadata/{id}`、`/EmbyNext/Admin/Facets/{Rename,Delete}` 与真实 `/Genres`。
- 权限：所有 `/EmbyNext/Admin/*` 新接口均使用 `requireAdmin`；Facets/Genres 仅要求登录。**未改数据库 schema**。
- 行为约束：元数据 PATCH 只更新数据库并保留演员外部 ID；WriteNFO 原子写回并默认异步重扫；只读媒体目录时 WriteNFO 返回 `WriteFailed` 且不留临时文件；标签/类型重命名与删除为数据库级操作。
- 设置：服务名与缓存上限立即生效并持久化；`scanOnStart` 写入 DB，下次启动优先于环境变量。

**验证**
- 新增 Go 测试全部通过；`go build ./...`、`go vet ./...`。
- 覆盖权限、校验错误、缺失资源 404、清空字段、合并去重、跨 Server 实例持久化、日志过滤与尾部截取、跨平台磁盘容量（Windows 测试实测；Linux 目标交叉编译 `GOOS=linux go build ./...` 通过）。

**遗留**
- 前端 6 个规划中页面与「存储与缓存」的磁盘容量展示尚未接入这些接口（当前仍为占位/旧文案）。
- `WriteNFO` 覆盖式写入不保留未建模的 NFO 字段；批量重写 NFO 未提供（逐片调用）。
- 标签/演员的数据库级修改不会自动同步磁盘 NFO，重扫被修改的 NFO 时可能回退，需通过 WriteNFO 落盘。


## 阶段 5：占位页面接入真实接口（2026-12-31）

**新增 / 修改文件**
- `web/src/views/admin/AdminFiles.vue`、`AdminDuplicates.vue`、`AdminMetadata.vue`、`AdminPeople.vue`、`AdminSettings.vue`、`AdminLogs.vue`：替换 6 个占位页；删除 `PlannedModule.vue`。
- `web/src/views/admin/AdminStorage.vue`：接入 `/EmbyNext/Admin/Storage`（磁盘容量、索引计数、数据库/日志/缓存目录），保留内存与缓存清理。
- `web/src/views/media/PeopleView.vue`、`TagsView.vue`：基于 `/EmbyNext/Facets` 的演员目录与类型/标签目录。
- `web/src/components/media/MovieBrowser.vue`：支持 `genre` 查询参数过滤与类型芯片清除。
- `web/src/router/index.js`、`web/src/layouts/AdminLayout.vue`、`MediaLayout.vue`：真实路由、导航分组（总览/媒体/资料/系统）、移除占位徽章、前台新增「演员」「标签」主导航。
- `web/src/styles/admin.css`、`media.css`：新页面组件样式与响应式规则。
- `internal/webui/webui.go`：`//go:embed all:static`，修复 Vite `_common-*.js` chunk 未嵌入导致后台加载 404。
- 测试：`web/tests/media-directory.test.js`、`web/tests/router.test.js` 路由表用例、`internal/webui/webui_test.go`。

**完成内容**
- 后台 6 个占位模块全部改为真实功能页，存储页接入磁盘与目录统计；前台演员/标签目录替换占位并进入主导航；类型目录可筛选浏览。
- 未新增或修改任何后端 API 与数据库 schema；`webui.go` 仅修正静态资源嵌入规则。

**验证**
- `cd web && npm test`：12/12 通过；`npm run build` 成功。
- `go test ./internal/webui`、`go test ./... -count=1`、`go vet ./...` 通过。
- Headless Chrome（真实 Go 服务 + 51 部影片夹具）走查：文件列表与详情抽屉、重复分组与空状态、元数据编辑保存并在写入 movie.nfo 后确认磁盘文件与重扫、演员/类型/标签页、重命名/合并弹窗、系统设置、日志、存储容量、前台演员/标签/类型筛选、普通账号访问后台 403；控制台错误 0；截图确认视觉一致。

**遗留**
- 日志自动刷新为轮询（5s），暂无流式推送；批量重写 NFO、后台操作审计日志未实现。
- 演员与标签的数据库级修改不自动回写 NFO，仍需在元数据维护中写回。


## 阶段 6：代码审查整改（2026-12-31）

- 安全：`compat_misses` 有界队列且仅记录已认证请求；登录失败限流、bcrypt 并发上限、密码 ≥8 位；`/Users/Public` 限流；合集创建者/管理员权限；全站安全响应头与 CSP；WS Origin 校验；内部错误脱敏；数据目录/日志权限收紧。
- 正确性：优雅关闭等待 Shutdown 与扫描结束；写队列支持请求 ctx、panic 恢复并回滚；Schema v3 `nfo_dirty` 与 UI 标记；NFO 写回 `.bak` 备份；图片缓存 `GetOpen` 避免淘汰竞态。
- 性能：Facets 快照缓存与失效；重复检测窗口查询（约 300→6 查询）+ 缓存；缓存统计内存化、按 90% 水位批量淘汰；`GlobalStats` 单 SQL + 部分索引；`last_seen_at` 批量落库；WS 轻量 token 校验；合集批量 SQL；设置原子写；静态资源 gzip + immutable 缓存；扫描正则预编译。
- 前端：标签/分页工具提取；元数据差量校验纯函数与 Vitest；`AdminResources` 迁移 `/EmbyNext/Admin/Resources`；`content-visibility` 优化长列表；清理死样式；概览/扫描轮询 5 秒。
- 详情与遗留见 `docs/fix-summary-2026-12-31.md`。
