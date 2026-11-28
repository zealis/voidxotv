import { beforeAll, describe, expect, it, vi } from 'vitest'

let buildCSP: () => string

beforeAll(async () => {
  vi.stubGlobal('defineNitroPlugin', (plugin: unknown) => plugin)
  ;({ buildCSP } = await import('../server/plugins/security-headers'))
})

describe('buildCSP', () => {
  it('始终包含人机验证域名，避免共享缓存返回过期 CSP', () => {
    const csp = buildCSP()
    expect(csp).toContain('https://challenges.cloudflare.com')
    expect(csp).toContain('https://js.hcaptcha.com')
    expect(csp).toContain('https://static.geetest.com')
  })
})
