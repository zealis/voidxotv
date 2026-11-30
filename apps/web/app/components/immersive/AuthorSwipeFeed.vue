<script setup lang="ts">
// 作者作品连播：详情页带 ?author=<夜街号> 时用它替换单条渲染，
// 上下滑动只在当前作者的作品之间切换（同一位作者、同一套播放器）。
// 滑动 / 播放机制与首页沉浸流（pages/index.vue）同口径：
//   - scroll-snap + IntersectionObserver 决定当前条目，滚轮 / 触摸 / ↑↓ 共用同一条路径；
//   - 切条瞬间先锁底栏（beginSwitch），避免中间态旧视频 pause() 让底栏露一下；
//   - 单例 <video> 在切条时移动到当前条目的 .media-slot，预载窗口由 useImmersivePlayer 管理。
// 改这里的切条 / 收起逻辑时，请同步 pages/index.vue（反之亦然）。
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { FeedItem } from '~/composables/useFeed'
import type { MediaWindow } from '~/composables/useImmersivePlayer'
import { ApiError, errorMessage } from '~/composables/useApi'
import { mergeDetailTags } from '~/composables/useFeed'
import { AsyncGuard } from '~/utils/asyncGuard'

const props = defineProps<{
  /** 已排好序的作者视频列表（含当前条目）。 */
  items: FeedItem[]
  /** 进入时的条目下标（点进来的那一条）。 */
  startIndex: number
  /** 作者连播分页：当前作者 handle 与下一页游标。 */
  authorHandle: string
  nextCursor: number | string | null
}>()

const { api } = useApi()
const { detail, creator, following, follow, avatar, caption, formatCount } = useFeed()
const { state, applyServer, setFollowing, toggleLike, toggleFavorite } = useInteractions()
const { open: openAuthDialog } = useAuthDialog()
const { preferences, load: loadPreferences } = usePreferences()
// 列表只带签名摘要，预载窗口内的 HLS 条目要补一次详情才能拿到 master playlist。
const player = useImmersivePlayer({
  resolveMedia: async (item) => (await detail(item.slug)).media,
})

const feed = ref<FeedItem[]>([...props.items])
const nextCursor = ref<number | string | null>(props.nextCursor)
const loadingMore = ref(false)
watch(() => props.nextCursor, (value) => { nextCursor.value = value })
const current = ref(Math.min(Math.max(props.startIndex, 0), Math.max(props.items.length - 1, 0)))
const currentItem = computed<FeedItem | null>(() => feed.value[current.value] || null)
const reporter = useProgressReporter(player, () => (currentItem.value ? { id: currentItem.value.id, type: currentItem.value.type } : null))

const scroller = ref<HTMLElement | null>(null)
const sheetOpen = ref(false)
const reportOpen = ref(false)
const expanded = ref(false)
const toast = ref('')
const watchlisted = ref(false)
const imageNavPinned = ref(false)
const switching = ref(false)
const chromeCollapsed = ref(true)
let observer: IntersectionObserver | null = null
let activation = 0
const lifecycle = new AsyncGuard()
let switchTimer: ReturnType<typeof setTimeout> | null = null
let chromeTimer: ReturnType<typeof setTimeout> | null = null
let toastTimer: ReturnType<typeof setTimeout> | null = null

function notify(message: string) {
  toast.value = message
  if (toastTimer) clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { toast.value = '' }, 2400)
}

// 评论抽屉回传服务端口径的总数，写回当前条目供操作栏角标使用。
function onCommentCount(total: number) {
  if (currentItem.value) currentItem.value.stats.comments = total
}

// 普通标签 = 库里 content_tags + 简介里的 #话题，去重后最多 8 个（与详情页同口径）。
function detailTags(item: FeedItem): string[] {
  return mergeDetailTags(item.tags || [], item.description || '')
}

// 底栏收起：视频跟随播放，图片默认收起（本组件只收视频，保留分支与首页同口径）。
const rawCollapsed = computed(() => {
  const item = currentItem.value
  if (!item) return chromeCollapsed.value
  if (item.unlocked === false) return true
  if (item.type === 'image') return !imageNavPinned.value
  if (switching.value || !player.state.ready) return true
  return player.state.playing
})
watch(rawCollapsed, (next) => {
  if (chromeTimer) clearTimeout(chromeTimer)
  if (next) {
    chromeCollapsed.value = true
    return
  }
  chromeTimer = setTimeout(() => { chromeCollapsed.value = false }, 120)
})

