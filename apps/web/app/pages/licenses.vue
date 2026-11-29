<script setup lang="ts">
import { copyText } from '~/utils/clipboard'
import { fontLicenseEntries } from '~/utils/fontLicenses'

const site = useSiteOrigin()
useSeoMeta({
  title: '字体许可 · 夜街',
  description: '夜街使用的 HarmonyOS Sans 与抖音美好体版权、许可协议、官方来源和第三方镜像说明。',
  robots: 'index,follow',
})
useHead({
  link: [{ rel: 'canonical', href: `${site}/licenses` }],
})

const copiedId = ref('')
const copyError = ref('')

async function copyLicense(id: string, text: string) {
  copyError.value = ''
  const copied = await copyText(text)
  if (copied) {
    copiedId.value = id
  } else {
    copyError.value = '复制失败，请手动选择协议文本'
  }
}
</script>

<template>
  <main class="licenses" data-surface="tool">
    <header class="bar">
      <NuxtLink to="/" class="back" aria-label="返回首页">←</NuxtLink>
      <h1>字体许可</h1>
      <span class="bar-mark" aria-hidden="true">LICENSES</span>
    </header>

    <div class="licenses-body">
      <header class="intro">
        <p class="eyebrow">第三方素材</p>
        <h2>字体版权与许可</h2>
        <p>夜街使用以下字体。本页列出版权声明、许可协议、官方来源，以及当前字体文件的分发说明。</p>
      </header>

      <nav class="toc" aria-label="字体许可目录">
        <a v-for="entry in fontLicenseEntries" :key="entry.id" :href="`#${entry.id}`">{{ entry.name }}</a>
      </nav>

      <section
        v-for="entry in fontLicenseEntries"
        :id="entry.id"
        :key="entry.id"
        class="license-card"
        :aria-labelledby="`${entry.id}-title`"
      >
        <div class="card-head">
          <div>
            <p class="usage">{{ entry.usage }}</p>
            <h2 :id="`${entry.id}-title`">{{ entry.name }}</h2>
          </div>
          <span class="license-badge">{{ entry.licenseName }}</span>
        </div>

        <dl class="meta">
          <div>
            <dt>版权声明</dt>
            <dd>{{ entry.copyright }}</dd>
          </div>
          <div>
            <dt>许可摘要</dt>
            <dd>{{ entry.summary }}</dd>
          </div>
        </dl>

        <div class="sources" aria-label="官方来源与许可原文">
          <a :href="entry.officialSource" target="_blank" rel="noopener noreferrer">
            官方来源<span aria-hidden="true">↗</span>
          </a>
          <a :href="entry.licenseSource" target="_blank" rel="noopener noreferrer">
            许可原文<span aria-hidden="true">↗</span>
          </a>
        </div>

        <aside class="mirror-note" aria-label="第三方镜像说明">
          <strong>第三方镜像说明</strong>
          <p>{{ entry.mirrorNote }}</p>
        </aside>

        <details class="license-details">
          <summary>查看协议全文</summary>
          <div class="license-toolbar">
            <button type="button" @click="copyLicense(entry.id, entry.licenseText)">
              {{ copiedId === entry.id ? '已复制' : '复制协议' }}
            </button>
            <span v-if="copyError" class="copy-error" role="alert">{{ copyError }}</span>
          </div>
          <pre tabindex="0" :aria-label="`${entry.name} 许可协议全文`">{{ entry.licenseText }}</pre>
        </details>
      </section>

      <section class="notice" aria-labelledby="mirror-title">
        <h2 id="mirror-title">关于第三方镜像</h2>
        <p>字体文件当前由 cdn.xrbk.cn 分发。镜像仅作为分发渠道，不代表官方授权来源；若镜像不可用，页面会回退到系统字体。</p>
      </section>
    </div>
  </main>
</template>

<style scoped>
.licenses {
  min-height: 100dvh;
  background: var(--vp-tool-bg);
  color: var(--vp-tool-text);
  font-family: var(--vp-font-sans);
}

.bar {
  display: flex;
  align-items: center;
  gap: 14px;
  min-height: 64px;
  padding: 14px 24px;
  border-bottom: 1px solid var(--vp-tool-border);
  background: var(--vp-tool-surface);
}

.bar h1 {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
}

.back {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  margin: -10px 0 -10px -10px;
  border-radius: 10px;
  color: var(--vp-tool-text);
  font-size: 22px;
  text-decoration: none;
}

.back:hover {
  background: var(--vp-tool-hover);
}

.bar-mark {
  margin-left: auto;
  color: var(--vp-tool-text-2);
  font-size: 10px;
  font-weight: 700;
  letter-spacing: .18em;
}

.licenses-body {
  width: min(920px, calc(100% - 40px));
  margin: 0 auto;
  padding: 42px 0 72px;
}

.intro {
  max-width: 680px;
}

