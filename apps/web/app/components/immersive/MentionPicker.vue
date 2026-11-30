<script setup lang="ts">
import type { MentionUser } from '~/utils/mentionSearch'

defineProps<{
  items: MentionUser[]
  loading: boolean
  activeIndex: number
  query: string
  error?: string
}>()

const emit = defineEmits<{
  pick: [user: MentionUser]
  close: []
}>()
</script>

<template>
  <div id="mention-listbox" class="mention-picker" role="listbox" aria-label="提及用户候选">
    <p v-if="loading" class="mention-state">正在搜索用户…</p>
    <p v-else-if="error" class="mention-state error">{{ error }}</p>
    <p v-else-if="!items.length" class="mention-state">没有找到相关用户</p>
    <template v-else>
      <p class="mention-hint">{{ query ? '选择要提及的用户' : '最近提及与关注' }}</p>
      <button
        v-for="(user, index) in items"
        :id="`mention-option-${user.id}`"
        :key="user.id"
        type="button"
        class="mention-option"
        :class="{ active: index === activeIndex }"
        role="option"
        :aria-selected="index === activeIndex"
        @mousedown.prevent
        @click="emit('pick', user)"
      >
        <span class="mention-avatar">
          <img v-if="user.avatar_url" :src="user.avatar_url" alt="" />
          <span v-else>{{ (user.display_name || user.handle).slice(0, 1) }}</span>
        </span>
        <span class="mention-identity">
          <span class="mention-name">
            {{ user.display_name || `用户${user.handle}` }}
            <CreatorBadge v-if="user.verified_creator" size="12" />
          </span>
          <small>@{{ user.handle }}</small>
        </span>
      </button>
    </template>
  </div>
</template>

<style scoped>
.mention-picker {
  position: absolute;
  left: 0;
  right: 0;
  bottom: calc(100% + 8px);
  z-index: 40;
  max-height: 248px;
  overflow-y: auto;
  padding: 6px;
  border: 1px solid var(--vp-im-glass-border);
  border-radius: 12px;
  background: rgba(20, 20, 22, 0.98);
  box-shadow: 0 -12px 32px rgba(0, 0, 0, 0.32);
  backdrop-filter: blur(14px);
}
.mention-state,
.mention-hint {
  margin: 0;
  padding: 10px 12px;
  font-size: 12px;
  color: var(--vp-im-text-secondary);
}
.mention-state.error { color: #ff9d94; }
.mention-option {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-height: 48px;
  padding: 7px 10px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--vp-im-text-primary);
  text-align: left;
  cursor: pointer;
}
.mention-option:hover,
.mention-option.active {
  background: rgba(255, 255, 255, 0.1);
}
.mention-option:focus-visible {
  outline: 2px solid var(--vp-im-accent);
  outline-offset: -2px;
}
.mention-avatar {
  flex: none;
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  overflow: hidden;
  border-radius: 50%;
  background: var(--vp-im-surface-raised);
  color: var(--vp-im-text-secondary);
  font-size: 13px;
}
.mention-avatar img { width: 100%; height: 100%; object-fit: cover; display: block; }
.mention-identity { min-width: 0; display: grid; gap: 2px; }
.mention-name { display: inline-flex; align-items: center; gap: 5px; font-size: 13px; }
.mention-identity small { color: var(--vp-im-text-secondary); font-size: 11px; }
</style>
