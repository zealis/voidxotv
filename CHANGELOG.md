# 更新日志

夜街（voidxotv）的版本与变更记录。所有面向用户的改动、修复与维护动作都记在这里，
排障时用设置页底部的版本号 / `GET /health/live` 的 `version` 字段对照本文档。

## 版本规则

语义化版本 `主.次.修订`，当前处于 `0.x` 预发布阶段：

| 改动性质 | 升哪一位 | 说明 |
| --- | --- | --- |
| 破坏性变更（API 契约、数据结构、配置项不兼容） | **次**（0.x → 0.(x+1).0） | 条目里必须标「不兼容」，并写迁移步骤 |
| 新增功能 / 新页面 / 新接口 | **次** | 0.4.0 → 0.5.0 |
| 修复缺陷 | **修订** | 0.5.0 → 0.5.1 |
| 改进（体验、性能、样式与文案微调） | **修订** | 与修复同批发布时不额外升次 |
| 重构（不改变外部行为） | **修订**；跨模块大重构可升次 | 条目要说明「行为不变」 |
| 安全维护（依赖升级、权限收紧、加固） | **修订**；若对外行为变化则升次 | 涉及凭据/权限的条目要写清影响面 |

## 条目分类

每条改动只记在最贴近的分类里，写清「哪个页面 / 接口 / 文件」+「变成什么」，不写「优化体验」这类空话。

- **新增**：用户可感知的新能力、新页面、新接口、新组件。
- **修复**：缺陷修复。要写现象 + 根因 + 改法，方便以后回查同类问题。
- **改进**：不修缺陷但让体验更好的调整（布局、文案、性能、可访问性、开发脚本与验证工具）。
- **重构**：结构调整，外部行为不变（拆模块、换实现、统一令牌）。
- **安全维护**：认证授权、输入校验、依赖与镜像升级、密钥与权限、CSP/CORS 等加固。

## 发布流程

1. 改完代码，在下面 `## [未发布]` 的对应分类里加条目。
2. 跑 `node scripts/bump-version.mjs patch|minor|major`：它会同时更新 `VERSION`、两个 `package.json`、
   `internal/platform/buildinfo/buildinfo.go`，并把 `[未发布]` 的正文提升为带日期的正式版本条目。
3. 过门禁：`gofmt -l ./cmd ./internal`（应为空）→ `go vet ./...` → `go test ./...` → `go build ./...`；
   前端 `cd apps/web && npx nuxi typecheck`。
4. 确认 `GET /health/live` 的 `version` 与设置页底部版本一致。

## [未发布]

<!-- 下次改动写在这里；发布时由 bump-version.mjs 提升为正式版本条目。 -->

## [0.51.5] - 2026-11-30

### 新增

- **双货币钱包与付费解锁**：新增现金币（分）与站内币整数账本，注册及存量用户获得 100 站内币，作品首次审核通过奖励 20 站内币；购买扣款、流水、订单、权益与创作者收益同事务提交，创作者本期获得 100% 收益。
- **作品定价与付费墙**：发布页支持免费 / 现金币 / 站内币三种访问方式，详情与沉浸流展示价格和锁定遮罩；解锁后返回完整媒体，作者本人始终可预览，已购权益不因改价失效。
- **钱包与开发充值**：新增 `/wallet` 余额、收益与最近流水页；`YJ_PAYMENT_MODE=mock` 可在开发/测试环境充值，生产环境始终拒绝。后台新增钱包调整接口，余额变更与审计日志同事务写入。

### 安全维护

- **付费媒体旁路封锁**：playback、Feed、图集图片、原图下载与 SEO 统一校验付费权益；未购买只返回封面和价格，不返回正片地址，付费 S3 媒体即使桶开启公共读也强制短时签名。购买幂等键绑定买家与作品，非公开内容不通过权益接口泄露存在性或价格。

### 改进

- **CI 数据库初始化顺序**：后端流水线先执行迁移并验证幂等，再运行 `go test -race`，避免集成测试连接空数据库导致 `relation ... does not exist`。
- **个人主页资料区精简**：移除夜街号下方的“编辑资料 / 草稿箱”按钮组，编辑入口保留昵称旁图标，草稿箱仍可从移动端菜单进入。

## [0.51.4] - 2026-11-30

### 新增

- **评论默认热度排序**：本人评论优先、作品作者评论其次，其余按点赞×3 + 回复×2 计分；使用稳定游标分页，不提供时间排序切换。

### 改进

- **作品标签支持点击搜索**：作品信息层的标签改为可点击链接，点击后直接进入 `/search?q=标签名`，并补充键盘焦点与悬浮样式。

## [0.51.3] - 2026-11-30

### 修复

- **评论 @ 候选 Tab 焦点顺序**：候选列表移到输入框之后、工具按钮之前，Tab 从评论输入框可直接进入首个候选，不再先跳到 `@` 按钮导致浮层关闭。

## [0.51.2] - 2026-11-30

### 改进

- **评论 @ 默认候选排序**：空 `@` 优先列出最近提及、相互关注和单向关注用户；继续输入夜街号或昵称可筛选。私信尚未实现，因此“最近私信”层暂无数据源。

## [0.51.1] - 2026-11-30

### 新增

- **评论 @ 提及选择器**：评论与回复支持按夜街号/昵称搜索用户，键盘或触屏选中后插入规范 `@handle`；新增鉴权用户建议接口、防抖与竞态保护，并修复手写 `@34` 无法通知 `000034`、邮箱误提及和回复/提及重复通知问题。

### 修复

- **真实播放未进入统计**：沉浸播放器在作品实际开始播放时调用 `/api/v1/events/play`；同一页面内每件作品只上报一次，失败后允许重试，预加载与暂停继续不重复计数。

### 改进

- **创作者中心每日播放图表**：改为竖向圆角柱状图，增加 Y 轴刻度、网格、图例与日期密度控制；颜色沿用现有图表令牌，30 天模式只显示 6 个日期标签。
- **个人主页移动端编辑入口**：手机端隐藏下方“编辑资料”按钮，保留昵称旁的小铅笔入口；桌面端布局不变。
- **个人主页移动端常用入口**：创作中心、草稿箱、个人库、消息、设置和安全退出收进汉堡菜单；支持点击外部关闭、Esc 关闭和方向键切换，并修复菜单项宽度溢出导致底栏位移的问题。
- **沉浸流头像与关注按钮**：本人和已关注作者不再显示关注按钮；头像取消白色常态描边与悬浮粉色描边。
- **创作者主页关注按钮位置**：从右上角移到夜街号与简介下方，移动端同步调整。

## [0.51.0] - 2026-11-29

### 新增

- **下架作品保留期物理清理**：移除定时下架；作品下架或删除后默认保留 7 天，
  Worker 到期后删除源视频、转码产物、封面或图集图片，再硬删除作品记录；共享源视频仅在没有其他作品引用时删除。
- **作者视频支持多条置顶**：视频三点菜单在更多操作中增加“置顶”，仅本人视频显示；
  个人主页按置顶时间倒序展示，重新点击已置顶视频会将其移到置顶区首位。

### 修复

- **本人主页入口不一致**：作品头像与本人创作者链接统一进入 `/me`，不再进入布局不同的公开 `/creator/<handle>` 页面。
- **我的作品未应用置顶排序**：`/contents/mine` 返回 `pinned_at` 并按置顶时间倒序排列，卡片显示“置顶”徽章。
- **作品徽章规则调整**：置顶优先显示“置顶”；已通过且媒体就绪不显示徽标；待审核显示“审核中”，处理中、处理失败和已下架等状态保持可见。
- **评论更多菜单位置与权限调整**：评论和回复的更多按钮移到昵称后，仅悬浮/聚焦时显示；本人只显示删除，他人只显示举报，不再同时出现。
- **本人作品不再显示举报**：本人作品的更多菜单改为“删除作品”并二次确认，他人作品仍显示举报。
- **发布页候选话题未过滤推荐状态**：`/api/v1/topics/suggest` 只返回已通过审核且具有 `featured` 推荐运营位的话题；未推荐、仅置顶、待审核或已下线话题不再进入候选。
- **置顶内容失去公开资格时残留排序**：删除、下架、限流、转为私密或外链失效时自动清除 `pinned_at`，
  创作者主页不再展示不可访问的置顶作品。

## [0.50.0] - 2026-11-29

### 新增

- **视频重复上传秒传与断点续传**：浏览器流式计算 SHA-256，服务端按用户复用已上传源文件；
  刷新或重试后通过 `/uploads/{id}/resume` 读取 S3 已完成分片，只上传缺失分片。
- **图集重复图片复用**：服务端计算图片哈希，同一图集内重复图片直接复用已有资源，不重复写对象存储。
- **后台定时下架**：审核队列支持安排与取消定时下架；Worker 到点自动下架并写审核决定、Outbox 和作者通知。

### 修复

- **多表写入存在部分提交缺口**：新增轻量 `database.WithTx`，申诉审计、图集缓存失效事件、互动通知
  与业务写入同事务提交，任一步失败整体回滚；昵称/简介与背景预设合并为单事务更新。
- **用户外链存在 SSRF 风险**：外链创建与存活检测统一禁止回环、私网、链路本地、云元数据、
  危险重定向与 DNS 重绑定，后台连接器白名单不再放宽用户外链。
- **图集坏图与超大像素图可能被接受**：上传前强制完整解码并执行 4000 万像素上限，非法图片直接返回 400。
- **自定义封面未完全进入 SEO**：SEO/OG/Twitter/站点地图优先使用版本化 `poster-*`；旧封面通过
  事务 Outbox 清理并由 Worker 重试。
- **刷新后首次暂停需要点两次**：声音恢复不再吞掉播放切换，暂停按钮、点画面和空格均一次生效。
- **外链直链视频 SEO 缺少播放地址**：`VideoObject` 与视频站点地图使用经公网校验的 `source_url` 作为 `content_url`。

### 安全维护

- **上传与外链边界收紧**：补齐 SSRF 防护、严格图片解码、事务审计与旧对象清理，避免数据残留和越权访问。

### 改进

- **上传进度支持读屏**：总进度与逐图进度补齐 `progressbar`、动态数值、可读标签和 live region。
- **补充回归测试**：覆盖事务回滚、SSRF、封面一致性、图集去重、视频秒传/续传、定时下架与上传无障碍。

## [0.49.13] - 2026-11-29

### 修复

- **多表写入仍存在部分提交缺口**：新增轻量 `database.WithTx`，统一事务边界；
  申诉审计、图集缓存失效事件、互动通知现在与业务写入同事务提交，任一步失败整体回滚。
- **昵称/简介与背景预设可能部分更新**：组合保存改为单事务更新，并同事务写入旧背景清理事件，
  失败时资料与背景保持一致。

### 改进

- **补充事务回滚测试**：覆盖 UoW 提交/回滚、申诉审计失败、图集 Outbox 失败、
  互动通知失败，以及资料与背景预设组合更新失败。

## [0.49.12] - 2026-11-29

### 安全维护

- **上传代理增加 9 MiB 请求体硬限制**：BFF 在读取前检查 `Content-Length`，并按流累计字节，
  chunked 上传超限返回 413；Nginx 示例同步 `client_max_body_size 9m`，覆盖 8 MiB 单图与
  multipart 开销，避免无上限整包缓冲。
- **头像与背景替换改为事务行锁换键**：`SELECT ... FOR UPDATE` 串行化同一用户的并发替换，
  上传、随机头像、预设背景和删除路径统一清理旧对象；旧键清理事件与换键同事务写入 Outbox，
  请求内删除失败后由 Worker 使用独立上下文指数退避重试，超过上限进入失败终态。

### 修复

- **切换预设背景会遗留旧自定义图片**：预设切换现在原子清空 `background_key` 并删除旧对象；
  背景格式或大小错误统一返回 400，不再落入通用 500。
- **补充头像/背景上传自动化测试**：覆盖上传替换、预设清理、删除重试、并发替换无孤儿、
  非法背景错误码，以及 BFF 限额读取。

### 改进

- **设置页图片选择支持键盘操作**：头像与背景上传改为可聚焦按钮触发文件选择器；预设背景补齐
  `role="radio"`、`aria-checked`、roving tabindex，以及方向键/Home/End 切换。
- **新增 Caddy 反代示例**：`deployments/production/Caddyfile.example` 提供自动 HTTPS、9 MiB
  上传体限制、敏感路径拦截、API/页面分流与本地健康检查保护，可作为 Nginx 示例的替代方案。

## [0.49.11] - 2026-11-29

### 新增

- **字体许可页面 `/licenses`**：集中展示 HarmonyOS Sans SC 与抖音美好体的版权声明、
  许可摘要与协议全文、官方来源，以及当前第三方镜像 `cdn.xrbk.cn` 的分发说明；
  协议支持复制，页面兼容深色、浅色和移动端。

## [0.49.10] - 2026-11-29

### 修复

- **草稿恢复的单个字段失败会阻断后续恢复**：发布页把话题与图集恢复拆成独立步骤，
  任一失败只提示对应字段，标题、描述和自主声明仍继续恢复；话题读取失败时禁用保存与发布，
  避免空 `topic_ids` 清空服务端原话题，并提供重新加载入口。
- **作者分页回归覆盖不足**：测试增加两页 ID 的完整顺序、去重和无播放产物坏条目断言，
  确认后端跨过坏条目仍填满 24 条，第二页返回剩余有效作品。

### 安全维护

- **TOTP 密钥卫生测试升级为全源码扫描**：解析 `internal/**/*.go`，检测赋值给 `secret` 的
  32 位 Base32 字面量；测试只输出文件与行号，并用改名文件和临时假密钥验证检测能力。

## [0.49.9] - 2026-11-28

### 安全维护

- **移除已泄露的管理员 TOTP 诊断文件并轮换本地管理员密钥**：删除会输出动态码的
  `internal/platform/totp/probe_test.go`，增加防回归卫生测试；本地匹配账号的 TOTP 密钥已轮换，
  新密钥仅保存到被忽略的 `data/admin-totp-rotation.txt`。
- **CSP 改为静态白名单**：人机验证域名不再随运行时开关变化，避免公开页面 SWR 缓存旧 CSP，
  导致后台开启验证后登录组件被拦截。

### 修复

- **重复话题合并迁移可能丢失可用话题与运营位**：`000031` 改为按
  `available > pending > offline` 保留话题，迁移内容关联与推荐/置顶位，并在 down 时从备份恢复。
- **个人主页背景图解码缺少像素上限**：图片解码前通过 `DecodeConfig` 校验，超过 4000 万像素
  直接拒绝，避免小型压缩图片触发内存耗尽。
- **声明读取失败会中断草稿恢复**：发布页先恢复标题、描述、话题和图集，再读取自主声明；
  声明失败只阻止保存/发布，不再出现重试后空表单覆盖草稿的问题。
- **播放器异步请求可能跨卸载或切条生效**：作者连播和详情重试增加生命周期、activation、
  slug/id 与请求票据校验，避免离页后重启播放器或旧请求覆盖新作品。
- **作者连播只能播放前 24 条作品**：创作者接口增加游标分页并返回 `next_cursor`，连播接近末尾
  时自动加载下一页。
- **新增测试**：覆盖密钥卫生、迁移 up/down、图片像素边界、草稿恢复、异步护栏、作者分页和
  静态 CSP。

## [0.49.8] - 2026-11-28

### 改进

- **全站换成鸿蒙 + 抖音美好体**（`apps/web/public/fonts/yejie-fonts.css`、`app/assets/css/tokens.css`、
  `app.vue`、`nuxt.config.ts`、`server/plugins/security-headers.ts`）：
  - 正文栈 `--vp-font-sans` 改为 鸿蒙 HarmonyOS Sans SC → 系统字体；新增标题栈
    `--vp-font-heading` = 抖音美好体 Douyin Sans → 鸿蒙 → 系统字体，`h1`–`h6` 统一取它。
    `app.vue` 里给 `html/body/#__nuxt` 写死的 `-apple-system…` 字体栈改取 `var(--vp-font-sans)`，
    否则页面根的字体不跟着 token 走（正文实测仍是系统字体）。
  - `yejie-fonts.css` 共 104 条 `@font-face`（鸿蒙 79 个 `unicode-range` 分包、抖音 25 个），
    每条都带 `font-display: swap`：首屏先用系统字体排版，网络字体到了再换，失败就一直留在系统字体。
  - 样式表异步加载：`<link rel="preload" as="style" onload="this.onload=null;this.rel='stylesheet'">`
    ＋ `<noscript>` 兜底，放在 `app.head.link`；同时给 `cdn.xrbk.cn` 加 `preconnect`。
    样式表本身由本站出（`/fonts/**`，缓存 7 天），只有 woff2 走第三方镜像。
  - CSP 的 `font-src` 追加 `https://cdn.xrbk.cn`（`FONT_ORIGINS`），script/style/connect 一律不放宽。
  - 验收：`m145` 23 项全过 —— 含「异步转 stylesheet」「正文首个字族是鸿蒙」「标题首个字族是抖音」
    「104 条规则生效」「只下 3–6 个分包」「CSP 未拦字体」「阻断 CDN 时停在系统字体且无脚本报错」，
    另用 canvas 墨迹签名比对，确认标题/正文确实不是系统字体（中文全宽，量宽度分不出来）。

## [0.49.7] - 2026-11-28

### 修复

- **个人主页背景图底部露出一条页面底色（横幅与下方导航之间像有一条缝）**
  （`pages/creator/[handle].vue`、`pages/me/index.vue`、`utils/profileBackground.ts`）：
  - 现象：横幅（hero）最下面约 20px 没有背景图，露出深色的页面底色，看起来像遮罩没盖到底。
  - 根因：背景是 CSS 多层 `background`（渐变 + 图片），`background-size` / `background-origin`
    在多层背景下的绘制区域只覆盖 content box 附近，padding-bottom（22px）那一截不画图；
    即使把 size 写成 `100% 100%, cover` 也受同一个 origin 约束，底部因此始终差一截。
  - 改法：背景换成真实元素 `<img class="hero-bg">` —— `position:absolute; inset:0;
    width/height:100%; object-fit:cover; object-position:center 38%`，元素的盒子就是 hero 的
    padding box，**铺满到底边不依赖任何 background 属性**；左侧黑色渐变改为同尺寸的
    `<div class="hero-shade">`（`inset:0`），内容层 `.hero-top` / `.hero-body` 提到 `z-index:2`。
    同时删掉不再使用的 `HERO_SHADE` / `heroBackgroundStyle`（0.49.6 引入的内联背景方案）；
    `data-hero-bg` 标记改为 `img-layer`。
  - 验收：`m144` **22 项全过**，新增三条断言 —— 「背景图铺到横幅底边（与 hero 等高 ±1px）」
    「左侧遮罩同样覆盖到底边」「新代码标记是 img-layer」。
    像素采样确认：横幅最后一行为图片像素，页面底色只出现在 hero 之外的 1px 边框处。

## [0.49.6] - 2026-11-28

### 改进

- **hero 背景改为「全部内联」**（`utils/profileBackground.ts` 的 `heroBackgroundStyle`、
  `pages/creator/[handle].vue`、`pages/me/index.vue`）：`background-image` / `size` / `position` /
  `repeat` / `color` 五项全部写进元素的内联 style（内联优先级只低于 `!important`），
  这样即使浏览器还留着旧版本的样式表、或 scoped CSS 与新 DOM 错配，背景与遮罩的呈现也不会被覆盖。
  组件里的 `.hero--image` 只保留文字阴影、按钮底色这类与遮罩无关的规则。

## [0.49.5] - 2026-11-28

### 改进

- **个人主页 hero 加排查标记 `data-hero-bg="shade-in-layer"`**（`pages/creator/[handle].vue`、
  `pages/me/index.vue`）：遮罩写进背景层后仍有人看到旧视觉，而仅凭「看有没有黑色」无法区分
  「新代码没加载」与「渲染异常」。现在在控制台执行
  `document.querySelector('.hero')?.dataset.heroBg` 就能一眼判断：返回 `shade-in-layer` 是新版，
  返回 `undefined` 是旧页面，`null` 说明当前不在个人主页（`document.querySelector('.hero')` 为 null）。

## [0.49.4] - 2026-11-28

### 改进

- **开发环境下公开页不再走 SWR 缓存**（`apps/web/nuxt.config.ts`）：
  新增 `pageCache(seconds)` —— 构建产物仍按规范做 ISR + 后台刷新，`nuxt dev` 下返回
  `{ ssr: true, cache: false }`。此前 `/creator/**` 是 `swr: 300`，改完样式后 5 分钟内刷新拿到的
  仍是旧 HTML（内联样式与 DOM 结构都是旧的），现象与「改完没生效」无法区分 ——
  本轮「主页背景遮罩有缺口」就被它带偏过一次：桌面端反复刷新一直命中旧页面，
  而移动端首次访问拿的是新 HTML，因此出现「桌面有缺口、移动端正常」的错觉。
  生产行为不变（`/`、`/video/**`、`/image/**`、`/creator/**`、`/topic/**`、`/category/**`、
  `/sitemap*`、`/robots.txt` 的秒数原样保留）。

## [0.49.3] - 2026-11-28

### 修复

- **主页背景的黑色遮罩仍有缺口、且上下不一致**（`utils/profileBackground.ts`、
  `pages/creator/[handle].vue`、`pages/me/index.vue`）：
  - 现象：0.49.2 改用独立 `<div class="hero-shade">` 后，部分环境里左侧黑色仍只覆盖一小块，
    按钮右侧整段露出清晰背景，且同一列上「上黑下亮」。
  - 根因：遮罩是**独立的一层**，它的盒子与 backdrop 内容分两次绘制；只要这一层的高度、
    合成图层或浏览器缩放导致边缘取整有偏差，就会出现错位缺口，和渐变本身无关。
  - 改法：**把遮罩并进 hero 自己的 `background-image`** ——
    `background-image: HERO_SHADE, url(...)`（第一层是左侧黑色渐变，第二层是背景图），
    由浏览器一次性绘制、共用同一个盒子，不存在高度差与合成错位。
    删除 `.hero-shade` 元素与样式；`background-size` / `position` / `repeat` 改成逐层写法
    （`100% 100%, cover` / `center center, center 38%` / `no-repeat, no-repeat`），
    否则单值会同时作用于两层、图片失去 `cover`。
  - 渐变曲线同时加深并右移：`rgba(0,0,0,.88) 0% → .86 18% → .76 34% → .6 52% → .38 70%
    → .16 84% → 0 96%`，左侧 1/3 基本是实黑（头像 / 昵称 / 数据 / 简介都在里面），
    到 96% 才完全透明 —— 早先版本过渡起点太靠左、中段掉太快，看起来像「黑色被切掉一块」。
  - 验收：`m144` **21 项全过**，断言改为「遮罩写进背景层（横向 90deg + 背景图同层）」
    与「不再有独立的遮罩元素」，`cover` 断言改为逐层判断；
    在 1280 / 1440 / 1920 三种宽度与 1 / 1.5 / 2 三种 DPR 下截图核对，横向亮度单调过渡、无断裂。

## [0.49.2] - 2026-11-28

### 修复

- **主页背景的黑色遮罩出现「缺口」（黑色中段断开、露出清晰背景）**
  （`pages/creator/[handle].vue`、`pages/me/index.vue`）：
  - 现象：0.49.1 的横向渐变在部分情况下看起来像只在左侧一小块生效，右侧突然露出原图；
    滚动或缩放时更明显。
  - 根因：遮罩是 `.hero::after` 伪元素，而 hero 内的返回钮 / 已关注 / 右上胶囊 / 编辑资料等按钮都带
    `backdrop-filter: blur()`。Chrome 会为带 `backdrop-filter` 的元素单独建立合成层并重算 backdrop，
    与同层的伪元素遮罩一起合成时会出现重绘缺口。
  - 改法：遮罩改成 hero 内的真实元素 `<div class="hero-shade">`
    （`position:absolute; inset:0; z-index:0`，内容 `.hero-top` / `.hero-body` 仍 `z-index:1`），
    `.hero--image::after { content: none }` 关掉默认斜向高光；同时**移除 hero 内所有 `backdrop-filter`**
    （按钮只保留半透明深色底），消除合成层来源。
  - 渐变曲线从 5 档加到 7 档、相邻档差 ≤0.2
    （`rgba(0,0,0,.84) 0% → .8 14% → .64 30% → .46 46% → .28 62% → .12 75% → 0 88%`），
    前 14% 是实黑，避免中段陡降造成的「像被切掉一块」。
  - 验收：`m144` 新增「遮罩是真实元素而不是伪元素」，遮罩断言改为直接读 `.hero-shade`
    （横向 90deg + 左端 .8 黑 + 末端全透明），共 21 项全过；`m74` 22 项、`m121` 8 项回归通过。
    像素采样确认横向单调过渡（同一行 x=100 亮度 62 → x=1200 亮度 245），无断裂。

## [0.49.1] - 2026-11-28

### 改进

- **主页背景不再整块压暗，改成「左侧黑色 → 右侧透明」的横向渐变**
  （`pages/creator/[handle].vue`、`pages/me/index.vue`）：
  0.49.0 铺的是上浅下深的整块遮罩，背景图发灰、看不到原图；现在遮罩改为
  `linear-gradient(90deg, rgba(0,0,0,.8) → rgba(0,0,0,0) 78%)` —— 左半（头像 / 昵称 / 数据 / 简介）
  压黑保证可读，过 78% 完全透明，右半背景原样露出。渐变层仍是 `.hero::after`，内容 `z-index: 1` 不受影响。
  配套的**局部**可读性处理（只作用于控件本身，不压画面）：文字双层阴影、
  返回钮 / 已关注 / 右上胶囊 / 编辑资料 / 编辑资料旁按钮在 `hero--image` 下改用深色半透明底 + 背景模糊，
  计数与夜街号从 60–72% 白提到 88–95% 白。
  `m144` 的「没有遮罩」断言改为「左侧横向黑色渐变、右侧透明」（`linear-gradient(90deg` + 末端 rgba(0,0,0,0)）。

## [0.49.0] - 2026-11-28

### 新增

- **个人主页背景图**（迁移 `000032_user_background`、`settings` / `feed` / `auth` 模块、
  `pages/creator/[handle].vue`、`pages/me/index.vue`、`pages/settings/index.vue`）：
  - 数据：`users.background_preset smallint`（1–5，指向 `/backgrounds/bj-N.webp`）与
    `users.background_key text`（自定义上传的对象键）；自定义优先于预设，两者都没有时保留原渐变。
    迁移会给**存量用户**随机补一张，避免老账号（含种子数据）永远是渐变。
  - 注册：`CreateUser` 的 INSERT 里 `1 + floor(random()*5)`，新用户一开始就有背景。
  - 接口：`GET /api/v1/creators/{handle}` 与 `GET /api/v1/me/profile` 增加
    `background_url`（自定义图签名地址）与 `background_preset`；`PATCH /api/v1/me/profile`
    支持 `background_preset`（1–5，0 表示回到渐变，同时清掉自定义图）；
    新增 `POST /api/v1/me/background`（multipart，≤4 MiB，转长边 ≤1920 的 WebP，只存这一份，
    键 `backgrounds/<uid>/<ts>.webp`，限流 10/10min）与 `DELETE /api/v1/me/background`（回落预设）。
  - 前端：`utils/profileBackground.ts` 统一「自定义 → 预设 → 渐变」的取值；
    `hero` 加 `--image` 变体（`cover` + `center 38%` + 上浅下深的可读性遮罩），
    创作者主页与「我」页同一口径；设置页「账号」组新增「主页背景」——5 张横向缩略图可点选、
    上传自己的图片、移除自定义。
  - 素材：`设计文档/素材/背景图/*.webp` 复制为 `apps/web/public/backgrounds/bj-1..5.webp`（220KB）。
  - 验收：新增 `m144-profile-background.js` 20 项（访客看创作者背景 + cover + 遮罩、
    新注册随机预设、我页一致、设置页 5 张缩略图与选中态、点选生效、上传自定义、
    自定义优先于预设、移除后回落预设）；`m74` 的「hero 是渐变横幅」改为
    「hero 有背景（用户背景图或默认渐变）」。

## [0.48.7] - 2026-11-28

### 改进

- **表情面板取消分类，改为单一列表**（`apps/web/app/components/immersive/EmojiPanel.vue`、
  `apps/web/app/utils/emoji.ts`）：
  去掉上方 8 个分类页签（含横向滚动、滚轮映射、两头渐隐那一整套），面板只剩一个表情栅格；
  清单从「分类数组」改成平铺的 `emojiList`（47 个，按运营给定顺序、重复项已去重：
  😂 🤣 ❤️ 👍 🔥 😍 👏 😭 😮 🙏 😅 💪 🎉 👀 👌 ✨ 🚀 🚨 🌍 🌃 🌙 🍢 🍺 🍜 🎶 💡 🏮 🎲 🎊 🎁 🏆 🥇
  💗 💘 💔 💞 🐶 🐱 🐭 🐹 🐰 👎 🤌 🤝 👋 🫶 🤟）。
  `apps/web/app/data/emoji.json` 删除（唯一引用就是 `emoji.ts`）。底部「表情 / GIF」切换保留
  —— 那是插入类型，不是分类；弹幕场景（`emojiOnly`）仍不显示它。
  47 个在桌面 340px 面板里 8 列 6 行、移动端 8 列 6 行，均一屏放下，不再需要滚动。
  验收脚本：新增 `m143-emoji-flat-list.js` 13 项（无分类条、47 个、顺序与清单逐字一致、
  无图片、无需滚动、评论面板保留两个页签、点选插入、移动端无溢出）；
  `m124`（8 分类/32 个 → 单一列表 47 个 + 首尾顺序）、`m51`（移动端分类条断言 → 无分类条）、
  `m75`（弹幕/评论 hasTabs 反转）同步改写；`m50-emoji-tabs.js` 随分类条一并删除。

