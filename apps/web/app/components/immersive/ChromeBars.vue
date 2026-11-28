<script setup lang="ts">
// 沉浸流顶部栏（关注 / 推荐）+ 底部主导航（Page 1）。
// 底栏本体在 BottomNav.vue，普通工具页也复用它；这里只负责顶部的频道切换。
// 直播入口位为首期演进预留，按 §6.1 不渲染、不留空占位。
//
// 详情页（/video、/image、作者连播）不是首页，左上是「返回上一页」而不是频道切换：
// back=true 时渲染一颗独立的 34×34 圆形返回钮，层级压在顶栏之上，因此视频暂停、
// 顶栏滑入时它不会跟着位移或被频道文字挤开；show-channels=false 同时撤掉死掉的频道页签。
const props = withDefaults(defineProps<{
  channel?: 'follow' | 'recommend'
  showNav?: boolean
  // 底栏是否收起：视频播放中、或图片浏览态（点画面可唤出）。
  // 只在 PC 端（≥781px）生效，移动端始终常驻。
  collapsed?: boolean
  // 非首页沉浸页：左上角返回上一页。
  back?: boolean
  // 首页才需要频道切换；详情页关掉，避免点了没反应的死按钮。
  showChannels?: boolean
}>(), {
  channel: 'recommend',
  showNav: true,
  collapsed: false,
  back: false,
  showChannels: true,
})
const emit = defineEmits<{
  'update:channel': [value: 'follow' | 'recommend']
}>()

const router = useRouter()
// 站内还有上一页就回退；直接打开深链接时回首页，避免把访客留在空白页。
function goBack() {
  const state = import.meta.client ? (window.history.state as { back?: string } | null) : null
  if (state?.back) router.back()
  else void navigateTo('/')
}
</script>

<template>
  <header
    class="topbar vp-glass"
    :class="{
      'topbar--no-nav': !props.showNav,
      'topbar--auto-hide': props.collapsed,
      'topbar--solo': !props.showChannels,
    }"
  >
    <div v-if="props.showChannels" class="channels" role="tablist" aria-label="内容频道">
      <button
        type="button" role="tab" :aria-selected="props.channel === 'follow'"
        :class="{ active: props.channel === 'follow' }"
        @click="emit('update:channel', 'follow')"
      >
        关注<span v-if="props.channel === 'follow'" class="indicator" />
      </button>
      <button
        type="button" role="tab" :aria-selected="props.channel === 'recommend'"
        :class="{ active: props.channel === 'recommend' }"
        @click="emit('update:channel', 'recommend')"
      >
        推荐<span v-if="props.channel === 'recommend'" class="indicator" />
      </button>
    </div>
    <NuxtLink to="/search" class="icon-btn" aria-label="搜索">
      <ImIcon name="search" :size="22" />
    </NuxtLink>
  </header>

  <!-- 返回钮独立于顶栏：不参与 auto-hide 的位移，暂停时只多出顶栏背景，不会跳动。 -->
  <button v-if="props.back" type="button" class="back-fab" aria-label="返回上一页" @click="goBack">
    <span aria-hidden="true">←</span>
  </button>

  <BottomNav v-if="props.showNav" :collapsed="props.collapsed" />
</template>

<style scoped>
.topbar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: var(--vp-im-z-topbar);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: calc(10px + env(safe-area-inset-top)) 16px 10px;
  border-width: 0 0 1px;
  border-radius: 0;
}
.channels { display: flex; align-items: center; gap: 20px; }
.channels button {
  position: relative;
  padding: 6px 0 8px;
  border: 0;
  background: none;
  color: var(--vp-im-text-secondary);
  font-size: 15px;
  font-weight: 400;
  cursor: pointer;
}
.channels button.active { color: var(--vp-im-text-primary); font-weight: 700; }
.indicator {
  position: absolute;
  left: 50%;
  bottom: 0;
  width: 18px;
  height: 3px;
  border-radius: 2px;
  transform: translateX(-50%);
  background: var(--vp-im-accent);
}
.icon-btn {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  color: var(--vp-im-text-primary);
  text-decoration: none;
}
/* 详情页没有频道页签：搜索按钮靠右，左上角留给返回钮。 */
.topbar--solo { justify-content: flex-end; }
/* 返回钮：34×34 圆形（与消息 / 创作者页同一套），固定定位且层级高于顶栏，
   视频播放时顶栏收起它仍在，暂停后顶栏滑入也只多一层玻璃背景，位置不动。 */
.back-fab {
  position: fixed;
  top: calc(15px + env(safe-area-inset-top));
  left: 16px;
  z-index: calc(var(--vp-im-z-topbar) + 1);
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  padding: 0;
  border-radius: 50%;
  border: 1px solid rgba(255, 255, 255, 0.16);
  background: rgba(0, 0, 0, 0.28);
  backdrop-filter: blur(10px);
  color: var(--vp-im-text-primary);
  font-family: inherit;
  font-size: 15px;
  line-height: 1;
  cursor: pointer;
}
.back-fab:hover { background: rgba(0, 0, 0, 0.44); }
.back-fab:focus-visible { outline: 2px solid var(--vp-im-accent); outline-offset: 2px; }
/* PC 端：与底栏同一套收起逻辑——视频播放中 / 图片浏览态顶栏一起退场，
   暂停（视频）或点画面（图片）才回来。移动端（≤780px）不匹配这条规则，顶栏常驻。
   collapsed 的语义由页面层算好（index.vue / ImmersiveDetail.vue 的 chromeCollapsed）。 */
@media (min-width: 781px) {
  .topbar { transition: opacity 200ms ease, transform 200ms ease, visibility 0s; }
  .topbar--auto-hide {
    opacity: 0;
    transform: translateY(-100%);
    visibility: hidden;
    pointer-events: none;
    transition: opacity 200ms ease, transform 200ms ease, visibility 0s linear 200ms;
  }
}
</style>
