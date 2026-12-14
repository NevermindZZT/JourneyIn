<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import {
  altitudeAxisTicks, altitudeY, bandCoverLevels, cloudBands, cloudLayerText, mergeRuns,
  profileColumns, profileMaxAltitude, terrainSummary,
} from './cloudProfile.mjs'
import { dayTabLabel } from './weatherDetail.mjs'

/** 与后端 weather.CloudColumn 对齐；缺测层用 null，绝不填 0。 */
interface CloudProfileHour {
  time: string
  altitude_m?: Array<number | null>
  cover_pct?: Array<number | null>
  cloud_base_m?: number | null
  cloud_top_m?: number | null
  blh_m?: number | null
}

interface CloudProfilePayload {
  levels_hpa?: number[]
  hours?: CloudProfileHour[]
}

const props = defineProps<{
  profile: CloudProfilePayload | null
  /** 观测点海拔（米）：云海判定的基准线，同时作为一条强调刻度。 */
  elevationM?: number
  /** 周边地形落差，缺失时整行不显示，绝不用 0 m 冒充平地。 */
  terrain?: Record<string, unknown> | null
  /** 面板高度（px）。 */
  height?: number
  /** 当前整点（预报所属时区的 "YYYY-MM-DDTHH:00"），用于初始滚动定位。 */
  currentTime?: string
}>()

/** 每小时 16 px：窄屏一次能看近 21 小时，逐时差异仍靠列宽与竖线区分。 */
const COL_WIDTH = 16
/** PAD_TOP 是绘图区顶部留白，避免最高一层糊在边框上。 */
const PAD_TOP = 8
const DAY_ROW_HEIGHT = 16
const HOUR_ROW_HEIGHT = 14

const plotHeight = computed(() => (Number.isFinite(props.height) && props.height ? (props.height as number) : 156))
const columns = computed(() => profileColumns(props.profile))
const maxAltitude = computed(() => profileMaxAltitude(columns.value))
const bands = computed(() => cloudBands(columns.value))
const hasPlot = computed(() => columns.value.length > 0 && bands.value.length > 0)
const plotWidth = computed(() => columns.value.length * COL_WIDTH)

/** 云带按档位合并成水平区段，宽度直接等于小时数 × 列宽。 */
const bandRects = computed(() => {
  const rects: Array<{ key: string; x: number; w: number; y: number; h: number; level: number }> = []
  const max = maxAltitude.value
  const canvas = plotHeight.value
  for (const band of bands.value) {
    const upper = altitudeY(band.toM, max, canvas, PAD_TOP)
    const lower = altitudeY(band.fromM, max, canvas, PAD_TOP)
    const top = Math.min(upper, lower)
    const height = Math.max(0.7, Math.abs(lower - upper))
    for (const run of mergeRuns(bandCoverLevels(band, columns.value))) {
      rects.push({
        key: band.index + '-' + run.level + '-' + run.start,
        x: run.start * COL_WIDTH,
        w: (run.end - run.start + 1) * COL_WIDTH,
        y: top,
        h: height,
        level: run.level,
      })
    }
  }
  return rects
})

const ticks = computed(() =>
  altitudeAxisTicks(maxAltitude.value, plotHeight.value, { padding: PAD_TOP, elevationM: props.elevationM }),
)

const siteY = computed(() => {
  if (!Number.isFinite(props.elevationM)) return null
  return altitudeY(props.elevationM as number, maxAltitude.value, plotHeight.value, PAD_TOP)
})

/** 每小时一条极淡的竖线，否则合并后的长云带看不出小时边界。 */
/** 当前整点的竖线：滚到别处时仍能一眼找到"现在"的位置。 */
const nowX = computed(() => {
  const stamp = props.currentTime || ""
  if (!stamp) return null
  const index = columns.value.findIndex(column => column.time === stamp)
  if (index < 0) return null
  return index * COL_WIDTH + COL_WIDTH / 2
})

const hourLines = computed(() => columns.value.map((_, index) => index * COL_WIDTH))

const daySegments = computed(() => {
  const list = columns.value
  if (list.length === 0) return []
  const segments: Array<{ date: string; startIndex: number; left: number; width: number }> = []
  let start = 0
  for (let index = 1; index <= list.length; index += 1) {
    if (index === list.length || list[index].date !== list[start].date) {
      segments.push({
        date: list[start].date,
        startIndex: start,
        left: start * COL_WIDTH,
        width: (index - start) * COL_WIDTH,
      })
      start = index
    }
  }
  return segments
})

const daySeps = computed(() => daySegments.value.slice(1))