## [0.48.6] - 2026-11-28

### 改进

- **「内容声明」统一更名为「自主声明」**：工作台发布设置字段标题与加载提示
  （`components/publish/PublishSettings.vue`）、发布页三处读取提示（`pages/publish.vue`）、
  后台审核的字段名与无障碍标签（`components/admin/AdminReview.vue`）、播放页信息层的
  `aria-label`（`components/immersive/InfoLayer.vue`）全部改词；前端源码里已无「内容声明」字样。

- **作品左下角的自主声明文字改为次级灰**（`components/immersive/InfoLayer.vue`）：
  `.declarations span` 的 `color` 从 `--vp-im-text-primary`（#f5f5f7）改为
  `--vp-im-text-secondary`（#a1a1aa）。它是补充说明，不该与描述抢亮度；仍不带边框与底色，
  字号 12px 不变。层级现在是「描述 / 话题 → 声明」。
  `m142-declaration-naming.js` 12 项（声明灰色 + 描述主色 + 无框无底色 + 工作台字段名 +
  源码零旧词 + 后台字段名）。

## [0.48.5] - 2026-11-28

### 改进

- **播放页位置改为跟描述同一行，去掉地图钉图标**（`apps/web/app/components/immersive/InfoLayer.vue`）：
  原先 POI 单独占一行放在作者名上方，还带一个粉色渐变 SVG 钉子；现在并入 `.caption` 内部，
  渲染成「文案 · 城市」，不再占额外一行、也不再有图标与渐变 id。
  两者之间用 `margin-left: 5px` 补间隔 —— 模板里 mustache 紧接 `<span>` 时文本空格会被压缩吞掉，
  靠文本空格会粘成「文案·城市」。城市名 `white-space: nowrap`，长描述换行时整体落到下一行不被拆半。
  声明 `declarations` 仍为无框纯文字，位置顺序不变（作者行 → 文案行 → 话题 → 声明）。
  `m138-topics-declarations.js` 19 项（原「位置在用户名上方」「位置是地图钉图标」两条改为
  「位置跟在描述后面」「用 · 隔开」「不再带图标」）。

## [0.48.4] - 2026-11-28

### 修复

- **自己发布的作品永远没有话题标签**（`internal/modules/feed/repository.go`）：这是真根因。
  话题与标签在库里是**两套表** —— 作者在发布页「话题标签」里选的话题写进 `content_topics`
  （`topics` 表），而 `TagsFor` 只查 `content_tags`（`tags` 表）；种子/程序生成的作品走的是后者，
  所以「自动创作的作品有标签、自己发的没有」。改法：`TagsFor` 用 `UNION` 合并两个来源，
  话题只取 `status='available'`（pending 待审核 / rejected 不在公开流露出）。仍是一条 SQL，
  扫描行数与作品数无关。实测 `f0SH3MAGssfL`（`content_tags` 为空、`content_topics` 有「你好」「美女」）
  现在正确返回两条标签，首页 / 详情 / 连播 / 创作者页四处一致。

### 改进

- **位置（POI）移到作者名上方，并换成地图钉图标**（`apps/web/app/components/immersive/InfoLayer.vue`）：
  从「文案下方 + 📍 emoji」改为「作者名上方 + 粉色渐变地图钉 SVG」—— emoji 在部分系统会被渲染成
  方块，且位置作为「在哪里拍的」这一层信息放在名字上方更符合阅读顺序。渐变 id 用 `useId()`
  保证每个条目唯一（沉浸流同页渲染多条时不会互相覆盖）。

## [0.48.3] - 2026-11-28

### 修复

- **位置（POI）在首页与作者连播里不显示**（`internal/modules/feed/handler.go`）：上一版把话题与声明
  补进了列表，但位置仍只在 `compose(full=true)`（详情）里查 `contents.poi`，于是同一个作品
  「从首页看没有位置、点进详情才有」。现在 `enrichListMeta` 里再用一条 `SELECT id, poi
  FROM contents WHERE id = ANY($1)` 批量补齐，列表与创作者页（同时也是连播的数据源）都带上。

### 改进

- **内容声明不再做胶囊框**（`apps/web/app/components/immersive/InfoLayer.vue`）：
  去掉 `border` / `background` / `padding` / `border-radius`，改成与「位置」「文案」同一层的纯文字
  （12px 主色 + 同款文字阴影）。原来的白描边 + 深底看起来像按钮，也和下方话题标签抢视觉。
  `m138` 扩到 14 项：新增「列表接口返回位置」「详情页显示位置」「声明无边框」「声明无底色」
  「首页沉浸流显示位置」「连播里位置与声明」。

## [0.48.2] - 2026-11-28

### 修复

- **发布设置里选的话题标签与内容声明在播放界面不展示**：两处断点叠在一起。
  ① 后端 `feed` 只在 `compose(entry, full=true)`（详情）里查 `TagsFor` / `LabelsFor`，
  列表 `/api/v1/feed` 与创作者页 `/api/v1/creators/{handle}` 都走 `full=false`，
  于是这两条链路**根本没有 tags / declarations 字段** —— 前端只能从 description 里抠 `#话题` 文本，
  而作者在「发布设置」里选的话题并不写进描述，整条漏掉（`internal/modules/feed/handler.go`）。
  ② `ImmersiveItem` 虽然被 `ImmersiveDetail` / `AuthorSwipeFeed` 传了 `:declarations`，
  但它既没声明这个 prop 也没透传给 `InfoLayer`，声明因此在所有播放页都渲染不出来。
  ③ 首页 `pages/index.vue` 的标签用的是 `tags(item.description)`（纯文本正则），
  与详情页的 `mergeDetailTags(item.tags, description)` 不是同一口径。
  改法：新增 `Handler.enrichListMeta(ctx, items)`，按 ID 一次 `ANY` 批量补 tags 与声明
  （两条 SQL 固定、与条数无关，符合 `PERFORMANCE.md` 的 N+1 约束），`list` 与 `creator`
  各调一次；`ImmersiveItem` 增加 `declarations?: ContentLabel[]` 并透传；首页改用
  `mergeDetailTags(item.tags || [], item.description || '')` 并补 `:declarations`。
  新增 `m138-topics-declarations.js`（8 项）：接口层 tags/声明、详情页话题 + 文案 + 声明、
  首页沉浸流两者、作者连播话题。三条真实作品分别覆盖「只有话题」「只有声明」两种情况。

## [0.48.1] - 2026-11-28

### 修复

- **无操作淡出的范围收窄到只有下方功能条**（`apps/web/app/components/immersive/ImmersiveItem.vue`）：
  0.48.0 把右侧操作栏和作者信息层也一起压到 22%，但那两处本来就不抢视线，压暗后反而看不清
  是谁的作品、有多少赞。现在 `.is-idle` 只作用于 `.player-bar`，`.rail` / `.info` /
  `.gallery-indicator` 保持原亮度。`m136` 的两条断言随之改成「右侧操作栏保持常亮」
  「作者信息层保持常亮」，避免以后又被改回去。

## [0.48.0] - 2026-11-28

### 新增

- **播放页浮层无操作 1.5 秒自动淡出**（`apps/web/app/components/immersive/ImmersiveItem.vue`）：
  播放中 1.5 秒没有指针 / 滚轮 / 键盘 / 触摸动作时，控制条、图集指示器、右侧操作栏、作者信息层
  一起压暗到 `opacity: .22`，让画面成为唯一焦点；任何动作立刻恢复（240ms 过渡，
  `prefers-reduced-motion` 下直接切换）。三条刻意的边界：
  ① **只在播放中生效** —— 暂停时用户多半正在找按钮，压暗反而碍事；
  ② **鼠标停在控制条上不算无操作**（`pointerenter/leave` 置 `idleHeld`），否则手放在按钮上等 1.5 秒
  会被压暗；
  ③ **只降透明度，不隐藏也不禁用 `pointer-events`** —— 观众不用先「唤醒」才能点。
  监听只挂在激活条目上（`watch(props.active)` 增删），沉浸流不会随渲染条数累积多个监听器。
  新增 `m136-idle-fade.js`（13 项）：静止后压暗、动鼠标恢复、悬停不压暗、移开再压暗、暂停常亮、
  按键可唤醒、淡出时仍可点击、移动端同样生效。
  顺带修 `m119`：起始作品的下标原来写死为 1，作者发了新作品后位置变化会误报，改成按
  `/api/v1/creators/{handle}` 的公开列表运行时计算。

## [0.47.19] - 2026-11-28

### 改进

- **「连播」「清屏」两个开关的文字也改为控制条主色**（`apps/web/app/components/immersive/ImmersiveItem.vue`）：
  `.pb-toggle` 的 `color` 从 `--vp-im-text-secondary` 改为 `--vp-im-text-primary`；
  原来那条 `.pb-toggle.on { color: primary }` 因此变成冗余，一并删除 ——
  开关的开 / 关只靠左侧滑块底色区分（开态品牌粉、关态 `rgba(255,255,255,.24)`），文字不再随状态变深浅。
  `m132` 的同色断言把「连播」「清屏」纳入，并新增一条「滑块半透明底 + 文字主色」。

## [0.47.18] - 2026-11-28

### 改进

- **清晰度与倍速两个文字按钮改为控制条主色**（`apps/web/app/components/immersive/ImmersiveItem.vue`）：
  它们走 `.pb-word` 的 `--vp-im-text-secondary`（`#a1a1aa`），与两侧已统一的图标（`#f5f5f7`）深浅不一。
  改成 `--vp-im-text-primary` 后整条控制条（播放/时间/弹幕三颗/清晰度/倍速/小窗/音量/循环/全屏）
  除弹幕开启态的品牌粉外只有一个颜色；`.pb-word.on` 仍在最后，开态照旧覆盖成品牌粉。
  `m132` 的同色断言把清晰度、倍速一起纳入。

## [0.47.17] - 2026-11-28

### 改进

- **图集轮播按钮也并入同一套图标**（`apps/web/app/components/immersive/ImmersiveItem.vue`）：
  上一版统一了视频控制条的播放/暂停、音量/静音、全屏，图集浏览器的「自动轮播/暂停轮播」还是
  `ImIcon` 的 24 网格字形。现在同样换成 32 网格内联 SVG（`viewBox="3 3 26 26"`、`.pb-line` 18×18、
  `stroke-width="2"`、`currentColor`），与视频那条完全同形同色。`m132` 增到 23 项，
  新增「图集轮播按钮同规格同色」两条。
  至此控制条与图集工具条上的静态操作图标全部同一套；移动端顶栏那颗 22px 常驻静音按钮仍走
  `ImIcon`（尺寸不同，未纳入本次统一）。

## [0.47.16] - 2026-11-28

### 改进

- **控制条图标全部统一为同一套 32 网格，并统一颜色**（`apps/web/app/components/immersive/ImmersiveItem.vue`）：
  播放/暂停、音量/静音、全屏这三组原来还是 `ImIcon` 的 24 网格（stroke 1.7），与已换的弹幕三颗、
  小窗、循环（32 网格、stroke 2）混排时线宽与视觉重量不一致。现在全部改成内联 SVG，
  规格完全对齐：`viewBox="3 3 26 26"`、`18×18`（`.pb-line`）、`stroke-width="2"`、
  颜色一律 `currentColor`；图形按原 24 网格形状等比换算到 32 网格（描边三角、双竖线暂停、
  喇叭 + 声波/叉、四角 L 形全屏）。图集工具条那处「全屏」一并替换。
  颜色统一：新增 `.pb-word.pb-icon { color: inherit }` —— 图标型按钮（弹幕开关/设置）跟随
  控制条主色 `rgb(245,245,247)`，不再走 `.pb-word` 的次级灰 `rgb(161,161,170)`；
  倍速/清晰度这类文字按钮仍保持次级灰，弹幕开启态的 `--vp-im-accent` 由 `.pb-word.on` 覆盖。
  `m132` 扩到 21 项：覆盖五个图标的图形特征/尺寸/描边、音量静音两态互换、
  以及「除弹幕开关外全部同色 + 开启态粉色」。`m129` 的「关闭态用次级灰」断言同步改为控制条主色。

## [0.47.15] - 2026-11-28

### 改进

- **控制条「小窗」与「循环播放」换成同一套 32 网格图标**（`apps/web/app/components/immersive/ImmersiveItem.vue`）：
  两颗原来走 `ImIcon` 的 24 网格字形（stroke-width 1.7），与弹幕三颗的 32 网格混排时线宽和视觉重量不一致。
  现在改为内联 SVG，规格与弹幕三颗完全对齐 —— `viewBox="3 3 26 26"`、`18×18`（新增 `.pb-line` 类）、
  `stroke-width="2"`、颜色一律 `currentColor`（跟随 `.pb-secondary` 的次级灰）。
  小窗由「播放器外框 + 右下圆角小窗 + 左上进入箭头（填充）」三部分构成，循环是单条闭合箭头路径；
  原 SVG 的 `#4E5969` 同样换成 `currentColor`。`ImIcon` 里的 `pip` / `loop` 字形保留未删（移动端可复用）。
  新增 `m132-player-icons.js`（14 项）：图形构成、尺寸与 viewBox、描边宽度、与同组「全屏」同色、点击不报错。

## [0.47.14] - 2026-11-28

### 修复

- **弹幕三颗图标看起来比其它图标小一圈**（`apps/web/app/components/immersive/ImmersiveItem.vue`）：
  32 网格那套图形的包围盒只占 32 的约 59%（旧图标占 72%），同样 18×18 渲染出来实际只有 ~10px，
  比原来小 20% 以上。改法：`viewBox` 从 `0 0 32 32` 收紧到 `3 3 26 26` ——
  图形的显示宽度从 ~10px 回到 ~13px，与旧图标持平；`svg` 盒子仍是 18×18、点击区 30×30，
  布局与相邻的「表情」「发送」不变（`m129` 增加 viewBox 断言，防止以后被改回 32 网格）。

## [0.47.13] - 2026-11-28

### 改进

- **播放器弹幕三颗图标统一为 32 网格线性风格**（`apps/web/app/components/immersive/ImmersiveItem.vue`）：
  换成同一套图形 —— 开关两态与「弹幕设置」都是「气泡 + 弹字」，右下角分别挂对勾（开）、
  带斜线的方形标记（关）、齿轮（设置）。原 SVG 里的 `#4E5969` 深灰与 `#F04142` 红勾统一改成
  `currentColor`：控制条是深色底，深灰看不见；且开态本来就是品牌粉，单色才能与相邻图标一致。
  尺寸仍 18×18（`.pb-danmaku`），点击区 30×30，开启态品牌粉 / 关闭态次级灰不变。
  `m129-danmaku-icon.js` 扩到 15 项（含「开态有对勾无关闭标记」「关态有标记无对勾」
  「设置图标同系列同尺寸」）。

## [0.47.12] - 2026-11-28

### 改进

- **播放器弹幕开关换成「气泡 + 弹字」图标**（`apps/web/app/components/immersive/ImmersiveItem.vue`）：
  开启态是新给的文字气泡图形，关闭态是同一图形加一道斜杠穿过气泡。尺寸与配色沿用改造前的口径 ——
  图标 18×18（`.pb-danmaku`）、点击区 30×30、开启态品牌粉（`--vp-im-accent`）、关闭态次级灰
  （`#a1a1aa`）；两个 path 都是 `fill="currentColor"`，靠 nonzero 自然镂空，未加
  `fill-rule` / `fill-opacity`。新增 `m129-danmaku-icon.js`（12 项）把「图形特征 + 尺寸 + 两态颜色 +
  aria 状态 + 来回切换」钉住，避免以后换图标时尺寸/配色漂移。

## [0.47.11] - 2026-11-28

### 修复

- **清缓存后 `CssSyntaxError: Unknown word useCaptcha` 仍会复发**（`apps/web`）：0.47.10 判定为
  「`.nuxt/cache` 残留」并不完整 —— 清空 `.nuxt` 全部生成物后重启，错误依旧出现一次，
  位置在 `Rendering GET /publish` 之后。真实触发源是**还开着的旧标签页**：组件删掉 `<style>` 块后，
  这些页面在 HMR 重连时仍按旧模块地址请求 `Xxx.vue?vue&type=style&index=0&scoped=…`，
  Vue 插件找不到对应块就把整份 SFC 交给 PostCSS，于是报语法错并弹满屏浮层（服务端 HTML 本身是干净的）。
  改法：`nuxt.config.ts` 新增开发期插件 `staleSfcStyleGuard`（`apply: 'serve'`、`enforce: 'pre'`）——
  在请求进入 Vue 插件之前，按 `/_nuxt/` 前缀映射回 `apps/web/app/…` 读源文件，
  确认**没有 style 块**时直接回 `200 text/css` 的空样式；有 style 块的组件原样放行，不误伤。
  现在旧标签页重连只会少一条 CSS，不再红屏。新增 `m128-stale-style-guard.js`（7 项）双向验证
  「该拦的拦住 / 正常样式不被替换」。

## [0.47.10] - 2026-11-28

### 修复

- **开发环境任意页面 500：`CssSyntaxError ... Unknown word useCaptcha`**（`apps/web`）：现象是
  dev 下打开任何页面（包括后台点「举报中心」里的对象标题跳转）都可能报
  `CaptchaDialog.vue?vue&type=style&index=0&scoped=94bb48b0&lang.css:4:9: Unknown word useCaptcha`，
  并被 Vite 叠加成编译错误。根因是 0.47.8 把 `CaptchaDialog.vue` 的 `<style scoped>` 换成
  `useHead` 注入后，`.nuxt/cache`（约 36MB 的 Vite 转换缓存）与 `node_modules/.vite` 里仍留着
  「这个组件有 style 块」的旧记录：浏览器/模块图继续请求 `?vue&type=style&index=0`，插件拿不到
  对应块就把整份 SFC 当 CSS 交给 PostCSS，第 4 行正是 `import { useCaptcha ... }`。
  改法：删除两处缓存后重启 dev（`?type=style` 那个地址从 500 变 404，组件里已确认没有 style 块）；
  顺手把组件注释里那串 `<style scoped>` 改成文字描述，避免排查时误判。
  另附对照实验结论：`@vue/compiler-sfc` 解析 script 内注释里的 `<style>` 字样时
  `descriptor.styles.length` 仍为 0（不会被当成块起点），所以问题不在注释，只在缓存。
  新增 `.tools/headless-test/m127-admin-report-jump.js`（9 项）覆盖「后台 → 举报中心 → 点对象标题
  → 目标作品页」这条链路，以后同类编译失败会被它拦住。

## [0.47.9] - 2026-11-28

### 修复

- **Wappalyzer 把站点标成用了 hCaptcha / GeeTest（关闭人机验证时）**：现象是后台人机验证选
  「关闭」，第三方技术栈探测器仍然在「安全」分类下列出 hCaptcha 与 GeeTest，看起来像前端
  偷偷加载了验证代码。根因不在页面也不在 JS —— `apps/web/server/plugins/security-headers.ts`
  把四家的域名（`js.hcaptcha.com`、`static.geetest.com`、`challenges.cloudflare.com`、
  `www.gstatic.com` 等）**静态**拼进了 CSP 的 `script-src`/`frame-src`/`img-src`/`connect-src`，
  而这类探测器正是读响应头里的脚本来路判定技术栈（注释里原本也写着「CSP 是静态响应头、
  读不到后台配置」）。改法：CSP 改成按开关生成 —— `buildCSP(withCaptcha)`，开关由
  `captchaEnabled()` 读 `/api/v1/auth/captcha/config` 并缓存 30 秒；关闭时四组域名一个都不出现，
  开启时原样放行；后端不可达/超时沿用上次判定（初始放行），保证真实验证不会被 CSP 拦死。
  顺带把首屏最后两个带服务商暗示的模块收干净：`useCaptchaGate.ts` 改名 `useHumanCheck.ts`
  （`needsHumanCheck` / `submitWithHumanCheck`，命名不再带服务商字样 —— 探测器也会正则扫 JS 内容），
  `useCaptchaDialog.ts` 删除，`app.vue` 与 `useCaptcha.ts` 各自用同一个 `captcha-dialog` state key
  声明（同 key 即同一份状态）。现在关闭状态下：登录页请求列表零 `captcha` 字样、CSP 零验证域名、
  HTML 零服务商字样，`useCaptcha.ts` 与 `CaptchaDialog.vue` 一条都不下载。

## [0.47.8] - 2026-11-28

### 修复

- **关闭人机验证时仍会加载验证相关代码**（`apps/web`）：现象是 Network 里能看到
  `CaptchaDialog.vue?type=style`、`composables/useCaptcha.ts`，登录页一进来还会请求
  `/api/v1/auth/captcha/config`，看起来像「没启用却下载了一整套验证」。根因有三处：
  ① 弹窗组件的样式写在 `<style scoped>` 里，Nuxt 开发模式会把全图组件的 scoped 样式作为
  独立 `<link>` 列进每个页面的 SSR 输出（生产则是随 chunk 走的独立 CSS）；
  ② 根组件 `app.vue` 为了读 `dialog.open` 直接 `useCaptcha()`，把整个编排层（配置请求 +
  弹窗流程）带进首屏 chunk；③ 登录页 `onMounted` 主动 `load()` 探测开关。
  改法：样式搬进 `components/base/captchaStyles.ts` 字符串，由弹窗组件 `useHead` 在打开时
  注入（卸载自动移除，CSP 的 `style-src 'unsafe-inline'` 已放行），组件不再含 `<style>`；
  新增 `composables/useCaptchaDialog.ts`（只含一个 `useState`）供根组件读开关；新增
  `composables/useCaptchaGate.ts` 承担「提交 → 判定 `captcha_required` → 动态 import 编排层
  → 重试」的兜底，`login.vue` / `reset-password.vue` / `settings/index.vue` 改用
  `submitWithCaptcha`；`useCaptcha.prompt()` 改为「未读配置就先读」，删掉登录页的预查。
  现在关闭状态下首屏只剩两个极小模块（`useCaptchaDialog.ts` 一个 `useState`、
  `useCaptchaGate.ts` 几十行判定），`useCaptcha.ts` 与 `CaptchaDialog.vue` 一条都不下载，
  `/auth/captcha/config` 零请求；后台开启后链路不变（弹窗 → 带 token 自动重试）。

## [0.47.7] - 2026-11-28

### 改进

- **人机验证组件改为按需加载，关闭时连代码都不下载**：此前 `CaptchaDialog` 静态挂在 `app.vue`，
  四家服务商的挂载逻辑（约 6KB）随主包下发，即使后台关着验证也会被下载。改法：
  `defineAsyncComponent(() => import('~/components/base/CaptchaDialog.vue'))` + `v-if="captchaOpen"`，
  只有服务端回 `captcha_required`、弹窗真要打开时才拉这个独立 chunk；服务商脚本仍是挂载时再插 `<script>`。
  注意 `CaptchaDialog` 要在 `onMounted` 里补一次首次挂载：异步组件创建时 `open` 已经是 true，
  `watch` 不会为初始值触发，而 `nextTick` 又早于组件真正插进 DOM（`host` 还是 null），
  只靠 `immediate` 会得到一个空白弹窗。
  验证脚本 `.tools/headless-test/m125-captcha-lazy-chunk.js`：关闭时零 chunk、零服务商脚本、无弹窗（5 项）；
  `m115-captcha-ui.js` 12 项（开启后弹窗→令牌→自动重试登录、2FA 只在动态码一步验证）通过。

## [0.47.6] - 2026-11-28

### 修复

- **人机验证关闭时不再把上一家的站点密钥发给匿名访客**：`/api/v1/auth/captcha/config` 以前无条件返回
  `provider` 与 `site_key`，关掉验证后前端仍能拿到上次配置的 Turnstile key（后台切到「关闭」只改了
  `provider`，key 留在库里）。改法：`captcha.Config.Public()` 在 `Enabled()` 为假时统一返回
  `{enabled:false, provider:"off", site_key:""}`；后台读接口 `AdminView()` 不变，管理员仍能看到自己填过的值。
  验证：`curl /api/v1/auth/captcha/config` 返回 `{"enabled":false,"provider":"off","site_key":""}`；
  `m114-captcha.js` 13 项（开启后仍能正常弹窗与校验）通过。

## [0.47.5] - 2026-11-28

### 改进

- **评论表情改用系统字体，Noto 3D 图片全部下线**：表情面板与评论正文不再渲染 `/emoji3d/*.png`，
  直接输出 Unicode 字符，由操作系统自带表情字体出图（Windows 是 Segoe UI Emoji、macOS 是
  Apple Color Emoji、Android 是 Noto Color Emoji）。删除 `apps/web/public/emoji3d/`（226 张 PNG，
  1.8MB）、导出脚本 `scripts/sync-emoji3d.mjs` 与根 `package.json` 的 `emoji:sync`；
  `app/utils/emoji.ts` 只保留分类清单，`EmojiPanel` 的格子改用统一字号（22px / 窄屏 24px）保证栅格整齐。
  评论区表情按原字符渲染，复制、搜索、读屏都能拿到原文；ZWJ 组合（`😮‍💨`、`❤️‍🔥`）与肤色修饰
  也不会再出现「清单内是 3D 图、清单外是系统字形」的割裂。
  验证脚本 `.tools/headless-test/m124-emoji-system-font.js`：11 项（正文原字符、面板无 `<img>`、
  分类与数量不变、点选插入字符本身、全程不请求 `/emoji3d`）。

## [0.47.4] - 2026-11-28

### 修复

- **刷新后「点一下画面」开声音会连带暂停，看起来像开关没记住**：0.47.3 的交互恢复只监听
  pointerdown / keydown / touchstart 且排除了按钮，点画面虽然能解除静音，但紧接着的 click 又把视频暂停，
  用户看到的是「点了反而停住」；另外 `playing` 时那条自动恢复没有校验，浏览器拦下解除静音时
  视频会停在暂停态。改法：交互恢复不再排除画面区域，解除静音后**吞掉紧跟的那一次播放切换**
  （点画面 / 空格），所以「点一下 = 只开声音、继续播」；自动恢复统一走 `applySound()`，
  120ms 后校验一次，被浏览器暂停就退回静音续播，绝不把画面停在暂停态。
  浏览器仍不允许无手势的带声音自动播放，冷启动会先静音起播（这一点靠 Media Engagement Index
  或第一次交互解锁）。验证脚本 `.tools/headless-test/m123-audio-preference.js` 14 项覆盖上述路径。

## [0.47.3] - 2026-11-28

### 修复

- **声音开关和音量刷新后不再丢失**：现象是每次刷新都要重新点一次「取消静音」，音量滑块也回到 100%。
  根因是 `<video>` 创建时就写死 `muted = true`，静音状态与音量只活在内存里，刷新即重置。
  改法：新增 `app/utils/playerAudio.ts`，把 `{ muted, volume }` 存进 localStorage；`useImmersivePlayer`
  在首次 `load()` 时恢复（不放在 setup，避免 SSR 与客户端首帧的图标记号不一致），`setMuted` / `setVolume`
  即时落盘。
  浏览器只允许**静音**自动播放，所以口径是「先静音起播、再按用户选择补声音」：出画面后先试一次解除静音
  （Chrome 的 Media Engagement Index 放行就直接有声；被拦会在下一帧暂停，180ms 内检测到就退回静音续播，
  画面不会卡住）；仍被拦时，在页面第一次真实交互（滑动 / 点画面 / 按键，按钮与链接除外）把声音接回来，
  不用再去点音量键。点了静音会记住静音，刷新后不会被自动打开。
  验证脚本 `.tools/headless-test/m123-audio-preference.js`：12 项（默认静音、点击落盘、刷新后一次交互即有声、
  静音同样被记住、音量 0.35 恢复、脏数据回落默认、桌面端同口径）。

## [0.47.2] - 2026-11-28

### 修复

- **同一位用户在视频页和个人主页显示成两张不同的脸**：没有头像的用户（`avatar_key` 为空）在右侧操作栏
  回落 `/demo/cN.jpeg` 演示照片，个人主页则是昵称首字，看起来像两个人。根因是 `useFeed.avatar()`
  在没有头像时按 id 取演示图。改法：删掉这条回退，只返回真实头像地址；`ActionRail` 无头像时渲染
  「昵称首字 + 按用户 id 取的色相底」，与个人主页 / 评论列表同一口径。`/demo/cN.jpeg` 仍作为
  演示图集的素材保留（`scripts/seed-demo.sql` 在用）。
- **关系列表（关注 / 粉丝 / 赞过我）永远显示演示照片**：`/api/v1/me/relations` 不返回头像，前端
  `avatarOf()` 无条件按 id 取 `/demo` 图，连有头像的用户也是陌生人的脸。改法：`RelationItem` 增加
  `avatar_url`（一次 `Avatars(ANY)` 批量取 key 再签名，SQL 条数与人数无关），前端按「真图 / 昵称首字」
  两分支渲染。
  验证脚本 `.tools/headless-test/m122-avatar-consistency.js`：无头像作者的操作栏是「用」、有头像作者是
  真图、关系列表两种分支都对且不再出现 `/demo` 图。

## [0.47.1] - 2026-11-28

### 修复

- **其他用户个人主页头像显示成「0」**：没有上传过头像的用户（`users.avatar_key` 为空）在 `/creator/<夜街号>`
  会拿夜街号首字当占位，000009 就是一个「0」，和「我」页（昵称首字）不一致，看着像坏图。根因是创作者页
  的占位字符取 `nightId.slice(0,1)`，其余页面取昵称首字。改法：统一取 `display_name` 首字（缺省回退
  「用户 + 夜街号」），并把昵称收成一个 `displayName` computed，页面标题、og:title、头像 alt 都不再各处拼串。
  验证脚本 `.tools/headless-test/m121-creator-avatar-fallback.js`：无头像用户不渲染 `<img>` 且占位为「用」、
  有头像用户照常加载、短夜街号 `/creator/9` 同样正确。

