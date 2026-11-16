// WebAuthn 浏览器侧工具：服务端下发的是 JSON（base64url 字符串），
// navigator.credentials.* 要 ArrayBuffer，回传时再转回 base64url。
// 只在客户端调用，SSR 阶段不触碰 window / atob。

function toBytes(value: string): Uint8Array {
  const base64 = value.replace(/-/g, '+').replace(/_/g, '/')
  const padded = base64 + '='.repeat((4 - (base64.length % 4)) % 4)
  const binary = atob(padded)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i)
  return bytes
}

function toB64u(value: ArrayBuffer | Uint8Array): string {
  const bytes = value instanceof Uint8Array ? value : new Uint8Array(value)
  let binary = ''
  for (const byte of bytes) binary += String.fromCharCode(byte)
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

type Json = Record<string, any>

export function passkeySupported(): boolean {
  return typeof window !== 'undefined'
    && !!window.PublicKeyCredential
    && !!navigator.credentials?.create
    && !!navigator.credentials?.get
}

export function prepareCreation(options: Json): CredentialCreationOptions {
  const publicKey = options.publicKey as Json
  publicKey.challenge = toBytes(publicKey.challenge)
  if (publicKey.user?.id) publicKey.user.id = toBytes(publicKey.user.id)
  publicKey.excludeCredentials = (publicKey.excludeCredentials || []).map((item: Json) => ({
    ...item, id: toBytes(item.id),
  }))
  return { publicKey } as CredentialCreationOptions
}

export function prepareRequest(options: Json): CredentialRequestOptions {
  const publicKey = options.publicKey as Json
  publicKey.challenge = toBytes(publicKey.challenge)
  publicKey.allowCredentials = (publicKey.allowCredentials || []).map((item: Json) => ({
    ...item, id: toBytes(item.id),
  }))
  return { publicKey } as CredentialRequestOptions
}

// PublicKeyCredential.toJSON() 在新浏览器可用，但显式序列化更可控：
// 认证器返回的 ArrayBuffer 必须转成服务端 parse 函数期待的 base64url 字符串。
export function serializeCredential(credential: PublicKeyCredential): Json {
  const response = credential.response as AuthenticatorAttestationResponse & AuthenticatorAssertionResponse
  const result: Json = {
    id: credential.id,
    rawId: toB64u(credential.rawId),
    type: credential.type,
    response: {
      clientDataJSON: toB64u(response.clientDataJSON),
    },
    clientExtensionResults: credential.getClientExtensionResults?.() || {},
  }
  if ('attestationObject' in response && response.attestationObject) {
    result.response.attestationObject = toB64u(response.attestationObject)
  }
  if ('authenticatorData' in response && response.authenticatorData) {
    result.response.authenticatorData = toB64u(response.authenticatorData)
  }
  if ('signature' in response && response.signature) {
    result.response.signature = toB64u(response.signature)
  }
  if ('userHandle' in response && response.userHandle) {
    result.response.userHandle = toB64u(response.userHandle)
  }
  if ('getTransports' in response && typeof response.getTransports === 'function') {
    result.transports = response.getTransports()
  }
  return result
}