.eyebrow {
  margin: 0 0 8px;
  color: var(--vp-tool-accent-ink);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: .12em;
}

.intro h2 {
  margin: 0;
  font-size: clamp(24px, 4vw, 34px);
  line-height: 1.25;
}

.intro > p:last-child {
  margin: 14px 0 0;
  color: var(--vp-tool-text-2);
  font-size: 14px;
  line-height: 1.8;
}

.toc {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin: 26px 0 30px;
}

.toc a {
  padding: 9px 13px;
  border: 1px solid var(--vp-tool-border-strong);
  border-radius: 999px;
  color: var(--vp-tool-text);
  font-size: 12px;
  text-decoration: none;
}

.toc a:hover {
  background: var(--vp-tool-hover);
}

.license-card {
  margin-top: 22px;
  padding: 26px;
  scroll-margin-top: 24px;
  border: 1px solid var(--vp-tool-border);
  border-radius: 16px;
  background: var(--vp-tool-surface);
}

.card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 18px;
}

.usage {
  margin: 0 0 6px;
  color: var(--vp-tool-text-2);
  font-size: 12px;
}

.card-head h2 {
  margin: 0;
  font-size: 21px;
  line-height: 1.35;
}

.license-badge {
  flex: none;
  max-width: 46%;
  padding: 7px 10px;
  border-radius: 999px;
  background: var(--vp-tool-accent-soft);
  color: var(--vp-tool-accent-ink);
  font-size: 11px;
  font-weight: 700;
  line-height: 1.45;
  text-align: right;
}

.meta {
  display: grid;
  gap: 16px;
  margin: 24px 0 0;
}

.meta div {
  display: grid;
  grid-template-columns: 88px minmax(0, 1fr);
  gap: 16px;
}

.meta dt {
  color: var(--vp-tool-text-2);
  font-size: 12px;
  font-weight: 700;
}

.meta dd {
  margin: 0;
  font-size: 13px;
  line-height: 1.8;
  overflow-wrap: anywhere;
}

.sources {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 22px;
}

.sources a {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 44px;
  padding: 8px 13px;
  border: 1px solid var(--vp-tool-border-strong);
  border-radius: 10px;
  color: var(--vp-tool-text);
  font-size: 12px;
  text-decoration: none;
}

.sources a:hover {
  background: var(--vp-tool-hover);
}

.sources a span {
  color: var(--vp-tool-text-2);
}

.mirror-note {
  margin-top: 22px;
  padding: 15px 16px;
  border: 1px solid var(--vp-tool-border);
  border-radius: 12px;
  background: var(--vp-tool-surface-2);
}

.mirror-note strong {
  font-size: 12px;
}

.mirror-note p {
  margin: 7px 0 0;
  color: var(--vp-tool-text-2);
  font-size: 12px;
  line-height: 1.8;
}

.license-details {
  margin-top: 22px;
  border-top: 1px solid var(--vp-tool-divider);
}

.license-details summary {
  padding: 18px 0 4px;
  cursor: pointer;
  font-size: 13px;
  font-weight: 700;
}

.license-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 14px 0 10px;
}

.license-toolbar button {
  min-height: 44px;
  padding: 8px 14px;
  border: 1px solid var(--vp-tool-border-strong);
  border-radius: 10px;
  background: transparent;
  color: var(--vp-tool-text);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}

.license-toolbar button:hover {
  background: var(--vp-tool-hover);
}

.copy-error {
  color: var(--vp-tool-danger-ink);
  font-size: 12px;
}

.license-details pre {
  max-height: 460px;
  margin: 0;
  padding: 18px;
  overflow: auto;
  border: 1px solid var(--vp-tool-border);
  border-radius: 12px;
  background: var(--vp-tool-input);
  color: var(--vp-tool-text);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  line-height: 1.75;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.notice {
  margin-top: 30px;
  padding: 22px 24px;
  border-left: 3px solid var(--vp-tool-accent);
  border-radius: 0 12px 12px 0;
  background: var(--vp-tool-surface-2);
}

.notice h2 {
  margin: 0;
  font-size: 15px;
}

.notice p {
  margin: 9px 0 0;
  color: var(--vp-tool-text-2);
  font-size: 13px;
  line-height: 1.8;
}

@media (max-width: 640px) {
  .bar {
    padding: 12px 16px;
  }

  .licenses-body {
    width: min(100% - 28px, 920px);
    padding-top: 28px;
  }

  .license-card {
    padding: 20px 16px;
    border-radius: 14px;
  }

  .card-head {
    display: grid;
    gap: 12px;
  }

  .license-badge {
    max-width: none;
    justify-self: start;
    text-align: left;
  }

  .meta div {
    grid-template-columns: 1fr;
    gap: 5px;
  }

  .license-details pre {
    padding: 14px;
    font-size: 11px;
  }
}
</style>