## [0.47.0] - 2026-11-28

### 新增

- **非首页沉浸页左上角增加「返回上一页」**：`/video/<slug>`、`/image/<slug>` 与作者连播页的左上角
  出现与消息 / 创作者页同款的 34×34 圆形返回钮（`←`，`aria-label` 为「返回上一页」）。站内还有上一页
  就用浏览器回退，直接打开深链接（没有站内历史）时回首页，避免把人留在空白页。
  组件 `ChromeBars.vue` 新增 `back` 属性，返回钮独立于顶栏定位、层级压在顶栏之上。

### 改进

- **详情页顶栏撤掉「关注 / 推荐」页签**：这两个页签只在首页切频道，详情页点了没有反应；
  现在详情页与作者连播页的顶栏只保留右侧搜索，左上角交给返回钮（`show-channels=false`）。
- **暂停时顶栏 / 底栏出现不再影响返回钮**：返回钮固定定位，视频暂停顶栏滑入时只多一层玻璃背景，
  位置与尺寸都不变；底部控制条贴底 / 抬起仍走 `bottom` 的 200ms 过渡，与底栏出现同步。

## [0.46.0] - 2026-11-28

### 新增

- **从个人主页点进作品后，上下滑动连播这位作者的作品**：`/creator/<夜街号>` 与「我」页的视频卡片
  链接带上 `?author=<夜街号>`，详情页据此把单条渲染换成作者范围的可滑动列表 —— 滚轮 / 触摸 /
  `↑` `↓` 切换，滑到哪条自动播哪条，从被点的那条开始，只含视频（图集剔除）。
  列表复用公开的创作者接口（与个人主页网格同一份数据），当前作品不在公开列表里
  （自己的草稿 / 私密 / 未审核）时补到第一条，仍可播放；作者不存在或接口失败时退回单条详情。
  组件 `apps/web/app/components/immersive/AuthorSwipeFeed.vue`，滑动与底栏收起逻辑与首页沉浸流同口径。
- **作者连播的分享链接带作者范围**：在连播里点分享复制出来的是 `/video/<slug>?author=<夜街号>`，
  对方打开也在同一位作者的作品之间滑动。不带 `?author=` 的深链接仍是原来的单条详情。

### 修复

- **详情页「晚点再看」状态首屏不取**：详情是 SSR 直出的，`watch(item.id)` 在 setup 阶段就已就位、
  不会再触发，导致右侧「⋯」菜单里的「晚点再看」永远显示未加入。改法：挂载时在非连播模式主动取一次状态。

## [0.45.4] - 2026-11-28

### 修复

- **作品详情页右上角不再出现「晚点再看」胶囊**：从个人主页、搜索或分类点进作品时，右上角会多出
  一颗「晚点再看」胶囊，与顶栏「搜索」按钮抢同一块位置（胶囊 `right:20px`、搜索按钮 `right:16px`
  宽 44px，两者完全重叠）；PC 端视频播放时顶栏自动收起，这颗胶囊就孤零零挂在角落，看起来像
  残留控件。根因是详情页从 0.10.0 起保留了一颗独立按钮，且只在 `max-width:780px` 时隐藏，
  桌面端一直与顶栏重叠。改法：下线这颗胶囊与其样式，功能入口只保留右侧「⋯」菜单一项
  （状态回显、未登录引导、提示文案均不变），右上角只留顶栏搜索。
  验证脚本 `.tools/headless-test/m118-detail-watchlist-capsule.js`：详情页无胶囊、顶栏搜索按钮
  中心点命中自身、右上角 72px 内无「晚点再看」文字、菜单入口仍在、390px 同样无胶囊。

## [0.45.3] - 2026-11-28

### 修复

- **新建话题命中敏感词不再直接拒绝**：话题名接入 `spam.Check` 实时检测，未命中时自动创建为
  `available` 并立即加入已选话题；命中或检测异常时创建为 `pending`，前端提示“已提交审核，
  通过后即可选用”。同名话题仍幂等返回原记录，其他写接口的敏感词直接拒绝行为不变。

## [0.45.2] - 2026-11-28

### 改进

- **内容声明弹窗字号与网站表单对齐**：标题从 15px 调整为 14px，说明从 12px 调整为
  11px，声明选项与取消/确定按钮从 13px 统一为 12px；同时收紧选项行内边距并保留
  44px 最小触控高度，解决弹窗文字偏大、与发布页其他控件不匹配的问题。

## [0.45.1] - 2026-11-28

### 改进

- **内容声明改为单选弹窗**：发布设置不再内联展示多选标签，改为「添加 / 修改」打开
  「对作品内容添加声明」弹窗；选项替换为内容由AI生成、内容为个人观点或见解、内容为转载信息、
  内容含营销推广信息、虚构演绎仅供娱乐、无需添加自主声明。取消不修改，确定后随草稿自动保存；
  作品详情与后台审核最多展示一条声明。

## [0.45.0] - 2026-11-27

### 新增

- **发布设置新增内容声明**：作者可多选「声明原创 / 含AI生成内容 / 未经作者授权，禁止转载 /
  个人观点，仅供参考 / 内容含营销推广信息 / 含虚构演绎内容」，声明随草稿自动保存与恢复；
  作品详情在普通标签下方公开展示，后台审核队列同步展示。声明使用独立定义表与关联表，
  不混入普通标签和搜索结果。

### 修复

- **作品详情不显示数据库普通标签**：详情接口此前只返回标题、简介和位置，没有读取
  `content_tags`，导致已存标签「城市」等在详情丢失。现在详情批量返回普通标签，并与简介中的
  `#话题` 合并去重、最多展示 8 个，历史作品无需重新发布即可恢复标签显示。

## [0.44.0] - 2026-11-16

### 新增

- **后台「功能开关」新增 SMTP 邮件发送配置**：Outbox 邮件此前只认环境变量
  （YJ_SMTP_HOST/YJ_SMTP_FROM），未配置时 email.send 事件直接死信。现在 SMTP 参数
  （服务器 / 端口 / 用户名 / 密码 / 发件人）可在后台「功能开关」页动态配置：
  - 配置存 `system_settings` 的 `smtp.*`，**逐字段 DB 优先、缺项回落环境变量**；
    密码留空表示保持原值（后台不回显）。
  - 发送侧（Worker）每次发送前取当前配置（30 秒配置缓存；保存发生在 API 进程、
    跨进程靠缓存窗口传播，保存后约 30 秒内生效），死信原因更新为指向后台配置入口。
  - `internal/modules/email/config.go`（配置读写 + 30 秒缓存服务）、
    `internal/modules/email/email.go`（Sender 改为按次取参）、
    `internal/modules/admin/smtp_settings.go` + `handler.go`（GET/PUT
    `/api/v1/admin/settings/smtp`，保存走 step-up 并写审计）、
    `apps/web/app/components/admin/AdminFeatureFlags.vue`（SMTP 配置面板）。
  - 验证：E2E——后台保存（step-up 链：通行密钥 / TOTP）→ smtp.* 5 行落库 → 重试
    Outbox 死信事件，报错从「SMTP 未配置」变为真实拨号错误（Worker 已按新参数
    smtp.example.com 拨号）；签名 GET 响应带 cache-control；go 门禁全过。
    验收期间临时关闭的人机验证已恢复为 turnstile 原配置。

## [0.43.0] - 2026-11-16

### 新增

- **设置新增登录设备管理：列出活跃会话，可退出其他在线设备**：
  - 设置 → 账号组新增「登录设备管理」入口，进入独立子页（与设置页同一套视觉语言，
    `settings/index.vue` + `settings/devices.vue` 平级路由，避免父子嵌套无出口的问题）。
  - 列表口径对齐设计稿：「最近登录的设备」逐行展示设备名（UA 归纳：Windows 电脑 /
    未知设备…）、`IP · 浏览器`（Google Chrome / 其他浏览器…）、登录时间；当前设备带
    绿色「当前在线」标识排最前。
  - 「退出设备」仅对其他在线设备开放（当前设备走原有「退出登录」）：确认弹窗后走
    step-up 安全验证链（通行密钥 / 两步验证 / 密码，服务端 `RequireStepUp` 闸门），
    成功后 Redis 会话删除 + `user_sessions` 审计行标记吊销，该设备需重新登录。
  - `internal/modules/auth/{session,repository,service,handler,devices}.go`：
    `GET /api/v1/auth/sessions`、`DELETE /api/v1/auth/sessions/{hash}`（hash 为令牌
    哈希 hex，64 位 hex 校验；拒绝吊销当前会话）。
  - 验证：多会话登录后列表齐全、当前标识正确；headless 走完整退出链（确认弹窗 →
    step-up 密码验证 → 行消失），DB `revoked_at` 落库；typecheck / go build 过。

## [0.42.2] - 2026-11-16

### 修复

- **人机验证组件报错时只显示「验证组件加载失败」，看不出根因**：`CaptchaDialog` 的
  `error-callback` 原来丢掉服务商错误码，用户只看到一句通用提示、也没有重试入口。
  现在把错误码透传出来翻成可操作文案——`1102xx`（站点 / 域名不被接受）显示
  「当前域名未在验证服务中启用，请添加后再试」，`300xxx`（连不上验证服务）显示
  「网络无法连接验证服务，请检查网络后重试」，其它仍是通用提示；错误行右侧加「重新加载」，
  点击递增 `attempt` 重新挂载组件（Turnstile 出错时会自己移除 iframe，没有这个入口只能关弹窗重来）。
  原始错误码只打到控制台（`[captcha] turnstile error 110200`），界面不留内部细节。

### 改进

- **后台「功能开关 → 人机验证」补一条域名提示**：选中服务商后多显示一句
  「服务商后台要把本站域名加入允许列表（本地调试要把 localhost 一起加上），否则验证组件会报错」。
  这次前台报的是 Turnstile `110200`：Site Key 本身有效，但 localhost 不在该 widget 的
  Hostname Management 里。

## [0.42.1] - 2026-11-16

### 修复

- **后台「功能开关 → 人机验证」保存后刷新回落成「关闭」**：现象是填好服务商与 Site Key /
  Secret Key 点保存、提示「已保存」，库里也确实有值，但刷新页面服务商又变回「关闭」、
  状态显示「未启用」。根因在 `cmd/api/main.go`：对象存储可用时会**重建一次 `adminHandler`**
  （原本为了补注入 poster 存储），重建后丢掉了此前 `SetCaptcha` 注入的人机验证服务，
  `GET /api/v1/admin/settings/captcha` 因此走了 `h.captcha == nil` 分支、恒返回「关闭」；
  而 `PUT` 仍照常写库，只是跳过了缓存失效。
  改法：给 `admin.Handler` 增加 `SetStore`，组装层改成补注入对象存储而不是重建 Handler；
  后台读取接口改为直接读库（`captcha.LoadConfig`），配置页显示真正落库的值，不再走 30 秒缓存。
  回归：`m117-admin-captcha-persist.js` 12 项（面板显示已保存的服务商 / 已启用 / 密钥「已配置」、
  保存仍要二次确认、整页刷新后不回退、库里值不被改动）。

## [0.42.0] - 2026-11-16

### 新增

- **人机验证（登录 / 注册 / 找回密码 / 改密 / 通行密钥登录）**：后台「功能开关 →
  人机验证」可选 Cloudflare Turnstile、极验 Geetest v4、Google reCAPTCHA、hCaptcha 四家。
  - 后端 `internal/platform/captcha`：配置存 `system_settings` 的 `captcha.*`（provider /
    site_key / secret_key），30 秒缓存 + 后台保存后主动失效；`Require` 是统一闸门，
    未启用直接放行，启用后缺 token 返回 400 `captcha_required`，校验失败返回
    `captcha_invalid`。四家分别走各自 siteverify；极验按 v4 口径拼
    `sign_token=HMAC-SHA256(lot_number, captcha_key)` 并同时看 `status` 与 `result`；
    上游超时 / 报错一律按不通过（fail-closed）。
  - 接入点：注册、登录（**只在这次请求就要签发会话时校验**）、两步验证动态码、
    通行密钥登录 begin、找回密码发码与确认、修改密码。
  - **一个流程只验证一次**：开了两步验证的账号，密码那一步不要求人机验证，
    等动态码那一步才要求；前端据此只在第二次提交时弹窗。
  - 后台 `GET/PUT /api/v1/admin/settings/captcha`（保存需 step-up，写审计）；
    secret 只写不读，接口只回 `secret_configured`。
  - 前端 `base/CaptchaDialog.vue` + `useCaptcha`：白卡弹窗（标题「安全验证」、
    说明、组件区、服务商名、取消），四家 SDK 按需加载；**组件不在表单里**，
    点击按钮提交后收到 `captcha_required` 才弹出，通过后带结果自动重试原提交一次。
    弹窗挂载点用独立 div，避免 `replaceChildren` 删掉 Vue 的 v-if 注释锚点。
  - CSP 放行四家的脚本 / iframe / 图片域名（静态白名单，服务端只认启用的那一家）。
  - 回归：`m114-captcha.js` 13 项（公开配置不下发 secret、注册缺 token 被拒、
    未开 2FA 登录要验证、开 2FA 密码步不验证而动态码步验证）；`m115-captcha-ui.js`
    12 项（弹窗出现 / 组件不在表单 / 通过后自动登录 / 2FA 只弹一次）；
    `m116-admin-captcha-ui.js` 7 项（功能开关面板、四家下拉、secret 不回显）；
    `internal/platform/captcha` 5 个单测（Turnstile 通过/失败、上游故障 fail-closed、
    极验字段与 result 判定、secret 不下发）。

## [0.41.0] - 2026-11-16

### 新增

- **写接口限流**：新增 `internal/platform/ratelimit`（Redis 固定窗口，key 按
  `动作 + 用户`，`INCR` + `PEXPIRE` 一个 Lua 脚本原子完成；Redis 不可用时放行，
  不让依赖故障把所有人的操作都挡住）。超限统一走
  `httpserver.TooManyRequests`，返回 429 `rate_limited` + `Retry-After`，
  文案固定为「XX速度太快啦，休息一会儿再使用吧」。
  - 上传：创建作品 8 次 / 10 分钟、上传会话 10 次 / 10 分钟、图集图片 40 张 / 10 分钟、
    封面 20 次 / 10 分钟。
  - 互动：评论 8 条 / 分钟、点赞 20 次 / 分钟、收藏 20 次 / 分钟、
    评论点赞 20 次 / 分钟、关注 20 次 / 分钟。
  - 其它：弹幕 10 条 / 分钟、举报 10 次 / 小时、申诉 5 次 / 小时、
    头像 10 次 / 10 分钟、资料修改 20 次 / 10 分钟。
  - 点赞与收藏分开计数，不会因为连续点赞把收藏额度用掉。
  - 登录、搜索、GIF 搜索原有的限流不动。
- **前端配合**：`useInteractions` 给点赞 / 收藏加 in-flight 锁，同一作品请求未返回时
  忽略重复点击（连点只发一个请求，状态不会来回翻转）；
  `errorMessage` 改为**后端中文文案优先**，否则 429 会被本地的
  「操作太频繁，请稍后再试」覆盖，用户看不到「点赞速度太快啦」。
  - 回归：`.tools/headless-test/m112-rate-limit.js` 12 项全过（点赞第 21 次、评论第 9 条、
    弹幕第 11 条、创建第 9 次分别 429，收藏独立计数，带 `Retry-After`）；
    `m113-rate-limit-toast.js` 5 项全过（额度打满后页面点点赞，toast 显示
    「点赞速度太快啦，休息一会儿再使用吧」）；`ratelimit` 4 个单测通过。

## [0.40.2] - 2026-11-16

### 修复

- **密码登录被两步验证拦住后没有出路**：动态码输不出来（换了手机 / 验证器条目被删 /
  时间不准）时，挑战页只有「验证并登录」和「返回登录」，通行密钥明明绑过却用不上。
  - `apps/web/app/pages/login.vue`：挑战页新增「改用通行密钥登录」，走与一键登录相同的
    `passkey.login()`；成功后清空挑战再跳转。通行密钥本身就是第二因子，不再要求动态码。
  - 根因之一：`passkeyAvailable` 只在「记住了账号」时才查询，换设备 / 清过缓存时恒为
    false，按钮永远不出现；改为 `onMounted` 无条件查询 `/auth/passkey/available`。
  - `remember()` 现在同时更新 `remembered` ref。此前只写 localStorage，密码正确停在
    挑战页时点「返回登录」，内存里仍是未记住状态，只能重新填邮箱密码。
  - 挑战态把 `showPassword` 置 false：密码已经验过、账号确定，「返回登录」应落到
    「欢迎回来 + 继续使用 xxx + 通行密钥入口」，而不是空表单。
  - 回归 `.tools/headless-test/m111-totp-passkey-exit.js` 11 项全过（挑战页有出口 →
    点它登录回同一账号 → 返回登录显示「欢迎回来」与一键入口）；`m102` 11 项、
    `m105` 10 项保持全过。

## [0.40.1] - 2026-11-16

### 改进

- **前台「安全退出」后回到登录页，并直接给出「继续使用上一个账号 + 使用通行密钥登录」**：
  此前退出后跳 `/`，用户得自己再点「登录」才看得到一键入口，而后台退出后是直接停在
  登录页的，两边体感不一致。现在 `me/index.vue` 的 `confirmSignOut` 退出后
  `navigateTo('/login')`；登录页命中 30 天记忆时显示「欢迎回来」+ 账号 + 通行密钥按钮，
  点一下即可回到同一账号（实测 `/auth/me` 的 `user_id` 与退出前一致）。
- 登录页底部小字改为「这台设备会记住上次登录的账号，随时可以切换。」——原句
  「登录状态仅保存在本机，退出后即失效」既与事实不符（记忆保留 30 天），也属于
  不该出现在界面上的存储机制说明。
- 回归：`.tools/headless-test/m110-front-signout-passkey.js` 13 项全过（密码登录 →
  绑密钥 → 安全退出 → 停在 `/login` → 一键回到同一账号 → `last_used_at` 更新）；
  `m109-me-signout.js` 14 项同步改为断言跳 `/login`。

## [0.40.0] - 2026-11-16

### 新增

- **「我」页右上角增加「安全退出」**：常用入口最右、紧跟「发布作品」。
  - 第一次点击进入待确认（按钮变深红「确认退出」），3 秒内再点才真正退出，
    超时自动复位，防止误触；按项目口径只做二次确认、**不要求密码**，忘记密码也能退出。
  - 退出后清空内存里的 CSRF 令牌并回到首页；未登录态不再渲染该按钮。
  - 待确认态底色用 `#c8322b` 而不是 `--vp-im-danger`（#ff6961）：白字在浅红上
    对比度只有 ~2.4:1，加深后约 5.9:1。移动端（≤780px）与「发布作品」并排，实测不溢出。
  - 回归 `.tools/headless-test/m109-me-signout.js` 14 项全过（位置在发布作品右侧、
    同行同高、第一次点击不退出、3 秒复位、连点两次退出并回首页、会话 401、移动端不溢出）。

## [0.39.6] - 2026-11-16

### 修复

- **后台通行密钥验证通过后页面没反应**：接口都是 200、`last_used_at` 也更新了，
  但界面停在登录页。根因是密码登录会在 `useAdminApi().login()` 里写 `session`，
  而通行密钥只发了 `login/finish` 请求，没有刷新会话状态；`admin/index.vue` 的
  `<AdminLogin>` 也没监听 `@success`，`session` 一直是 null。
  - `useAdminPasskey().login()` 成功后调用 `loadSession()`，与密码登录保持同一出口。
  - `apps/web/app/pages/admin/index.vue`：`<AdminLogin @success="loadSession" />` 兜底。
  - 回归 `.tools/headless-test/m107-admin-passkey-land.js` 9 项全过：注册 →
    清会话 → 点通行密钥登录 → 登录页消失、出现「数据概览」等导航、`/admin/auth/me` 200。

## [0.39.5] - 2026-11-16

### 修复

- **后台登录用通行密钥一直「验证失败」**：前后台通行密钥共用同一站点（同 RPID），
  后台登录的 `login/begin` 没带 `allowCredentials`，系统选择器会把前台账号的密钥也列出来；
  用户选中前台那把后服务端在 `admin_passkeys` 里查不到，只返回通用 400。
  - `internal/modules/admin/passkey.go`：新增 `adminPasskeyDescriptors`，把后台全部
    凭证 ID 填进断言的 `allowCredentials`，浏览器只会列后台密钥；后台还没登记过密钥时
    直接返回 400 `passkey_not_registered`「还没有后台通行密钥，请先用密码登录，在系统设置
    的通行密钥区添加」，不再发空列表让用户盲选。
  - `internal/modules/auth/passkey_service.go` / `passkey_repository.go`：前台同样按
    `PasskeyDescriptors` 填列表（最多 200 条，超出自动回退可发现登录，避免漏掉老凭证）；
    空表返回 `passkey_not_registered`「还没有绑定通行密钥，请用密码登录后在设置里添加」。
  - 新增公开探针 `GET /api/v1/auth/passkey/available` 与
    `GET /api/v1/admin/auth/passkey/available`，登录页据此决定是否展示通行密钥入口。
- **记住账号但密钥已被删除时登录页空白**：`showPassword` 初值是 `!remembered`，
  通行密钥入口又因没有密钥不渲染，结果邮箱 / 密码表单也不显示。改为默认显示密码表单，
  只有「记住过账号 + 后端确认有凭证」才切到通行密钥入口；前台 `login.vue` 与后台
  `AdminLogin.vue` 同步。
  - 回归：`.tools/headless-test/m106-passkey-allowlist.js` 13 项全过（空表提示、
    前后台列表互不串台、注册后只列本域凭证）；`m103` 9 项、`m102` 11 项、`m105` 10 项保持全过。
    后台回归脚本不再 `DELETE FROM admin_passkeys` 整表清理，只删本次新增的 id。

## [0.39.4] - 2026-11-16

### 改进

- **敏感操作的二次确认改成二选一**：开了两步验证（TOTP）的账号只输入 6 位动态码，
  没开的才输入登录密码，不再要求「密码 + 动态码」两个都填。
  - `POST /api/v1/auth/step-up` 与 `POST /api/v1/admin/auth/step-up`：先看账号有没有
    TOTP 密钥，有就只校验 `totp_code`（缺码 `totp_required`、错码 `invalid_totp`），
    没有再校验 `password`（错码 `invalid_credentials`）；`password` 字段保留，
    老调用方传了也不会被要求。
  - `StepUpDialog` 按 `/auth/me` 的 `has_totp` 只渲染一个输入框（动态码或密码），
    身份信息返回前不渲染，避免先显示密码框再跳成验证码；「用通行密钥确认」仍可作为替代。
  - 闸门提示文案由「请重新输入密码确认」改为「请确认是你本人操作」，与实际要求无关。
  - 回归更新：`m105-passkey-stepup.js` 10 项（未开 2FA 只认密码、开 2FA 只认动态码、
    错码 `invalid_totp`）、`m90-stepup.js` 15 项（后台 UI 只剩动态码输入框）、
    `m101-user-totp.js` 26 项（关闭 2FA 用动态码换令牌）、`m103-admin-passkey.js` 9 项全过。

## [0.39.3] - 2026-11-16

### 安全维护

- **前后台添加通行密钥都要求二次确认**：新增一把能登录的钥匙属于敏感操作。
  - 前端流程改为「点击 → 设备验证（create）→ 身份确认弹窗 → finish 落库」，
    这样 `create()` 仍在用户手势里（Safari 要求），而 `register/finish` 无
    step-up 令牌一律 403；`register/begin` 只发一次性 challenge，不落库。
  - 前台 step-up 现在对**开启 TOTP 的账号要求动态码**：`POST /api/v1/auth/step-up`
    接受 `totp_code`，缺码返回 `totp_required`，防止只凭密码绕过第二因子。
  - `/api/v1/auth/me` 与 `/api/v1/admin/auth/me` 下发 `has_totp`，
    `StepUpDialog` 直接显示动态码输入框；弹窗仍提供「用通行密钥确认」作为替代。
  - `useApi` / `useAdminApi` 支持显式 `stepUpToken`，供注册链路连续两次请求复用。
  - `.tools/headless-test/m105-passkey-stepup.js`：8 项全过（普通账号密码确认、
    TOTP 账号缺码被拒、finish 无令牌 403）；m102 / m103 分别 11 / 8 项保持全过。

## [0.39.2] - 2026-11-16

### 改进

- 后台用户管理的「重置二次验证」按钮与弹窗标题统一改为「重置2FA」，
  操作成功提示同步改为「已重置 @xxx 的 2FA」；按钮只出现在开启过 2FA 的用户行。

## [0.39.1] - 2026-11-16

### 修复

- **后台用户列表 500（`number of field descriptions must equal number of destinations`）**：
  0.39.0 给 `ListUsers` 的 SQL 加了 `u.totp_secret <> ''` 却漏了对应的 `Scan` 目标，
  用户管理页整页「操作失败」。补齐 `&item.HasTOTP`，并在回归脚本里加
  「用户列表返回 has_totp」断言，避免再出现「接口加了列、扫描没跟上」。

## [0.39.0] - 2026-11-16

### 新增

- **后台用户管理增加「重置二次验证」**：用户丢失验证器与恢复码时的唯一恢复路径。
  - `POST /api/v1/admin/users/{id}/totp/reset`（`users:sanction` 权限 + step-up）：
    清空 `totp_secret` / `totp_recovery`，并发一条「两步验证已重置」系统通知；
    动作写审计（`user.reset_totp`）。
  - 用户列表下发 `has_totp`，只有开启过两步验证的行才显示该按钮；点击有二次确认弹窗，
    说明会清空密钥与恢复码。
  - `.tools/headless-test/m104-admin-reset-totp.js`：8 项全过（无 step-up 被拒、
    重置后密钥清空、通知入库、用户回到密码直登）。

## [0.38.0] - 2026-11-16

### 新增

- **后台账号也支持通行密钥**：与前台 `user_passkeys` 完全隔离的
  `migrations/000029_admin_passkeys`（`admin_id`、凭证 ID、凭证 JSON、名称）。
  - `internal/modules/admin/passkey.go`：后台可发现凭证注册 / 登录，
    step-up 也能用通行密钥代替密码（启用 TOTP 时不再重复要动态码）；
    `NewPasskeyWebAuthn` 从 auth 包导出，前后台共用 RPID / Origin 规则。
  - `AdminSettings` 的「安全与参数」增加通行密钥区块（添加 / 列表 / 删除，
    删除需要 step-up）；`AdminLogin` 与前台一样记 30 天，期内可一键
    通行密钥登录或「切换账号」。
  - `StepUpDialog` 按 scope 查 `/auth/me` 或 `/admin/auth/passkey/has`
    决定是否显示「用通行密钥确认」。
  - `.tools/headless-test/m103-admin-passkey.js`：虚拟验证器 8 项全过
    （后台注册、30 天免密登录、step-up 删除）。

### 修复

- **前台点通行密钥只显示「操作未完成，请稍后再试」**：本地开发页面是
  `http://127.0.0.1:3000`，而 WebAuthn 的 RPID 不支持 IP（服务端映射成
  `localhost`），浏览器验证必定失败且错误被兜底成一句人话。
  现在 `usePasskey` 检测到本地 IP 源会直接跳到同端口的 `localhost`，
  并把 `NotAllowedError / SecurityError / NotSupportedError` 翻成可操作的中文提示。

## [0.37.0] - 2026-11-16

### 新增

- **前台账号通行密钥（Passkey / WebAuthn），30 天内重新登录只需验证密钥**：
  参考 Owlsgo `twofa` / `passkey` 插件，但不是照搬 PHP 实现，而是用
  `github.com/go-webauthn/webauthn` 做标准的注册 / 断言校验。
  - `migrations/000028_user_passkeys`：`credential_id` 唯一、凭证记录 JSONB、
    名称与 `last_used_at`；公钥与签名计数只存在服务端，私钥只在验证器里。
  - 注册要求平台验证器 + 可发现凭证 + 用户验证，登录走 `BeginDiscoverableLogin`
    不需要输入账号；密码登录时额外要求 TOTP，通行密钥登录本身就是第二因子，
    不再重复要求动态码。
  - 登录成功后浏览器记住账号 30 天（`yj_passkey_account`），期内回来显示
    「使用通行密钥登录」，可「切换账号」清掉记忆走密码登录其它账号。
  - 敏感操作的 step-up 可以用通行密钥代替重新输入密码；`StepUpDialog` 按
    `/api/v1/auth/me` 的 `has_passkey` 决定是否显示这个入口。
  - `useApi` 新增 `csrf:false`，供登录 / TOTP 验证 / 通行密钥验证这类
    尚未建立会话的公开写接口使用（原来会先去取 CSRF 而 401，请求发不出去）。
  - 本地开发 RPID 把 IP 映射成 `localhost`（WebAuthn 不允许 IP 作 RPID）。
  - `.tools/headless-test/m102-passkey.js`：虚拟验证器 11 项全过（注册、30 天
    免密登录、无密码表单、通行密钥 step-up 删除、切换账号）。

## [0.36.1] - 2026-11-16

### 修复

- **两步验证二维码溢出白底、压住说明文字**：`QrCode.vue` 的容器在 `border-box`
  下写死 `size × size`，再算 8px 内边距后内容盒只剩 `size-16`，168px 的二维码
  溢出白底并盖住下方提示。容器改为 `(size+16) × (size+16)`，图片正好落在
  内边距里；后台扫码提示补上居中、限宽与行高，不会再和二维码叠在一起。
  - 实测前台弹窗：白底 184×184、二维码 168×168，四周各 8px 留白。

## [0.36.0] - 2026-11-16

### 新增

