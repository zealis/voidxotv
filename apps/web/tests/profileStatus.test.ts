import { describe, expect, it } from 'vitest'
import { workBadge } from '../app/utils/profileStatus'

describe('workBadge', () => {
  it('置顶视频显示置顶徽章', () => {
    expect(workBadge({ publish_state: 'published', review_status: 'approved', type: 'video', pinned_at: '2026-11-29T10:00:00Z' }))
      .toEqual({ text: '置顶', tone: 'warn' })
  })

  it('已通过且媒体就绪时不显示徽章', () => {
    expect(workBadge({ publish_state: 'published', review_status: 'approved', type: 'video', media_status: 'ready' }))
      .toBeNull()
  })

  it('已通过但媒体处理中时显示处理状态', () => {
    expect(workBadge({ publish_state: 'published', review_status: 'approved', type: 'video', media_status: 'processing' }))
      .toEqual({ text: '处理中', tone: 'warn' })
  })

  it('待审核显示审核中', () => {
    expect(workBadge({ publish_state: 'published', review_status: 'pending', type: 'video' }))
      .toEqual({ text: '审核中', tone: 'warn' })
  })

  it('已下架继续显示下架状态', () => {
    expect(workBadge({ publish_state: 'deleted', review_status: 'taken_down', type: 'video' }))
      .toEqual({ text: '已下架', tone: 'warn' })
  })

  it('草稿和定时发布优先于审核状态', () => {
    expect(workBadge({ publish_state: 'draft', review_status: 'pending', type: 'video' }))
      .toEqual({ text: '草稿', tone: 'muted' })
    expect(workBadge({ publish_state: 'scheduled', review_status: 'approved', type: 'video' }))
      .toEqual({ text: '定时发布', tone: 'muted' })
  })
})
