# EmbyNext 前后台架构拆分方案（已确认并实施）

> 目标：把当前单一 Web 控制台拆成 **影视媒体中心（前台）** 与 **媒体管理中心（后台）** 两个独立体验。  
> 约束：同一项目、同一后端 API / 数据库 / 业务逻辑；不修改后端接口与数据库；不删除或弱化现有功能。  
> 状态：**已确认并实施（2026-12-30）**，实际落地情况见文末「9. 实施结果」。
>
> 确认决策：
> 1. **不需要电视剧**：不建设剧集数据模型与入口。
> 2. **允许引入 Vue 与前端 UI 框架**：采用 Vue 3 + Vite + Vue Router；管理端使用 Naive UI（仅进入后台时按需加载），前台采用自研影视组件与独立主题。
> 3. **首期只使用现有 API**：文件管理、重复文件、元数据维护、演员与标签管理、系统设置、日志保留为「规划中」占位页，列出所需后端接口。
> 4. **详情页技术信息保留在页面底部**：版本 / 资源 / 文件 / CD 分段在影视详情页底部完整展示。

## 1. 现状检查

### 1.1 前端文件（`internal/webui/static/`，原生 JS，无构建、无框架）

| 文件             | 规模     | 现状                                                                                |
| -------------- | ------ | --------------------------------------------------------------------------------- |
| `index.html`   | 25 行   | 单一外壳：`#sidebar` + `#topbar` + `#view` + `#drawer-root` + `#modal-root` + `#toast` |
| `style.css`    | 1375 行 | 一套深色影视主题，前台页面与管理页共用                                                               |
| `app.js`       | 1672 行 | 单个 IIFE：state / api / ws / 登录 / 外壳 / 卡片 / 海报墙 / 详情 / 合集 / 管理台 / 路由 全部混在一起         |
| `app.test.cjs` | 87 行   | Node `vm` 直接加载 `app.js`，含 4 个 UI 行为测试（首页合集跳转、搜索竞态、收藏/已看跨端同步）                      |

### 1.2 现有路由（hash 路由）

`#/` 首页 · `#/library/:id` 媒体库 · `#/search?q=` 搜索 · `#/favorites` 收藏 · `#/watched` 已看 · `#/item/:id` 详情 · `#/collections` 合集列表 · `#/collection/:id` 合集详情 · `#/admin` 管理控制台 · `#/login`

### 1.3 静态入口

`webui.go` 对 `/`、`/index.html`、`/admin`、`/admin/` 返回 `index.html`，`/static/*` 提供静态文件；`//go:embed static` 支持子目录。**新增前端模块与主题文件无需改 Go 代码。**

### 1.4 后端可用能力（本次不改）

- **浏览**：`Views`、`Items`（`ParentId` / `SearchTerm` / `Filters` / `Genres` / `Years` / `Person` / `PersonIds` / `SortBy` / `SortOrder` / `StartIndex` / `Limit`）、`Latest`、`Resume`、`Counts`、详情、`Resources`、电影所属合集、`Collections` CRUD、`Search/Hints`、图片、WebSocket。
- **用户状态**：收藏、已看、`UserData`。
- **管理**：`/EmbyNext/Admin/*` —— `Status`、`Libraries`、`Scan`、`ScanRuns`、`CompatMisses`、`Anomalies`、`Users`（增/删/改密）、`Cache/Clear`；**全部已有 `requireAdmin` 校验**。

### 1.5 关键能力缺口（决定哪些页面能真实落地）

