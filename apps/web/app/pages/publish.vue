<script setup lang="ts">
useSeoMeta({ robots: 'noindex,nofollow' })
// M1 收尾 · 桌面发布页（Page 3 深色后台基线）
// 视频字节由浏览器经预签名 URL 直传对象存储，不经过 Go API 或 Nuxt。
// 链路：票据 → 分片 PUT(ETag) → 幂等完成 → Worker 转码 → 填写元数据 → 发布 → 播放签名。
import { canWriteContentLabels, contentLabelPatch, type ContentLabel, type ContentLabelHydration } from '~/composables/useFeed'
import { normalizePricing, priceInput, type AccessMode } from '~/utils/pricing'
import { runIndependentSteps } from '~/utils/draftRestore'
import { sha256File } from '~/utils/sha256'
import { clearUploadSession, readUploadSession, writeUploadSession } from '~/utils/uploadSession'
interface Me { user_id: number; handle: string; roles: string[] }
interface Profile { handle: string; display_name: string; avatar_url: string }
interface PresignedPart { part_number: number; url: string }
interface CompletedPart { part_number: number; etag: string }
interface Ticket {
  upload_job_id: number; content_id: number; object_key: string; upload_id: string
  part_size: number; parts: PresignedPart[]; expires_at: string; deduplicated?: boolean
  resumed?: boolean; completed_parts?: CompletedPart[]
}
interface UploadStatus {
  upload_job_id: number; content_id: number; upload_status: string
  transcode_job_id?: number; transcode_status?: string; last_error?: string
}
interface PlaybackFile { key: string; kind: string; content_type: string; byte_size: number; url: string }
interface Playback {
  status: string; mode: string; signed: boolean; duration_ms: number
  renditions: string[]; files: PlaybackFile[]; media_url?: string; poster_url?: string
  playlists?: Record<string, string>; expires_at?: string
}

const { api, upload, getMe, logout, clearCsrf } = useApi()

const { open: openAuthDialog } = useAuthDialog()
const { preferences, load: loadPreferences } = usePreferences()
const route = useRoute()

const ALLOWED_MIME = new Set([
  'video/mp4', 'video/quicktime', 'video/webm',
  'video/x-matroska', 'video/x-msvideo', 'video/mpeg',
])
const MAX_BYTES = 2 * 1024 * 1024 * 1024

const me = ref<Me | null>(null)
const profile = ref<Profile | null>(null)
const checking = ref(true)
const file = ref<File | null>(null)
const title = ref('')
const description = ref('')
const visibility = ref('public')
const scheduledAt = ref('')
// §8.1 字段规格：话题标签、POI；§6.1：草稿自动保存（防抖）与复用。
interface POIValue { name: string; address: string }
const topicIds = ref<number[]>([])
const topicHydration = ref<'idle' | 'loading' | 'ready' | 'error'>('idle')
const topicsBlocked = computed(() => !!draftId.value && topicHydration.value !== 'ready')
const labelOptions = ref<ContentLabel[]>([])
const labelSlug = ref('')
const labelsLoading = ref(false)
const labelsError = ref('')
const labelHydration = ref<ContentLabelHydration>('idle')
const draftLabelError = ref('')
const labelsBlocked = computed(() => !canWriteContentLabels(draftId.value, labelHydration.value))
const accessMode = ref<AccessMode>('free')
const priceText = ref('')
const pricingHydration = ref<'idle' | 'loading' | 'ready' | 'error'>('idle')
const draftPricingError = ref('')
const pricingBlocked = computed(() => !!draftId.value && pricingHydration.value !== 'ready')
const poi = ref<POIValue | null>(null)
const draftId = ref<number | null>(null)
const draftStatus = ref('')
const savingDraft = ref(false)
// §8.1 图集发布：与视频模式共用字段与设置，切换的是媒体输入与提交链路。
type PublishMode = 'video' | 'image' | 'decentralized'
interface GalleryItem {
  id: number; position: number; url: string
  mime_type: string; byte_size: number
}
const mode = ref<PublishMode>('video')
// 去中心化（在线地址）：用户粘贴在线视频地址，前端用隐藏 <video> 探测访问状态
// （可播 / 不可播 + 时长 + 分辨率），视频不落存储、发布后通过该地址播放。
// 媒体元素拉 metadata 不受 CORS 限制，跨域地址也能探测。
const sourceLink = ref('')
const linkError = ref('')
const probeState = ref<'idle' | 'probing' | 'ok' | 'fail'>('idle')
const probeInfo = ref<{ duration: number; width: number; height: number } | null>(null)
const probeMessage = ref('')
const probeSource = ref('')
let probeVideo: HTMLVideoElement | null = null
let probeTimer: ReturnType<typeof setTimeout> | null = null

watch(sourceLink, () => {
  // 链接一改，旧检测结果作废，等下次「检测」。
  probeState.value = 'idle'
  probeInfo.value = null
  probeMessage.value = ''
  linkError.value = ''
})

function cleanupProbe() {
  if (probeTimer) { clearTimeout(probeTimer); probeTimer = null }
  if (probeVideo) {
    // 先摘掉回调再清 src：清 src 本身会触发 error 事件，
    // 不摘的话刚写入的成功结果会被它覆盖成「不可播放」。
    probeVideo.onloadedmetadata = null
    probeVideo.onerror = null
    probeVideo.removeAttribute('src')
    probeVideo = null
  }
}

function finishProbe(ok: boolean, message = '', info?: { duration: number; width: number; height: number }) {
  cleanupProbe()
  if (ok && info) {
    probeInfo.value = info
    try { probeSource.value = new URL(sourceLink.value.trim()).hostname.replace(/^www\./, '') } catch { probeSource.value = '' }
    probeState.value = 'ok'
  } else {
    probeMessage.value = message || '地址无法访问'
    probeState.value = 'fail'
  }
}

function probeLink() {
  const raw = sourceLink.value.trim()
  if (!raw || busy.value) return
  try {
    const url = new URL(raw)
    if (url.protocol !== 'https:' && url.protocol !== 'http:') throw new Error('protocol')
  } catch {
    probeState.value = 'idle'
    probeInfo.value = null
    probeMessage.value = ''
    linkError.value = '地址格式不对，请粘贴完整的在线视频地址（https://…）'
    return
  }
  linkError.value = ''
  probeInfo.value = null
  probeMessage.value = ''
  probeState.value = 'probing'
  cleanupProbe()
  const video = document.createElement('video')
  video.preload = 'metadata'
  video.muted = true
  probeVideo = video
  // 15s 兜底：断链可能长时间不回包；失败（404 / 不是视频）走 error 事件。
  probeTimer = setTimeout(() => finishProbe(false, '检测超时：地址长时间无响应'), 15000)
  video.onloadedmetadata = () => {
    finishProbe(true, '', { duration: video.duration, width: video.videoWidth, height: video.videoHeight })
  }
  video.onerror = () => finishProbe(false, '地址无法访问，或不是可播放的视频文件')
  video.src = raw
  video.load()
}

function formatDuration(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return '0:00'
  const total = Math.round(seconds)
  const h = Math.floor(total / 3600)
  const m = Math.floor((total % 3600) / 60)
  const s = total % 60
  return h ? `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}` : `${m}:${String(s).padStart(2, '0')}`
}
const galleryState = ref({ count: 0, ready: 0, busy: false, valid: false, coverUrl: '' })
const galleryRef = ref<{
  hydrate: (items: GalleryItem[]) => void
  reset: () => void
  orderedIds: () => number[]
} | null>(null)
const publishedSlug = ref('')
// 发布响应里的审核状态：pending = 待审核（暂不出现在公开页），approved = 已公开。
const publishedReview = ref('')
const settingsRef = ref<{ scheduleError: string } | null>(null)
const topicPickerRef = ref<{ hydrate: (items: { id: number; slug: string; name: string; status: string }[]) => void } | null>(null)
const busy = ref(false)
const stage = ref('待上传')
// 按钮的阶段感知文案（§8.1 上传进度可见）：用户视线在按钮上，进度不在下方进度区时也能看到进展。
const busyLabel = computed(() => {
  if (!busy.value) return mode.value === 'image' ? '发布图集' : mode.value === 'decentralized' ? '发布' : '上传并发布'
  const part = stage.value.match(/^上传分片 (\d+)\/(\d+)$/)
  if (part) return `上传中 ${Math.round(((Number(part[1]) - 1) / Number(part[2])) * 100)}%`
  if (stage.value.startsWith('转码状态')) return '转码中…'
  if (stage.value === '提交转码任务') return '提交转码任务…'
  if (stage.value === '保存作品信息' || stage.value === '创建上传票据') return '准备上传…'
  if (stage.value === '上传图集' || stage.value.startsWith('图集图片')) return '上传图片中…'
  return '处理中…'
})
const progress = ref(0)
const uploadedBytes = ref(0)
// 「2 · 处理进度」的显隐：只有真有上传动作（视频选了文件、图集有图在传或未就绪）
// 才出现；发布完成的结果块也挂在这节里，发布后必须保持可见。
const progressVisible = computed(() => {
  if (busy.value || published.value) return true
  if (mode.value === 'video') return !!file.value || !!playback.value
  if (mode.value === 'decentralized') return false
  return galleryState.value.busy || galleryState.value.ready < galleryState.value.count
})
const progressValue = computed(() => {
  if (mode.value === 'image') {
    const total = galleryState.value.count
    return total > 0 ? Math.round((galleryState.value.ready / total) * 100) : 0
  }
  return progress.value
})
const progressText = computed(() => {
  if (mode.value === 'image') {
    return `${galleryState.value.ready}/${galleryState.value.count} 张图片已就绪`
  }
  const total = file.value ? formatBytes(file.value.size) : '0 B'
  return `${formatBytes(uploadedBytes.value)} / ${total} · ${progress.value}%`
})
const logs = ref<string[]>([])
const errorText = ref('')
const published = ref(false)
const playback = ref<Playback | null>(null)