/** 取云层最厚的一列作为摘要样本，比"三日平均"更贴近用户实际会看到的那一夜。 */
const summary = computed(() => {
  const list = columns.value
  if (list.length === 0) return ''
  let best = list[0]
  let bestScore = -1
  for (const column of list) {
    let sum = 0
    for (const point of column.points) {
      if (Number.isFinite(point.cover)) sum += point.cover as number
    }
    if (sum > bestScore) {
      bestScore = sum
      best = column
    }
  }
  const layer = cloudLayerText(best)
  const parts = [layer === '无成片云' ? '三日云层都很薄' : '云层 ' + layer]
  if (Number.isFinite(props.elevationM)) parts.push('观测点 ' + Math.round(props.elevationM as number) + ' m')
  return parts.join(' · ')
})

const terrainText = computed(() => (props.terrain ? terrainSummary(props.terrain) : ''))

const scrollEl = ref<HTMLElement | null>(null)

/** 初始定位到当前整点：三天 72 小时默认停在最早一列几乎没有信息量。 */
function focusCurrentHour() {
  const element = scrollEl.value
  if (!element || columns.value.length === 0) return
  const stamp = props.currentTime || ''
  const index = stamp ? columns.value.findIndex(column => column.time === stamp) : -1
  const target = index >= 0 ? index : 0
  element.scrollLeft = Math.max(0, target * COL_WIDTH - COL_WIDTH)
}

onMounted(() => {
  nextTick(focusCurrentHour)
})
watch([() => columns.value.length, () => props.currentTime], () => {
  nextTick(focusCurrentHour)
})

function dayLabel(date: string): string {
  return dayTabLabel(date) || date.slice(5)
}
</script>

<template>
  <section class="cloud-profile">
    <div class="cloud-profile-head">
      <h3>云层剖面 <small>高度 × 时间</small></h3>
      <span class="cloud-profile-legend"><i aria-hidden="true"></i>灰带越亮 = 云量越大</span>
    </div>

    <p v-if="!hasPlot" class="cloud-profile-empty">
      {{ columns.length === 0 ? '当前气象源未提供分层云量' : '分层云量不足两层，无法绘制剖面' }}
    </p>

    <template v-else>
      <div class="cloud-profile-body">
        <div class="cloud-profile-axis-col" aria-hidden="true">
          <span class="cloud-profile-spacer" :style="{ height: DAY_ROW_HEIGHT + 'px' }"></span>
          <span class="cloud-profile-spacer" :style="{ height: HOUR_ROW_HEIGHT + 'px' }"></span>
          <div class="cloud-profile-axis" :style="{ height: plotHeight + 'px' }">
            <span
              v-for="tick in ticks"
              :key="'tick-' + tick.meters + '-' + tick.isSite"
              class="cloud-profile-tick"
              :class="{ 'is-site': tick.isSite }"
              :style="{ top: tick.y + 'px' }"
            >{{ tick.label }}</span>
          </div>
        </div>

        <div
          ref="scrollEl"
          class="cloud-profile-scroll"
          role="region"
          tabindex="0"
          aria-label="云层高度剖面，可横向滚动"
        >
          <div class="cloud-profile-track" :style="{ width: plotWidth + 'px' }">
            <div class="cloud-profile-days" :style="{ height: DAY_ROW_HEIGHT + 'px' }">
              <span
                v-for="segment in daySegments"
                :key="'day-' + segment.date"
                class="cloud-profile-day"
                :style="{ width: segment.width + 'px' }"
              ><span class="cloud-profile-day-label">{{ dayLabel(segment.date) }}</span></span>
            </div>
            <div class="cloud-profile-hours" :style="{ height: HOUR_ROW_HEIGHT + 'px' }">
              <span
                v-for="column in columns"
                :key="'hour-' + column.time"
                class="cloud-profile-hour"
                :style="{ width: COL_WIDTH + 'px' }"
              >{{ column.clock.slice(0, 2) }}</span>
            </div>
            <svg
              class="cloud-profile-svg"
              :width="plotWidth"
              :height="plotHeight"
              :viewBox="'0 0 ' + plotWidth + ' ' + plotHeight"
              role="img"
              :aria-label="'云层高度剖面，共 ' + columns.length + ' 个整点'"
            >
              <line
                v-for="x in hourLines"
                :key="'grid-' + x"
                :x1="x"
                :x2="x"
                y1="0"
                :y2="plotHeight"
                class="cloud-profile-grid"
                shape-rendering="crispEdges"
              />
              <line
                v-for="segment in daySeps"
                :key="'sep-' + segment.date"
                :x1="segment.left"
                :x2="segment.left"
                y1="0"
                :y2="plotHeight"
                class="cloud-profile-sep"
                shape-rendering="crispEdges"
              />
              <rect
                v-for="rect in bandRects"
                :key="rect.key"
                :x="rect.x"
                :y="rect.y"
                :width="rect.w"
                :height="rect.h"
                class="cloud-profile-band"
                :class="'level-' + rect.level"
              />
              <line
                v-if="nowX !== null"
                :x1="nowX"
                :x2="nowX"
                y1="0"
                :y2="plotHeight"
                class="cloud-profile-now"
                shape-rendering="crispEdges"
              />
              <line
                v-if="siteY !== null"
                x1="0"
                :x2="plotWidth"
                :y1="siteY"
                :y2="siteY"
                class="cloud-profile-site"
                stroke-dasharray="6 4"
              />
            </svg>
          </div>
        </div>
      </div>

      <p class="cloud-profile-summary">{{ summary }}</p>
      <p v-if="terrainText" class="cloud-profile-terrain">{{ terrainText }}</p>
    </template>
  </section>