| 目标模块      | 现状                                                                         | 结论                           |
| --------- | -------------------------------------------------------------------------- | ---------------------------- |
| 电视剧       | 数据模型只有 `movies / versions / resources / media_files`，无剧集、季、集               | 无法真实实现，需后端建模                 |
| 演员目录      | 详情 `People` 含 `Id: p<id>`；`Items` 支持 `PersonIds` 过滤；无演员列表接口                | 演员作品页可做，演员目录页缺接口             |
| 标签 / 类型目录 | 详情有 `Genres` / `Tags`；`Items` 支持 `Genres` 过滤与关键词搜标签；`/Genres` 为空实现，无标签枚举接口 | 详情跳转式筛选可做，目录页缺接口             |
| 资源 / 文件总表 | 仅 `GET /EmbyNext/Items/{id}/Resources`（单片）                                 | 影片维度资源页可做（按需取详情）；全局文件管理缺列表接口 |
| 重复文件      | 无                                                                          | 需后端检测接口                      |
| 元数据维护     | 扫描只读 NFO，无写接口                                                              | 需写接口（NFO + DB 回写）            |
| 演员 / 标签管理 | 无写接口                                                                       | 需管理接口                        |
| 存储管理      | 有图片缓存 / 内存统计与库路径、挂载状态；无磁盘容量 / 占用接口                                         | 缓存与运行信息可做，磁盘容量缺接口            |
| 系统设置 / 日志 | 无设置读写接口、无日志查询接口                                                            | 需接口                          |

## 2. 归属划分

### 2.1 前台：影视媒体中心（Media Center）

首页、电影（全部 / 按媒体库）、搜索、影视详情、收藏、已看、合集（浏览 + 管理）、剧照、演员作品页（由详情点入）、登录。

- 定位：观影浏览与媒体发现；沉浸式背景、海报墙、精致动效；**弱化管理工具存在感**。
- 管理入口只出现在用户头像菜单中的「媒体管理后台」（仅管理员可见），不占主导航。

### 2.2 后台：媒体管理中心（Admin）

首期可真实落地（现有 API 支撑）：

- **概览**：索引统计、内存 / 缓存 / 协程 / WS、扫描状态、最近扫描、近期待办数字。
- **媒体库**：名称、路径、类型、影片数、在线 / 不可达状态（只读）。
- **扫描任务**：扫描历史表、触发扫描、运行中状态轮询刷新。
- **媒体资源**：影片维度表格（标题、番号、年份、评分、海报有无、入库时间，服务端分页 + 搜索 + 排序 + 筛选），点击行打开资源抽屉查看版本 / 资源 / 文件 / 分段 / 异常。
- **异常与兼容**：分段待核对 + 兼容性缺失记录。
- **账号**：新增、重置密码、删除（保留管理员权限校验）。
- **存储与缓存**：图片缓存文件数 / 占用 / 上限 / 清空、内存与堆、媒体库挂载状态（不含磁盘容量）。

预留（后端缺接口，导航中标记「规划中」，点击展示所需接口说明，不展示假数据）：

- 文件管理、重复文件、元数据维护、演员与标签管理、系统设置、日志。

### 2.3 功能迁移对照

| 现有功能                                 | 新归属 | 变化                                         |
| ------------------------------------ | --- | ------------------------------------------ |
| 首页 Hero / 媒体库卡片 / 最近入库               | 前台  | 视觉升级为影视首页                                  |
| 媒体库海报墙 / 列表 / 搜索 / 筛选排序 / 无限滚动       | 前台  | 统一为「电影 / 搜索 / 收藏 / 已看」                     |
| 批量收藏 / 取消收藏 / 标记已看 / 取消已看            | 前台  | 保留（用户维度操作）                                 |
| 详情 Hero / 演员 / 剧照 / 合集 / 版本资源        | 前台  | 更沉浸；技术明细默认折叠（见待确认第 4 项）                    |
| 合集浏览 / 新建 / 重命名 / 删除 / 成员管理          | 前台  | 保留                                         |
| 管理控制台（Tabs：概览 / 媒体库与扫描 / 异常与兼容 / 账号） | 后台  | 拆为独立页面，旧 `#/admin` 重定向到 `#/admin/overview` |
| 登录 / 会话 / WebSocket                  | 共用  | 同一 token；进入后台需管理员权限                        |

## 3. 路由规划

### 3.1 前台路由（保持旧链接可用）

