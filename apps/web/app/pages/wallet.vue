<script setup lang="ts">
import { ApiError, errorMessage } from '~/composables/useApi'
import { normalizePricing, priceInput, type AccessMode } from '~/utils/pricing'

useSeoMeta({ title: '钱包 · 夜街', robots: 'noindex,nofollow' })

interface Wallet {
  cash_balance: number
  coin_balance: number
}

interface WalletTransaction {
  id: number
  currency: 'cash' | 'coins'
  amount: number
  balance_after: number
  kind: string
  reference_type: string
  created_at: string
}

interface WalletPayload {
  wallet: Wallet
  transactions: WalletTransaction[]
  mock_topup_enabled: boolean
}

const { api, getMe } = useApi()
const { open: openAuthDialog } = useAuthDialog()
const payload = ref<WalletPayload | null>(null)
const loading = ref(true)
const needLogin = ref(false)
const message = ref('')
const topupCurrency = ref<'cash' | 'coins'>('cash')
const topupAmount = ref('10.00')
const toppingUp = ref(false)
const topupError = ref('')

const kindLabels: Record<string, string> = {
  signup_grant: '注册奖励',
  publish_reward: '发布奖励',
  purchase: '购买解锁',
  creator_income: '作品收益',
  mock_topup: '开发充值',
  admin_adjust: '管理员调整',
}

async function load() {
  loading.value = true
  needLogin.value = false
  message.value = ''
  try {
    const me = await getMe()
    if (!me) {
      needLogin.value = true
      return
    }
    payload.value = await api<WalletPayload>('/api/v1/wallet')
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) needLogin.value = true
    else message.value = errorMessage(error)
  } finally {
    loading.value = false
  }
}

function switchTopupCurrency(currency: 'cash' | 'coins') {
  topupCurrency.value = currency
  topupAmount.value = priceInput(currency, currency === 'cash' ? 1000 : 100)
  topupError.value = ''
}

function newIdempotencyKey(): string {
  return typeof crypto !== 'undefined' && 'randomUUID' in crypto
    ? crypto.randomUUID()
    : `topup-${Date.now()}-${Math.random().toString(36).slice(2)}`
}

async function topup() {
  if (toppingUp.value) return
  topupError.value = ''
  let pricing: { access_mode: AccessMode; amount: number }
  try {
    pricing = normalizePricing(topupCurrency.value, topupAmount.value)
  } catch (error) {
    topupError.value = error instanceof Error ? error.message : '充值金额格式不正确'
    return
  }
  toppingUp.value = true
  try {
    await api('/api/v1/wallet/mock-topup', {
      method: 'POST',
      body: { currency: topupCurrency.value, amount: pricing.amount },
      headers: { 'Idempotency-Key': newIdempotencyKey() },
    })
    await load()
  } catch (error) {
    topupError.value = errorMessage(error)
  } finally {
    toppingUp.value = false
  }
}

function formatMoney(currency: string, amount: number): string {
  return currency === 'cash' ? `¥${(amount / 100).toFixed(2)}` : `${amount} 站内币`
}

function formatTime(value: string): string {
  return new Date(value).toLocaleString('zh-CN', { hour12: false })
}

onMounted(load)
</script>

<template>
  <main class="wallet-page" data-surface="tool">
    <header class="wallet-bar">
      <NuxtLink to="/me" class="back" aria-label="返回我的页面">←</NuxtLink>
      <h1>钱包</h1>
      <span />
    </header>

    <section v-if="loading" class="wallet-state" role="status">正在读取钱包…</section>
    <section v-else-if="needLogin" class="wallet-state">
      <p>登录后查看余额与交易流水。</p>
      <button type="button" class="primary" @click="openAuthDialog('login')">登录</button>
    </section>
    <template v-else-if="payload">
      <section class="balances" aria-label="钱包余额">
        <article class="balance-card cash">
          <span>现金币</span>
          <strong>¥{{ (payload.wallet.cash_balance / 100).toFixed(2) }}</strong>
          <small>用于付费作品解锁，不可提现</small>
        </article>
        <article class="balance-card coins">
          <span>站内币</span>
          <strong>{{ payload.wallet.coin_balance }}</strong>
          <small>注册、审核与创作收益获得，不可提现</small>
        </article>
      </section>

      <section v-if="payload.mock_topup_enabled" class="panel" aria-labelledby="mock-title">
        <div class="panel-heading">
          <div><h2 id="mock-title">开发充值</h2><p>仅开发/测试环境可用，生产环境始终关闭。</p></div>
        </div>
        <div class="topup-row">
          <label>
            <span>币种</span>
            <select v-model="topupCurrency" :disabled="toppingUp" @change="switchTopupCurrency(topupCurrency)">
              <option value="cash">现金币</option>
              <option value="coins">站内币</option>
            </select>
          </label>
          <label>
            <span>{{ topupCurrency === 'cash' ? '金额（元）' : '数量' }}</span>
            <input v-model="topupAmount" :inputmode="topupCurrency === 'cash' ? 'decimal' : 'numeric'" :disabled="toppingUp" />
          </label>
          <button type="button" class="primary" :disabled="toppingUp" @click="topup">{{ toppingUp ? '充值中…' : 'Mock 充值' }}</button>
        </div>
        <p v-if="topupError" class="error" role="alert">{{ topupError }}</p>
      </section>

      <section class="panel" aria-labelledby="transactions-title">
        <div class="panel-heading"><div><h2 id="transactions-title">最近流水</h2><p>只展示最近 20 条账本记录。</p></div></div>
        <p v-if="message" class="error" role="alert">{{ message }}</p>
        <div v-if="payload.transactions.length" class="transactions">
          <article v-for="entry in payload.transactions" :key="entry.id" class="transaction">
            <div class="transaction-main">
              <strong>{{ kindLabels[entry.kind] || entry.kind }}</strong>
              <small>{{ formatTime(entry.created_at) }}</small>
            </div>
            <div class="transaction-amount" :class="entry.amount > 0 ? 'income' : 'expense'">
              <strong>{{ entry.amount > 0 ? '+' : '' }}{{ formatMoney(entry.currency, entry.amount) }}</strong>
              <small>余额 {{ formatMoney(entry.currency, entry.balance_after) }}</small>
            </div>
          </article>
        </div>
        <p v-else class="empty">还没有流水。</p>
      </section>
    </template>
    <section v-else class="wallet-state"><p>{{ message || '钱包暂时不可用。' }}</p><button type="button" @click="load">重新加载</button></section>
  </main>