// 从「开始滚动」就锁住底栏，而不是等 observer 把 current 更新完。
function beginSwitch() {
  switching.value = true
  if (switchTimer) clearTimeout(switchTimer)
  switchTimer = setTimeout(() => { switching.value = false }, 3000)
}

watch(current, () => {
  imageNavPinned.value = false
  beginSwitch()
}, { flush: 'sync' })

watch([() => player.state.ready, () => player.state.failed], ([ready, failed]) => {
  if (!ready && !failed) return
  switching.value = false
  if (switchTimer) clearTimeout(switchTimer)
})

function mediaWindow(): MediaWindow {
  const conn = (navigator as Navigator & {
    connection?: { saveData?: boolean; effectiveType?: string }
  }).connection
  if (conn?.saveData) return { forward: 0, backward: 1 }
  const type = conn?.effectiveType || ''
  if (type.includes('2g')) return { forward: 0, backward: 1 }
  if (type.includes('3g')) return { forward: 1, backward: 2 }
  return { forward: 3, backward: 5 }
}

function preloadNeighbours() {
  if (!import.meta.client) return
  const { forward, backward } = mediaWindow()
  const ahead = Math.min(forward, 2)
  const behind = Math.min(backward, 2)
  for (let i = current.value - behind; i <= current.value + ahead; i += 1) {
    if (i === current.value) continue
    const url = feed.value[i]?.media.poster_url
    if (!url) continue
    const image = new Image()
    image.src = url
  }
}

async function loadWatchlisted(item: FeedItem, ticket: number) {
  watchlisted.value = false
  if (item.type !== 'video') return
  try {
    const data = await api<{ saved: boolean }>(`/api/v1/contents/${item.id}/watchlist`)
    if (ticket !== activation) return
    watchlisted.value = data.saved
  } catch { /* 游客态：保持未加入，点击时会唤起登录弹窗 */ }
}

async function activateCurrent() {
  const item = feed.value[current.value]
  if (!item) return
  const ticket = ++activation
  expanded.value = false
  player.pause()
  // 列表只带签名摘要；当前条目再取一次详情以拿到重写后的 HLS 播放列表。
  try {
    const full = await detail(item.slug)
    if (ticket !== activation) return
    Object.assign(item, full)
  } catch {
    if (ticket !== activation) return
  }

  const active = feed.value[current.value]
  if (!active || ticket !== activation) return
  if (active.unlocked === false) {
    player.pause()
    return
  }
  const root = scroller.value
  const slot = root?.querySelector<HTMLElement>(`[data-feed-index="${current.value}"] .media-slot`)
  player.attach(slot || null)
  await player.load(active)
  if (!lifecycle.isActive() || ticket !== activation) return
  void loadWatchlisted(active, ticket)
  player.prepare(feed.value, current.value, mediaWindow())
  preloadNeighbours()
  if (current.value >= feed.value.length - 3) void loadMore()
}

async function onUnlocked(entry: FeedItem) {
  const index = feed.value.findIndex((item) => item.id === entry.id)
  if (index < 0) return
  Object.assign(feed.value[index]!, entry)
  if (index !== current.value) return
  const root = scroller.value
  const slot = root?.querySelector<HTMLElement>(`[data-feed-index="${current.value}"] .media-slot`)
  player.attach(slot || null)
  await player.load(entry)
}

function observeFeedItems() {
  const root = scroller.value
  if (!root || !observer) return
  root.querySelectorAll('[data-feed-index]').forEach((element) => observer?.observe(element))
}

async function loadMore() {
  if (loadingMore.value || nextCursor.value === null || !props.authorHandle || !lifecycle.isActive()) return
  loadingMore.value = true
  const handle = props.authorHandle
  let emptyPages = 0
  try {
    while (nextCursor.value !== null && lifecycle.isActive() && props.authorHandle === handle) {
      const data = await creator(handle, nextCursor.value, 24)
      if (!lifecycle.isActive() || props.authorHandle !== handle) return
      nextCursor.value = data.next_cursor
      const seen = new Set(feed.value.map((item) => item.id))
      const fresh = data.items.filter((item) => !seen.has(item.id))
      if (fresh.length > 0) {
        feed.value.push(...fresh)
        emptyPages = 0
        await nextTick()
        observeFeedItems()
      } else {
        emptyPages += 1
        if (emptyPages >= 3) break
      }
    }
  } catch { /* 分页失败保留当前列表，下次接近末尾再重试 */ }
  finally {
    if (lifecycle.isActive()) loadingMore.value = false
  }
}