| 路由                                 | 页面   | 说明                                                           |
| ---------------------------------- | ---- | ------------------------------------------------------------ |
| `#/`                               | 首页   | 保持                                                           |
| `#/movies`                         | 电影   | 新增：全部电影 + 媒体库切换；支持 `?library=`、`?sort=`、`?order=`、`?filter=` |
| `#/library/:id?name=`              | 媒体库  | 保留兼容，内部复用电影页并预设 `parentId`                                   |
| `#/search?q=`                      | 搜索   | 保持                                                           |
| `#/favorites`                      | 收藏   | 保持                                                           |
| `#/watched`                        | 已看   | 保持                                                           |
| `#/person/:personId?name=`         | 演员作品 | 新增：用 `PersonIds` 过滤，详情页人物卡片点击进入                              |
| `#/item/:id`                       | 影视详情 | 保持                                                           |
| `#/collections`、`#/collection/:id` | 合集   | 保持                                                           |
| `#/login?next=`                    | 登录   | 增加登录后回到原目标                                                   |
| `#/series`、`#/people`、`#/tags`     | 预留   | 首期不挂主导航，展示「待后端支持」说明页                                         |

### 3.2 后台路由（全部 `#/admin` 前缀）

| 路由                                                                      | 页面    | 数据来源                                                                                             |
| ----------------------------------------------------------------------- | ----- | ------------------------------------------------------------------------------------------------ |
| `#/admin` → `#/admin/overview`                                          | 重定向   | —                                                                                                |
| `#/admin/overview`                                                      | 概览    | `/EmbyNext/Admin/Status`、`ScanRuns`、`CompatMisses`、`Anomalies`                                   |
| `#/admin/libraries`                                                     | 媒体库   | `Admin/Status.libraries` 或 `Admin/Libraries`                                                     |
| `#/admin/scans`                                                         | 扫描任务  | `Admin/ScanRuns` + `POST Admin/Scan` + `Status.scannerRunning`                                   |
| `#/admin/resources`                                                     | 媒体资源  | `GET /Users/:uid/Items`（或 `/Items`）+ `EmbyNext/Items/:id/Resources`（抽屉按需）+ `Admin/Anomalies`（标记） |
| `#/admin/issues`                                                        | 异常与兼容 | `Admin/Anomalies`、`Admin/CompatMisses`                                                           |
| `#/admin/users`                                                         | 账号    | `Admin/Users` 增删改密                                                                               |
| `#/admin/storage`                                                       | 存储与缓存 | `Admin/Status`（缓存 / 内存 / 库状态）+ `POST Admin/Cache/Clear`                                          |
| `#/admin/files`、`/duplicates`、`/metadata`、`/people`、`/settings`、`/logs` | 规划中   | 展示所需接口说明                                                                                         |

直接访问 `/admin` 路径时，前端在 boot 阶段改写为 `#/admin/overview`（仅客户端逻辑，不改 Go）。

### 3.3 权限与守卫

- 路由守卫：进入 `#/admin/*` 前校验登录态与 `User.Policy.IsAdministrator`；未登录 → `#/login?next=...`；非管理员 → 渲染 403 页面，不渲染后台导航。
- 后端 `requireAdmin` 原样保留，是最终权限边界；前端守卫只负责体验。
- 后台顶栏提供「返回媒体中心」；前台不展示后台导航，仅管理员头像菜单出现入口。

## 4. 布局与视觉区分

| 维度      | 前台 · 影视媒体中心                                                               | 后台 · 媒体管理中心                                                                            |
| ------- | ------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| 参考      | Emby / Plex / Apple TV                                                    | Linear / Raycast / 专业媒体工具                                                              |
| 外壳      | 悬浮顶部导航（透明 → 滚动玻璃态）+ 移动端抽屉；**无常驻侧边栏**                                      | 独立 `AdminLayout`：固定左侧栏 232px（分组导航）+ 48px 顶栏（面包屑、后台搜索、返回媒体中心、用户菜单）                      |
| 主色      | 深蓝黑 + 影视渐变光晕 + 剧照取色氛围                                                     | 中性石墨灰 + 单一功能强调色，无背景图、无光晕                                                               |
| 字号 / 密度 | 展示型大标题，宽松间距，海报为主体                                                         | 13px 基准，紧凑间距，数据与表格为主体                                                                  |
| 圆角 / 边框 | 16–20px 大圆角，柔和玻璃边框/阴影                                                     | 8px 小圆角，清晰 1px 边框，扁平分层                                                                 |
| 动效      | 120–250ms，海报悬停放大 / 阴影增强、Hero 淡入、抽屉滑入                                      | 100–160ms，仅 Tab、浮层、行悬停，不逐行动画                                                           |
| 组件      | PosterCard、BackdropHero、FilterChips、InfinitePosterGrid、PersonCard、版本/资源卡片 | DataTable（吸顶表头 / 行选择 / 排序 / 服务端分页）、FilterToolbar、BulkBar、Pager、StatTile、KV、Drawer 资源详情 |

