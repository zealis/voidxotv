// 沉浸流数据层：只消费公开 feed / 深链接接口，不接触私密内容。
export interface FeedAuthor {
  id: number
  handle: string
  // 默认昵称「用户 + 夜街号」：夜街号是纯数字，只显示 @340 认不出是谁。
  display_name?: string
  avatar_url?: string
}

export interface FeedMedia {
  mode: string
  poster_url?: string
  media_url?: string
  duration_ms: number
  signed: boolean
  expires_at?: string
  master_playlist?: string
  // 后端重写过的各变体播放清单（分片 URL 已带签名）。签名模式下必须用
  // Blob 喂给 hls.js：直接从存储拉变体会拿到相对分片引用，签名丢失 → 403。
  playlists?: Record<string, string>
  status: string
  // 可选 HEVC 源：仅在浏览器声明支持 hvc1 时使用，H.264 的 media_url 始终回退。
  hevc_url?: string
}

export interface FeedStats {
  likes: number
  comments: number
  favorites: number
  shares: number
}

export interface ContentLabel {
  slug: string
  name: string
  position: number
}

export interface FeedItem {
  id: number
  slug: string
  type: 'video' | 'image'
  title: string
  description: string
  author: FeedAuthor
  // 去中心化（external_direct）：仅这类作品下发，作者名旁展示图标并支持前往源站。
  origin?: 'uploaded' | 'external_direct' | 'external_imported'
  source_url?: string
  published_at?: string
  stats: FeedStats
  media: FeedMedia
  images: string[]
  // 仅搜索结果与分类列表下发，用于结果卡的语义标签。
  tags?: string[]
  // 固定自主声明；仅作品详情下发。
  declarations?: ContentLabel[]
  // 发布时添加的位置（§8）；仅详情下发。
  poi?: { name: string; address?: string }
  // 当前登录查看者自己的点赞 / 收藏标记（§6.2）：匿名响应省略，缺省视为未点亮。
  liked?: boolean
  favorited?: boolean
  // 付费权益：锁定时后端不会下发正片地址，只保留封面与价格。
  access_mode?: 'free' | 'cash' | 'coins'
  price_amount?: number
  currency?: 'cash' | 'coins'
  unlocked?: boolean
}

export interface FeedResponse {
  items: FeedItem[]
  // 不透明游标：规则排序为 "score:id"，按时间排序为整数 id，末页为 null。
  next_cursor: number | string | null
  count: number
}

export type ContentLabelHydration = 'idle' | 'loading' | 'ready' | 'error'

export function canWriteContentLabels(draftID: number | null, hydration: ContentLabelHydration): boolean {
  return draftID === null || hydration === 'ready'
}

export function contentLabelName(options: ContentLabel[], slug: string): string {
  if (!slug) return ''
  return options.find((item) => item.slug === slug)?.name || ''
}

export function contentLabelPatch(
  draftID: number | null,
  hydration: ContentLabelHydration,
  slug: string,
): { label_slug?: string } {
  return canWriteContentLabels(draftID, hydration) ? { label_slug: slug } : {}
}

export function mergeDetailTags(dbTags: string[], description: string): string[] {
  const candidates = [
    ...dbTags.map((tag) => `#${tag.trim().replace(/^#+/, '')}`),
    ...(description.match(/#[^\s#]+/g) || []),
  ]
  const seen = new Set<string>()
  const result: string[] = []
  for (const candidate of candidates) {
    if (!candidate || candidate === '#') continue
    if (seen.has(candidate)) continue
    seen.add(candidate)
    result.push(candidate)
    if (result.length === 8) break
  }
  return result
}

export function tagSearchPath(tag: string): string {
  const term = tag.trim().replace(/^#+/, '')
  return term ? `/search?q=${encodeURIComponent(term)}` : '/search'
}

export function useFeed() {
  const { api } = useApi()

  // channel=follow 是关注流：只出我关注作者的作品，未登录时后端返回 401。
  async function list(
    limit = 12, cursor: string | number = '', channel: 'recommend' | 'follow' = 'recommend',
  ): Promise<FeedResponse> {
    const suffix = cursor === '' ? '' : `&cursor=${encodeURIComponent(String(cursor))}`
    const scope = channel === 'follow' ? '&channel=follow' : ''
    return api<FeedResponse>(`/api/v1/feed?limit=${limit}${suffix}${scope}`)
  }

  // 关注关系：hydrate 用 handles，单条操作用 follow()。两者都要求登录。
  async function following(): Promise<string[]> {
    const data = await api<{ handles: string[] }>('/api/v1/me/following')
    return data.handles || []
  }

  async function follow(handle: string, value: boolean): Promise<{ following: boolean; follower_count: number }> {
    return api<{ following: boolean; follower_count: number }>(
      `/api/v1/creators/${encodeURIComponent(handle)}/follow`,
      { method: 'POST', body: { value } },
    )
  }

  async function followState(handle: string): Promise<{ following: boolean; follower_count: number }> {
    return api<{ following: boolean; follower_count: number }>(
      `/api/v1/creators/${encodeURIComponent(handle)}/follow`,
    )
  }

  async function detail(slug: string): Promise<FeedItem> {
    return api<FeedItem>(`/api/v1/feed/${encodeURIComponent(slug)}`)
  }

  async function creator(handle: string, cursor: number | string = '', limit = 24): Promise<{
    profile: { handle: string }
    items: FeedItem[]
    next_cursor: number | string | null
  }> {
    const params = new URLSearchParams({ limit: String(limit) })
    if (cursor !== '') params.set('cursor', String(cursor))
    return api(`/api/v1/creators/${encodeURIComponent(handle)}?${params.toString()}`)
  }

  // 头像：只认用户自己上传 / 注册时生成的那一张。没有就返回空串，
  // 由 ActionRail 等组件回退到「昵称首字」占位——不再借用 /demo 演示照片，
  // 否则同一个用户会在视频页显示陌生人脸、在个人主页显示首字。
  function avatar(item: FeedItem): string {
    return item.author.avatar_url || ''
  }

  function tags(text: string): string[] {
    return (text.match(/#[^\s#]+/g) || []).slice(0, 4)
  }

  function caption(text: string): string {
    return text.replace(/#[^\s#]+/g, '').replace(/\s+/g, ' ').trim()
  }

  function title(item: FeedItem): string {
    return item.title || caption(item.description).slice(0, 18) || '未命名作品'
  }

  function formatCount(value: number): string {
    if (value >= 10000) return `${(value / 10000).toFixed(1)}万`
    if (value >= 1000) return `${(value / 1000).toFixed(1)}k`
    return String(value)
  }

  return { list, detail, creator, following, follow, followState, avatar, tags, caption, title, formatCount }
}
