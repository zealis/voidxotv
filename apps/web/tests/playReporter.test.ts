import { describe, expect, it, vi } from 'vitest'
import { createPlayReporter } from '../app/utils/playReporter'

describe('createPlayReporter', () => {
  it('同一作品只上报一次', () => {
    const send = vi.fn().mockResolvedValue(undefined)
    const report = createPlayReporter(send)

    report(10)
    report(10)

    expect(send).toHaveBeenCalledTimes(1)
    expect(send).toHaveBeenCalledWith(10)
  })

  it('不同作品分别上报', () => {
    const send = vi.fn().mockResolvedValue(undefined)
    const report = createPlayReporter(send)

    report(10)
    report(11)

    expect(send.mock.calls).toEqual([[10], [11]])
  })

  it('上报失败后允许下次播放重试', async () => {
    const send = vi.fn()
      .mockRejectedValueOnce(new Error('network'))
      .mockResolvedValueOnce(undefined)
    const report = createPlayReporter(send)

    report(10)
    await Promise.resolve()
    report(10)

    expect(send).toHaveBeenCalledTimes(2)
  })

  it('无效作品 ID 不上报', () => {
    const send = vi.fn().mockResolvedValue(undefined)
    const report = createPlayReporter(send)

    report(0)
    report(-1)
    report(1.5)

    expect(send).not.toHaveBeenCalled()
  })
})
