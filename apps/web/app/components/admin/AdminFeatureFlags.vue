<script setup lang="ts">
// 功能开关（§4.7）：目前只有「GIF 表情包」一项。
// 图源密钥只存服务端：评论区的 GIF 搜索走本站代理，浏览器永远拿不到 id/key。
import { ElButton, ElInput, ElMessage, ElOption, ElSelect, ElSwitch } from 'element-plus'

interface GifConfig {
  provider: string
  apihz_line: string
  apihz_id: string
  apihz_key: string
  apihz_limit: number
  cache_days: number
  klipy_key: string
  klipy_filter: string
  klipy_locale: string
  klipy_limit: number
  klipy_cache_days: number
}

const { request, can } = useAdminApi()
const writable = computed(() => can('settings:write'))

const loading = ref(true)
const saving = ref(false)
const error = ref('')
const ready = ref(false)
const config = reactive<GifConfig>({
  provider: 'off', apihz_line: 'cn', apihz_id: '', apihz_key: '',
  apihz_limit: 20, cache_days: 7,
  klipy_key: '', klipy_filter: 'off', klipy_locale: 'cn',
  klipy_limit: 24, klipy_cache_days: 1,
})

// 档位标签用中文，上游枚举值留在 value 里：后台不该让人看 API 参数名。
const klipyFilters = [
  { value: 'off', label: '不限' },
  { value: 'low', label: '低' },
  { value: 'medium', label: '中' },
  { value: 'high', label: '高' },
]

async function load() {
  loading.value = true
  error.value = ''
  try {
    const data = await request<{ config: GifConfig; ready: boolean }>('/api/v1/admin/settings/gif')
    Object.assign(config, data.config)
    ready.value = data.ready
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '加载失败'
  } finally {
    loading.value = false
  }
}

async function save() {
  if (saving.value) return
  saving.value = true
  error.value = ''
  try {
    const data = await request<{ config: GifConfig; ready: boolean }>('/api/v1/admin/settings/gif', {
      method: 'PUT', csrf: true, body: { ...config },
    })
    Object.assign(config, data.config)
    ready.value = data.ready
    ElMessage.success(data.ready ? '已保存，表情包现在可用' : '已保存')
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '保存失败'
  } finally {
    saving.value = false
  }
}

interface SpamConfig {
  enabled: boolean
  words: string
  lexicon_words: number
  lexicon_at: string
  installed: boolean
  /** 词库位置（仓库目录）与展示用路径；不显示文件名。 */
  lexicon_source: string
  lexicon_source_label: string
}

interface SpamTestResult {
  enabled: boolean
  blocked: boolean
  hits: string[]
}

const spam = reactive<SpamConfig>({
  enabled: false, words: '', lexicon_words: 0, lexicon_at: '', installed: false,
  lexicon_source: '', lexicon_source_label: '',
})
const spamError = ref('')
const spamSaving = ref(false)
const lexiconBusy = ref(false)
const testText = ref('')
const testBusy = ref(false)
const testResult = ref<SpamTestResult | null>(null)

const adminReason = (cause: unknown) =>
  cause instanceof Error ? cause.message : '操作失败，请稍后再试'

// 人机验证：只在登录 / 注册 / 找回密码 / 改密 / 通行密钥登录前弹窗，不占表单位置。
interface CaptchaConfig {
  provider: string
  site_key: string
  secret_configured: boolean
  enabled: boolean
}
const captcha = reactive<CaptchaConfig>({
  provider: 'off', site_key: '', secret_configured: false, enabled: false,
})
const captchaSecret = ref('')
const captchaError = ref('')
const captchaSaving = ref(false)

const captchaProviders = [
  { value: 'off', label: '关闭' },
  { value: 'turnstile', label: 'Cloudflare Turnstile' },
  { value: 'geetest', label: '极验 Geetest v4' },
  { value: 'recaptcha', label: 'Google reCAPTCHA' },
  { value: 'hcaptcha', label: 'hCaptcha' },
]

