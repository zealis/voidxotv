<script setup lang="ts">
import type { AccessMode } from '~/utils/pricing'

const props = defineProps<{
  accessMode: AccessMode
  priceText: string
  allowPaid?: boolean
  disabled?: boolean
}>()
const emit = defineEmits<{
  'update:accessMode': [AccessMode]
  'update:priceText': [string]
}>()

const options: { value: AccessMode; label: string; hint: string }[] = [
  { value: 'free', label: '免费', hint: '所有人可直接观看' },
  { value: 'cash', label: '现金币', hint: '按人民币价格解锁' },
  { value: 'coins', label: '站内币', hint: '用免费获得的站内币解锁' },
]
const paid = computed(() => props.accessMode !== 'free')
const inputMode = computed(() => props.accessMode === 'cash' ? 'decimal' : 'numeric')
const prefix = computed(() => props.accessMode === 'cash' ? '¥' : '')
const suffix = computed(() => props.accessMode === 'coins' ? '站内币' : '')
</script>

<template>
  <section class="pricing-fields" aria-labelledby="pricing-title">
    <div class="pricing-heading">
      <strong id="pricing-title">访问方式</strong>
      <small>付费作品公开展示封面与价格，解锁后才能观看正片</small>
    </div>
    <div class="pricing-options" role="radiogroup" aria-label="作品访问方式">
      <label
        v-for="option in options" :key="option.value"
        class="pricing-option" :class="{ selected: accessMode === option.value }"
        :aria-disabled="(!allowPaid && option.value !== 'free') || disabled"
      >
        <input
          type="radio" name="pricing-mode" :value="option.value" :checked="accessMode === option.value"
          :disabled="disabled || (!allowPaid && option.value !== 'free')"
          @change="emit('update:accessMode', option.value)"
        />
        <span><b>{{ option.label }}</b><small>{{ option.hint }}</small></span>
      </label>
    </div>
    <label v-if="paid" class="price-field">
      <span>价格</span>
      <span class="price-input">
        <i v-if="prefix" aria-hidden="true">{{ prefix }}</i>
        <input
          :value="priceText" :inputmode="inputMode" type="text" autocomplete="off"
          :placeholder="accessMode === 'cash' ? '0.00' : '0'" :disabled="disabled"
          :aria-label="accessMode === 'cash' ? '现金币价格（元）' : '站内币价格'"
          @input="emit('update:priceText', ($event.target as HTMLInputElement).value)"
        />
        <em v-if="suffix">{{ suffix }}</em>
      </span>
    </label>
    <p v-if="!allowPaid" class="pricing-note">在线地址作品不落平台存储，暂不支持付费解锁。</p>
    <p v-else-if="paid" class="pricing-note">
      {{ accessMode === 'cash' ? '现金币以元为单位，最多两位小数。' : '站内币为整数，发布审核通过也会获得站内币。' }}
    </p>
  </section>
</template>

<style scoped>
.pricing-fields { display: grid; gap: 10px; padding: 12px; border: 1px solid var(--vp-tool-border); border-radius: 10px; background: var(--vp-tool-surface); }
.pricing-heading { display: grid; gap: 3px; }
.pricing-heading strong { color: var(--vp-tool-text); font-size: 13px; font-weight: 500; }
.pricing-heading small, .pricing-note { margin: 0; color: var(--vp-tool-text-2); font-size: 11px; line-height: 1.6; }
.pricing-options { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
.pricing-option { display: flex; align-items: flex-start; gap: 8px; min-width: 0; padding: 10px; border: 1px solid var(--vp-tool-border); border-radius: 9px; cursor: pointer; }
.pricing-option.selected { border-color: var(--vp-tool-accent-ink); background: var(--vp-tool-accent-soft); }
.pricing-option:has(input:focus-visible) { outline: 2px solid var(--vp-tool-accent-ink); outline-offset: 2px; }
.pricing-option:has(input:disabled) { opacity: .55; cursor: not-allowed; }
.pricing-option input { width: 15px; height: 15px; flex: none; margin: 1px 0 0; accent-color: var(--vp-tool-accent-ink); }
.pricing-option span { display: grid; gap: 3px; min-width: 0; }
.pricing-option b { color: var(--vp-tool-text); font-size: 12px; font-weight: 600; }
.pricing-option small { color: var(--vp-tool-text-2); font-size: 10px; line-height: 1.5; }
.price-field { display: flex; align-items: center; justify-content: space-between; gap: 12px; color: var(--vp-tool-text); font-size: 12px; }
.price-input { display: flex; align-items: center; gap: 6px; width: min(220px, 60%); padding: 7px 10px; border: 1px solid var(--vp-tool-input-border); border-radius: 8px; background: var(--vp-tool-input); }
.price-input:focus-within { outline: 2px solid var(--vp-tool-accent-ink); outline-offset: 1px; }
.price-input input { width: 100%; min-width: 0; border: 0; outline: 0; background: transparent; color: var(--vp-tool-text); font: inherit; }
.price-input i, .price-input em { color: var(--vp-tool-text-2); font-size: 11px; font-style: normal; white-space: nowrap; }
@media (max-width: 560px) { .pricing-options { grid-template-columns: 1fr; } .price-field { align-items: flex-start; flex-direction: column; } .price-input { width: 100%; } }
</style>
