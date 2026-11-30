<script setup lang="ts">
import type { FeedItem } from '~/composables/useFeed'
import { ApiError, errorMessage } from '~/composables/useApi'

interface CreatorProfile {
  handle: string
  display_name: string
  /** 已认证创作者（users.role = 'creator'）。 */
  verified_creator?: boolean
  bio: string
  avatar_url: string
  /** 自定义背景（签名地址，空表示没上传）；与 background_preset 二选一优先。 */
  background_url?: string
  /** 预设背景编号 1–5。 */
  background_preset?: number
  content_count: number
  like_count: number
  following_count: number
  follower_count: number
}

const route = useRoute()
const handle = computed(() => String(route.params.handle || ''))

// 夜街号补零到 6 位：/creator/34 与 /creator/000034 是同一个人。
// 页面显示与「是否本人」判断都用补零后的值，避免旧链接把号显示成 34。
function padNightId(value: string): string {
  const trimmed = value.trim()
  if (!/^\d+$/.test(trimmed) || trimmed.length >= 6) return trimmed
  return trimmed.padStart(6, '0')
}
const { data, error } = await useAsyncData(
  () => `creator-${handle.value}`,
  () => $fetch<{ data: { profile: CreatorProfile; items: FeedItem[]; count: number } }>(
    `/api/v1/creators/${encodeURIComponent(handle.value)}`,
  ),
  { watch: [handle] },
)

const profile = computed(() => data.value?.data.profile || null)
// 补零后的夜街号：优先用接口返回的 handle，URL 里是 34 时也能显示成 000034。
const nightId = computed(() => profile.value?.handle || padNightId(handle.value))
// 称呼与「我」页同口径：display_name 优先，缺省回退「用户 + 夜街号」。
const displayName = computed(() => profile.value?.display_name || `用户${nightId.value}`)
const items = computed(() => data.value?.data.items || [])
// 背景图：自定义优先、其次预设；两者都没有还保留默认渐变。
const backgroundUrl = computed(() => backgroundUrlOf(profile.value))

// 公开作品按「我」页的卡片口径映射，供同一套分区 / 网格样式复用。
// 视频链接带上作者范围（?author=），详情页据此在 TA 的作品之间上下滑动。
const query = ref('')
const cards = computed(() => {
  const list = items.value.map((item) => ({
    slug: item.slug,
    type: item.type,
    title: item.title || '（无标题）',
    poster: item.media?.poster_url,
    likes: item.stats?.likes || 0,
    href: item.type === 'video'
      ? `/video/${item.slug}?author=${encodeURIComponent(nightId.value)}`
      : `/image/${item.slug}`,
  }))
  const q = query.value.trim().toLowerCase()
  return q ? list.filter((card) => card.title.toLowerCase().includes(q)) : list
})

function formatCount(value: number): string {
  const n = value || 0
  if (n >= 10000) return `${(n / 10000).toFixed(1).replace(/\.0$/, '')}万`
  return String(n)
}

// 关注状态是「当前访客」的视角，不能进 SSR 结果（创作者页会被 Delivery 预渲染并公共缓存），
// 所以挂载后再单独取一次，只影响本机 UI。
const { api, getMe } = useApi()

const { open: openAuthDialog } = useAuthDialog()
const { followState, follow } = useFeed()

const following = ref(false)
const followerCount = ref(0)
const isSelf = ref(false)
const followBusy = ref(false)
const followError = ref('')

onMounted(async () => {
  followerCount.value = profile.value?.follower_count || 0
  const me = await getMe()
  if (!me) return
  if (me.handle === nightId.value) {
    isSelf.value = true
    await navigateTo('/me', { replace: true })
    return
  }
  try {
    const state = await followState(handle.value)
    following.value = state.following
    followerCount.value = state.follower_count
  } catch {
    // 未登录或接口暂不可用时保持默认展示，不影响作品浏览。
  }
})

async function toggleFollow() {
  if (followBusy.value) return
  followBusy.value = true
  followError.value = ''
  try {
    const state = await follow(handle.value, !following.value)
    following.value = state.following
    followerCount.value = state.follower_count
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      openAuthDialog('login', { reason: '登录后即可关注创作者', redirect: route.fullPath })
      return
    }
    followError.value = errorMessage(error)
  } finally {
    followBusy.value = false
  }
}

if (error.value || !profile.value) {
  throw createError({ statusCode: 404, statusMessage: '创作者不存在' })
}

