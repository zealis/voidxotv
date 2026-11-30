<script setup lang="ts">
// 单条沉浸内容：媒体槽（单例播放器由页面挂载）、边缘渐变遮罩、操作栏、信息层、
// 播放器悬浮控件。画面之上没有任何玻璃遮罩（UI 规范 §4.2 / §5.1）。
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { ContentLabel, FeedItem } from '~/composables/useFeed'
import { ApiError, errorMessage } from '~/composables/useApi'

interface PlayerView {
  playing: boolean
  muted: boolean
  loading: boolean
  failed: boolean
  ready: boolean
  currentTime: number
  duration: number
  message: string
  videoWidth: number
  videoHeight: number
  // 播放设置（§6.4 悬浮控件：倍速 / 清晰度 / 音量浮层）。
  rate: number
  volume: number
  levels: { index: number; label: string }[]
  level: number
}

const props = defineProps<{
  item: FeedItem
  active: boolean
  avatar: string
  liked: boolean
  favorited: boolean
  following: boolean
  expanded: boolean
  counts: { likes: number; comments: number; favorites: number; shares: number }
  label: (value: number) => string
  player: PlayerView
  caption: string
  tags: string[]
  /** 自主声明（单选口径：0 或 1 条）。作者「发布设置」里选的声明，由列表 / 详情接口下发。 */
  declarations?: ContentLabel[]
  /** 连播开关（沉浸流传入；详情页不传则隐藏连播/清屏按钮）。 */
  autoplay?: boolean
  /** 清屏开关（沉浸流传入；详情页不传则隐藏清屏按钮）。 */
  clearUi?: boolean
  /** 底栏是否收起：收起时控制条贴到屏幕底部，避免下方留一条空区。 */
  navHidden?: boolean
  /** 当前视频是否已放进「晚点再看」。 */
  watchlisted?: boolean
}>()

const emit = defineEmits<{
  toggle: []
  like: []
  comment: []
  favorite: []
  share: []
  follow: []
  watchLater: []
  report: []
  expand: []
  retry: []
  unlocked: [item: FeedItem]
  /** 切换静音：同一个键既取消静音也能重新静音。 */
  muteToggle: []
  seek: [ratio: number]
  rate: [value: number]
  level: [value: number]
  volume: [value: number]
  autoplayToggle: []
  clearToggle: []
  /** 图片浏览态点画面：唤出/收起底栏与控制条。 */
  toggleChrome: []
  qualityAuto: []
  pip: []
  danmakuToggle: []
  danmakuSend: [text: string]
  fullscreen: []
  /** 未实现条目的统一提示，由页面用 toast 呈现。 */
  notice: [text: string]
}>()

const flash = ref<'' | 'play' | 'pause' | 'like'>('')
// 沉浸流视频自适应（§5.1 全屏沉浸）：
//   双横屏（源与视口都是横屏）→ cover 裁两侧消除上下黑边（桌面横屏视口看
//   横屏源 contain 会留黑边，裁两侧 ≤20% 主体居中可接受）；
//   其余组合（手机竖屏看横屏源、桌面看竖屏源）→ contain 保留完整画面，
//   cover 会重裁（手机横屏源裁 ~70% / 桌面竖屏源裁上下过半），黑边可接受。
// SSR 阶段默认竖屏比例（产品主形态）。
const viewportRatio = ref(1.78)
// 弹幕已持久化到后端：挂载时按内容拉取，播放到对应时间点逐条触发，
// 视频 loop 回绕后重新播放，刷新页面重新拉取，不再依赖组件内存。
const { api } = useApi()
const { open: openAuthDialog } = useAuthDialog()

interface DanmakuItem {
  id: number
  text: string
  timeMs: number
  lane: number
}

const danmakuOn = ref(true)
const danmakuInput = ref('')
const danmakuInputEl = ref<HTMLInputElement | null>(null)
const danmakuEmojiOpen = ref(false)
const danmakuList = ref<DanmakuItem[]>([])
const danmakuPlaying = ref<{ key: number; item: DanmakuItem; bornAt: number }[]>([])
const danmakuLoaded = ref(false)
let danmakuSeq = 0
let lastDanmakuMs = -1
const firedDanmaku = new Set<number>()

function fireDanmaku(item: DanmakuItem) {
  danmakuPlaying.value.push({ key: ++danmakuSeq, item, bornAt: Date.now() })
}

async function loadDanmaku() {
  if (danmakuLoaded.value || props.item.type !== 'video' || typeof window === 'undefined') return
  danmakuLoaded.value = true
  try {
    const data = await api<{ items: { id: number; body: string; time_ms: number }[] }>(
      `/api/v1/contents/${props.item.id}/danmaku`,
    )
    danmakuList.value = (data?.items || []).map((entry, index) => ({
      id: entry.id, text: entry.body, timeMs: entry.time_ms, lane: index % 6,
    }))
  } catch {
    danmakuLoaded.value = false // 下次激活时重试
  }
}

watch(() => props.active, (active) => {
  if (active) void loadDanmaku()
}, { immediate: true })

// 按视频时间轴触发：只处理这一帧跨过的时间区间，seek 跳跃过大时跳过；
// loop 回绕（currentTime 变小）清空触发标记，下一轮重新播放同一批弹幕。
watch(() => props.player.currentTime, (seconds) => {
  const nowMs = Math.round((seconds || 0) * 1000)
  const now = Date.now()
  if (danmakuPlaying.value.some((entry) => now - entry.bornAt >= 8000)) {
    danmakuPlaying.value = danmakuPlaying.value.filter((entry) => now - entry.bornAt < 8000)
  }
  if (nowMs < lastDanmakuMs) {
    firedDanmaku.clear()
    lastDanmakuMs = -1
    return
  }
  const span = nowMs - lastDanmakuMs
  lastDanmakuMs = nowMs
  if (!props.active || !danmakuOn.value || props.item.type !== 'video' || span > 2000) return
  for (const item of danmakuList.value) {
    if (firedDanmaku.has(item.id)) continue
    if (item.timeMs <= nowMs && item.timeMs >= nowMs - span) {
      firedDanmaku.add(item.id)
      fireDanmaku(item)
    }
  }
})

function fmtTime(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return '00:00'
  const total = Math.round(seconds)
  const m = Math.floor(total / 60)
  const sec = String(total % 60).padStart(2, '0')
  const min = String(m).padStart(2, '0')
  return `${min}:${sec}`
}

async function sendDanmaku() {
  const text = danmakuInput.value.trim().slice(0, 30)
  if (!text) return
  const timeMs = Math.max(0, Math.round(props.player.currentTime * 1000))
  try {
    const data = await api<{ item: { id: number; body: string; time_ms: number } }>(
      `/api/v1/contents/${props.item.id}/danmaku`,
      { method: 'POST', body: { body: text, time_ms: timeMs } },
    )
    const item: DanmakuItem = {
      id: data.item.id, text: data.item.body, timeMs: data.item.time_ms,
      lane: danmakuList.value.length % 6,
    }
    danmakuList.value.push(item)
    firedDanmaku.add(item.id) // 本轮已经立即显示，别再按时间轴触发一次
    fireDanmaku(item)
    danmakuInput.value = ''
    danmakuEmojiOpen.value = false
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      openAuthDialog('login', { reason: '登录后即可发弹幕' })
      return
    }
    // 失败保留草稿；服务端给的是可操作提示（含不当用语被拒时要原样告诉用户）。
    emit('notice', errorMessage(error))
  }
}

function toggleDanmaku() {
  danmakuOn.value = !danmakuOn.value
}
const sourceRatio = computed(() => {
  if (!props.player.videoWidth || !props.player.videoHeight) return 0
  return props.player.videoWidth / props.player.videoHeight
})
const fitCover = computed(() => sourceRatio.value >= 1 && viewportRatio.value >= 1)
if (typeof window !== 'undefined') {
  const syncViewport = () => { viewportRatio.value = window.innerWidth / Math.max(window.innerHeight, 1) }
  syncViewport()
  window.addEventListener('resize', syncViewport)
  onBeforeUnmount(() => window.removeEventListener('resize', syncViewport))
}
// 控制条弹出层（倍速 / 清晰度 / 音量）：同一时间只开一个，点条外或 Esc 收起。
const RATES = [0.5, 0.75, 1, 1.25, 1.5, 2]
const bar = ref<HTMLElement | null>(null)
const itemRoot = ref<HTMLElement | null>(null)

// 无操作淡出：1.5 秒没有指针 / 滚轮 / 键盘 / 触摸动作，就把**下方功能条**压暗到 22%
// （不隐藏、不禁用点击，免得观众找不到控件）。右侧操作栏与作者信息刻意不参与。
// 只在播放中生效 —— 暂停时用户多半正在找按钮，压暗反而碍事。
// 鼠标停在控制条上时不算「无操作」，否则手停在按钮上等 1.5 秒会被压暗。
const IDLE_MS = 1500
const idle = ref(false)
let idleTimer: ReturnType<typeof setTimeout> | null = null
let idleHeld = false

function idleShouldRun(): boolean {
  return props.active && props.player.playing && !idleHeld
}

function idleSchedule(): void {
  if (idleTimer) {
    clearTimeout(idleTimer)
    idleTimer = null
  }
  idle.value = false
  if (!idleShouldRun()) return
  idleTimer = setTimeout(() => {
    idleTimer = null
    // 到点再确认一次：这段时间里可能刚好暂停、切条或打开了弹窗。
    if (idleShouldRun()) idle.value = true
  }, IDLE_MS)
}

function idleHold(value: boolean): void {
  idleHeld = value
  idleSchedule()
}