- **前台账号也能开启两步验证（TOTP + 一次性恢复码，参考 Owlsgo `twofa` 插件）**：
  - `migrations/000027_user_totp`：`users.totp_secret` / `totp_recovery`（恢复码只存
    SHA-256 哈希，明文只在启用 / 重置那一次展示）。
  - `POST /api/v1/me/totp/{setup,enable,disable,recovery}`、`GET /api/v1/me/totp`：
    待启用密钥先放 Redis 5 分钟，验证一次动态码才落库；输错码不清密钥，可原地重试。
    关闭与重置恢复码要求 step-up（重新输入登录密码）。
  - 登录新增 `POST /api/v1/auth/totp/verify`：密码正确但账号开启了两步验证时，
    `/auth/login` 只回一次性挑战不发 Cookie；动态码或恢复码通过后才签发会话。
    挑战用 Redis GETDEL 原子消费，输错不清挑战（可重试）且 attempt 走频控。
  - 设置页「账号」分组新增两步验证状态与开启 / 关闭 / 重置入口；登录页在挑战态
    显示动态码 / 恢复码输入步骤。`totp.OTPAuthURI` 补齐 URL 转义，二维码串更稳。
- **TOTP 启用增加二维码，布局重新排过**：新增 `base/QrCode.vue`（`qrcode` 包本地生成
  PNG data URL，密钥不外发），后台「启用二次验证」与前台「开启两步验证」都改为
  「二维码 + 可手动录入密钥 + 6 位动态码」两栏；后台 TOTP 区块补了留白与分隔线。
  - `.tools/headless-test/m101-user-totp.js`：26 项全过（二维码渲染、错码重试、
    启用 / 状态、登录挑战动态码与恢复码、挑战不可重放、恢复码扣减、step-up 关闭、
    关闭后密码登录）。
  - `internal/platform/totp` 新单测：恢复码哈希 / 一次性、otpauth URL 转义。

## [0.35.2] - 2026-11-16

### 改进

- **后台「系统设置 → 安全与参数」排版不再挤成一团**：`AdminSettings.vue` 的
  TOTP 行、权重行原先没有任何布局样式，内联的 `<label>` 和 Element Plus 控件
  首尾相接。现在 TOTP 说明与按钮两端对齐并可换行；「热门榜聚合权重」独立成块，
  上方加分隔线，播放 / 点赞权重各为 inline-flex 标签、间距 16px，数字框固定
  132px，窄屏按 flex-wrap 换行；说明文字「下一次统计聚合后生效」不再重复
  §7.6 与内部参数版本 `h264-aac-v1`。
  - `.tools/headless-test/m100-admin-settings-layout.js`：6 项全过（间距、
    换行、块间分隔、界面文案无内部编号）。

## [0.35.1] - 2026-11-16

### 修复

- **在线直链视频已审核通过，「我」页作品卡仍显示「处理中」**：`attachMediaStatus`
  原来把所有 video 都拿去查 `artifact_manifests`，查不到就置 `processing`；
  而 `external_direct` 的视频不落本站存储、根本不进转码管线，记录永远是空的，
  于是徽标永远卡在「处理中」。
  现在 `origin` 以 `external_` 开头的作品直接置 `ready`，不参与批量转码查询；
  普通上传视频仍按真实转码状态显示（无记录仍是「处理中」）。
  - `.tools/headless-test/m99-direct-media-status.js`：13 项全过（API 返回
    `media_status=ready`、我页卡片显示「已通过」、普通上传视频仍显示「处理中」）。

## [0.35.0] - 2026-11-15

### 新增

- **在线地址存活检测：失效的外部视频自动退出推荐流并通知作者**：去中心化视频的
  外部地址可能被源站下架 / 改链，观众无法自知。worker 新增周期探测器（默认 30 分钟
  一轮，启动即先跑一轮，单轮最多 100 条最久未检测优先，并发 5）：
  - 探测方式：Range GET 拉 1 字节（部分源站对 HEAD 表现异常），2xx/3xx 可达，
    10s 超时；连续失败 **3 次**才判定失效（单次抖动不下架）。
  - 失效：退出推荐流（feed_eligible=false，审核状态不变）并给作者发一次系统通知
    「在线地址视频失效」（kind=link）。
  - 恢复：地址恢复可访问自动回到推荐流，并通知作者「在线地址已恢复」。
  - `migrations/000026_source_check.{up,down}.sql`（contents 增加 source_fail_count /
    source_checked_at，并随 Content 接口下发）。
  - `internal/modules/content/sourcecheck.go`（探测器）、`cmd/worker/main.go`（接线）、
    `internal/modules/content/{models,repository}.go`（列下发）、
    `apps/web/app/pages/messages.vue`（kind=link 标签「链接」）。
  - 验证：E2E 三轮重启——死链 fail 1→2→3（跨阈值退出推荐流 + 通知入库）、好链
    fail 恒 0 且 checked_at 更新；DB 改回可用地址后重启 → fail 清零 + feed_eligible
    恢复 + 「在线地址已恢复」通知；go 门禁全过。

## [0.34.9] - 2026-11-15

### 修复

- **进入图集（含上下滑动到该条）屏幕闪一下**：媒体地址走的是 S3 预签名 URL，而
  `PresignGet` 每次请求都现签——同一张图每次拿到的地址都不同，浏览器 HTTP 缓存
  永远命中不了，每次导航都全量重新下载，加载期间深色背景 + 裂图 alt 裸露
  （headless 连拍抓到 1.4s+ 的裂图期）。两层修复：
  - 签名地址在有效期内复用：objectstore 增加内存级地址缓存（key=对象+TTL，剩余
    有效期 <1min 才重签，条目上限 8192 顺手清过期），图集 / 视频 / 海报的地址在
    TTL 窗口内保持不变。
  - 预签名 GET 显式下发 `response-cache-control: private, max-age=<TTL>`——原来
    响应无缓存指令，浏览器只能走启发式缓存。
  - `internal/platform/objectstore/store.go`。
  - 验证：两次 feed 调用地址完全一致（原来逐次不同）；签名地址 GET 响应带
    `cache-control: private, max-age=1800`；headless 冷 / 热两次进入图集，图片
    `complete=true naturalWidth=2457`，热访问首帧即完整渲染（对比修复前 1.4s+
    裂图期）。go 门禁全过。

## [0.34.8] - 2026-11-15

### 修复

- **回退去中心化图标的 -2px 光学偏移**：0.34.7 的 `translateY(-2px)` 实拍后整体偏高，
  恢复 0.34.6 的盒中心对齐（`align-self: center`，无位移）。悬浮说明与交互不受影响。
  - `apps/web/app/components/immersive/InfoLayer.vue`。

## [0.34.7] - 2026-11-15

### 修复

- **去中心化图标视觉上仍低于作者名**：0.34.4 的盒中心对齐量的是盒子，而文字字形集中在
  行盒上半部（基线以下留了降部空档），16px 图标按盒中心摆放后光学上仍偏低约 2px。
  图标整体 `translateY(-2px)` 找回字形的光学中心；headless 2x 实拍确认与用户名同一
  视觉水平线。
  - `apps/web/app/components/immersive/InfoLayer.vue`。

## [0.34.6] - 2026-11-15

### 改进

- **去中心化模式更名「在线地址」，来源图标改为纯标识**：
  - 创作中心发布形态第三个 tab、区块标题、输入框标签与提示语统一改为「在线地址」
    （placeholder / 说明 / 检测文案同步），去中心化的定位口播化：视频来自用户提供的
    在线地址，本网不存储、发布后按地址播放。
  - 沉浸页来源图标不再可点（删除「前往原始网站」跳转），改为纯来源标识；
    悬浮说明改为「视频系用户链接展示播放，本网未存储此视频。」
  - `apps/web/app/pages/publish.vue`（文案与日志）、
    `apps/web/app/components/immersive/{InfoLayer,ImmersiveItem}.vue`
    （sourceUrl prop 改为 decentralized 布尔，图标不再需要直链）。
  - 验证：headless 实拍创作中心改名后的界面；沉浸页图标为 span、无 href、悬浮文案
    正确、位置不变（作者名右侧）；typecheck 过。

## [0.34.5] - 2026-11-15

### 修复

- **去中心化图标没有悬浮说明、点击也不跳转**：两层原因叠加——① 信息层 `.info` 整层是
  `pointer-events: none`（点击穿透到画面），弹幕入口等交互子元素都单独放行了
  `pointer-events: auto`，新加的图标漏了，悬浮与点击全部穿透；② 信息层（z=40）被
  播放控制条（z=41，后写）盖住，作者行恰好在控制条盒子里，即使放行命中也落在控制条上。
  修复：图标补 `pointer-events: auto`；`.info` 层级提到 `controls + 1`（信息层除图标外
  仍是穿透，控制条按钮不受影响）。另外「前往原始网站」从新标签页改为**当前标签页跳转**：
  新标签页在内嵌浏览器窗格里会被静默拦截（与下载、弹窗同类限制），真机浏览器不受影响，
  但内嵌窗格用户点了毫无反应——跳转必须真的发生。
  - `apps/web/app/components/immersive/InfoLayer.vue`。
  - 验证：headless 实测 `pointer-events=auto`、elementFromPoint 命中图标本身、点击后
    当前页导航到 source_url 直链；typecheck 过。

## [0.34.4] - 2026-11-15

### 修复

- **去中心化图标与作者名不在同一水平线**：`.decentralized` 原来跟随 `.author` 行的
  baseline 对齐，而 SVG 的基线在底边，图标整体比文字低半截。改为 `align-self: center`
  + 内部 `align-items: center`，与作者名垂直居中（实测两中心差 0px，尺寸仍 16px）。
  - `apps/web/app/components/immersive/InfoLayer.vue`。

## [0.34.3] - 2026-11-15

### 改进

- **去中心化图标再换版：绿色全球网络标志**：按用户提供的 SVG 替换（viewBox 0 0 1024 1024，
  #39FF14 随 SVG 自带），尺寸继续沿用 1em 与作者名同高（16px）；hover 提示、点击前往
  源站行为不变。
  - `apps/web/app/components/immersive/InfoLayer.vue`。
  - 验证：headless 实拍 `用户000381 [绿色图标] · 刚刚`，iconSize=16px=nameSize；
    前端 typecheck 过。

## [0.34.2] - 2026-11-15

### 改进

- **去中心化图标换为橙色立体网络盒标志，尺寸与作者名一致**：按用户提供的 SVG 替换
  （viewBox 0 0 1024 1024，#FF7500 随 SVG 自带），去掉 15px 字号覆写改为继承作者行
  的 16px——`width/height=1em` 与用户名完全同高；hover 提示、点击前往源站行为不变。
  - `apps/web/app/components/immersive/InfoLayer.vue`。
  - 验证：headless 实拍 `用户000381 [图标] · 2分钟前`，iconSize=16px=nameSize；
    前端 typecheck 过。

## [0.34.1] - 2026-11-15

### 新增

- **去中心化作品标识与「视频失效」举报**：
  - 沉浸页信息层作者名右侧新增去中心化图标（external_direct 视频专属）：悬浮提示
    「此条视频使用去中心化存储。」，点击新开标签页前往原始网站（`rel=noopener`）。
    `feed.Item` / 搜索结果下发 `origin` + `source_url`（`omitempty`，普通上传作品不下发）。
  - 举报理由新增「视频失效」（`dead_video`）：去中心化视频的直链可能被源站下架，观众
    可据此举报；仅此类作品的举报弹窗出现该选项。迁移 000025 放开 `reports_reason_check`
    约束（原 CHECK 只有五个理由，新增理由会撞 500），后台举报中心理由标签同步补充。
  - `internal/modules/feed/{models,handler,repository}.go`、`internal/modules/search/repository.go`、
    `internal/modules/admin/repository.go`、`migrations/000025_report_dead_video.{up,down}.sql`。
  - `apps/web/app/components/immersive/{InfoLayer,ImmersiveItem,ReportDialog}.vue`、
    `apps/web/app/pages/index.vue`、`apps/web/app/composables/useFeed.ts`。
  - 验证：图标渲染在用户名右侧（headless 实拍确认位置与悬浮提示）、新标签 `noopener`；
    dead_video 举报入库（case 201，验收后驳回 + 内容已删）；go 门禁 + 前端 typecheck 过。

## [0.34.0] - 2026-11-15

### 新增

- **去中心化发布后端接入，端到端真正可发布、可播放**：接上 0.33.0 / 0.33.1 留下的提交口。
  视频不落存储：`contents` 增加 `source_url` 列（迁移 000024），创建接口接受
  `origin=external_direct` + `source_url` + `duration_ms`（服务端校验 http(s) 直链与
  类型匹配，其余情况一律按 `uploaded` 处理，不给伪造 origin 的口子）；发布沿用审核管线
  （pending → 审核通过后 feed_eligible）。播放：playback 对 external_direct 直接把
  source_url 当唯一可播文件返回（Mode=mp4），信息流 detail / 列表查询补齐 origin、
  source_url 两列并贯穿 `asContent`，否则会被「无可用产物」判定挤出去。
  - `migrations/000024_external_direct.{up,down}.sql`。
  - `internal/modules/content/{models,service,handler,repository}.go`：模型与创建校验。
  - `internal/modules/playback/handler.go`：external_direct 分支。
  - `internal/modules/feed/{repository,handler}.go`：列表与详情查询补列、`asContent`
    贯穿 Origin / SourceURL / DurationMS。
  - `apps/web/app/pages/publish.vue`：去中心化提交放开——「检测通过」即可存草稿（创建时
    带 origin / source_url / duration_ms）与发布；发布完成展示结果卡（查看作品入口）；
    从草稿箱恢复 external_direct 草稿会回到直链模式并自动重测。修一个提交顺序 bug：
    `submitDecentralized` 原先在 `busy=true` 之后才调 `saveDraft`，忙状态守卫直接拒绝
    （与视频路径同一陷阱，提交必须先于 busy）。
  - 验证：端到端——发布（external_direct 入库）→ 管理员审核通过 → 公开 playback 返回
    `status=ready / mode=mp4 / 直链` → 沉浸页 `<video>` 直链播放（readyState 4，headless
    实拍 `00:04/01:00` 正常推进）→ 推荐流收录；go 全门禁 + 前端 typecheck 过。
    验收数据（内容 219 与三份测试草稿）发布验证后已删除。

## [0.33.1] - 2026-11-15

### 新增

- **去中心化改为视频直链 + 访问状态检测（播放就绪）**：输入从「其他平台链接」改为
  **视频直链**（MP4 / WebM 等文件地址），「解析」改为「检测」——前端用隐藏 `<video>`
  拉 metadata 探测访问状态（媒体元素不受 CORS 限制，跨域直链也能测），可播时展示
  来源、时长、分辨率与**内嵌预览播放器**（直链即播，验证「不落存储、按链接播放」），
  不可播（404 / 非视频 / 15s 超时）给出明确失败态。
  - `apps/web/app/pages/publish.vue`：`parseLink` 重写为 `probeLink` 状态机
    （probing / ok / fail），链接变更即作废旧结果，卸载时清理探测元素。
  - `apps/web/server/plugins/security-headers.ts`：`media-src` 追加 `https:`——
    直链可来自任意 https 源，媒体域白名单只覆盖本站自有媒体；否则生产环境收紧
    媒体域后该功能会被 CSP 静默拦截（同 0.32.6 下载 iframe 的坑）。
  - 修探测竞态：成功清理探测元素时清 src 会触发 error 事件，先摘回调再清，
    否则「可播放」会被覆盖成「不可播放」。
  - 发布提交仍停用（后端内容类型未接入，按钮禁用 + 提示语保留）。

## [0.33.0] - 2026-11-15

### 新增

- **发布页新增「去中心化」形态（前台样式先行）**：发布形态在 视频 / 图集 之外新增第三个
  tab——粘贴其他平台视频链接，点「解析」做前台格式校验并识别来源平台；解析接口接入后
  将自动获取标题 / 简介并回填右侧「作品信息」表单。定位：视频不存储在本站，发布后通过
  原始链接播放。当前为前台样式先行：解析走纯前端占位（不调用第三方接口），该模式下
  存草稿 / 自动保存 / 提交全部停用（后端尚无对应类型），发布按钮禁用并提示
  「去中心化发布即将开放」；解析接口与视频播放实现后续单独接入。
  - `apps/web/app/pages/publish.vue`：`PublishMode` 增加 `decentralized`；链接输入 +
    解析按钮 + 结果卡样式；`saveDraft` / `submit` 对该模式守卫；「2 · 处理进度」对该
    模式隐藏；切换模式时旧解析结果作废（输入的链接文字保留）。

## [0.32.10] - 2026-11-15

### 改进

- **发布页「2 · 处理进度」只在真有上传动作时出现**：原来没选文件 / 图集没在传时也常驻
  「待上传 0%」，占位却无信息量。现在视频模式选了文件（或转码产物预览就绪）、图集模式
  有图片在上传或未就绪时才出现；发布完成的结果块（查看图集 / 产物预览）挂在这节里，
  发布后必须保持可见。编辑全部就绪的旧图集草稿不再显示这块。
  - `apps/web/app/pages/publish.vue`（新增 `progressVisible` computed）。

## [0.32.9] - 2026-11-15

### 改进

- **沉浸页顶栏改为与底栏同一套收起逻辑**：顶部「关注 / 推荐 + 搜索」原来常驻，播放视频时
  压在画面上。现在与底栏共用 `chromeCollapsed` 状态——视频播放中（或图集浏览态）顶栏
  上滑退场，暂停（视频）或点画面（图集）才回来；桌面端（≥781px）生效、移动端仍常驻，
  动效与底栏一致（200ms + 位移）。收起语义仍由页面层计算，ChromeBars 只消费
  `collapsed` 这一个 prop。
  - `apps/web/app/components/immersive/ChromeBars.vue`。

## [0.32.8] - 2026-11-15

### 改进

- **手机上图集切换箭头偏大**：静置态只剩一圈轮廓后，40px 的按钮在手机宽度下仍显得
  突兀。移动端（≤780px）缩到 32px、图标 20 → 16px 同比例缩；点击切换行为不变。
  - `apps/web/app/components/immersive/GalleryStrip.vue`。

## [0.32.7] - 2026-11-15

### 改进

- **图集左右切换按钮静置时太抢眼**：两颗箭头常驻且静置就是 55% 深色实心圆盘
  （0.32.2 内缩改版带来的常驻），压在画面上比作者头像还显眼。改为静置透明、
  只留一圈 35% 淡白轮廓（44px 圆 + 箭头带轻投影，深浅画面都认得出），
  hover 才垫出 72% 深色圆底、active 更深；焦点环与点击切换、首尾成环行为不变。
  - `apps/web/app/components/immersive/GalleryStrip.vue`。

## [0.32.6] - 2026-11-15

### 修复

- **点「下载原图」没有任何反应**：0.32.1 起下载原图改成「先取签名地址 → 隐藏 iframe 触发
  下载」，但页面 CSP 一直没有 `frame-src`，缺省回落 `default-src 'self'`，指向媒体域
  （开发 `http://127.0.0.1:9100`，生产为 CDN）的 iframe 被浏览器静默拦截——预检请求正常
  返回、界面无任何报错，只有控制台一条 CSP 违规，用户看起来就是点了没反应。
  - `apps/web/server/plugins/security-headers.ts`：CSP 增加 `frame-src 'self' + 媒体域`，
    与 img-src / media-src 同一来源口径；iframe 里的响应本身带
    `Content-Disposition: attachment`，下载语义不变。
  - `.tools/headless-test/m96-ui-gallery-download.js`：新增 CSP `frame-src` 放行断言，
    防止以后再被静默拦掉；`.tools/headless-test/probe-download-real.js`：真实浏览器
    下载探针（headless Chrome 实点「下载原图」，断言文件真实落盘与文件名）。
  - 验证：probe 在 headless Chrome 里实点后 `哈哈哈-1.jpg`（1,556,989 字节，与原图一致）
    落盘；m96 API 回归 25 项、m96-ui 12 项全过。注意 ZCode 内嵌浏览器窗格不呈现下载
    事件（顶导 302→attachment 也不触发），验收要用真实 Chrome / m96 探针。

## [0.32.5] - 2026-11-15

### 改进

- **删除类操作全部补齐二次确认弹窗**：除退出登录与后台（后台沿用 Element Plus 自带确认）外，
  前台所有删除入口逐个核对，缺确认的四处接入新的统一确认弹窗 `VpConfirmDialog`
  （基于 VpDialog：取消键默认聚焦、危险色确认键、确认后保持 busy 直到收尾，
  失败信息仍由所在页面展示）：
  - 设置页「移除头像」：原来点「移除」直接弹密码框，没先说清要删什么；
  - 发布页图集编辑「删除图片」：原来点 × 直接删；
  - 创作者中心编辑作品「删除图片」：同上（仍保留「图集至少 2 张」下限）；
  - 消息页「删除通知」：原来操作菜单里点「删除通知」立即删。
  已有确认维持原样：删除草稿 / 批量删除草稿（VpDialog 弹窗）、删除作品 / 删除评论
  （创作者中心与评论抽屉的两步按钮确认；评论抽屉为避免抽屉内焦点嵌套特意不用弹窗）。
  各删除的服务端密码 step-up 闸门不变，确认弹窗只加在密码框之前。
  - 新增 `apps/web/app/components/base/VpConfirmDialog.vue`。

## [0.32.4] - 2026-11-15

### 修复

- **「确认身份」弹窗换统一外壳，修掉密码框聚焦时错位的矩形粉框**：前台 / 后台共用的二次确认
  弹窗此前用 Element Plus 的 ElDialog / ElInput / ElButton，白底蓝按钮与全站统一外壳
  （VpDialog + `--vp-tool-*` 令牌）两套观感；且全站 focus 环画在 EP 输入框的内层 `input` 上，
  聚焦时出现一个与圆角输入框错位、悬浮在字段中间的矩形粉框。改为：
  - `apps/web/app/components/base/StepUpDialog.vue`：壳换成 VpDialog，输入框与按钮改原生控件，
    样式对齐登录弹窗（同一套输入框 / 软危险错误块令牌）；TOTP 验证码分支与提交重试逻辑不变。
  - `apps/web/app/composables/useStepUp.ts`：state 增加 `surface`，唤起时记录当前
    `[data-surface]`，弹窗据此继承工具页浅色令牌（与登录弹窗同一机制，沉浸页恒深色）。
  - `apps/web/app/pages/admin/index.vue`：移除后台页内的重复挂载——app.vue 已全局挂一份，
    此前后台页会叠两个一模一样的弹窗。
  - `.tools/headless-test/m90-stepup.js`：T4 选择器从 `.el-dialog` 系列改到 `.vp-dialog` 系列，
    15 项全过。

## [0.32.3] - 2026-11-15

### 改进

- **用户头像统一转 WebP 保存，且只存这一份（不留原图）**：上传头像（`POST /api/v1/me/avatar`）、
  随机头像 6 选 1（`POST /api/v1/me/avatar/random`）、注册默认头像三条写入路径
  全部改为「解码 → 长边 ≤512 等比缩放（不放大）→ WebP 质量 85」，键一律
  `avatars/<uid>/<时间戳>.webp`；回归样本里 1200×900 PNG 从 662 KiB 压到 12 KiB。
  之前「WebP 上传缩放后转存 PNG」的分支删除；魔数通过但内容损坏的文件从
  「原样保存」改为直接拒收（400），保证存储里只有一种格式。
  - `internal/platform/imageproc/webp.go`：抽出 `Decode / Fit / EncodeAvatar`，
    图集展示图与头像共用同一套缩放与编码；新增 `MakeAvatar`。
  - `internal/modules/settings/avatarscale.go`：`scaleAvatar` 重写为 `toWebPAvatar`。
  - `internal/platform/avatar/dicebear.go`：`Key` 改为 `.webp`；默认头像转码
    失败时回落存 PNG（键随之改后缀），不让「没有默认头像」更糟。
  - 已存的旧头像（PNG / JPG）维持原样继续可用，不做存量转码。
- `.tools/headless-test/m98-avatar-webp.js`：15 项全过（默认 / 上传 / 随机头像
  键都是 `.webp`、对象是 `image/webp`、662 KiB→12 KiB、换头像后键版本化更新、
  损坏图片 400）。

## [0.32.2] - 2026-11-15

### 修复

- **图集左右切换按钮贴边、被操作栏压住、末张消失**：`GalleryStrip` 的箭头原来写死
  `left/right: 8px`，桌面实测右箭头（x 1228）与右侧头像 / 点赞列（x 1218 起）重叠，
  而且用 `v-if` 在首尾隐藏。改为：
  - 内缩量按「操作栏右偏移 + 一颗操作按钮 + 20px 呼吸位」计算
    （`--gallery-arrow-inset`），左右对称，桌面与移动端同一口径（82px）；
  - 两颗按钮常驻（张数 > 1 就显示），**首尾成环**：末张往右回到第 1 张、
    第 1 张往左跳到末张；环跳用瞬时定位，避免跨整条平滑滚动扫过所有图片；
  - 右箭头的图标单独翻转（`rotate` 加在按钮上会和 `translateY(-50%)` 叠成半颗
    按钮的高度差，实测两颗箭头一高一低 44px）；
  - 移动端（≤780px）按钮缩到 40px，内缩不变，仍让开右侧那一列。

## [0.32.1] - 2026-11-15

### 改进

- **「下载原图」改成先取签名地址再触发下载**：浏览器的 `fetch(redirect:'manual')`
  拿不到 302 的 `Location`（被当成 opaqueredirect 隐藏），先前把 302 直接交给
  浏览器时，接口一旦 404 就会把整条沉浸流换成一段 JSON。现在前端先请求
  `…/download?format=json` 拿 `{url, filename}`，成功才用隐藏 iframe 触发下载，
  失败走已有的 toast（例：「内容不存在或已下架」），页面不动。
  下载接口本身仍保留 302 形态，直接开链接照样能下。

## [0.32.0] - 2026-11-15

### 新增

- **前台图集「下载原图」**：图集条目的右侧三个点菜单在「举报」上方多一项
  「下载原图」，只有图集出现，视频没有。下载的是**当前正在看的那一张**原图，
  走 `GET /api/v1/contents/{id}/images/{index}/download`：服务端确认作品
  已发布 + 已通过 + 公开后，302 到 5 分钟有效的签名地址，并带
  `Content-Disposition: attachment`，文件名是 `<标题>-<序号>.<原扩展名>`。
  越界序号 404、负数序号 400，草稿 / 非公开内容一律 404，不泄露内容是否存在。
- `cmd/backfill-webp`：给存量图集补生成展示图的回填命令。默认直接执行，
  `-dry-run` 只统计不写；跳过非 s3 记录与无法解码的文件，失败逐条打印 asset id。

### 改进

- **图集上传时同步生成展示用 WebP，原图单独保留**：最长边超过 2560 的按
  Catmull-Rom 等比缩放，质量 82、method 4。列表 / 沉浸流 / 详情页 / 封面 /
  sitemap 默认都拿展示图，只有点「下载原图」才传原图——本地回归样本里
  一张 1.5 MiB 的 3000×2000 PNG 展示图是 128 KiB。转码失败（损坏图或
  标准库没有解码器的编码）回退原图展示，不让上传失败。
- `storage_objects` 新增 `role`（`original` / `display`，迁移 `000023`），
  上传时同一张图写两条记录，`byte_size` 各记自己的；删图时把该资产的所有
  变体一起从桶里清掉。`galleryItems`、`feed.Gallery()`、SEO 图片、
  个人库与作品卡封面、后台待审列表封面统一改成 `LEFT JOIN LATERAL … ORDER BY
  CASE role WHEN 'display' THEN 0 ELSE 1 END`（或子查询里补同样的排序键），
  避免同一张图返回两行、或随机拿到原图。
- 操作栏「更多」菜单补 `download` 图标（ImIcon 线性族），菜单项文案为
  「下载原图」；菜单锚点与焦点回落顺序改为 晚点再看 → 下载原图 → 举报。

## [0.31.6] - 2026-11-15

### 改进

- **移除「我 → 我的举报」入口与列表**：处置结果本来就通过消息 → 系统的
  站内通知反馈（分类 `system`、标签「举报」），个人主页再放一份记录是重复的。
  删除「我」页 header 的入口链接、底部举报分区、`/api/v1/reports/mine` 请求
  与相关类型 / 样式；后端接口保留但前端不再调用。
- 举报成功提示与举报弹窗说明从「处置结果将在『我 → 我的举报』反馈」改为
  「处置结果会发到消息」；消息页「系统」分组空态补上「举报结果」。
- `.tools/headless-test/m95-report-entry.js`：6 项全过（我页无「我的举报」文案
  与 `#reports` 入口；消息系统分组显示「举报处理结果」与处理正文）。

## [0.31.5] - 2026-11-15

### 改进

- **工作台侧栏显示真实昵称与头像**：登录后并行拉取 `/api/v1/me/profile`，
  头像直接用 `avatar_url`（签名或公开地址；加载失败回退首字母），主文字改为
  昵称（缺省回落「用户 + 夜街号」），夜街号收进次要一行、保持单行不溢出；
  「创作中心」入口移到左侧导航，避免和夜街号挤在一起换行；退出登录时一并清空。
- **删除工作台里的开发说明小字**：发布页头「视频自动转码为 HLS / MP4…」、
  「媒体字节由浏览器直传对象存储…」、HLS 播放列表状态、模式 / 签名 / 产物
  数量、折叠的「产物清单」、「事件日志」、「字段与设置同移动端」全部移除；
  图集与作品管理里过长的操作说明各精简为一句「拖拽调整顺序，首图即封面」。
- 保留仍然是用户需要的信息：格式与大小限制（MP4 / MOV / WebM / MKV、2 GiB、
  图集 2–18 张）、定时至少晚于当前 10 分钟、编辑自动保存草稿等。
- `.tools/headless-test/m94-workbench-profile.js`：6 项全过（昵称主显示、
  头像为真实图片、夜街号降为次要、开发说明不再出现、无前端异常）。