// canonical 按请求头推导公开 origin（代理/CDN 后仍正确）。
const site = useSiteOrigin()
useSeoMeta({
  title: () => `${displayName.value} · 夜街`,
  description: () => `夜街号：${nightId.value} 的公开作品，共 ${profile.value?.content_count || 0} 条。`,
  ogTitle: () => `${displayName.value} · 夜街`,
  ogDescription: () => `夜街号：${nightId.value} 的公开作品`,
  ogImage: () => profile.value?.avatar_url || '',
  robots: 'index,follow',
})
useHead({
  link: [{ rel: 'canonical', href: `${site}/creator/${handle.value}` }],
})
</script>

<template>
  <main class="creator" data-surface="immersive">
    <header
      class="hero" :class="{ 'hero--image': !!backgroundUrl }"
      data-hero-bg="img-layer"
      aria-label="创作者资料"
    >
      <!-- 背景图用 <img object-fit: cover> 而不是 CSS background：background-size/origin
           在多层背景下对 padding 区域的处理各家不一（实测底部会露出一条页面底色），
           <img> 的边界就是 hero 的边界，铺满不依赖这些属性。遮罩是它上面的一层横向渐变。 -->
      <img
        v-if="backgroundUrl" class="hero-bg" :src="backgroundUrl"
        alt="" aria-hidden="true" draggable="false"
      />
      <div v-if="backgroundUrl" class="hero-shade" aria-hidden="true" />
      <div class="hero-top">
        <NuxtLink to="/" class="back" aria-label="回到首页">←</NuxtLink>
      </div>

      <div class="hero-body">
        <span class="avatar">
          <!-- 没有头像时用昵称首字，与「我」页一致；此前用夜街号首字，000009 会显示成一个「0」。 -->
          <img v-if="profile?.avatar_url" :src="profile.avatar_url" :alt="`${displayName} 的头像`" />
          <span v-else>{{ displayName.slice(0, 1).toUpperCase() }}</span>
        </span>

        <div class="who">
          <div class="name">
            <strong>
              {{ displayName }}
              <CreatorBadge v-if="profile?.verified_creator" size="16" />
            </strong>
          </div>

          <div class="counts" aria-label="创作者数据">
            <span><span>作品</span><strong>{{ profile?.content_count || 0 }}</strong></span>
            <span><span>获赞</span><strong>{{ profile?.like_count || 0 }}</strong></span>
            <span><span>关注</span><strong>{{ profile?.following_count || 0 }}</strong></span>
            <span><span>粉丝</span><strong>{{ followerCount }}</strong></span>
          </div>

          <p class="handle">夜街号：{{ nightId }}</p>
          <p v-if="profile?.bio" class="bio">{{ profile.bio }}</p>
          <div v-if="!isSelf" class="follow-row">
            <button
              type="button" class="follow" :class="{ on: following }"
              :disabled="followBusy" @click="toggleFollow"
            >
              {{ followBusy ? '处理中…' : following ? '已关注' : '关注' }}
            </button>
          </div>
          <p v-if="followError" class="follow-err" role="alert">{{ followError }}</p>
        </div>
      </div>
    </header>

    <div class="tabbar">
      <nav class="tabs" aria-label="作品分区">
        <!-- 访客只有公开作品一个分区：用非按钮的分区标题沿用「我」页 tabbar 样式，
             不做点了没反应的死按钮（私密分区的数据访客本来也拿不到）。 -->
        <span class="tab-current">作品 <small>{{ cards.length }}</small></span>
      </nav>
    </div>

    <div class="search-row">
      <label class="search">
        <ImIcon name="search" :size="14" />
        <input v-model="query" type="search" placeholder="搜索 TA 的作品" aria-label="搜索 TA 的作品" />
      </label>
    </div>

    <div v-if="cards.length" class="grid">
      <article v-for="card in cards" :key="card.slug" class="card">
        <NuxtLink class="cover" :to="card.href" :aria-label="card.title">
          <img v-if="card.poster" :src="card.poster" alt="" loading="lazy" />
          <span v-else class="cover-fallback" :class="card.type">
            <ImIcon :name="card.type === 'image' ? 'image' : 'play'" :size="26" />
            <em>{{ card.type === 'image' ? '图集' : '视频' }}</em>
          </span>
          <span class="likes">
            <ImIcon name="heart" :size="13" filled /> {{ formatCount(card.likes) }}
          </span>
        </NuxtLink>
        <NuxtLink class="caption" :to="card.href" :title="card.title">{{ card.title }}</NuxtLink>
      </article>
    </div>
    <p v-else class="empty">{{ query ? '没有匹配的作品。' : '这位创作者还没有公开作品。' }}</p>
  </main>
</template>

<style scoped>
/* 与「我」页共用同一套个人主页视觉：渐变 hero + 分区条 + 搜索 + 6 列作品网格。
   访客视角去掉编辑资料 / 草稿箱 / 批量管理等私密入口，关注按钮放在资料下方。
   样式保留为 scoped 副本，不把 .hero / .card / .grid 这类通用类名提到全局。 */