function attachIdleWatch(): void {
  window.addEventListener('pointermove', idleSchedule, { passive: true })
  window.addEventListener('pointerdown', idleSchedule, { passive: true })
  window.addEventListener('wheel', idleSchedule, { passive: true })
  window.addEventListener('touchstart', idleSchedule, { passive: true })
  window.addEventListener('keydown', idleSchedule)
  idleSchedule()
}

function detachIdleWatch(): void {
  window.removeEventListener('pointermove', idleSchedule)
  window.removeEventListener('pointerdown', idleSchedule)
  window.removeEventListener('wheel', idleSchedule)
  window.removeEventListener('touchstart', idleSchedule)
  window.removeEventListener('keydown', idleSchedule)
  if (idleTimer) {
    clearTimeout(idleTimer)
    idleTimer = null
  }
  idle.value = false
}

onMounted(() => {
  if (props.active) attachIdleWatch()
})
watch(() => props.active, (on) => {
  if (on) attachIdleWatch()
  else detachIdleWatch()
})
// 开始播放才进入倒计时；暂停立刻恢复常亮。
watch(() => props.player.playing, () => idleSchedule())
onBeforeUnmount(detachIdleWatch)
const openPop = ref<'' | 'rate' | 'quality' | 'volume'>('')
// 移动端没有功能条：「弹」按钮唤起底部输入条（§6.3）。
const mobileDanmaku = ref(false)
const mobileInput = ref<HTMLInputElement | null>(null)

// 弹幕是纯文本：复用评论的表情面板，但用 emojiOnly 去掉 GIF 页签。
function toggleDanmakuEmoji() {
  danmakuEmojiOpen.value = !danmakuEmojiOpen.value
}

// 插到光标处（与评论同一口径）；maxlength=30 拦不住直接赋值，自己挡一道。
function insertDanmakuEmoji(char: string) {
  const element = mobileDanmaku.value ? mobileInput.value : danmakuInputEl.value
  if (danmakuInput.value.length + char.length > 30) return
  if (!element) {
    danmakuInput.value += char
    return
  }
  const start = element.selectionStart ?? danmakuInput.value.length
  const end = element.selectionEnd ?? start
  danmakuInput.value = danmakuInput.value.slice(0, start) + char + danmakuInput.value.slice(end)
  void nextTick(() => {
    element.focus()
    const caret = start + char.length
    element.setSelectionRange(caret, caret)
  })
}

const qualityLabel = computed(() => {
  if (props.player.level < 0) return '智能'
  return props.player.levels.find((entry) => entry.index === props.player.level)?.label || '智能'
})

function togglePop(name: 'rate' | 'quality' | 'volume') {
  openPop.value = openPop.value === name ? '' : name
}

// 音量键只做一件事：切换静音状态（同一个键既能取消静音，也能重新静音）。
// 音量滑块改成鼠标悬浮时出现——点击被「静音开关」占用了，再让它兼职开弹层会互相打架。
// 滑块浮在按钮上方 8px，鼠标走过去会先落进不属于任何元素的空隙并触发 mouseleave；
// 立刻关弹层会让人永远碰不到滑块，所以给关闭留一段宽容期。
const VOLUME_HOVER_GRACE = 300
let volumeCloseTimer: ReturnType<typeof setTimeout> | null = null

function cancelVolumeClose() {
  if (volumeCloseTimer) {
    clearTimeout(volumeCloseTimer)
    volumeCloseTimer = null
  }
}

function onVolumeClick() {
  cancelVolumeClose()
  emit('muteToggle')
  openPop.value = ''
}

function hoverVolume(open: boolean) {
  cancelVolumeClose()
  if (open) {
    openPop.value = 'volume'
  } else if (openPop.value === 'volume') {
    volumeCloseTimer = setTimeout(() => {
      volumeCloseTimer = null
      // 宽容期内可能又开了别的浮层，只收掉仍是音量的那个。
      if (openPop.value === 'volume') openPop.value = ''
    }, VOLUME_HOVER_GRACE)
  }
}

// 暂未实现的条目明确说「即将开放」，不做点了没反应的死按钮。
function soon(name: string) {
  openPop.value = ''
  emit('notice', `${name}即将开放`)
}

// 点条上的其它控件（播放、输入框…）时把弹出层收掉，避免滑杆一直挂在上面。
function onRowClick(event: MouseEvent) {
  const target = event.target as HTMLElement | null
  if (!target?.closest('.pb-anchor')) openPop.value = ''
}

function openMobileDanmaku() {
  openPop.value = ''
  mobileDanmaku.value = true
  void nextTick(() => mobileInput.value?.focus())
}

function closeMobileDanmaku() {
  mobileDanmaku.value = false
  danmakuEmojiOpen.value = false
}

function sendMobileDanmaku() {
  sendDanmaku()
  // 发完保留输入条，方便连着发第二条。
  void nextTick(() => mobileInput.value?.focus())
}

function onDocPointerDown(event: PointerEvent) {
  const target = event.target as HTMLElement | null
  if (!target) return
  if (openPop.value && !bar.value?.contains(target)) openPop.value = ''
  if (mobileDanmaku.value && !target.closest('.dm-sheet')) closeMobileDanmaku()
  // 面板与触发按钮分别在 .pb-input / .dm-sheet 内，点这两处之外才收起。
  if (danmakuEmojiOpen.value && !target.closest('.pb-input') && !target.closest('.dm-sheet')) {
    danmakuEmojiOpen.value = false
  }
}

function onDocKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  openPop.value = ''
  closeMobileDanmaku()
}

watch([openPop, mobileDanmaku, danmakuEmojiOpen], ([pop, mobile, emoji]) => {
  if (pop || mobile || emoji) {
    document.addEventListener('pointerdown', onDocPointerDown, true)
    document.addEventListener('keydown', onDocKeydown, true)
  } else {
    document.removeEventListener('pointerdown', onDocPointerDown, true)
    document.removeEventListener('keydown', onDocKeydown, true)
  }
})

// 切到另一条内容时浮层不能留在屏幕上。
watch(() => props.item.id, () => {
  cancelVolumeClose()
  openPop.value = ''
  closeMobileDanmaku()
  stopGallery()
  // 换作品后张序号必须归零，否则「下载原图」会指向上一件图集的第 N 张。
  galleryIndex.value = 0
  danmakuList.value = []
  danmakuPlaying.value = []
  danmakuLoaded.value = false
  firedDanmaku.clear()
  lastDanmakuMs = -1
  if (props.active) void loadDanmaku()
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onDocPointerDown, true)
  document.removeEventListener('keydown', onDocKeydown, true)
  cancelVolumeClose()
  stopGallery()
})

const galleryIndex = ref(0)
// 图片控制条的自动轮播：默认关闭，点 ▶ 才每 4s 切一张，到末张停。
const galleryPlaying = ref(false)
let galleryTimer: ReturnType<typeof setInterval> | null = null

function stopGallery() {
  galleryPlaying.value = false
  if (galleryTimer) {
    clearInterval(galleryTimer)
    galleryTimer = null
  }
}

function toggleGalleryPlay() {
  if (galleryPlaying.value) {
    stopGallery()
    return
  }
  if (props.item.images.length < 2) return
  galleryPlaying.value = true
  galleryTimer = setInterval(() => {
    if (galleryIndex.value >= props.item.images.length - 1) {
      stopGallery()
      return
    }
    galleryIndex.value += 1
  }, 4000)
}

// 图片没有 video 元素，全屏直接作用在整条内容容器上。
async function toggleImageFullscreen() {
  try {
    if (document.fullscreenElement) await document.exitFullscreen()
    else await itemRoot.value?.requestFullscreen()
  } catch { /* 不支持则忽略 */ }
}
let clickTimer: ReturnType<typeof setTimeout> | null = null
let flashTimer: ReturnType<typeof setTimeout> | null = null

const progress = computed(() => {
  if (!props.player.duration) return 0
  return Math.min(100, (props.player.currentTime / props.player.duration) * 100)
})

function showFlash(value: 'play' | 'pause' | 'like') {
  flash.value = value
  if (flashTimer) clearTimeout(flashTimer)
  flashTimer = setTimeout(() => { flash.value = '' }, 520)
}

function onSurfaceClick() {
  if (props.item.unlocked === false) return
  // 图片没有播放/暂停：点画面切换底栏与控制条的显隐（默认收起，保持沉浸）。
  if (props.item.type === 'image') {
    emit('toggleChrome')
    return
  }
  // 中央图标表示「下一步可执行的动作」：暂停后显示播放键（提示可继续播放），
  // 恢复播放后显示暂停键。之前写反了，播放时点按会闪暂停图标。
  showFlash(props.player.playing ? 'play' : 'pause')
  if (clickTimer) {
    clearTimeout(clickTimer)
    clickTimer = null
    showFlash('like')
    emit('like')
    return
  }
  clickTimer = setTimeout(() => {
    clickTimer = null
    emit('toggle')
  }, 230)
}

function onSeek(event: MouseEvent) {
  const element = event.currentTarget as HTMLElement
  const rect = element.getBoundingClientRect()
  emit('seek', (event.clientX - rect.left) / Math.max(rect.width, 1))
}
</script>

