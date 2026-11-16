<script setup lang="ts">
useSeoMeta({ robots: 'noindex,nofollow' })
// 桌面端登录 / 注册入口（Page 3 深色后台基线）。会话 Cookie 由同源 Go API 下发。
const { api, clearCsrf } = useApi()

const mode = ref<'login' | 'register'>('login')
const email = ref('')
const password = ref('')
const busy = ref(false)
const errorText = ref('')
// 开启两步验证的账号：浏览器只拿到一次性挑战，输入动态码 / 恢复码后才发会话。
const totpChallenge = ref('')
const totpCode = ref('')
// 记住上次成功登录的账号 30 天：期间回来只需通行密钥，也可切换成其它账号。
const REMEMBER_KEY = 'yj_passkey_account'
const REMEMBER_DAYS = 30
interface RememberedAccount { email: string; at: number }
const remembered = ref<RememberedAccount | null>(null)
// 默认先显示密码表单：只有「记住过账号 + 站点确实有凭证」才切到通行密钥入口。
const showPassword = ref(true)
const passkeyBusy = ref(false)
// 站点还没有任何前台通行密钥时不显示入口，避免点下去只得到「验证失败」。
const passkeyAvailable = ref(false)
const passkey = usePasskey()
const captcha = useCaptcha()

function readRemembered() {
  if (!import.meta.client) return null
  try {
    const raw = JSON.parse(localStorage.getItem(REMEMBER_KEY) || 'null') as RememberedAccount | null
    if (!raw?.email || typeof raw.at !== 'number') return null
    if (Date.now() - raw.at > REMEMBER_DAYS * 24 * 60 * 60 * 1000) {
      localStorage.removeItem(REMEMBER_KEY)
      return null
    }
    return raw
  } catch { return null }
}

function remember(emailValue: string) {
  if (!import.meta.client || !emailValue) return
  const entry = { email: emailValue, at: Date.now() }
  localStorage.setItem(REMEMBER_KEY, JSON.stringify(entry))
  // 同步内存里的状态：密码正确但停在两步验证页时，「返回登录」要能立刻
  // 看到「继续使用这个账号 + 通行密钥登录」，否则等于无路可退。
  remembered.value = entry
}

function switchAccount() {
  if (import.meta.client) localStorage.removeItem(REMEMBER_KEY)
  remembered.value = null
  showPassword.value = true
  errorText.value = ''
}

async function loginWithPasskey() {
  errorText.value = ''
  passkeyBusy.value = true
  try {
    await captcha.submit((payload) => passkey.login(payload))
    // 两步验证页也能直接走这条路：通行密钥本身就是第二因子，
    // 动态码输不出来时（换了手机 / 时间不准 / 验证器删了）不至于被锁在门外。
    totpChallenge.value = ''
    totpCode.value = ''
    remember(remembered.value?.email || '')
    await navigateTo(redirectTarget())
  } catch (cause) {
    errorText.value = cause instanceof Error ? cause.message : '通行密钥验证失败'
  } finally {
    passkeyBusy.value = false
  }
}

onMounted(async () => {
  remembered.value = readRemembered()
  // 配置要先拿到：submit 只有在服务端说「需要验证」时才会弹窗。
  void captcha.load()
  // 无论有没有记住账号都要查：两步验证页也要能给出「改用通行密钥登录」，
  // 那种场景下 remembered 往往是空的（换设备 / 清过缓存）。
  if (passkey.supported) passkeyAvailable.value = await passkey.available()
  showPassword.value = !(remembered.value && passkeyAvailable.value)
})
const route = useRoute()

// 登录只认「邮箱 + 密码」；夜街号（= 用户 ID）与默认昵称由服务端生成。
const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

// 登录后回到来源页：消息中心、草稿箱、设置等 7 处入口都带 redirect。
// 只接受站内绝对路径（单斜杠开头），挡掉 //evil.com 与 /\evil.com 这类开放重定向。
function redirectTarget(): string {
  const value = route.query.redirect
  const raw = Array.isArray(value) ? value[0] : value
  if (typeof raw !== 'string') return '/publish'
  const path = raw.trim()
  if (!path.startsWith('/') || path.startsWith('//') || path.startsWith('/\\')) return '/publish'
  return path
}

