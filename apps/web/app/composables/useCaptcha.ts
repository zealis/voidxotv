// 人机验证（登录 / 注册 / 找回密码 / 改密 / 通行密钥登录）。
//
// 交互口径：**表单里不放组件**。点击按钮先按原样提交，服务端回
// `captcha_required` 才弹「安全验证」，通过后带 token 自动重试一次。
// 这样开了两步验证的账号在「密码」那一步不会弹，只在「动态码」那一步弹一次。
import { ApiError } from '~/composables/useApi'

export interface CaptchaPublicConfig {
  enabled: boolean
  provider: string
  site_key: string
}

/** 各服务商下发的凭证；除极验 v4 外都只有 token。 */
export interface CaptchaPayload {
  token?: string
  lot_number?: string
  captcha_output?: string
  pass_token?: string
  gen_time?: string
}

const EMPTY: CaptchaPublicConfig = { enabled: false, provider: 'off', site_key: '' }

// 同一时刻只可能有一个表单在等验证，等待中的回调放模块作用域即可。
let pending: ((payload: CaptchaPayload | null) => void) | null = null

export function useCaptcha() {
  const { api } = useApi()
  const config = useState<CaptchaPublicConfig>('captcha-config', () => ({ ...EMPTY }))
  // 开关状态与 app.vue 共用同一份：同 key 的 useState 就是同一个 ref。
  // 这样根组件不必 import 本文件（否则首屏会带上整套验证逻辑）。
  const dialog = useState('captcha-dialog', () => ({
    open: false, provider: 'off', siteKey: '', nonce: 0,
  }))

  /** 读公开配置（provider + site key）；失败按关闭处理，不让页面卡住。 */
  async function load(): Promise<CaptchaPublicConfig> {
    try {
      const data = await api<CaptchaPublicConfig>('/api/v1/auth/captcha/config', { csrf: false })
      config.value = { ...EMPTY, ...data }
    } catch {
      config.value = { ...EMPTY }
    }
    return config.value
  }

  /** 打开弹窗并等用户完成；取消返回 null。 */
  async function prompt(): Promise<CaptchaPayload | null> {
    // 配置按需取：走到这里说明服务端刚回过 captcha_required，验证确实是开着的。
    // 关闭状态下登录页不再为「探测开关」多发一次请求。
    if (!config.value.enabled) await load()
    if (!config.value.enabled) return null
    dialog.value = {
      open: true,
      provider: config.value.provider,
      siteKey: config.value.site_key,
      nonce: dialog.value.nonce + 1,
    }
    return new Promise((resolve) => { pending = resolve })
  }

  /** 由弹窗组件回调：payload 为 null 表示用户取消 / 关闭。 */
  function settle(payload: CaptchaPayload | null) {
    dialog.value = { ...dialog.value, open: false }
    const resolve = pending
    pending = null
    resolve?.(payload)
  }

  // 提交侧的「是否需要验证」判定与重试在 useCaptchaGate（首屏只有那一份），
  // 这里只负责配置、弹窗编排与结果回传。
  return { config, dialog, load, prompt, settle }
}