实现方式：`index.html` 内保留两个挂载根 `#media-root` 与 `#admin-root`，按路由切换显示；`body[data-app="media"]` / `body[data-app="admin"]` 切换主题作用域。两套 CSS 变量与布局样式分别写在 `media.css` 与 `admin.css`，核心交互样式放 `tokens.css`。

## 5. 组件复用与代码结构

### 5.1 分层复用

| 层          | 内容                                                                                                | 前台                                                                                               | 后台                                                                               |
| ---------- | ------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------- |
| core（完全共享） | `api`（token/401 处理/错误规整）、会话、WebSocket、路由与守卫、`openModal/openDrawer` 机制、`toast`、格式化、SVG 图标、空/错/骨架状态 | ✓                                                                                                | ✓                                                                                |
| 主题         | `tokens.css`（间距 / 缓动 / z-index / 通用 reset）+ 各自主题文件                                                | `media.css`                                                                                      | `admin.css`                                                                      |
| 布局         | 两套独立 Layout，不共用 DOM 结构                                                                            | MediaLayout（顶部导航）                                                                                | AdminLayout（侧栏 + 顶栏）                                                             |
| 业务组件       | 影视向组件只在 `media/`；表格与管理组件只在 `admin/`                                                               | PosterCard、BackdropHero、InfinitePosterGrid、FilterChips、PersonCard、ResourceBlock、CollectionDrawer | DataTable、FilterToolbar、BulkBar、Pager、StatTile、KVGrid、StatusBadge、ResourceDrawer |
| 浮层         | 同一套打开 / 关闭 / Esc / 焦点机制，按 `body[data-app]` 套用不同视觉                                                 | 玻璃质感弹窗 / 右侧抽屉                                                                                    | 紧凑型表单弹窗 / 资源详情抽屉                                                                 |

不把前台海报卡片、Hero 等组件带进后台；后台行内只用小缩略图与数据列。

### 5.2 目标目录（仍为原生 JS，无构建）

```
internal/webui/static/
  index.html
  css/
    tokens.css        # 通用 reset、间距/缓动变量、浮层/Toast 基础
    media.css         # 前台影视主题、顶部导航、海报墙、详情、合集
    admin.css         # 后台 AdminLayout、表格、工具栏、分页、统计卡片
  js/
    core.js           # 命名空间 EN、api/会话/WS、router + 守卫、浮层、toast、格式化、图标
    media-shell.js    # MediaLayout、登录页、导航 / 用户菜单 / 全局搜索
    media-pages.js    # 首页、电影/搜索/收藏/已看、演员作品、详情、合集（可按页继续拆分）
    admin-shell.js    # AdminLayout、守卫、DataTable/Pager/Toolbar/StatTile 等后台组件
    admin-pages.js    # 概览、媒体库、扫描、资源、异常、账号、存储、规划中说明页
    app.js            # 启动、路由表注册、按前缀切换挂载根与主题
```

- 各文件通过 `window.EN` 命名空间挂载，保持 IIFE 风格，不引入框架、不引入构建步骤。
- 后台脚本与样式可在首次进入 `#/admin` 时按需注入（前台首屏不加载后台代码）；若嫌复杂也可直接随页面加载，二选一在实施时按测试成本决定。
- `app.test.cjs` 改为按 `index.html` 相同顺序把 `core.js / media-*.js / admin-*.js / app.js` 加载进 `vm`，保留原 4 个测试，新增：非管理员访问 `#/admin` 被拦截、管理员进入后台切换 `data-app`、`#/movies` 与 `#/person/:id` 请求参数正确。

## 6. 性能方案（10 万级媒体库）

