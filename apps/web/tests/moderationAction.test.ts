import { describe, expect, it } from 'vitest'
import { moderationAction } from '../app/utils/moderationAction'

describe('moderationAction', () => {
  it('本人内容只能删除', () => {
    expect(moderationAction(7, 7, 10)).toBe('delete')
  })

  it('他人内容只能举报', () => {
    expect(moderationAction(7, 8, 10)).toBe('report')
  })

  it('游客只能举报', () => {
    expect(moderationAction(0, 8, 10)).toBe('report')
  })

  it('待发送内容不显示操作', () => {
    expect(moderationAction(7, 7, -1)).toBeNull()
  })
})