async function loadLabelOptions() {
  labelsLoading.value = true
  labelsError.value = ''
  try {
    const data = await api<{ items: ContentLabel[] }>('/api/v1/content-labels')
    labelOptions.value = data.items || []
  } catch (error) {
    labelsError.value = errorMessage(error)
  } finally {
    labelsLoading.value = false
  }
}

async function loadDraftLabels(id: number) {
  labelHydration.value = 'loading'
  draftLabelError.value = ''
  try {
    const detail = await api<{ declarations?: ContentLabel[] }>(`/api/v1/contents/${id}`)
    labelSlug.value = detail.declarations?.[0]?.slug || ''
    labelHydration.value = 'ready'
  } catch (error) {
    labelHydration.value = 'error'
    draftLabelError.value = errorMessage(error)
  }
}

async function loadDraftPricing(id: number) {
  pricingHydration.value = 'loading'
  draftPricingError.value = ''
  try {
    const pricing = await api<{ access_mode: AccessMode; price_amount: number }>(`/api/v1/contents/${id}/pricing`)
    accessMode.value = pricing.access_mode || 'free'
    priceText.value = priceInput(accessMode.value, pricing.price_amount || 0)
    pricingHydration.value = 'ready'
  } catch (error) {
    pricingHydration.value = 'error'
    draftPricingError.value = errorMessage(error)
  }
}

async function retryDraftPricing() {
  if (draftId.value) await loadDraftPricing(draftId.value)
}

async function persistPricing(id = draftId.value): Promise<boolean> {
  if (!id || mode.value === 'decentralized') return true
  const pricing = normalizePricing(accessMode.value, priceText.value)
  await api(`/api/v1/contents/${id}/pricing`, {
    method: 'PUT', body: { access_mode: pricing.access_mode, amount: pricing.amount },
  })
  pricingHydration.value = 'ready'
  return true
}

function retryDraftLabels() {
  if (draftId.value) void loadDraftLabels(draftId.value)
}

async function loadDraftTopics(id: number) {
  topicHydration.value = 'loading'
  try {
    const topics = await api<{ items: Array<{ id: number; slug: string; name: string; status: string }> }>(
      `/api/v1/contents/${id}/topics`,
    )
    if (draftId.value !== id) return
    topicPickerRef.value?.hydrate(topics.items || [])
    topicIds.value = (topics.items || []).map((item) => item.id)
    topicHydration.value = 'ready'
  } catch (error) {
    if (draftId.value === id) topicHydration.value = 'error'
    throw error
  }
}

async function retryDraftTopics() {
  if (!draftId.value || topicHydration.value !== 'error') return
  try {
    await loadDraftTopics(draftId.value)
    draftStatus.value = '话题已恢复'
  } catch {
    draftStatus.value = '话题恢复失败，请稍后重试'
  }
}

onMounted(async () => {
  void loadLabelOptions()
  me.value = await getMe()
  checking.value = false
  if (!me.value) return
  // 侧栏展示真实昵称与头像；拉不到时回退到「用户 + 夜街号」与首字母。
  void loadProfile()
  // 隐私设置里的「新作品默认可见性」在这里生效；单条作品仍可改。
  await loadPreferences()
  visibility.value = preferences.value.defaultVisibility
  await restoreDraft()
})

// 编辑过程自动保存草稿（§6.1）：字段变化防抖 900ms 落库，
// 发布成功后冻结，避免把已发布内容又改回草稿字段。
let draftTimer: ReturnType<typeof setTimeout> | null = null
let restoringDraft = false
watch([title, description, visibility, poi, topicIds, labelSlug, scheduledAt, accessMode, priceText], () => {
  if (restoringDraft || published.value || busy.value) return
  if (draftTimer) clearTimeout(draftTimer)
  draftTimer = setTimeout(() => { void saveDraft() }, 900)
})
onBeforeUnmount(() => {
  if (draftTimer) clearTimeout(draftTimer)
  cleanupProbe()
  if (localPreviewUrl.value) URL.revokeObjectURL(localPreviewUrl.value)
})

function draftPayload() {
  return {
    title: title.value,
    description: description.value,
    visibility: visibility.value,
    poi: poi.value ? { name: poi.value.name, address: poi.value.address } : {},
    scheduled_at: scheduledAt.value || null,
    ...contentLabelPatch(draftId.value, labelHydration.value, labelSlug.value),
  }
}

async function saveDraft(force = false): Promise<boolean> {
  // 去中心化：地址检测通过才落库，避免把失效地址存成草稿。
  const decentralized = mode.value === 'decentralized'
  if (decentralized && probeState.value !== 'ok') return false
  if (!me.value || busy.value || savingDraft.value) return false
  if (labelsBlocked.value) {
    draftStatus.value = draftLabelError.value || '正在读取自主声明，请稍候…'
    return false
  }
  if (topicsBlocked.value) {
    draftStatus.value = topicHydration.value === 'loading' ? '正在读取话题，请稍候…' : '话题恢复失败，请重试后再保存或发布'
    return false
  }
  if (pricingBlocked.value) {
    draftStatus.value = draftPricingError.value || '正在读取定价设置，请稍候…'
    return false
  }
  const hasContent = title.value.trim() || description.value.trim()
    || topicIds.value.length || labelSlug.value.trim() || accessMode.value !== 'free' || (mode.value === 'image' && galleryState.value.count > 0)
    || (decentralized && !!sourceLink.value.trim())
  if (!draftId.value && !hasContent && !force) return false
  savingDraft.value = true
  draftStatus.value = '正在自动保存草稿…'
  try {
    if (!draftId.value) {
      const created = await api<{ id: number }>('/api/v1/contents', {
        method: 'POST',
        body: decentralized
          ? {
              type: 'video', origin: 'external_direct',
              source_url: sourceLink.value.trim(),
              duration_ms: Math.round((probeInfo.value?.duration ?? 0) * 1000),
              title: title.value, description: description.value,
              ...contentLabelPatch(draftId.value, labelHydration.value, labelSlug.value),
            }
          : {
              type: mode.value, title: title.value, description: description.value,
              ...contentLabelPatch(draftId.value, labelHydration.value, labelSlug.value),
            },
      })
      draftId.value = created.id
      labelHydration.value = 'ready'
      topicHydration.value = 'ready'
      pricingHydration.value = 'ready'
    }
    await api(`/api/v1/contents/${draftId.value}`, { method: 'PATCH', body: draftPayload() })
    await api(`/api/v1/contents/${draftId.value}/topics`, {
      method: 'PUT', body: { topic_ids: topicIds.value },
    })
    await persistPricing()
    draftStatus.value = '草稿已保存'
    return true
  } catch (error) {
    // 内容被拒时直接展示服务端理由，别套「保存失败」把真实原因盖住。
    draftStatus.value = errorMessage(error)
    return false
  } finally {
    savingDraft.value = false
  }
}