// 极验把 Site Key 叫 captcha_id、Secret 叫 captcha_key，界面上仍用同一组标签。
const siteKeyLabel = computed(() =>
  captcha.provider === 'geetest' ? 'Captcha ID' : 'Site Key')
const secretLabel = computed(() =>
  captcha.provider === 'geetest' ? 'Captcha Key' : 'Secret Key')

async function loadCaptcha() {
  try {
    const data = await request<{ config: CaptchaConfig }>('/api/v1/admin/settings/captcha')
    Object.assign(captcha, data.config)
    captchaSecret.value = ''
    captchaError.value = ''
  } catch (cause) {
    captchaError.value = adminReason(cause)
  }
}

async function saveCaptcha() {
  if (captchaSaving.value) return
  captchaSaving.value = true
  captchaError.value = ''
  try {
    const data = await request<{ config: CaptchaConfig }>('/api/v1/admin/settings/captcha', {
      method: 'PUT', csrf: true,
      body: {
        provider: captcha.provider,
        site_key: captcha.site_key,
        secret_key: captchaSecret.value,
      },
    })
    Object.assign(captcha, data.config)
    captchaSecret.value = ''
    ElMessage.success(captcha.enabled ? '已保存，登录入口已开始验证' : '已保存')
  } catch (cause) {
    captchaError.value = adminReason(cause)
    ElMessage.error(captchaError.value)
  } finally {
    captchaSaving.value = false
  }
}

async function loadSpam() {
  try {
    const data = await request<{ config: SpamConfig }>('/api/v1/admin/settings/spam')
    Object.assign(spam, data.config)
    spamError.value = ''
  } catch (cause) {
    spamError.value = adminReason(cause)
  }
}

async function saveSpam() {
  if (spamSaving.value) return
  spamSaving.value = true
  spamError.value = ''
  try {
    const data = await request<{ config: SpamConfig }>('/api/v1/admin/settings/spam', {
      method: 'PUT', csrf: true, body: { enabled: spam.enabled, words: spam.words },
    })
    Object.assign(spam, data.config)
    ElMessage.success(spam.enabled ? '已保存，过滤已生效' : '已保存')
  } catch (cause) {
    spamError.value = adminReason(cause)
    ElMessage.error(spamError.value)
  } finally {
    spamSaving.value = false
  }
}

// 下载与更新走同一个接口：服务端先比远端 sha，内容一致就返回 changed=false。
async function syncLexicon(mode: 'download' | 'update') {
  if (lexiconBusy.value) return
  lexiconBusy.value = true
  spamError.value = ''
  try {
    const data = await request<{ config: SpamConfig; downloaded: { changed: boolean } }>(
      '/api/v1/admin/settings/spam/lexicon', { method: 'POST', body: {}, csrf: true },
    )
    Object.assign(spam, data.config)
    const changed = !!data.downloaded?.changed
    if (changed) ElMessage.success(mode === 'update' ? '词库已更新' : '词库已下载')
    else ElMessage.success('词库已是最新')
  } catch (cause) {
    spamError.value = adminReason(cause)
    ElMessage.error(spamError.value)
  } finally {
    lexiconBusy.value = false
  }
}

async function runSpamTest() {
  if (testBusy.value || !testText.value.trim()) return
  testBusy.value = true
  spamError.value = ''
  try {
    testResult.value = await request<SpamTestResult>('/api/v1/admin/settings/spam/test', {
      method: 'POST', body: { text: testText.value }, csrf: true,
    })
  } catch (cause) {
    spamError.value = adminReason(cause)
  } finally {
    testBusy.value = false
  }
}

// SMTP 配置（Outbox 邮件发送）：DB 优先、env（YJ_SMTP_*）兜底；保存后 30 秒内生效。
interface SMTPConfig {
  host: string
  port: number
  username: string
  password_set: boolean
  from: string
  source: string
  configured: boolean
}
const smtp = reactive<SMTPConfig>({
  host: '', port: 587, username: '', password_set: false, from: '', source: 'env', configured: false,
})
const smtpPassword = ref('')
const smtpError = ref('')
const smtpSaving = ref(false)

