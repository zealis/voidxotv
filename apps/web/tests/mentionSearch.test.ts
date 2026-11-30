import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMentionSearch } from '../app/utils/mentionSearch'

function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => { resolve = done })
  return { promise, resolve }
}

afterEach(() => {
  vi.useRealTimers()
})

describe('createMentionSearch', () => {
  it('200ms 防抖，只请求最后一次 query', async () => {
    vi.useFakeTimers()
    const fetchItems = vi.fn().mockResolvedValue([])
    const onResult = vi.fn()
    const search = createMentionSearch(fetchItems)

    search('first', onResult)
    search('second', onResult)
    await vi.advanceTimersByTimeAsync(199)
    expect(fetchItems).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1)

    expect(fetchItems).toHaveBeenCalledTimes(1)
    expect(fetchItems).toHaveBeenCalledWith('second')
  })

  it('旧响应不能覆盖新 query 的结果', async () => {
    vi.useFakeTimers()
    const first = deferred<never[]>()
    const second = deferred<never[]>()
    const fetchItems = vi.fn()
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise)
    const onResult = vi.fn()
    const search = createMentionSearch(fetchItems)

    search('first', onResult)
    await vi.advanceTimersByTimeAsync(200)
    search('second', onResult)
    await vi.advanceTimersByTimeAsync(200)
    second.resolve([])
    await Promise.resolve()
    first.resolve([])
    await Promise.resolve()

    expect(onResult).toHaveBeenCalledTimes(1)
    expect(onResult).toHaveBeenCalledWith([], 'second')
  })

  it('取消后忽略迟到响应', async () => {
    vi.useFakeTimers()
    const pending = deferred<never[]>()
    const fetchItems = vi.fn().mockReturnValue(pending.promise)
    const onResult = vi.fn()
    const search = createMentionSearch(fetchItems)

    search('first', onResult)
    await vi.advanceTimersByTimeAsync(200)
    search.cancel()
    pending.resolve([])
    await Promise.resolve()

    expect(onResult).not.toHaveBeenCalled()
  })
})
