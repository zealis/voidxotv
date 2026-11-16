<script setup lang="ts">
// 「安全验证」弹窗：只在点击登录 / 注册 / 发验证码 / 保存密码之后出现，
// 不占表单位置。四家服务商各自加载官方脚本，结果交给 useCaptcha 继续原提交。
import { useCaptcha, type CaptchaPayload } from '~/composables/useCaptcha'

const { dialog, settle } = useCaptcha()

const host = ref<HTMLElement | null>(null)
const label = ref('')
const failed = ref('')
const mounting = ref(false)
// attempt 递增触发重新挂载：组件报错后给一个「重新加载」的出口。
const attempt = ref(0)
let widgetID: string | number | null = null
let geetest: { destroy?: () => void } | null = null

const PROVIDER_LABEL: Record<string, string> = {
  turnstile: 'Cloudflare',
  geetest: 'GeeTest',
  recaptcha: 'reCAPTCHA',
  hcaptcha: 'hCaptcha',
}

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

// 服务商错误码翻成人话：1102xx 是「站点或域名不被接受」，300xxx 是连不上验证服务。
// 原始码只打控制台，界面只留可操作的一句。
function describe(provider: string, code?: string): string {
  if (code?.startsWith('1102')) return '当前域名未在验证服务中启用，请添加后再试'
  if (code?.startsWith('300')) return '网络无法连接验证服务，请检查网络后重试'
  return provider === 'hcaptcha' ? '验证失败，请重试' : '验证组件加载失败，请重试'
}

async function waitFor<T>(pick: () => T | undefined, labelText: string): Promise<T> {
  for (let i = 0; i < 80; i++) {
    const value = pick()
    if (value) return value
    await sleep(100)
  }
  throw new Error(`${labelText}加载超时`)
}

function loadScript(src: string, key: string): Promise<void> {
  if (document.querySelector(`script[data-captcha="${key}"]`)) return Promise.resolve()
  return new Promise((resolve, reject) => {
    const el = document.createElement('script')
    el.src = src
    el.async = true
    el.dataset.captcha = key
    el.onload = () => resolve()
    el.onerror = () => reject(new Error('验证组件加载失败'))
    document.head.appendChild(el)
  })
}

function teardown() {
  if (widgetID !== null) {
    const turnstile = (window as any).turnstile
    const grecaptcha = (window as any).grecaptcha
    const hcaptcha = (window as any).hcaptcha
    if (turnstile?.remove) turnstile.remove(widgetID)
    if (grecaptcha?.reset) try { grecaptcha.reset(widgetID) } catch { /* 已移除 */ }
    if (hcaptcha?.remove) try { hcaptcha.remove(widgetID) } catch { /* 已移除 */ }
    widgetID = null
  }
  if (geetest?.destroy) try { geetest.destroy() } catch { /* 已移除 */ }
  geetest = null
}

async function mountWidget() {
  if (!dialog.value.open || !host.value) return
  mounting.value = true
  failed.value = ''
  const fail = (code?: string) => {
    if (code) console.warn('[captcha]', dialog.value.provider, 'error', code)
    failed.value = describe(dialog.value.provider, code)
  }
  label.value = PROVIDER_LABEL[dialog.value.provider] || ''
  teardown()
  // 每次都换一个新的容器：Turnstile 不允许对同一元素重复 render。
  const slot = document.createElement('div')
  slot.className = 'captcha-slot'
  host.value.replaceChildren(slot)
  const done = (payload: CaptchaPayload) => settle(payload)

  try {
    if (dialog.value.provider === 'turnstile') {
      await loadScript('https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit', 'turnstile')
      const api = await waitFor(() => (window as any).turnstile, 'Cloudflare')
      widgetID = api.render(slot, {
        sitekey: dialog.value.siteKey,
        theme: 'light',
        language: 'zh-cn',
        callback: (token: string) => done({ token }),
        'error-callback': (code?: string) => fail(code),
        'timeout-callback': () => fail(),
      })
    } else if (dialog.value.provider === 'recaptcha') {
      await loadScript('https://www.google.com/recaptcha/api.js?render=explicit&hl=zh-CN', 'recaptcha')
      const api = await waitFor(() => (window as any).grecaptcha, 'reCAPTCHA')
      await new Promise<void>((resolve) => api.ready(resolve))
      widgetID = api.render(slot, {
        sitekey: dialog.value.siteKey,
        callback: (token: string) => done({ token }),
        'error-callback': () => fail(),
      })
    } else if (dialog.value.provider === 'hcaptcha') {
      await loadScript('https://js.hcaptcha.com/1/api.js?render=explicit&hl=zh-CN', 'hcaptcha')
      const api = await waitFor(() => (window as any).hcaptcha, 'hCaptcha')
      widgetID = api.render(slot, {
        sitekey: dialog.value.siteKey,
        theme: 'light',
        callback: (token: string) => done({ token }),
        'error-callback': () => fail(),
      })
    } else if (dialog.value.provider === 'geetest') {
      await loadScript('https://static.geetest.com/v4/gt4.js', 'geetest')
      const init = await waitFor(() => (window as any).initGeetest4, 'GeeTest')
      init({ captchaId: dialog.value.siteKey, product: 'bind', language: 'zho' }, (instance: any) => {
        geetest = instance
        instance.appendTo(slot)
        instance.onSuccess(() => {
          const value = instance.getValidate?.() || {}
          done({
            lot_number: value.lot_number,
            captcha_output: value.captcha_output,
            pass_token: value.pass_token,
            gen_time: value.gen_time,
          })
        })
        instance.onError?.(() => fail())
      })
    } else {
      failed.value = '验证方式暂不可用'
    }
  } catch (cause) {
    failed.value = cause instanceof Error ? cause.message : '验证组件加载失败，请重试'
  } finally {
    mounting.value = false
  }
}

