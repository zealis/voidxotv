<script setup lang="ts">
import { ApiError, errorMessage } from '~/composables/useApi'
import type { FeedItem } from '~/composables/useFeed'
import { formatPrice } from '~/utils/pricing'

const props = defineProps<{ item: FeedItem }>()
const emit = defineEmits<{ unlocked: [FeedItem] }>()

interface Wallet {
  cash_balance: number
  coin_balance: number
}

const { api } = useApi()
const { detail } = useFeed()
const { open: openAuthDialog } = useAuthDialog()
const wallet = ref<Wallet | null>(null)
const busy = ref(false)
const errorText = ref('')
const insufficient = ref(false)
let idempotencyKey = ''

function newIdempotencyKey(): string {
  return typeof crypto !== 'undefined' && 'randomUUID' in crypto
    ? crypto.randomUUID()
    : `unlock-${Date.now()}-${Math.random().toString(36).slice(2)}`
}

async function loadWallet(): Promise<Wallet | null> {
  try {
    const data = await api<{ wallet: Wallet }>('/api/v1/wallet')
    wallet.value = data.wallet
    return data.wallet
  } catch {
    return null
  }
}

function balanceText(value: Wallet): string {
  return props.item.currency === 'cash'
    ? `现金币 ¥${(value.cash_balance / 100).toFixed(2)}`
    : `站内币 ${value.coin_balance}`
}

async function unlock() {
  if (busy.value) return
  errorText.value = ''
  insufficient.value = false
  const current = await loadWallet()
  if (!current) {
    openAuthDialog('login', { reason: '登录后即可购买并解锁作品' })
    return
  }
  const price = props.item.price_amount || 0
  if (props.item.currency === 'cash' && current.cash_balance < price) insufficient.value = true
  if (props.item.currency === 'coins' && current.coin_balance < price) insufficient.value = true
  if (insufficient.value) return
  busy.value = true
  if (!idempotencyKey) idempotencyKey = newIdempotencyKey()
  try {
    await api(`/api/v1/contents/${props.item.id}/unlock`, {
      method: 'POST', headers: { 'Idempotency-Key': idempotencyKey },
    })
    const fresh = await detail(props.item.slug)
    emit('unlocked', fresh)
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      openAuthDialog('login', { reason: '登录后即可购买并解锁作品' })
    } else if (error instanceof ApiError && error.code === 'insufficient_funds') {
      insufficient.value = true
      await loadWallet()
    } else {
      errorText.value = errorMessage(error)
    }
  } finally {
    busy.value = false
  }
}

onMounted(() => { void loadWallet() })
</script>

<template>
  <section class="paywall" aria-label="付费解锁" @click.stop>
    <div class="paywall-card">
      <span class="paywall-kicker">付费作品</span>
      <h2>{{ formatPrice(item.currency || 'free', item.price_amount || 0) }}</h2>
      <p>解锁后可观看完整内容，购买记录会保存在钱包中。</p>
      <p v-if="wallet" class="balance">当前余额：{{ balanceText(wallet) }}</p>
      <p v-if="insufficient" class="paywall-error" role="alert">余额不足，请先前往钱包充值。</p>
      <p v-else-if="errorText" class="paywall-error" role="alert">{{ errorText }}</p>
      <button type="button" class="unlock" :disabled="busy" @click="unlock">
        {{ busy ? '正在解锁…' : (wallet ? '确认解锁' : '登录后解锁') }}
      </button>
      <NuxtLink v-if="insufficient" to="/wallet" class="wallet-link">前往钱包</NuxtLink>
    </div>
  </section>
</template>

<style scoped>
.paywall { position: absolute; inset: 0; z-index: 8; display: grid; place-items: center; padding: 24px; background: rgba(8, 9, 18, .58); backdrop-filter: blur(3px); }
.paywall-card { width: min(360px, 100%); display: grid; justify-items: center; gap: 10px; padding: 26px 24px; border: 1px solid rgba(255, 255, 255, .16); border-radius: 18px; background: rgba(18, 20, 45, .94); color: #fff; text-align: center; box-shadow: 0 20px 60px rgba(0, 0, 0, .35); }
.paywall-kicker { color: rgba(255, 255, 255, .62); font-size: 11px; letter-spacing: .12em; }
.paywall-card h2 { margin: 0; font-size: 28px; line-height: 1.2; }
.paywall-card p { margin: 0; color: rgba(255, 255, 255, .72); font-size: 12px; line-height: 1.7; }
.paywall-card .balance { color: rgba(255, 255, 255, .9); }
.paywall-card .paywall-error { color: #ffb4b4; }
.unlock { min-width: 180px; min-height: 44px; margin-top: 6px; padding: 10px 22px; border: 0; border-radius: 999px; background: var(--vp-im-accent); color: var(--vp-im-on-accent); font: inherit; font-size: 13px; font-weight: 600; cursor: pointer; }
.unlock:disabled { opacity: .6; cursor: wait; }
.unlock:focus-visible, .wallet-link:focus-visible { outline: 2px solid #fff; outline-offset: 3px; }
.wallet-link { color: #fff; font-size: 12px; text-underline-offset: 3px; }
</style>
