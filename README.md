# 夜街 · 短视频/图集社区

单 Go API + Worker + Nuxt 前端的模块化单体（开发技术规范 §1.5），媒体经对象存储 / CDN 直发，PostgreSQL 是唯一事实来源。

## 代码结构

```
cmd/api        Go API 进程（模块在 internal/modules/* 注册到 internal/app/router.go）
cmd/worker     转码 / 交付（Outbox）/ 统计聚合 / 远程导入 / 定时发布 / 邮件投递
cmd/migrate    golang-migrate 迁移（migrations/ 内嵌，可重复执行）
cmd/seed       开发/运维种子账号（生产必须改口令）
apps/web       Nuxt 4 前端（app/pages 沉浸流与工具页，components/base Vp* 组件库）
deployments    生产 compose 与部署手册（DEPLOY.md）
```

> 设计规范与设计图（UI / 技术规范 V1.0.2）保留在维护者本地，不随仓库分发。

## 本地开发

```bash
node scripts/dev.mjs up --watch    # 推荐：容器 → 迁移 → API / Worker / Nuxt，并监听 Go 源码自动重启
```

拆开手动跑也可以：

```bash
docker compose up -d              # Postgres(5432) / Redis(6380) / S3 测试桶(9100)
go run ./cmd/migrate -direction up
go run ./cmd/seed                 # 可选：演示账号与运营数据
scripts/dev.sh                    # 一键起 API + Worker + Nuxt dev（Linux / WSL，前台阻塞）
```

`scripts/dev.mjs` 的其他用法（Windows / macOS / Linux 通用）：

```bash
node scripts/dev.mjs up            # 起全套，已在跑的服务自动跳过；前台守护，Ctrl+C 收本次启动的进程
node scripts/dev.mjs up --detach   # 只启动不守护，适合 CI
node scripts/dev.mjs status        # 健康检查 + API 版本
node scripts/dev.mjs restart api   # 改完后端：重建并重启（api / worker / web / all）
node scripts/dev.mjs stop all      # 停止
node scripts/dev.mjs reset-limits  # 清空登录限流计数（手测输错密码把自己锁了时用）
```

- API：`http://127.0.0.1:18080`（`/health/ready`）
- 前端：`http://127.0.0.1:3000`
- 环境变量样例见 `.env.example`；Go 进程不读 .env 文件，用 shell / compose 注入。
- 进程日志在 `data/logs/{api,worker,web}.log`，pid 文件在 `data/pids/`。

## 默认头像

新用户注册成功后，API 会异步向 `https://api.dicebear.com/10.x/critters/png` 取一张
**随机 seed** 的 256px PNG，存入项目自己的对象存储（`avatars/{user_id}/{ts}.png`），
再把 key 写进 `users.avatar_key`。之后与用户自己上传的头像走完全相同的读取路径
（`settings.avatarURL` → `store.MediaURL`），页面渲染不再依赖 dicebear.com。

- 实现：`internal/modules/auth/default_avatar.go`，由 `cmd/api/main.go` 在 S3 可用时注入；
  S3 不可用或 DiceBear 超时/失败时只记 WARN，注册照常成功，前端回落占位头像。
- 手动选择：设置页「随机头像」与后台「用户管理 → 头像」都提供 **6 张随机候选**，可「换一批」再挑。
  预览走同源代理 `GET /api/v1/avatar/preview?seed=…`（前端 CSP 不允许外链 `<img>`，
  且只接受 24 位 hex seed）；选定后由 `POST /api/v1/me/avatar/random` 或
  `POST /api/v1/admin/users/{id}/avatar` 下载并落库。共用
  `internal/platform/avatar` 的下载校验与 `settings.Handler.SetRandomAvatar` 的写入实现。
- 异步且幂等：写库条件是 `avatar_key IS NULL`，不会覆盖用户在异步任务完成前自己上传的头像；
  写库失败会删掉刚上传的对象，不留孤儿。
- 只作用于**新注册用户**；存量用户与 seed 数据保持原状。