<template>
  <article
    ref="itemRoot" class="item" :data-type="props.item.type"
    :class="{ 'nav-hidden': props.navHidden, 'is-idle': idle }"
  >
    <div class="media-slot" :class="{ 'fit-cover': fitCover }" @click="onSurfaceClick">
      <template v-if="props.item.type === 'image'">
        <GalleryStrip
          :images="props.item.images" :alt="props.item.title" :index="galleryIndex"
          @change="galleryIndex = $event"
        />
      </template>
      <template v-else>
        <img
          v-if="props.item.media.poster_url" class="poster"
          :src="props.item.media.poster_url" :alt="`${props.caption || props.item.title} 的封面`"
        />
        <div v-else class="poster-fallback">{{ props.item.media.status === 'processing' ? '转码中' : '暂无封面' }}</div>
      </template>
    </div>

    <Paywall v-if="props.active && props.item.unlocked === false" :item="props.item" @unlocked="emit('unlocked', $event)" />

    <div class="scrim scrim-top" aria-hidden="true" />
    <div class="scrim scrim-bottom" aria-hidden="true" />

    <div v-if="props.active && props.item.unlocked !== false" class="center-feedback" aria-hidden="true">
      <span v-if="flash" class="flash"><ImIcon :name="flash === 'like' ? 'heart' : flash" :size="42" :filled="flash === 'like'" /></span>
      <button v-else-if="props.player.failed" type="button" class="retry vp-glass" @click="emit('retry')">
        <ImIcon name="retry" :size="20" />{{ props.player.message || '播放失败，点击重试' }}
      </button>
      <span v-else-if="props.player.loading" class="loading">载入中…</span>
    </div>

    <!-- 弹幕层：滚动弹幕覆盖在画面上（弹开关控制显示） -->
    <div v-if="danmakuOn && props.item.unlocked !== false" class="danmaku-layer" aria-hidden="true">
      <span
        v-for="entry in danmakuPlaying" :key="entry.key" class="danmaku"
        :style="{ top: `${(entry.item.lane % 6) * 36 + 88}px` }"
      >{{ entry.item.text }}</span>
    </div>

    <!-- 播放控制条（§6.4）：视频与底栏之间常显；倍速 / 清晰度 / 音量都收在这一条上。 -->
    <div
      v-if="props.active && props.item.type === 'video' && props.item.unlocked !== false && props.player.ready"
      ref="bar" class="player-bar"
      :class="{ 'player-bar--flush': props.navHidden }"
      @click.stop @pointerenter="idleHold(true)" @pointerleave="idleHold(false)"
    >
      <!-- 进度：贴在控制条上沿的细线。点击定位；方向键由页面级快捷键统一处理，
           避免进度条聚焦时局部与全局各 seek 一次变成 ±10 秒。 -->
      <div
        class="pb-progress" role="slider" tabindex="0"
        :aria-valuenow="Math.round(progress)" aria-valuemin="0" aria-valuemax="100"
        aria-label="播放进度" @click="onSeek"
      >
        <span class="pb-track"><span class="pb-fill" :style="{ width: `${progress}%` }" /></span>
      </div>

      <div class="pb-row" @click="onRowClick">
        <button
          type="button" class="pb-btn"
          :aria-label="props.player.playing ? '暂停' : '播放'" @click="emit('toggle')"
        >
          <!-- 播放 / 暂停：32 网格描边字形，口径与弹幕、小窗、循环完全一致。 -->
          <svg
            v-if="props.player.playing" class="pb-line"
            viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false"
          >
            <path d="M12 7v18M20 7v18" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
          </svg>
          <svg
            v-else class="pb-line"
            viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false"
          >
            <path
              d="M11.5 8L24.5 16l-13 8z"
              stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
            />
          </svg>
        </button>
        <span class="pb-time">
          {{ fmtTime(props.player.currentTime) }}<span class="pb-total"> / {{ fmtTime(props.player.duration) }}</span>
        </span>

        <button
          type="button" class="pb-word pb-icon" :class="{ on: danmakuOn }"
          :aria-pressed="danmakuOn" aria-label="弹幕开关"
          :title="danmakuOn ? '关闭弹幕' : '打开弹幕'" @click="toggleDanmaku"
        >
          <!-- 开：文字气泡 + 右下角对勾（.pb-word.on 把 currentColor 染成品牌粉）；
               关：同一图形 + 右下角「已关闭」标记。与右侧「弹幕设置」同用 .pb-danmaku。 -->
          <svg
            v-if="danmakuOn" class="pb-danmaku danmaku-toggle"
            viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false"
          >
            <path d="M25 15.75V9a2 2 0 00-2-2H9a2 2 0 00-2 2v14a2 2 0 002 2h4.75" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            <path d="M25.108 20.792l-3.926 3.925a1 1 0 01-1.414 0L18 22.95" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            <path fill-rule="evenodd" clip-rule="evenodd" d="M13.855 14.818h-2.444l-.221 2.106h2.769c0 2.184-.078 3.627-.208 4.303-.169.754-.832 1.144-1.989 1.196-.299 0-.611-.026-.923-.052l-.234-.871c.312.026.624.052.949.052.767 0 1.209-.247 1.326-.715.13-.494.195-1.534.195-3.094h-2.834l.338-3.744h2.366V11.97h-2.561v-.82h3.471v3.667zm1.118 3.107v-5.213h3.783c.39-.702.715-1.43 1.001-2.197l.897.312a10.664 10.664 0 01-.975 1.885h1.69v5.213H18.6v1.26h3.341v.872H18.6V21h-.91v-.943h-3.289v-.871h3.289v-1.261h-2.717zm3.627-.793h1.924v-1.404H18.6v1.404zm-2.795 0h1.885v-1.404h-1.885v1.404zm0-3.627v1.443h1.885v-1.443h-1.885zm4.719 0H18.6v1.443h1.924v-1.443zm-4.875-2.64l.858-.272c.39.533.728 1.105 1.014 1.703l-.806.35a9.783 9.783 0 00-1.066-1.78z" fill="currentColor"/>
            <path d="M11.411 14.818v-.15h-.135l-.014.134.149.016zm2.444 0v.15h.15v-.15h-.15zm-2.665 2.106l-.15-.016-.017.166h.167v-.15zm2.769 0h.15v-.15h-.15v.15zm-.208 4.303l.146.032.001-.004-.147-.028zm-1.989 1.196v.15h.007l-.007-.15zm-.923-.052l-.145.039.027.101.105.01.013-.15zm-.234-.871l.012-.15-.212-.018.055.207.145-.04zm2.275-.663l-.145-.038v.001l.145.037zm.195-3.094h.15v-.15h-.15v.15zm-2.834 0l-.15-.014-.014.164h.164v-.15zm.338-3.744v-.15h-.137l-.012.136.149.014zm2.366 0v.15h.15v-.15h-.15zm0-2.028h.15v-.15h-.15v.15zm-2.561 0h-.15v.15h.15v-.15zm0-.82v-.15h-.15v.15h.15zm3.471 0h.15v-.15h-.15v.15zm1.118 1.56v-.15h-.15v.15h.15zm0 5.214h-.15v.15h.15v-.15zm3.783-5.213v.15h.088l.043-.078-.131-.072zm1.001-2.197l.05-.142-.14-.048-.05.137.14.053zm.897.312l.139.056.06-.146-.15-.052-.049.142zm-.975 1.885l-.125-.083-.155.233h.28v-.15zm1.69 0h.15v-.15h-.15v.15zm0 5.213v.15h.15v-.15h-.15zm-2.769 0v-.15h-.15v.15h.15zm0 1.26h-.15v.15h.15v-.15zm3.341 0h.15v-.15h-.15v.15zm0 .872v.15h.15v-.15h-.15zm-3.341 0v-.15h-.15v.15h.15zm0 .943v.15h.15V21h-.15zm-.91 0h-.15v.15h.15V21zm0-.943h.15v-.15h-.15v.15zm-3.289 0h-.15v.15h.15v-.15zm0-.871v-.15h-.15v.15h.15zm3.289 0v.15h.15v-.15h-.15zm0-1.261h.15v-.15h-.15v.15zm2.834-.793v.15h.15v-.15h-.15zm-1.924 0h-.15v.15h.15v-.15zm1.924-1.404h.15v-.15h-.15v.15zm-1.924 0v-.15h-.15v.15h.15zm-.91 1.404v.15h.15v-.15h-.15zm-1.885 0h-.15v.15h.15v-.15zm1.885-1.404h.15v-.15h-.15v.15zm-1.885 0v-.15h-.15v.15h.15zm0-.78h-.15v.15h.15v-.15zm0-1.443v-.15h-.15v.15h.15zm1.885 1.443v.15h.15v-.15h-.15zm0-1.443h.15v-.15h-.15v.15zm.91 0v-.15h-.15v.15h.15zm1.924 0h.15v-.15h-.15v.15zM18.6 14.948h-.15v.15h.15v-.15zm1.924 0v.15h.15v-.15h-.15zm-4.017-4.355l.121-.089-.064-.087-.102.033.045.143zm-.858.273l-.045-.143-.202.064.127.169.12-.09zm1.872 1.43l.06.137.142-.062-.067-.14-.135.065zm-.806.35l-.136.063.061.134.135-.059-.06-.137zm-5.304 2.322h2.444v-.3h-2.444v.3zm-.072 1.971l.221-2.106-.298-.031-.221 2.106.298.031zm2.62-.165H11.19v.3h2.769v-.3zm-.06 4.481c.132-.692.21-2.15.21-4.331h-.3c0 2.185-.078 3.614-.205 4.274l.294.057zm-2.13 1.318c.591-.027 1.074-.14 1.435-.356.366-.22.6-.54.693-.957l-.292-.066a1.144 1.144 0 01-.555.765c-.302.18-.73.288-1.295.314l.014.3zm-.943-.053c.311.026.63.053.936.053v-.3c-.292 0-.597-.026-.91-.052l-.026.3zm-.366-.981l.234.87.29-.077-.234-.871-.29.078zm1.094-.137c-.318 0-.624-.026-.937-.052l-.025.3c.312.025.63.052.962.052v-.3zm1.18-.602a.661.661 0 01-.345.438c-.19.104-.465.164-.835.164v.3c.397 0 .727-.064.978-.2a.96.96 0 00.493-.629l-.29-.073zm.191-3.057c0 1.563-.066 2.584-.19 3.056l.29.076c.136-.516.2-1.576.2-3.132h-.3zm-2.684.15h2.834v-.3h-2.834v.3zm.189-3.908l-.338 3.744.298.027.338-3.744-.298-.027zm2.515-.136h-2.366v.3h2.366v-.3zm-.15-1.878v2.028h.3V11.97h-.3zm-2.411.15h2.561v-.3h-2.561v.3zm-.15-.97v.82h.3v-.82h-.3zm3.621-.15h-3.471v.3h3.471v-.3zm.15 3.817v-3.666h-.3v3.666h.3zm.818-2.106v5.213h.3v-5.213h-.3zm3.933-.15h-3.783v.3h3.783v-.3zm.86-2.1a15.839 15.839 0 01-.991 2.177l.262.146c.394-.71.722-1.445 1.01-2.218l-.28-.105zm1.087.223l-.897-.312-.098.283.897.312.098-.283zm-.9 2.11c.372-.556.701-1.203.99-1.912l-.278-.113a10.522 10.522 0 01-.96 1.859l.249.166zm1.566-.233h-1.69v.3h1.69v-.3zm.15 5.363v-5.213h-.3v5.213h.3zm-2.919.15h2.769v-.3H18.6v.3zm.15 1.11v-1.26h-.3v1.26h.3zm3.191-.15H18.6v.3h3.341v-.3zm.15 1.022v-.871h-.3v.87h.3zm-3.491.15h3.341v-.3H18.6v.3zm.15.793v-.943h-.3V21h.3zm-1.06.15h.91v-.3h-.91v.3zm-.15-1.093V21h.3v-.943h-.3zm-3.139.15h3.289v-.3h-3.289v.3zm-.15-1.021v.87h.3v-.87h-.3zm3.439-.15h-3.289v.3h3.289v-.3zm-.15-1.111v1.26h.3v-1.26h-.3zm-2.567.15h2.717v-.3h-2.717v.3zm5.551-1.093H18.6v.3h1.924v-.3zm-.15-1.254v1.404h.3v-1.404h-.3zm-1.774.15h1.924v-.3H18.6v.3zm.15 1.254v-1.404h-.3v1.404h.3zm-1.06-.15h-1.885v.3h1.885v-.3zm-.15-1.254v1.404h.3v-1.404h-.3zm-1.735.15h1.885v-.3h-1.885v.3zm.15 1.254v-1.404h-.3v1.404h.3zm0-2.184v-1.443h-.3v1.443h.3zm1.735-.15h-1.885v.3h1.885v-.3zm-.15-1.293v1.443h.3v-1.443h-.3zm-1.735.15h1.885v-.3h-1.885v.3zm2.795 0h1.924v-.3H18.6v.3zm.15 1.293v-1.443h-.3v1.443h.3zm1.774-.15H18.6v.3h1.924v-.3zm-.15-1.293v1.443h.3v-1.443h-.3zm-3.912-3.055l-.858.273.09.286.858-.273-.09-.286zm1.194 1.781a10.853 10.853 0 00-1.028-1.727l-.242.177c.384.525.717 1.09 1 1.68l.27-.13zm-.881.553l.806-.35-.12-.276-.806.351.12.275zm-1.246-1.828a9.636 9.636 0 011.05 1.754l.272-.126a9.934 9.934 0 00-1.082-1.808l-.24.18z" fill="currentColor"/>
          </svg>
          <svg
            v-else class="pb-danmaku danmaku-toggle"
            viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false"
          >
            <path d="M25 13.75V9a2 2 0 00-2-2H9a2 2 0 00-2 2v14a2 2 0 002 2h4.75" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            <path fill-rule="evenodd" clip-rule="evenodd" d="M13.855 14.825h-2.444l-.221 2.105h2.769c0 2.184-.078 3.628-.208 4.303-.169.755-.832 1.145-1.989 1.197-.299 0-.611-.026-.923-.052l-.234-.872c.312.026.624.052.949.052.767 0 1.209-.247 1.326-.715.13-.494.195-1.534.195-3.093h-2.834l.338-3.745h2.366v-2.028h-2.561v-.819h3.471v3.667zm1.118 3.107v-5.213h3.783c.39-.702.715-1.43 1.001-2.197l.897.312a10.664 10.664 0 01-.975 1.885h1.69V16h-.845v-.265H18.6V16H18c-.105 0-.209.008-.31.024v-.29h-1.885v1.405h.39a1.99 1.99 0 00-.194.793h-1.028zM16 19.192H14.4v.872H16v-.872zm-.195-5.68v1.442h1.885v-1.443h-1.885zm4.719 0H18.6v1.442h1.924v-1.443zm-4.875-2.64l.858-.272c.39.533.728 1.104 1.014 1.703l-.806.35a9.783 9.783 0 00-1.066-1.78z" fill="currentColor"/>
            <path d="M11.411 14.825v-.15h-.135l-.014.134.149.016zm2.444 0v.15h.15v-.15h-.15zM11.19 16.93l-.15-.015-.017.166h.167v-.15zm2.769 0h.15v-.15h-.15v.15zm-.208 4.303l.146.033.001-.004-.147-.029zm-1.989 1.197v.15h.007l-.007-.15zm-.923-.052l-.145.038.027.102.105.009.013-.15zm-.234-.872l.012-.149-.212-.018.055.206.145-.039zm2.275-.663l-.145-.038v.002l.145.037zm.195-3.093h.15v-.15h-.15v.15zm-2.834 0l-.15-.014-.014.163h.164v-.15zm.338-3.745v-.15h-.137l-.012.137.149.013zm2.366 0v.15h.15v-.15h-.15zm0-2.028h.15v-.15h-.15v.15zm-2.561 0h-.15v.15h.15v-.15zm0-.819v-.15h-.15v.15h.15zm3.471 0h.15v-.15h-.15v.15zm1.118 1.56v-.15h-.15v.15h.15zm0 5.213h-.15v.15h.15v-.15zm3.783-5.213v.15h.088l.043-.077-.131-.072zm1.001-2.197l.05-.141-.14-.048-.05.137.14.053zm.897.313l.139.056.06-.146-.15-.052-.049.142zm-.975 1.885l-.125-.084-.155.233h.28v-.15zm1.69 0h.15v-.15h-.15v.15zm0 3.281v.15h.15V16h-.15zm-.845 0h-.15v.15h.15V16zm0-.265h.15v-.15h-.15v.15zm-1.924 0v-.15h-.15v.15h.15zm0 .265v.15h.15V16h-.15zm-.91.024h-.15v.175l.173-.027-.023-.148zm0-.29h.15v-.15h-.15v.15zm-1.885 0v-.15h-.15v.15h.15zm0 1.405h-.15v.15h.15v-.15zm.39 0l.135.064.103-.215h-.238v.15zm-.194.793v.15h.145l.005-.146-.15-.005zM16 19.192h.15v-.15H16v.15zm-1.599 0v-.15h-.15v.15h.15zm0 .872h-.15v.15h.15v-.15zm1.599 0v.15h.15v-.15H16zm-.195-5.11h-.15v.15h.15v-.15zm0-1.443v-.15h-.15v.15h.15zm1.885 1.444v.15h.15v-.15h-.15zm0-1.444h.15v-.15h-.15v.15zm.91 0v-.15h-.15v.15h.15zm1.924 0h.15v-.15h-.15v.15zM18.6 14.956h-.15v.15h.15v-.15zm1.924 0v.15h.15v-.15h-.15zM16.507 10.6l.121-.09-.064-.086-.102.033.045.143zm-.858.273l-.045-.143-.202.063.127.17.12-.09zm1.872 1.43l.06.137.142-.062-.067-.14-.135.065zm-.806.35l-.136.063.061.134.135-.059-.06-.138zm-5.304 2.322h2.444v-.3h-2.444v.3zm-.072 1.971l.221-2.106-.298-.031-.221 2.106.298.031zm2.62-.166H11.19v.3h2.769v-.3zm-.06 4.482c.132-.692.21-2.15.21-4.332h-.3c0 2.186-.078 3.615-.205 4.275l.294.057zm-2.13 1.317c.591-.026 1.074-.14 1.435-.356.366-.219.6-.54.693-.957l-.292-.065a1.144 1.144 0 01-.555.765c-.302.18-.73.288-1.295.314l.014.3zm-.943-.052c.311.026.63.052.936.052v-.3c-.292 0-.597-.025-.91-.051l-.026.299zm-.366-.982l.234.871.29-.078-.234-.87-.29.077zm1.094-.137c-.318 0-.624-.025-.937-.051l-.025.299c.312.026.63.053.962.053v-.3zm1.18-.6a.661.661 0 01-.345.437c-.19.104-.465.163-.835.163v.3c.397 0 .727-.063.978-.2a.961.961 0 00.493-.628l-.29-.073zm.191-3.058c0 1.563-.066 2.583-.19 3.055l.29.077c.136-.516.2-1.576.2-3.133h-.3zm-2.684.15h2.834v-.3h-2.834v.3zm.189-3.908l-.338 3.744.298.027.338-3.744-.298-.027zm2.515-.137h-2.366v.3h2.366v-.3zm-.15-1.878v2.028h.3v-2.028h-.3zm-2.411.15h2.561v-.3h-2.561v.3zm-.15-.969v.82h.3v-.82h-.3zm3.621-.15h-3.471v.3h3.471v-.3zm.15 3.817v-3.666h-.3v3.665h.3zm.818-2.106v5.213h.3v-5.213h-.3zm3.933-.15h-3.783v.3h3.783v-.3zm.86-2.1a15.84 15.84 0 01-.991 2.177l.262.145c.394-.71.722-1.444 1.01-2.217l-.28-.105zm1.087.223l-.897-.312-.098.283.897.312.098-.283zm-.9 2.11c.372-.556.701-1.203.99-1.912l-.278-.113a10.52 10.52 0 01-.96 1.858l.249.167zm1.566-.233h-1.69v.3h1.69v-.3zm.15 3.431v-3.281h-.3V16h.3zm-.995.15h.845v-.3h-.845v.3zm-.15-.415V16h.3v-.265h-.3zm-1.774.15h1.924v-.3H18.6v.3zm.15.115v-.265h-.3V16h.3zm-.75.15h.6v-.3H18v.3zm-.287.022c.093-.014.19-.022.287-.022v-.3c-.113 0-.224.009-.333.026l.046.296zm-.173-.438v.29h.3v-.29h-.3zm-1.735.15h1.885v-.3h-1.885v.3zm.15 1.255v-1.404h-.3v1.404h.3zm.24-.15h-.39v.3h.39v-.3zm-.044.947a1.84 1.84 0 01.179-.733l-.27-.13c-.125.26-.199.55-.209.853l.3.01zm-1.178.145h1.028v-.3h-1.028v.3zm1.027.962H14.4v.3H16v-.3zm-1.749.15v.87h.3v-.87h-.3zm.15 1.02H16v-.3H14.4v.3zm1.749-.15v-.87h-.3v.87h.3zm-.195-5.108V13.51h-.3v1.444h.3zm1.735-.15h-1.885v.3h1.885v-.3zm-.15-1.293v1.442h.3v-1.443h-.3zm-1.735.15h1.885v-.3h-1.885v.3zm2.795 0h1.924v-.3H18.6v.3zm.15 1.292v-1.443h-.3v1.444h.3zm1.774-.15H18.6v.3h1.924v-.3zm-.15-1.293v1.444h.3V13.51h-.3zm-3.912-3.054l-.858.272.09.286.858-.273-.09-.286zm1.194 1.78a10.857 10.857 0 00-1.028-1.726l-.242.177c.384.525.717 1.09 1 1.68l.27-.13zm-.881.554l.806-.351-.12-.275-.806.35.12.276zm-1.246-1.829a9.633 9.633 0 011.05 1.754l.272-.125a9.934 9.934 0 00-1.082-1.808l-.24.18z" fill="currentColor"/>
            <path fill-rule="evenodd" clip-rule="evenodd" d="M20 17.15A2.85 2.85 0 0017.15 20v3A2.85 2.85 0 0020 25.85h3A2.85 2.85 0 0025.85 23v-3A2.85 2.85 0 0023 17.15h-3zm-1.15 2.902V23c0 .635.515 1.15 1.15 1.15h2.948l-4.098-4.098zm5.3 2.896V20A1.15 1.15 0 0023 18.85h-2.948l4.098 4.098z" fill="currentColor"/>
          </svg>
        </button>
        <button
          type="button" class="pb-word pb-secondary pb-icon"
          aria-label="弹幕设置" title="弹幕设置" @click="soon('弹幕设置')"
        >
          <!-- 弹幕设置：气泡 + 右下角齿轮，与开关两态同系列、同尺寸。 -->
          <svg
            class="pb-danmaku danmaku-settings"
            viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false"
          >
            <path d="M25 13.75V9a2 2 0 00-2-2H9a2 2 0 00-2 2v14a2 2 0 002 2h4.75" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            <path fill-rule="evenodd" clip-rule="evenodd" d="M13.855 14.817h-2.444l-.221 2.106h2.769c0 2.184-.078 3.627-.208 4.303-.169.754-.832 1.144-1.989 1.196-.299 0-.611-.026-.923-.052l-.234-.87c.312.025.624.051.949.051.767 0 1.209-.247 1.326-.715.13-.494.195-1.534.195-3.094h-2.834l.338-3.744h2.366V11.97h-2.561v-.819h3.471v3.666zm1.118 3.107v-5.213h3.783c.39-.702.715-1.43 1.001-2.197l.897.312a10.664 10.664 0 01-.975 1.885h1.69V17h-.845v-1.273H18.6v1.313c-.54.11-1 .436-1.286.884h-2.341zM17 19.185h-2.599v.871H17v-.871zm-1.195-2.054h1.885v-1.404h-1.885v1.404zm0-3.627v1.443h1.885v-1.443h-1.885zm4.719 0H18.6v1.443h1.924v-1.443zm-4.875-2.639l.858-.273c.39.533.728 1.105 1.014 1.703l-.806.351a9.783 9.783 0 00-1.066-1.78z" fill="currentColor"/>
            <path d="M11.411 14.817v-.15h-.135l-.014.135.149.015zm2.444 0v.15h.15v-.15h-.15zm-2.665 2.106l-.15-.015-.017.165h.167v-.15zm2.769 0h.15v-.15h-.15v.15zm-.208 4.303l.146.033.001-.005-.147-.028zm-1.989 1.196v.15h.007l-.007-.15zm-.923-.052l-.145.039.027.102.105.009.013-.15zm-.234-.87l.012-.15-.212-.018.055.206.145-.039zm2.275-.664l-.145-.038v.002l.145.036zm.195-3.094h.15v-.15h-.15v.15zm-2.834 0l-.15-.013-.014.163h.164v-.15zm.338-3.744v-.15h-.137l-.012.137.149.013zm2.366 0v.15h.15v-.15h-.15zm0-2.028h.15v-.15h-.15v.15zm-2.561 0h-.15v.15h.15v-.15zm0-.819v-.15h-.15v.15h.15zm3.471 0h.15v-.15h-.15v.15zm1.118 1.56v-.15h-.15v.15h.15zm0 5.213h-.15v.15h.15v-.15zm3.783-5.213v.15h.088l.043-.077-.131-.073zm1.001-2.197l.05-.141-.14-.049-.05.138.14.052zm.897.312l.139.057.06-.147-.15-.052-.049.142zm-.975 1.885l-.125-.083-.155.233h.28v-.15zm1.69 0h.15v-.15h-.15v.15zm0 4.289v.15h.15V17h-.15zm-.845 0h-.15v.15h.15V17zm0-1.273h.15v-.15h-.15v.15zm-1.924 0v-.15h-.15v.15h.15zm0 1.313l.03.147.12-.024v-.123h-.15zm-1.286.884v.15h.082l.044-.07-.126-.08zM17 19.185h.15v-.15H17v.15zm-2.599 0v-.15h-.15v.15h.15zm0 .871h-.15v.15h.15v-.15zm2.599 0v.15h.15v-.15H17zm.69-2.925v.15h.15v-.15h-.15zm-1.885 0h-.15v.15h.15v-.15zm1.885-1.404h.15v-.15h-.15v.15zm-1.885 0v-.15h-.15v.15h.15zm0-.78h-.15v.15h.15v-.15zm0-1.443v-.15h-.15v.15h.15zm1.885 1.443v.15h.15v-.15h-.15zm0-1.443h.15v-.15h-.15v.15zm.91 0v-.15h-.15v.15h.15zm1.924 0h.15v-.15h-.15v.15zM18.6 14.947h-.15v.15h.15v-.15zm1.924 0v.15h.15v-.15h-.15zm-4.017-4.355l.121-.088-.064-.088-.102.033.045.143zm-.858.273l-.045-.143-.202.064.127.17.12-.09zm1.872 1.43l.06.138.142-.062-.067-.14-.135.064zm-.806.351l-.136.063.061.133.135-.058-.06-.138zm-5.304 2.321h2.444v-.3h-2.444v.3zm-.072 1.972l.221-2.106-.298-.031-.221 2.105.298.032zm2.62-.166H11.19v.3h2.769v-.3zm-.06 4.482c.132-.693.21-2.15.21-4.332h-.3c0 2.186-.078 3.615-.205 4.275l.294.056zm-2.13 1.317c.591-.027 1.074-.14 1.435-.356.366-.22.6-.54.693-.957l-.292-.066a1.144 1.144 0 01-.555.766c-.302.18-.73.288-1.295.313l.014.3zm-.943-.052c.311.026.63.052.936.052v-.3c-.292 0-.597-.025-.91-.051l-.026.299zm-.366-.982l.234.871.29-.078-.234-.87-.29.077zm1.094-.137c-.318 0-.624-.025-.937-.051l-.025.299c.312.025.63.052.962.052v-.3zm1.18-.601a.661.661 0 01-.345.437c-.19.104-.465.164-.835.164v.3c.397 0 .727-.063.978-.2a.961.961 0 00.493-.629l-.29-.072zm.191-3.058c0 1.564-.066 2.584-.19 3.056l.29.076c.136-.516.2-1.576.2-3.132h-.3zm-2.684.15h2.834v-.3h-2.834v.3zm.189-3.907l-.338 3.744.298.027.338-3.744-.298-.027zm2.515-.137h-2.366v.3h2.366v-.3zm-.15-1.878v2.028h.3V11.97h-.3zm-2.411.15h2.561v-.3h-2.561v.3zm-.15-.969v.82h.3v-.82h-.3zm3.621-.15h-3.471v.3h3.471v-.3zm.15 3.816v-3.666h-.3v3.666h.3zm.818-2.106v5.213h.3v-5.213h-.3zm3.933-.15h-3.783v.3h3.783v-.3zm.86-2.1a15.845 15.845 0 01-.991 2.177l.262.146c.394-.71.722-1.445 1.01-2.218l-.28-.104zm1.087.223l-.897-.311-.098.283.897.312.098-.284zm-.9 2.11c.372-.556.701-1.202.99-1.911l-.278-.113a10.518 10.518 0 01-.96 1.858l.249.166zm1.566-.233h-1.69v.3h1.69v-.3zm.15 4.439v-4.289h-.3V17h.3zm-.995.15h.845v-.3h-.845v.3zm-.15-1.423V17h.3v-1.273h-.3zm-1.774.15h1.924v-.3H18.6v.3zm.15 1.163v-1.313h-.3v1.313h.3zm-1.31.965a1.852 1.852 0 011.19-.818l-.06-.294a2.152 2.152 0 00-1.383.95l.253.162zm-2.467.07h2.34v-.3h-2.34v.3zm2.027.96h-2.599v.3H17v-.3zm-2.749.15v.871h.3v-.87h-.3zm.15 1.021H17v-.3h-2.599v.3zm2.749-.15v-.806h-.3v.806h.3zm0-.806v-.065h-.3v.065h.3zm.54-2.269h-1.885v.3h1.885v-.3zm-.15-1.254v1.404h.3v-1.404h-.3zm-1.735.15h1.885v-.3h-1.885v.3zm.15 1.254v-1.404h-.3v1.404h.3zm0-2.184v-1.443h-.3v1.443h.3zm1.735-.15h-1.885v.3h1.885v-.3zm-.15-1.293v1.443h.3v-1.443h-.3zm-1.735.15h1.885v-.3h-1.885v.3zm2.795 0h1.924v-.3H18.6v.3zm.15 1.293v-1.443h-.3v1.443h.3zm1.774-.15H18.6v.3h1.924v-.3zm-.15-1.293v1.443h.3v-1.443h-.3zm-3.912-3.055l-.858.273.09.286.858-.273-.09-.286zm1.194 1.781a10.853 10.853 0 00-1.028-1.726l-.242.177c.384.525.717 1.089 1 1.679l.27-.13zm-.881.554l.806-.351-.12-.275-.806.35.12.276zm-1.246-1.829a9.637 9.637 0 011.05 1.754l.272-.126a9.935 9.935 0 00-1.082-1.808l-.24.18z" fill="currentColor"/>
            <path d="M22 22l-3 3" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            <path fill-rule="evenodd" clip-rule="evenodd" d="M23.854 18.025a2.5 2.5 0 102.121 2.121l-.914.915a1.5 1.5 0 01-2.122-2.122l.915-.914z" fill="currentColor"/>
          </svg>
        </button>

        <div class="pb-input">
          <button
            type="button" class="pb-face" :class="{ on: danmakuEmojiOpen }"
            :aria-expanded="danmakuEmojiOpen" aria-label="弹幕表情" title="表情"
            @click="toggleDanmakuEmoji"
          >
            <ImIcon name="face" :size="16" />
          </button>
          <input
            ref="danmakuInputEl" v-model="danmakuInput" maxlength="30"
            placeholder="发一条友好的弹幕吧"
            aria-label="发送弹幕" @keyup.enter="sendDanmaku"
          />
          <EmojiPanel v-if="danmakuEmojiOpen" emoji-only @pick="insertDanmakuEmoji" />
        </div>
        <button type="button" class="pb-send" :disabled="!danmakuInput.trim()" @click="sendDanmaku">发送</button>

        <button
          v-if="props.autoplay !== undefined" type="button" class="pb-toggle pb-secondary"
          :class="{ on: props.autoplay }" :aria-pressed="!!props.autoplay"
          aria-label="连播" @click="emit('autoplayToggle')"
        >
          <span class="pb-switch" /><span>连播</span>
        </button>
        <button
          v-if="props.clearUi !== undefined" type="button" class="pb-toggle pb-secondary"
          :class="{ on: props.clearUi }" :aria-pressed="!!props.clearUi"
          aria-label="清屏" @click="emit('clearToggle')"
        >
          <span class="pb-switch" /><span>清屏</span>
        </button>

        <span class="pb-anchor">
          <button
            type="button" class="pb-word" :aria-expanded="openPop === 'quality'"
            aria-label="清晰度" @click="togglePop('quality')"
          >{{ qualityLabel }}</button>
          <div v-if="openPop === 'quality'" class="pb-pop" role="group" aria-label="清晰度">
            <button type="button" :class="{ on: props.player.level < 0 }" @click="emit('level', -1); openPop = ''">智能</button>
            <button
              v-for="level in props.player.levels" :key="level.index" type="button"
              :class="{ on: props.player.level === level.index }"
              @click="emit('level', level.index); openPop = ''"
            >{{ level.label }}</button>
          </div>
        </span>

        <span class="pb-anchor">
          <button
            type="button" class="pb-word" :aria-expanded="openPop === 'rate'"
            aria-label="倍速" @click="togglePop('rate')"
          >{{ props.player.rate === 1 ? '倍速' : `${props.player.rate}x` }}</button>
          <div v-if="openPop === 'rate'" class="pb-pop" role="group" aria-label="倍速">
            <button
              v-for="rate in RATES" :key="rate" type="button"
              :class="{ on: props.player.rate === rate }"
              @click="emit('rate', rate); openPop = ''"
            >{{ rate }}x</button>
          </div>
        </span>

        <button type="button" class="pb-btn pb-secondary" aria-label="画中画" @click="emit('pip')">
          <!-- 小窗（画中画）：播放器框 + 右下角小窗 + 左上进入箭头。
               与弹幕三颗同一套 32 网格图形，viewBox 同样收紧到 3 3 26 26 保证视觉大小一致。 -->
          <svg class="pb-line" viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false">
            <path
              d="M25 13.75V9a2 2 0 00-2-2H9a2 2 0 00-2 2v14a2 2 0 002 2h4.75"
              stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
            />
            <rect
              x="18" y="18" width="7" height="7" rx="2"
              stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
            />
            <path
              fill-rule="evenodd" clip-rule="evenodd"
              d="M12.1 10.899a.85.85 0 10-1.201 1.202l2.549 2.549H11.5a.85.85 0 000 1.7h3a1.85 1.85 0 001.85-1.85v-3a.85.85 0 00-1.7 0v1.948l-2.55-2.549z"
              fill="currentColor"
            />
          </svg>
        </button>

        <span
          class="pb-anchor pb-secondary pb-anchor-volume"
          @mouseenter="hoverVolume(true)" @mouseleave="hoverVolume(false)"
        >
          <button
            type="button" class="pb-btn" :aria-expanded="openPop === 'volume'"
            :aria-label="props.player.muted ? '取消静音' : '静音'"
            :title="props.player.muted ? '取消静音' : '静音'"
            @click="onVolumeClick" @focus="hoverVolume(true)"
          >
            <!-- 音量 / 静音：喇叭形状两态共用，差别只在右侧是声波还是叉。 -->
            <svg
              v-if="props.player.muted" class="pb-line"
              viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false"
            >
              <path
                d="M5.5 12h5l6.5-5.5v19l-6.5-5.5h-5z"
                stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
              />
              <path d="M22 13l6 6M28 13l-6 6" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
            </svg>
            <svg
              v-else class="pb-line"
              viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false"
            >
              <path
                d="M5.5 12h5l6.5-5.5v19l-6.5-5.5h-5z"
                stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
              />
              <path d="M22.5 11.5a6 6 0 010 9" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
            </svg>
          </button>
          <div
            v-if="openPop === 'volume'" class="pb-pop pb-pop-volume" role="group" aria-label="音量"
            @mouseenter="hoverVolume(true)" @mouseleave="hoverVolume(false)"
          >
            <input
              type="range" min="0" max="100" step="1"
              :value="Math.round(props.player.volume * 100)" aria-label="音量"
              @input="emit('volume', Number(($event.target as HTMLInputElement).value) / 100)"
            />
          </div>
        </span>

        <button type="button" class="pb-btn pb-secondary" aria-label="循环播放" @click="soon('循环播放')">
          <!-- 循环播放：同一套 32 网格，viewBox 收紧口径与弹幕三颗相同。 -->
          <svg class="pb-line" viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false">
            <path
              d="M15.986 6.835c1.502 0 2.918.368 4.163 1.018l-2.59-2.59-1.573 1.572zm0 0a9 9 0 00-7.981 13.163m7.981 4.837a8.96 8.96 0 01-4.163-1.019l2.59 2.591 1.573-1.572zm0 0a9 9 0 007.982-13.163"
              stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
            />
          </svg>
        </button>
        <button type="button" class="pb-btn" aria-label="全屏" @click="emit('fullscreen')">
          <svg class="pb-line" viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false">
            <path
              d="M6 12V8.5A2.5 2.5 0 018.5 6H12M20 6h3.5A2.5 2.5 0 0126 8.5V12M26 20v3.5a2.5 2.5 0 01-2.5 2.5H20M12 26H8.5A2.5 2.5 0 016 23.5V20"
              stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
            />
          </svg>
        </button>
      </div>
    </div>

    <!-- ≤780px 不渲染整条功能栏（设计如此），而自动播放默认静音：
         顶栏「搜索」左边留一颗常驻的静音开关（图标随状态切换），
         点一下取消静音，再点一下重新静音——不能只在静音时才出现，否则没法再关掉声音。 -->
    <button
      v-if="props.active && props.item.type === 'video' && props.item.unlocked !== false && props.player.ready"
      type="button" class="mobile-unmute"
      :aria-label="props.player.muted ? '取消静音' : '静音'"
      :title="props.player.muted ? '取消静音' : '静音'"
      @click="emit('muteToggle')"
    >
      <ImIcon :name="props.player.muted ? 'mute' : 'volume'" :size="22" />
    </button>

    <!-- 图集指示器（§5.4）：胶囊底 + 当前张实心点 + 序号，避免散点贴在画面上看不清。 -->
    <div
      v-if="props.active && props.item.type === 'image'"
      class="gallery-indicator" role="status"
      :aria-label="`第 ${galleryIndex + 1} 张，共 ${props.item.images.length} 张`"
    >
      <span
        v-for="(_, index) in props.item.images" :key="index"
        class="gallery-dot" :class="{ on: index === galleryIndex }"
      />
      <em>{{ galleryIndex + 1 }} / {{ props.item.images.length }}</em>
    </div>

    <ActionRail
      v-if="props.active && !props.clearUi"
      :item="props.item" :avatar="props.avatar"
      :liked="props.liked" :favorited="props.favorited" :following="props.following"
      :watchlisted="props.watchlisted" :gallery-index="galleryIndex"
      :counts="props.counts" :label="props.label"
      @like="emit('like')" @comment="emit('comment')" @favorite="emit('favorite')"
      @share="emit('share')" @follow="emit('follow')"
      @watch-later="emit('watchLater')" @report="emit('report')"
      @notice="emit('notice', $event)"
    />

    <InfoLayer
      v-if="props.active && !props.clearUi"
      :author="props.item.author.display_name || `用户${props.item.author.handle}`" :caption="props.caption"
      :tags="props.tags" :declarations="props.declarations || []"
      :expanded="props.expanded" :poi="props.item.poi"
      :published-at="props.item.published_at"
      :decentralized="props.item.origin === 'external_direct'"
      :danmaku="props.item.type === 'video'"
      @toggle-expand="emit('expand')"
      @danmaku="openMobileDanmaku"
    />

    <!-- 图片控制条（§5.4）：图片没有音轨，只留轮播 / 连播 / 清屏 / 全屏，别让底栏上方空一条。 -->
    <div
      v-if="props.active && props.item.type === 'image'"
      class="player-bar player-bar--image"
      :class="{ 'player-bar--flush': props.navHidden }"
      @click.stop
    >
      <div class="pb-row">
        <button
          type="button" class="pb-btn"
          :aria-label="galleryPlaying ? '暂停轮播' : '自动轮播'"
          :aria-pressed="galleryPlaying" @click="toggleGalleryPlay"
        >
          <!-- 图集轮播的播放 / 暂停：与视频控制条同一套 32 网格字形。 -->
          <svg
            v-if="galleryPlaying" class="pb-line"
            viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false"
          >
            <path d="M12 7v18M20 7v18" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
          </svg>
          <svg
            v-else class="pb-line"
            viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false"
          >
            <path
              d="M11.5 8L24.5 16l-13 8z"
              stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
            />
          </svg>
        </button>
        <span class="pb-spacer" />
        <button
          v-if="props.autoplay !== undefined" type="button" class="pb-toggle"
          :class="{ on: props.autoplay }" :aria-pressed="!!props.autoplay"
          aria-label="连播" @click="emit('autoplayToggle')"
        >
          <span class="pb-switch" /><span>连播</span>
        </button>
        <button
          v-if="props.clearUi !== undefined" type="button" class="pb-toggle"
          :class="{ on: props.clearUi }" :aria-pressed="!!props.clearUi"
          aria-label="清屏" @click="emit('clearToggle')"
        >
          <span class="pb-switch" /><span>清屏</span>
        </button>
        <button type="button" class="pb-btn" aria-label="全屏" @click="toggleImageFullscreen">
          <svg class="pb-line" viewBox="3 3 26 26" fill="none" aria-hidden="true" focusable="false">
            <path
              d="M6 12V8.5A2.5 2.5 0 018.5 6H12M20 6h3.5A2.5 2.5 0 0126 8.5V12M26 20v3.5a2.5 2.5 0 01-2.5 2.5H20M12 26H8.5A2.5 2.5 0 016 23.5V20"
              stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
            />
          </svg>
        </button>
      </div>
    </div>

    <!-- 移动端弹幕输入条：由作者名上方的「弹」唤起，进入即聚焦（§6.3）。 -->
    <div v-if="mobileDanmaku" class="dm-sheet" role="dialog" aria-label="发送弹幕" @click.stop>
      <span class="dm-sheet-tag" aria-hidden="true">弹</span>
      <input
        ref="mobileInput" v-model="danmakuInput" maxlength="30"
        enterkeyhint="send" placeholder="发一条友好的弹幕吧" aria-label="发送弹幕"
        @keyup.enter="sendMobileDanmaku"
      />
      <button
        type="button" class="dm-sheet-face" :class="{ on: danmakuEmojiOpen }"
        :aria-expanded="danmakuEmojiOpen" aria-label="插入表情"
        @click="toggleDanmakuEmoji"
      >
        <ImIcon name="face" :size="20" />
      </button>
      <EmojiPanel v-if="danmakuEmojiOpen" emoji-only @pick="insertDanmakuEmoji" />
    </div>

  </article>
