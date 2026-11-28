<script setup lang="ts">
// 表情面板：一个表情页（平铺列表，无分类）+ 可选的 GIF 页。
// emojiOnly 给弹幕这类纯文本输入用：隐藏底部切换、不加载 GIF，只留表情。
// 表情就是普通字符，由操作系统自带的表情字体出图（Windows / macOS / Android 各自风格），
// 面板里用统一的字号保证栅格整齐，不再加载任何图片资源。
const props = withDefaults(defineProps<{ emojiOnly?: boolean }>(), { emojiOnly: false })
const emit = defineEmits<{ pick: [value: string]; 'pick-gif': [url: string] }>()

// emoji：表情栅格；gif：搜索框 + 结果栅格（见 GifPanel）。
const mode = ref<'emoji' | 'gif'>('emoji')
</script>

<template>
  <div class="emoji-panel" role="dialog" :aria-label="mode === 'gif' ? '选择 GIF' : '选择表情'">
    <div v-if="mode === 'emoji'" class="emoji-grid">
      <button
        v-for="item in emojiList" :key="item"
        type="button" class="emoji-cell" :aria-label="`插入表情 ${item}`"
        :title="item" @click="emit('pick', item)"
      >
        <span class="glyph" aria-hidden="true">{{ item }}</span>
      </button>
    </div>
    <!-- GIF 页：搜索 + 结果，点选后交给父组件待发送。 -->
    <GifPanel v-else-if="!props.emojiOnly" class="emoji-gif" @pick="emit('pick-gif', $event)" />

    <!-- 底部类型选择器：表情 / GIF 两个页签，选中态用品牌强调色。
         emojiOnly（弹幕等纯文本输入）不渲染这一条，也就完全看不到 GIF 入口。 -->
    <div v-if="!props.emojiOnly" class="emoji-foot">
      <button
        type="button" class="kind" :class="{ on: mode === 'emoji' }"
        :aria-pressed="mode === 'emoji'" aria-label="表情" title="表情"
        @click="mode = 'emoji'"
      >
        <ImIcon name="face" :size="26" />
      </button>
      <button
        type="button" class="kind gif" :class="{ on: mode === 'gif' }"
        :aria-pressed="mode === 'gif'" aria-label="GIF" title="GIF"
        @click="mode = 'gif'"
      >
        <!-- GIF 徽标是 36 格、evenodd 填充的复合字形，和 ImIcon 的 24 格单路径线性体系不同源，
             所以直接内联；fill 用 currentColor 跟随按钮色（原稿是 #2F3035/.7，深色主题下不可见）。
             32px：外环半径 11/36 → 视觉圆环 19.6px，与 26px 圆脸图标的 19.5px 一致（要一样大）。 -->
        <svg width="32" height="32" viewBox="0 0 36 36" fill="none" aria-hidden="true" focusable="false">
          <path
            fill-rule="evenodd" clip-rule="evenodd"
            d="M27.167 18a9.167 9.167 0 1 1-18.334 0 9.167 9.167 0 0 1 18.334 0zM29 18c0 6.075-4.925 11-11 11S7 24.075 7 18 11.925 7 18 7s11 4.925 11 11zm-12.083 2.996a4.977 4.977 0 0 1-1.325.513c-.46.105-.93.158-1.409.158-.51 0-.979-.086-1.408-.257-.43-.17-.801-.414-1.114-.729a3.46 3.46 0 0 1-.737-1.163A4.256 4.256 0 0 1 10.667 18c0-.559.086-1.064.257-1.518.178-.453.424-.838.737-1.153a3.163 3.163 0 0 1 1.114-.74c.43-.17.899-.256 1.408-.256.522 0 1 .07 1.436.207a2.73 2.73 0 0 1 1.16.69l-1.012 1.183a2.02 2.02 0 0 0-.663-.493c-.246-.111-.552-.167-.92-.167-.308 0-.587.056-.838.167-.246.112-.458.27-.636.473a2.092 2.092 0 0 0-.414.71 2.817 2.817 0 0 0-.138.897c0 .328.046.63.138.907.098.27.236.506.414.71.178.197.39.351.635.463.252.111.531.167.838.167.313 0 .583-.036.81-.108.227-.079.409-.158.543-.237V18.77h-1.169v-1.42h2.55v3.647zm1.246-6.485h1.436v6.978h-1.436v-6.978zm7.17 0h-4.372v6.978h1.436v-2.72h2.715v-1.42h-2.715V15.93h2.936v-1.42z"
            fill="currentColor"
          />
        </svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.emoji-panel {
  position: absolute;
  right: 0;
  bottom: calc(100% + 8px);
  z-index: var(--vp-im-z-controls);
  /* 纵向两段：表情栅格 / 底部页签。用 flex 而不是 grid，
     是因为 GIF 页要把栅格换成搜索框，grid 的行模板会留下一条空轨。 */
  display: flex;
  flex-direction: column;
  width: min(340px, calc(100vw - 40px));
  max-height: 300px;
  border-radius: 14px;
  border: 1px solid var(--vp-im-glass-border);
  background: rgba(18, 18, 32, 0.96);
  box-shadow: 0 18px 40px rgba(0, 0, 0, 0.45);
  overflow: hidden;
}
.emoji-grid {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(8, 1fr);
  gap: 2px;
  padding: 8px;
  /* 网格轨在 flex/grid 里默认不能小于内容，加 min-height:0 才能被 footer 挤压后滚动。 */
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.emoji-cell {
  display: grid;
  place-items: center;
  width: 100%;
  aspect-ratio: 1;
  padding: 0;
  border: 0;
  border-radius: 8px;
  background: transparent;
  cursor: pointer;
}
.emoji-cell:hover { background: rgba(255, 255, 255, 0.1); }
/* 系统字体出图：只统一字号与行高，具体字形由操作系统决定。
   line-height:1 让彩色表情不外扩，栅格才不会被撑高。 */
.emoji-cell .glyph {
  font-size: 22px;
  line-height: 1;
  display: block;
}

/* 底部类型选择器：左边「表情」是当前页（品牌色），右边「GIF」是搜索图源。 */
.emoji-foot {
  flex: none;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 7px 12px 9px;
  border-top: 1px solid var(--vp-im-glass-border);
}
.kind {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: none;
  color: var(--vp-im-text-secondary);
  cursor: pointer;
}
.kind.on {
  color: var(--vp-im-accent);
  cursor: default;
}
/* GIF 徽标自己画了圆环和字母，只给个默认的次级文字色；选中态由 .kind.on 接管。
   svg 用 32px：外圈环半径 11/36，渲染后圆环直径约 19.6px，与左边 26px 圆脸图标的 19.5px 等大。 */
/* GIF 页撑满中间那块，滚动交给它内部的列表。 */
.emoji-gif {
  flex: 1;
  min-height: 0;
}

/* 窄屏：不再是一张挂在表情按钮左边的 340px 卡片（会向左溢出屏幕、右侧留一大块空），
   而是横向铺满整屏、像键盘一样贴着两条边。
   锚点由 CommentSheet 的 `.composer .pickers { position: static }` 切到 .composer 上。 */
@media (max-width: 560px) {
  .emoji-panel {
    left: 0;
    right: 0;
    width: auto;
  }
  .emoji-cell .glyph { font-size: 24px; }
}
</style>
