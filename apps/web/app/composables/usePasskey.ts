// 通行密钥前端流程：begin 拿 challenge → 浏览器生物验证 → finish 校验。
// 所有密钥材料只留在 authenticator 与服务端，前端不持有私钥。
import type { CaptchaPayload } from '~/composables/useCaptcha'
import {
  passkeySupported, prepareCreation, prepareRequest, serializeCredential,
} from '~/utils/passkey'

export interface PasskeyOption {
  challenge_token: string
  public_key: Record<string, any>
}

// 本地开发的站点地址是 127.0.0.1，但 WebAuthn 的 RPID 只能是域名，
// 从 IP 页面发起的验证一定失败。跳到同一端口的 localhost 再来。
function ensureWebAuthnOrigin() {
  if (typeof window === 'undefined') return
  const host = window.location.hostname
  if (host !== '127.0.0.1' && host !== '[::1]') return
  const target = `http://localhost:${window.location.port}${window.location.pathname}`
  window.location.replace(target)
  throw new Error('正在切换到 localhost，请再点一次')
}

// 浏览器抛出的 DOMException 名字对排障有用、对用户没用，换成能照着做的提示。
function friendlyWebAuthnError(error: unknown): Error {
  const name = (error as DOMException)?.name
  if (name === 'NotAllowedError') return new Error('已取消验证，或这台设备没有可用的通行密钥')
  if (name === 'SecurityError') return new Error('当前页面无法使用通行密钥，请从 localhost 打开')
  if (name === 'NotSupportedError') return new Error('当前设备不支持通行密钥')
  return error instanceof Error ? error : new Error('通行密钥验证失败')
}

async function createCredential(options: PasskeyOption): Promise<PublicKeyCredential> {
  ensureWebAuthnOrigin()
  try {
    const creationOptions = prepareCreation({ publicKey: options.public_key })
    const credential = await navigator.credentials.create(creationOptions) as PublicKeyCredential | null
    if (!credential) throw new Error('未完成设备验证')
    return credential
  } catch (error) {
    throw friendlyWebAuthnError(error)
  }
}

async function requestCredential(options: PasskeyOption): Promise<PublicKeyCredential> {
  ensureWebAuthnOrigin()
  try {
    const requestOptions = prepareRequest({ publicKey: options.public_key })
    const credential = await navigator.credentials.get(requestOptions) as PublicKeyCredential | null
    if (!credential) throw new Error('未完成设备验证')
    return credential
  } catch (error) {
    throw friendlyWebAuthnError(error)
  }
}

export function usePasskey() {
  const { api } = useApi()

  async function register(): Promise<{ id: number; name: string }> {
    if (!passkeySupported()) throw new Error('当前浏览器不支持通行密钥')
    const options = await api<PasskeyOption>('/api/v1/auth/passkey/register/begin', {
      method: 'POST',
    })
    // 先在点击手势里完成设备验证，再补一次身份确认，最后才落库。
    const credential = await createCredential(options)
    const stepUpToken = await useStepUp().ensure('user', '添加通行密钥前需要确认身份')
    if (!stepUpToken) throw new Error('已取消身份确认')
    const result = await api<{ passkey: { id: number; name: string } }>(
      '/api/v1/auth/passkey/register/finish', {
        method: 'POST', stepUpToken,
        body: { token: options.challenge_token, response: serializeCredential(credential) },
      })
    return result.passkey
  }

  async function login(payload?: CaptchaPayload): Promise<{ id: number; handle: string; role: string }> {
    if (!passkeySupported()) throw new Error('当前浏览器不支持通行密钥')
    const options = await api<PasskeyOption>('/api/v1/auth/passkey/login/begin', {
      method: 'POST', csrf: false,
      // 启用人机验证后 begin 需要先出示凭证；未启用时后端忽略这个字段。
      body: payload ? { captcha: payload } : undefined,
    })
    const credential = await requestCredential(options)
    return await api('/api/v1/auth/passkey/login/finish', {
      method: 'POST', csrf: false,
      body: { token: options.challenge_token, response: serializeCredential(credential) },
    })
  }

  async function stepUp(): Promise<{ token: string; expires_in: number }> {
    if (!passkeySupported()) throw new Error('当前浏览器不支持通行密钥')
    const options = await api<PasskeyOption>('/api/v1/auth/passkey/step-up/begin', {
      method: 'POST',
    })
    const credential = await requestCredential(options)
    return await api('/api/v1/auth/passkey/step-up/finish', {
      method: 'POST',
      body: { token: options.challenge_token, response: serializeCredential(credential) },
    })
  }

  // 登录页用它决定是否展示「使用通行密钥登录」：站点没有凭证时不显示入口。
  async function available(): Promise<boolean> {
    try {
      const data = await api<{ registered?: boolean }>('/api/v1/auth/passkey/available', { csrf: false })
      return !!data?.registered
    } catch { return false }
  }

  return { supported: passkeySupported(), available, register, login, stepUp }
}

// 后台账号：同样的浏览器流程，接口与 CSRF 走 useAdminApi 的独立会话。
export function useAdminPasskey() {
  const { request, loadSession } = useAdminApi()

  async function register(): Promise<{ id: number; name: string }> {
    if (!passkeySupported()) throw new Error('当前浏览器不支持通行密钥')
    const options = await request<PasskeyOption>('/api/v1/admin/auth/passkey/register/begin', {
      method: 'POST', csrf: true,
    })
    const credential = await createCredential(options)
    const stepUpToken = await useStepUp().ensure('admin', '添加通行密钥前需要确认身份')
    if (!stepUpToken) throw new Error('已取消身份确认')
    const result = await request<{ passkey: { id: number; name: string } }>(
      '/api/v1/admin/auth/passkey/register/finish', {
        method: 'POST', csrf: true, stepUpToken,
        body: { token: options.challenge_token, response: serializeCredential(credential) },
      })
    return result.passkey
  }

  async function login(): Promise<void> {
    if (!passkeySupported()) throw new Error('当前浏览器不支持通行密钥')
    const options = await request<PasskeyOption>('/api/v1/admin/auth/passkey/login/begin', {
      method: 'POST',
    })
    const credential = await requestCredential(options)
    await request('/api/v1/admin/auth/passkey/login/finish', {
      method: 'POST',
      body: { token: options.challenge_token, response: serializeCredential(credential) },
    })
    // 密码登录会在 login() 里写 session，通行密钥这一步只是发请求；
    // 不刷新会话的话页面会停在登录页，用户看到的就是「点了没反应」。
    await loadSession()
  }

  async function available(): Promise<boolean> {
    try {
      const data = await request<{ registered?: boolean }>('/api/v1/admin/auth/passkey/available')
      return !!data?.registered
    } catch { return false }
  }

  async function stepUp(): Promise<{ token: string; expires_in: number }> {
    if (!passkeySupported()) throw new Error('当前浏览器不支持通行密钥')
    const options = await request<PasskeyOption>('/api/v1/admin/auth/passkey/step-up/begin', {
      method: 'POST', csrf: true,
    })
    const credential = await requestCredential(options)
    return await request('/api/v1/admin/auth/passkey/step-up/finish', {
      method: 'POST', csrf: true,
      body: { token: options.challenge_token, response: serializeCredential(credential) },
    })
  }

  return { supported: passkeySupported(), available, register, login, stepUp }
}