</template>

<style scoped>
.item {
  position: relative;
  height: 100dvh;
  scroll-snap-align: start;
  overflow: hidden;
  background: var(--vp-im-bg);
}
/* PC 端底栏收起时，左右两侧（信息层 / 操作栏）跟着落到控制条上方：
   控制条贴底后高约 51px，两侧距底 65px 正好留 14px；有底栏时仍走令牌的 126px。
   移动端不匹配媒体查询，维持 78 / 74 的原值。 */
@media (min-width: 781px) {
  .item.nav-hidden {
    --vp-im-action-rail-offset-bottom: 65px;
    --vp-im-info-offset-bottom: 65px;
  }
}
/* 不创建独立层叠上下文：图集指示器需在边缘渐变遮罩之上，而画面本身仍在遮罩之下。 */
.media-slot { position: absolute; inset: 0; }
.poster, .poster-fallback {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: contain;
  background: var(--vp-im-bg);
}
.poster-fallback { display: grid; place-items: center; color: var(--vp-im-text-secondary); font-size: 13px; }
:deep(.feed-video) {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: contain;
  background: transparent;
}
/* 横屏源在竖比例视口：cover 裁两侧（≤20%）消除上下黑边；竖屏源仍 contain。 */
.media-slot.fit-cover :deep(.feed-video) {
  object-fit: cover;
}
.scrim { position: absolute; left: 0; right: 0; pointer-events: none; z-index: 1; }
.scrim-top { top: 0; height: 140px; background: var(--vp-im-scrim-top); }
.scrim-bottom { bottom: 0; height: 300px; background: var(--vp-im-scrim-bottom); }
.center-feedback {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  z-index: var(--vp-im-z-player);
  pointer-events: none;
}
.flash {
  display: grid;
  place-items: center;
  width: 76px;
  height: 76px;
  border-radius: 50%;
  background: rgba(10, 10, 20, 0.5);
  color: #fff;
  animation: pop var(--vp-im-motion-enter) var(--vp-ease-out);
}
.flash :deep(svg) { color: var(--vp-im-accent); }
@keyframes pop { from { transform: scale(0.7); opacity: 0; } to { transform: scale(1); opacity: 1; } }
.retry {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 18px;
  border-radius: 999px;
  color: var(--vp-im-text-primary);
  font-size: 13px;
  cursor: pointer;
  pointer-events: auto;
}
.loading { padding: 10px 16px; border-radius: 999px; background: rgba(10,10,20,.55); font-size: 12px; }

