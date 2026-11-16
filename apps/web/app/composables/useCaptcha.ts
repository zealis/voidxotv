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
  function prompt(): Promise<CaptchaPayload | null> {
    if (!config.value.enabled) return Promise.resolve(null)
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

  function isRequired(error: unknown): boolean {
    return error instanceof ApiError && error.code === 'captcha_required'
  }

  /**
   * 包一次表单提交：只有服务端说要验证时才弹窗，通过后带结果重试一次。
   * `run` 必须是可以安全重放的（同一份输入再提交一次）。
   */
  async function submit<T>(run: (payload?: CaptchaPayload) => Promise<T>): Promise<T> {
    try {
      return await run()
    } catch (error) {
      if (!isRequired(error)) throw error
      const payload = await prompt()
      if (!payload) throw new Error('已取消安全验证')
      return await run(payload)
    }
  }

  return { config, dialog, load, prompt, settle, submit, isRequired }
}
