export interface WorkBadgeInput {
  publish_state: string
  review_status: string
  type: 'video' | 'image'
  media_status?: string
  pinned_at?: string
}

export interface WorkBadge {
  text: string
  tone: 'warn' | 'ok' | 'muted'
}

export function workBadge(item: WorkBadgeInput): WorkBadge | null {
  if (item.pinned_at) return { text: '置顶', tone: 'warn' }
  if (item.publish_state === 'draft') return { text: '草稿', tone: 'muted' }
  if (item.publish_state === 'scheduled') return { text: '定时发布', tone: 'muted' }
  if (item.review_status === 'pending') return { text: '审核中', tone: 'warn' }
  if (item.review_status === 'rejected') return { text: '已驳回', tone: 'warn' }
  if (item.review_status === 'taken_down') return { text: '已下架', tone: 'warn' }
  if (item.review_status === 'limited') return { text: '已限流', tone: 'warn' }
  if (item.type === 'video') {
    if (item.media_status === 'processing') return { text: '处理中', tone: 'warn' }
    if (item.media_status === 'failed' || item.media_status === 'none') return { text: '处理失败', tone: 'warn' }
  }
  return null
}