function setupObserver() {
  const root = scroller.value
  if (!root || observer) return
  observer = new IntersectionObserver((entries) => {
    let best: { index: number; ratio: number } | null = null
    for (const entry of entries) {
      const index = Number((entry.target as HTMLElement).dataset.feedIndex)
      if (!best || entry.intersectionRatio > best.ratio) best = { index, ratio: entry.intersectionRatio }
    }
    if (!best) return
    if (best.ratio >= 0.9 && best.index !== current.value) {
      current.value = best.index
      void activateCurrent()
    } else if (best.ratio < 0.9) {
      beginSwitch()
      player.pause()
    }
  }, { root, threshold: [0, 0.5, 0.75, 0.9, 1] })
  observeFeedItems()
}

// 方向键只负责把滚动位置推到目标条目，激活 / 预载 / 底栏收起都交给 observer。
function go(index: number) {
  const root = scroller.value
  if (!root) return
  const target = Math.min(Math.max(index, 0), feed.value.length - 1)
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  root.scrollTo({ top: target * root.clientHeight, behavior: reduced ? 'auto' : 'smooth' })
}

function onKeydown(event: KeyboardEvent) {
  const target = event.target as HTMLElement | null
  if (target?.matches('input, textarea, [contenteditable="true"]')) return
  if (sheetOpen.value) return
  if (handlePlayerArrowKeys(event, player)) return
  switch (event.key) {
    case 'ArrowDown': event.preventDefault(); go(current.value + 1); break
    case 'ArrowUp': event.preventDefault(); go(current.value - 1); break
    case ' ': event.preventDefault(); void player.toggle(); break
    case 'm': case 'M': player.setMuted(!player.state.muted); break
    case 'f': case 'F': void player.toggleFullscreen(); break
  }
}

function onVisibility() {
  if (document.hidden) player.pause()
}

async function onShare(item: FeedItem) {
  // 带上作者范围：对方打开也能在同一位作者的作品里上下滑。
  const path = `/${item.type}/${item.slug}?author=${encodeURIComponent(item.author.handle)}`
  try {
    await navigator.clipboard.writeText(`${location.origin}${path}`)
    notify('深链接已复制')
  } catch {
    notify(`分享链接：${path}`)
  }
}

// 关注以服务端为准：登录后按 /me/following 覆盖本地缓存。
async function hydrateFollows() {
  try {
    const handles = new Set(await following())
    for (const entry of feed.value) setFollowing(entry.slug, handles.has(entry.author.handle))
  } catch {
    // 游客或接口暂时不可用：保留本地状态，不阻塞播放。
  }
}

async function onFollow(item: FeedItem) {
  const next = !state(item.slug).following
  try {
    const result = await follow(item.author.handle, next)
    for (const entry of feed.value) {
      if (entry.author.handle === item.author.handle) setFollowing(entry.slug, result.following)
    }
    notify(result.following ? `已关注 @${item.author.handle}` : `已取消关注 @${item.author.handle}`)
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      openAuthDialog('login', { reason: '登录后即可关注作者' })
      return
    }
    notify(errorMessage(error))
  }
}

async function onLike(item: FeedItem) {
  try {
    const liked = await toggleLike(item.slug, item.id)
    item.stats.likes = Math.max(0, item.stats.likes + (liked ? 1 : -1))
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      openAuthDialog('login', { reason: '登录后即可点赞' })
      return
    }
    notify(errorMessage(error))
  }
}

async function onFavorite(item: FeedItem) {
  try {
    const favorited = await toggleFavorite(item.slug, item.id)
    item.stats.favorites = Math.max(0, item.stats.favorites + (favorited ? 1 : -1))
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      openAuthDialog('login', { reason: '登录后即可收藏' })
      return
    }
    notify(errorMessage(error))
  }
}

async function onWatchLater(item: FeedItem) {
  try {
    const data = await api<{ saved: boolean }>(`/api/v1/contents/${item.id}/watchlist`, { method: 'POST' })
    watchlisted.value = data.saved
    notify(data.saved ? '已放入晚点再看' : '已从晚点再看移除')
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      openAuthDialog('login', { reason: '登录后即可把视频放进晚点再看' })
      return
    }
    notify(errorMessage(error))
  }
}

function onReported() {
  notify('举报已提交，处置结果会发到消息')
}