// 只盯「开关 + 序号 + 重试次数」三个标量：getter 返回数组每次都是新引用，会无限重挂组件。
watch(() => `${dialog.value.open}:${dialog.value.nonce}:${attempt.value}`, () => {
  if (dialog.value.open) void nextTick(mountWidget)
  else teardown()
})

function retry() {
  attempt.value += 1
}

onBeforeUnmount(teardown)

function cancel() {
  settle(null)
}
</script>

<template>
  <Teleport to="body">
    <div v-if="dialog.open" class="captcha-mask" role="presentation" @click.self="cancel">
      <div class="captcha-card" role="dialog" aria-modal="true" aria-label="安全验证">
        <div class="captcha-head">
          <h2>安全验证</h2>
          <button type="button" class="captcha-close" aria-label="关闭" @click="cancel">×</button>
        </div>
        <p class="captcha-tip">请完成下方验证，通过后会自动继续。</p>
        <div class="captcha-host">
          <span v-if="mounting" class="captcha-loading">正在验证…</span>
          <!-- 纯挂载点：内部由第三方 SDK 接管，Vue 不在这里渲染任何节点，
               否则 replaceChildren 会删掉 v-if 的注释锚点导致 patch 报错。 -->
          <div ref="host" class="captcha-mount" />
        </div>
        <p v-if="failed" class="captcha-error" role="alert">
          {{ failed }}
          <button type="button" class="captcha-retry" @click="retry">重新加载</button>
        </p>
        <div class="captcha-foot">
          <span v-if="label" class="captcha-brand">{{ label }}</span>
          <button type="button" class="captcha-cancel" @click="cancel">取消</button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.captcha-mask {
  position: fixed;
  inset: 0;
  z-index: 80;
  display: grid;
  place-items: center;
  padding: 16px;
  background: rgba(6, 6, 10, 0.62);
  backdrop-filter: blur(2px);
}
/* 白卡：四家的组件本身都是浅色底，套深色壳会显得割裂。 */
.captcha-card {
  width: min(420px, calc(100vw - 32px));
  box-sizing: border-box;
  padding: 20px 22px 16px;
  border-radius: 16px;
  background: #fff;
  color: #18181b;
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.36);
}
.captcha-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.captcha-head h2 {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
  letter-spacing: 0.01em;
}
.captcha-close {
  width: 28px;
  height: 28px;
  display: grid;
  place-items: center;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: #71717a;
  font-size: 20px;
  line-height: 1;
  cursor: pointer;
}
.captcha-close:hover { background: #f4f4f5; color: #18181b; }
.captcha-tip {
  margin: 8px 0 16px;
  font-size: 13px;
  line-height: 1.6;
  color: #52525b;
}
.captcha-host {
  display: grid;
  place-items: center;
  gap: 8px;
  min-height: 78px;
}
.captcha-mount { display: grid; place-items: center; }
.captcha-loading { font-size: 13px; color: #71717a; }
.captcha-error {
  margin: 10px 0 0;
  font-size: 12px;
  color: #c8322b;
}
.captcha-retry {
  margin-left: 8px;
  padding: 0;
  border: 0;
  background: transparent;
  color: #c8322b;
  font-size: 12px;
  text-decoration: underline;
  text-underline-offset: 2px;
  cursor: pointer;
}
.captcha-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 14px;
}
.captcha-brand {
  font-size: 11px;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: #a1a1aa;
}
.captcha-cancel {
  border: 0;
  background: transparent;
  color: #52525b;
  font-size: 12px;
  cursor: pointer;
}
.captcha-cancel:hover { color: #18181b; }
</style>