**来源与许可**：当前使用 [DiceBear Critters](https://www.dicebear.com/styles/critters/)，
由 DiceBear 以 [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) 发布（公有领域），
不要求署名，因此界面上不展示署名文字。风格与下载路径集中在
`internal/platform/avatar/dicebear.go` 的 `Endpoint` 常量，换风格只改这一处。

## 评论表情

评论输入框的表情按钮打开表情面板（**单一列表、47 个表情、无分类**），选中后插入到光标处。
表情就是**普通 Unicode 字符**，由操作系统自带的表情字体出图 —— Windows 是 Segoe UI Emoji，
macOS / iOS 是 Apple Color Emoji，Android 是 Noto Color Emoji，不同平台风格各自生态一致。

- **不再自托管图片**：此前用 Noto 3D 字型导出 226 张 PNG（1.8MB）保证跨平台长得一样；
  代价是每加一批表情都要跑导出脚本，而且 ZWJ 组合（`😮‍💨`、`❤️‍🔥`）在字体里没有字形、
  只能回落系统字体，同一句话出现两种画风。现在统一交给系统字体，组合表情与肤色修饰天然支持。
- **清单只管「面板里有什么」**：唯一事实来源是 `apps/web/app/utils/emoji.ts` 的 `emojiList`
  （一维数组），加表情只需往数组里加字符，无需任何构建步骤。
- **没有分类**：2026-11-28 按运营要求去掉上方 8 个分类页签 —— 表情总量就这么点，
  再分 8 类反而要多点一次；面板底部保留「表情 / GIF」切换，那是插入类型不是分类。
- **插入而不是替换**：按光标位置插入并恢复光标，输入框的长度限制由代码兜底。
- 评论正文里的表情按原字符渲染，复制、搜索、读屏都能拿到原文。
- 评论支持 `@` 提及选择器：按夜街号/昵称搜索，键盘或触屏选中后插入规范 `@handle`，并复用服务端提及通知。

## 字体

正文与标题用两套中文网络字体，2026-11-29 上线：

- **正文** `--vp-font-sans`：HarmonyOS Sans SC（鸿蒙，400）→ 系统字体。
- **标题** `--vp-font-heading`：Douyin Sans（抖音美好体，700）→ 鸿蒙 → 系统字体。
  抖音体只提供 700 一档，所以 `h1`–`h6` 恒为粗体；它只覆盖常用字，生僻字由鸿蒙补位。
- 字体变量在 `apps/web/app/assets/css/tokens.css`，`h1`–`h6` 统一取标题栈；
  `app.vue` 的 `html/body/#__nuxt` 不再写死字体栈，改取 `var(--vp-font-sans)`。
- `@font-face` 全部在 `apps/web/public/fonts/yejie-fonts.css`：**104 条**（鸿蒙 79 个分包、
  抖音 25 个分包），每条都带 `font-display: swap` 与 `unicode-range`。
  该文件名里的 hash 是分包内容哈希，改字体只需替换这个文件。

三层懒加载（都在 `apps/web/nuxt.config.ts` 的 `app.head` 里）：

1. `font-display: swap` —— 首屏先按系统字体排版，字体到了再换；加载失败永远停在系统字体。
2. `unicode-range` 分包 —— 浏览器只下载页面实际用到的字所在的分包，冷启动通常 3–6 个。
3. 样式表异步加载 —— `rel="preload" as="style"` + `onload` 转 `stylesheet`，不阻塞首屏；
   脚本不可用时由 `<noscript>` 兜底。

**素材来源**：字体文件托管在第三方镜像 `cdn.xrbk.cn`（非华为 / 字节官方源），因此
CSP 的 `font-src` 只放行这一个域（`server/plugins/security-headers.ts` 的 `FONT_ORIGINS`），
其余指令不放宽。若该镜像不可用，页面会静默回落到系统字体，功能不受影响；
要改自托管，把 `yejie-fonts.css` 里的绝对地址换成 `/fonts/...` 并把 woff2 放进
`apps/web/public/fonts/`，同时删掉 `FONT_ORIGINS`。

## 两步验证

前台账号（设置 → 账号 → 两步验证）与后台账号（系统设置 → 安全与参数）都支持 TOTP：
验证器 App 扫二维码或手动录入密钥，输入一次 6 位动态码后才真正启用。

- 二维码由前端本地生成（`qrcode` 包），`otpauth://` 链接与密钥不会发给任何第三方服务。
- 待启用密钥只放 Redis 5 分钟，输错动态码不会烧掉密钥；验证通过才写进 `users.totp_secret`。
- 启用时生成 8 个恢复码，**明文只显示一次**，库里只有 SHA-256 哈希；每个恢复码用一次即作废。
- 登录时密码正确也不会立刻发会话：开启两步验证的账号先拿一次性挑战（Redis 5 分钟），
  动态码或恢复码校验通过才签发 Cookie。验证码输错可在同一步重试，尝试次数受限流约束。
- 关闭两步验证、重置恢复码属于敏感操作，需要重新确认身份换 step-up 令牌：
  开启了两步验证的账号只需输入动态验证码，没开启的才输入登录密码（二选一，不叠加）。
- 用户丢失验证器与恢复码时，管理员可在「用户管理 → 重置2FA」清空其密钥（需 step-up，
  并会给用户发系统通知）；这是当前唯一的账号恢复路径。
- 存储迁移：`000027_user_totp`（`totp_secret` / `totp_recovery`）。

## 通行密钥

前台账号可以在「设置 → 账号 → 通行密钥」添加 Passkey（WebAuthn）：指纹、面容或设备 PIN，
用可发现凭证实现无用户名登录。

- Go 侧用 `github.com/go-webauthn/webauthn` 完成注册 / 断言校验；只保存凭证记录，
  私钥始终留在验证器里。注册要求平台验证器 + 可发现凭证 + 用户验证。
- 迁移 `000028_user_passkeys`：`credential` 存完整凭证 JSON，`credential_id` 唯一，
  只记录名称与最后使用时间。
- 登录密码成功后，浏览器把账号记 30 天（`yj_passkey_account`）；期内回来只需验证
  通行密钥，点「切换账号」会清掉记忆并显示密码表单。
- 通行密钥可以代替动态码 / 密码完成敏感操作的 step-up；TOTP 只在走密码登录时
  作为额外一道保险，通行密钥登录本身不再要求动态码。
- 本地开发时 WebAuthn 的 RPID 不接受 IP，服务端把 `127.0.0.1` 映射成 `localhost`，
  测试要从 `http://localhost:3000` 打开；生产直接用站点域名。

## 人机验证

后台「功能开关 → 人机验证」可选四家：Cloudflare Turnstile、极验 Geetest v4、
Google reCAPTCHA、hCaptcha。只填两把密钥即可，Secret 只写不读，接口只回「是否已配置」。

- 验证出现在**点击之后**：登录、注册、找回密码、修改密码、通行密钥登录都是先按原样提交，
  服务端回「需要验证」才弹「安全验证」弹窗，通过后自动继续同一次操作；表单里不摆组件。
- **一个流程只验证一次**：开了两步验证的账号，输入邮箱密码那一步不弹，输入动态码那一步才弹。
- 判定全在服务端：前端只取各家的 token，服务端向服务商二次校验；上游超时或出错一律按不通过，
  不会因为服务商不可用就放行。Redis 侧的写接口限流与人机验证相互独立。

## 版本与更新日志

- 版本号的事实来源是根目录 [`VERSION`](VERSION)，变更记录见 [`CHANGELOG.md`](CHANGELOG.md)。
- **改完代码必须做两件事**：在 `CHANGELOG.md` 的 `[未发布]` 里按「新增 / 修复 / 改进 / 重构 / 安全维护」
  写条目，再跑一次版本提升。
- `node scripts/bump-version.mjs patch|minor|major|X.Y.Z`：同步 `VERSION`、两个 `package.json`、
  Go 的 `internal/platform/buildinfo/buildinfo.go`，并把 `[未发布]` 的正文提升为带日期的正式版本条目。
- `node scripts/bump-version.mjs --check`（或 `npm run version:check`）：校验四处版本号一致，可接进 CI。
- 线上版本：`curl /health/live` 的 `version` 字段与 API / Worker 启动日志，前端显示在「设置」页底部。

## 验收口径

- 后端：`gofmt -l`（应为空）→ `go vet ./...` → `go test ./...`（通知/内容/搜索等含 PostgreSQL 集成测试，需 `YJ_DATABASE_URL`）→ `go build ./...`
- 前端：`cd apps/web && npx nuxi typecheck`
- 数据库：迁移连跑两遍 `version=N dirty=false`
- 版本：`npm run version:check`（四处版本号一致）
- 部署：见 [deployments/DEPLOY.md](deployments/DEPLOY.md)
