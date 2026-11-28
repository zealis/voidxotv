// 页面级安全响应头（开发技术规范 §11.5）：CSP 必须在服务端写入，
// 不能用客户端 <meta> 替代。媒体域来自环境变量，生产指向 CDN。
const MEDIA_ORIGINS = (process.env.YJ_MEDIA_ORIGINS || 'http://127.0.0.1:9100 https:')
  .split(',')
  .map((value) => value.trim())
  .filter(Boolean)

// KLIPY 是「浏览器直连」的 GIF 图源（它的条款要求请求由终端发起）：
// 请求要放行 api.klipy.com，结果图要放行它的媒体子域。
// 不依赖 YJ_MEDIA_ORIGINS 里那个 `https:` 兜底——生产可能把媒体源收敛成自有 CDN。
const KLIPY_ORIGINS = ['https://api.klipy.com', 'https://*.klipy.com']

// 人机验证（后台可选四家）：组件脚本、iframe、结果图各走自己的域名。
// CSP 必须保持静态：公开页面使用 SWR，响应头会随页面一起缓存，运行时开关不能改变缓存中的 CSP。
const CAPTCHA_SCRIPT_ORIGINS = [
  'https://challenges.cloudflare.com',
  'https://www.google.com',
  'https://www.gstatic.com',
  'https://js.hcaptcha.com',
  'https://static.geetest.com',
]
const CAPTCHA_FRAME_ORIGINS = [
  'https://challenges.cloudflare.com',
  'https://www.google.com',
  'https://newassets.hcaptcha.com',
  'https://static.geetest.com',
]
const CAPTCHA_CONNECT_ORIGINS = [
  'https://challenges.cloudflare.com',
  'https://www.google.com',
  'https://hcaptcha.com',
  'https://*.hcaptcha.com',
  'https://*.geetest.com',
]
const CAPTCHA_IMG_ORIGINS = ['https://*.hcaptcha.com', 'https://*.geetest.com', 'https://www.gstatic.com']

// 字体（鸿蒙 400 + 抖音美好体 700 的 woff2 分包）托管在第三方镜像上。
// 只放行 font-src，不给 script/style/connect 任何权限；@font-face 的 CSS 本身
// 由本站 /fonts/yejie-fonts.css 提供，走的是 style-src 'self'。
const FONT_ORIGINS = ['https://cdn.xrbk.cn']

// 开发期预览面板通过 iframe 嵌入页面，因此仅在业务环境为 production 时禁止嵌套。
// 注意不能只看 NODE_ENV：Nuxt 构建产物运行时 NODE_ENV 恒为 production。
const FRAME_ANCESTORS = process.env.YJ_ENV === 'production' ? "frame-ancestors 'none'" : ''

/** 拼一份静态 CSP；验证域名常驻，避免 SWR 缓存旧开关状态。 */
export function buildCSP(): string {
  const imgOrigins = [
    ...MEDIA_ORIGINS,
    ...KLIPY_ORIGINS,
    ...CAPTCHA_IMG_ORIGINS,
  ]
  const connectOrigins = [
    ...MEDIA_ORIGINS,
    'https://api.klipy.com',
    ...CAPTCHA_CONNECT_ORIGINS,
  ]
  return [
    "default-src 'self'",
    "base-uri 'self'",
    "object-src 'none'",
    FRAME_ANCESTORS,
    "form-action 'self'",
    // Nuxt 的 hydration 载荷是内联脚本；生产可替换为 nonce 方案。
    `script-src 'self' 'unsafe-inline' ${CAPTCHA_SCRIPT_ORIGINS.join(' ')}`,
    "style-src 'self' 'unsafe-inline'",
    `img-src 'self' data: blob: ${imgOrigins.join(' ')}`,
    // media-src 追加 https:：去中心化发布的视频直链可来自任意 https 源
    // （不落存储、按链接播放），媒体域白名单只覆盖本站自有媒体。
    `media-src 'self' blob: https: ${MEDIA_ORIGINS.join(' ')}`,
    // frame-src 不能省：缺省时回落 default-src 'self'，「下载原图」的隐藏
    // iframe 指向媒体域签名地址，会被静默拦截，点击看起来毫无反应。
    `frame-src 'self' ${MEDIA_ORIGINS.join(' ')} ${CAPTCHA_FRAME_ORIGINS.join(' ')}`,
    // blob: 是 hls.js 取 MSE playlist/分片的通道（播放器把签名 master 包成
    // Blob URL 再 fetch）；缺它整个 HLS 播放在浏览器里直接失败。
    `connect-src 'self' blob: ${connectOrigins.join(' ')}`,
    `font-src 'self' data: ${FONT_ORIGINS.join(' ')}`,
    "worker-src 'self' blob:",
  ].filter(Boolean).join('; ')
}

export default defineNitroPlugin((nitroApp) => {
  nitroApp.hooks.hook('render:response', async (response) => {
    const headers = response.headers || (response.headers = {})
    headers['content-security-policy'] = buildCSP()
    headers['x-content-type-options'] = 'nosniff'
    headers['referrer-policy'] = 'strict-origin-when-cross-origin'
    headers['permissions-policy'] = 'camera=(), microphone=(), geolocation=(), payment=()'
    // 页面只允许同源读取：跨站即便拿到 URL 也读不到内容（防被第三方页面 fetch）。
    headers['cross-origin-resource-policy'] = 'same-origin'
    // 旧浏览器不认 CSP frame-ancestors，用 X-Frame-Options 兜底；开发期预览面板
    // 通过 iframe 嵌入页面，因此只在业务环境 production 下禁止嵌套。
    if (process.env.YJ_ENV === 'production') {
      headers['x-frame-options'] = 'DENY'
      headers['cross-origin-opener-policy'] = 'same-origin'
    }
    if (process.env.NODE_ENV === 'production') {
      headers['strict-transport-security'] = 'max-age=31536000; includeSubDomains'
    }
  })
})