- **不一次性渲染全库**：前台沿用服务端分页 + `IntersectionObserver` 无限滚动（60/页），保留请求取消（`AbortController`）与序号防竞态；后台 `DataTable` 采用服务端分页（50/页）+ 页码跳转，而不是无限滚动。
- **按需取数**：后台资源抽屉只在打开时请求 `/EmbyNext/Items/:id/Resources`；各后台页面只请求本页所需接口；扫描进行中才轮询状态。
- **DOM 控制**：事件委托而非逐行绑定；后台表格固定列宽 + 文本截断；海报图继续 `loading="lazy" decoding="async"` 并复用现有缩略图缓存（按需 120 / 320 / 480 / 1600 宽）。
- **筛选体验**：后台搜索 250ms 防抖，筛选变化取消旧请求；筛选条件写入 hash/查询参数，可返回、可分享。
- **动效成本**：只用 `transform` / `opacity`，时长 120–250ms；后台不逐行动画；全站保留 `prefers-reduced-motion` 降级。
- **不回归后端**：不改分页、排序、索引与 7 万条基准测试；后台表格复用现有 `Items` 服务端分页排序。

## 7. 实施阶段（确认后执行）

| 阶段 | 内容                                                                           | 验收                                                             |
| -- | ---------------------------------------------------------------------------- | -------------------------------------------------------------- |
| 0  | 抽出 `core.js`、双挂载根、路由表与守卫；页面逻辑暂不换视觉，旧路由全部可用；适配 `app.test.cjs`                 | 原 4 个测试 + 新增守卫测试通过；`go test ./...` 通过                          |
| 1  | 前台 MediaLayout + 影视主题；首页 / 电影 / 搜索 / 收藏 / 已看 / 演员作品 / 详情 / 合集迁移；弱化后台入口       | Chrome Headless 桌面 + 移动端走查；路由、搜索、分页、批量操作、详情、合集、WS 同步无回归        |
| 2  | 后台 AdminLayout + 后台主题；概览 / 媒体库 / 扫描 / 媒体资源 / 异常与兼容 / 账号 / 存储与缓存；规划中页面说明；权限守卫 | 管理员可进、普通账号被拦截（页面 + 接口 403）；表格分页、搜索、资源抽屉、扫描触发、账号操作正常            |
| 3  | 细节收口：动效与降级、空/错/加载态、响应式、可访问性；更新开发日志并按阶段提交                                     | `node --check`、Node UI 测试、`go vet`、`go test ./...`；视觉走查；提交记录清晰 |

不触碰 `internal/emby`、`internal/store`、`internal/scanner`、`internal/images` 与数据库。

## 8. 待确认事项                                                                                                       

1. **首期范围**：是否按「仅用现有 API」实施——后台先上线可真实取数的 7 个页面，文件管理 / 重复文件 / 元数据维护 / 演员标签管理 / 系统设置 / 日志以「规划中」占位并列出所需接口，待另行确认后端扩展？推荐：是。
2. **前台导航形态**：是否同意去掉常驻侧边栏，改为悬浮顶部导航 + 移动端抽屉（更像 Emby / Apple TV），后台保留独立左侧栏？推荐：是。
3. **暂缺模块**：电视剧、演员目录、标签目录首期不挂主导航（仅预留路由与说明页）；详情页演员可点击进入「演员作品页」（现有 `PersonIds` 可用）。是否接受？
4. **详情页技术信息**：版本 / 资源 / 文件路径是保留在详情页（默认折叠为「技术信息」），还是只保留版本与分段摘要、完整文件清单移到后台资源抽屉？推荐前者，避免弱化现有功能。
5. **后续后端接口清单**（本次不做，仅备案）：`Facets`（类型 / 标签 / 演员枚举及计数）、全局资源 / 文件列表（含资源数、缺海报、缺 NFO 等字段）、重复文件检测、元数据写接口、演员标签管理、存储容量统计、设置读写、日志查询、剧集数据模型。

## 9. 实施结果（2026-12-30）

### 9.1 技术栈与目录