.creator {
  min-height: 100dvh;
  padding-bottom: calc(84px + env(safe-area-inset-bottom));
  background: var(--vp-im-bg);
  color: var(--vp-im-text-primary);
}
.hero {
  position: relative;
  padding: 16px 28px 22px;
  overflow: hidden;
  background:
    radial-gradient(560px 220px at 78% -10%, rgba(124, 92, 255, 0.36), transparent 70%),
    linear-gradient(112deg, #12142d 0%, #1b1740 38%, #231a4d 62%, #111221 100%);
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
}
.hero::after {
  content: '';
  position: absolute; inset: 0; pointer-events: none;
  background: linear-gradient(118deg, transparent 46%, rgba(255, 255, 255, 0.045) 58%, transparent 70%);
}
/* 有背景图时：图片铺满、居中偏上（人物多在画面上半），左侧叠一层黑色渐变保证可读。 */
.hero--image { background-color: #12142d; }
/* 背景图：绝对定位铺满 hero（含 padding 区域），object-fit 保证不变形。 */
.hero-bg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: center 38%;
  z-index: 0;
  pointer-events: none;
  user-select: none;
}
/* 左侧黑色渐变遮罩：与图片同样 inset:0，覆盖到横幅的每一条边。 */
.hero-shade {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  background: linear-gradient(
    90deg,
    rgba(0, 0, 0, 0.88) 0%,
    rgba(0, 0, 0, 0.86) 18%,
    rgba(0, 0, 0, 0.76) 34%,
    rgba(0, 0, 0, 0.6) 52%,
    rgba(0, 0, 0, 0.38) 70%,
    rgba(0, 0, 0, 0.16) 84%,
    rgba(0, 0, 0, 0) 96%
  );
}
.hero-top, .hero-body { z-index: 2; }
/* 有背景图时关掉默认的斜向高光；背景图与左侧渐变改由 .hero-bg / .hero-shade 两个
   绝对定位元素承担（都 inset:0，边界就是 hero 的边界，含 padding 区域）。 */
.hero--image::after { content: none; }
.hero--image .hero-top,
.hero--image .hero-body { text-shadow: 0 1px 3px rgba(0, 0, 0, 0.9), 0 0 14px rgba(0, 0, 0, 0.5); }
.hero--image .back {
  background: rgba(10, 10, 20, 0.42);
  border-color: rgba(255, 255, 255, 0.3);
}
/* 小字原本是 60%–72% 白（渐变底上够用），压在浅色画面上会糊：
   有背景图时提到接近纯白，靠阴影兜住亮部。 */
/* 「已关注」是透明底白描边（渐变底上就靠描边区分），浅色背景上会消失：
   有背景图时给个深色半透明底。 */
.hero--image .follow.on {
  background: rgba(10, 10, 20, 0.42);
  border-color: rgba(255, 255, 255, 0.28);
  color: #fff;
}
.hero--image .counts > * { color: rgba(255, 255, 255, 0.95); }
.hero--image .handle { color: rgba(255, 255, 255, 0.9); }
.hero--image .bio { color: #fff; }
.hero-top, .hero-body { position: relative; z-index: 1; max-width: 1560px; margin: 0 auto; }
.hero-top { display: flex; align-items: center; gap: 12px; margin-bottom: 26px; }
/* 与搜索 / 消息 / 个人库等页面同一套圆形边框返回钮，不再用纯文字链接。 */
.back {
  width: 34px; height: 34px; display: grid; place-items: center;
  border-radius: 50%; border: 1px solid rgba(255, 255, 255, 0.16);
  color: var(--vp-im-text-primary); text-decoration: none;
}
.follow-row { display: flex; justify-content: flex-end; margin-top: 4px; }
.follow {
  padding: 5px 16px; border-radius: 99px; cursor: pointer; font-size: 12px;
  border: 1px solid var(--vp-im-accent);
  background: var(--vp-im-accent); color: #fff; font-weight: 600;
}
.follow.on {
  background: transparent; color: var(--vp-im-text-primary);
  border-color: rgba(255, 255, 255, 0.22); font-weight: 500;
}
.follow:disabled { opacity: 0.6; cursor: not-allowed; }
.hero-body { display: flex; align-items: flex-start; gap: 22px; }
.avatar {
  width: 104px; height: 104px; flex: none; border-radius: 50%; overflow: hidden;
  display: grid; place-items: center;
  background: linear-gradient(145deg, #8e9bd8, #6b6fa8);
  border: 2px solid rgba(255, 255, 255, 0.28);
  font-size: 34px; color: #fff;
  box-shadow: 0 8px 28px rgba(0, 0, 0, 0.28);
}
.avatar img { width: 100%; height: 100%; object-fit: cover; display: block; }
.who { min-width: 0; flex: 1; display: grid; gap: 8px; }
.name { display: flex; align-items: center; gap: 8px; }
.name strong {
  display: inline-flex; align-items: center; gap: 6px;
  font-size: 20px; font-weight: 600; letter-spacing: 0.01em;
}
.counts { display: flex; align-items: baseline; gap: 22px; }
.counts > * {
  display: inline-flex; align-items: baseline; gap: 5px;
  color: rgba(255, 255, 255, 0.72); font-size: 12px;
}
.counts strong { font-size: 14px; font-weight: 600; color: #fff; }
.handle { margin: 0; font-size: 12px; color: rgba(255, 255, 255, 0.6); }
.bio {
  margin: 0; font-size: 12px; line-height: 1.6;
  color: rgba(255, 255, 255, 0.86); overflow-wrap: anywhere;
}
.follow-err { margin: 0; font-size: 11px; color: #ff9d94; }

.tabbar {
  max-width: 1560px; margin: 0 auto; padding: 0 28px;
  display: flex; align-items: center; gap: 16px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
}
.tabs { display: flex; align-items: center; gap: 4px; min-width: 0; }
.tab-current {
  position: relative; display: inline-flex; align-items: center; gap: 5px;
  padding: 14px 12px 13px; color: var(--vp-im-text-primary);
  font-size: 14px; font-weight: 600; white-space: nowrap;
}
.tab-current small { font-size: 12px; opacity: 0.75; }
.tab-current::after {
  content: ''; position: absolute; left: 12px; right: 12px; bottom: 0;
  height: 3px; border-radius: 3px 3px 0 0; background: var(--vp-im-accent);
}
.search-row { max-width: 1560px; margin: 0 auto; padding: 16px 28px 12px; display: flex; justify-content: flex-end; }
.search {
  display: inline-flex; align-items: center; gap: 8px; width: 240px; max-width: 100%;
  padding: 7px 12px; border-radius: 8px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.09);
  color: var(--vp-im-text-secondary);
}
.search:focus-within { border-color: rgba(255, 255, 255, 0.26); }
.search input {
  flex: 1; min-width: 0; border: 0; background: transparent; outline: none;
  color: var(--vp-im-text-primary); font-size: 12px;
}
.search input:focus-visible { box-shadow: none; }
.search input::placeholder { color: rgba(255, 255, 255, 0.4); }

.grid {
  max-width: 1560px; margin: 0 auto; padding: 0 28px;
  display: grid; gap: 18px 14px;
  grid-template-columns: repeat(6, minmax(0, 1fr));
}
.card { min-width: 0; display: grid; gap: 5px; }
.cover {
  position: relative; display: block; aspect-ratio: 3 / 4; overflow: hidden;
  border-radius: 6px; background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.06);
}
.cover img { width: 100%; height: 100%; object-fit: cover; display: block; }
.cover-fallback {
  position: absolute; inset: 0; display: grid; place-content: center; justify-items: center; gap: 6px;
  color: rgba(255, 255, 255, 0.5);
  background: linear-gradient(150deg, rgba(48, 52, 86, 0.85), rgba(24, 24, 42, 0.95));
}
.cover-fallback.image { background: linear-gradient(150deg, rgba(70, 48, 86, 0.85), rgba(26, 22, 44, 0.95)); }
.cover-fallback em { font-style: normal; font-size: 11px; }
.likes {
  position: absolute; left: 8px; bottom: 8px; display: inline-flex; align-items: center; gap: 4px;
  font-size: 12px; font-weight: 500; color: #fff;
  text-shadow: 0 1px 4px rgba(0, 0, 0, 0.7);
}
.caption {
  font-size: 13px; line-height: 1.4; color: var(--vp-im-text-primary);
  text-decoration: none; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.caption:hover { color: var(--vp-im-accent); }
.empty {
  max-width: 1560px; margin: 24px auto; padding: 0 28px; text-align: center;
  font-size: 13px; color: var(--vp-im-text-secondary);
}

@media (max-width: 1400px) { .grid { grid-template-columns: repeat(5, minmax(0, 1fr)); } }
@media (max-width: 1100px) { .grid { grid-template-columns: repeat(4, minmax(0, 1fr)); } }
@media (max-width: 780px) {
  .hero { padding: 12px 16px 18px; }
  .hero-top { margin-bottom: 18px; }
  .hero-body { gap: 14px; }
  .avatar { width: 76px; height: 76px; font-size: 26px; }
  .name strong { font-size: 17px; }
  .counts { gap: 14px; }
  .tabbar, .grid, .search-row { padding-left: 16px; padding-right: 16px; }
  .grid { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px 10px; }
  .search-row { justify-content: stretch; }
  .search { width: 100%; }
}
@media (max-width: 480px) {
  .grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
