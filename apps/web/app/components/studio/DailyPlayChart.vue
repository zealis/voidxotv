<script setup lang="ts">
defineOptions({ tags: ['barcharts', 'vertical'] })

interface DayPoint {
  day: string
  plays: number
}

const props = withDefaults(defineProps<{
  series: DayPoint[]
  showTitle?: boolean
}>(), { showTitle: false })

const WIDTH = 640
const HEIGHT = 300
const PAD_LEFT = 44
const PAD_RIGHT = 12
const PAD_TOP = 16
const PAD_BOTTOM = 34
const CHART_W = WIDTH - PAD_LEFT - PAD_RIGHT
const CHART_H = HEIGHT - PAD_TOP - PAD_BOTTOM

const max = computed(() => Math.max(1, ...props.series.map((point) => point.plays)))
const ticks = computed(() => [0, 1, 2, 3, 4].map((index) => {
  const value = Math.round((max.value / 4) * index)
  return {
    value,
    y: PAD_TOP + CHART_H - (value / max.value) * CHART_H,
  }
}))

const groups = computed(() => {
  const count = Math.max(props.series.length, 1)
  const slot = CHART_W / count
  const barWidth = Math.min(30, slot * 0.52)
  return props.series.map((point, index) => {
    const height = point.plays === 0 ? 0 : Math.max(2, (point.plays / max.value) * CHART_H)
    return {
      ...point,
      label: shortDay(point.day),
      x: PAD_LEFT + slot * index + (slot - barWidth) / 2,
      y: PAD_TOP + CHART_H - height,
      width: barWidth,
      height,
      today: index === props.series.length - 1,
    }
  })
})

const labelIndices = computed(() => {
  const count = props.series.length
  if (count <= 7) return props.series.map((_, index) => index)
  return Array.from({ length: 6 }, (_, index) => Math.round(index * (count - 1) / 5))
})

const labels = computed(() => {
  const result: { x: number; width: number; label: string }[] = []
  for (const index of labelIndices.value) {
    const group = groups.value[index]
    if (group) result.push(group)
  }
  return result
})

function shortDay(day: string): string {
  const [, month, date] = day.split('-')
  return `${Number(month)}/${Number(date)}`
}
</script>

<template>
  <figure class="daily-play-chart">
    <figcaption class="chart-head">
      <h3 v-if="showTitle">每日播放</h3>
      <span class="legend"><i class="dot" />播放</span>
    </figcaption>

    <svg
      :viewBox="`0 0 ${WIDTH} ${HEIGHT}`"
      preserveAspectRatio="none"
      role="img"
      :aria-label="`每日播放趋势，峰值 ${max} 次`"
    >
      <g class="grid">
        <template v-for="tick in ticks" :key="tick.value">
          <line :x1="PAD_LEFT" :x2="WIDTH - PAD_RIGHT" :y1="tick.y" :y2="tick.y" />
          <text :x="PAD_LEFT - 8" :y="tick.y + 4" text-anchor="end">{{ tick.value }}</text>
        </template>
      </g>

      <g v-for="group in groups" :key="group.day">
        <rect
          class="bar"
          :class="{ today: group.today }"
          :x="group.x"
          :y="group.y"
          :width="group.width"
          :height="group.height"
          rx="4"
        >
          <title>{{ group.day }}：{{ group.plays }} 次播放</title>
        </rect>
      </g>

      <text
        v-for="group in labels"
        :key="group.label"
        class="day"
        :x="group.x + group.width / 2"
        :y="HEIGHT - 12"
        text-anchor="middle"
      >{{ group.label }}</text>
    </svg>
  </figure>
</template>

<style scoped>
.daily-play-chart { width: 100%; margin: 0; }
.chart-head { display: flex; align-items: center; justify-content: space-between; min-height: 20px; margin-bottom: 8px; }
.chart-head h3 { margin: 0; font-size: 13px; font-weight: 600; color: var(--vp-tool-text); }
.legend { display: inline-flex; align-items: center; gap: 6px; font-size: 11px; color: var(--vp-tool-text-2); }
.dot { width: 8px; height: 8px; border-radius: 2px; background: var(--vp-tool-chart-bar); }
svg { display: block; width: 100%; height: auto; overflow: visible; }
.grid line { stroke: var(--vp-tool-chart-grid); stroke-width: 1; }
.grid text { fill: var(--vp-tool-text-2); font-size: 10px; }
.bar { fill: var(--vp-tool-chart-bar); opacity: 0.72; transition: opacity 120ms ease; }
.bar.today { fill: var(--vp-tool-accent); opacity: 1; }
.bar:hover { opacity: 1; }
.day { fill: var(--vp-tool-text-2); font-size: 10px; }
</style>
