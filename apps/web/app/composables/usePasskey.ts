// 通行密钥前端流程：begin 拿 challenge → 浏览器生物验证 → finish 校验。
// 所有密钥材料只留在 authenticator 与服务端，前端不持有私钥。
import {
  passkeySupported, prepareCreation, prepareRequest, serializeCredential,
} from '~/utils/passkey'

export interface PasskeyOption {
  challenge_token: string
  public_key: Record<string, any>
}

export function usePasskey() {
  const { api } = useApi()

  async function register(): Promise<{ id: number; name: string }> {
    if (!passkeySupported()) throw new Error('当前浏览器不支持通行密钥')
    const options = await api<PasskeyOption>('/api/v1/auth/passkey/register/begin', {
      method: 'POST',
    })
    const credential = await navigator.credentials.create(prepareCreation({ publicKey: options.public_key }))
    if (!credential) throw new Error('未完成设备验证')
    const result = await api<{ passkey: { id: number; name: string } }>(
      '/api/v1/auth/passkey/register/finish', {
        method: 'POST',
        body: { token: options.challenge_token, response: serializeCredential(credential as PublicKeyCredential) },
      })
    return result.passkey
  }

  async function login(): Promise<{ id: number; handle: string; role: string }> {
    if (!passkeySupported()) throw new Error('当前浏览器不支持通行密钥')
    const options = await api<PasskeyOption>('/api/v1/auth/passkey/login/begin', {
      method: 'POST', csrf: false,
    })
    const credential = await navigator.credentials.get(prepareRequest({ publicKey: options.public_key }))
    if (!credential) throw new Error('未完成设备验证')
    return await api('/api/v1/auth/passkey/login/finish', {
      method: 'POST', csrf: false,
      body: { token: options.challenge_token, response: serializeCredential(credential as PublicKeyCredential) },
    })
  }

  async function stepUp(): Promise<{ token: string; expires_in: number }> {
    if (!passkeySupported()) throw new Error('当前浏览器不支持通行密钥')
    const options = await api<PasskeyOption>('/api/v1/auth/passkey/step-up/begin', {
      method: 'POST',
    })
    const credential = await navigator.credentials.get(prepareRequest({ publicKey: options.public_key }))
    if (!credential) throw new Error('未完成设备验证')
    return await api('/api/v1/auth/passkey/step-up/finish', {
      method: 'POST',
      body: { token: options.challenge_token, response: serializeCredential(credential as PublicKeyCredential) },
    })
  }

  return { supported: passkeySupported(), register, login, stepUp }
}
