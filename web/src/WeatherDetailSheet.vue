<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import {
  cloudLayers, dayTabLabel, fetchedAtLabel, hourlyClock, hourlyDate, hoursForDate, isNightHour,
  providerLabel, splitWindow, temperaturePath, temperatureRange, unavailableReason,
  weatherIndexLevel, windDirectionLabel,
} from './weatherDetail.mjs'

export interface WeatherDetailPoint {
  lat: number
  lng: number
  crs: string
  date: string
  timezone: string
}

/** 逐时点，字段与后端 weather.HourPoint 对齐。 */
interface HourPoint {
  time: string
  temp_c?: number
  apparent_temp_c?: number
  dew_point_c?: number
  humidity_percent?: number
  precip_mm?: number
  precip_prob_pct?: number
  condition?: string
  cloud_cover_pct?: number
  cloud_cover_low?: number
  cloud_cover_mid?: number
  cloud_cover_high?: number
  visibility_km?: number
  wind_speed_kmh?: number
  wind_gust_kmh?: number
  wind_direction_deg?: number
  pressure_hpa?: number
  uv_index?: number
  aod?: number
  pm25?: number
}

interface DayAstro {
  date: string
  sunrise?: string
  sunset?: string
  solar_noon?: string
  civil_dusk?: string
  astro_dawn?: string
  astro_dusk?: string
  golden_evening?: string
  blue_evening?: string
  golden_morning?: string
  blue_morning?: string
  daylight_minutes?: number
  moon_phase_name?: string
  moon_illumination: number
  moon_rise?: string
  moon_set?: string
  moon_transit?: string
  galactic_hours: number
  galactic_window?: string
  polar_day?: boolean
  polar_night?: boolean
}

interface IndexFactor {
  key: string
  label: string
  value: string
  impact: number
  weight: number
}

interface IndexResult {
  kind: string
  label: string
  date?: string
  score: number
  level: string
  window?: string
  summary?: string
  factors: IndexFactor[]
  available: boolean
  note?: string
  probability?: number
}

interface ForecastDetail {
  provider?: string
  timezone?: string
  local_date?: string
  fetched_at?: string
  model_run?: string
  available?: boolean
  reason?: string
  hours?: HourPoint[]
  days?: DayAstro[]
  indices?: IndexResult[]
  attribution?: string
}

const props = defineProps<{
  point: WeatherDetailPoint | null
  placeName?: string
  apiFetch: (path: string, options?: RequestInit) => Promise<Response>
}>()
const emit = defineEmits<{ (e: 'close'): void }>()

/** DAY_SPAN 是面板一次拉取的天数，与后端 defaultDetailDays 保持一致。 */
const DAY_SPAN = 3

const detail = ref<ForecastDetail | null>(null)
const loading = ref(false)
const failure = ref('')
const expandedIndex = ref<string>('')
/** selectedDate 是当前查看的本地日期；多日预报下用它切换视图。 */
const selectedDate = ref('')

let requestToken = 0

function buildQuery(point: WeatherDetailPoint) {
  const params = new URLSearchParams({
    lat: point.lat.toFixed(6),
    lng: point.lng.toFixed(6),
    crs: point.crs || 'wgs84',
    date: point.date,
    timezone: point.timezone || '',
    // 3 天是与主流天文/摄影 App 对齐的默认视野：单日无法判断连续窗口。
    days: String(DAY_SPAN),
  })
  return '/api/v1/weather/detail?' + params.toString()
}

async function load() {
  if (!props.point) return
  const token = ++requestToken
  loading.value = true
  failure.value = ''
  detail.value = null
  try {
    const response = await props.apiFetch(buildQuery(props.point))
    if (!response.ok) throw new Error('气象服务返回 ' + response.status)
    const payload = await response.json() as ForecastDetail
    if (token !== requestToken) return
    detail.value = payload
    // 优先停在用户点击时对应的那一天；后端未覆盖该日时退回首日。
    const requested = props.point?.date || ''
    const covered = (payload.days || []).some(item => item.date === requested)
    selectedDate.value = covered ? requested : (payload.days?.[0]?.date || payload.local_date || '')
  } catch (cause) {
    if (token !== requestToken) return
    failure.value = cause instanceof Error ? cause.message : '逐时气象加载失败'
  } finally {
    if (token === requestToken) loading.value = false
  }
}