// 恢复最近一条未发布草稿，避免刷新页面丢内容。
async function restoreDraft() {
  // ?new=1 显式新建（不恢复任何草稿）；?draft=<id> 从草稿箱继续编辑。
  // 两者都没有时，保持「恢复最近一条草稿」的兜底行为，避免刷新丢内容。
  const isNew = route.query.new === '1'
  const requested = Number(route.query.draft || 0)
  if (isNew) return
  restoringDraft = true
  try {
    const data = await api<{ items: Array<{ id: number; type: string; origin?: string; source_url?: string; title: string; description: string; visibility: string; poi?: POIValue; publish_state: string; scheduled_at?: string }> }>(
      '/api/v1/contents/mine?limit=100&state=draft',
    )
    const drafts = (data.items || []).filter((item) => item.publish_state === 'draft')
    let draft = drafts[0]
    let statusText = drafts.length ? '已恢复上次的草稿' : ''
    if (requested > 0) {
      draft = drafts.find((item) => item.id === requested)
      if (!draft) {
        // 不存在 / 属于他人 / 已删除 / 已发布：明确提示，不静默打开空白页
        draftStatus.value = '该草稿不存在或已被删除，已为你打开新建页面'
        return
      }
      statusText = '已从草稿箱恢复'
    }
    if (!draft) return
    draftId.value = draft.id
    // 去中心化草稿：进直链模式并自动重测一遍可访问性。
    if (draft.origin === 'external_direct') {
      mode.value = 'decentralized'
      sourceLink.value = draft.source_url || ''
    } else {
      mode.value = draft.type === 'image' ? 'image' : 'video'
    }
    title.value = draft.title || ''
    description.value = draft.description || ''
    visibility.value = draft.visibility || 'public'
    if (draft.poi?.name) poi.value = { name: draft.poi.name, address: draft.poi.address || '' }
    if (draft.scheduled_at) scheduledAt.value = draft.scheduled_at
    const restoreFailures = await runIndependentSteps([
      {
        name: '话题',
        run: () => loadDraftTopics(draft.id),
      },
      {
        name: '图集',
        run: async () => {
          if (mode.value !== 'image') return
          const images = await api<{ items: GalleryItem[] }>(`/api/v1/contents/${draft.id}/images`)
          await nextTick()
          galleryRef.value?.hydrate(images.items || [])
        },
      },
      {
        name: '定价',
        run: () => loadDraftPricing(draft.id),
      },
    ])
    if (mode.value === 'decentralized' && sourceLink.value.trim()) void probeLink()
    await loadDraftLabels(draft.id)
    const restoreMessages = [statusText]
    if (restoreFailures.length) restoreMessages.push(`${restoreFailures.join('、')}恢复失败，请稍后重试`)
    if (labelHydration.value === 'error') restoreMessages.push('自主声明读取失败，请重新加载后再保存或发布')
    if (pricingHydration.value === 'error') restoreMessages.push('定价读取失败，请重新加载后再保存或发布')
    draftStatus.value = restoreMessages.filter(Boolean).join('；')
  } catch { /* 没有草稿或暂不可用时保持空白编辑态 */ }
  finally {
    await nextTick()
    restoringDraft = false
  }
}

// 图集上传前需要一条 type=image 的草稿；组件在第一张图上传时调用。
async function ensureGalleryDraft(): Promise<number | null> {
  if (draftId.value) return draftId.value
  const ok = await saveDraft(true)
  return ok ? draftId.value : null
}

function onGalleryChange(next: { count: number; ready: number; busy: boolean; valid: boolean; coverUrl: string }) {
  galleryState.value = next
}

async function setMode(next: PublishMode) {
  if (next === mode.value || busy.value) return
  // 已有草稿且类型不同：不再复用，让自动保存 / 上传新建对应类型的草稿。
  // 旧草稿保留在草稿箱，不会丢数据。
  if (draftId.value) {
    draftId.value = null
    topicHydration.value = 'idle'
    pricingHydration.value = 'idle'
    draftStatus.value = '已切换发布模式，接下来会保存为一条新草稿'
  }
  if (next === 'decentralized') {
    accessMode.value = 'free'
    priceText.value = ''
  }
  galleryRef.value?.reset()
  pendingCover.value = null
  coverError.value = ''
  // 切出去中心化时旧检测结果作废（输入的链接文字保留，切回来不用重打）。
  probeState.value = 'idle'
  probeInfo.value = null
  probeMessage.value = ''
  linkError.value = ''
  mode.value = next
  errorText.value = ''
  publishedSlug.value = ''
}

async function submitGallery() {
  if (!galleryState.value.valid) {
    errorText.value = galleryState.value.count < 2
      ? '图集至少需要 2 张图片'
      : '请等待全部图片上传完成'
    return
  }
  if (!draftId.value) {
    const ok = await saveDraft(true)
    if (!ok || !draftId.value) { errorText.value = '草稿保存失败，无法发布'; return }
  }
  busy.value = true
  logs.value = []
  progress.value = 0
  stage.value = '发布图集'
  try {
    log(`提交图集 · ${galleryState.value.count} 张图片…`)
    // 拖拽排序是异步 PUT，发布前再兑一次，保证服务端顺序与编辑器一致。
    const ids = galleryRef.value?.orderedIds() || []
    if (ids.length === galleryState.value.count && ids.length >= 2) {
      await api(`/api/v1/contents/${draftId.value}/images/order`, {
        method: 'PUT', body: { ids },
      })
    }
    const publishBody: Record<string, unknown> = {
      visibility: visibility.value,
      poi: poi.value ? { name: poi.value.name, address: poi.value.address } : {},
      ...contentLabelPatch(draftId.value, labelHydration.value, labelSlug.value),
    }
    if (scheduledAt.value) publishBody.scheduled_at = new Date(scheduledAt.value).toISOString()
    const result = await api<{ slug: string; review_status: string }>(
      `/api/v1/contents/${draftId.value}/publish`, { method: 'POST', body: publishBody },
    )
    published.value = true
    publishedSlug.value = result.slug
    publishedReview.value = result.review_status || 'pending'
    draftStatus.value = scheduledAt.value ? '已提交定时发布' : '已发布'
    progress.value = 100
    stage.value = '已完成'
    log('图集发布成功，沉浸流内可左右横滑切换图片')
    // 发布成功后重置草稿引用与图集状态（旧 content 已非 draft）。
    draftId.value = 0
    galleryState.value = { count: 0, ready: 0, busy: false, valid: false, coverUrl: '' }
  } catch (error) {
    stage.value = '失败'
    errorText.value = errorMessage(error)
    log(`失败：${errorMessage(error)}`)
  } finally {
    busy.value = false
  }
}

// 去中心化发布：直链检测通过后建草稿 → 发布，无上传 / 转码环节，
// 观众端直接通过原始链接播放（Contents.origin=external_direct）。
async function submitDecentralized() {
  if (probeState.value !== 'ok') {
    errorText.value = '请先检测地址，确认可播放后再发布'
    return
  }
  errorText.value = ''
  stage.value = '提交在线地址作品'
  // 与视频路径同一纪律：必须在 busy=true 之前保存，忙状态下 saveDraft 会跳过。
  log('先确认草稿已落库…')
  const ok = await saveDraft(true)
  if (!ok || !draftId.value) { errorText.value = '草稿保存失败，无法发布'; return }
  busy.value = true
  logs.value = []
  progress.value = 0
  try {
    const publishBody: Record<string, unknown> = {
      visibility: visibility.value,
      poi: poi.value ? { name: poi.value.name, address: poi.value.address } : {},
      ...contentLabelPatch(draftId.value, labelHydration.value, labelSlug.value),
    }
    if (scheduledAt.value) publishBody.scheduled_at = new Date(scheduledAt.value).toISOString()
    const result = await api<{ slug: string; review_status: string }>(
      `/api/v1/contents/${draftId.value}/publish`, { method: 'POST', body: publishBody },
    )
    published.value = true
    publishedSlug.value = result.slug
    publishedReview.value = result.review_status || 'pending'
    draftStatus.value = scheduledAt.value ? '已提交定时发布' : '已发布'
    progress.value = 100
    stage.value = '已完成'
    log('发布成功，观众将通过在线地址播放')
    draftId.value = 0
  } catch (error) {
    stage.value = '失败'
    errorText.value = errorMessage(error)
    log(`失败：${errorMessage(error)}`)
  } finally {
    busy.value = false
  }
}

function log(message: string) {
  const time = new Date().toLocaleTimeString('zh-CN', { hour12: false })
  logs.value = [`[${time}] ${message}`, ...logs.value].slice(0, 30)
}