.gallery-indicator {
  position: absolute;
  left: 50%;
  bottom: calc(268px + env(safe-area-inset-bottom));
  transform: translateX(-50%);
  z-index: var(--vp-im-z-controls);
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border-radius: 999px;
  background: rgba(10, 10, 20, 0.62);
  -webkit-backdrop-filter: blur(8px);
  backdrop-filter: blur(8px);
  pointer-events: none;
}
.gallery-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.45);
}
.gallery-dot.on { width: 14px; border-radius: 3px; background: var(--vp-im-accent); }
.gallery-indicator em {
  margin-left: 6px;
  font-style: normal;
  font-size: 12px;
  color: var(--vp-im-text-primary);
}
/* ── 播放控制条（视频与底栏之间）────────────────────────────
   一条横向玻璃条：播放/时间、弹幕开关与输入、连播/清屏、清晰度/倍速、
   画中画/音量/循环/全屏。倍速、清晰度、音量改成条上的弹出层，
   不再用会贴到底栏下面的浮层。 */
.player-bar {
  position: absolute;
  /* 左右通栏：与底栏连成一片，两侧不留露画面的缝。 */
  left: 0;
  right: 0;
  /* 紧贴底栏顶边（底栏 8+44+8+border = 61），中间不留一条露画面的缝。 */
  bottom: calc(61px + env(safe-area-inset-bottom));
  z-index: calc(var(--vp-im-z-controls) + 1);
  padding: 6px 12px 0;
  border: 0;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 0;
  background: rgba(10, 10, 20, 0.62);
  -webkit-backdrop-filter: blur(10px) saturate(120%);
  backdrop-filter: blur(10px) saturate(120%);
  color: var(--vp-im-text-primary);
}
/* PC 端底栏在播放时收起：控制条同步落到屏幕最底部，消除它下面那条 61px 空区；
   暂停时回到 61px 贴住底栏顶边。过渡时长与底栏收起一致，切换不会跳一下。
   移动端（≤780px）控制条本就隐藏，这条规则不生效。 */