## [0.31.4] - 2026-11-15

### 新增

- **N+1 静态检查**：`internal/tools/checkn1` 用 Go AST 扫描 `for` / `range`
  循环体内直接调用 `db` / `tx` / `pool` 的 `Query` / `QueryRow` / `Exec`；
  挂到 `npm run check:n-plus-one`。确实必须逐条执行时，在调用行或上一行写
  `// n+1-allow: 原因` 豁免。
- **`PERFORMANCE.md` 数据库访问规范**：列表 / 批量接口的 SQL 条数必须与数据量
  无关；批量读用 `ANY($1)` / JOIN，批量写用 `unnest` /
  `WITH ORDINALITY` / `ON CONFLICT`；循环只做内存映射与参数拼接。

### 重构

- **去掉多处循环内查库（N+1）**：
  - `content.SetContentTopics`：话题状态一次 `ANY($1)` 查回、内存校验；
    关联一次 `INSERT ... SELECT unnest($2::bigint[])`。
  - 图集排序：一条 `UPDATE ... FROM unnest($2::bigint[]) WITH ORDINALITY`
    按序号重排，SQL 次数与图片张数无关。
  - `gifs.SaveConfig` 与 `spam.savePairs`：11 个配置键一次 `unnest` 批量
    upsert，不再逐键 `INSERT ... ON CONFLICT`。
  - `delivery.Enqueue`：页面版本一次批量 upsert、任务一次批量插入，并包事务；
    同一批重复页面先去重。`delivery.PublishEvent` 改用 `enqueuePages`，
    每条事件固定 3 条 SQL（原先 页数 × 3）。
  - `content.scheduler`：定时发布到期内容的 outbox 事件一次批量写入。
  - `stats` 聚合：一次 `ANY($1) ... FOR UPDATE` 锁回计数、一次批量写当天增量、
    一次批量 upsert 累计值；聚合耗时不再随内容量线性增长。

### 改进

- 验证：在真实 PostgreSQL 的事务里逐条执行上述批量语句（含约束与
  `RETURNING`），全部通过并回滚；`m93-batch-sql.js` 8 项全过（GIF 配置批量
  保存后不漂移、重算榜单成功、概览可读）；`checkn1` 扫描归零；
  `gofmt/vet/test/build`、`typecheck`、`version:check` 全过。

## [0.31.3] - 2026-11-15

### 安全维护

- **隐藏文件与源码路径不再对外**：新增 Nuxt 中间件
  `server/middleware/block-sensitive-paths.ts`——以点开头的路径（`.git` /
  `.env` / `.workbuddy` / `.nuxt` 等）、`compose.yaml`、`go.mod` 与锁文件、
  `migrations`、`deployments`、`scripts`、`bin`、`data`、`tests`、`设计文档`、
  `参考资料` 一律返回 404（`/.well-known/` 放行，避免 ACME 续期失败）。
  同时新增 `apps/web/public/robots.txt`，禁止抓取 `/admin`、`/api/`、`/studio`、
  `/settings`、`/messages`、`/library`、`/me`。
- **健康检查与指标只给本机**：`/health/live`、`/health/ready`、`/metrics`
  统一包 `internalOnly`——只接受 loopback 直连且不带 `X-Forwarded-For` /
  `X-Real-IP` / `Forwarded` 的请求，其余一律 404。容器健康检查
  （`wget 127.0.0.1:18080/health/ready`）不受影响。
- **部署侧收敛**：新增 `deployments/production/nginx.conf.example`（隐藏文件 /
  源码 / 配置 deny、`/health` 与 `/metrics` 仅 `127.0.0.1`、`/admin` 可选 IP
  白名单、拒绝 TRACE）；新增 `.dockerignore`，避免 `.git` / `.env` / `data`
  被打进镜像；`deployments/DEPLOY.md` 补「暴露面收敛」：对外只开 80/443，
  Postgres / Redis / S3 不加 `ports`。

### 修复

- **`/health/ready` 泄露依赖明细**：原本返回
  `{"postgres":"ok","redis":"ok"}`，现在成功时只回 `{"status":"ok"}`，
  失败仍是 503 `not_ready`，不区分哪个依赖挂了。

### 改进

- 验证：本机 `/health/live` 200（含版本）、`/health/ready` 200
  `{"status":"ok"}`；三者带 `X-Forwarded-For` 时均 404。页面 `/.env`、
  `/.git/config`、`/compose.yaml`、`/go.mod`、`/migrations/...`、
  `/.workbuddy/...` 全部 404；`/robots.txt` 200 且禁止后台与接口；首页 200。
  Go 单测新增「健康接口对 loopback 开放、对外部直连与反代转发返回 404」。

## [0.31.2] - 2026-11-15

### 安全维护

- **访客 IP 默认只读服务器看到的原始地址**：统一到
  `internal/platform/httpx.ClientIP`。默认完全不采信 `X-Forwarded-For` /
  `X-Real-IP`，只读 TCP 对端（`RemoteAddr`），客户端无法通过伪造请求头改变
  限流桶与审计记录。只有直连对端落在 `YJ_TRUSTED_PROXIES` 网段内（即请求确实
  来自自己的反向代理）时，才解析 `X-Forwarded-For` 并取**最右一跳非受信地址**
  —— 代理把真实客户端追加在右侧，左侧可能是客户端伪造的内容，所以绝不取最左。
  `X-Real-IP` 永不读取。
- **修复环境变量名不一致**：代码原本读 `TRUSTED_PROXIES`，而 `.env.example`
  与部署文档写的是 `YJ_TRUSTED_PROXIES`，按文档配置不生效。现以
  `YJ_TRUSTED_PROXIES` 为准并兼容旧名；默认值从 `127.0.0.1/32` 改为**空**，
  不显式配置就绝不读代理头。生产反代需要填代理网段，并在反代用
  `$proxy_add_x_forwarded_for` 追加真实地址。
- **修复 IPv6 取 IP 错误**：前台原本用 `strings.Split(RemoteAddr, ":")[0]`，
  `[2001:db8::1]:443` 会被截成空串，导致 IPv6 访客共用同一个限流桶。三处
  （前台登录 / 后台登录与审计 / 匿名播放去重）统一改用 `httpx.ClientIP`，
  正确处理端口、IPv6 与 zone，并把 IPv4-mapped IPv6 归一成 IPv4。
- 验证：`httpx` 单测 5 组（默认忽略代理头、IPv6 与 zone、受信代理取最右一跳、
  非受信对端忽略头、空 RemoteAddr）；`config` 单测覆盖默认空与
  `YJ_TRUSTED_PROXIES` 解析；端到端带
  `X-Forwarded-For: 8.8.8.8, 203.0.113.9` 登录失败，限流键仍落在 `127.0.0.1`，
  伪造成 8.8.8.8 / 203.0.113.9 均未生效。

## [0.31.1] - 2026-11-15

### 安全维护

- **登录 Cookie 收紧到 `SameSite=Strict`**：前台与后台的登录 / 退出共 4 处
  Cookie 从 `Lax` 改为 `Strict`。确认其余属性不变：`HttpOnly`（JS 读不到）、
  `Path=/`、无 `Domain`（host-only）；生产用 `__Host-` 前缀并强制 `Secure`
  （启动校验会拒绝不带 Secure 的生产配置）。会话令牌只存服务端 Redis，
  浏览器侧无法读取。
- **认证响应不再被缓存**：`httpserver.JSON` 统一加 `Cache-Control: no-store`，
  带 CSRF 令牌的登录 / 会话响应不会被浏览器或中间代理留下。
- **页面安全响应头补齐**：新增 `Cross-Origin-Resource-Policy: same-origin`
  （第三方页面不能跨站读取本站内容）；生产环境再加 `X-Frame-Options: DENY`
  与 `Cross-Origin-Opener-Policy: same-origin`，作为 CSP `frame-ancestors`
  的旧浏览器兜底。
- **退出登录两步确认**：前台创作者工作台的「退出」点一次变成「确认退出」
  （3 秒后自动还原），后台退出保留确认弹窗。退出不要求密码，避免忘记密码时
  退不出去。
- `.tools/headless-test/m91-cookie-security.js`：18 项全过（前台 / 后台 Cookie
  的 HttpOnly / SameSite=Strict / Path=/ / 无 Domain、认证响应 no-store、
  页面安全头、前台两步确认与 3 秒还原、后台确认弹窗）。

### 改进

- `SameSite=Strict` 的取舍：从外部链接首次打开时，文档请求不带 Cookie，SSR
  可能先显示未登录，客户端 XHR 会立刻恢复；后台是 SPA，不受影响。若不能接受
  这个首屏闪烁，可改回 `Lax`（跨站写请求同样不会带 Cookie）。

## [0.31.0] - 2026-11-15

### 新增

- **敏感操作二次确认（step-up）**：删除作品 / 评论 / 图集图片 / 头像、后台内容
  处置（通过 / 驳回 / 下架 / 限流 / 批量通过）、申诉决定、举报处置（含封禁 /
  禁言 / 移除评论）、用户封禁 / 解封 / 认证、话题下线 / 恢复 / 合并 / 推荐置顶、
  分类隐藏 / 上线、后台账号改角色 / 停用 / 重置密码、重算榜单，都要求重新输入
  登录密码（后台启用 TOTP 的账号再加动态验证码），通过后发 5 分钟确认令牌。
  令牌与会话分开存 Redis（`yejie:stepup:<scope>:<id>:<token>`，按用户隔离），
  会话被劫持但不知道密码也删不掉数据；同一次验证内连续处置不用反复输入。
- 新增 `POST /api/v1/auth/step-up` 与 `POST /api/v1/admin/auth/step-up`；
  无令牌返回 403 `step_up_required`，密码错误 401，TOTP 未填 400 `totp_required`。
- 后台「热门作品 TOP」补「重算」按钮（`stats:aggregate` 权限），重算前同样
  要二次确认。

### 改进

- 前台 `useApi` 与后台 `useAdminApi` 统一处理 403 `step_up_required`：自动弹
  「确认身份」、拿令牌后**就地重试一次**原请求；用户取消则按原错误返回，各调用点
  不需要逐个改。
- 退出登录不要求密码（否则忘记密码就退不出去），改成明确的确认弹窗，CSRF 保护
  保持不变。
- `.tools/headless-test/m90-stepup.js`：15 项全过（后台 / 前台无令牌被挡、
  错误密码 401、令牌 300 秒、同令牌复用、点「重算」自动弹窗并重试成功）。

### 安全维护

- 后台审计新增 `auth.stepup`，只记录「是否启用了 TOTP」，不记录密码或验证码。

## [0.30.4] - 2026-11-15

### 改进

- **评论 / 回复输入框改为多行自动加高**：原来是一行 `<input>`，长内容只能左右
  滚动、看不全。改成 `<textarea rows="1">`，按 `scrollHeight` 随内容长高
  （40–120px，约 1–5 行），超过后框内滚动；发送成功 / 失败恢复 / 选 GIF /
  插表情后都会重算高度。
- 圆角从 `999px` 改为 `20px`：单行 40px 高时仍是胶囊，多行加高后不会变成
  大圆弧；外壳改为 `align-items: flex-end`，@ / 表情图标在长高后贴底对齐。
- 回车行为：Enter 发送、Shift+Enter 换行，中文输入法选词时的 Enter 不拦；
  空输入按回车仍然直接返回、不写库。
- `.tools/headless-test/m71-composer-inline.js` 16 项、`m89-comment-limit.js`
  12 项全过（布局 / 焦点环 / 回车空输入 / 表情面板锚点 / 120 字自动加高到
  60px / Shift+Enter 换行 / 140 与 141 的接口边界）。

## [0.30.3] - 2026-11-15

### 改进

- **评论 / 回复上限从 500 字收紧到 140 个可见字符**：标点与单个表情各算 1，
  GIF 整体算 1（用户看到的是一张图），不让 `[[gif:…]]` 长标记吃掉额度。
  后端 `interactions.commentLength` 统一这个口径，超限返回 400。
- 前端输入框去掉原生 `maxlength`（它按 UTF-16 计，一个表情会被算成 2 个字符），
  改为 `clampDraft` 按码位截断：141 个 ASCII 或 141 个表情都会被截到 140；
  选择 GIF 时自动把文字裁到 139，表情按钮插入也按同一预算判断。
- `.tools/headless-test/m89-comment-limit.js`：8 项全过（ASCII 141→140、
  141 个表情→140 且 UTF-16 长度 280、后端 141 拒绝 / 140 通过）；
  Go 单测覆盖中文全角标点、表情、文字 + GIF 的计数。

## [0.30.2] - 2026-11-15

### 改进

- **后台「词库位置」显示文案改为 `Sensitive-lexicon`**：不再露出
  `Vocabulary/微信输入法` 这种内部目录结构，链接本身仍指向仓库目录、
  仍在新标签页打开；`lexicon_source_label` 由服务端下发，前端不硬编码。

## [0.30.1] - 2026-11-15

### 改进

- **后台词库改为「词库位置」并支持更新对比**：`AdminFeatureFlags.vue` 不再显示
  词库文件名，改成 `Vocabulary/微信输入法` 可点击链接（新标签页打开仓库目录）；
  新增「更新」按钮，与「下载词库」共用
  `POST /api/v1/admin/settings/spam/lexicon`。
- `internal/modules/spam`：`SyncLexicon` 先读 GitHub contents 的 blob sha，与本地
  `spam.lexicon_remote_sha` 比对，相同直接返回 `changed=false`（不下载、不写库、
  不重建词表）；不同才下载并重编译。GitHub 接口不可达时退化为下载后比内容
  sha256（`spam.lexicon_digest`），内容一致同样不重复写库。仍然只拉取
  `Vocabulary/微信输入法/微信输入法内置词库26.11.7.txt` 这一个文件。
- 接口返回 `downloaded.changed`，前端据此提示「词库已下载 / 词库已更新 /
  词库已是最新」，不再出现「点了更新但看不出有没有变化」。
- `.tools/headless-test/m88-spam-control.js`：35 项全过（新增词库位置链接与
  `target="_blank"`、文件名不再出现、二次「更新」识别为已最新且不写库）。

## [0.30.0] - 2026-11-15

### 新增

- **后台「功能开关 → 垃圾信息控制」**：总开关、自定义敏感词（一行一个）、
  词库下载按钮与概况、文本测试框。命中敏感词的用户输入一律**拒绝提交**，
  返回 `content_blocked` / 422 和带字段名的中文理由（如「评论包含不适当用语，
  请修改后重试」）；默认关闭，词库未下载或开关关闭时一律放行。
- `internal/platform/textfilter`：中文子串 + 纯 ASCII 按词边界的编译词表。
  大小写不敏感，词尾拼数字（`cnm123`）仍命中，忽略单字符 / `http` / `www` /
  URL 片段这类退化词条；**域名、URL、邮箱整体豁免**——`cnm` 命中，
  `cnmdcs`、`cnm.com`、`https://cnm.com/x`、`cnm@example.com` 都不命中。
- `internal/modules/spam`：配置与词库全文存 `system_settings`（词库全文不进
  接口响应），编译缓存 30 秒按 revision 轮询、后台保存 / 下载后立即重建；
  `Guard` 是所有写接口共用的拒发入口；配置服务异常时保持旧状态并放行。
- 后台接口 `GET/PUT /api/v1/admin/settings/spam`、
  `POST /api/v1/admin/settings/spam/lexicon`（下载）、
  `POST /api/v1/admin/settings/spam/test`（测试），读写权限分开、写操作走 CSRF。

### 改进

- **全站 10 个用户写接口 / 11 类自由文本接入审核**：作品标题与简介
  （创建 / 编辑 / 作品管理）、POI 位置名称与地址（编辑 / 发布）、话题名称、
  评论与回复、弹幕、昵称、个人简介、举报说明、申诉理由。邮箱、密码、凭据、
  slug、URL、对象键、枚举、数字 ID、时间戳一律不参与；评论正文里的
  `[[gif:URL]]` 标记在审核前剔除，图源地址不算用户输入的文字。
- **词库只在后台点「下载词库」时才下载**：固定拉取 `konsheng/Sensitive-lexicon`
  的 `Vocabulary/微信输入法/微信输入法内置词库26.11.7.txt` 这一个文件
  （172663 字节 / 13364 行，编译后 13360 条词），不拉 tarball、不遍历仓库、
  不自动检测更新、不下载其它词库；下载结果原子写入并校验编码与大小。
- 后台测试框可直接验证智能判断，命中时列出词条；下载 / 保存写审计。
- `.tools/headless-test/m88-spam-control.js`：32 项全过（后台卡片、启用与自定义词、
  7 组智能判断、点击下载与词库生效、10 个输入口的 422 理由、邮箱豁免、
  评论抽屉展示理由、回归后恢复默认）；Go 单测覆盖匹配算法、词库 URL 与配置脱敏。

### 修复

- 弹幕发送失败原本写死「弹幕发送失败，请稍后重试」，发布页草稿自动保存
  原本用「草稿保存失败：…」盖住真实原因，评论抽屉还会在具体理由下面再叠
  一句笼统的「发送失败」。三处改为优先展示服务端给的可操作理由，
  笼统兜底只在没有具体理由时出现。

## [0.29.3] - 2026-11-15

### 新增

- **后台表格窄屏卡片视图**：新增 `apps/web/app/assets/css/admin-cards.css` 并加入
  `nuxt.config.ts` 的 `css`；`.admin-table` / `.admin-cards` 在
  `@media (max-width: 1160px)` 切换，卡片外壳统一 `admin-card-*` 类名。
  话题运营、举报中心、用户管理、账号权限、系统设置（分类 / Connector / 导入任务 /
  审计日志）、数据概览、内容审核、作者申诉共 **9 个组件 11 张表格**补上卡片 DOM：
  同一批数据、同一组操作函数，宽屏仍是原表格。卡片含标题 + 状态标签、`<dl>` 键值、
  flex-wrap 按钮组；`AdminReview` 卡片加勾选框接管表格多选，批量通过仍可用；
  `AdminAccounts` 卡片保留角色下拉。

### 修复

- **窄屏话题管理操作按钮互相重叠**：390px 下 `AdminTopics.vue` 的
  `min-width="300" fixed="right"` 操作列被硬压缩，「下线 / 取消推荐 / 置顶 / 合并」
  边框互相裁切、第二行话题名被按钮盖住。根因：表格列宽合计约 868px + 侧栏 220 +
  内边距，窄屏必然横向滚动且右侧固定列压字。改法：≤1160px 隐藏表格、改用卡片，
  按钮换行排列，并补齐其它后台表格页。
- **侧栏会话卡片被全局样式误伤**：`pages/admin/index.vue` 的会话卡片原本就叫
  `.admin-card`（flex 布局 / 8px 内边距 / 无边框），与新增的全局列表卡片类撞名后
  会多画一圈边框，还被回归脚本误统计成一条空数据。改名 `.session-card`，
  全局卡片样式不再作用于它。

### 改进

- 卡片内长文本 `word-break: break-word`；按钮间距统一交给 `gap`，清掉 Element Plus
  相邻按钮的 `margin-left: 12px`（否则换行后第二行会整体右移 12px）。
- `.tools/headless-test/m87-admin-cards.js`：48 项全过（7 个后台模块在 390px 下
  表格全部隐藏、卡片接管、按钮与标题零重叠、无横向溢出；话题 / 举报 / 用户在
  1440px 回到表格且卡片隐藏；窄屏卡片点「合并」能打开弹窗且不提交）。

### 重构

- `AdminUsers.vue` 原有 scoped 的 `.user-card` / `.card-*` 样式与 1160px 断点迁入
  全局 `admin-cards.css`，类名统一为 `admin-card-*`，此处只保留表格 / 弹窗专用
  样式。外部行为不变，全后台共用一套断点与卡片口径。

## [0.29.2] - 2026-11-15

### 修复

- **后台话题运营位「推荐」无法取消**：点「推荐」后按钮仍是「推荐」，再点只会重复
  写同一条 `featured` 记录。根因：`SetTopicPlacement` 只做
  `INSERT … ON CONFLICT DO UPDATE`、没有删除分支，`placement` 也只接受
  `featured/pinned`；前端 `setPlacement` 固定传 `'featured'`；此外 `ListTopics`
  只返回「最新一条」`placement`，同时置顶时会显示成 `pinned`，不能拿它判断
  是否已推荐。改法：
  - `POST /api/v1/admin/topics/placements` 增加可选 `enabled`（缺省 true，兼容
    旧调用），`false` 时删除 `topic_id + placement` 那条记录；审计记录 `enabled`。
  - `ListTopics` 增加独立的 `featured` 布尔，`AdminTopic` 同步该字段。
  - `AdminTopics.vue` 的「推荐」按钮按 `featured` 在「推荐 / 取消推荐」间切换
    并传 `enabled`，成功提示区分「运营位已更新 / 已取消推荐」。

### 改进

- `.tools/headless-test/m86-topic-placement.js`：13 项全过（在临时话题上完成
  推荐 → 取消 → 再次推荐 的完整 toggle，接口 `featured` / `placement` 同步、
  按钮文案同步、无前端异常）；临时话题、孤立运营位与审计跑完清理，基线
  topics 2 / topic_placements 2 不变。

## [0.29.1] - 2026-11-15

### 改进

- **创作者主页 /「我」页返回按钮统一**：两页 hero-top 原来是「‹ 首页」纯文字
  链接（12px、无边框无底色），与项目其它页面（搜索 / 消息 / 个人库 / 设置 /
  草稿箱 / 关系 / 创作中心 / 话题）统一的 34×34 圆形边框返回钮不一致；截图里
  那块深蓝紫是 hero 渐变横幅、并非按钮底色，更容易显得另类。改成同款圆形按钮
  （`←` + `aria-label="回到首页"` + `to="/"`），两页 scoped 样式副本同步，
  删掉多余的 `ImIcon` 与 hover 变色。
  - `.tools/headless-test/m85-back-button.js`：15 项全过（文案 / 读屏标签 / 链接、
    与 `/topic` 对照页的宽高 / 圆角 / 边框 / 颜色 / 字号逐项一致、点击回到首页、
    无前端异常）。

## [0.29.0] - 2026-11-15

### 新增

- **后台评论举报展示与处置**：补上 0.28.0 接入评论举报后遗漏的管理端链路。
  - `internal/modules/admin/repository.go`：`ReportCase` 增加 `object_path`；
    `ListReportCases` 按对象类型取标题——作品取 `contents.title`、评论取正文摘要
    （`[[gif:…]]` 换成「[动图]」，不把内部标记展示到界面）、用户取昵称或邮箱；
    评论举报返回所属作品的 `/video|image/<slug>` 深链接，作品举报同样给链接，
    不再一律显示「（对象已删除）」。
  - `ResolveReportCase`：`upheld + comment + remove_comment` 时把评论软删除
    （`status='removed'`，与前台删除评论同一口径）；`admin/handler.go` 补
    `comment.remove` 审计留痕。评论举报判成立不再只是记录 `linked_action`。
  - `internal/modules/interactions/reports.go`：前台「我的举报」同样补评论标题，
    不再因为只 JOIN `contents` 而显示空标题。
  - `apps/web/app/components/admin/AdminReports.vue`：对象列改中文类型标签
    （作品 / 评论 / 用户）、评论摘要加「评论：」前缀、标题可点击跳转到作品；
    处置弹窗按对象类型给联动选项，评论专属「不联动评论 / 移除这条评论」。
    `useAdminApi.ts` 的 `AdminReportCase` 同步 `object_path`。

### 改进

- `.tools/headless-test/m83-admin-comment-report.js`：12 项全过（列表返回评论摘要
  与作品路径、作品举报单不受影响、处置接口 200、评论真的变 `removed`）。
  `.tools/headless-test/m84-admin-report-ui.js`：9 项全过（中文标签、摘要、跳转
  链接、处置弹窗专属联动且不含内容动作）。临时举报单、通知、审计与评论状态
  跑完按基线还原（cases 5 / reports 3 / user_notifications 14 /
  admin_audit_logs 76 / visible_comments 14 / comment 91 为 visible）。

## [0.28.1] - 2026-11-15

### 改进

- **右侧操作栏图标 hover 动效**：`apps/web/app/components/immersive/ActionRail.vue`
  给点赞 / 评论 / 收藏 / 分享四颗图标各加一组短促 keyframes（心跳缩放、轻弹、
  旋转、轻推，420–520ms 一次性），鼠标悬浮时播放、移开即取消。
  用纯 CSS 而不是示例里的 GSAP CDN：项目没有该依赖，外链脚本会多一个 CSP
  例外与一次外部请求；动画只作用于圆底内 `svg` 的 `transform`，不改布局、
  不改变按钮命中区，也不影响已有 `:active` / `.active` 状态。
  `@media (hover: hover)` 限定有悬停能力的设备，触屏不会把 `:hover` 粘住；
  `prefers-reduced-motion: reduce` 下完全禁用。
  - `.tools/headless-test/m82-rail-hover.js`：23 项全过（四个图标各自的
    animationName 与 transform、按钮几何不跳、移开取消、评论按钮仍能打开
    抽屉、减少动态效果下禁用、无前端异常）。

## [0.28.0] - 2026-11-15

### 新增

- **评论区点赞与更多操作**：主评论与楼中楼回复的「回复」后增加点赞与三点更多图标。
  - 点赞图标复用视频点赞的 `ImIcon heart`（14px，已赞染品牌粉），旁边显示点赞数；
    点击走服务端 toggle，乐观更新、失败回滚、未登录唤起登录弹窗。
  - `migrations/000022_comment_likes`：新增 `comment_likes` 表（comment_id + user_id
    主键去重）与用户维度索引。
  - `internal/modules/interactions/handler.go`：新增
    `POST /api/v1/comments/{commentID}/like`（登录 + CSRF，返回 `liked` / `like_count`）；
    `GET /api/v1/contents/{id}/comments` 与 `/comments/{commentID}/replies` 补
    `like_count` / `liked`（按当前访客即时计算，匿名恒 false），不进公共缓存口径。
  - 更多图标用指定的 24 格三点 SVG，点开「举报」菜单（带旗帜图标），复用
    `ReportDialog`；`ReportDialog` 新增 `objectType`，评论举报提交
    `object_type: 'comment'`（后端 CHECK 本就允许），标题与说明随类型切换。
    meta 行原有的删除文字按钮保持不变。菜单锚在按钮自己的 `.more-wrap` 上，
    不锚整条 meta，否则会被推到评论行最右端、离三点很远。

### 改进

- `.tools/headless-test/m81-comment-like.js`：18 项全过（图标顺序与同尺寸、举报弹窗、
  未登录引导与状态回滚、临时账号登录后点赞 0→1、刷新后仍已赞、再点取消回 0）；
  跑完清理临时账号并核对基线 users 19 / contents 15 / storage_objects 8 /
  comment_likes 0。

## [0.27.3] - 2026-11-15

### 修复

- **首页沉浸流 / 切视频时底栏闪现与控制条下方空白**：方向键或滚轮切条时底栏会短暂露出，
  控制条同时离开贴底位置，下方留一条 61px 空区。根因：`switching`（切换窗口锁）只在
  `watch(current)` 里置位，而 `current` 由 IntersectionObserver 滚到 ratio≥0.9 才更新
  （已是滚动末尾）；滚动中间态 observer 的 `ratio < 0.9` 分支先 `player.pause()`，
  `rawCollapsed` 变 false → 底栏展开。改法：`pages/index.vue` 抽 `beginSwitch()`，
  在 observer 的「开始滚动」分支就锁住，`watch(current)` 只做兜底；方向键 `go()`
  仍只负责 `scrollTo`，激活和滚轮 / 触摸走同一条 observer 路径。
- **详情页视频播放失败 / `00:00 / 00:00`**：`useImmersivePlayer.ts` 的 mp4 分支设完
  `src` 就立刻把 `state.ready` 置 true，元数据没到时控制条先显示 `00:00 / 00:00`
  被当成播放失败；真报错也不会置回失败态，重试按钮还拿着 SSR/SWR 里可能过期的
  签名 URL。改法：`state.ready` 改由 `loadedmetadata` 置位，`error` 时置回 false
  并给「播放失败，点击重试」；`ImmersiveDetail.vue` 增加 `reloadDetail()`（重新取
  公开详情刷新媒体地址后 `player.load`），失败时自动重试一次，重试按钮也走它。

### 重构

- **键盘控制两页统一**：`utils/playerKeys.ts` 只处理左右 ±5 秒定位；首页 ↑/↓ 切视频，
  详情页 ↑/↓ 只阻止页面滚动（只有一条视频，没有下一条可切）。删掉 `volumeKeys`
  开关、`volumeHint` prop 与 `ImmersiveItem.vue` / `ImmersiveDetail.vue` 里全部
  音量提示定时器——键盘调音量取消，音量只由控制条滑块 / 静音键控制；音量浮层的
  hover 宽容期逻辑不变。行为不变：左右键、输入框聚焦不抢键、空格 / m / f 快捷键。

### 改进

- `.tools/headless-test/m77-player-hotkeys.js` T2 改为「详情页上下键不调音量」；
  新增 `m80-switch-chrome.js` 15 项（方向键 / 滚轮切换全程底栏收起且控制条贴底、
  稳定后无空白、详情页无 `00:00 / 00:00`、两页键盘一致、拦截首次 mp4 请求后
  自动重试恢复）；`m78-volume-hint.js` 因测的对象已移除而退役删除。

## [0.27.2] - 2026-11-15

### 修复

