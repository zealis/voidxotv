<script setup lang="ts">
// 登录设备管理（设置 → 登录设备管理）：列出活跃会话，可退出其他在线设备。
// 退出要求 step-up 确认（通行密钥 / 两步验证 / 密码链），由 useApi 的
// step_up_required 拦截器自动弹出，与服务端 RequireStepUp 对应。
import { errorMessage, useApi } from '~/composables/useApi'

const { api } = useApi()

interface DeviceItem {
  hash: string
  device: string
  browser: string
  ip?: string
  created_at: string
  expires_at: string
  current: boolean
}

const devices = ref<DeviceItem[]>([])
const { phase, errorText, retrying, begin, succeed, fail } = useAsyncState({
  isEmpty: () => devices.value.length === 0,
})
const message = ref('')
const revoking = ref<string | null>(null)
const revokeBusy = ref(false)

async function load() {
  begin()
  try {
    const data = await api<DeviceItem[]>('/api/v1/auth/sessions')
    devices.value = data
    // succeed 的参数是「是否为空」：isEmpty 选项已经接管判定，这里不传。
    succeed()
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      fail('登录状态已失效，请重新登录')
      return
    }
    fail(errorMessage(error))
  }
}

function stamp(iso: string): string {
  const value = new Date(iso)
  if (Number.isNaN(value.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${value.getFullYear()}-${pad(value.getMonth() + 1)}-${pad(value.getDate())} ${pad(value.getHours())}:${pad(value.getMinutes())}:${pad(value.getSeconds())}`
}

const revokingDevice = computed(() => devices.value.find((item) => item.hash === revoking.value) || null)

async function revoke() {
  const hash = revoking.value
  if (!hash || revokeBusy.value) return
  revokeBusy.value = true
  message.value = ''
  try {
    await api(`/api/v1/auth/sessions/${hash}`, { method: 'DELETE' })
    devices.value = devices.value.filter((item) => item.hash !== hash)
    revoking.value = null
    message.value = '该设备已退出登录'
  } catch (error) {
    message.value = errorMessage(error)
  } finally {
    revokeBusy.value = false
  }
}

onMounted(load)
</script>

<template>
  <main class="settings" data-surface="tool">
    <header class="bar">
      <NuxtLink to="/settings" class="back" aria-label="返回设置">←</NuxtLink>
      <h1>登录设备管理</h1>
      <span v-if="message" class="saved" role="status">{{ message }}</span>
    </header>

    <VpAsyncState
      v-if="phase !== 'ready'" :state="phase" :error="errorText" :retrying="retrying"
      variant="list" empty-title="暂无登录设备" empty-hint="登录后这里会显示最近登录的设备。"
      @retry="load()"
    />

    <template v-else>
      <section class="group">
        <h2>最近登录的设备</h2>
        <ul class="device-list">
          <li v-for="item in devices" :key="item.hash" class="device">
            <span class="glyph" aria-hidden="true">
              <ImIcon :name="item.device.includes('手机') || item.device.includes('iPhone') || item.device.includes('iPad') ? 'phone' : 'device'" :size="20" />
            </span>
            <div class="device-info">
              <div class="device-head">
                <strong>{{ item.device }}</strong>
                <span v-if="item.current" class="online" role="status">当前在线</span>
              </div>
              <span class="meta">{{ item.ip || 'IP 未知' }} · {{ item.browser }}</span>
            </div>
            <div class="device-side">
              <time class="time" :datetime="item.created_at">{{ stamp(item.created_at) }}</time>
              <button
                v-if="!item.current" type="button" class="btn"
                :disabled="revokeBusy" @click="revoking = item.hash"
              >退出设备</button>
            </div>
          </li>
        </ul>
        <p class="foot-note">退出其他设备后，该设备需要重新登录才能继续访问。当前设备请在设置页右上角「退出登录」里操作。</p>
      </section>
    </template>

    <VpDialog
      :open="!!revokingDevice" title="退出设备" :busy="revokeBusy"
      @close="revoking = null" @confirm="revoke"
    >
      <p class="confirm-text">
        确定退出「{{ revokingDevice?.device }}（{{ revokingDevice?.browser }}）」吗？
        退出后该设备需要重新登录；为确认是你本人操作，需要先完成一次安全验证。
      </p>
      <div class="dialog-actions">
        <button type="button" class="btn" @click="revoking = null">取消</button>
        <button type="button" class="btn primary" :disabled="revokeBusy" @click="revoke">
          {{ revokeBusy ? '退出中…' : '确认退出' }}
        </button>
      </div>
    </VpDialog>
  </main>
</template>

<style scoped>
/* 与设置页同一套视觉语言（§11.5 工具页令牌），样式口径保持一致。 */
.settings {
  min-height: 100%;
  padding: 18px 18px calc(40px + env(safe-area-inset-bottom));
  box-sizing: border-box;
  color: var(--vp-tool-text);
}
.bar { display: flex; align-items: center; gap: 10px; max-width: 720px; margin: 0 auto 16px; }
.back {
  width: 34px; height: 34px; display: grid; place-items: center;
  border-radius: 50%; border: 1px solid var(--vp-tool-border-strong);
  color: var(--vp-tool-text); text-decoration: none;
}
.bar h1 { margin: 0; font-size: 18px; }
.saved { margin-left: auto; font-size: 12px; color: var(--vp-tool-accent-ink); }

.group {
  max-width: 720px; margin: 0 auto 14px; padding: 6px 16px 12px;
  border-radius: 16px;
  background: var(--vp-tool-surface);
  border: 1px solid var(--vp-tool-border);
}
.group h2 {
  margin: 12px 0 4px; font-size: 12px; font-weight: 600;
  letter-spacing: 0.06em; color: var(--vp-tool-text-2);
}
.device-list { list-style: none; margin: 0; padding: 0; }
.device {
  display: flex; align-items: center; gap: 12px;
  min-height: 54px; padding: 10px 0;
  border-top: 1px solid var(--vp-tool-divider);
}
.device:first-child { border-top: 0; }
.glyph {
  width: 40px; height: 40px; flex: none; border-radius: 12px;
  display: grid; place-items: center;
  background: var(--vp-tool-surface-2); border: 1px solid var(--vp-tool-border);
  color: var(--vp-tool-text-2);
}
.device-info { flex: 1; min-width: 0; display: grid; gap: 3px; }
.device-head { display: flex; align-items: center; gap: 8px; }
.device-head strong { font-size: 14px; font-weight: 600; }
.online { font-size: 11px; color: var(--vp-tool-positive); }
.meta { font-size: 11px; line-height: 1.5; color: var(--vp-tool-text-2); }
.device-side { flex: none; display: grid; gap: 6px; justify-items: end; }
.time { font-size: 11px; color: var(--vp-tool-text-2); }
.btn {
  padding: 6px 12px; border-radius: 99px; cursor: pointer; font-size: 11px; font-family: inherit;
  border: 1px solid var(--vp-tool-danger-border); background: transparent;
  color: var(--vp-tool-danger-ink);
}
.btn:disabled { opacity: .6; cursor: not-allowed; }
.foot-note {
  margin: 12px 0 4px; padding-top: 10px; border-top: 1px solid var(--vp-tool-divider);
  font-size: 11px; line-height: 1.6; color: var(--vp-tool-text-2);
}
.confirm-text { margin: -4px 0 14px; font-size: 13px; line-height: 1.7; }
.dialog-actions { display: flex; justify-content: flex-end; gap: 10px; }
.dialog-actions .btn {
  padding: 9px 18px; border-radius: 10px; font-size: 13px;
  border: 1px solid var(--vp-tool-border); background: transparent; color: inherit; cursor: pointer;
}
.dialog-actions .btn.primary {
  border-color: transparent; background: var(--vp-tool-danger-ink); color: #fff;
}
.dialog-actions .btn:disabled { opacity: .6; cursor: not-allowed; }
</style>