@media (min-width: 781px) {
  .player-bar { transition: bottom 200ms ease; }
  .player-bar--flush { bottom: 0; }
}
/* 进度线放在条内顶部：贴在条外会被视频画面吃掉，2px 的线根本看不清。 */
.pb-progress {
  position: absolute;
  left: 8px;
  right: 8px;
  top: 0;
  height: 6px;
  display: flex;
  align-items: center;
  cursor: pointer;
}
.pb-track {
  width: 100%;
  height: 2px;
  border-radius: 1px;
  background: rgba(255, 255, 255, 0.28);
  overflow: hidden;
}
.pb-fill { display: block; height: 100%; background: var(--vp-im-accent); }
.pb-progress:hover .pb-track { height: 4px; }
.pb-row { display: flex; align-items: center; gap: 4px; height: 44px; }
/* 图片条没有播放/时间/弹幕，用弹性空档把右侧的通用开关顶到右端。 */
.pb-spacer { flex: 1 1 auto; }
.player-bar--image { padding: 0 10px; }
/* 无操作 1.5 秒后的淡出：**只压暗下方这条功能条**，右侧操作栏、作者信息、图集指示器都不动 ——
   它们本来就不抢视线，压暗反而看不清是谁的作品、有多少赞。
   不隐藏也不禁用点击：观众想看控件时动一下鼠标就回来。 */
