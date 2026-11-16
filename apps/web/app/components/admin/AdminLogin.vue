<script setup lang="ts">
import { ElAlert, ElButton, ElForm, ElFormItem, ElInput } from 'element-plus'

const emit = defineEmits<{ success: [] }>()
const { login } = useAdminApi()

const email = ref('')
const password = ref('')
const totpCode = ref('')
const needTotp = ref(false)
const pending = ref(false)
const error = ref('')

// 后台账号也记 30 天：期内回来只需通行密钥；可切换账号走密码登录。
const REMEMBER_KEY = 'yj_admin_passkey_account'
const REMEMBER_DAYS = 30
const adminPasskey = useAdminPasskey()
const remembered = ref('')
// 默认先显示密码表单：只有「记住过账号 + 后台确实有密钥」才切到通行密钥入口，
// 否则（比如密钥刚被删）会既没有入口也没有表单。
const showPassword = ref(true)
const passkeyBusy = ref(false)
// 后台还没登记过任何通行密钥时不显示入口，避免用户点下去只看到「验证失败」。
const passkeyAvailable = ref(false)

function readRemembered(): string {
  if (!import.meta.client) return ''
  try {
    const raw = JSON.parse(localStorage.getItem(REMEMBER_KEY) || 'null') as { email: string; at: number } | null
    if (!raw?.email || Date.now() - raw.at > REMEMBER_DAYS * 24 * 60 * 60 * 1000) {
      localStorage.removeItem(REMEMBER_KEY)
      return ''
    }
    return raw.email
  } catch { return '' }
}

function remember(emailValue: string) {
  if (!import.meta.client || !emailValue) return
  localStorage.setItem(REMEMBER_KEY, JSON.stringify({ email: emailValue, at: Date.now() }))
}

onMounted(async () => {
  remembered.value = readRemembered()
  if (remembered.value && adminPasskey.supported) {
    passkeyAvailable.value = await adminPasskey.available()
  }
  showPassword.value = !(remembered.value && passkeyAvailable.value)
})

function switchAccount() {
  if (import.meta.client) localStorage.removeItem(REMEMBER_KEY)
  remembered.value = ''
  showPassword.value = true
  error.value = ''
}

async function loginWithPasskey() {
  if (passkeyBusy.value) return
  passkeyBusy.value = true
  error.value = ''
  try {
    await adminPasskey.login()
    emit('success')
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '通行密钥验证失败'
  } finally {
    passkeyBusy.value = false
  }
}

async function submit() {
  if (pending.value) return
  error.value = ''
  if (!email.value.trim() || !password.value) {
    error.value = '请输入管理员邮箱与密码'
    return
  }
  pending.value = true
  try {
    await login(email.value.trim(), password.value, totpCode.value.trim() || undefined)
    remember(email.value.trim())
    password.value = ''
    totpCode.value = ''
    needTotp.value = false
    emit('success')
  } catch (cause) {
    // 服务端要求动态码（§11.6）：request 抛出的 message 即服务端文案。
    if (/动态验证码/.test(cause instanceof Error ? cause.message : String(cause))) {
      needTotp.value = true
    }
    error.value = cause instanceof Error ? cause.message : '登录失败'
  } finally {
    pending.value = false
  }
}
</script>

<template>
  <div class="admin-login">
    <div class="login-card">
      <div class="brand">
        <span class="mark">夜</span>
        <div>
          <strong>夜街 · 运营后台</strong>
          <p>管理账号与普通用户体系分离，权限在服务端校验</p>
        </div>
      </div>

      <ElAlert v-if="error" :title="error" type="error" :closable="false" show-icon />

      <div v-if="remembered && !showPassword && adminPasskey.supported && passkeyAvailable" class="passkey-entry">
        <p class="passkey-who">继续使用 {{ remembered }}</p>
        <ElButton type="primary" class="submit" :loading="passkeyBusy" @click="loginWithPasskey">
          使用通行密钥登录
        </ElButton>
        <ElButton link @click="switchAccount">切换账号</ElButton>
      </div>

      <ElForm v-if="!remembered || showPassword" label-position="top" @submit.prevent="submit">
        <ElFormItem label="管理员邮箱">
          <ElInput
            v-model="email" type="email" placeholder="如 ops@nightstreet.cn"
            autocomplete="username" @keyup.enter="submit"
          />
        </ElFormItem>
        <ElFormItem label="密码">
          <ElInput
            v-model="password" type="password" show-password
            placeholder="后台独立密码" autocomplete="current-password"
            @keyup.enter="submit"
          />
        </ElFormItem>
        <ElFormItem v-if="needTotp" label="动态验证码（TOTP）">
          <ElInput
            v-model="totpCode" inputmode="numeric" maxlength="6"
            placeholder="6 位动态码" @keyup.enter="submit"
          />
        </ElFormItem>
        <ElButton type="primary" class="submit" :loading="pending" @click="submit">
          登录后台
        </ElButton>
      </ElForm>

      <p class="hint">
        开发环境账号由 <code>go run ./cmd/seed</code> 创建；生产环境不提供演示账号。
      </p>
    </div>
  </div>
</template>

<style scoped>
.admin-login {
  min-height: 100dvh;
  display: grid;
  place-items: center;
  padding: 24px;
  background:
    radial-gradient(1200px 600px at 15% -10%, rgba(255, 46, 126, 0.16), transparent 60%),
    radial-gradient(900px 500px at 90% 110%, rgba(34, 211, 238, 0.12), transparent 60%),
    #0b0b0d;
  color: #f5f5f7;
}
.login-card {
  width: min(420px, 100%);
  display: grid;
  gap: 18px;
  padding: 28px;
  border-radius: 18px;
  background: rgba(22, 22, 26, 0.92);
  border: 1px solid rgba(255, 255, 255, 0.08);
}
.brand { display: flex; gap: 12px; align-items: center; }
.mark {
  width: 40px; height: 40px; border-radius: 12px;
  display: grid; place-items: center;
  background: linear-gradient(135deg, #ff2e7e, #ff6aa2);
  font-weight: 700;
}
.brand strong { display: block; font-size: 16px; }
.brand p { margin: 4px 0 0; font-size: 12px; color: #a1a1aa; }
.submit { width: 100%; }
.passkey-entry { display: grid; gap: 12px; }
.passkey-who { margin: 0; font-size: 13px; color: #d4d4d8; text-align: center; }
.hint { margin: 0; font-size: 12px; line-height: 1.6; color: #8b8b93; }
.hint code { color: #d4d4d8; }
</style>