- **首页沉浸流 / 方向键**：0.27.0 把 ↑/↓ 从「切换上一条 / 下一条视频」改成了
  「调音量」，沉浸流没法用键盘翻内容。根因：把上下键在两个沉浸入口统一当成音量键，
  没区分首页有多条内容、详情页只有一条。改法：`utils/playerKeys.ts` 的
  `handlePlayerArrowKeys` 增加 `volumeKeys` 开关；`pages/index.vue` 传
  `{ volumeKeys: false }`，并在自己的 switch 里恢复 `go(current ± 1)`（滚轮 /
  触摸切视频不受影响），同时删掉首页的 `volumeHint` 及对应 prop——首页不再有
  键盘调音量，不留死代码。`ImmersiveDetail.vue` 保持上下键 ±5% 音量与 0.27.1
  的音量指示条自动唤出；两页左右键仍 ±5 秒定位、输入框聚焦不抢键。

### 改进

- `.tools/headless-test/m77-player-hotkeys.js` 与 `m78-volume-hint.js`：T4 断言
  反过来——首页 ↓/↑ 让 `.scroller.scrollTop` 0→900→0、不弹音量指示条；详情页
  上下调音量与指示条弹出的断言保留。m77 9 项、m78 15 项全过。

## [0.27.1] - 2026-11-15

### 修复

- **播放控制条 / 音量指示条（键盘调音量）**：按 ↑/↓ 时音量确实变了，但音量指示条
  始终不弹出来，看不到当前音量。根因：方向键在页面层只调用 `player.setVolume()`，
  指示条却由 `ImmersiveItem.vue` 内部的 `openPop` 控制，组件收不到「音量变了」的信号；
  旧的 m77 回归每次调音量前都先 hover 出浮层，也没覆盖到这个场景。改法：
  `utils/playerKeys.ts` 的 `handlePlayerArrowKeys` 回报 `'seek' | 'volume' | null`；
  `pages/index.vue` 与 `ImmersiveDetail.vue` 在音量键时递增 `volumeHint` 并传给控制条；
  `ImmersiveItem.vue` watch 该信号，只有 `active` 卡片唤出指示条（首页同时渲染 3 条，
  不会一起弹），连按重置计时、静手 1.5s 自动收起；鼠标进入音量按钮 / 指示条即接管，
  交回原有 300ms hover 宽容期，切内容 / Esc / 点静音 / 卸载都清理定时器。
  音量锚点加 `.pb-anchor-volume` 供 `:hover` 判定；左右键仍只定位、输入框聚焦不弹。

### 改进

- `.tools/headless-test/m78-volume-hint.js`：新增 13 项回归，刻意不 hover 音量按钮，
  验证直接按 ↓ 指示条自动弹出并显示 95、连按重置计时、超时收起、hover 接管不误关、
  首页只弹 1 个、左右键与输入框聚焦不误弹（`.tools` 不入库）。

## [0.27.0] - 2026-11-15

### 新增

- **播放器方向键快捷键**：`apps/web/app/utils/playerKeys.ts` 新增共享处理，
  左右 ±5 秒定位、上下 ±5% 音量；`apps/web/app/pages/index.vue` 与
  `apps/web/app/components/immersive/ImmersiveDetail.vue` 的全局 keydown 复用
  同一份实现，两个沉浸入口行为一致。
  - 只在拿到视频时长时生效；输入框 / 文本域 / 可编辑区聚焦时不抢键；
    `setVolume` 会自动解除静音，音量按百分比取整避免浮点尾数。
  - 首页沉浸流的上下键原本用于切换视频，现让位给音量；切视频仍可用滚轮 /
    触摸滑动。`ImmersiveItem.vue` 进度条上原有的局部 `@keydown.left/right`
    删除，改由页面级统一处理，避免聚焦时局部与全局各 seek 一次变成 ±10 秒。
  - `.tools/headless-test/m77-player-hotkeys.js`：9 项全过（详情页左右 ±5 秒、
    上下 ±5% 音量、输入框聚焦不误触、首页上下改为音量且控制条不切走、无异常）。

## [0.26.0] - 2026-11-15

### 新增

- **弹幕持久化（表 + 接口 + 前端接入）**：此前弹幕只存在组件内存里，
  `danmakuActive` 只保留 8 秒内条目，滚一次就移除、刷新清空。
  - `migrations/000021_danmaku.*`：新增 `danmaku` 表（content_id / user_id / body /
    time_ms / created_at）与 `(content_id, time_ms, id)` 索引；`time_ms` 记录发送时
    的视频播放位置。
  - `internal/modules/danmaku/handler.go`：`GET /api/v1/contents/{id}/danmaku`
    公开按时间点返回（上限 500 条）；`POST` 走登录 + CSRF，正文限 30 字、
    时间点上限 24h，只允许给已发布可播放的视频写。路由经
    `internal/app/router.go` 的 `Dependencies.Danmaku` 注入。
  - `ImmersiveItem.vue`：激活时拉取，发送入库后本地立即显示；把 8 秒内存窗口改成
    按 `player.currentTime` 跨过的时间区间逐条触发，视频 loop 回绕清空触发标记后
    重新播放，过期弹幕在下一帧清理，切换内容时重置列表与游标。401 用登录弹窗提示，
    其它失败保留草稿并给一句可操作提示。
  - 发弹幕需要登录（与点赞 / 评论同一口径）；未登录点发送提示「登录后即可发弹幕」。
  - `.tools/headless-test/m76-danmaku-persist.js`：插一条临时弹幕验证 GET 200、
    首次加载与刷新后都出现、两次接口请求、POST 未登录 401；跑完删除并核对
    `danmaku` 表回到 0 条。

### 修复

- **功能条表情面板离表情按钮太远**：`EmojiPanel` 的 `right: 0` 是为评论的窄锚点
  准备的，挂到几百 px 宽的 `.pb-input` 上会贴到输入区最右端。
  `ImmersiveItem.vue` 加 `.pb-input :deep(.emoji-panel) { left: 0; right: auto }`
  让面板左对齐输入区、正好浮在表情按钮上方。
  - `m75-danmaku-emoji.js` 加两条断言：面板左边缘与表情按钮差 ≤20px、
    面板不再贴输入区右端，共 20 项全过。

## [0.25.0] - 2026-11-15

### 新增

- **功能条弹幕输入接入表情面板**：`apps/web/app/components/immersive/EmojiPanel.vue`
  新增 `emojiOnly` 模式（`true` 时隐藏底部「表情 / GIF」切换、不渲染 `GifPanel`），
  因为弹幕是纯文本、放不了 GIF；`ImmersiveItem.vue` 的 `.pb-input` 表情图标从
  装饰改为可点按钮，移动端 `.dm-sheet` 的「插入表情」也不再写死 😊，
  两处都打开 `emojiOnly` 面板。
  - 选中表情插到光标处（与评论 `insertEmoji` 同口径），`maxlength=30` 自己挡一道；
    面板可连选，发送 / 点面板外 / Esc / 切换内容时收起。
  - 评论面板默认行为不变（仍是两个页签 + GIF 搜索）。
  - `.pb-input` 从 `<label>` 改成 `<div>` 并加 `position: relative` 作面板锚点，
    避免 `<label>` 把面板内的点击也当成聚焦输入框；表情按钮只做图标提亮、不加悬浮灰底。
  - 移动端面板用 `.dm-sheet :deep(.emoji-panel)` 强制横向铺满输入条。
  - `.tools/headless-test/m75-danmaku-emoji.js`：校验弹幕面板无 GIF 页签、光标处插入、
    toggle / 点外 / Esc 收起、评论面板仍有两个页签、移动端铺满与插入、截图。

## [0.24.1] - 2026-11-15

### 改进

- **创作者主页复用「我」页布局**：`apps/web/app/pages/creator/[handle].vue` 原来是
  独立的极简 hero + 自适应作品列表，与「我」页视觉不一致。现改成同一套渐变横幅
  hero（104px 头像 / 昵称 + 认证标 / 作品·获赞·关注·粉丝四项计数 / 夜街号 / 简介）、
  分区标题条、右侧搜索框与 6 列作品卡片网格（封面 fallback / 获赞角标 / 单行标题），
  桌面 1280 宽 5 列、窄屏 3 / 2 列的断点与「我」页一致。
  - 访客视角去掉编辑资料、草稿箱、个人库、消息、设置、发布作品、批量管理、
    我的举报等私密入口；右上换成「关注 / 已关注」，本人访问时隐藏。
  - 分区条只有「作品」一个分区且用非按钮标签渲染，不做点了没反应的死按钮；
    搜索框做本地标题过滤、不新增接口；空态区分「搜不到」与「还没有作品」。
  - 保留独立路由 `/creator/<夜街号>`（`/creator/34` 仍补零成 000034）、SSR 取数、
    关注状态、`CreatorBadge` 与 `data-surface="immersive"`。
  - 样式是 scoped 副本，不把 `.hero` / `.card` / `.grid` 这类通用类名提到全局污染
    其它页面；`.avatar` 外径沿用「我」页口径（104 内容 + 2px 边框×2 = 108）。
  - `.tools/headless-test/m74-creator-layout.js`：22 项全过（hero 渐变 / 四项计数 /
    分区条非按钮 / 搜索过滤 / 5 列与 2 列断点 / 无私密入口 / 关注按钮 / 补零 / 截图）。

## [0.24.0] - 2026-11-15

### 新增

- **视频作者头像可点击进入个人主页**：`apps/web/app/components/immersive/ActionRail.vue`
  右侧操作栏的圆形头像原来只是展示，现包成指向 `/creator/${item.author.handle}` 的
  `NuxtLink`；首页沉浸流与视频详情页共用同一组件，两处一起生效。
  - `aria-label` 用作者昵称（缺省回落「用户 + 夜街号」，与信息层同一口径），
    hover 时头像描边转品牌粉，
    键盘聚焦沿用全局圆形焦点环；界面不增加任何提示文字。
  - 关注按钮仍是头像外的独立绝对定位按钮，点它只切换关注、不触发跳转；
    画面点击播放 / 暂停也不受影响（头像不在 `.media-slot` 内）。
  - `.tools/headless-test/m73-avatar-link.js`：校验链接 href、跳转后的创作者页、
    关注按钮不误导航、桌面 / 移动端截图。

## [0.23.7] - 2026-11-14

### 改进

- **默认头像改用 DiceBear Critters**：`internal/platform/avatar/dicebear.go` 的 `Endpoint`
  从 `10.x/micah/png` 换成 `10.x/critters/png`。新用户默认头像、设置页「随机头像
  6 选 1」、后台给用户设置头像共用同一份实现，三处一起切换。
  - 源文件从 `micah.go` 重命名为 `dicebear.go`（内容是通用的 seed 生成与 PNG
    下载校验，不该绑死风格）；同步 `cmd/api/main.go`、
    `internal/modules/auth/default_avatar.go`、`internal/modules/admin/user_avatar.go`
    的注释与 `README.md`「默认头像」章节。
  - Critters 由 DiceBear 以 **CC0 1.0**（公有领域）发布，不要求署名；原 Micah 的
    CC BY 4.0 / Micah Lanier 署名因此失效，删掉 `apps/web/app/pages/settings.vue`
    头像区那段小字，界面不再展示开发与许可说明，README 改记风格来源。
  - `GET /api/v1/avatar/preview?seed=…` 实测 200 / `image/png`，与直连
    `10.x/critters/png?seed=…&size=256` 字节完全一致（md5 相同），确认 API 重启后
    走的是新风格；同源代理与 CSP 白名单不变。
- **评论框图标去掉悬浮灰色底框**：`apps/web/app/components/immersive/CommentSheet.vue`
  的 `.pick:hover:not(:disabled)` 删掉 `background: rgba(255,255,255,0.1)`，
  只保留 `color` 提亮；悬停不再出现那块长方形圆角灰底。
  - `m71-composer-inline.js` 加断言：悬停时背景为 `rgba(0, 0, 0, 0)`、图标仍提亮，
    连同原有用例共 17 项全过。

## [0.23.6] - 2026-11-14

### 改进

- **评论输入区 · 取消独立发送按钮，输入框占满一行**：`apps/web/app/components/immersive/CommentSheet.vue`
  原来是「输入框 + @/表情按钮 + 44px 粉色圆形发送按钮」三段并排，输入框被挤窄。
  现在删掉发送按钮，把 `input` 与 `@` / 表情两个图标一起包进 `.input-wrap` 一整条圆角长条，
  图标内嵌右端；发送改由回车 / 软键盘「发送」键触发（`<form @submit.prevent="submit">`
  保留，区内只剩一个 text input，隐式提交照常生效，`submit()` 对空输入仍直接返回）。
  - 边框 / 圆角 / 底色 / 焦点态从 `input` 挪到 `.input-wrap`（`:focus-within`），
    失败态改 `.composer.failed .input-wrap`；`input` 自身透明无边框，文字区不与图标重叠。
  - 补 `input:focus-visible { box-shadow: none }`：`tokens.css` 的全局品牌粉焦点环
    原本会画在直角 input 上，变成一个与外层胶囊不搭的矩形（像表单报错）；
    焦点统一由 `.input-wrap` 的边框表达，与弹幕 / 搜索输入区同一口径。
  - `.pickers` 仍保持 `position: relative`（窄屏 `static`），表情面板桌面右对齐 /
    移动端铺满一行的定位不变；`.pick` 高度 42→40px 适配外壳内高。
  - 删掉 `button[type="submit"]` 与 `.send-icon` 的全部样式。
  - `.tools/headless-test/m66-send-icon.js` 退役（测的对象已移除），新增
    `m71-composer-inline.js` 校验无发送按钮、输入区占满一行、图标内嵌、
    回车提交通路（空输入不写库）、表情面板桌面 / 移动端定位。

## [0.23.5] - 2026-11-14

### 修复

- **播放控制条 · 音量滑块一移鼠标就消失**：`apps/web/app/components/immersive/ImmersiveItem.vue`
  的音量浮层用 `.pb-pop` 的 `bottom: calc(100% + 8px)` 浮在按钮上方，鼠标从按钮走向滑块
  会先落进这 8px「既不属于按钮也不属于浮层」的空隙，`@mouseleave="hoverVolume(false)"`
  当场把 `openPop` 清空，滑块始终点不到。
  - `hoverVolume(false)` 改成留 300ms 宽容期再关；期间鼠标重新进入按钮或浮层
    （`cancelVolumeClose`）就撤销关闭，浮层自身也接管 `mouseenter` / `mouseleave`。
  - `.pb-pop-volume::after` 加一条 30×10px 透明桥接条补上空隙，让鼠标路径始终落在
    `.pb-anchor` 的后代里；宽度只盖按钮正上方，不挡左侧其它按钮。
  - 按钮 `@focus` 改走 `hoverVolume(true)`；`onVolumeClick`、切换内容、组件卸载时
    都清掉待关闭定时器，避免延迟回调误关后来新开的浮层。
  - `.tools/headless-test/m70-volume-hover.js`：分步模拟鼠标跨过间隙到滑块、命中
    range 控件、点击滑块、移开后的宽容期与最终关闭、宽容期内移回可撤销关闭。

## [0.23.4] - 2026-11-14

### 改进

- **播放控制条 · 弹幕三颗图标统一换成设计稿字形**：`apps/web/app/components/immersive/ImmersiveItem.vue`
  的弹幕开关两态与「弹幕设置」按钮改用同一套 1024 格 SVG——开「气泡 + 圆形对勾」、
  关「气泡 + 圆形斜杠」、设置「气泡 + 六边形螺母」；`fill` 统一 `currentColor`，
  开态仍由 `.pb-word.on` 染品牌粉，关态与设置保持次级文字色。
  - 三颗图标共用 `.pb-danmaku`，尺寸统一 18×18 居中，不再各写一条 CSS；
    删掉旧 24 格自制字形与 `fill-opacity` / `fill-rule` / `clip-rule` 属性。
  - `aria-pressed` / `aria-label` / `title` 与两态切换逻辑保持不变。
  - `.tools/headless-test/m69-danmaku-icons.js` 新增三图标一致性回归；
    `m67` / `m68` 断言同步到 1024 格口径。

## [0.23.3] - 2026-11-14

### 改进

- **播放控制条 · 弹幕开关**：文字「弹」+ 粉色小圆点换成双态图标——
  开：气泡 + 勾（`.pb-word.on` 把 `currentColor` 染成品牌粉 `#ff2e7e`）；
  关：气泡 + 禁止符（次级文字色）。点一下文字与状态一起变，不再靠一个 4px 小圆点表达开/关。
  - `aria-pressed` 保留，`title` 随状态在「关闭弹幕 / 打开弹幕」之间切换；
    图标 18px、与「弹幕设置」同尺寸对称排布。
  - 顺手删掉只服务旧文字态的 `.pb-dot` 样式。
  - `.tools/headless-test/m68-danmaku-toggle.js`：14 项全过（两态图标不同、粉色/灰色、
    title 与 aria-pressed 同步、18px 居中、旧粉点已移除、来回切换正常）。

## [0.23.2] - 2026-11-14

### 改进

- **播放控制条 · 弹幕设置按钮**：原来是文字「弹」（和左边的弹幕开关长得一模一样），
  换成设计给的 24 格组合字形（漏斗 + 螺母）SVG。
  - `fill="currentColor"` + 保留 `fill-opacity=".9"`：设计稿是纯白，但控制条里其他图标走
    `--vp-im-text-secondary`，直接写白会比邻居亮一档。
  - 图标 18px 落在 30px 方钮里正中（偏差 0，靠 `.pb-word.pb-icon` 的 grid 居中，
    不再吃文字的 `padding: 0 6px`），与左侧播放 / 音量图标同高。
  - `.tools/headless-test/m67-danmaku-settings-icon.js`：10 项全过（无「弹」文字、24 格、
    currentColor、18×18 / 30×30、居中、aria-label 与点击提示仍正常）。

## [0.23.1] - 2026-11-14

### 改进

- **评论发送按钮图标**：从 `ImIcon name="share"`（共用分享箭头）换成独立的纸飞机 SVG
  （24 格单路径、纯白填充），并给按钮补 `display:grid; place-items:center`——
  图标 18px 在 44px 圆钮里四边留白刚好各 13px，之前靠行内基线对齐会偏下 1–2px。
  `.tools/headless-test/m66-send-icon.js` 12 项全过（viewBox / 单路径 / 白填充 / 44×44 与 18×18 /
  四边留白差 ≤1px / 空输入禁用 / 移动端与表情键留 8px 间隙）。

## [0.23.0] - 2026-11-14

### 新增

- **底栏「消息」未读小粉点**：有未读通知时，底栏消息图标右上角显示 7px 的品牌粉圆点
  （`--vp-im-accent`，带一圈与底栏同色的描边，避免糊在图标笔画上）；读完 / 登出后消失。
  - 新接口 `GET /api/v1/notifications/unread`：只回 `{unread, unread_by_category}`，
    不查列表——底栏每个页面都要用，必须便宜（复用 `unreadCounts`）。
  - `composables/useUnread.ts`：`useState` 共享计数，60s 轮询，离开 `/messages` 时立刻刷新；
    401（未登录 / 刚登出）清零，网络抖动保持上一次的值、不弹提示。
  - `BottomNav.vue`：粉点挂在「消息」项上；`aria-hidden`，不参与读屏（未读数在消息页头部已有文案）。
  - `.tools/headless-test/m65-unread-dot.js`：12 项全过（未登录无点、有未读出现的颜色/尺寸/圆角、
    登出清零、重新登录恢复、标记已读后离开消息页消失）。

## [0.22.1] - 2026-11-14

### 改进

- **开发脚本 · `reset-limits`**：登录限流计数存在 Redis（后台 `admin_login_fail:<ip>`，
  连续 10 次失败锁 15 分钟；前台 `yejie:ratelimit:login:<ip>`），手测时故意输错密码
  很容易把本机锁住。新增 `node scripts/dev.mjs reset-limits` 一键清空这两类键，
  不用再记 `redis-cli --scan` 的组合命令；README 与其他子命令一起列出。
  （本次就是因为验证「错密码返回 401」时累计失败 10 次把自己锁了，已手动清掉并复验登录 200。）

## [0.22.0] - 2026-11-14

### 新增

- **沉浸界面 · 发布时间**：视频与图集左下角作者名右侧显示发布时间（`名字 · 4天前`），
  规则按需求实现：1 分钟内「刚刚」→ 按分钟 → 按小时 → 7 天内按天 → 超过 7 天显示
  `M月D日` → 超过 365 天才补年份 `YYYY年M月D日`。
  - 新增 `app/utils/time.ts` 的 `publishedLabel(value, now?)`：未来时间（时钟误差 / 定时发布）
    统一按「刚刚」，非法值返回空串由调用方决定不渲染。
  - `InfoLayer` 加 `publishedAt` 属性，渲染成带 `datetime` 的 `<time>`；时间字号 14px、
    透明度 0.75，比作者名弱一档。
  - `apps/web/tests/time.test.ts`：7 组边界用例（空值 / 刚刚 / 分钟 / 小时 / 天 / 满 7 天出日期 /
    364 天不带年、366 天带年）。
  - `.tools/headless-test/m64-author-time.js`：12 项全过（视频与图集都有时间、同一行、
    `<time datetime>` 正确、移动端不折行不越界）。

## [0.21.2] - 2026-11-14

### 改进

- **播放器 · 静音键改为来回切换**：同一个键既能取消静音，也能重新静音。
  - 桌面功能条：点击音量键 = 切换静音（文案在「取消静音 / 静音」之间切换）；
    音量滑块改为**鼠标悬浮**出现（点击已被静音开关占用，再兼职开弹层会互相打架）。
  - 移动端顶栏那枚图标不再「点完就消失」——之前取消静音后就没有任何办法再关掉声音，
    现在常驻显示，图标随状态在 🔇 / 🔊 之间切换。
  - 事件名 `unmute` 改为 `muteToggle`，`pages/index.vue` 与 `ImmersiveDetail.vue` 同步为
    `player.setMuted(!player.state.muted)`。

### 修复

- **详情页「晚点再看」胶囊在窄屏压住顶栏图标**：390px 下胶囊占 x292–370、搜索图标占 x330–374，
  两者重叠（肉眼看是搜索框里透出一行「晚点再看」）。`max-width:780px` 时收起——
  晚点再看在右侧「⋯」菜单里本来就有入口。
- `.tools/headless-test/m63-unmute-bar.js` 扩到 23 项：新增「再点一次重新静音」「移动端图标常驻
  且可再关」「滑块靠悬浮出现、移开收起」。

## [0.21.1] - 2026-11-14

### 修复

- **播放器 · 取消静音**：画面上那枚「🔇 点击取消静音」浮层胶囊已移除；桌面端的音量键
  在静音状态下改为**点一下直接恢复声音**（原来是「打开音量滑块」，滑块还要再拖一次，等于点了没反应）。
  非静音时仍点开滑块调音量；`aria-label` 随状态在「取消静音 / 音量」之间切换。
  - 手机端整条功能条本就不渲染（`max-width:780px` 时 `.player-bar` 隐藏），浮层一删就没有开声音的入口，
    因此在顶栏「搜索」左边补一颗 44px 的纯图标按钮（静音时出现，点一下恢复声音后自动收起），
    不压作者信息、不压右侧按钮列。
  - `.tools/headless-test/m63-unmute-bar.js`：16 项全过（浮层不存在、音量键在条内、点一下即取消静音、
    非静音才弹滑块、移动端图标位置与点击效果、无 pageerror）。

## [0.21.0] - 2026-11-14

### 新增

- **已认证创作者标签**：创作者（`users.role = 'creator'`）的昵称旁显示靛蓝印章图标，
  出现在三个位置——评论区（顶层评论与楼中楼）、创作者主页标题、「我」页昵称。
  - 组件 `components/base/CreatorBadge.vue`：设计稿给的 24 格实心印章（对勾靠 `evenodd` 镂空），
    尺寸由 `size` 传入，评论 13 / 楼中楼 12 / 我页 16 / 主页标题 18，`aria-label="已认证创作者"`。
  - 接口补字段 `verified_creator`：`GET /contents/{id}/comments`、`.../replies`、
    `POST /comments`（刚发的评论也要带标签，否则要刷新才出现）、
    `GET /creators/{handle}` 的 `profile`、`GET /me/profile`。
  - 判定一律用 `users.role = 'creator'`，不额外加表；取消认证后标签立即消失。
  - 首页信息流里的作者名暂未加（本轮只按要求覆盖评论区与个人主页）。
  - `.tools/headless-test/m62-creator-badge.js`：12 项全过（标签存在、无障碍名、尺寸区间、
    与昵称中心偏差 ≤3px、实心 `#4f46e5` + 单路径 evenodd、未认证用户无标签、我页有标签）。

## [0.20.1] - 2026-11-14

### 修复

- **后台 · 用户管理窄屏错位**：手机上表格 7 列被挤成一团、右侧固定列压在「最近处置 /
  注册时间」上，操作按钮和「正常」标签互相叠字。原因是 `ElTable` 的列最小宽度合计约 868px，
  窗口窄于该值时表格横向滚动，`fixed="right"` 的操作列浮在其它列之上。
  改法：
  - `AdminUsers.vue` 新增卡片列表（账号 + ID、角色/状态标签、作品/最近处置/注册、
    操作按钮），`@media (max-width: 1160px)` 隐藏表格、显示卡片；1161px 起仍用表格。
  - 操作按钮抽成 `AdminUserActions.vue`，表格与卡片共用一套逻辑（含「认证 / 取消认证」二选一），
    顺带压掉「同一条用户操作在两处各写一遍」的漂移风险。
  - 列宽收紧（账号 160→140、角色 100→84、状态 90→80、作品 72→56、最近处置 110→100、
    注册时间 160→112、操作 230→296），按钮内边距 5px 9px、间距 6px，
    1280px 起操作列不再折成两行。
- **后台 · 弹窗宽度**：`400/440/520px` 的写死宽度在 390px 屏幕上顶出右缘，
  统一加 `html.dark .el-dialog { max-width: calc(100vw - 32px) }`。
- `.tools/headless-test/m61-users-mobile.js`：29 项全过（390px 卡片布局、按钮不越界/不被标签压住、
  弹窗不溢出、900/1160/1161/1280 四档断点与「表格不横向滚动」）。

## [0.20.0] - 2026-11-14

### 新增

- **后台 · 用户管理**：创作者可以取消认证。已认证用户的「操作」列不再把按钮藏起来，
  而是把「认证」换成「取消认证」，点击后走同一个处置弹窗（理由必填）。
  - 接口：`POST /api/v1/admin/users/{id}/sanction` 新增动作 `unverify_creator`，
    把 `users.role` 从 `creator` 退回 `user`，并写处置记录 + 站内通知「创作者认证已取消」；
    对非创作者调用返回 400「该用户不是创作者」，对管理员账号拒绝降级。
  - 迁移 `000020_sanction_unverify_creator`：`user_sanctions.action` 的 CHECK 原本只允许
    `warn/mute/ban/unban/verify_creator`，不放开约束写入会被 23514 打回（表现为 500）。
  - 撤回只退角色：已发布作品、粉丝关系、作品计数全部保留，不做连带下架。
  - `.tools/headless-test/m60-unverify-creator.js`：10 项全过（创作者行有「取消认证」
    且无「认证」、普通用户行相反、弹窗标题与确认文案正确、点取消不写库）。

## [0.19.1] - 2026-11-14

### 改进

- **后台 · 功能开关**：删掉页面里的全部说明性小字（页头副标题、卡片说明、
  图源/线路/缓存三段提示），只留字段名与「已启用 / 未启用」状态标；
  选项文案去掉开发者口径（`关闭（评论区隐藏 GIF 页）` → `关闭`、
  `线路二 · 普通集群负载（域名接口）` → `普通集群`、`内容分级（content_filter）` →
  `内容分级`、分级档位 `off/low/medium/high` 改为 `不限/低/中/高`）；页内重复的
  「功能开关」标题删除，状态标移入「GIF 表情包」卡片头。
- **后台 · 页头**：各分区标题下一律不再显示一行说明（`page-head` 副标题与
  导航配置里的 `desc` 字段一并删除），页头只保留分区名与右上角角色标。
- `.tools/headless-test/m55-admin-flags.js`：断言反转并加强——不再要求「有解释文案」，
  改为校验页头无副标题、卡片无说明段、表单无提示小字、文案里不出现
  `localStorage` / `content_filter` / `线路二` / `线路三` 这类开发口径。

## [0.19.0] - 2026-11-14

### 新增

- GIF 图源补上 **KLIPY**（参考插件里的「线路一」）：后台「功能开关 → GIF 表情包 → 图源」
  现在有「关闭 / API 盒子 / KLIPY」三选一。
- 两条线路的走法不同，代码里按图源分流：
  - **API 盒子**：本站代理（`/api/v1/gifs/search`），id/key 只在服务端；结果落库缓存省配额。
  - **KLIPY**：浏览器直连 `api.klipy.com`。它的条款要求请求由终端发起、不得经服务端转发或缓存，
    所以 `app_key` 由新增的 `GET /api/v1/gifs/config` 下发给前端（它本身就是客户端密钥），
    结果缓存只写访客自己的 `localStorage`（默认 1 天，可关）。
- KLIPY 配置项：App Key、内容分级 `content_filter`（off/low/medium/high）、国家/地区（ISO 两位，
  留空则不带）、每页条数（8–50）、浏览器缓存天数（0–90）。
- KLIPY 集成要求的两条都在：搜索框占位固定 `Search KLIPY`（必需），面板底部 `Powered by KLIPY`。
- `gifs.Config` 增加 `klipy_*` 五个键（迁移 `000019_gif_klipy`）；
  `Ready()` 按当前图源各自的密钥判断，后台保存时对应图源没填密钥会被拦下。

### 安全维护

- CSP 显式放行 KLIPY：`connect-src` 加 `https://api.klipy.com`，`img-src` 加 `https://*.klipy.com`。
  没有依赖 `YJ_MEDIA_ORIGINS` 里那个 `https:` 兜底——生产可能把媒体源收敛成自有 CDN。