.player-bar {
  transition: opacity 240ms ease;
}
.item.is-idle .player-bar {
  opacity: 0.22;
}
@media (prefers-reduced-motion: reduce) {
  .player-bar { transition: none; }
}
.player-bar--image .pb-row { height: 44px; }
.pb-btn {
  flex: none;
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  padding: 0;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: inherit;
  cursor: pointer;
}
.pb-btn:hover { background: rgba(255, 255, 255, 0.1); }
.pb-time {
  flex: none;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.pb-word {
  position: relative;
  flex: none;
  height: 30px;
  min-width: 30px;
  padding: 0 6px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  /* 清晰度 / 倍速也走控制条主色：与两侧图标统一，开态由 .pb-word.on 覆盖成品牌粉。 */
  color: var(--vp-im-text-primary);
  font-size: 13px;
  cursor: pointer;
}
.pb-word:hover { background: rgba(255, 255, 255, 0.1); }
/* 图标型按钮（弹幕开关 / 弹幕设置）：与播放 / 音量那几颗 30px 方钮同尺寸，不再吃文字内边距。 */
.pb-word.pb-icon { display: grid; place-items: center; padding: 0; }
/* 开 / 关 / 设置三颗设计稿图标共用一个尺寸，保证视觉大小完全一致。 */
.pb-word .pb-danmaku { display: block; width: 18px; height: 18px; }
/* 控制条里内联的 32 网格图标（小窗 / 循环）：与弹幕三颗同尺寸，避免 ImIcon 的 24 格与它们混排时高低不一。 */
.pb-line { display: block; width: 18px; height: 18px; }
.pb-word.on { color: var(--vp-im-accent); }
.pb-input {
  position: relative;
  flex: 1 1 auto;
  min-width: 76px;
  display: flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 10px;
  border-radius: 8px;
  /* 透明边框只为焦点态留位置，避免 :focus-within 改颜色时产生 1px 位移。 */
  border: 1px solid transparent;
  box-sizing: border-box;
  background: rgba(255, 255, 255, 0.1);
  color: var(--vp-im-text-secondary);
  transition: border-color 160ms ease, background-color 160ms ease;
}
/* 表情入口：只做图标提亮，不画悬浮灰底（与评论框同一口径）。 */
.pb-face {
  flex: none;
  display: grid;
  place-items: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--vp-im-text-secondary);
  cursor: pointer;
}
.pb-face:hover, .pb-face.on { color: var(--vp-im-text-primary); }
/* 表情按钮在输入区最左端，面板要贴着它上方展开。EmojiPanel 默认 right:0
   是给评论的窄锚点准备的；这里 .pb-input 有几百 px，靠右挂会离按钮很远。 */
