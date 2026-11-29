import { afterEach, describe, expect, it, vi } from 'vitest'
import { copyText } from '../app/utils/clipboard'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('copyText', () => {
  it('优先使用 Clipboard API', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })

    await expect(copyText('协议全文')).resolves.toBe(true)
    expect(writeText).toHaveBeenCalledWith('协议全文')
  })

  it('Clipboard API 被拒绝时使用兼容复制', async () => {
    const writeText = vi.fn().mockRejectedValue(new Error('denied'))
    const textarea = {
      value: '',
      style: {},
      setAttribute: vi.fn(),
      select: vi.fn(),
      remove: vi.fn(),
    }
    const appendChild = vi.fn()
    const execCommand = vi.fn().mockReturnValue(true)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    vi.stubGlobal('document', {
      createElement: vi.fn().mockReturnValue(textarea),
      body: { appendChild },
      execCommand,
    })

    await expect(copyText('协议全文')).resolves.toBe(true)
    expect(textarea.value).toBe('协议全文')
    expect(execCommand).toHaveBeenCalledWith('copy')
    expect(textarea.remove).toHaveBeenCalledOnce()
  })

  it('两种复制方式都失败时返回 false', async () => {
    const writeText = vi.fn().mockRejectedValue(new Error('denied'))
    const textarea = {
      value: '',
      style: {},
      setAttribute: vi.fn(),
      select: vi.fn(),
      remove: vi.fn(),
    }
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    vi.stubGlobal('document', {
      createElement: vi.fn().mockReturnValue(textarea),
      body: { appendChild: vi.fn() },
      execCommand: vi.fn().mockReturnValue(false),
    })

    await expect(copyText('协议全文')).resolves.toBe(false)
    expect(textarea.remove).toHaveBeenCalledOnce()
  })
})