</template>

<style scoped>
.cloud-profile {
  margin-top: 10px;
  padding: 10px 10px 11px;
  border: 1px solid color-mix(in srgb, var(--line) 55%, transparent);
  border-radius: 14px;
  background: var(--panel);
}
.cloud-profile-head { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; }
.cloud-profile-head h3 { display: flex; align-items: baseline; gap: 5px; margin: 0; color: var(--ink); font-size: 12.5px; font-weight: 850; letter-spacing: -.01em; }
.cloud-profile-head h3 small { color: var(--muted); font-size: 9px; font-weight: 700; letter-spacing: 0; }
.cloud-profile-legend { display: inline-flex; flex: 0 0 auto; align-items: center; gap: 4px; color: var(--muted); font-size: 9px; white-space: nowrap; }
.cloud-profile-legend i { width: 15px; height: 7px; border-radius: 2px; background: linear-gradient(90deg, color-mix(in srgb, var(--ink) 12%, transparent), color-mix(in srgb, var(--ink) 70%, transparent)); }
.cloud-profile-empty { margin: 14px 0 4px; color: var(--muted); font-size: 11px; text-align: center; }
.cloud-profile-body { display: grid; grid-template-columns: 34px minmax(0, 1fr); gap: 4px; margin-top: 9px; }
.cloud-profile-axis-col { display: flex; min-width: 0; flex-direction: column; }
.cloud-profile-spacer { display: block; flex: 0 0 auto; }
.cloud-profile-axis { position: relative; }
.cloud-profile-tick { position: absolute; right: 0; transform: translateY(-50%); color: var(--muted); font-size: 8px; font-variant-numeric: tabular-nums; letter-spacing: -.01em; white-space: nowrap; }
.cloud-profile-tick.is-site { color: #e0a33a; font-weight: 800; }
.cloud-profile-scroll { overflow-x: auto; overscroll-behavior-x: contain; scrollbar-width: thin; scrollbar-color: color-mix(in srgb, var(--ink) 26%, transparent) transparent; }
.cloud-profile-scroll::-webkit-scrollbar { height: 8px; }
.cloud-profile-scroll::-webkit-scrollbar-track { background: transparent; }
.cloud-profile-scroll::-webkit-scrollbar-thumb { border: 2px solid transparent; border-radius: 8px; background: color-mix(in srgb, var(--ink) 24%, transparent); background-clip: padding-box; }
.cloud-profile-scroll:focus-visible { outline: 2px solid color-mix(in srgb, var(--p) 60%, transparent); outline-offset: 2px; }
.cloud-profile-track { position: relative; }
.cloud-profile-days { display: flex; }
.cloud-profile-day { position: relative; flex: 0 0 auto; }
/* 日期条粘在滚动视口左侧：一天 864 px 宽，居中显示会让整行在多数滚动位置都是空的。 */
.cloud-profile-day-label { position: sticky; left: 5px; display: inline-block; padding: 0 5px; border-radius: 4px; background: var(--panel); color: var(--muted); font-size: 8.5px; font-weight: 800; line-height: 14px; white-space: nowrap; }
.cloud-profile-hours { display: flex; }
.cloud-profile-hour { flex: 0 0 auto; color: color-mix(in srgb, var(--muted) 82%, transparent); font-size: 7px; font-variant-numeric: tabular-nums; text-align: center; white-space: nowrap; }
.cloud-profile-svg { display: block; }
.cloud-profile-grid { stroke: color-mix(in srgb, var(--line) 42%, transparent); stroke-width: 1; }
.cloud-profile-sep { stroke: color-mix(in srgb, var(--line) 95%, transparent); stroke-width: 1; }
.cloud-profile-now { stroke: color-mix(in srgb, var(--p) 75%, transparent); stroke-width: 1.4; }
.cloud-profile-site { stroke: #e0a33a; stroke-width: 1.4; }
.cloud-profile-band { fill: var(--ink); }
.cloud-profile-band.level-1 { fill-opacity: .14; }
.cloud-profile-band.level-2 { fill-opacity: .28; }
.cloud-profile-band.level-3 { fill-opacity: .46; }
.cloud-profile-band.level-4 { fill-opacity: .68; }
.cloud-profile-summary { margin: 8px 0 0; color: var(--muted); font-size: 9.5px; line-height: 1.45; }
.cloud-profile-terrain { margin: 3px 0 0; color: color-mix(in srgb, var(--muted) 88%, transparent); font-size: 9px; line-height: 1.45; }
</style>