async function loadSMTP() {
  try {
    const data = await request<{ config: SMTPConfig }>('/api/v1/admin/settings/smtp')
    Object.assign(smtp, data.config)
    smtpPassword.value = ''
    smtpError.value = ''
  } catch (cause) {
    smtpError.value = adminReason(cause)
  }
}

async function saveSMTP() {
  if (smtpSaving.value) return
  smtpSaving.value = true
  smtpError.value = ''
  try {
    const data = await request<{ config: SMTPConfig }>('/api/v1/admin/settings/smtp', {
      method: 'PUT', csrf: true,
      body: {
        host: smtp.host, port: smtp.port, username: smtp.username,
        password: smtpPassword.value, from: smtp.from,
      },
    })
    Object.assign(smtp, data.config)
    smtpPassword.value = ''
    ElMessage.success(smtp.configured ? '已保存，出站邮件将按此 SMTP 发送' : '已保存（当前信息不完整，邮件仍无法发送）')
  } catch (cause) {
    smtpError.value = adminReason(cause)
    ElMessage.error(smtpError.value)
  } finally {
    smtpSaving.value = false
  }
}

onMounted(() => { void load(); void loadSpam(); void loadCaptcha(); void loadSMTP() })
</script>

<template>
  <section class="flags">
    <p v-if="error" class="error">{{ error }}</p>

    <div v-loading="loading" class="panel">
      <div class="panel-head">
        <strong>GIF 表情包</strong>
        <span class="state" :class="{ on: ready }">{{ ready ? '已启用' : '未启用' }}</span>
      </div>

      <div class="form">
        <label>图源</label>
        <ElSelect v-model="config.provider" class="full" :disabled="!writable">
          <ElOption value="off" label="关闭" />
          <ElOption value="apihz" label="API 盒子" />
          <ElOption value="klipy" label="KLIPY" />
        </ElSelect>

        <template v-if="config.provider === 'apihz'">
          <label>线路</label>
          <ElSelect v-model="config.apihz_line" class="full" :disabled="!writable">
            <ElOption value="cn" label="普通集群" />
            <ElOption value="vip" label="VIP 集群" />
          </ElSelect>

          <label>开发者 ID</label>
          <ElInput v-model="config.apihz_id" placeholder="例：10000000" autocomplete="off" :disabled="!writable" />

          <label>开发者 KEY</label>
          <ElInput
            v-model="config.apihz_key" type="password" show-password
            placeholder="通讯秘钥" autocomplete="new-password" :disabled="!writable"
          />

          <div class="two">
            <div>
              <label>每次返回</label>
              <ElInput v-model.number="config.apihz_limit" type="number" :min="1" :max="20" :disabled="!writable" />
            </div>
            <div>
              <label>结果缓存天数</label>
              <ElInput v-model.number="config.cache_days" type="number" :min="0" :max="90" :disabled="!writable" />
            </div>
          </div>
        </template>

        <template v-else-if="config.provider === 'klipy'">
          <label>App Key</label>
          <ElInput
            v-model="config.klipy_key" type="password" show-password
            placeholder="App Key" autocomplete="new-password" :disabled="!writable"
          />

          <label>内容分级</label>
          <ElSelect v-model="config.klipy_filter" class="full" :disabled="!writable">
            <ElOption v-for="item in klipyFilters" :key="item.value" :value="item.value" :label="item.label" />
          </ElSelect>

          <div class="two">
            <div>
              <label>国家 / 地区</label>
              <ElInput v-model="config.klipy_locale" placeholder="cn" maxlength="2" :disabled="!writable" />
            </div>
            <div>
              <label>每页条数</label>
              <ElInput v-model.number="config.klipy_limit" type="number" :min="8" :max="50" :disabled="!writable" />
            </div>
          </div>

          <label>浏览器缓存天数</label>
          <ElInput v-model.number="config.klipy_cache_days" type="number" :min="0" :max="90" :disabled="!writable" />
        </template>
      </div>

      <div v-if="writable" class="actions">
        <ElButton type="primary" :loading="saving" @click="save">保存</ElButton>
        <ElButton :disabled="saving" @click="load">重新读取</ElButton>
      </div>
      <p v-else class="hint">当前角色只有查看权限。</p>
    </div>

    <div class="panel">
      <div class="panel-head">
        <strong>垃圾信息控制</strong>
        <span class="state" :class="{ on: spam.enabled }">{{ spam.enabled ? '已启用' : '未启用' }}</span>
      </div>

      <p v-if="spamError" class="error">{{ spamError }}</p>

      <div class="form">
        <div class="switch-row">
          <span>启用过滤</span>
          <ElSwitch v-model="spam.enabled" :disabled="!writable" />
        </div>

        <label>自定义敏感词</label>
        <ElInput
          v-model="spam.words" type="textarea" :rows="5" maxlength="4000"
          placeholder="一行一个" :disabled="!writable"
        />

        <label>词库位置</label>
        <div class="lexicon">
          <a
            v-if="spam.lexicon_source" :href="spam.lexicon_source"
            target="_blank" rel="noopener noreferrer"
          >{{ spam.lexicon_source_label }}</a>
        </div>
        <div class="lexicon-state">
          <span v-if="spam.installed">
            已下载 {{ spam.lexicon_words.toLocaleString() }} 条词
            <template v-if="spam.lexicon_at">
              · {{ new Date(spam.lexicon_at).toLocaleDateString('zh-CN') }}
            </template>
          </span>
          <span v-else>尚未下载</span>
        </div>
        <div class="actions">
          <ElButton
            :loading="lexiconBusy" :disabled="!writable || lexiconBusy"
            @click="syncLexicon('download')"
          >下载词库</ElButton>
          <ElButton
            :disabled="!writable || lexiconBusy"
            @click="syncLexicon('update')"
          >更新</ElButton>
        </div>

        <label>测试</label>
        <ElInput v-model="testText" placeholder="输入一段文字" maxlength="500" />
        <div class="actions">
          <ElButton :loading="testBusy" :disabled="!testText.trim() || testBusy" @click="runSpamTest">
            测试
          </ElButton>
        </div>
        <p v-if="testResult" class="test-result" :class="{ blocked: testResult.blocked }">
          {{ testResult.blocked
            ? `将拒绝提交（命中：${testResult.hits.join('、')}）`
            : (testResult.enabled ? '可以提交' : '过滤未启用，可以提交') }}
        </p>
      </div>

      <div v-if="writable" class="actions">
        <ElButton type="primary" :loading="spamSaving" @click="saveSpam">保存</ElButton>
        <ElButton :disabled="spamSaving" @click="loadSpam">重新读取</ElButton>
      </div>
      <p v-else class="hint">当前角色只有查看权限。</p>
    </div>

    <div class="panel">
      <div class="panel-head">
        <strong>SMTP 邮件发送</strong>
        <span class="state" :class="{ on: smtp.configured }">{{ smtp.configured ? '已配置' : '未配置（当前来源：' + smtp.source + '）' }}</span>
      </div>

      <p v-if="smtpError" class="error">{{ smtpError }}</p>

      <div class="form">
        <div class="two">
          <div>
            <label>SMTP 服务器</label>
            <ElInput v-model="smtp.host" placeholder="如 smtp.example.com" autocomplete="off" :disabled="!writable" />
          </div>
          <div>
            <label>端口</label>
            <ElInput v-model.number="smtp.port" type="number" :min="1" :max="65535" :disabled="!writable" />
          </div>
        </div>

        <label>发件人</label>
        <ElInput v-model="smtp.from" placeholder="如 no-reply@example.com" :disabled="!writable" />

        <label>用户名</label>
        <ElInput v-model="smtp.username" placeholder="留空表示无需认证" autocomplete="off" :disabled="!writable" />

        <label>密码</label>
        <ElInput
          v-model="smtpPassword" type="password" show-password
          :placeholder="smtp.password_set ? '已配置（留空保持不变）' : 'SMTP 认证密码'" autocomplete="new-password" :disabled="!writable"
        />

        <label>说明</label>
        <p class="smtp-hint">
          邮件不落存储：系统通知邮件经此 SMTP 异步发送（Outbox）。此处留空时回落到
          环境变量 YJ_SMTP_HOST / YJ_SMTP_PORT / YJ_SMTP_FROM；保存后约 30 秒内生效，
          已失败的事件可在「Outbox 事件」里重试。
        </p>
      </div>

      <div v-if="writable" class="actions">
        <ElButton type="primary" :loading="smtpSaving" @click="saveSMTP">保存</ElButton>
        <ElButton :disabled="smtpSaving" @click="loadSMTP">重新读取</ElButton>
      </div>
      <p v-else class="hint">当前角色只有查看权限。</p>
    </div>

    <div class="panel">
      <div class="panel-head">
        <strong>人机验证</strong>
        <span class="state" :class="{ on: captcha.enabled }">
          {{ captcha.enabled ? '已启用' : '未启用' }}
        </span>
      </div>

      <p v-if="captchaError" class="error">{{ captchaError }}</p>

      <div class="form">
        <label>服务商</label>
        <ElSelect v-model="captcha.provider" :disabled="!writable" class="full">
          <ElOption
            v-for="item in captchaProviders" :key="item.value"
            :label="item.label" :value="item.value"
          />
        </ElSelect>

        <template v-if="captcha.provider !== 'off'">
          <label>{{ siteKeyLabel }}</label>
          <ElInput
            v-model="captcha.site_key" class="full" :disabled="!writable"
            placeholder="在服务商控制台创建站点后获得"
          />

          <label>{{ secretLabel }}</label>
          <ElInput
            v-model="captchaSecret" class="full" type="password" show-password
            :disabled="!writable"
            :placeholder="captcha.secret_configured ? '已配置，留空表示不修改' : '只保存在服务端'"
          />
        </template>

        <p class="hint">
          登录、注册、找回密码、修改密码与通行密钥登录在点击按钮后弹窗验证，不占用表单位置。
          开了两步验证的账号只在输入动态码那一步验证一次。
        </p>
        <p v-if="captcha.provider !== 'off'" class="hint">
          服务商后台要把本站域名加入允许列表（本地调试要把 localhost 一起加上），否则验证组件会报错。
        </p>
      </div>

      <div v-if="writable" class="actions">
        <ElButton type="primary" :loading="captchaSaving" @click="saveCaptcha">保存</ElButton>
        <ElButton :disabled="captchaSaving" @click="loadCaptcha">重新读取</ElButton>
      </div>
      <p v-else class="hint">当前角色只有查看权限。</p>
    </div>
  </section>