- `web/`：Vue 3 + Vue Router（hash 路由）+ Vite；管理端使用 Naive UI（`NDataTable` / `NModal` / `NDrawer` / `NInput` / `NSelect` / `NConfigProvider`），仅在进入 `#/admin/*` 时懒加载；影视媒体中心不使用通用 UI 框架组件，保持独立主题与组件体系。
- `web/src/layouts/MediaLayout.vue` / `AdminLayout.vue`：两套独立布局；`#media` 之外不再共用侧边栏与顶栏。
- `web/src/views/media/`：`HomeView`、`BrowseView`（电影 / 媒体库 / 搜索 / 收藏 / 已看 / 演员作品共用 `MovieBrowser`）、`DetailView`、`CollectionsView`、`CollectionDetailView`、`LoginView`、`ForbiddenView`、`MediaPlaceholderView`。
- `web/src/views/admin/`：`AdminOverview`、`AdminLibraries`、`AdminScans`、`AdminResources`（服务端分页 50/页 + 资源抽屉）、`AdminIssues`、`AdminUsers`、`AdminStorage`、`PlannedModule`。
- `web/src/components/media/`：`PosterCard`、`MovieRow`、`MovieBrowser`、`PersonCard`；`web/src/components/common/`：`AppIcon`、`AppModal`、`SideDrawer`、`ToastHost`。
- `web/src/api/client.js`、`web/src/stores/events.js`：共享 API、会话、WebSocket 用户事件；`web/src/utils/format.js`、`web/src/styles/{tokens,media,admin}.css`。
- 构建产物输出到 `internal/webui/static/` 并随仓库提交，`go build` / Docker 构建无需 Node；`webui.go`、`internal/emby`、`internal/store`、`internal/scanner`、`internal/images` 均未修改。
- 测试从 Node `vm` 单文件测试迁移到 Vitest（`web/tests/router.test.js`、`web/tests/movie-browser.test.js`）。

### 9.2 路由落地

- 前台：`#/`、`#/movies`、`#/library/:id`、`#/search`、`#/favorites`、`#/watched`、`#/person/:personId`、`#/item/:id`、`#/collections`、`#/collection/:id`、`#/login`、`#/forbidden`；`#/people`、`#/tags` 为说明占位（不挂主导航）；无电视剧入口。
- 后台：`#/admin` 重定向 `#/admin/overview`；`libraries`、`scans`、`resources`、`issues`、`storage`、`users` 为可用页面；`files`、`duplicates`、`metadata`、`people`、`settings`、`logs` 为规划中占位。
- 直接访问 `/admin` 路径由客户端改写并替换到 `#/admin/overview`；非管理员访问后台路由渲染独立 403 页且不渲染后台导航；接口层 `requireAdmin` 保持不变。

### 9.3 验收

- `cd web && npm test`：8 个用例通过（路由守卫 5、列表竞态与跨端同步 3）。
- `go vet ./...`、`go test ./... -count=1` 通过（后端未改动）。
- Headless Chrome（1440×960 与 390×844）走查：登录、首页、电影海报墙/列表、详情与底部技术信息、合集创建、后台概览/媒体库/扫描/媒体资源/资源抽屉/异常/账号/存储/规划中、`/admin` 直达、移动端导航、普通账号访问后台被拦截并渲染 403；控制台无 JS 异常。
- 管理端操作实测：触发用户新增弹窗并创建账号成功（重复用户名返回错误提示并保持弹窗）、资源搜索、批量选择浮条。

### 9.4 遗留（已由第 10 节解决）

- ~~规划中模块（文件管理、重复文件、元数据维护、演员与标签管理、系统设置、日志）仍依赖后端接口~~ → 第 10 节已全部接入真实接口。
- ~~磁盘容量统计需 `GET /EmbyNext/Admin/Storage`~~ → 第 10 节已接入。
- ~~演员目录、标签目录缺后端枚举接口~~ → 第 10 节已接入 `/EmbyNext/Facets` 并挂入主导航。
- Docker 512 MiB 容器内存曲线、Hills/VidHub 真机回归未在本轮执行（本轮未改后端）。


## 10. 占位页面接入真实接口（2026-12-31）

在后端补全接口后，前端所有占位页面已替换为真实页面，并修复静态资源嵌入缺陷。

### 10.1 后台（媒体管理中心）