.pb-input :deep(.emoji-panel) {
  left: 0;
  right: auto;
  width: min(340px, calc(100vw - 40px));
}
.pb-input input {
  flex: 1;
  min-width: 0;
  border: 0;
  background: transparent;
  color: var(--vp-im-text-primary);
  font-size: 13px;
  outline: none;
}
.pb-input input::placeholder { color: rgba(255, 255, 255, 0.42); }
/* 与移动端 .dm-sheet 同一口径：整条已经是输入态，内部再套一圈全局粉色
   focus-visible 环会像表单报错；焦点改由外层边框/底色提亮表达。 */
.pb-input input:focus-visible { box-shadow: none; }
.pb-input:focus-within {
  border-color: rgba(255, 255, 255, 0.28);
  background: rgba(255, 255, 255, 0.14);
}
.pb-send {
  flex: none;
  height: 30px;
  padding: 0 12px;
  border: 0;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.16);
  color: var(--vp-im-text-primary);
  font-size: 12px;
  cursor: pointer;
}
.pb-send:disabled { opacity: 0.45; cursor: not-allowed; }
.pb-toggle {
  flex: none;
  display: flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 6px;
  border: 0;
  background: transparent;
  /* 连播 / 清屏的文字也走控制条主色：开关状态靠左侧滑块（粉色 / 灰色）区分，不靠文字深浅。 */
  color: var(--vp-im-text-primary);
  font-size: 12px;
  cursor: pointer;
}
.pb-switch {
  position: relative;
  width: 24px;
  height: 14px;
  border-radius: 7px;
  background: rgba(255, 255, 255, 0.24);
  transition: background var(--vp-im-motion-standard) var(--vp-ease-out);
}
.pb-switch::after {
  content: '';
  position: absolute;
  left: 2px;
  top: 2px;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: #fff;
  transition: transform var(--vp-im-motion-standard) var(--vp-ease-out);
}
.pb-toggle.on .pb-switch { background: var(--vp-im-accent); }
.pb-toggle.on .pb-switch::after { transform: translateX(10px); }
.pb-anchor { position: relative; display: inline-flex; flex: none; }
.pb-pop {
  position: absolute;
  right: 0;
  bottom: calc(100% + 8px);
  z-index: 1;
  display: flex;
  gap: 4px;
  padding: 6px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 10px;
  background: rgba(18, 18, 24, 0.96);
  box-shadow: 0 12px 30px rgba(0, 0, 0, 0.5);
}
.pb-pop button {
  padding: 6px 10px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--vp-im-text-primary);
  font-size: 12px;
  white-space: nowrap;
  cursor: pointer;
}
.pb-pop button:hover { background: rgba(255, 255, 255, 0.1); }
.pb-pop button.on { background: var(--vp-im-accent); color: var(--vp-im-on-accent); }
.pb-pop-volume { width: 132px; padding: 12px; }
.pb-pop-volume input { width: 100%; accent-color: var(--vp-im-accent); }
/* 弹层底边与按钮顶边之间有 8px 空隙，鼠标走过去会短暂落在命中区之外并触发
   mouseleave；用一条与按钮等宽的透明桥接条补上，让路径始终在 .pb-anchor 的后代里。
   只盖按钮正上方 30px，不伸到左边其它按钮上。 */
.pb-pop-volume::after {
  content: '';
  position: absolute;
  right: 0;
  top: 100%;
  width: 30px;
  height: 10px;
}

/* 弹幕层：从右向左滚动，按 lane 分轨（§6.3）。 */
.danmaku-layer {
  position: absolute;
  left: 0;
  right: 0;
  top: 0;
  bottom: calc(120px + env(safe-area-inset-bottom));
  z-index: var(--vp-im-z-player);
  overflow: hidden;
  pointer-events: none;
}
.danmaku {
  position: absolute;
  right: 0;
  white-space: nowrap;
  font-size: 16px;
  line-height: 1.2;
  color: #fff;
  text-shadow: 0 1px 3px rgba(0, 0, 0, 0.8);
  animation: danmaku-run 8s linear both;
}
@keyframes danmaku-run {
  from { transform: translateX(100%); }
  to { transform: translateX(calc(-100vw - 100%)); }
}
@media (prefers-reduced-motion: reduce) {
  .danmaku { animation: none; left: 16px; }
}
/* 移动端不再放整条功能栏：播放/音量交给系统与手势，
   弹幕走作者名上方的「弹」→ 底部输入条（参考移动端的克制布局）。 */
@media (max-width: 780px) {
  .player-bar { display: none; }

  /* 功能条在手机上不渲染，静音入口放在顶栏「搜索」左边（同一行、44px 见方的图标位），
     不压作者信息、不压右侧按钮列，也不挡画面中间。 */
  .mobile-unmute {
    position: absolute;
    top: calc(env(safe-area-inset-top) + 10px);
    right: 68px;
    z-index: var(--vp-im-z-controls);
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    color: #fff;
    cursor: pointer;
  }
  .mobile-unmute:active { background: rgba(255, 255, 255, 0.12); }
}

/* 移动端弹幕输入条（由信息层的「弹」唤起）。 */
.dm-sheet {
  position: fixed;
  left: 8px;
  right: 8px;
  /* 浮在底栏上方（底栏 61 + 8），不盖住主导航。 */
  bottom: calc(69px + env(safe-area-inset-bottom));
  z-index: var(--vp-im-z-toast);
  display: flex;
  align-items: center;
  gap: 8px;
  height: 52px;
  padding: 0 10px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  background: rgba(18, 18, 24, 0.96);
  box-shadow: 0 12px 30px rgba(0, 0, 0, 0.45);
}
.dm-sheet-tag {
  flex: none;
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.1);
  color: var(--vp-im-accent);
  font-size: 14px;
}
.dm-sheet input {
  flex: 1;
  min-width: 0;
  height: 36px;
  border: 0;
  background: transparent;
  color: var(--vp-im-text-primary);
  font-size: 14px;
  outline: none;
}
.dm-sheet input::placeholder { color: rgba(255, 255, 255, 0.42); }
/* 整条已经是输入态，内部再套一圈粉色焦点环会像报错；焦点改由条的边框表达。 */
.dm-sheet input:focus-visible { box-shadow: none; }
.dm-sheet:focus-within { border-color: rgba(255, 255, 255, 0.28); }
.dm-sheet-face {
  flex: none;
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--vp-im-text-secondary);
  cursor: pointer;
}
.dm-sheet-face.on { color: var(--vp-im-accent); }
/* 移动端输入条本身就是定位锚点：面板横向铺满整条，不按桌面 340px 卡片靠右挂。 */
.dm-sheet :deep(.emoji-panel) { left: 0; right: 0; width: auto; }
@media (min-width: 781px) {
  .dm-sheet { display: none; }
}
</style>