function mimeFor(value: File): string {
  if (value.type) return value.type
  const ext = value.name.split('.').pop()?.toLowerCase() || ''
  const guesses: Record<string, string> = {
    mp4: 'video/mp4', mov: 'video/quicktime', webm: 'video/webm',
    mkv: 'video/x-matroska', avi: 'video/x-msvideo', mpg: 'video/mpeg', mpeg: 'video/mpeg',
  }
  return guesses[ext] || ''
}

function formatBytes(value: number): string {
  if (value < 1024) return `${value} B`
  if (value < 1024 ** 2) return `${(value / 1024).toFixed(1)} KB`
  return `${(value / 1024 ** 2).toFixed(1)} MB`
}

function onFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  file.value = input.files?.[0] || null
  errorText.value = ''
  // 选了新文件 = 全新发布：重置上一单的发布后状态（draftId 已随发布结束，
  // 自动保存跳过、再次上传票据会被拒——见 saveDraft 与 upload 票据校验）。
  published.value = false
  publishedSlug.value = ''
  publishedReview.value = ''
  draftId.value = 0
  topicHydration.value = 'idle'
  stage.value = '待上传'
  progress.value = 0
  logs.value = []
}

// 本地视频预览（§8.1「视频预览可播放校验」）：选完文件即可播放校验画面与声音，
// 并读取时长显示在文件信息里；本地预览不上传任何字节。
const localPreviewUrl = ref('')
const durationText = ref('')
watch(file, (next) => {
  if (localPreviewUrl.value) URL.revokeObjectURL(localPreviewUrl.value)
  localPreviewUrl.value = next && import.meta.client ? URL.createObjectURL(next) : ''
  durationText.value = ''
})
function onPreviewMetadata(event: Event) {
  const video = event.target as HTMLVideoElement
  if (!Number.isFinite(video.duration) || video.duration <= 0) return
  const total = Math.round(video.duration)
  durationText.value = `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`
}

// 视频封面：转码产物 poster 作回退；用户选帧 / 自定义上传先暂存，
// 转码完成后由发布流程写版本化 poster（§8.1），不依赖服务端抽源视频。
const coverUrl = computed(() => playback.value?.poster_url || '')
const pendingCover = ref<{ blob: Blob; previewUrl: string } | null>(null)
const coverError = ref('')
function onCoverChange(payload: { blob: Blob | null; previewUrl: string }) {
  pendingCover.value = payload.blob
    ? { blob: payload.blob, previewUrl: payload.previewUrl }
    : null
  if (payload.blob) coverError.value = ''
}
function onCoverError(message: string) {
  coverError.value = message
}

async function waitForTranscode(uploadJobID: number): Promise<void> {
  for (let i = 0; i < 80; i++) {
    const state = await api<UploadStatus>(`/api/v1/uploads/${uploadJobID}`)
    stage.value = `转码状态：${state.transcode_status || state.upload_status}`
    if (state.transcode_status === 'published') return
    if (state.transcode_status === 'transcode_failed') {
      throw new Error(`转码失败：${state.last_error || '未知原因'}`)
    }
    await new Promise((resolve) => setTimeout(resolve, 1500))
  }
  throw new Error('转码等待超时，请确认 Worker 已启动')
}

async function submit() {
  errorText.value = ''
  playback.value = null
  published.value = false
  publishedSlug.value = ''
  publishedReview.value = ''
  const titleLength = [...title.value].length
  if (titleLength === 0 || titleLength > 30) { errorText.value = '标题需为 1–30 个字符'; return }
  if ([...description.value].length > 200) { errorText.value = '描述不能超过 200 个字符'; return }
  const scheduleError = settingsRef.value?.scheduleError
  if (scheduleError) { errorText.value = scheduleError; return }
  if (labelsBlocked.value) {
    errorText.value = draftLabelError.value || '正在读取自主声明，请稍候再发布'
    return
  }
  if (topicsBlocked.value) {
    errorText.value = '话题恢复失败，请重试后再发布'
    return
  }
  if (pricingBlocked.value) {
    errorText.value = draftPricingError.value || '正在读取定价设置，请稍候再发布'
    return
  }
  if (mode.value !== 'decentralized') {
    try { normalizePricing(accessMode.value, priceText.value) }
    catch (error) { errorText.value = error instanceof Error ? error.message : '价格格式不正确'; return }
  }
  if (mode.value === 'image') { await submitGallery(); return }
  if (mode.value === 'decentralized') { await submitDecentralized(); return }

  const selected = file.value
  if (!selected) { errorText.value = '请先选择视频文件'; return }
  const mime = mimeFor(selected)
  if (!ALLOWED_MIME.has(mime)) { errorText.value = `不支持的格式：${mime || selected.name}`; return }
  if (selected.size > MAX_BYTES) { errorText.value = '文件超过 2 GiB 上限'; return }

  // 必须在 busy=true 之前保存：saveDraft 在忙状态下会跳过，
  // 那样票据就拿不到可复用的草稿 id，会新建一条空 content。
  stage.value = '保存作品信息'
  log('先确认草稿已落库…')
  const saved = await saveDraft(true)
  if (!saved || !draftId.value) {
    errorText.value = draftStatus.value || '草稿保存失败，无法发布'
    return
  }

  busy.value = true
  logs.value = []
  progress.value = 0
  uploadedBytes.value = 0
  try {
    stage.value = '计算文件指纹'
    log('计算 SHA-256，用于重复文件秒传…')
    let checksum = ''
    try {
      checksum = await sha256File(selected)
    } catch (error) {
      log(`文件指纹计算失败，继续普通上传：${errorMessage(error)}`)
    }
    let ticket: Ticket | null = null
    if (checksum && typeof sessionStorage !== 'undefined') {
      const saved = readUploadSession(sessionStorage, checksum, selected)
      if (saved && saved.contentId === draftId.value) {
        stage.value = '恢复上传会话'
        log(`发现未完成上传 #${saved.uploadJobId}，正在读取已上传分片…`)
        try {
          ticket = await api<Ticket>(`/api/v1/uploads/${saved.uploadJobId}/resume`, { method: 'POST' })
          log(`已恢复 ${ticket.completed_parts?.length || 0} 个分片，只上传缺失部分`)
        } catch {
          clearUploadSession(sessionStorage, checksum)
          ticket = null
        }
      }
    }
    if (!ticket) {
      const ticketBody: Record<string, unknown> = {
        content_type: mime,
        byte_size: selected.size,
        idempotency_key: crypto.randomUUID(),
      }
      if (checksum) ticketBody.checksum = checksum
      // 复用自动保存的草稿，避免上传票据再建一条空 content（§6.1）。
      if (draftId.value) ticketBody.content_id = draftId.value
      stage.value = '创建上传票据'
      log('创建幂等上传票据…')
      ticket = await api<Ticket>('/api/v1/uploads', {
        method: 'POST',
        body: ticketBody,
      })
    }
    log(`票据 #${ticket.upload_job_id} · ${ticket.parts.length} 个分片 · 每片 8 MiB`)
    if (!ticket.deduplicated && checksum && typeof sessionStorage !== 'undefined') {
      writeUploadSession(sessionStorage, checksum, selected, {
        uploadJobId: ticket.upload_job_id,
        contentId: ticket.content_id,
      })
    }

    const parts: CompletedPart[] = [...(ticket.completed_parts || [])]
    const completed = new Set(parts.map((part) => part.part_number))
    const partBytes = (partNumber: number) => Math.max(0, Math.min(
      ticket!.part_size,
      selected.size - (partNumber - 1) * ticket!.part_size,
    ))
    uploadedBytes.value = parts.reduce((total, part) => total + partBytes(part.part_number), 0)
    progress.value = Math.round((uploadedBytes.value / selected.size) * 100)
    if (ticket.deduplicated) {
      stage.value = '已命中重复文件，跳过上传'
      log('服务端已有同一文件，复用源对象')
      uploadedBytes.value = selected.size
      progress.value = 100
    } else {
      for (const part of ticket.parts) {
        if (completed.has(part.part_number)) continue
        stage.value = `上传分片 ${part.part_number}/${ticket.parts.length}`
        const start = (part.part_number - 1) * ticket.part_size
        const end = Math.min(start + ticket.part_size, selected.size)
        const chunk = await selected.slice(start, end).arrayBuffer()
        const response = await fetch(part.url, { method: 'PUT', body: chunk })
        if (!response.ok) {
          throw new Error(`分片 ${part.part_number} 上传失败：HTTP ${response.status}`)
        }
        const etag = response.headers.get('ETag')
        if (!etag) {
          throw new Error(`分片 ${part.part_number} 未返回 ETag（检查对象存储 CORS 暴露头）`)
        }
        parts.push({ part_number: part.part_number, etag })
        completed.add(part.part_number)
        uploadedBytes.value = end
        progress.value = Math.round((end / selected.size) * 100)
        if (checksum && typeof sessionStorage !== 'undefined') {
          writeUploadSession(sessionStorage, checksum, selected, {
            uploadJobId: ticket.upload_job_id,
            contentId: ticket.content_id,
          })
        }
      }
    }

    stage.value = '提交转码任务'
    log(`${parts.length} 个分片直传完成，提交幂等完成请求…`)
    await api<{ transcode_job_id: number }>(`/api/v1/uploads/${ticket.upload_job_id}/complete`, {
      method: 'POST', body: { parts },
    })
    if (checksum && typeof sessionStorage !== 'undefined') clearUploadSession(sessionStorage, checksum)
    log('任务已入队（PostgreSQL 为事实源，Redis Stream 仅唤醒）')

    await waitForTranscode(ticket.upload_job_id)
    // 封面必须在转码产物就绪后写：此时 artifact_manifest 已存在，
    // 版本化 poster 会替换清单里的旧封面，全站自动跟随。
    // 失败不阻断主流程，但明确提示，不假装封面已生效。
    if (pendingCover.value) {
      stage.value = '提交自定义封面'
      try {
        const form = new FormData()
        form.append('image', pendingCover.value.blob, 'cover.jpg')
        await upload(`/api/v1/contents/${ticket.content_id}/cover`, form)
        log('自定义封面已写入转码产物清单')
        coverError.value = ''
      } catch (error) {
        coverError.value = `封面未能保存：${errorMessage(error)}；作品仍按自动封面发布`
        log(coverError.value)
      }
    }
    log('转码产物已发布，提交发布设置…')
    if (draftId.value !== ticket.content_id) {
      await api(`/api/v1/contents/${ticket.content_id}`, { method: 'PATCH', body: draftPayload() })
      await api(`/api/v1/contents/${ticket.content_id}/topics`, {
        method: 'PUT', body: { topic_ids: topicIds.value },
      })
    }
    const publishBody: Record<string, unknown> = {
      visibility: visibility.value,
      poi: poi.value ? { name: poi.value.name, address: poi.value.address } : {},
      ...contentLabelPatch(draftId.value, labelHydration.value, labelSlug.value),
    }
    if (scheduledAt.value) publishBody.scheduled_at = new Date(scheduledAt.value).toISOString()
    const result = await api<{ slug: string; review_status: string }>(
      `/api/v1/contents/${ticket.content_id}/publish`, { method: 'POST', body: publishBody },
    )
    published.value = true
    publishedSlug.value = result.slug
    publishedReview.value = result.review_status || 'pending'
    draftStatus.value = scheduledAt.value ? '已提交定时发布' : '已发布'

    stage.value = '已完成'
    log('发布成功，读取短期播放签名…')
    playback.value = await api<Playback>(`/api/v1/contents/${ticket.content_id}/playback`)
    // 发布成功后重置草稿引用与文件（旧 content 已非 draft，自动保存与再次
    // 上传的票据关联都会被拒）；播放面板保留展示发布产物。
    draftId.value = 0
    file.value = null
  } catch (error) {
    stage.value = '失败'
    errorText.value = errorMessage(error)
    log(`失败：${errorMessage(error)}`)
  } finally {
    busy.value = false
  }
}

