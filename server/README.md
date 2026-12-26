# pgext serve — PGEXT.CLOUD 自包含 Web 服务

单二进制交付：网页资产经 `go:embed` 内嵌，数据全部来自 PostgreSQL 的 `pgext` schema。

```bash
pgext serve                                    # 本地开发：postgres:///pgext（或 $PGURL）
pgext serve --db postgres://user@host/pgext    # 显式连接串
pgext serve --db mydb --listen :8080           # 库名简写 + 自定义端口
PGEXT_RELOAD_TOKEN=secret pgext serve           # 可选：启用带认证的手工刷新
pgext serve --site-url https://staging.example  # canonical/hreflang/sitemap 使用的对外域名
```

从 v1.11.3 起，服务按 `--db`、全局 `-d/--database`、环境变量 `PGURL`、`postgres:///pgext` 的顺序选择连接串。
如果原服务依赖旧的默认库 `data`，请在升级前为服务和维护脚本显式设置 `PGURL=postgres:///data`。
新建独立目录库时，用 `pgext init` 初始化目录和包矩阵。在与二进制版本相同的源码目录内，依次运行
`pgext doc load --dry-run` 和 `pgext doc load`，将中英文用法写入同一个数据库。
启动后可用 `GET /api/v1/ext/pg_ngt/doc?lang=zh` 验证中文正文。
从 v1.11.3 升级到 v1.12.0 时，表结构与已有扩展的 ID 均不变。新增的
`image_metadata`、`pg_bitbm25` 和 `pg_uri_rs` 在 Universe 中的 ID 分别为
`102568`、`102569` 和 `102570`。请按[独立目录更新步骤](../releases/v1.12.0.md#refresh-a-standalone-catalog)
更新两张目录表和双语文档。
从 v1.11.2 升级时，已有扩展的 ID 保持不变。新增的 `kyber` 在两张目录表中的 ID 均为 `2845`。
启动新版服务前，先备份目录库，再以模式属主执行 `pgext schema`。它会修正 17 组已知的包名和主扩展冲突，
同步相关文档的包名，并约束每个包只能有一个主扩展。遇到其他冲突时，升级事务会回滚，请先核对本地改动。
使用 `/api/v1/bootstrap` 的客户端应适配 `b37`，按 `pkg` 分组并读取 `lead_ext`，
不再读取顶层的 `package_leads` 和 `other_projects`。例如，`vector` 属于 `pgvector` 包，同名扩展 `pgvector` 属于 `rxpgvector` 包。
从 v1.11.0 或 v1.11.1 直接升级时，`pg_pinecone` 的 Universe ID 从 `102285` 变为 `1995`。
请按[独立目录更新步骤](../releases/v1.11.3.md#refresh-a-standalone-catalog)更新两张目录表、双语文档和包矩阵。
从 v1.9.2 或 v1.10.0 更新完整目录时，请先备份数据库，按[迁移步骤](../releases/v1.11.0.md#upgrade-the-standalone-catalog)迁移三个扩展的 ID，再加载新目录。

如需保留 v1.10.0 目录，请在启动新版服务前用 v1.12.0 CLI 依次执行 `pgext schema` 和 `pgext parse`，详见[升级步骤](../README.md#upgrade-package-ordering-from-v1100)。

首页统计来自当前数据库快照；可用 `GET /api/v1/meta` 查看计数，
`GET /api/v1/bootstrap` 为前端提供同一组数据。

## 生产运行

每个 `pgext serve` 进程提供完整页面、内嵌资源和 API，可独立启停，无需会话亲和。
服务需要可写的 PostgreSQL 数据库以保存计数。目录和包矩阵由维护端统一更新。
不需要迁移旧计数时，用 `--visits-file=` 跳过旧计数文件导入。

升级前先摘流，等待请求排空后再发送 SIGTERM。进程退出时会尝试提交剩余计数，异常退出可能损失未提交的增量。
`POST /api/v1/ext/{name}/visit` 每次调用都会增加计数，请关闭代理对此请求的自动重试。

恢复流量前逐个检查 `GET /healthz`、`/api/v1/meta`、矩阵、双语文档和计数日志。
快照刷新失败后进程会继续使用旧快照，需单独监控 `snapshot_age_seconds` 和 `visit counter` 警告。

## 首页数字口径

以下是 **2026-12-26** 的目录和包矩阵快照。各实例的实时计数可通过 `GET /api/v1/meta` 查看。

| 指标 | 当前值 | 计算口径 |
| --- | ---: | --- |
| 收录在册扩展 | 2,978 | `pgext.universe` 条目数 |
| 已打包扩展 | 638 | Universe 中 `packaged = true` 的条目，包含 contrib 与保留条目 |
| 矩阵软件包 | 467 | `pgext.pkg` 中处于活跃 PG/OS 目标的 `DISTINCT pkg` |
| Linux 目标 | 16 | `pgext.active_os` 包含 14 个维护中的构建目标和 EL8 的两个历史架构目标 |
| PG 大版本 | 5 | `pgext.active_pg` 条目；PG 15–19 |
| 矩阵槽位 | 37,360 | `pgext.pkg` 中处于活跃 PG/OS 目标的记录数，包含 `AVAIL`、`MISS`、`N/A` |

其中 34,037 个槽位为 `AVAIL`，0 个为 `MISS`，3,323 个为 `N/A`。
软件包族与扩展不是一一对应，contrib 随 PostgreSQL 交付，也不等于矩阵中的独立扩展包。
首页和筛选器按 `pgext.universe.packaged` 计数，扩展名与 `pgext.extension` 的已打包目录一致。
638 个扩展包含 73 个 contrib 模块，其余扩展归属 467 个独立包族。随 `polardb-17` 交付的 15 个组件在
Universe 中保留内核包来源和双语文档，标记为 `packaged = false`。扩展详情展示对应架构的
`polardb-17` 安装命令和实际制品。仅源码筛选排除这 15 个组件。

首页从快照读取目录行数、`CountPackaged`、`CountPackages`、活跃 OS/PG 数量和 `CountBuildSlots`。
浏览器在同一份 bootstrap 目录行上计算各项筛选计数。所有计数参与快照内容 ETag；仅矩阵统计变化也会
使 bootstrap 缓存失效，重复加载相同内容则保持 ETag。

## 架构

```
┌──────────────┐   go:embed    ┌────────────────────────────┐
│ web/          │──────────────▶│ pgext serve (:8432)        │
│  index.html   │               │  ┌──────────┐  ┌─────────┐ │   pgxpool   ┌────────────┐
│  js/*.js      │   /assets/*   │  │ Snapshot │  │ ttlCache│ │◀───────────▶│ PostgreSQL │
│  style.css    │               │  │ (内存快照)│  │ (响应缓存)│ │             │ pgext.*    │
└──────────────┘               │  └──────────┘  └─────────┘ │             └────────────┘
                               └────────────────────────────┘
```

三层缓存策略：

1. **Snapshot（`snapshot.go`）**——启动时把 `universe`、`category`、`active_pg/os`、
   `doc` 元数据与 `pkg` 的 AVAIL 目标整体载入内存（`atomic.Pointer` 原子换入），并预序列化
   `/api/v1/bootstrap` 载荷与同包家族摘要。列表、详情、维度聚合及首页的 PG × OS 精确筛选均零 SQL 应答。
   内容 ETag 不包含加载时间，相同数据刷新后浏览器缓存仍然有效。按 `--cache-ttl`（默认 5m）后台自动刷新。
2. **内存矩阵缓存（`matrix.go`）**——`/api/v1/matrix`（含 `?repo=pgdg|pigsty` what-if 视图）按需从
   `pgext.pkg`（及 `pgext.bin`/`repository`）以一条 `jsonb_object_agg` 聚合计算并常驻内存，
   跟随 `Snapshot` 失效，并在 `POST /api/v1/reload` 或启动预热时合并并发刷新请求。矩阵缓存只查询数据库，
   访问计数由独立的计数器定期写入。
3. **ttlCache（`cache.go`）**——逐扩展 `pkg` 矩阵、`bin` 文件表、`doc` 正文与发布历史按需查询后按规范键缓存；
   键包含内容版本与快照加载时间，因此文档、制品或发布历史单独更新，也会在下一次快照刷新后失效。

中间件（`middleware.go`）：访问日志（debug 级）、panic 恢复、只读 `/api/*` CORS、安全响应头、
gzip（204/304、HEAD 与图片/图标除外）。`POST /api/v1/reload` 默认关闭；仅在设置 `--reload-token` 或
`PGEXT_RELOAD_TOKEN` 后启用，并要求 `Authorization: Bearer …` 或 `X-PGEXT-Reload-Token`。
优雅退出：SIGINT/SIGTERM → `http.Server.Shutdown`（5s 期限）→ 等待访问计数器完成最后一次落盘。

## 语言、服务端渲染与页面元数据

英文页面在根路径，中文页面在 `/zh` 前缀下：`/ext/vector` 与 `/zh/ext/vector`，首页为 `/` 与 `/zh/`。
页面语言只由 URL 决定。旧的 `?lang=zh|en` 界面语言开关会 301 到对应语言路径并保留其余查询串；
首页的 `?lang=C` 等实现语言筛选不受影响。Hugo 时代的旧路由在两种前缀下都保留重定向，目标继承语言前缀。

`/ext/{name}` 与 `/pkg/{pkg}` 由服务端渲染正文（`detail.go`，原 `web/js/detail.js` 的移植，保留同样的
章节 id、CSS 类与交互钩子）：完整记录取自快照，可用性矩阵、制品、发布历史与用法文档走与 API 相同的查询与
`ttlCache` 缓存键；某项查询失败只影响对应章节。用法文档由 goldmark（GFM）渲染（`markdown.go`）：
标题锚点带 `doc-` 前缀并从 h3 起、`> [!NOTE]` 等 Alert、带语言标签与复制按钮的代码块（SQL / shell / 配置键值轻量高亮）、
表格横向滚动容器；只放行 http(s)、mailto、站内与锚点链接，图片仅限 http(s)，原始 HTML 一律按文本显示。
所有页面共用 Go 输出的导航、页脚与语言链接。`main#app[data-ssr]` 标明页面类型。

| 页面 | 初始 HTML | 浏览器交互 |
|---|---|---|
| `/` | Hero、六项统计、查询框、画布、`noscript` 扩展列表 | `#dynamic` 筛选、排序和卡片，宇宙点阵 |
| `/list`、`/list/{dim}` | 分类卡、维度索引和样例表 | 搜索表内取值 |
| 分类、语言、许可证落地页 | 取值导航、计数、精选卡片和成员表 | 悬浮卡 |
| `/pg/{n}`、`/os/{target}` | 取值导航及全局矩阵的 HTML 切片 | 普通链接 |
| `/matrix`、`/repo/{value}` | 标题、导语、导航和矩阵容器 | 画布、搜索、状态筛选；PGDG/PIGSTY 用独立矩阵，CONTRIB/MIXED 根据目录包族筛选全局矩阵 |
| `/about`、404 | 完整说明、代码示例或错误正文 | 复制及全站导航 |

`dimensions.go` 使用快照顺序的前四个成员作页面样例，按各维度的展示顺序排列取值。JSON 维度 API 保持按计数排序，样例只收录有星标的成员。
PG/OS 切片每次解码内存中的矩阵载荷，使用与 API 相同的矩阵缓存。历史 PG 大版本仍可展示支持它的扩展数，矩阵区域显示空提示。

HTML 外壳 `web/index.html`（Go `html/template`）按 URL 填好 `<head>`（`seo.go` 的 `classifyPage`，全部读内存快照）：

- title / description / `og:*`：扩展页取 `en_desc` / `zh_desc`，软件包页取主扩展描述，维度落地页附收录数与已打包数；
- canonical 与 hreflang：同一路径的英文与 `/zh` 版本互为备选，`x-default` 指向英文；canonical 一律去掉查询串；
- 状态码与 not-found 判定一致：不存在的扩展、软件包、维度取值或路径返回 404 + `noindex`；所有 HTML 404 均带找不到页正文；未知 `/api/*` 仍返回 JSON 404；
- 页面标题和元数据始终取自服务端，首页筛选修改查询串时 canonical 仍指向相应语言的首页。

`GET /robots.txt` 屏蔽 `/api/` 并给出站点地图地址。`GET /sitemap.xml` 列出首页、矩阵、索引与 19 个维度页、各维度取值落地页、
全部扩展与软件包详情页，每页中英两个 URL，详情页带 `lastmod`（取 `universe.mtime`）；按快照缓存并支持 ETag。
`/favicon.ico` 直接返回内嵌图标。canonical、hreflang 与站点地图的域名取 `--site-url`（默认 `$PGEXT_SITE_URL`，否则 `https://pgext.cloud`）。

界面文案词典 `web/js/dict.js` 由浏览器与 Go 共用：ES 模块默认导出一个严格 JSON 对象，Go 在启动时解析（`i18n.go`）。
修改时保持双引号、无注释、无尾逗号，否则服务启动即报错。

## JSON API 与健康检查

| 端点 | 说明 |
|---|---|
| `GET /api/v1/meta` | 服务信息、计数（含 `packages` 包族数与 `build_slots` 构建槽位）、分类（双语描述）、活跃 PG/OS |
| `GET /api/v1/ext` | 列表/搜索：除分类、仓库、PG/OS、形态、生命周期与来源外，还支持 `tag pkg capability build docs relation pgrx active`；`q` 可组合 `tag:vector build:pgrx doc:bilingual is:packaged` 等操作符 |
| `GET /api/v1/ext/{name}` | 单个扩展完整记录（规范 `universe` 字段 + 同包家族摘要 `family`） |
| `GET /api/v1/ext/{name}/matrix` | 成员在各 PG × OS 下的可用性，按系统类型使用该扩展的 `rpm_pg` 或 `deb_pg`，返回 state/org/version/count |
| `GET /api/v1/matrix` | 全局构建矩阵（`matrix-row.v2`）：`p/e/c` 每格一个状态字节（`G/P/M/N`），`v/i` 为行级版本字典与 base36 索引（gzip 后约 7 KiB，内存按快照缓存；前端以单张 canvas 一次绘制，/pg/{n} 与 /os/{target} 复用同一载荷切片渲染）。`?repo=pgdg\|pigsty` 返回单仓库 what-if 视图（与 `pgext.pkg_pgdg`/`pkg_pigsty` 视图同一逻辑）：行恰为该仓库实际交付的扩展包，AVAIL 格携带其自有最新版本（单一状态字母），其余现实有效槽位降级为 `M`，`stats.global` 附带现实矩阵的包数与可用槽位数供前端陈述缺口 |
| `GET /api/v1/ext/{name}/files` | 按成员、PG 和 OS 匹配的二进制文件（`pgext.bin` ⋈ `repository`，含下载 URL 与 SHA256），可选 `?pg= &os=`；同名同目标按原始 `ver` 经 `pgext.package_version_key` 按包格式降序排列，保留 epoch、预发布及发行修订信息 |
| `GET /api/v1/ext/{name}/doc` | 用法文档 markdown（`pgext.doc`），`?lang=en\|zh` |
| `GET /api/v1/ext/{name}/changelog` | 所属软件包的发布历史（`pgext.changelog`，由 RPM/DEB 发布说明经 `bin/changelog.py` 蒸馏）：`{pkg, ds, old, new, note_en, note_zh}` 按日期降序、包名升序排列；内核条目包括该成员所支持大版本的原生包名；库中无该表时返回空列表 |
| `GET/POST /api/v1/ext/{name}/visit` | 页面访问计数：POST 自增并返回 `{visits, downloads}`，GET 只读。计数持久化于 `pgext.counter`：内存中累积增量，每分钟以累加式 UPDATE（`visit = visit + Δ`）落库后回读全局值，因此多进程共用一表不冲突；表不存在时退化为内存计数并在每次落盘周期重试。旧 `--visits-file` JSON 文件首次启动时一次性导入并改名 |
| `GET /api/v1/dim/{key}` | 19 个维度聚合：`category tag package kind lifecycle license lang distribution repo pg os build pgrx capability docs relation vendor kernel activity`（旧 `type` 仍是 `kind` 的兼容别名） |
| `GET /api/v1/bootstrap` | 交互目录载荷（紧凑位置数组 34 列，含 `repo_url/url/license_url/rpm_pkg/deb_pkg`；同一 `pkg` 内由 `lead_ext` 确定主扩展）。ETag/304，gzip 后约 200 KiB。载荷格式版本 `bootFormat` 同时参与 ETag 与前端请求 URL（`?fmt=b37`）：改动列布局或分组契约时必须同步递增 |
| `POST /api/v1/reload` | 带令牌刷新当前进程的内存快照，未配置令牌时返回 404 |
| `GET /healthz` | 已有快照且数据库在 2 秒内响应 ping 时返回 200，否则返回 503。报告 `db`，有快照时还返回 `extensions` 和 `snapshot_age_seconds`。不检查快照时效、计数写权限或矩阵预热结果 |

`pg_ver` 和 bootstrap 的扩展兼容列表沿用整数（如 `18`）；历史大版本使用字符串（如 `"9.0"`、`"9.6"`）。矩阵中的 PostgreSQL 打包目标均为整数。

路由层面：规范深链为 `/ext/{name}`、`/pkg/{name}`、`/cate/{CODE}` 与 `/list[/{dim}]`；旧的
`/e/ /p/ /c/ /cat/ /dim/` 与 `/browse` 由服务端 301 永久重定向（保留查询串，含尾斜杠变体）。
Hugo 时代的旧页面由 `redirect.go` 中集中的 `legacyRedirects` 表做 302 兼容跳转（保留查询串、覆盖有无尾斜杠，
英文与 `/zh` 两种前缀各注册一份，目标保持原语言）：`/en(/...)` 去语言前缀、`/e` `/list/ext` → `/`、`/list/pkg|cate` → `/list/package|category`、
`/os` → `/list/os`、`/os/matrix` → `/matrix`、`/categories[/{code}]` `/tags[/{tag}]` 分别映射到
`/list/category`、`/cate/{code}`、`/list/tag`、`/?tag={tag}`、`/repo` → `/list/repo`、
`/repo/pgsql` → `/repo/PIGSTY`、`/pig/*` 与 `/release/pig` → `pig.pgsty.com` 对应页面，中文旧路由则进入 `pig.pgsty.com/zh`；新动态 `/repo/{value}`、`/os/{target}` 不受影响。

组合示例：

```bash
curl 'localhost:8432/api/v1/ext?q=vector&cat=RAG&limit=5'      # RAG 分类下搜 vector
curl 'localhost:8432/api/v1/ext?license=MIT&pg=18&sort=stars'  # MIT 且支持 PG18，按星标
curl 'localhost:8432/api/v1/ext?pg=9.6'                        # 历史大版本保留完整拼写
curl 'localhost:8432/api/v1/ext?pg=18,17'                      # 同时支持 PG18 与 PG17（pg_ver @>）
curl 'localhost:8432/api/v1/ext?q=vector&pg=18&os=el9.x86_64' # 该精确二进制目标可安装
curl 'localhost:8432/api/v1/ext?tag=analytics&build=pgrx&docs=bilingual'
curl 'localhost:8432/api/v1/dim/capability'                    # 运行时能力聚合
curl 'localhost:8432/api/v1/matrix'                           # 全局扩展包构建矩阵
curl 'localhost:8432/api/v1/ext/postgis/files?pg=18&os=el9.x86_64'
curl 'localhost:8432/api/v1/ext/timescaledb/doc?lang=zh'
curl -X POST -H 'Authorization: Bearer secret' localhost:8432/api/v1/reload
```

全局与单仓库 what-if 矩阵由服务端在内存中按快照版本缓存（不写入数据库表），单仓库 what-if 的规范定义仍是
`db/schema.sql` 里的 `pgext.pkg_pgdg` / `pgext.pkg_pigsty` 视图（服务端内联同一逻辑，不依赖视图存在）。
当 `pgext.pkg` 更新后，下一次快照刷新或 `POST /api/v1/reload` 会自动重建全部三个视图。

## 前端（web/）

前端使用以下路由（`/`、`/pkg/{pkg}`、`/ext/{name}`、`/cate/{CODE}`、`/matrix`、`/list`、`/list/{dim}`、`/about`，中文加 `/zh` 前缀）。
站内链接都是普通的整页跳转。`main.js` 启动首页与矩阵岛屿，并绑定全站搜索、主题、访问计数、安装/文件页签、复制、页内导航、悬浮卡与提示。
站内链接经 `i18n.js` 的 `loc()` 带上当前语言前缀。切换中英文会保留当前页面、查询条件和滚动位置，并记住选择（`pgext.lang`）。直接访问 `/` 时按已保存的选择或浏览器语言进入首页。详情链接、带筛选条件或锚点的链接按 URL 显示对应语言。

- 启动时拉取 `/api/v1/bootstrap`（位置数组，列序与 `handleBootstrap` 注释同步维护）；上一次
  载荷缓存在 localStorage，回访先用缓存目录即时渲染，再以 `If-None-Match` 条件请求后台校验，
  全部筛选、排序与搜索都在前端对这份数据完成；
- 首页 Hero：单行主标题与说明、六项关键指标（收录/已打包/矩阵软件包/Linux 目标/PG 大版本/矩阵槽位，悬停显示口径）、
  放大后的宇宙点阵导航（分类图例并入筛选面板）；检索区为 搜索框 → SQL 读出 → 筛选面板 → 结果；
- 筛选面板收敛为 SCOPE（全部/已打包/打包目录外/分支限定/特定厂商/PG 自带）+ 分类 + PostgreSQL +
  语言 + 许可证（≤2 个成员的取值折叠进"全部 N 种 →"索引链接）。SCOPE 级联：其余各行计数都在
  所选范围子集上重新聚合；分类固定 8 × 2 对齐、Any 独立成列；每行标题可点击直达对应
  `/list/{dim}` 索引页；无独立行的维度（形态、仓库来源、生命周期、二进制目标等）在激活时显示于
  "当前筛选"并可一键清除。筛选参数统一为 `lang/license/repo/...`（`lng` 兼容保留；
  `?lang=zh|en` 是旧的界面语言开关，由服务端 301 到语言路径）；
- 扩展卡片固定四列：标题 + 角标（GitHub 仓库显示 GitHub 图标与星数，其余上游显示 ↗ 箭头，点击均
  跳首要 URL）、灰色 `pkg · version` 副标题、双语描述与维度标签（点击即筛选）；`pgext.extension`
  （packaged）条目带强调边框以示开箱即用。软件包卡片同构：标题携主扩展版本、正文列出全部交付
  扩展按钮（直达 `/ext`）、标签取自主扩展。卡片与表格行悬停片刻会弹出可交互的详情浮窗（完整描述、
  元数据与上游链接）。扩展表格列序为 name/version/description/category/license/lang/pg/stars，
  名称与许可证列设宽度上限，描述占满余宽；软件包表格为 扩展包/主扩展/描述/分类/许可证/PG/星标，
  多扩展的包在首列于包名下方逐行列出全部扩展并可直达；
- 代码块内置轻量高亮（SQL / shell / yaml·conf 键值）：服务端渲染的 Usage 文档、安装与构建命令由 `markdown.go`
  高亮，关于页命令也使用同一套服务端规则；
- `/matrix` 是整页的全宽格子表：双行表头（OS 目标 + PG 大版本）+ 单张 canvas 一次绘制全部格子，
  搜索与状态图例即时过滤行集。`/repo/PGDG`、`/repo/PIGSTY` 各自内嵌同款矩阵块，但数据换成
  `?repo=` 单仓库 what-if 载荷：行恰为该仓库实际交付的扩展包、格子只分 该仓库可用 / 缺失 / N-A，
  矩阵上方一行推演摘要给出“若只剩此仓库”的存活包数、存活槽位、缺失槽位与完全消失的包数，
  直观呈现“PGDG 独自能交付什么、Pigsty 独自能交付什么、彼此缺了对方会失去多少”。
  性能：全局与各仓库载荷分键缓存于 localStorage（回访即时渲染，按 `generated` 时间戳每会话
  后台校验一次）；
- 首页默认展示扩展卡片（导航中的“扩展”直接进入 EXT 目录），可显式切换项目/共享包族或表格；
  `packaged/source/kernel/vendor/contrib` 独立编码，并支持 `PG + OS + 架构` 精确包可用性筛选；
- 多维索引按身份分类、构建交付、运行时文档、生态活跃度组织 19 个维度。标签、包族、二进制目标、
  构建链、pgrx 版本、能力位、文档覆盖与依赖信号均直接利用 `universe/doc/pkg` 快照；点击任意取值
  会生成可组合、可分享的首页查询参数，长维度页可即时搜索取值；
- 扩展详情页重构：Hero 左侧为身份区（名称/状态/标签/GitHub 活跃度 + 访问计数，下载计数占位），
  右侧是醒目的软件包导航卡（直达 `/pkg/{pkg}` 的定义、矩阵与下载）；正文为 概览 → 安装 →
  版本与可用性 → 构建 → 关联 → 元数据 → 用法。软件下载表只保留在 PKG 页；用法文档按
  GitHub 风味 Markdown 渲染，支持 `> [!NOTE]` 等 Alert 标注（含标注行内正文的变体）；
- 只有 `kind=preload` 且 `need_load=true` 时才生成 `shared_preload_libraries`，并合并同样明确标记为
  preload 的依赖库。`need_load` 也可表示 `LOAD`、会话加载、认证或逻辑解码插件配置；这些条目指向
  用法文档，不据此推断共享预加载或重启要求。安装命令区分预编译包、contrib、源码与厂商扩展；
- EXT/PKG 构建指南使用 `pgext env` 与 `pgext pkg`，说明 `get → dep → mak`、预览、pgrx 与输出位置。
  `rpm_build/deb_build` 决定是否提供配方指南；`rpm_pg/deb_pg` 仍表示已发布包范围，不限制源码构建。
  多项源码输入逐项链接，tarball、补丁及辅助文件不再拼成一个 URL；
- `pgext.doc` 的中英文 Markdown 正文会去掉重复的顶层 Usage 标题，并渲染目录、锚点、表格、
  嵌套列表、引用、图片及带语言/复制按钮的代码块；
- 包族页只呈现包层信息：源码/RPM/DEB 定义、精确可用性、校验和下载、构建手册与按目标安装命令；
  页面末尾再链接该软件包交付的全部扩展，预加载和 `CREATE EXTENSION` 等扩展级步骤留在 EXT 页；
- HTML 外壳始终重验证，内嵌 CSS/JS URL 带内容指纹，二进制升级后不会混用旧前端缓存；
- 悬浮卡用到的完整记录缓存（FULLC）有效期为 5 分钟，目录内容版本变化时清空。矩阵画布首次进入时校验本地缓存，
  即使时间戳、行数不变也接纳新版本内容；
- 移动端导航保留横排链接与图标，搜索框独占下一行，避免中文链接竖排或控件溢出。

旧式 `/#/cate/RAG` 与 `/#/ext/vector` 链接由浏览器迁移到对应的干净路径并整页加载。

如果页面仍生成 `/#/`，说明当前端口运行的是升级前编译的进程；磁盘上的前端文件不会热替换已经运行的
Go 二进制。请重启开发进程（例如 `go run . serve --listen :8432`），再用页面 HTML 中带内容指纹的
`/assets/js/main.js?v=...` 确认新资产已经生效。

## 测试

```bash
gofmt -l server cmd
go vet ./server ./cmd
go test ./...
(cd server && node --test *_test.mjs)
```

Go 测试使用内存快照覆盖双语页面、真实 404、语言链接、站点地图、首页数字、PG/OS 矩阵切片及加载失败。安装 Node 时，`TestBrowserAndServerCardsMatch` 会用同一份 bootstrap 输入逐字节比较 Go 与 JS 的卡片和表格行。ES 模块测试覆盖筛选、排序、缓存刷新、悬浮卡以及语言化链接。Node 仅用于开发测试。

用本机目录库预览可运行 `go run . serve --db 'postgresql://postgres@%2Ftmp:5432/pgext' --listen 127.0.0.1:8433 --site-url http://127.0.0.1:8433`。
通过 `curl --noproxy '*' http://127.0.0.1:8433/zh/list/lang` 可查看浏览器执行 JS 之前的完整 HTML。