watch(() => props.point, load, { immediate: true })

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') emit('close')
}
window.addEventListener('keydown', onKeydown)
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))

const available = computed(() => Boolean(detail.value?.available))
const forecastDays = computed<DayAstro[]>(() => detail.value?.days || [])
const day = computed<DayAstro | null>(() => {
  const days = forecastDays.value
  if (days.length === 0) return null
  return days.find(item => item.date === selectedDate.value) || days[0]
})
const activeDate = computed(() => day.value?.date || detail.value?.local_date || props.point?.date || '')
const dayHours = computed<HourPoint[]>(() => {
  const hours = detail.value?.hours
  return hoursForDate(hours || [], activeDate.value) as unknown as HourPoint[]
})
const temperatureSummary = computed(() => temperatureRange(dayHours.value as unknown as Array<Record<string, unknown>>))
const curve = computed(() => temperaturePath(dayHours.value as unknown as Array<Record<string, unknown>>, 320, 56, 6))
const providerText = computed(() => providerLabel(detail.value?.provider || ''))
const fetchedText = computed(() => fetchedAtLabel(detail.value?.fetched_at || '', detail.value?.timezone || props.point?.timezone || ''))
const reasonText = computed(() => unavailableReason(detail.value?.reason || ''))

// 多日预报下同一天会有多个同类指数，必须按日期筛选而不是按顺序取。
const indices = computed<IndexResult[]>(() =>
  (detail.value?.indices || []).filter(index => index.available && index.date === activeDate.value),
)

const nightReference = computed(() => {
  const dusk = day.value?.astro_dusk || day.value?.civil_dusk || ''
  const dawn = day.value?.astro_dawn || ''
  return { dusk, dawn }
})

function isNight(point: HourPoint) {
  const { dusk, dawn } = nightReference.value
  if (!dusk || !dawn) return false
  return isNightHour(hourlyClock(point.time), dusk, dawn)
}

function layersOf(point: HourPoint) {
  return cloudLayers(point as unknown as Record<string, unknown>)
}

function indexTone(index: IndexResult) {
  const probability = index.probability
  const score = typeof probability === 'number' && Number.isFinite(probability) && index.kind !== 'stargazing'
    ? Math.min(index.score, probability)
    : index.score
  if (score >= 65) return 'good'
  if (score >= 45) return 'fair'
  return 'poor'
}

function impactLabel(impact: number) {
  if (impact >= 2) return '利'
  if (impact === 1) return '略利'
  if (impact === 0) return '中性'
  if (impact === -1) return '略弊'
  return '弊'
}

function toggleIndex(kind: string) {
  expandedIndex.value = expandedIndex.value === kind ? '' : kind
}

function formatDaylight(minutes?: number) {
  if (!Number.isFinite(minutes) || !minutes) return ''
  const total = minutes as number
  const hours = Math.floor(total / 60)
  const rest = Math.round(total % 60)
  return hours + ' 小时 ' + rest + ' 分'
}

function hourLabel(point: HourPoint) {
  return hourlyClock(point.time)
}

function tempLabel(value?: number) {
  return Number.isFinite(value) ? Math.round(value as number) + '°' : '—'
}

function windLabel(point: HourPoint) {
  const direction = windDirectionLabel(point.wind_direction_deg ?? NaN)
  const speed = Number.isFinite(point.wind_speed_kmh) ? Math.round(point.wind_speed_kmh as number) + ' km/h' : ''
  if (!direction && !speed) return '—'
  return [direction, speed].filter(Boolean).join(' ')
}

function visibilityLabel(point: HourPoint) {
  return Number.isFinite(point.visibility_km) ? Math.round(point.visibility_km as number) + ' km' : '—'
}
</script>