- `/api/v1/gifs/config` 只下发前端发起请求所需的最小信息：KLIPY 的 key + 参数，
  apihz 只给条数，**id/key 永不出现在这个接口里**。服务端 `/search` 对 KLIPY 直接 400
  （`gif_client_side`），杜绝「绕过条款用服务端代理」这条路径。
- 服务端响应解析改为防御式：先找第一个「像结果集」的数组（`data/results/gifs/stickers/items`），
  再从每条里挖 https 图片地址（`file/media/preview/gif/webp/tinygif/hd/url`），
  下一页判定同时认 `has_next`、`next_page` 和 Tenor 口径的 `next` 游标。

## [0.18.3] - 2026-11-14

### 改进

- 底部页签两个图标改成**一样大**：GIF 徽标渲染 30px → 32px，视觉圆环 18.3px → 19.6px，
  与左侧 26px 圆脸图标的圆环（18/24 → 19.5px）等大。之前为了「比表情小一档」把它压小了，
  并排看确实像少画了一圈。

## [0.18.2] - 2026-11-14

### 修复

- **GIF 搜索永远报「表情包服务暂时不可用」**：上游把 `page`、`count` 返回成**字符串**
  （`{"page":"1","maxpage":3075,"count":"9223"}`），我方按 `int` 解码，整条响应直接失败。
  改法：加 `flexInt` 类型，数字 / 字符串 / 空值都能吃，单个字段异常按 0 处理不再废掉整个响应。
- **热门一进来就「没有更多了」**：热门接口的响应**根本没有** `page/maxpage/count`
  （只有 `{"code":200,"res":[…]}`），旧代码把缺失的 `maxpage` 兜成 1 页，无限加载当场被掐死。
  改法：`max_page = 0` 表示「上游没说还有多少页」，前端改为按「某页返回空 / 返回的全是重复」
  判断到底；热门实测按 `page` 翻页是有效的（p1/p2/p3 各 21 条且互不重复）。
- 上游业务错误（密钥不对、额度用尽）不再被统一成「服务暂时不可用」，改为把上游的中文原文透出
  （截断 120 字），用户能直接看到「通讯秘钥不正确」这种可操作的提示。
- 前端追加分页时按 URL 去重：上游偶尔会把同一批图再给一遍，重复 key 会让列表抖。

## [0.18.1] - 2026-11-14

### 改进

- GIF 结果网格从一行 2 格改成 **一行 4 格**：格子宽度 158px → 78px、圆角 10 → 8px、间距 6 → 4px，
  一屏能扫到的候选翻倍，和表情页 8 列密度的观感更接近。
- 结果列表改为**无限加载**：去掉「加载更多」按钮，滚到距底部 120px 时自动接下一页；
  到底后显示「没有更多了」，续接过程中底部显示「加载中…」。
  另外补了一条「一页填不满容器时自动续一页」——否则格子少到不足以产生滚动条，
  滚动事件永远不触发，用户会停在一页上再也看不到更多。
- 图片仍是 `loading="lazy"`（只在进入视口时下载），配合无限加载不会一次拉几十张。

## [0.18.0] - 2026-11-14

### 新增

- **评论 GIF 表情包**：表情面板底部的「GIF」页签从占位变成真功能——搜索框 + 双列结果网格，
  点选后挂在输入框上方预览（可移除），发送时以图片形式进评论。参考 `owlsgo/plugins/gif-stickers`，
  但落地方式按本项目来：**服务端代理**，密钥不出站。
- 后台新增 **「功能开关」** 分类（导航在「系统设置」之后）：GIF 图源选「关闭 / API 盒子」，
  填线路（普通集群 / VIP）、开发者 ID、开发者 KEY、每次返回（1–20）、结果缓存天数（0–90）。
  密钥只存服务端，浏览器拿不到。
- 新模块 `internal/modules/gifs`：
  - `GET /api/v1/gifs/search?q=&page=`（需登录）：服务端代上游（`apihzbqb.php`，空关键词走热门、
    有关键词走搜索），每人 20 次/分钟限流；结果按「线路 + 关键词 + 页码 + 条数」哈希缓存到
    `gif_search_cache`，过期清理 + 最多保留 500 行。
  - `GET/PUT /api/v1/admin/settings/gif`：走 `settings:read` / `settings:write` + CSRF，
    写操作进审计——审计只记 provider/线路/ID/条数/天数与「key 是否设置过」，不落 key 本身。
- 迁移 `000018_gif`：新建 `gif_search_cache`，并在 `system_settings` 里种 6 个 `gif.*` 键
  （默认 `gif.provider=off`，没配密钥时面板明确提示「尚未配置」而不是空列表）。

### 安全维护

- 评论正文里的 GIF 标记 `[[gif:https://…]]` 服务端校验：只接受集成过的图源主机
  （`apihz.cn` / `klipy.com` 及其子域）、必须 https、无端口无凭据无 query、≤300 字符。
  外站地址与 http 一律 400。**为什么卡这么死**：正文会被渲染成 `<img>`，放开任意 https
  等于给评论一个嵌第三方图片（追踪像素）的口子。
- 上游返回 http 的图片地址时自动升级成 https（页面是 https，http 图会被浏览器拦掉）；
  上游报错不写缓存，避免把一次失败记成一天内的「结论」。

### 修复

- 后台接口的中文错误说明被前端技术词过滤连坐：`admin: invalid input: 选择 API 盒子需同时填写…`
  里的 `invalid` 命中过滤规则，界面只剩「请求失败，请稍后再试」。现在先剥掉 `admin: …:` 英文前缀
  再判可读性，缺密钥、邮箱已存在这类提示能正常显示。

### 改进

- 表情面板布局从三行 grid 改成纵向 flex：GIF 页要顶掉分类条的位置，grid 的行模板会留下空轨。
- 评论管理列表与通知摘要把 GIF 标记转成 `[GIF]`，运营和收通知的人不会看到一串 URL。
- 新增回归脚本 `.tools/headless-test/m54-gif.js`（16 项：页签切换、未配置提示、正文渲染）
  与 `m55-admin-flags.js`（13 项：导航、表单、缺密钥拦截、保存）。

## [0.17.0] - 2026-11-13

### 新增

- 后台账号改为「邮箱 + 密码」登录，取消用户名（与前台账号同一口径）。**不兼容**：
  - 迁移 `000017_admin_email`：`admin_users` 新增 `email TEXT NOT NULL`、删除 `username`
    （用户名与邮箱不是一一对应，无法无损还原，**不可逆**，回滚脚本只能按 `a_<id>` 重新生成用户名）；
    唯一索引建在 `lower(email)` 上，避免 `Admin@x.com` 与 `admin@x.com` 各占一行。
    存量 4 个 seed 账号补占位邮箱 `yj_<role>@admin.local`，否则丢掉用户名后会永久锁死。
  - `POST /api/v1/admin/auth/login` 请求体 `username` → `email`（旧字段会因未知字段直接 400）；
    登录查询走 `auth.NormalizeEmail` + `lower(email)`，大小写不敏感。
  - `POST /api/v1/admin/accounts` 建号改收 `email`，格式校验复用新增的 `auth.ValidEmail`
    （此前 admin 包自带一套 `^[a-z][a-z0-9_]{2,31}$` 规则，与前台不一致，已删除）。
  - `GET /api/v1/admin/accounts` 等接口的 `username` 字段统一改为 `email`；
    审计列表 `admin_audit_logs` 关联出的 `username` 改为 `admin_email`。
- 会话与身份：`sessionRecord` / `Principal` / TOTP 的 `account name` 都改用邮箱，
  后台顶栏、改密对话框显示的也是邮箱。**升级后旧后台会话里的身份字段为空，需要重新登录一次**。
- `cmd/seed`：开发用后台账号改为 `yj_<role>@admin.local`，`ON CONFLICT DO NOTHING`
  不再绑定 `username` 列。

### 修复

- 后台密码强度校验原来只挡住「密码 = 用户名」，换成邮箱后把**邮箱本身**和 `@` 前面的
  **本地部分**都纳入比较，避免 `ops@x.com` / `ops` 直接当密码（服务端与前端同规则）。

### 改进

- 后台 UI 全部换字段：登录页「管理员账号」→「管理员邮箱」（`type="email"`、`autocomplete="username"`）、
  账号管理列表列名「账号」→「邮箱」、建号弹窗「登录邮箱」、重置密码与启用/停用确认文案、
  审计日志列「管理员」→「管理员邮箱」、建号成功提示改为「管理员 <邮箱> 已创建」。

## [0.16.2] - 2026-11-13

### 改进

- 底部 GIF 徽标尺寸回调：0.16.1 把它算成和圆脸等大（都是 19.5px 圆环），按要求改成
  「比表情图标小一点」，一度缩到 28px（圆环 17px）偏小，最终定为 **30px**——
  圆环 18.3px 对圆脸 19.5px，小一档但不显小。`m52` 断言同步为「差 1~3px」，
  以后再动尺寸跑一下就知道有没有破坏这个关系。

## [0.16.1] - 2026-11-13

### 改进

- 表情面板底部的 GIF 徽标换成设计给的图形：原来是 CSS 画的描边圆 + `GIF` 文字，
  现在内联那份 36 格、`evenodd` 填充的复合字形（圆环 + 三个字母一体）。
  `ImIcon` 只吃 24 格单路径线性图标，放不进去，所以在 `EmojiPanel.vue` 里内联并注释了原因。
- 颜色跟随主题：原稿是 `#2F3035 / .7`（给浅色底用的），深色面板上几乎看不见，
  改为 `fill="currentColor"`，由按钮的 `--vp-im-text-secondary` 决定，仍保持「比表情弱一档」。
- 尺寸对齐：GIF 图标渲染 32px（外环半径 11/36 → 视觉圆环 19.5px），与左侧 26px 圆脸图标的
  圆环（18/24 → 19.5px）直径一致；底部格子 30 → 32px。

## [0.16.0] - 2026-11-13

### 新增

- 表情面板底部加类型选择器（参考图：一个圆脸 + 一个 GIF 圆标）：左边「表情」是当前类型，
  用品牌强调色 `--vp-im-accent`（#ff2e7e）画圆脸图标、`aria-pressed="true"`；右边「GIF」是
  描边圆 + 三个字母，尺寸与圆脸一致（30×30、2px 描边、9px 粗体）。
- GIF **仅做样式、先不实现功能**：`disabled` + `title="GIF 即将上线"` +
  `aria-label="GIF（即将上线）"` + 透明度 0.6 + `cursor: not-allowed`，与「@ 提及」占位入口
  同一套处理，不做成点了没反应的按钮。
- 面板结构改为三行栅格（分类条 / 表情栅格 / 底部选择器），`max-height` 264 → 300px，
  栅格加 `min-height: 0` 才不会被底部条压死、仍可滚动。

## [0.15.4] - 2026-11-13

### 修复

- 移动端表情面板左侧溢出屏幕、右侧空一大块：面板是 340px 的卡片挂在 `.pickers`（表情按钮）
  左边，390px 屏上实测 `left=-20`、右边界 322（右侧空 68px），「常见」被切掉一半。
  改法：`CommentSheet.vue` 里 `.composer` 加 `position: relative`，窄屏（≤560px）把
  `.composer .pickers` 降为 `static`，面板的定位基准从「表情按钮」变成「整条输入区」；
  `EmojiPanel.vue` 对应加媒体查询 `left: 0; right: 0; width: auto`，横向铺满整屏
  （像键盘一样贴两条边），360/390/430 三档实测面板左右边界与视口完全重合。
- 顺带把窄屏分类标签的左右内边距 10px → 8px：8 个两字分类在 360px 上正好排得下
  （内容 348px < 358px 可用宽），不用再横向滚动；320px 才需要滚。
- 窄屏表情图 26px → 28px，格子变宽后不至于显得稀。

## [0.15.3] - 2026-11-13

### 改进

- 表情分类条支持「鼠标悬浮 + 滚轮」横向滑动：8 个分类总宽 378px、面板只有 340px，
  第 8 个「符号」原来被硬裁掉一半，且滚动条隐藏、桌面鼠标又没法左右滚，等于点不到。
  `EmojiPanel.vue` 把滚轮的 `deltaY` 映射成 `scrollLeft`（`deltaMode` 为行时按 16px/行折算，
  Firefox 不会一格只挪 3px）；**只在真的滚动时才 `preventDefault`**，滚到头以后滚轮交还外层，
  不会出现「在面板上滚不动」的死区。
- 分类条两头加渐隐提示（左右各 22px，随 `scrollLeft` 切换）：被遮住的一侧有渐变，
  看起来是「还有更多」而不是被裁断；渐隐放在滚动容器外的定位层上，否则会跟着内容一起滚走。
- 点选分类时 `scrollIntoView({ inline: 'nearest' })`，把半遮的标签滚到完整可见。

## [0.15.2] - 2026-11-13

### 改进

- 评论表情从 Twemoji 扁平 SVG 换成 **Google Noto 3D 表情**（`参考资料/Noto-3D-Emoji-Fonts`）。
  面板图形 `apps/web/app/utils/emoji.ts` 改指 `/emoji3d/*.png`，面板格从 24px 调到 26px、
  评论正文表情从 18px 调到 20px（3D 渲染比线性图标需要更大显示尺寸），基线偏移同步 -5px。
- **只导出常用表情，不整套搬**：字体里有 1400+ 个表情（含大量冷门符号与旗帜），
  导出范围完全由 `apps/web/app/data/emoji.json` 决定——仍是原来那份 8 分类清单，
  共 225 个；整套 `public/emoji3d` 合计 1.3MB（225 个 64×64 PNG）。
- **组合表情从清单移除**：这套字体没有 `😮‍💨`、`❤️‍🔥`、`❤️‍🩹` 的 ZWJ 字形（GSUB 里也没有对应连字，
  只有 2 条连字记录），塞进去只会渲染成第一段的图，所以直接从清单删掉，
  它们回落到系统字体。清单 228 → 225。
- 变体选择符 `FE0F` 的处理向下兼容：`❤️` 与 `❤` 仍命中同一张 `2764.png`。

### 重构

- `scripts/sync-emoji.mjs`（复制 Twemoji SVG）替换为 `scripts/sync-emoji3d.mjs`：
  素材是字体不是散图，脚本直接解析 TTF——cmap（格式 4 + 12）拿码点→字形号，
  sbix 拿字形→内嵌 PNG，零依赖导出。`npm run emoji:sync` 指向新脚本，
  支持 `--check`（只校验，CI 用）与 `--ppem=82`（换位图档位，默认取 ≥55px 的最小 strike）。
  同时删掉 `apps/web/public/emoji/`（229 个 SVG）与旧脚本。
- 许可随资源分发：字体是 SIL OFL 1.1，脚本会把 `LICENSE` 复制到 `public/emoji3d/`，
  README「评论表情」章节同步改写（素材来源、只导常用的原因、组合表情为何不支持）。

## [0.15.1] - 2026-11-13

### 修复

- 评论抽屉里作者名显示成一串 6 位数字（如 `000034`），头像是个圆角方块里的「0」。
  根因：`GET /api/v1/contents/{id}/comments` 与 `.../comments/{commentID}/replies` 只查 `users.handle`，
  前端把 handle 同时当昵称和头像首字；夜街号改成 6 位数字后（0.13.0）handle 已经完全不像昵称了。
  改法：两个接口补 `display_name`（取 `COALESCE(NULLIF(btrim(display_name), ''), handle)`）和
  `avatar_url`（`users.avatar_key` 经 `store.MediaURL` 换成可访问地址，对象键只走 `json:"-"` 的私有字段不外泄）。
- `POST /api/v1/contents/{id}/comments` 的返回值同样带上作者昵称与头像：乐观插入的「我」占位条目被服务端结果替换后，
  不会再闪回夜街号；S3 未注入或签名失败时头像留空，评论本身照常返回。
- 「回复 @某人」标识显示夜街号：`listReplies` 的 `reply_to` 改为被回复人的昵称（`COALESCE(rt.display_name, rt.handle)`），
  前端 `startReply()` 改成接收整条评论对象，输入框上方 chip 与占位文案一并改用昵称。
- 创作者中心「评论管理」的作者列只显示 handle，改为昵称：`GET /api/v1/me/comments` 补 `display_name`。
- 评论头像渲染：`CommentSheet.vue` 有头像时用 `<img>` 铺满 34px / 26px 圆形（`object-fit: cover`），
  没有头像时不显示空白方块，回退到默认用户图标，并按 `user_id` 生成固定色相底色，让不同评论者能区分开。

### 改进

- 新增回归脚本 `.tools/headless-test/m48-comments.js`：校验昵称不是 6 位夜街号、真实头像可加载、
  头像仍为圆形、回复标识用昵称；另用请求拦截抹掉 `avatar_url` 验证无头像回退（不改数据库）。当前 9 项全过。

## [0.15.0] - 2026-11-13

### 新增

- 评论表情面板：输入框右侧的表情按钮打开 **Twemoji 14.0.2** 面板，8 个分类
  （常见 / 情绪 / 手势 / 爱心 / 动物 / 食物 / 活动 / 符号）共 228 个表情。
  选中后按**光标位置**插入输入框并恢复光标，不是一律追加到末尾。
- 评论正文渲染表情：`splitEmoji()` 把文字与表情切开，清单内的表情渲染成同源
  `<img src="/emoji/xxx.svg">`（18px、基线对齐），清单外的表情回落系统字体，不丢字符。
  变体选择符 `FE0F` 归一化，`❤` 与 `❤️` 命中同一张图。
- `scripts/sync-emoji.mjs` + `apps/web/app/data/emoji.json`：表情清单是唯一事实来源，
  `npm run emoji:sync` 从 `参考资料/twemoji-14.0.2` 复制对应 SVG 到 `apps/web/public/emoji/`
  并校验缺失（`--check` 可用于 CI）。当前资源 229 个文件 / 829KB。
- 面板交互：点面板外或发送后收起；`aria-expanded` 标记展开态，`aria-selected` 标记当前分类。

### 改进

- **为什么自托管图形**：前端 CSP 是 `img-src 'self' data: blob:`，直接引 CDN 的 SVG 会被拦；
  自托管也不受第三方可用性影响。`public/emoji/LICENSE-GRAPHICS` 随资源分发，
  README 增加「评论表情」章节写明来源、命名规则与扩充方式。
- `.gitignore` 增加 `/参考资料/`：Twemoji 完整包 16MB、3689 个 SVG，只入库清单用到的子集。
- `@` 提及入口维持占位（`disabled` + 「即将上线」），本轮只做表情。

## [0.14.3] - 2026-11-13

### 新增

- 评论输入框右侧新增「@ 提及」与「表情」两个入口，位置与顺序对齐设计稿（输入框在左，
  两个图标在右、贴发送按钮）。`ImIcon` 补 `at` 字形（内圈 + 外弧），与 `face` 同线宽。
- 两个入口当前是**占位**：`disabled` + `title`「即将上线」+ `aria-label` 说明，
  视觉上比输入框弱一档。按需求先不实现功能——不做成「能点但无反应」，
  否则会被当成坏了。
- 在 `CommentSheet` 里留了注释，下一轮实现时直接替换 `disabled` 与 `@click` 即可。

### 改进

- 窄屏适配：390px 下输入框仍有 226px 宽，`@`、笑脸、发送按钮各自 32/32/44px，
  不换行、无横向溢出。

## [0.14.2] - 2026-11-13

### 改进

- 「夜街号」文案统一加中文冒号：「我」页、创作者页、设置页、发布页侧栏都从
  「夜街号 000347」改为「夜街号：000347」；创作者页的 SEO description 与
  og:description 同步。数字号后面直接接文字时，没有冒号会读成一句话。

### 修复

- 本地 `dev.mjs` 在 watch 重建后把 API 停掉却起不来（现象：`/api/v1/*` 全部连接失败、
  创作者页 404、`status` 显示 api 未运行，日志只剩一行「启动 api」没有后续输出）。
  根因有两层：`stop()` 用 `taskkill /F` 后立即返回，Windows 上 exe 句柄尚未释放，
  紧接着 `spawn` 同一个二进制会 `EPERM`；而 `spawn` 的失败是异步 `emit('error')`，
  原实现把它当同步 throw 处理，错误没被捕获，服务就停在「已停止」状态。
  改法：`stop()` 轮询等进程真正消失（最长 3s）；新增 `spawnService()` 用 `'spawn'` /
  `'error'` 事件判断是否真的拉起，遇到 `EPERM` 退避重试 3 次；watch 巡检改为逐个服务
  try/catch，一个重启失败不再中断另一个，也不结束监听。

## [0.14.1] - 2026-11-13

### 改进

- 夜街号补零到 6 位：第 1 个用户是 `000001`，`000002` 依次递增；第 1000000 个用户起
  按真实位数展示（`1000000`，不再补零）。注册时的 `handle` 与默认昵称一起生成，
  即「用户000346 / 夜街号 000346」。
- 新增 `internal/platform/nightid`：`Format(id)` 与 `Normalize(输入)` 集中补零规则，
  登录、创作者页、关注、评论 @提及 都走同一个函数。**故意不用 Postgres 的 `lpad` 做匹配**
  ——`lpad('1000000', 6, '0')` 会截成 `100000`，用它比较会把 7 位号误判成别的用户；
  `Normalize` 对超过 6 位或含非数字的输入原样返回。
- 兼容旧输入：`/creator/34` 与 `/creator/000034` 指向同一人，用 34 或 000034 都能登录；
  创作者页即使从旧链接进入，也显示接口返回的 `000034`，不会把号写成 34。
- 迁移 `000016_padded_handle`：存量 `handle` 与「默认昵称」一起补零，用户自己改过的昵称
  （如「我是重置」）保持不动。

## [0.14.0] - 2026-11-13

### 新增

- **登录 / 注册改为「邮箱 + 密码」**：弹窗、`/login` 页、找回密码页都不再要求填账号；
  注册表单只有邮箱与密码两栏。邮箱统一小写存储与查询，`A@x.com` 注册、`a@x.com` 登录可命中。
- **夜街号 = 用户 ID**：注册时用序列值直接生成 `handle`（纯数字）与默认昵称
  「用户 + 夜街号」，不再让用户起英文账号。新用户注册后「我」页显示「用户343 / 夜街号 343」。
- 沉浸流作者名改为显示昵称（`feed.Author` 新增 `display_name`）：夜街号是纯数字后，
  `@340` 认不出是谁，而昵称可被用户在设置页修改，不能用前端拼「用户+号」代替。

### 重构

- `auth.Repository.CreateUser` 改用一个 CTE 取 `nextval('users_id_seq')` 再
  `OVERRIDING SYSTEM VALUE` 插入：`id`、`handle`、`display_name` 在同一语句里落定，
  避免「先插临时 handle 再回写」的两次往返与唯一索引冲突。
- `auth.Service.Login` 按 `Account` 查询：先匹配邮箱，未命中回落到 handle，
  保留纯数字夜街号登录（后台脚本、curl、既有 e2e 不必立即改）。
- 找回密码两阶段都改成只按邮箱查（`LookupResetTarget(email)`），删掉 `trimHandle`
  与 `handlePattern`；响应文案改为「如果这个邮箱已注册，验证码邮件已发出」。

### 改进

- 资料类位置统一显示「夜街号 N」（「我」页、创作者页、设置页、发布页），
  去掉 `@` 前缀——数字号不是用户名。创作者页标题与 SEO 描述同步。
- `internal/modules/auth` 注册校验用例改为邮箱维度（缺邮箱 / 非法邮箱 / 弱密码）。
- 迁移 `000015_numeric_handle`：存量英文 handle 统一改成 `id` 的字符串形式，
  `display_name` 为空的补成「用户 + 夜街号」，没有邮箱的早期调试账号补占位邮箱
  （否则登录只认邮箱后该账号永久无法登录）。

### 不兼容

- `POST /api/v1/auth/register` 只接受 `{email, password}`，`handle` 字段被忽略；
  `POST /api/v1/auth/login` 以 `email` 为准（仍兼容 `account` / `handle` 字段）。
- 用户 `handle` 变为纯数字：`/creator/{handle}` 链接、关注接口、所有返回作者标识的
  接口（`author.handle`、`author_handle`）里的值都是数字，不再是可读英文名。
- 存量账号的英文 handle **已不可恢复**（迁移覆盖原值，备份见 `data/backup/`，不入库）。

## [0.13.0] - 2026-11-13

### 新增

- 消息中心（`/messages`）与「我」（`/me`）显示底部主导航：此前底栏只在沉浸流 `/` 与
  视频 / 图集详情页出现，用户从这两页要么按浏览器后退、要么绕回首页才能切走。现在
  首页 / 发现 / 发布 / 消息 / 我的 五个入口在这两页也常驻。
- 底栏从 `ChromeBars` 抽成独立组件 `BottomNav.vue`，`ChromeBars` 只保留沉浸流的
  「关注 / 推荐」频道栏。抽出后普通工具页复用同一个底栏，不必再带一个用不上的频道切换。

### 改进

- 底栏按当前路由高亮，不再写死「首页」：`/messages` 亮「消息」，`/me` 亮「我的」，
  `/me/relations`、`/me/drafts` 等子页仍归属「我的」；`/search`、`/category`、`/topic`
  都归到「发现」。同时补 `aria-current="page"`，读屏能播报当前位置。
- 消息中心底部留白 56px → `calc(84px + env(safe-area-inset-bottom))`：底栏高 61px，
  原留白会让最后一条通知被底栏压住（「我」页原本就是 84px，未改）。
- 两页底栏与沉浸流共用同一套收起逻辑（`collapsed`），普通页不传该值，因此常驻显示；
  PC 与移动端表现一致，无横向溢出。

## [0.12.1] - 2026-11-13

### 修复

- 后台「用户管理」操作列在窄屏换行后，「头像」比上一行的「警告」右移 12px，看起来没有左对齐。
  根因：Element Plus 给相邻按钮加了 `.el-button + .el-button { margin-left: 12px }`，
  它和容器的 `gap` 叠加，且换行不会归零——第二行第一个按钮仍然带着 12px 左边距。
  改法：`.row-actions :deep(.el-button + .el-button) { margin-left: 0 }`，
  按钮间距统一由 `gap: 8px` 控制（水平与换行后的行间距一致）。
  实测 900px：两行首按钮 left 均为 654；760px：均为 526。

## [0.12.0] - 2026-11-13

### 新增

- **随机头像 6 选 1**：前台「设置 → 头像」与后台「用户管理」都能打开一个 6 张
  DiceBear Micah 随机头像的选择器，可「换一批」再挑，选定后下载到自有对象存储并设为头像。
  前台给自己换，后台给指定用户换，两处共用同一个 `AvatarPicker` 组件与同一份写入逻辑。
- `GET /api/v1/avatar/preview?seed=…`：同源图片代理。前端 CSP 只允许 `'self'` 与自有媒体源，
  直接 `<img src="https://api.dicebear.com/...">` 会被拦，所以由后端按 seed 回一张 PNG；
  只接受本系统生成的 24 位 hex seed，非法参数返回 400。
- `POST /api/v1/me/avatar/random` 与 `POST /api/v1/admin/users/{id}/avatar`：
  提交选中的 seed，下载 / 存对象 / 写 `avatar_key` / 删旧图，返回新的签名地址。
  后台端点走 `users:sanction` 权限与 CSRF 校验。

### 重构

- 把 DiceBear seed 生成、PNG 下载校验、对象 key 命名抽到 `internal/platform/avatar`，
  注册默认头像、前台随机头像、后台随机头像三处共用，去掉重复的 HTTP 与校验代码。
- `settings.Handler.SetRandomAvatar` 作为唯一写入实现，由 `cmd/api/main.go` 通过
  `admin.Handler.SetAvatarSetter` 注入后台；后台模块不需要自己持有对象存储与写库逻辑。

### 改进

- 「换一批」会清空当前选择，确认按钮回到禁用态，避免拿旧 seed 保存新一批里的其它头像。
- 保存失败（S3 不可用、seed 不合法）不会留下无人引用的对象；覆盖头像时删掉旧对象。

## [0.11.0] - 2026-11-13

### 新增

- 新用户注册成功后自动分配一张 **DiceBear Micah 随机头像**：以 `crypto/rand` 生成 seed，
  向 `https://api.dicebear.com/10.x/micah/png?seed=…&size=256` 取 256px PNG，
  **下载后存入项目自己的对象存储**（`avatars/{user_id}/{ts}.png`），再把 key 写进
  `users.avatar_key`。之后与用户自己上传的头像走完全相同的读取路径，页面渲染不依赖
  dicebear.com 是否在线。
- `internal/modules/auth/default_avatar.go`：`DefaultAvatar` 组件，最小存储接口
  `AvatarObjectStore`（PutBytes / Remove），由 `cmd/api/main.go` 在 S3 可用时注入；
  HTTP 客户端 8s 超时、响应校验状态码 / Content-Type / 256KiB 上限。
- `auth.Repository.SetDefaultAvatarKey`：带 `avatar_key IS NULL` 条件，异步任务不会覆盖
  用户在它完成前自己上传的头像；写库失败或未写入时删掉刚存的对象，不留孤儿。

### 改进

- 注册链路不被外部服务拖累：头像分配在注册响应之后用独立 `context.WithTimeout` 异步执行，
  任何失败只记 WARN，注册照常 201；S3 不可用时组件不注入，前端回落占位头像。
- 只对**新注册用户**生效，存量用户与 seed 数据保持原状。
- 合规：Micah 是 Micah Lanier《Avatar Illustration System》的 CC BY 4.0 remix，
  设置页头像区加了带原作、许可证与 DiceBear 链接的署名，README 新增「默认头像」章节
  说明实现、失败策略与署名。

## [0.10.0] - 2026-11-13

### 新增

- 首页沉浸流与视频详情页的「更多操作」菜单新增**晚点再看**（排在举报之前），
  点击把当前视频放进晚点再看。底层复用已有的 `watchlist` 表与
  `POST /api/v1/contents/{id}/watchlist` 幂等 toggle 接口，不新建表、不改后端。