async function verifyTOTP() {
  errorText.value = ''
  if (!totpCode.value.trim()) {
    errorText.value = '请输入动态码或恢复码'
    return
  }
  busy.value = true
  try {
    // 开了两步验证的账号只在这一步要人机验证：密码那一步不弹，一个流程只出现一次。
    await captcha.submit((payload) => api('/api/v1/auth/totp/verify', {
      method: 'POST', csrf: false,
      body: {
        challenge: totpChallenge.value,
        code: totpCode.value.trim(),
        device_id: 'web-publish',
        captcha: payload,
      },
    }))
    totpChallenge.value = ''
    totpCode.value = ''
    await navigateTo(redirectTarget())
  } catch (error) {
    errorText.value = errorMessage(error)
    if (/过期|重新登录/.test(errorText.value)) totpChallenge.value = ''
  } finally {
    busy.value = false
  }
}

async function submit() {
  errorText.value = ''
  const account = email.value.trim().toLowerCase()
  if (!EMAIL_PATTERN.test(account)) {
    errorText.value = '请输入有效的邮箱地址'
    return
  }
  if (password.value.length < 8) {
    errorText.value = '密码至少 8 位'
    return
  }
  busy.value = true
  try {
    if (mode.value === 'register') {
      await captcha.submit((payload) => api('/api/v1/auth/register', {
        method: 'POST',
        body: { email: account, password: password.value, captcha: payload },
      }))
    }
    clearCsrf()
    const loginResult = await captcha.submit((payload) =>
      api<{ totp_required?: boolean; challenge?: string }>('/api/v1/auth/login', {
        method: 'POST',
        body: { email: account, password: password.value, device_id: 'web-publish', captcha: payload },
      }))
    remember(account)
    if (loginResult?.totp_required && loginResult.challenge) {
      totpChallenge.value = loginResult.challenge
      totpCode.value = ''
      // 密码已经验过了，账号是确定的：从挑战页「返回登录」应该落到
      // 「欢迎回来 + 通行密钥入口」，而不是再从零填一遍邮箱密码。
      showPassword.value = false
      return
    }
    await navigateTo(redirectTarget())
  } catch (error) {
    errorText.value = errorMessage(error)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="auth-shell" data-surface="immersive">
    <section class="auth-card">
      <header class="brand-row">
        <NuxtLink to="/" class="brand">夜街</NuxtLink>
        <span class="sub">创作者工作台</span>
      </header>

      <h1>{{ totpChallenge ? '两步验证' : remembered && showPassword === false ? '欢迎回来' : mode === 'login' ? '登录' : '创建账号' }}</h1>
      <p class="hint">
        {{ totpChallenge ? '输入验证器 App 的 6 位动态码；没有设备时可输入一次恢复码。'
          : remembered && showPassword === false ? `继续使用 ${remembered.email}` : '登录后即可上传、转码并发布作品。' }}
      </p>

      <!-- 30 天内回来：只需通行密钥；随时可以切换成其它账号。 -->
      <div
        v-if="remembered && !showPassword && !totpChallenge && passkey.supported && passkeyAvailable"
        class="passkey-entry"
      >
        <button class="primary" type="button" :disabled="passkeyBusy" @click="loginWithPasskey">
          {{ passkeyBusy ? '验证中…' : '使用通行密钥登录' }}
        </button>
        <button type="button" class="back-link" @click="switchAccount">切换账号</button>
        <p v-if="errorText" class="error" role="alert">{{ errorText }}</p>
      </div>

      <div v-if="!totpChallenge && (!remembered || showPassword)" class="tabs" role="tablist">
        <button type="button" :class="{ active: mode === 'login' }" @click="mode = 'login'">登录</button>
        <button type="button" :class="{ active: mode === 'register' }" @click="mode = 'register'">注册</button>
      </div>

      <form v-if="totpChallenge" @submit.prevent="verifyTOTP">
        <label>
          <span>动态码 / 恢复码</span>
          <input
            v-model="totpCode" inputmode="numeric" autocomplete="one-time-code"
            class="totp-input" placeholder="6 位动态码或一次恢复码"
          />
        </label>
        <p v-if="errorText" class="error" role="alert">{{ errorText }}</p>
        <button class="primary" type="submit" :disabled="busy">
          {{ busy ? '验证中…' : '验证并登录' }}
        </button>
        <button
          v-if="passkey.supported && passkeyAvailable" type="button" class="back-link"
          :disabled="passkeyBusy" @click="loginWithPasskey"
        >
          {{ passkeyBusy ? '验证中…' : '改用通行密钥登录' }}
        </button>
        <button type="button" class="back-link" @click="totpChallenge = ''; errorText = ''">返回登录</button>
      </form>

      <form v-else-if="!remembered || showPassword" @submit.prevent="submit">
        <label>
          <span>邮箱</span>
          <input v-model="email" type="email" inputmode="email" autocomplete="username" placeholder="you@example.com" />
        </label>
        <label>
          <span>密码</span>
          <input
            v-model="password" type="password"
            :autocomplete="mode === 'register' ? 'new-password' : 'current-password'"
            placeholder="至少 8 位"
          />
        </label>

        <p v-if="errorText" class="error" role="alert">{{ errorText }}</p>
        <button class="primary" type="submit" :disabled="busy">
          {{ busy ? '处理中…' : mode === 'login' ? '登录并前往发布' : '注册并登录' }}
        </button>
      </form>

      <p v-if="mode === 'login' && !totpChallenge && (!remembered || showPassword)" class="reset-link">
        <NuxtLink to="/reset-password">忘记密码？</NuxtLink>
      </p>

      <footer>这台设备会记住上次登录的账号，随时可以切换。</footer>
    </section>
  </main>
</template>

<style scoped>
.auth-shell {
  min-height: 100dvh;
  display: grid;
  place-items: center;
  padding: 32px;
  background: radial-gradient(circle at 20% 0%, rgba(255, 46, 126, 0.14), transparent 45%), var(--vp-im-bg);
  color: var(--vp-im-text-primary);
}
.auth-card {
  width: min(420px, 100%);
  padding: 32px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 18px;
  background: rgba(18, 18, 42, 0.82);
  box-shadow: 0 24px 70px rgba(0, 0, 0, 0.45);
}
.brand-row { display: flex; align-items: baseline; gap: 12px; }
.brand { color: var(--vp-color-brand); font-size: 22px; font-weight: 700; letter-spacing: 0.1em; text-decoration: none; }
.sub { color: var(--vp-im-text-secondary); font-size: 12px; }
h1 { margin: 28px 0 4px; font-size: 26px; }
.hint { margin: 0 0 20px; font-size: 13px; color: var(--vp-im-text-secondary); }
.tabs { display: flex; gap: 8px; margin-bottom: 22px; }
.tabs button {
  flex: 1; padding: 9px; border: 1px solid rgba(255,255,255,.12); border-radius: 9px;
  background: transparent; color: var(--vp-im-text-secondary); cursor: pointer; font-size: 13px;
}
.tabs button.active { border-color: var(--vp-color-brand); color: #fff; background: rgba(255, 46, 126, 0.16); }
form { display: grid; gap: 16px; }
.reset-link { margin: 14px 0 0; text-align: right; font-size: 12px; }
.reset-link a { color: var(--vp-im-text-secondary); }
label { display: grid; gap: 7px; font-size: 12px; color: var(--vp-im-text-secondary); }
input {
  padding: 11px 12px; border-radius: 9px; border: 1px solid rgba(255,255,255,.14);
  background: rgba(6, 6, 20, 0.75); color: #fff; font-size: 14px; outline: none;
}
input:focus { border-color: var(--vp-color-brand); }
.primary {
  margin-top: 6px; padding: 12px; border: 0; border-radius: 10px; cursor: pointer;
  background: var(--vp-color-brand); color: #fff; font-weight: 600; font-size: 14px;
}
.primary:disabled { opacity: 0.6; cursor: not-allowed; }
.error { margin: 0; padding: 9px 11px; border-radius: 8px; background: rgba(255, 70, 70, 0.14); color: #ffb4b4; font-size: 12px; }
.passkey-entry { display: grid; gap: 10px; margin-top: 20px; }
.passkey-entry .error { margin-top: 4px; }
.totp-input { letter-spacing: 4px; text-align: center; }
.back-link {
  display: block; margin: 12px auto 0; padding: 0;
  border: 0; background: none; color: var(--vp-im-text-secondary);
  font-size: 12px; cursor: pointer;
}
footer { margin-top: 22px; font-size: 11px; color: rgba(255, 255, 255, 0.42); text-align: center; }
</style>