<template>
  <div v-if="point" class="modal-backdrop weather-detail-backdrop" @click.self="emit('close')">
    <section class="modal-panel weather-detail-panel" role="dialog" aria-modal="true" aria-labelledby="weather-detail-title">
      <header class="weather-detail-header">
        <div>
          <p class="eyebrow">HOURLY OUTLOOK</p>
          <h2 id="weather-detail-title">{{ placeName || '逐时天气' }}</h2>
          <p class="weather-detail-meta">
            <span>{{ activeDate || point.date }}</span>
            <span v-if="forecastDays.length > 1">· {{ forecastDays.length }} 天逐时预报</span>
            <span v-if="providerText">· {{ providerText }}</span>
            <span v-if="fetchedText">· 更新于 {{ fetchedText }}</span>
          </p>
        </div>
        <button class="modal-close" type="button" aria-label="关闭逐时天气" @click="emit('close')">×</button>
      </header>

      <div v-if="loading" class="weather-detail-state" role="status">
        <span class="weather-detail-spinner" aria-hidden="true"></span>
        <span>正在获取逐时气象…</span>
      </div>

      <div v-else-if="failure" class="weather-detail-state is-error" role="alert">
        <span>{{ failure }}</span>
        <button type="button" class="text-action" @click="load">重试</button>
      </div>

      <div v-else-if="!available" class="weather-detail-state" role="status">
        <strong>暂无逐时气象</strong>
        <span>{{ reasonText }}</span>
        <small>JourneyIn 不会为超出预报窗口的日期编造数据。</small>
      </div>

      <div v-else class="weather-detail-body">
        <nav v-if="forecastDays.length > 1" class="weather-day-tabs" aria-label="预报日期切换">
          <button
            v-for="item in forecastDays"
            :key="item.date"
            type="button"
            class="weather-day-tab"
            :class="{ active: item.date === activeDate }"
            :aria-pressed="item.date === activeDate"
            @click="selectedDate = item.date"
          >
            <span class="day-tab-label">{{ dayTabLabel(item.date) }}</span>
            <span class="day-tab-hint">
              {{ item.polar_day ? '极昼' : item.polar_night ? '极夜' : (item.sunrise || '—') + ' / ' + (item.sunset || '—') }}
            </span>
          </button>
        </nav>

        <section v-if="day" class="weather-detail-astro" aria-label="天文时刻">
          <div class="astro-row">
            <span class="astro-label">日出 / 日落</span>
            <strong>{{ day.sunrise || '—' }} / {{ day.sunset || '—' }}</strong>
          </div>
          <div v-if="day.golden_evening" class="astro-row">
            <span class="astro-label">黄金时刻</span>
            <strong class="astro-golden">{{ splitWindow(day.golden_evening)?.start }}–{{ splitWindow(day.golden_evening)?.end }}</strong>
          </div>
          <div v-if="day.blue_evening" class="astro-row">
            <span class="astro-label">蓝调时刻</span>
            <strong class="astro-blue">{{ splitWindow(day.blue_evening)?.start }}–{{ splitWindow(day.blue_evening)?.end }}</strong>
          </div>
          <div v-if="day.golden_morning" class="astro-row">
            <span class="astro-label">清晨黄金</span>
            <strong class="astro-golden">{{ splitWindow(day.golden_morning)?.start }}–{{ splitWindow(day.golden_morning)?.end }}</strong>
          </div>
          <div class="astro-row">
            <span class="astro-label">月相</span>
            <strong>{{ day.moon_phase_name || '—' }} <small>{{ Math.round(day.moon_illumination * 100) }}%</small></strong>
          </div>
          <div class="astro-row">
            <span class="astro-label">月升 / 月落</span>
            <strong>{{ day.moon_rise || '—' }} / {{ day.moon_set || '—' }}</strong>
          </div>
          <div v-if="day.galactic_hours > 0" class="astro-row">
            <span class="astro-label">银河核心</span>
            <strong>{{ day.galactic_window || '—' }} <small>{{ day.galactic_hours }} 小时</small></strong>
          </div>
          <div v-if="day.daylight_minutes" class="astro-row">
            <span class="astro-label">日照时长</span>
            <strong>{{ formatDaylight(day.daylight_minutes) }}</strong>
          </div>
          <div v-if="day.polar_day || day.polar_night" class="astro-row astro-polar">
            <span class="astro-label">极地现象</span>
            <strong>{{ day.polar_day ? '极昼（整日太阳不落）' : '极夜（整日太阳不升）' }}</strong>
          </div>
        </section>

        <section v-if="indices.length" class="weather-detail-indices" aria-label="派生指数">
          <h3>摄影指数 <small>实验性</small></h3>
          <article
            v-for="index in indices"
            :key="index.kind"
            class="index-card"
            :class="indexTone(index)"
          >
            <button type="button" class="index-head" :aria-expanded="expandedIndex === index.kind" @click="toggleIndex(index.kind)">
              <span class="index-title">
                <strong>{{ index.label }}</strong>
                <small v-if="index.window">{{ index.window }}</small>
              </span>
              <span class="index-score">
                <strong>{{ index.score }}</strong>
                <small>分</small>
              </span>
              <span class="index-level">{{ weatherIndexLevel(index.score) }}</span>
              <span class="index-chevron" aria-hidden="true">{{ expandedIndex === index.kind ? '−' : '+' }}</span>
            </button>
            <p class="index-summary">
              {{ index.summary || '—' }}
              <span v-if="index.probability !== undefined" class="index-probability">· 出现概率 {{ index.probability }}%</span>
            </p>
            <ul v-if="expandedIndex === index.kind" class="index-factors">
              <li v-for="factor in index.factors" :key="factor.key" :class="'impact-' + (factor.impact > 0 ? 'pos' : factor.impact < 0 ? 'neg' : 'neutral')">
                <span class="factor-label">{{ factor.label }}</span>
                <span class="factor-value">{{ factor.value }}</span>
                <span class="factor-impact">{{ impactLabel(factor.impact) }}</span>
              </li>
            </ul>
            <p v-if="expandedIndex === index.kind && index.note" class="index-note">{{ index.note }}</p>
          </article>
        </section>

        <section class="weather-detail-chart" aria-label="逐时温度与云量">
          <div class="chart-heading">
            <h3>逐时温度与分层云量</h3>
            <span v-if="temperatureSummary">{{ temperatureSummary }}</span>
          </div>
          <svg v-if="curve" class="temperature-curve" viewBox="0 0 320 56" preserveAspectRatio="none" role="img" aria-label="逐时温度曲线">
            <path :d="curve" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round" stroke-linecap="round" />
          </svg>
          <div class="hourly-strip">
            <div v-for="point in dayHours" :key="point.time" class="hour-cell" :class="{ 'is-night': isNight(point) }">
              <span class="hour-label">{{ hourLabel(point) }}</span>
              <span class="hour-temp">{{ tempLabel(point.temp_c) }}</span>
              <div class="cloud-tracks" :title="'总云量 ' + (point.cloud_cover_pct ?? '—') + '%'">
                <span
                  v-for="layer in layersOf(point)"
                  :key="layer.key"
                  class="cloud-track"
                  :class="'track-' + layer.key.replace('cloud_cover_', '')"
                >
                  <i v-if="layer.value !== null" :style="{ height: layer.value + '%' }"></i>
                </span>
              </div>
              <span class="hour-precip">{{ Number.isFinite(point.precip_prob_pct) ? point.precip_prob_pct + '%' : '—' }}</span>
            </div>
          </div>
          <p class="chart-legend">
            <span class="legend-item"><i class="band-low"></i>低云</span>
            <span class="legend-item"><i class="band-mid"></i>中云</span>
            <span class="legend-item"><i class="band-high"></i>高云</span>
            <span class="legend-item"><i class="legend-night"></i>天文暗夜</span>
            <span class="legend-item">三层云量各自独立（非相加），柱下数字为降水概率</span>
          </p>
        </section>

        <section class="weather-detail-table-section" aria-label="逐时明细">
          <h3>逐时明细</h3>
          <div class="weather-detail-table-scroll">
            <table class="weather-detail-table">
              <thead>
                <tr>
                  <th scope="col">时间</th>
                  <th scope="col">天气</th>
                  <th scope="col">温度</th>
                  <th scope="col">体感</th>
                  <th scope="col">湿度</th>
                  <th scope="col">降水</th>
                  <th scope="col">能见度</th>
                  <th scope="col">风</th>
                  <th scope="col">气压</th>
                  <th scope="col">UV</th>
                  <th scope="col">AOD</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="point in dayHours" :key="'row-' + point.time" :class="{ 'is-night': isNight(point) }">
                  <th scope="row">{{ hourLabel(point) }}</th>
                  <td>{{ point.condition || '—' }}</td>
                  <td>{{ Number.isFinite(point.temp_c) ? Math.round(point.temp_c as number) + '°C' : '—' }}</td>
                  <td>{{ Number.isFinite(point.apparent_temp_c) ? Math.round(point.apparent_temp_c as number) + '°C' : '—' }}</td>
                  <td>{{ Number.isFinite(point.humidity_percent) ? Math.round(point.humidity_percent as number) + '%' : '—' }}</td>
                  <td>{{ Number.isFinite(point.precip_prob_pct) ? point.precip_prob_pct + '%' : '—' }}</td>
                  <td>{{ visibilityLabel(point) }}</td>
                  <td>{{ windLabel(point) }}</td>
                  <td>{{ Number.isFinite(point.pressure_hpa) ? Math.round(point.pressure_hpa as number) : '—' }}</td>
                  <td>{{ Number.isFinite(point.uv_index) ? Number(point.uv_index).toFixed(1) : '—' }}</td>
                  <td>{{ Number.isFinite(point.aod) ? Number(point.aod).toFixed(2) : '—' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <footer class="weather-detail-footer">
          <span v-if="detail?.attribution">数据来源 {{ detail.attribution }}</span>
          <span>逐时气象为模式格点预报，非观测实况；山区与沿海存在局部偏差。</span>
        </footer>
      </div>
    </section>
  </div>
</template>

<style scoped>
.weather-detail-backdrop { padding: max(16px, var(--safe-top)) max(12px, var(--safe-right)) max(16px, var(--safe-bottom)) max(12px, var(--safe-left)); }
.weather-detail-panel { width: min(760px, calc(100vw - 24px)); max-height: min(820px, calc(100dvh - 32px)); display: flex; flex-direction: column; overflow: hidden; padding: 0; }
.weather-detail-header { display: flex; min-width: 0; align-items: flex-start; justify-content: space-between; gap: 12px; padding: 20px 22px 14px; border-bottom: 1px solid var(--line); }
.weather-detail-header .eyebrow { margin: 0 0 2px; color: var(--p); font-size: 9px; font-weight: 900; letter-spacing: .1em; }
.weather-detail-header h2 { margin: 0; font-size: 21px; letter-spacing: -.02em; }
.weather-detail-meta { display: flex; flex-wrap: wrap; gap: 4px; margin: 4px 0 0; color: var(--muted); font-size: 10.5px; }
.weather-detail-state { display: flex; flex-direction: column; align-items: center; gap: 8px; padding: 46px 22px; color: var(--muted); font-size: 12px; text-align: center; }
.weather-detail-state.is-error { color: var(--md-error); }
.weather-detail-state small { color: var(--muted); font-size: 10px; }
.weather-detail-spinner { width: 18px; height: 18px; border: 2px solid var(--line); border-top-color: var(--p); border-radius: 50%; animation: weatherDetailSpin .9s linear infinite; }
@keyframes weatherDetailSpin { to { transform: rotate(360deg); } }
.weather-detail-body { min-height: 0; flex: 1 1 auto; overflow-y: auto; overscroll-behavior: contain; padding: 0 22px 18px; scrollbar-color: var(--line) transparent; scrollbar-width: thin; }
/* 多日预报切换：横向滚动，保证窄屏可用且触控目标 >= 44px。 */
.weather-day-tabs { display: flex; gap: 6px; margin: 12px 0 2px; padding-bottom: 2px; overflow-x: auto; scrollbar-width: none; }
.weather-day-tabs::-webkit-scrollbar { display: none; }
.weather-day-tab { display: grid; min-width: 104px; min-height: 44px; flex: 0 0 auto; gap: 2px; align-content: center; padding: 6px 11px; border: 1px solid var(--line); border-radius: 11px; color: var(--muted); background: var(--surface); text-align: left; cursor: pointer; transition: border-color .15s ease, background .15s ease; }
.weather-day-tab:hover, .weather-day-tab:focus-visible { border-color: color-mix(in srgb, var(--p) 55%, var(--line)); }
.weather-day-tab.active { border-color: var(--p); color: var(--md-on-primary); background: var(--p); }
.day-tab-label { font-size: 11px; font-weight: 850; white-space: nowrap; }
.day-tab-hint { font-size: 9px; font-variant-numeric: tabular-nums; opacity: .78; white-space: nowrap; }
.weather-detail-astro { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 6px 14px; margin: 14px 0 4px; padding: 12px 14px; border: 1px solid var(--line); border-radius: 14px; background: var(--md-surface-container-low); }
.astro-row { display: flex; min-width: 0; align-items: baseline; justify-content: space-between; gap: 8px; font-size: 11px; }
.astro-label { flex: 0 0 auto; color: var(--muted); }
.astro-row strong { overflow: hidden; color: var(--ink); font-size: 11.5px; font-variant-numeric: tabular-nums; text-overflow: ellipsis; white-space: nowrap; }
.astro-row strong small { color: var(--muted); font-size: 9.5px; font-weight: 700; }
.astro-golden { color: #b8741a !important; }
.astro-blue { color: #2f6fa8 !important; }
.astro-polar { grid-column: 1 / -1; }
.weather-detail-indices { margin-top: 14px; }
.weather-detail-indices h3, .weather-detail-chart h3, .weather-detail-table-section h3 { margin: 0 0 8px; font-size: 12.5px; font-weight: 850; letter-spacing: -.01em; }
.weather-detail-indices h3 small { color: var(--muted); font-size: 9px; font-weight: 700; }
.index-card { margin-bottom: 8px; padding: 10px 12px; border: 1px solid var(--line); border-left-width: 3px; border-radius: 12px; background: var(--surface); }
.index-card.good { border-left-color: var(--md-success); }
.index-card.fair { border-left-color: var(--md-warning); }
.index-card.poor { border-left-color: var(--md-error); }
/* 指数卡头部用于展开因子明细，必须满足 44px 最小触控目标。 */
.index-head { display: flex; width: 100%; min-width: 0; min-height: 44px; align-items: center; gap: 9px; padding: 0; border: 0; color: var(--ink); background: transparent; text-align: left; cursor: pointer; }
.index-title { display: grid; min-width: 0; flex: 1 1 auto; gap: 1px; }
.index-title strong { font-size: 12px; }
.index-title small { color: var(--muted); font-size: 9.5px; font-variant-numeric: tabular-nums; }
.index-score { flex: 0 0 auto; color: var(--ink); font-variant-numeric: tabular-nums; }
.index-score strong { font-size: 17px; }
.index-score small { color: var(--muted); font-size: 9px; }
.index-level { flex: 0 0 auto; padding: 1px 7px; border-radius: 999px; font-size: 9.5px; font-weight: 850; color: var(--muted); background: var(--panel); }
.index-card.good .index-level { color: #1f6f5c; background: #d9f2ea; }
.index-card.fair .index-level { color: #8a5a13; background: #fbeed6; }
.index-card.poor .index-level { color: #a33a3a; background: #fadede; }
.index-chevron { flex: 0 0 auto; width: 18px; color: var(--muted); font-size: 14px; font-weight: 800; text-align: center; }
.index-summary { margin: 6px 0 0; color: var(--muted); font-size: 10.5px; line-height: 1.5; }
.index-probability { color: var(--p); font-weight: 800; }
.index-factors { display: grid; gap: 4px; margin: 8px 0 0; padding: 8px 0 0; border-top: 1px dashed var(--line); list-style: none; }
.index-factors li { display: flex; min-width: 0; align-items: baseline; gap: 8px; font-size: 10.5px; }
.factor-label { flex: 0 0 78px; color: var(--muted); }
.factor-value { flex: 1 1 auto; color: var(--ink); font-variant-numeric: tabular-nums; }
.factor-impact { flex: 0 0 auto; font-size: 9.5px; font-weight: 850; }
.impact-pos .factor-impact { color: var(--md-success); }
.impact-neg .factor-impact { color: var(--md-error); }
.impact-neutral .factor-impact { color: var(--muted); }
.index-note { margin: 6px 0 0; color: var(--muted); font-size: 9.5px; line-height: 1.5; }
.weather-detail-chart { margin-top: 14px; }
.chart-heading { display: flex; align-items: baseline; justify-content: space-between; gap: 10px; }
.chart-heading span { color: var(--muted); font-size: 10.5px; font-variant-numeric: tabular-nums; }
.temperature-curve { display: block; width: 100%; height: 56px; color: var(--p); }
.hourly-strip { display: grid; grid-auto-flow: column; grid-auto-columns: minmax(30px, 1fr); gap: 2px; overflow-x: auto; padding-bottom: 4px; scrollbar-width: thin; }
.hour-cell { display: grid; grid-template-rows: auto auto 1fr auto; align-items: end; gap: 1px; padding: 2px; border-radius: 6px; text-align: center; }
.hour-cell.is-night { background: color-mix(in srgb, var(--ink) 8%, transparent); }
.hour-label { color: var(--muted); font-size: 8.5px; font-variant-numeric: tabular-nums; }
.hour-temp { color: var(--ink); font-size: 9.5px; font-weight: 800; font-variant-numeric: tabular-nums; }
/* 分层云量是各自独立的覆盖率，不是可加分量：因此用三条并列的独立轨道，
   而不是堆叠柱——堆叠会让读者误以为三层相加等于总云量。 */
.cloud-tracks { display: flex; height: 52px; align-items: stretch; justify-content: center; gap: 2px; }
.cloud-track { position: relative; width: 5px; border-radius: 2px; background: color-mix(in srgb, var(--ink) 7%, transparent); }
/* 绝对定位保证 height 百分比相对轨道高度解析，而不是塌陷成 auto。 */
.cloud-track > i { position: absolute; right: 0; bottom: 0; left: 0; border-radius: 2px; }
/* 类名来自 CSS 前缀替换后的实际值（cloud_cover_low → low），
   选择器必须与之一致，否则填充色不会生效。 */
.track-low > i { background: #3f6f96; }
.track-mid > i { background: #7c9bb5; }
.track-high > i { background: #b3c3d1; }
.hour-precip { color: var(--muted); font-size: 8px; font-variant-numeric: tabular-nums; }
.chart-legend { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; margin: 6px 0 0; color: var(--muted); font-size: 9px; }
.legend-item { display: inline-flex; align-items: center; gap: 4px; }
.legend-item i { display: inline-block; width: 9px; height: 9px; border-radius: 2px; }
.band-low { background: #3f6f96; }
.band-mid { background: #7c9bb5; }
.band-high { background: #b3c3d1; }
.legend-night { border: 1px solid var(--line); background: color-mix(in srgb, var(--ink) 10%, transparent); }
.weather-detail-table-section { margin-top: 18px; }
.weather-detail-table-scroll { overflow-x: auto; border: 1px solid var(--line); border-radius: 12px; scrollbar-width: thin; }
.weather-detail-table { width: 100%; border-collapse: collapse; font-size: 10.5px; font-variant-numeric: tabular-nums; }
.weather-detail-table th, .weather-detail-table td { padding: 5px 8px; text-align: right; white-space: nowrap; }
.weather-detail-table thead th { position: sticky; top: 0; z-index: 1; color: var(--muted); background: var(--panel); font-size: 9.5px; font-weight: 800; }
.weather-detail-table tbody th { color: var(--muted); font-weight: 800; text-align: left; }
.weather-detail-table tbody tr { border-top: 1px solid color-mix(in srgb, var(--line) 55%, transparent); }
.weather-detail-table tbody tr.is-night { background: color-mix(in srgb, var(--ink) 4%, transparent); }
.weather-detail-footer { display: grid; gap: 3px; margin-top: 16px; padding-top: 10px; border-top: 1px solid var(--line); color: var(--muted); font-size: 9.5px; line-height: 1.5; }
@media (max-width: 620px) {
  .weather-detail-panel { width: 100%; max-height: calc(100dvh - 24px); }
  .weather-detail-header { padding: 16px 16px 12px; }
  .weather-detail-body { padding: 0 16px 16px; }
  .weather-detail-astro { grid-template-columns: 1fr; }
  .factor-label { flex-basis: 66px; }
}
@media (prefers-reduced-motion: reduce) {
  .weather-detail-spinner { animation: none; }
}
</style>