// 退出登录是降权操作：两步确认（点一次变「确认退出」，3 秒后还原），
// 避免误点或被脚本顺手带走；不要求再输密码，否刚忘密码就退不出去。
const confirmSignOut = ref(false)
let signOutTimer: ReturnType<typeof setTimeout> | null = null

function requestSignOut() {
  if (confirmSignOut.value) {
    confirmSignOut.value = false
    if (signOutTimer) { clearTimeout(signOutTimer); signOutTimer = null }
    void signOut()
    return
  }
  confirmSignOut.value = true
  if (signOutTimer) clearTimeout(signOutTimer)
  signOutTimer = setTimeout(() => { confirmSignOut.value = false }, 3000)
}

async function loadProfile() {
  try {
    profile.value = await api<Profile>('/api/v1/me/profile')
  } catch {
    // 头像 / 昵称加载失败不影响发布，侧栏回退到夜街号。
  }
}

async function signOut() {
  try { await logout() } catch { /* session may already be gone */ }
  clearCsrf()
  me.value = null
  profile.value = null
}
</script>

<template>
  <div class="publish" data-surface="immersive">
    <!-- 左：导航栏（UI 规范 §8.1 三段式） -->
    <aside class="rail" aria-label="主导航">
      <NuxtLink to="/" class="brand">夜街<span class="brand-en">YEJIE</span></NuxtLink>
      <div class="rail-label">创作者工作台</div>
      <nav class="rail-nav" aria-label="站点导航">
        <NuxtLink to="/" class="nav-item"><span class="nav-icon" aria-hidden="true">⌂</span>首页</NuxtLink>
        <NuxtLink to="/?channel=follow" class="nav-item"><span class="nav-icon" aria-hidden="true">♡</span>朋友</NuxtLink>
        <span class="nav-item disabled" aria-disabled="true" title="同城频道尚未开放">
          <span class="nav-icon" aria-hidden="true">◎</span>同城<em>即将开放</em>
        </span>
        <NuxtLink to="/messages" class="nav-item"><span class="nav-icon" aria-hidden="true">✉</span>消息</NuxtLink>
        <NuxtLink to="/studio" class="nav-item"><span class="nav-icon" aria-hidden="true">▤</span>创作中心</NuxtLink>
        <NuxtLink to="/me" class="nav-item"><span class="nav-icon" aria-hidden="true">◉</span>我</NuxtLink>
      </nav>
      <NuxtLink to="/publish?new=1" class="rail-cta">＋ 发布作品</NuxtLink>
      <div class="rail-user">
        <template v-if="me">
          <span class="avatar">
            <img v-if="profile?.avatar_url" :src="profile.avatar_url" alt="" />
            <template v-else>{{ (profile?.display_name || me.handle).slice(0, 1).toUpperCase() }}</template>
          </span>
          <div class="rail-user-text">
            <strong>{{ profile?.display_name || `用户${me.handle}` }}</strong>
            <div class="rail-user-meta">
              <span>夜街号 {{ me.handle }}</span>
            </div>
          </div>
          <button
            type="button" class="sign-out" :class="{ danger: confirmSignOut }"
            @click="requestSignOut"
          >{{ confirmSignOut ? '确认退出' : '退出' }}</button>
        </template>
        <button v-else-if="!checking" type="button" class="rail-login" @click="openAuthDialog()">登录 / 注册</button>
        <span v-else class="rail-user-text">正在检查登录…</span>
      </div>
    </aside>

    <!-- 中：作品区（上传与预览、处理状态、封面状态条） -->
    <main class="stage-col">
      <header class="stage-head">
        <h1>发布作品</h1>
      </header>

      <section v-if="checking" class="gate">正在检查登录状态…</section>
      <section v-else-if="!me" class="gate">
        <h2>请先登录</h2>
        <p>登录后即可上传、转码并发布作品。</p>
        <button type="button" class="primary-link" @click="openAuthDialog()">前往登录</button>
      </section>

      <template v-else>
        <div class="mode-switch" role="tablist" aria-label="发布形态">
          <button
            type="button" role="tab" :aria-selected="mode === 'video'"
            :class="{ on: mode === 'video' }" :disabled="busy"
            @click="setMode('video')"
          >视频</button>
          <button
            type="button" role="tab" :aria-selected="mode === 'image'"
            :class="{ on: mode === 'image' }" :disabled="busy"
            @click="setMode('image')"
          >图集</button>
          <button
            type="button" role="tab" :aria-selected="mode === 'decentralized'"
            :class="{ on: mode === 'decentralized' }" :disabled="busy"
            @click="setMode('decentralized')"
          >在线地址</button>
          <span class="mode-hint">{{ mode === 'image' ? '2–18 张图片，首图为封面' : mode === 'decentralized' ? '不存储视频，通过地址播放' : '单条视频' }}</span>
        </div>

        <section class="work-area" aria-label="作品文件与预览">
          <h2>1 · {{ mode === 'image' ? '选择图片' : mode === 'decentralized' ? '在线地址' : '选择视频' }}</h2>
          <template v-if="mode === 'decentralized'">
            <label class="link-field">
              <span>在线地址</span>
              <div class="link-row">
                <input
                  v-model="sourceLink" type="url" inputmode="url" autocomplete="off"
                  placeholder="粘贴在线视频地址，如 https://example.com/video.mp4"
                  :disabled="busy" @keyup.enter="probeLink"
                />
                <button
                  type="button" class="parse"
                  :disabled="busy || !sourceLink.trim() || probeState === 'probing'" @click="probeLink"
                >{{ probeState === 'probing' ? '检测中…' : '检测' }}</button>
              </div>
              <small>支持 MP4 / WebM 等在线视频地址；视频不存储在本站，发布后通过该地址播放。</small>
            </label>
            <div v-if="probeState === 'probing'" class="probe-status" role="status">正在检测地址可访问性…</div>
            <div v-else-if="probeState === 'ok'" class="link-card">
              <div class="link-card-head">
                <span v-if="probeSource" class="platform">{{ probeSource }}</span>
                <span class="pill ok">可播放</span>
                <span class="meta">时长 {{ formatDuration(probeInfo?.duration ?? 0) }} · {{ probeInfo?.width }}×{{ probeInfo?.height }}</span>
              </div>
              <video
                :key="sourceLink" class="probe-preview" :src="sourceLink"
                controls playsinline preload="metadata"
              />
              <p class="link-note">视频不存储在本站，发布后通过此地址播放；标题与简介请在右侧手动填写。</p>
            </div>
            <div v-else-if="probeState === 'fail'" class="link-card fail">
              <div class="link-card-head">
                <span class="pill fail">不可播放</span>
                <span class="meta">{{ probeMessage }}</span>
              </div>
            </div>
            <p v-if="linkError" class="link-error" role="alert">{{ linkError }}</p>
          </template>
          <template v-else-if="mode === 'video'">
            <label class="drop" :class="{ filled: !!file }">
              <input type="file" accept="video/*" :disabled="busy" @change="onFileChange" />
              <span class="drop-icon" aria-hidden="true">＋</span>
              <strong>{{ file ? file.name : '点击选择或拖入视频文件' }}</strong>
              <small>{{ file ? `${formatBytes(file.size)} · ${mimeFor(file)}` : '支持 MP4 / MOV / WebM / MKV，最大 2 GiB' }}</small>
            </label>
            <div v-if="file" class="file-meta">
              <span>大小 {{ file ? formatBytes(file.size) : '' }}</span>
              <span v-if="durationText">时长 {{ durationText }}</span>
              <span>类型 {{ file ? mimeFor(file) : '' }}</span>
            </div>
            <video
              v-if="localPreviewUrl" class="local-preview" controls playsinline
              :src="localPreviewUrl" @loadedmetadata="onPreviewMetadata"
            />
          </template>
          <template v-else>
            <ImageGalleryEditor
              ref="galleryRef"
              :content-id="draftId"
              :ensure-draft="ensureGalleryDraft"
              :disabled="busy"
              @change="onGalleryChange"
            />
          </template>
        </section>

        <CoverPicker
          v-if="mode === 'video'"
          :video-file="file"
          :current-url="coverUrl"
          :disabled="busy"
          @change="onCoverChange"
          @error="onCoverError"
        />
        <section v-else-if="mode === 'image'" class="cover-strip" aria-label="封面状态">
          <div class="cover-thumb">
            <img v-if="galleryState.coverUrl" :src="galleryState.coverUrl" alt="图集首图封面" />
            <span v-else class="cover-placeholder">封面</span>
          </div>
          <div class="cover-info">
            <strong>封面</strong>
            <p>图集以首图为封面，可在上方拖拽或使用「设为封面」按钮调整。</p>
          </div>
        </section>
        <p v-if="coverError" class="cover-error" role="alert">{{ coverError }}</p>

        <!-- 「2 · 处理进度」只在真有上传动作时出现：视频选了文件 / 图集有图在上传，
             或发布完成（结果块挂在这节里，发布后必须保持可见）。 -->
        <section v-if="progressVisible" class="progress-area" aria-labelledby="publish-progress-title">
          <h2 id="publish-progress-title">2 · 处理进度</h2>
          <div class="stage" role="status" aria-live="polite" aria-atomic="true"><span class="pulse" :class="{ done: published }" />{{ stage }}</div>
          <div
            class="bar"
            role="progressbar"
            aria-label="上传与处理进度"
            :aria-valuenow="progressValue"
            aria-valuemin="0"
            aria-valuemax="100"
            :aria-valuetext="progressText"
          ><div :style="{ width: `${progressValue}%` }" /></div>
          <p class="counter" aria-hidden="true">{{ progressText }}</p>

          <div v-if="published && mode === 'decentralized'" class="result ok">
            <h3>在线地址作品发布完成</h3>
            <p>视频不落存储，观众通过在线地址播放。</p>
            <p v-if="publishedReview === 'pending'" class="review-hint">
              作品已提交审核，通过后会出现在公开页面；审核状态可在「我」页查看。
            </p>
            <NuxtLink v-if="publishedSlug" class="primary-link" :to="`/video/${publishedSlug}`">查看作品</NuxtLink>
          </div>

          <div v-if="published && mode === 'image'" class="result ok">
            <h3>图集发布完成</h3>
            <p>共 {{ galleryState.count }} 张图片，首图为封面；沉浸流内可左右横滑切换。</p>
            <p v-if="publishedReview === 'pending'" class="review-hint">
              作品已提交审核，通过后会出现在公开页面；审核状态可在「我」页查看。
            </p>
            <NuxtLink v-if="publishedSlug" class="primary-link" :to="`/image/${publishedSlug}`">查看图集</NuxtLink>
          </div>

          <div v-if="playback" class="result" :class="{ ok: published }">
            <h3>{{ published ? '发布完成' : '产物预览' }}</h3>
            <p v-if="published && publishedReview === 'pending'" class="review-hint">
              作品已提交审核，通过后会出现在公开页面；审核状态可在「我」页查看。
            </p>
            <video
              v-if="playback.mode === 'mp4' && playback.media_url"
              class="preview-video" controls playsinline
              :poster="playback.poster_url" :src="playback.media_url"
            />
            <img v-else-if="playback.poster_url" class="preview-poster" :src="playback.poster_url" alt="封面预览" />
          </div>

        </section>
      </template>
    </main>

    <!-- 右：作品信息表单（实色表面，§4.2 表单不用玻璃） -->
    <aside class="form-col" aria-label="作品信息表单">
      <div class="form-head">
        <h2>作品信息</h2>
      </div>
      <div v-if="checking || !me" class="form-gate">登录后即可填写作品信息与发布设置。</div>
      <div v-else class="form-body">
        <label class="field">
          <span>标题 <em>{{ [...title].length }}/30</em></span>
          <input v-model="title" :disabled="busy" maxlength="30" placeholder="给这段夜色起个名字" />
        </label>
        <label class="field">
          <span>描述 <em>{{ [...description].length }}/200</em></span>
          <textarea v-model="description" :disabled="busy" maxlength="200" rows="3" placeholder="地点、故事、标签…" />
        </label>
        <div class="field">
          <span>话题标签 <em>{{ topicIds.length }}/8</em></span>
          <TopicPicker ref="topicPickerRef" v-model="topicIds" :disabled="busy || topicsBlocked" />
          <button
            v-if="topicHydration === 'error'"
            class="topic-retry" type="button" :disabled="busy"
            @click="retryDraftTopics"
          >话题读取失败，重新加载</button>
        </div>

        <h2 class="form-section">发布设置</h2>
        <PublishSettings
          ref="settingsRef"
          v-model:visibility="visibility"
          v-model:poi="poi"
          v-model:scheduled-at="scheduledAt"
          v-model:label-slug="labelSlug"
          :label-options="labelOptions"
          :labels-loading="labelsLoading || labelHydration === 'loading'"
          :labels-error="labelsError || draftLabelError"
          :disabled="busy"
          @retry-labels="labelsError ? loadLabelOptions() : retryDraftLabels()"
        />
        <PricingFields
          v-model:access-mode="accessMode"
          v-model:price-text="priceText"
          :allow-paid="mode !== 'decentralized'"
          :disabled="busy || pricingBlocked"
        />
        <button v-if="pricingHydration === 'error'" class="topic-retry" type="button" :disabled="busy" @click="retryDraftPricing">
          定价读取失败，重新加载
        </button>

        <p v-if="draftStatus" class="draft-status" role="status">{{ draftStatus }}</p>
        <div class="publish-actions">
          <button
            class="secondary" type="button"
            :disabled="busy || savingDraft || labelsBlocked || topicsBlocked || pricingBlocked || (mode === 'decentralized' && probeState !== 'ok')"
            @click="saveDraft(true)"
          >{{ savingDraft ? '保存中…' : '存为草稿' }}</button>
          <button
            class="primary" type="button"
            :disabled="busy || labelsBlocked || topicsBlocked || pricingBlocked || (mode === 'decentralized' ? probeState !== 'ok' : (mode === 'video' ? !file : !galleryState.valid))"
            @click="submit"
          >
            {{ busy ? busyLabel : (mode === 'image' ? '发布图集' : '发布') }}
          </button>
        </div>
        <p v-if="mode === 'decentralized'" class="note">地址检测通过后即可发布；视频不落存储，观众通过在线地址播放。</p>
        <p v-else class="note">编辑内容会自动保存为草稿。</p>
        <p v-if="errorText" class="error" role="alert">{{ errorText }}</p>
      </div>
    </aside>
  </div>