- `AdminFiles.vue`：文件管理，`GET /EmbyNext/Admin/Files` 服务端分页（50/页），支持关键词、媒体库、资源状态、CD 分段筛选与排序；点击行调用 `GET /Files/{id}` 打开文件详情抽屉（路径、大小、分段、资源状态、异常原因、所属影片）。
- `AdminDuplicates.vue`：重复文件，`GET /Admin/Duplicates`（每类分组数 20/50/100 可调），番号 / 标题+年份 / 同文件名+大小三分类 Tabs，组内明细表与当前分类客户端过滤、空状态说明。
- `AdminMetadata.vue`：元数据维护，`GET /Admin/Resources` 影片搜索分页；`GET /Admin/Metadata/{id}` 加载编辑抽屉（基础信息、类型/标签逗号输入、演职人员增删行）；`PATCH /EmbyNext/Items/{id}` 仅提交与当前值的差量，前端按后端规则校验；`POST /Admin/Metadata/WriteNFO` 确认弹窗可勾选写入后重扫。
- `AdminPeople.vue`：演员与标签，`GET /Admin/People` 演员分页搜索/类型筛选/排序；`PATCH /People/{id}` 重命名与搜索选择目标合并；`GET /EmbyNext/Facets` 聚合类型/标签卡片列表，`POST /Admin/Facets/Rename|Delete` 重命名（含合并去重）与删除。
- `AdminSettings.vue`：系统设置，`GET/PUT /Admin/Settings` 编辑服务名称、图片缓存上限（8–16384 MiB）、启动时扫描；保存后同步 `session.server.ServerName`；展示只读启动配置 KV。
- `AdminLogs.vue`：日志，`GET /Admin/Logs` 支持行数（100–2000）、级别、关键词过滤，5 秒自动刷新开关、文件大小/截断提示、按级别着色与行号。
- `AdminStorage.vue`：接入 `GET /Admin/Storage`，新增媒体库磁盘容量/可用空间/索引计数表（含使用率进度条与采集失败降级）、数据库/WAL/SHM、日志目录、图片缓存目录与 7 项指标卡；保留内存、图片缓存清理与阈值调整入口。
- 路由与导航：6 个占位路由改为真实组件，`PlannedModule.vue` 删除；后台导航移除「规划中」徽章，分组调整为 总览 / 媒体 / 资料 / 系统。

### 10.2 前台（影视媒体中心）

- `PeopleView.vue`：演员目录，`GET /EmbyNext/Facets` 演员分页（60/页，加载更多）、姓名搜索（350ms 防抖），卡片展示姓名/类型/作品数并跳转演员作品页。
- `TagsView.vue`：标签目录，展示类型与标签聚合计数，支持客户端过滤；点击类型跳转 `#/movies?genre=<name>`，点击标签跳转 `#/search?q=<name>`。
- `MovieBrowser.vue` 支持 `genre` 查询参数（`Genres` 过滤），标题显示类型名并提供清除类型筛选按钮。
- `MediaLayout.vue` 主导航新增「演员」「标签」（移动端抽屉同步），`#/people`、`#/tags` 不再使用占位页。

### 10.3 构建与测试

- 修复 `internal/webui/webui.go`：`//go:embed static` → `//go:embed all:static`。Vite 产出的公共 chunk `_common-*.js` 以 `_` 开头，按 Go embed 规则会被默认忽略导致后台按需加载 404；新增 `internal/webui/webui_test.go` 校验 index 入口与所有 chunk 相对依赖均存在。
- 前端测试 12 个通过：新增 `media-directory.test.js`（演员目录分页与链接、标签目录跳转类型/标签）与路由表测试（6 个后台真实页面 + 演员/标签非占位）。
- 真实服务 + Headless Chrome 走查：后台 6 个新页面 + 存储页 + 前台演员/标签/类型筛选页均正常渲染；实测文件抽屉、重复分组、元数据编辑保存、写入 movie.nfo（确认 NFO 文件更新并触发重扫）、演员重命名/合并弹窗、设置页、日志过滤、存储容量、普通账号访问后台跳转 403；控制台 JS 错误 0。

### 10.4 遗留

- 日志页无实时跟随（WebSocket/SSE），当前为手动/5 秒轮询刷新。
- 元数据写 NFO 为逐片操作，尚无批量重写入口；演员/标签的数据库级修改不会自动回写磁盘 NFO。
- 后台审计日志（谁在何时修改了元数据/设置/账号）尚未记录。
- Docker 512 MiB 容器内存曲线与 Hills/VidHub 真机回归仍未执行。
