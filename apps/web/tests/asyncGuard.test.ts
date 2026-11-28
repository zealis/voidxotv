import { describe, expect, it } from 'vitest'
import { AsyncGuard } from '../app/utils/asyncGuard'

describe('AsyncGuard', () => {
  it('只允许最新一次异步任务生效', () => {
    const guard = new AsyncGuard()
    const first = guard.begin()
    const second = guard.begin()
    expect(guard.isCurrent(first)).toBe(false)
    expect(guard.isCurrent(second)).toBe(true)
  })

  it('卸载后拒绝新任务并终止旧任务', () => {
    const guard = new AsyncGuard()
    const ticket = guard.begin()
    expect(guard.isActive()).toBe(true)
    guard.dispose()
    expect(guard.isActive()).toBe(false)
    expect(guard.isCurrent(ticket)).toBe(false)
    expect(guard.begin()).toBe(-1)
  })
})