</template>

<style scoped>
.flags { display: grid; gap: 14px; max-width: var(--vp-layout-content-max); }
.state {
  flex: none;
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  font-size: 12px;
  color: #a1a1aa;
}
.state.on { border-color: rgba(255, 46, 126, 0.5); color: #ff2e7e; }
.panel {
  display: grid;
  gap: 16px;
  padding: 16px;
  border-radius: 12px;
  border: 1px solid rgba(255, 255, 255, 0.08);
  background: rgba(255, 255, 255, 0.02);
}
.panel-head { display: flex; align-items: center; gap: 10px; }
.panel-head strong { font-size: 14px; }
.form { display: grid; gap: 8px; max-width: 560px; }
.form label { font-size: 12px; color: #a1a1aa; }
.form .full { width: 100%; }
.hint { margin: 0; font-size: 12px; line-height: 1.7; color: #8b8b93; }
.two { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.two > div { display: grid; gap: 6px; }
.actions { display: flex; gap: 8px; }
.switch-row {
  display: flex; align-items: center; justify-content: space-between;
  max-width: 560px; font-size: 13px; color: #f4f4f5;
}
.lexicon { font-size: 12px; color: #d4d4d8; }
.lexicon a { color: #e4e4e7; text-decoration: underline; text-underline-offset: 2px; }
.lexicon a:hover { opacity: 0.8; }
.lexicon-state { font-size: 12px; color: #8b8b93; }
.test-result { margin: 0; font-size: 12px; color: #4ade80; }
.test-result.blocked { color: #ff6961; }
.error { margin: 0; font-size: 12px; color: #ff6961; }
</style>
