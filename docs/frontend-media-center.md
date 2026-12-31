# 影视媒体中心与管理控制台

本次调整覆盖 Web 客户端和 Go 嵌入的静态资源。后端 API、数据库、权限规则、扫描与播放行为保持原样。

## 审查结果与取舍

| 原有行为 | 调整 |
| --- | --- |
| 已拆出两套路由，但入口始终加载前台布局和主题，后台导航另维护一份路由表 | 按路由加载两套布局，登录单独加载。后台侧栏与快速跳转从同一份路由元数据生成 |
| 首页精选与库统计挤占首屏，窄屏无法切换精选，海报在批量模式外缺少快捷操作 | 精选图、片名和简介构成主视觉。最近入库横向浏览，库入口移到下方。支持鼠标、键盘和触控 |
| 搜索草稿影响后续请求，修改查询会重建页面，返回深层结果时没有可恢复的滚动高度 | 只使用已提交的条件，筛选与排序写入 URL。等第一批数据确定高度后恢复历史位置 |
| 影片列表逐页追加全部 DOM，更新时线性扫描。只使用 CSS 跳过离屏绘制无法释放节点 | 海报墙和列表共享虚拟窗口。按 ID 查找缓存中的影片，同批状态事件合并处理 |
| 详情等待影片、版本和全部合集，多种请求任一慢都会影响首屏 | 先显示影片，再取技术信息与合集归属。支持分类跳转、分页检索合集和键盘翻看剧照 |
| 演员列表持续追加，合集列表及成员只请求固定数量 | 演员、合集、成员独立翻页。前后台类型与标签仅渲染当前分段 |
| 后台四个页面各自实现远程分页，重置和防抖可能重复请求 | 共享请求取消、错误、过滤与分页逻辑。资源、文件、元数据、演员表使用 Naive UI 虚拟行 |
| 概览平铺统计，文件与影片缺少批量整理入口 | 概览分为索引规模、资料覆盖率、运行状态和扫描记录。提供批量加入合集、复制、导出 JSON。后台标签页不可见时暂停扫描和日志轮询 |

## 交互与范围

- 前台按 `/` 搜索。详情中的类型使用 `Genres`，标签沿用 `SearchTerm` 的全文搜索行为。年份通过 `Years` 过滤。
- 海报墙和列表切换时保持当前位置。全选已加载只作用于本次筛选实际加载过的影片。收藏和已看仍调用单片 API，最多四个并发任务。
- 后台按 `Ctrl+K` 或 `⌘K` 跳转页面，或把关键词带到媒体资源和文件管理。批量操作只作用于当前页勾选项，文件加入合集按影片 ID 去重。复制与导出只在浏览器本地执行。清单可能包含本地路径，分享前请核对内容。
- 原有播放协商接口仍返回 501。前台提供详情、收藏、已看、合集和剧照浏览。没有接入额外播放服务。

## 大库性能

`web/src/composables/useMovieWindow.js` 以每页 60 条取数，保留最多 5 页完整影片对象。窗口根据容器宽度、视口高度和视图类型确定，最多挂载 120 个位置。已加载的 ID 与选中 ID 单独保存，随浏览过的结果数增长，切换筛选或退出页面时释放。

滚动监听按动画帧合并。滚动未跨行时不更新 Vue 列表。超长结果使用不超过 600 万像素的滚动轨道映射到逻辑行，避免浏览器无法绘制超大绝对定位偏移。海报比例、下方文字空间或列表行高改变时，需同步检查 `gridMetrics`、`.mc-slot` 以及 `web/tests/large-library.test.js`。

`web/src/composables/usePagedList.js` 处理目录与后台页面。表格默认每页 50 条，输入搜索延迟 300 毫秒发送，旧请求立即取消。日志每次展示 100 行。已有接口仍决定查询代价，特别是深偏移、排序、自由文本检索和聚合。`/EmbyNext/Facets` 最多返回各 500 个类型和标签，前端名称过滤在这部分结果内进行。

### 验证记录

使用本机 Edge 和拦截的模拟 API，按请求切片生成 100,000 条测试记录。未访问实际媒体目录或修改任何服务器数据。下表是一次运行的观测值，窗口大小和数据内容会影响实际结果。

| 场景 | 观测结果 |
| --- | --- |
| 1440 × 900 海报模式，首屏直接跳至末尾 | 首屏 42 张，末屏 33 张。只请求 `StartIndex=0` 和 `99960` |
| 查看第 100,000 部影片再返回 | 恢复在原列表末尾 |
| 1440 × 900 列表模式 | 最后一屏挂载 9 行，截图确认最后一条可见 |
| 390 × 844 海报模式 | 首屏挂载 12 张，末屏挂载 10 张，最后一部可见 |
| 同一页 50 条后台资源 | 启用虚拟行前后页面元素数分别为 2,376 和 817 |

另已检查 13 个后台页面入口。文件管理勾选两条属于同一影片的文件后，拦截到的添加合集请求只包含一个影片 ID。模拟 2,000 行日志时，页面同时挂载 100 行。

这些结果只说明浏览器端渲染和请求范围。真实数据库延迟、NAS 图片解码与网络吞吐量需在目标部署环境测量。

## 视觉素材

登录与无可用主视觉时使用内置 ImageGen 生成的原创背景，转码为 `web/src/assets/horizon.webp`。图标 `web/src/assets/mark.svg` 为本地矢量图。应用运行时无需访问外部图片服务。

<details>
<summary>背景图生成提示词</summary>

Use case: stylized-concept. A single immersive film still for a premium personal cinema web app, ultra wide 16:9 landscape, 2048x1152. Original photorealistic science fiction feature film, beautiful cinematic anamorphic cinematography. A solitary explorer in a worn pale EVA suit, small yet sharply readable, seen from behind, standing at x=70%, y=63% on a volcanic ridge overlooking a colossal, mist-filled alien fjord. A breathtaking gigantic pale ivory and warm copper ringed planet rises over distant peaks in the upper right, exquisite thin rings slice diagonally against a petrol teal sky, low amber sun, tiny sparkling dust and stars, spectacular layers of turquoise haze and subtle peach sunset along the horizon. Deep near-black rocky shadows at bottom and on left. Put all dramatic detail on the RIGHT two thirds, leave the left third very dark negative space for a login form to be placed separately. Artful, natural, analog grain, nuanced color, epic scale, grounded photographic realism, no neon. Full bleed artwork. No lettering, logos, UI, frames, collage, watermarks, text or typography.

</details>