</template>

<style scoped>
.wallet-page { min-height: 100dvh; background: var(--vp-tool-bg); color: var(--vp-tool-text); }
.wallet-bar { position: sticky; top: 0; z-index: 2; display: grid; grid-template-columns: 40px 1fr 40px; align-items: center; min-height: 56px; padding: 0 16px; border-bottom: 1px solid var(--vp-tool-border); background: var(--vp-tool-bg); }
.wallet-bar h1 { margin: 0; font-size: 16px; text-align: center; }
.back { color: var(--vp-tool-text); font-size: 22px; text-decoration: none; }
.balances, .panel, .wallet-state { width: min(880px, calc(100% - 32px)); margin: 20px auto; }
.balances { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
.balance-card { display: grid; gap: 8px; padding: 22px; border: 1px solid var(--vp-tool-border); border-radius: 16px; background: var(--vp-tool-surface); }
.balance-card.cash { background: var(--vp-tool-accent); color: var(--vp-tool-on-accent); }
.balance-card span { font-size: 13px; }
.balance-card strong { font-size: 30px; line-height: 1.2; }
.balance-card small { font-size: 11px; opacity: .78; }
.panel { padding: 20px; border: 1px solid var(--vp-tool-border); border-radius: 16px; background: var(--vp-tool-surface); }
.panel-heading { margin-bottom: 16px; }
.panel-heading h2 { margin: 0 0 4px; font-size: 15px; }
.panel-heading p { margin: 0; color: var(--vp-tool-text-2); font-size: 12px; }
.topup-row { display: flex; align-items: flex-end; gap: 12px; flex-wrap: wrap; }
.topup-row label { display: grid; gap: 6px; flex: 1; min-width: 140px; font-size: 12px; }
.topup-row input, .topup-row select { box-sizing: border-box; width: 100%; min-height: 40px; padding: 8px 10px; border: 1px solid var(--vp-tool-input-border); border-radius: 9px; background: var(--vp-tool-input); color: var(--vp-tool-text); font: inherit; }
.primary { min-height: 40px; padding: 8px 18px; border: 0; border-radius: 9px; background: var(--vp-tool-accent); color: var(--vp-tool-on-accent); font: inherit; cursor: pointer; }
.primary:disabled { opacity: .6; cursor: wait; }
.error { color: var(--vp-tool-danger-ink); font-size: 12px; }
.transactions { display: grid; }
.transaction { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 13px 0; border-top: 1px solid var(--vp-tool-divider); }
.transaction:first-child { border-top: 0; }
.transaction-main, .transaction-amount { display: grid; gap: 4px; }
.transaction-amount { text-align: right; }
.transaction strong { font-size: 13px; }
.transaction small { color: var(--vp-tool-text-2); font-size: 11px; }
.transaction-amount .income { color: var(--vp-tool-positive); }
.transaction-amount .expense { color: var(--vp-tool-text); }
.empty, .wallet-state { color: var(--vp-tool-text-2); font-size: 13px; text-align: center; }
.wallet-state { display: grid; justify-items: center; gap: 12px; padding: 48px 0; }
@media (max-width: 600px) { .balances { grid-template-columns: 1fr; } .panel { padding: 16px; } .topup-row { align-items: stretch; } .topup-row .primary { width: 100%; } }
</style>
