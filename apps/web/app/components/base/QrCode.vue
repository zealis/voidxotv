<script setup lang="ts">
// 两步验证的 otpauth 二维码：本地生成 SVG/PNG data URL，
// 不把密钥发给任何第三方二维码服务。只在客户端渲染，SSR 时留占位。
import QRCode from 'qrcode'

const props = withDefaults(defineProps<{ value: string; size?: number }>(), { size: 168 })
const src = ref('')

async function render() {
  if (!import.meta.client || !props.value) return
  try {
    src.value = await QRCode.toDataURL(props.value, {
      width: props.size,
      margin: 1,
      errorCorrectionLevel: 'M',
      color: { dark: '#14141c', light: '#ffffff' },
    })
  } catch {
    src.value = ''
  }
}

onMounted(render)
watch(() => [props.value, props.size], render)
</script>

<template>
  <!-- 容器 = 图片 + 两侧 padding：border-box 下写死 size 会让 168px 的图溢出白底，
       压住下面的说明文字。 -->
  <div
    class="qr-wrap"
    :style="{ width: `${props.size + 16}px`, height: `${props.size + 16}px` }"
  >
    <img v-if="src" class="qr" :src="src" :width="props.size" :height="props.size" alt="验证器二维码" />
    <span v-else class="qr-loading">二维码生成中…</span>
  </div>
</template>

<style scoped>
.qr-wrap {
  display: grid;
  place-items: center;
  padding: 8px;
  box-sizing: border-box;
  border-radius: 12px;
  background: #fff;
}
.qr { display: block; image-rendering: pixelated; }
.qr-loading { font-size: 11px; color: #8b8b93; }
</style>