onMounted(async () => {
  const mountTicket = lifecycle.begin()
  window.addEventListener('keydown', onKeydown)
  document.addEventListener('visibilitychange', onVisibility)
  await loadPreferences()
  if (!lifecycle.isCurrent(mountTicket)) return
  player.setAutoplay(preferences.value.autoplay)
  // 先把滚动位置放到点进来的那条，再挂 observer，避免初始一帧被判定成第 0 条。
  const root = scroller.value
  if (root && current.value > 0) root.scrollTop = current.value * root.clientHeight
  await nextTick()
  if (!lifecycle.isCurrent(mountTicket)) return
  for (const entry of feed.value) applyServer(entry.slug, !!entry.liked, !!entry.favorited)
  setupObserver()
  await activateCurrent()
  if (!lifecycle.isCurrent(mountTicket)) return
  reporter.start()
  void hydrateFollows()
})

onBeforeUnmount(() => {
  lifecycle.dispose()
  activation += 1
  observer?.disconnect()
  observer = null
  if (switchTimer) clearTimeout(switchTimer)
  if (chromeTimer) clearTimeout(chromeTimer)
  if (toastTimer) clearTimeout(toastTimer)
  reporter.stop()
  player.destroy()
  window.removeEventListener('keydown', onKeydown)
  document.removeEventListener('visibilitychange', onVisibility)
})
</script>

<template>
  <div class="feed-root" data-surface="immersive">
    <ChromeBars :show-nav="true" :collapsed="chromeCollapsed" :back="true" :show-channels="false" />

    <div ref="scroller" class="scroller" :inert="sheetOpen || undefined">
      <div
        v-for="(item, index) in feed" :key="item.id"
        class="snap" :data-feed-index="index"
      >
        <ImmersiveItem
          v-if="Math.abs(index - current) <= 1"
          :item="item" :active="index === current" :avatar="avatar(item)"
          :liked="state(item.slug).liked" :favorited="state(item.slug).favorited"
          :following="state(item.slug).following"
          :counts="item.stats" :label="formatCount" :player="player.state"
          :caption="caption(item.description)" :tags="detailTags(item)"
          :declarations="item.declarations || []"
          :expanded="expanded" :watchlisted="watchlisted"
          :nav-hidden="chromeCollapsed"
          @toggle="player.toggle()" @like="onLike(item)"
          @comment="sheetOpen = true" @favorite="onFavorite(item)"
          @share="onShare(item)" @follow="onFollow(item)" @report="reportOpen = true"
          @watch-later="onWatchLater(item)"
          @expand="expanded = !expanded" @mute-toggle="player.setMuted(!player.state.muted)"
          @seek="player.seekRatio($event)"
          @rate="player.setRate($event)" @level="player.setLevel($event)"
          @volume="player.setVolume($event)"
          @pip="player.requestPiP()" @fullscreen="player.toggleFullscreen()"
          @notice="notify($event)"
          @retry="currentItem && player.load(currentItem)"
          @unlocked="onUnlocked"
        />
        <div v-else class="placeholder">
          <img v-if="item.media.poster_url" :src="item.media.poster_url" alt="" loading="lazy" />
        </div>
      </div>
    </div>

    <CommentSheet
      :open="sheetOpen" :content-id="currentItem?.id ?? 0" :count="currentItem?.stats.comments ?? 0"
      @close="sheetOpen = false"
      @count-change="onCommentCount"
    />

    <ReportDialog
      :open="reportOpen" :content-id="currentItem?.id ?? 0"
      :content-title="currentItem?.title || ''"
      :dead-video="currentItem?.origin === 'external_direct'"
      @close="reportOpen = false"
      @reported="onReported"
    />

    <div v-if="toast" class="toast vp-glass vp-glass-compact" role="status">{{ toast }}</div>
  </div>
</template>

<style scoped>
.feed-root { position: relative; height: 100dvh; overflow: hidden; background: var(--vp-im-bg); }
.scroller {
  height: 100dvh;
  overflow-y: auto;
  scroll-snap-type: y mandatory;
  scrollbar-width: none;
  overscroll-behavior-y: contain;
}
.scroller::-webkit-scrollbar { display: none; }
.snap { height: 100dvh; scroll-snap-align: start; }
.placeholder { height: 100%; display: grid; place-items: center; background: var(--vp-im-bg); }
.placeholder img { max-width: 100%; max-height: 100%; object-fit: contain; opacity: 0.5; }
.toast {
  position: fixed;
  left: 50%;
  /* 让开播放控制条（68–118），提示不要盖住弹幕输入框。 */
  bottom: calc(132px + env(safe-area-inset-bottom));
  transform: translateX(-50%);
  z-index: var(--vp-im-z-toast);
  padding: 10px 18px;
  border-radius: 999px;
  font-size: 12px;
  white-space: nowrap;
}
</style>
