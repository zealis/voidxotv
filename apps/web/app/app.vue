<script setup lang="ts">
// 全站 WebSite + SearchAction 结构化数据（前端架构规范 §5.1）。
const requestURL = useRequestURL()

// 偏好只在客户端读一次：未登录时 load() 会安静退出。
// 路由切换时重算浏览器 UI 颜色：工具页浅色、沉浸页恒深色（§14）。
const { load: loadPreferences, applyTheme } = usePreferences()
const route = useRoute()
onMounted(() => { void loadPreferences() })
watch(() => route.fullPath, () => { applyTheme() })
useHead(() => ({
  script: [{
    type: 'application/ld+json',
    innerHTML: JSON.stringify({
      '@context': 'https://schema.org',
      '@type': 'WebSite',
      name: '夜街',
      url: requestURL.origin,
      potentialAction: {
        '@type': 'SearchAction',
        target: `${requestURL.origin}/search?q={search_term_string}`,
        'query-input': 'required name=search_term_string',
      },
    }),
  }],
}))
// 人机验证按需加载：服务商是可以随时开关的运行时配置，所以代码不能靠构建期裁剪，
// 但也没必要让每个人下载它 —— 只有服务端回 `captcha_required`、弹窗真要打开时，
// 才把这块组件（四家服务商的挂载逻辑）作为一个独立 chunk 拉下来。
const CaptchaDialog = defineAsyncComponent(() => import('~/components/base/CaptchaDialog.vue'))
// 只读弹窗开关，不引 useCaptcha：那个 composable 带配置请求与提交流程，
// 引进来会让关闭人机验证的站点也下载一份验证相关代码。
// 与 useCaptcha 用同一个 useState key（同 key 即同一份状态），所以这里只声明不引入。
const captchaDialog = useState('captcha-dialog', () => ({
  open: false, provider: 'off', siteKey: '', nonce: 0,
}))
const captchaOpen = computed(() => captchaDialog.value.open)
</script>

<template>
  <NuxtPage />
  <!-- 登录 / 注册弹窗挂在这里：前台任何页面都能唤起，不打断当前内容。 -->
  <VpAuthDialog />
  <!-- 删除作品 / 评论 / 图片 / 头像前的身份确认。 -->
  <StepUpDialog />
  <!-- 人机验证：点击登录 / 注册 / 发验证码后才弹，不占表单位置；未启用时不会加载。 -->
  <CaptchaDialog v-if="captchaOpen" />
</template>

<style>
/* 「通用 → 减少动效」：把过渡与动画压到近乎瞬时，不影响状态本身。 */
html.vp-reduce-motion *,
html.vp-reduce-motion *::before,
html.vp-reduce-motion *::after {
  animation-duration: 0.001ms !important;
  animation-iteration-count: 1 !important;
  transition-duration: 0.001ms !important;
  scroll-behavior: auto !important;
}

html,
body,
#__nuxt {
  height: 100%;
  margin: 0;
  background: var(--vp-im-bg, #0a0a1f);
  color: #fff;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC',
    'Hiragino Sans GB', 'Microsoft YaHei', sans-serif;
}
</style>