- 菜单项会回显状态：已加入时显示「已在晚点再看」（图标换成对勾）并可再次点击移出，
  避免 toggle 按钮永远写着「加入」、第二次点击却悄悄移出。首页在切条时
  `GET /api/v1/contents/{id}/watchlist` 查初始状态，用 activation ticket 防竞态；
  刷新后状态仍正确。
- 只有视频条目显示该入口，图集条目的菜单仍只有「举报」。
- 未登录点击直接唤起登录弹窗（说明「登录后即可把视频放进晚点再看」），
  与点赞 / 收藏的引导口径一致。
- `ImIcon` 新增 `clock` 图标。

### 改进

- 全站文案统一「稍后再看」→「晚点再看」（个人库分区、「我」页分区、空态、详情页按钮、
  成功提示），避免同一个功能在菜单里叫「晚点再看」、在个人库里叫「稍后再看」。
  个人库空态改成「白天存下来晚上慢慢看」，对应「晚间再看」的产品定位。
- 详情页原有的独立「晚点再看」按钮保留，与菜单入口共用同一份状态。

## [0.9.1] - 2026-11-13

### 改进

- 未登录点赞 / 收藏不再只弹一句「登录后才能点赞」的 toast，而是直接唤起登录弹窗，
  并在标题下说明原因（「登录后即可点赞」「登录后即可收藏」）。用户在沉浸流或视频详情页
  正要点互动时就被带到登录入口，不用自己再找。登录成功后原地刷新，回到同一条内容。
- 首页「关注作者」的未登录拦截也换成弹窗（`reason` 为「登录后即可关注作者」）：
  同一个关注动作此前在创作者页弹窗、在首页只 toast，体验割裂。
- 已登录路径不变：实测点赞数 1 → 2、`aria-pressed=true`、无弹窗。

## [0.9.0] - 2026-11-13

### 新增

- 全站登录 / 注册弹窗：前台 13 处入口（`/me`、`/me/relations`、`/me/drafts`、`/library`、`/messages`、
  `/settings`、`/studio`、`/search`、`/publish`、创作者页关注拦截、举报弹窗、找回密码完成页、
  改密后重新登录）不再跳 `/login` 独立页，改为在当前页唤起 `VpAuthDialog`，登录成功后
  按 `redirect` 导航或原地重载数据。
- `useAuthDialog`：`useState` 存弹窗状态（开关 / 登录或注册 / 说明文案 / 成功后去向 / 所在表面），
  跨组件共享、SSR 每请求独立。
- `VpDialog` 新增 `initialFocus`：登录弹窗打开即聚焦账号输入框，不用再点一次。

### 改进

- 弹窗跟随所在页面的表面类型：弹窗挂在 `app.vue`、在 `[data-surface]` 容器之外，
  原先只能拿到 `:root` 的深色令牌，浅色工具页上会突兀地弹一个深色框。
  现在 `open()` 时读取当前 `[data-surface]` 并透传到弹窗层——`/settings` 走白底深字，
  `/me`、`/library` 这类沉浸页保持深色。
- 顺手清掉三处面向用户的开发术语：「会话使用 HttpOnly Cookie · 写操作需 CSRF 双提交校验」
  →「登录状态仅保存在本机，退出后即失效」；「验证码只存服务端缓存 · 邮件经队列异步投递」
  →「验证码 10 分钟内有效，请勿转发给他人」（对齐后端 `captchaTTL = 10min`）；
  发布页「上传与发布需要会话及 CSRF 校验」→「登录后即可上传、转码并发布作品」。

### 修复

- 举报弹窗内点「登录」时，举报弹窗不关闭、与登录弹窗叠在一起（两个 `VpDialog` 都是 z-index 60，
  后开的那个把前一个盖住一半）。现在先 `emit('close')` 收起举报弹窗再唤起登录。

### 说明

- `/login` 独立页保留：邮件、书签、无 JS 场景仍可直接访问；前台导航已全部改为弹窗。

## [0.8.0] - 2026-11-13

### 新增

- 沉浸流媒体实例池（《前端工程架构规范》§8.2 落地）：默认**向下预载 3 条、向上保留 5 条**，
  窗口内每条一个 `<video>` 实例与独立 HLS 缓冲，超出窗口立即释放（destroy HLS、revoke Blob、
  卸载 src、移除元素）。此前只有封面图预载，视频切条即 `clearSource()` 清空，回滑必然从零拉流。
- 回滑续播：切走时记住 `currentTime` 并 `hls.stopLoad()`，缓冲原样留在池里；滑回时
  `hls.startLoad(记住的位置)` 并从该位置继续播。实测 190 这条滑走停在 9.24s、缓冲 27.4s，
  回滑后从 11.48s 继续、缓冲未重新下载。
- 预载并发上限 2 条，避免和当前条目抢带宽；预载实例只缓冲头部 6 秒（`maxBufferLength`），
  播放态才放开到 12/24 秒并允许 30 秒后向缓冲。
- 按网络状况自动收缩窗口：`navigator.connection.saveData` 或 2G → 下 0 / 上 1，
  3G → 下 1 / 上 2，其余按满窗口。省流模式下实测池里始终只保留上一条。

### 重构

- `useImmersivePlayer` 从「全局单例 + 切条时清源」改为**有上限的实例池**。这是对
  《前端工程架构规范》§8.1「播放器单例复用」的有意修订：规范只要求 ±1 窗口，单例够用；
  窗口放大到下 3 / 上 5 后单例无法同时缓冲多条。仍然不是「每条内容一个长期实例」——
  池大小由窗口决定，同一时刻只有 active 条目播放与发声。
- `attach()` 语义改为「记录目标媒体槽」，真正的 `<video>` 搬运放到 `load()` 里：
  调用方总是 `attach(slot) → load(item)`，而 attach 时 activeSlug 还是上一条，
  提前搬运会把旧画面塞进新条目的槽。
- 图集条目不再创建空 `<video>` 实例，直接归还池位。

### 改进

- 封面预载跟随窗口，但只铺到 ±2：渲染窗口只有 ±1，按视频窗口（±3/±5）下载封面纯属白流量。

## [0.7.16] - 2026-11-13

### 改进

- 底栏收起时左右两侧组件跟着下移，不再留 61px 空白：信息层与操作栏原先固定在 126px
  （移动端 78 / 74），底栏一收起就悬在半空。现在 `ImmersiveItem` 在 `.item.nav-hidden` 下把
  `--vp-im-action-rail-offset-bottom` 与新增的 `--vp-im-info-offset-bottom` 一起改为 65px
  （控制条贴底高 51 + 14px 间距），两侧加 `transition: bottom 200ms` 与控制条/底栏同步；
  底栏出现时仍回到 126px。规则写在 `min-width: 781px`，移动端媒体查询不匹配，保持 78 / 74。

## [0.7.15] - 2026-11-13

### 改进

- 沉浸页信息层移除「♪ 作者 · 原声」胶囊标签：作品目前没有真实音轨字段，这个胶囊只是把
  作者名重复了一遍，占视觉空间还容易被误认为可点的音乐入口。作者名、文案、话题标签保持不变。

## [0.7.14] - 2026-11-13

### 修复

- 滑动切换作品时底栏「一上一下」闪：切条瞬间旧视频触发 `pause` 把 `playing` 置 false（底栏弹出），
  新视频加载完 `play` 又置 true（底栏收起）。现在加「切换窗口」——`current` 变化时用
  `flush: 'sync'` 同步强制收起并锁住，直到新条目 `ready` / `failed`（或 3s 兜底）才交还给真实播放状态；
  展开另加 120ms 延迟，合并播放器瞬时抖动。详情页加载期同样先收起，不再「先显示再收起」。
  实测：暂停态滑动 opacity 1→0 一次；播放中连续滑 3 条全程 0；详情页加载全程 0；移动端始终 1。

## [0.7.13] - 2026-11-13

### 改进

- 图片内容（图集）在 PC 端也收起底栏：图片没有播放/暂停语义，默认收起保持沉浸，
  点画面唤出、再点收起；切换作品时回到收起状态。`ChromeBars` 的 `playing` 属性
  改为语义更准确的 `collapsed`，由页面按内容类型计算（视频跟随 `player.state.playing`，
  图片跟随唤出状态）。
- 图片控制条同样接收 `nav-hidden`，底栏收起时贴到屏幕底部；图集左右翻页按钮加
  `@click.stop`，点箭头不会误触底栏显隐。
- 移动端 ≤780px 不受影响：底栏常驻，图片控制条本就隐藏。

## [0.7.12] - 2026-11-13

### 修复

- 播放态控制条下方仍留 61px 空区（用户反馈「没有变化」）：上一轮只删掉了深色底衬，
  但控制条本身仍固定在 `bottom: 61px`（原底栏顶边），底栏收起后那 61px 变成视频暗部，
  视觉上依旧像一条空白带。根因是**控制条位置没有随底栏收起而下移**。
  改法：PC 播放态给控制条加 `bottom: 0`，并用 `transition: bottom 200ms` 与底栏收起同步；
  暂停时回到 61px 贴住底栏顶边。移动端控制条本就隐藏，媒体查询不匹配，行为不变。

## [0.7.11] - 2026-11-13

### 改进

- 播放态撤掉控制条下方那条 61px 深色底衬（上一轮为避免「控制条悬空」加的
  `.player-bar--nav-hidden::after`）：PC 端底栏收起后，控制条下方直接透出视频画面，
  不再留一条没有内容的空白带。暂停时底栏出现、控制条仍贴着底栏顶边，两者合成一条；
  移动端控制条本就隐藏，行为不变。

## [0.7.10] - 2026-11-13

### 改进

- PC 端（≥781px）视频播放时底部主导航自动收起，暂停后恢复（200ms 过渡；隐藏时同步
  `visibility` 与 `pointer-events`，键盘不会 Tab 到看不见的链接）。`ChromeBars` 新增
  `playing` 属性，首页 `/` 与深链接详情 `/video/*` 都传 `player.state.playing`；
  隐藏规则写在 `min-width: 781px` 媒体查询里，移动端 ≤780px 底栏仍常驻，行为不变。
- 配套视觉：播放态给 `.player-bar` 加向下延伸的同色背景，补齐底栏收起后控制条与
  屏幕底部之间的 61px，避免通栏控制条看起来悬空；仅 PC 生效，移动端控制条本就隐藏。

## [0.7.9] - 2026-11-13

### 修复

- 界面把开发术语直接展示给用户：登录态失效时提示「无法获取CSRF令牌，请重新登录（csrf_unavailable）」。
  根因有两层——`ensureCsrf()` 的文案本身含「CSRF 令牌」；`errorMessage()` 还给**所有**错误统一拼上
  `（错误码）`，26 个调用点都会带英文码。改法：`csrf_unavailable` 固定为「请重新登录」；
  `errorMessage()` 改成用户可读文案层（按错误码映射中文、保留后端中文可读文案、
  英文/技术词一律兜底成「操作未完成，请稍后再试」）；`HTTP ${status}` 兜底改中文；
  `useAdminApi` 也去掉请求失败时的 `（HTTP xxx）` 并净化后端英文 message。
  错误码仍保留在 `ApiError.code` 供逻辑判断与日志，只是不再进界面。

### 新增

- `apps/web/tests/useApi.test.ts`：5 条回归，断言任何错误提示都不含错误码括号、
  CSRF/HTTP 等技术词，且已知错误码映射到中文人话。

## [0.7.8] - 2026-11-12

### 改进

- 搜索页（`/search`）按用户决定回退「与搜索框对齐」的 44px 缩进（0.7.2/0.7.7）：左对齐内容
  （筛选行、「共 N 条结果」、卡片网格、搜索历史 / 热门搜索）恢复与返回按钮同一起点
  （容器左缘），空态 / 登录门 / 「加载更多」保持视口居中；0.7.4 的历史/热门 28px 间隔保留。
  直接诱因是 0.7.7 的子块级缩进被 `.hot ul` 自己的 `padding: 0` 简写覆盖（层叠后者胜），
  出现「标题缩进、词条不缩进」的错乱——靠子块 padding 拼对齐太脆，整体放弃。
  新增 `m46-empty-center.js` 16 项断言（543/1440 双宽度 × 对齐/居中/间隔）。

## [0.7.7] - 2026-11-12

### 修复

- 搜索页（`/search`）空态 / 登录门 / 「加载更多」在视口里不居中（移动端明显，实测右偏 22–33px）：
  0.7.2 的对齐缩进加在了 `.results / .gate` 等整个容器上，居中块被限制在「输入框列」（[44px, 右缘]）
  内居中，相对视口恒右偏 22px。改法：缩进改为只给左对齐的块（`.filters / .notice / .hot h2 /
  .hot ul / .summary / .grid / .hint`），居中块不吃缩进、回归视口居中；「共 N 条结果」与卡片网格
  同输入框对齐的关系不变。新增 `m46-empty-center.js` 在 543 / 390 / 1440 三个宽度实测：
  空态标题与按钮组视口居中偏差 ≤2px、登录门标题居中，且摘要 / 筛选行对齐关系保持。

## [0.7.6] - 2026-11-12

### 修复

- 消息页（`/messages`）通知操作钮的「⋯」不在按钮圆心（水平偏右约 3px）：0.7.5 把操作钮改小后
  暴露——`.ops` 没有重置浏览器给 `<button>` 的默认 `padding: 1px 6px`，border-box 24px 被左右
  各 6px 的 padding 挤成 12px 内容盒，18px 图标装不下、溢出并被顶到右 padding 缘（水平 +3px、
  垂直因上下 padding 只有 1px 凑巧居中，故此前只测垂直未发现）。改法：`.ops` 补 `padding: 0`
  （ActionRail 的 `.follow` 同坑，当时已留注释）。实测图标与按钮圆心两轴偏差 0px
  （24px 截图逐像素：dots 中心 11.5,11.5 == 圆心 11.5,11.5）。

## [0.7.5] - 2026-11-12

### 修复

- 消息页（`/messages`）通知卡片的时间与操作钮错位：现象是「刚刚」和右侧「⋯」不在一条水平线上
  （⋯ 比时间高约 5px，且两者右缘相距一个按钮位）。根因是操作钮是 `<li>` 的独立 flex 项
  （30px 高、`align-items: flex-start` 顶在卡片顶部），而时间在 `.main` 的标题行里（行高约 17px），
  两者各自对齐没有参照。改法：操作钮移进标题行，与时间同处一条 `align-items: center` 的 flex 行，
  按钮盒缩到 24px 并用 `margin-block: -5px` 抵消撑高，标题行行高节奏不变；`@click.stop`
  防止点操作钮冒泡成「标记已读」。登录临时账号实测时间与 ⋯ 图标垂直中心差 0px。

## [0.7.4] - 2026-11-12

### 改进

- 搜索页（`/search`）「搜索历史」与「热门搜索」两块之间增加 28px 纵向间隔
  （`.hot + .hot`，只作用于相邻堆叠的两块，不影响其它布局）；
  登录态实测间隔 28px。

## [0.7.3] - 2026-11-12

### 改进

- 搜索页（`/search`）筛选行去掉「分类 / 类型 / 时长」前缀文字：与下拉值「全部分类 / 全部时长」
  语义重复，只留三个胶囊下拉；读屏用户走原有的 `aria-label`（按分类筛选 / 按内容类型筛选 /
  按时长筛选），与搜索输入框的左缘对齐关系不变（实测差 0px）。
- 搜索页删除「历史仅保存在本机浏览器（最多 10 条），不会上传。」说明行及其 `.privacy` 样式：
  搜索历史区只留标题、词条与「清空」按钮。

## [0.7.2] - 2026-11-12

### 修复

- 搜索页（`/search`）其余内容列与搜索框同样错位：现象是「共 N 条结果」、结果卡片网格、
  搜索历史 / 热门搜索、提示行都顶到容器左缘（返回按钮下方），与已对齐的筛选行不在一条线上。
  改法：把对齐规则提为 `.filters / .notice / .gate / .hot / .results / .hint` 共用的
  `box-sizing: border-box` + `padding-left: 44px`（让开返回按钮 34px + 间距 10px；
  `.gate` 用 `padding-block` 声明上下内边距，避免 shorthand 覆盖左内边距），
  整个内容列（含空态文案的居中基准）统一到搜索输入框左缘。登录临时账号实测
  「共 0 条结果」与输入框左缘差 0px。

## [0.7.1] - 2026-11-12

### 修复

- 搜索页（`/search`）筛选行与搜索框错位：现象是「分类 / 类型 / 时长」一行比搜索输入框更靠左
  （顶到返回按钮下方）。根因一是筛选行没有让开返回按钮的占位（34px + 10px 间距）；根因二是本页
  无全局 border-box reset，给 `.filters` 加 `padding-left` 后 1080px 变成内容宽、容器整体左漂，
  且返回按钮自身也是 content-box（34px 声明宽 + 2px 描边 = 36px 外径）。改法：`.filters` 显式
  `box-sizing: border-box` + `padding-left: 44px`，`.back` 改 border-box（34px 含描边外径）；
  实测「分类」标签与搜索输入框左缘差 0px。

## [0.7.0] - 2026-11-12

### 重构

- `/me` 按参考图重做为个人主页：渐变资料横幅 + 大圆头像 + 用户名/编辑入口 + 关注/粉丝/获赞计数 +
  夜街号 + 胶囊入口；分区标签改为下划线选中态，作品区改为 6 列竖版卡片网格
  （封面 + 左下角爱心数 + 标题，窄屏 5/4/3/2 列自适应），保留审核徽标与申诉入口。
  原纯文字列表与分散的计数/标签样式全部移除。

### 新增

- 「我」页补齐三个真实分区：`观看历史`、`稍后再看`（复用 `/api/v1/me/history|watchlist`），
  与 `喜欢`、`收藏` 一起按需加载；私密分区带锁图标。
- 作品区支持「批量管理」（勾选 + 删除所选，走 `/api/v1/contents/batch-delete`）与按标题/作者的本地搜索，
  搜索占位文字随分区变化。
- 后端 `content.CardMeta`：一次批量给 `/contents/mine`、`/me/likes`、`/me/favorites` 补
  `poster_url`（图集首图 / 视频 poster，按 driver 区分签名与 demo 路径）和 `like_count`，
  供卡片网格使用；查询失败只记日志，卡片回退类型占位。
- `ImIcon` 新增 `edit` 铅笔图标。

### 改进

- 卡片封面缺失时显示带类型图标的渐变占位，不再空一块；观看历史/稍后再看卡片显示续播进度条。

## [0.6.1] - 2026-11-12

### 修复

- 桌面播放控制条的弹幕输入框点击/键盘聚焦时出现一圈品牌粉描边，与深色控制条不协调（像表单报错）：
  根因是全局 `:focus-visible` 给 `input` 加 `--vp-im-focus-ring`，移动端 `.dm-sheet` 早已抑制，
  但桌面 `.pb-input` 漏了同一处理。现在 `.pb-input input:focus-visible` 去掉粉环，
  改由 `.pb-input:focus-within` 提亮边框与底色表达焦点（透明边框 + `box-sizing: border-box`，无 1px 位移）。

## [0.6.0] - 2026-11-11

### 新增

- 沉浸流（`/`）与深链接详情（`/video/*`、`/image/*`）的点赞 / 收藏真实落库：`ActionRail` 的爱心 / 星星按钮
  现在调用 `POST /api/v1/contents/{id}/reactions`（kind=like/favorite），写入服务端 `reactions` 表并给作者发
  互动通知；收藏后「我」页收藏 tab 真实出现该作品。feed 列表 / 详情接口下发真实互动计数
  （`stats.likes/favorites/comments` 实时查 reactions / comments，此前恒为 0）与当前查看者的
  `liked` / `favorited` 标记；查看者标记只在带登录态的 feed 接口下发，creator / topic 公开缓存页不带。

### 修复

- 「我」页（`/me`）喜欢 / 收藏 tab 永远为空：现象是点了收藏后列表仍是「还没有收藏的作品」；根因是前端
  收藏 / 点赞只写 localStorage（M2 乐观缓存），服务端 `reactions` 表没有任何记录，`GET /me/likes` /
  `GET /me/favorites` 查不到数据；改法是前端改调 `POST /api/v1/contents/{id}/reactions` 真实落库（见新增）。
  深链接详情页的爱心 / 星星刷新后不回亮：SSR 取数（Nitro 内部同源代理）不带查看者会话，接口看不到登录态；
  挂载后按会话补一次 `GET /api/v1/contents/{id}/reactions` 同步标记与计数（与稍后再看同口径）。

### 改进

- `useInteractions` 移除 M2 的 localStorage 乐观缓存：点赞 / 收藏 / 关注一律以服务端为准，内存只保留会话内
  的乐观状态与角标增减；匿名点击不再假点亮，改为提示「登录后才能点赞 / 收藏」（与关注按钮同口径）。

## [0.5.4] - 2026-11-11

### 修复

- `scripts/dev.mjs` 在 `--watch` 下遇到编译错误会抛异常退出，连带把 API / Worker / Web 一起停掉（实测触发：
  编辑中途源码短暂不完整）。现在改成**先编译、成功才停旧进程**：编译失败时保留正在跑的服务、打印错误、
  监听继续，修好后保存自动重试；`restart` 同样是编译不过就不动现有进程。

## [0.5.3] - 2026-11-11

### 新增

- `scripts/dev.mjs`：跨平台本地服务编排，支持 `up`（容器 → 迁移 → API / Worker / Nuxt，已在跑的服务跳过）、
  `status`（含 API 版本）、`restart`（重建后重启）、`stop`、`watch`（监听 Go 源码自动重建重启）；
  `up` 默认前台守护，Ctrl+C 只收本次启动的进程。日志统一到 `data/logs/`，pid 到 `data/pids/`。

### 改进

- README 补一键启动命令、拆分步骤与日志位置；根 `package.json` 增 `dev:up` / `dev:watch` / `dev:status` / `dev:restart`。

### 修复

- `bump-version.mjs` 在 `[未发布]` 没有条目时也照常发布，会产出版本条目为「（无条目）」的空版本；
  现在直接拒绝并提示先把条目写进 `[未发布]`（确实要空发布需加 `--force`）。
- `scripts/dev.mjs` 前端启动改走 `node node_modules/nuxt/bin/nuxt.mjs dev`：此前用 `npx.cmd` + shell 在 Windows
  下进程起不来且日志空白；首次 dev 编译常需 40–90s，等待上限从 60s 放宽到 120s，避免误报「未就绪」。

## [0.5.2] - 2026-11-11

### 新增

- 纳入版本控制：初始化 git 仓库并建立首个提交（此前项目没有任何版本库，历史过程只存在于工作日志）。

### 改进

- `.gitignore` 补 `/gui-test-screenshots/`（本地 UI 验证截图，18MB 级、可重生成）与 `*.zcode-session`（编辑器会话临时文件）。

## [0.5.1] - 2026-11-11

### 新增

- 版本号与更新日志体系：新增 `VERSION`、本文件与 `scripts/bump-version.mjs`；`GET /health/live` 与 API / Worker
  启动日志输出版本与 commit；设置页底部显示版本（`YJ_APP_VERSION` 可覆盖）。
- `internal/platform/buildinfo`：版本常量支持 `-ldflags -X` 注入，本地默认读源码常量。

### 修复

- 个人库标题沉到页面底部：页头 `.bar` 与封面续播进度条同名，进度条的 `position: absolute; bottom: 0; height: 3px`
  一并作用到 header；进度条更名为 `.cover-progress`（`apps/web/app/pages/library.vue`）。
- 个人库历史 / 稍后再看只有「视频 / 图集」占位、没有缩略图：`interactions` 注入对象存储并新增批量
  `attachPosters`（图集取首图、视频取产物清单 `poster.*`，按 `driver` 区分签名与 demo 路径）。
- 创作中心面板比指标卡行宽 34px：`.panel` / `.notice` 补 `box-sizing: border-box`。

### 改进

- 创作中心内容栏从写死的 860px 改为布局令牌 `--vp-layout-content-max: 1200px`，标题栏、标签、指标卡、面板、
  作品管理、评论管理同宽；1440 宽视口两侧留白 290 → 120。
- 草稿箱样式统一：`data-surface` 由 `tool` 改 `immersive`，「最新创建在前」补胶囊样式，「新建作品」统一品牌粉，
  空态限宽 820 与列表对齐，checkbox 换成深色方框 + 品牌粉勾选。
- 设置页新增版本脚注，与 `/health/live` 版本同源。

## [0.5.0] - 2026-11-11

### 新增

- 视频与底栏之间的通栏播放控制条：播放 / 时间 / 弹幕开关 / 弹幕设置 / 输入框 / 发送 / 连播 / 清屏 / 清晰度 /
  倍速 / 画中画 / 音量 / 循环 / 全屏；进度线并入控制条顶部。
- 倍速、清晰度、音量从原浮动面板改为控制条内联弹出层（点条上别处、点外部、Esc 均收起）。
- 弹幕 UI：开关、输入发送、6 轨道从右向左滚动，`prefers-reduced-motion` 时不滚动。
- 移动端弹幕入口：`@作者名` 上方方形「弹」按钮，点开底部输入条（自动聚焦、回车发送、可连发）。
- 图片内容控制条：自动轮播 ▶/⏸、连播、清屏、全屏；图集指示器改居中胶囊（当前张 + `1 / N`）。
- `ImIcon` 新增 `loop`、`face` 图标。

### 修复

- 播放控制条模板早已存在但样式全缺、`pip` / `expand` 图标缺失会回退成三个点；补齐样式与图标。
- 弹幕按视频时间轴算 8 秒窗口，短视频 `loop` 回绕后刚发的弹幕立即消失；改为真实时钟窗口。

### 改进

- 控制条左右通栏、去掉圆角，与底栏连成一条，消除两侧与底部露画面的缝。
- 移动端（≤780px）隐藏整条控制条，音量交给系统；信息层与操作栏随之下移，不再留 65px 空档。
- 移动端弹幕输入条浮在底栏上方，不再遮住主导航。
- 操作栏、作者信息、toast 底部偏移同步上调，避免被新控制条压住。

## [0.4.0] - 2026-11-09

### 新增

- 通知中心：`user_notifications` 增加 `category` / `actor_id` / `deleted_at`（迁移 12）；`GET /notifications?category=`
  三分组过滤 + 游标分页 + `unread_by_category`；按 ids 或按分组全部已读；单条软删。
- 新 UI 一批：评论抽屉（发评 / 回复 / 删除 / @高亮）、举报对话框、搜索历史、话题页、个人库三分区。
- 操作栏「更多」菜单：分享下方三点按钮，举报收进弹出菜单，独立举报按钮移除。

### 修复

- 任何浏览器都无法播放 HLS：hls.js 经 `blob:` 拉取播放清单，但 CSP `connect-src` 不含 `blob:`
  （Go 中间件与 Nuxt 安全头两处补齐）。
- 签名模式播放 403：hls.js 直拉变体，相对分片引用不继承签名；改用后端重写的 `playlists` 生成 Blob 变体。
- 竖屏清晰度标签按长边显示（720x1280 显示成 `1280p`），改为按短边标注。
- 登录页忽略 `redirect` 参数、恒跳 `/publish`；改为只接受站内绝对路径，`//`、`/\`、外链一律回落。

### 改进

- 播放器验证脚本新增「媒体资源无加载失败」断言与 cache-buster，避免控制台报错但测试全绿。

## [0.3.0] - 2026-11-08

> 补录：依据工作日志 M12–M27 汇总，条目按里程碑归纳。

### 新增

- 关注关系、关注流与关注通知；关系列表页（关注 / 粉丝 / 赞过我）。
- 创作者中心：数据看板、作品管理、评论管理。
- 工具型页面浅色主题；状态反馈矩阵与对话框可访问性。
- 发布页字段规格与发布设置、图集发布、发布页三段式布局、封面选帧。
- 草稿箱（含分页与批量删除）、作品换封面、已发布图集换封面、头像上传全链路。
- 后台 Outbox 可观测与重放，动效令牌收尾。

### 修复

- Outbox 不再无限重试：补终态与最大尝试次数。
- 草稿箱分页与批量删除的契约瑕疵。

## [0.2.0] - 2026-11-07

> 补录：依据工作日志 M2–M11 汇总。

### 新增

- 沉浸流主界面（M2）、页面交付与 SEO（M3）、混合来源与管理后台（M4）、性能优化与真实采样（M5）。
- 搜索与分类（M6）、审核申诉与站内通知（M7）、分类运营后台与举报人反馈闭环（M8）。
- 后台账号与口令管理（M9）、「我」页三分区（M10）、设置页与通知偏好（M11）。
- 内容页下拉组件 `VpSelect`，替换原生 `select`。

### 修复

- 关注按钮「+」偏移（两个独立缺陷叠加）。
- 后台状态标签「青底粉框」、输入框焦点环与边框错位。
- 图片轮播指示器浮在评论区之上；中央播放 / 暂停图标画反。

### 改进

- 操作栏图标改版对齐参考站；后台侧栏单字标记换成真实图标；状态徽标统一到设计令牌。

## [0.1.0] - 2026-11-06

> 补录：依据工作日志 M0 / M1 汇总。

### 新增

- Go 模块化单体骨架：`cmd/{api,migrate,worker}`、`internal/app/router.go`、`internal/platform/{config,database,cache,httpserver}`。
- 认证会话模块、内容模型与发布流程、S3 预签名直传、转码管线（MP4 / HLS / 封面 / 雪碧图）。
- Nuxt 4 前端骨架、`compose.yaml`、迁移与 CI。

### 安全维护

- 口令 Argon2id 哈希；会话只存 token 哈希且带 idle / absolute 双 TTL；CSRF 双提交校验。
- 登录限流；Cookie 使用 HttpOnly + Secure + SameSite；统一 CSP、请求 ID 与错误信封。