</template>
<style scoped>
/* ── 三段式布局（UI 规范 §8.1）─────────────────────────────────────
   左导航 / 中作品区 / 右信息表单。发布页属沉浸内页面，恒深色基线；
   颜色全部消费 :root 上的工具语义令牌，表单为实色表面、不使用玻璃。 */
.publish {
  min-height: 100dvh; display: grid;
  grid-template-columns: 216px minmax(0, 1.25fr) minmax(320px, .9fr);
  background: var(--vp-tool-bg); color: var(--vp-tool-text);
}

/* 左栏 */
.rail {
  display: flex; flex-direction: column; padding: 26px 18px 20px;
  border-right: 1px solid var(--vp-tool-border); background: var(--vp-tool-bg);
}
.brand { display: grid; gap: 2px; color: var(--vp-color-brand); font-size: 22px; font-weight: 700; letter-spacing: .1em; text-decoration: none; }
.brand-en { font-size: 9px; letter-spacing: .32em; font-weight: 500; color: var(--vp-tool-text-2); }
.rail-label { margin-top: 10px; font-size: 11px; color: var(--vp-tool-text-2); }
.rail-nav { margin-top: 28px; display: grid; gap: 3px; }
.nav-item {
  display: flex; align-items: center; gap: 10px; padding: 10px 12px; border-radius: 9px;
  font-size: 13px; color: var(--vp-tool-text-2); text-decoration: none;
  border: 1px solid transparent;
}
.nav-item:hover:not(.disabled) { background: var(--vp-tool-surface-2); color: var(--vp-tool-text); }
.nav-item.router-link-active { background: var(--vp-tool-accent-soft); color: var(--vp-tool-text); }
.nav-icon { width: 16px; flex: none; text-align: center; font-size: 14px; }
.nav-item.disabled { opacity: .65; cursor: not-allowed; }
.nav-item em {
  margin-left: auto; font-style: normal; font-size: 9px; padding: 2px 5px;
  border-radius: 4px; background: var(--vp-tool-surface-2);
}
.rail-cta {
  margin-top: 22px; padding: 11px 14px; border-radius: 10px; text-align: center;
  background: var(--vp-tool-accent); color: var(--vp-tool-on-accent);
  font-size: 13px; font-weight: 600; text-decoration: none;
}
.rail-user {
  margin-top: auto; padding-top: 16px; border-top: 1px solid var(--vp-tool-border);
  display: flex; align-items: center; gap: 9px; font-size: 12px;
}
.avatar { display: grid; place-items: center; width: 30px; height: 30px; flex: none; border-radius: 50%; overflow: hidden; background: var(--vp-color-brand); color: #fff; font-weight: 700; }
.avatar img { display: block; width: 100%; height: 100%; object-fit: cover; }
.rail-user-text { display: grid; gap: 2px; flex: 1 1 auto; min-width: 0; }
.rail-user-text strong { font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rail-user-meta { display: flex; align-items: center; gap: 8px; font-size: 11px; color: var(--vp-tool-text-2); white-space: nowrap; }
.rail-user-text a { font-size: 11px; color: var(--vp-tool-text-2); text-decoration: none; }
.sign-out { flex: none; margin-left: auto; padding: 4px 7px; font-size: 10px; white-space: nowrap; border-radius: 6px; cursor: pointer; border: 1px solid var(--vp-tool-border-strong); background: transparent; color: var(--vp-tool-text-2); }
.sign-out.danger { color: #ff6b5e; border-color: rgba(255, 107, 94, 0.5); }
.rail-login { border: 0; background: none; padding: 0; cursor: pointer; font-family: inherit; color: var(--vp-tool-accent-ink); text-decoration: none; font-size: 12px; }

/* 中栏 */
.stage-col { min-width: 0; padding: 26px 24px 40px; }
.stage-head { border-bottom: 1px solid var(--vp-tool-border); padding-bottom: 18px; }
.stage-head h1 { margin: 0; font-size: 24px; }
.stage-head p { margin: 6px 0 0; font-size: 12px; line-height: 1.6; color: var(--vp-tool-text-2); }
.gate { padding: 60px 0; text-align: center; }
.gate h2 { margin: 0 0 8px; }
.gate p { color: var(--vp-tool-text-2); font-size: 13px; }

.mode-switch { display: flex; align-items: center; gap: 6px; margin-top: 20px; padding: 4px; border-radius: 10px; background: var(--vp-tool-input); border: 1px solid var(--vp-tool-border); }
.mode-switch button { padding: 7px 16px; border: 0; border-radius: 7px; cursor: pointer; font-size: 12px; font-family: inherit; background: transparent; color: var(--vp-tool-text-2); }
.mode-switch button.on { background: var(--vp-tool-accent); color: var(--vp-tool-on-accent); font-weight: 600; }
.mode-switch button:disabled { opacity: .55; cursor: not-allowed; }
.mode-hint { margin-left: auto; padding-right: 8px; font-size: 11px; color: var(--vp-tool-text-2); }

.work-area, .progress-area {
  margin-top: 16px; padding: 18px; border-radius: 14px;
  border: 1px solid var(--vp-tool-border); background: var(--vp-tool-surface);
}
.work-area h2, .progress-area h2 { margin: 0 0 14px; font-size: 14px; }
.drop {
  position: relative; display: grid; place-items: center; gap: 7px; padding: 30px 16px; text-align: center;
  border: 1px dashed var(--vp-tool-border-strong); border-radius: 12px; cursor: pointer; background: var(--vp-tool-input);
}
.drop.filled { border-color: var(--vp-tool-accent-ink); background: var(--vp-tool-accent-soft); }
.drop input { position: absolute; inset: 0; opacity: 0; cursor: pointer; }
.drop-icon { font-size: 26px; color: var(--vp-tool-accent-ink); }
.drop strong { font-size: 13px; font-weight: 500; max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.drop small { font-size: 11px; color: var(--vp-tool-text-2); }
.file-meta { display: flex; flex-wrap: wrap; gap: 14px; margin-top: 10px; font-size: 11px; color: var(--vp-tool-text-2); }
.local-preview { display: block; width: 100%; max-height: 260px; margin-top: 12px; border-radius: 9px; object-fit: contain; background: #000; }
/* ── 去中心化（前台样式先行）────────────────────────────────────
   链接输入 + 解析按钮 + 结果卡；解析 / 播放接口接入后回填数据。 */
.link-field { display: grid; gap: 8px; }
.link-field > span { font-size: 12px; color: var(--vp-tool-text-2); }
.link-row { display: flex; gap: 10px; }
.link-row input {
  flex: 1; min-width: 0; box-sizing: border-box; padding: 11px 12px; border-radius: 10px;
  border: 1px solid var(--vp-tool-border); background: var(--vp-tool-input); color: var(--vp-tool-text);
  font-size: 14px; font-family: inherit; outline: none;
}
.link-row input:focus-visible { border-color: var(--vp-tool-accent); }
.link-row .parse {
  padding: 0 20px; border: 0; border-radius: 10px; cursor: pointer;
  background: var(--vp-tool-accent); color: var(--vp-tool-on-accent); font-size: 14px; font-weight: 600; font-family: inherit;
}
.link-row .parse:disabled { opacity: .5; cursor: not-allowed; }
.link-field > small { font-size: 11px; line-height: 1.6; color: var(--vp-tool-text-2); }
.link-card {
  margin-top: 12px; padding: 14px; border-radius: 12px;
  border: 1px solid var(--vp-tool-border); background: var(--vp-tool-surface);
}
.link-card.fail { border-color: var(--vp-tool-danger-border); }
.link-card-head { display: flex; align-items: center; gap: 10px; margin-bottom: 10px; flex-wrap: wrap; }
.platform {
  padding: 3px 10px; border-radius: 999px; font-size: 12px;
  background: var(--vp-tool-accent-soft); color: var(--vp-tool-accent-ink);
}
.pill { padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 600; }
.pill.ok { background: var(--vp-tool-accent-soft); color: var(--vp-tool-accent-ink); }
.pill.fail { background: var(--vp-tool-danger-soft); color: var(--vp-tool-danger-ink); }
.meta { font-size: 12px; color: var(--vp-tool-text-2); }
.probe-preview {
  display: block; width: 100%; max-height: 240px; border-radius: 9px;
  object-fit: contain; background: #000; margin-bottom: 10px;
}
.probe-status {
  margin-top: 12px; padding: 14px; border-radius: 12px; font-size: 13px;
  border: 1px dashed var(--vp-tool-border-strong); color: var(--vp-tool-text-2);
}
.link-note { margin: 0; font-size: 12px; line-height: 1.7; color: var(--vp-tool-text-2); }
.link-error { margin: 10px 0 0; font-size: 12px; color: var(--vp-tool-danger); }
.note { margin: 10px 0 0; font-size: 11px; line-height: 1.6; color: var(--vp-tool-text-2); }

.cover-strip { display: flex; gap: 12px; align-items: center; margin-top: 14px; padding: 12px; border: 1px solid var(--vp-tool-border); border-radius: 12px; background: var(--vp-tool-surface); }
.cover-thumb { width: 54px; height: 72px; flex: none; border-radius: 7px; overflow: hidden; background: var(--vp-tool-input); display: grid; place-items: center; }
.cover-thumb img { width: 100%; height: 100%; object-fit: cover; }
.cover-placeholder { font-size: 10px; color: var(--vp-tool-text-2); }
.cover-info { display: grid; gap: 3px; min-width: 0; }
.cover-info strong { font-size: 12px; }
.cover-info p { margin: 0; font-size: 11px; color: var(--vp-tool-text-2); }
.cover-info small { font-size: 10px; color: var(--vp-tool-text-2); opacity: .85; }
.cover-error { margin: 8px 0 0; padding: 8px 10px; border-radius: 8px; font-size: 11px; background: var(--vp-tool-danger-soft); color: var(--vp-tool-danger-ink); }

.stage { display: flex; align-items: center; gap: 9px; font-size: 13px; }
.pulse { width: 8px; height: 8px; border-radius: 50%; background: var(--vp-tool-accent); box-shadow: 0 0 0 4px var(--vp-tool-focus); }
.pulse.done { background: var(--vp-tool-positive); box-shadow: 0 0 0 4px var(--vp-tool-accent-soft); }
.bar { height: 6px; margin-top: 14px; border-radius: 99px; background: var(--vp-tool-surface-2); overflow: hidden; }
.bar div { height: 100%; background: var(--vp-tool-accent); transition: width .2s ease; }
.counter { font-size: 11px; color: var(--vp-tool-text-2); }
.review-hint {
  margin: 6px 0 0; padding: 8px 12px; border-radius: 8px; font-size: 12px;
  background: rgba(255, 176, 32, 0.12); color: var(--vp-tool-text-1, inherit);
  text-align: left;
}
.result { margin-top: 20px; padding: 16px; border: 1px solid var(--vp-tool-border); border-radius: 11px; background: var(--vp-tool-input); }
.result.ok { border-color: var(--vp-tool-positive); }
.result h3 { margin: 0 0 6px; font-size: 14px; }
.result p { margin: 4px 0; font-size: 11px; color: var(--vp-tool-text-2); }
.preview-video, .preview-poster { display: block; width: 100%; max-height: 280px; margin-top: 12px; border-radius: 9px; object-fit: contain; background: #000; }
details { margin-top: 12px; font-size: 11px; }
summary { cursor: pointer; color: var(--vp-tool-text-2); }
.result ul { list-style: none; margin: 10px 0 0; padding: 0; max-height: 190px; overflow: auto; }
.result li { display: flex; gap: 8px; padding: 5px 0; border-bottom: 1px solid var(--vp-tool-divider); }
.result .kind { flex: none; width: 62px; color: var(--vp-tool-positive); }
.result .key { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.result .size { flex: none; color: var(--vp-tool-text-2); }
.log-title { margin: 22px 0 10px; font-size: 12px; color: var(--vp-tool-text-2); }
.logs { list-style: none; margin: 0; padding: 0; max-height: 210px; overflow: auto; font-size: 11px; line-height: 1.9; color: var(--vp-tool-text-2); }
.logs .muted { opacity: .6; }

/* 右栏：实色表单表面 */
.form-col { display: flex; flex-direction: column; min-width: 0; border-left: 1px solid var(--vp-tool-border); background: var(--vp-tool-surface); }
.form-head { padding: 22px 20px 16px; border-bottom: 1px solid var(--vp-tool-border); display: grid; gap: 4px; }
.form-head h2 { margin: 0; font-size: 15px; }
.form-head span { font-size: 11px; color: var(--vp-tool-text-2); }
.form-body { padding: 20px; }
.form-gate { padding: 40px 20px; font-size: 12px; line-height: 1.7; color: var(--vp-tool-text-2); }
.form-section { margin: 22px 0 14px; font-size: 14px; }
.field { display: grid; gap: 7px; margin-bottom: 14px; font-size: 12px; color: var(--vp-tool-text-2); }
.field span { display: flex; justify-content: space-between; }
.field em { font-style: normal; opacity: .8; }
.field input, .field textarea, .field select {
  width: 100%; box-sizing: border-box; padding: 10px 11px; border-radius: 9px; font-size: 13px;
  border: 1px solid var(--vp-tool-input-border); background: var(--vp-tool-input);
  color: var(--vp-tool-text); outline: none; resize: vertical; font-family: inherit;
}
.field input:focus, .field textarea:focus, .field select:focus { border-color: var(--vp-tool-accent-ink); }
.topic-retry { justify-self: start; padding: 6px 9px; border: 1px solid var(--vp-tool-border-strong); border-radius: 8px; background: transparent; color: var(--vp-tool-danger-ink); font: inherit; cursor: pointer; }
.topic-retry:disabled { opacity: .55; cursor: not-allowed; }
/* 主按钮用 M16 校验过的强调色对：白字在亮粉底上只有 3.53:1，改用近黑字。 */
.primary { width: 100%; margin-top: 6px; padding: 12px; border: 0; border-radius: 10px; background: var(--vp-tool-accent); color: var(--vp-tool-on-accent); font-weight: 600; cursor: pointer; font-family: inherit; }
.primary:disabled { opacity: .55; cursor: not-allowed; }
.publish-actions { display: flex; gap: 10px; margin-top: 14px; }
.publish-actions .primary { flex: 1.4; margin-top: 0; }
.secondary { flex: 1; padding: 12px; border-radius: 10px; cursor: pointer; font-size: 13px; font-family: inherit; border: 1px solid var(--vp-tool-border-strong); background: transparent; color: var(--vp-tool-text); }
.secondary:disabled { opacity: .55; cursor: not-allowed; }
.draft-status { margin: 8px 0 0; font-size: 11px; color: var(--vp-tool-text-2); }
.error { margin: 12px 0 0; padding: 9px 11px; border-radius: 8px; background: var(--vp-tool-danger-soft); color: var(--vp-tool-danger-ink); font-size: 12px; }
.login-link, .primary-link { display: inline-block; padding: 9px 16px; border-radius: 9px; border: 0; cursor: pointer; font-family: inherit; text-decoration: none; font-size: 13px; background: var(--vp-tool-accent); color: var(--vp-tool-on-accent); }

/* 窄屏 < 1024px：回落移动端沉浸内发布形态，不做三段式压缩硬撑（§8.1） */
@media (max-width: 1023px) {
  /* 单栏时禁止 grid 把 min-height 的剩余空间拉伸成行间空白。 */
  .publish { grid-template-columns: 1fr; align-content: start; }
  .rail { display: none; }
  .form-col { border-left: 0; border-top: 1px solid var(--vp-tool-border); }
  .stage-col { padding: 22px 18px 28px; }
  .form-body { padding: 18px; }
}
</style>
