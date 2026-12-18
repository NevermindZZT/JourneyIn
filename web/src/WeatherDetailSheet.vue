<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import {
  clockMinutes, cloudBarPct, currentHourStamp, dayGroups, dayTabLabel, fetchedAtLabel,
  hourlyClock, hourlyDate, hoursForDate, isNightHour, matrixHours, metricTone, moonArcPath,
  providerLabel, splitWindow, sunArcPath, temperatureRange, unavailableReason,
  weatherIcon, weatherIndexLevel, windDirectionLabel,
} from './weatherDetail.mjs'
import CloudProfileChart from './CloudProfileChart.vue'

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
  weather_code?: number
  is_day?: boolean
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
  /** 观测点海拔（米），云海判定与剖面基准线的依据。 */
  elevation_m?: number
  /** 逐时云层高度剖面：只读派生数据，不写入 Trip。 */
  cloud_profile?: {
    levels_hpa?: number[]
    hours?: Array<{
      time: string
      altitude_m?: Array<number | null>
      cover_pct?: Array<number | null>
      cloud_base_m?: number | null
      cloud_top_m?: number | null
      blh_m?: number | null
    }>
  }
  /** 周边地形落差，缺失表示高程采样失败。 */
  terrain?: Record<string, unknown> | null
}

const props = defineProps<{
  point: WeatherDetailPoint | null
  placeName?: string
  apiFetch: (path: string, options?: RequestInit) => Promise<Response>
}>()
const emit = defineEmits<{ (e: 'close'): void }>()

/** DAY_SPAN 是面板一次拉取的天数，与后端 defaultDetailDays 保持一致。 */
const DAY_SPAN = 3
/** 日月轨迹行的高度（px），与 CSS 中 .arc-cell 的高度一致。 */
const ARC_HEIGHT = 56

const detail = ref<ForecastDetail | null>(null)
const loading = ref(false)
const failure = ref('')
const expandedIndex = ref<string>('')
/** selectedDate 是当前查看的本地日期，驱动天文时刻与指数分区。 */
const selectedDate = ref('')
/** secondaryOpen 控制次要气象字段的展开，默认收起以免移动端一屏塞满。 */
const secondaryOpen = ref(false)
const matrixScrollEl = ref<HTMLElement | null>(null)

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
const providerText = computed(() => providerLabel(detail.value?.provider || ''))
const fetchedText = computed(() => fetchedAtLabel(detail.value?.fetched_at || '', detail.value?.timezone || props.point?.timezone || ''))
const reasonText = computed(() => unavailableReason(detail.value?.reason || ''))

// 多日预报下同一天会有多个同类指数，必须按日期筛选而不是按顺序取。
const indices = computed<IndexResult[]>(() =>
  (detail.value?.indices || []).filter(index => index.available && index.date === activeDate.value),
)

/* ---------------- 三日横向矩阵 ---------------- */

/** 时间轴：三天 72 个整点必须严格升序，否则日期分组会碎裂。 */
const axis = computed<HourPoint[]>(() => matrixHours(detail.value?.hours || []) as unknown as HourPoint[])
const groups = computed(() => dayGroups(detail.value?.hours || []))
/** 当前整点，用于在时间轴上高亮"现在"。 */
const nowStamp = computed(() => currentHourStamp(detail.value?.timezone || props.point?.timezone || '', new Date()))

/** 每个本地日期的天文暗黑窗口；夜间单元格底色与指数口径都依赖它。 */
const nightWindows = computed(() => {
  const map: Record<string, { dusk: string; dawn: string }> = {}
  for (const item of forecastDays.value) {
    map[item.date] = { dusk: item.astro_dusk || item.civil_dusk || '', dawn: item.astro_dawn || '' }
  }
  return map
})

function isNight(hour: HourPoint) {
  const window = nightWindows.value[hourlyDate(hour.time)]
  if (!window) return false
  return isNightHour(hourlyClock(hour.time), window.dusk, window.dawn)
}

interface Tone { kind: string; level: number }

interface CellSeed {
  text?: string
  title?: string
  icon?: string
  rotate?: number
  tone?: Tone | null
  bar?: number | null
}

type CellRender = 'icon' | 'wind' | 'chip'

interface MatrixCell {
  time: string
  text: string
  title: string
  icon: string
  rotate: number | null
  kind: string
  level: number | null
  bar: number | null
  night: boolean
  empty: boolean
  now: boolean
  dayStart: boolean
}

interface MatrixRow {
  key: string
  label: string
  unit: string
  render: CellRender
  secondary: boolean
  cells: MatrixCell[]
}

interface RowSpec {
  key: string
  label: string
  unit?: string
  render: CellRender
  secondary?: boolean
}

function buildRow(spec: RowSpec, read: (hour: HourPoint) => CellSeed): MatrixRow {
  return {
    key: spec.key,
    label: spec.label,
    unit: spec.unit || '',
    render: spec.render,
    secondary: Boolean(spec.secondary),
    cells: axis.value.map(hour => {
      const seed = read(hour)
      const rotate = Number.isFinite(seed.rotate) ? Number(seed.rotate) : null
      return {
        time: hour.time,
        text: seed.text || '',
        title: seed.title || '',
        icon: seed.icon || '',
        rotate,
        kind: seed.tone ? seed.tone.kind : '',
        level: seed.tone ? seed.tone.level : null,
        bar: seed.bar === undefined || seed.bar === null ? null : seed.bar,
        night: isNight(hour),
        empty: !seed.text && !seed.icon,
        now: hour.time === nowStamp.value,
        dayStart: hourlyClock(hour.time) === '00:00',
      }
    }),
  }
}

/** 数值指标的统一读取器：文本、色档与可选基线都由它一次算好。 */
function numeric(key: string, digits: number, suffix: string, withBar: boolean) {
  return (hour: HourPoint): CellSeed => {
    const raw = (hour as unknown as Record<string, number | undefined>)[key]
    if (!Number.isFinite(raw)) return {}
    const value = Number(raw)
    return {
      text: (digits > 0 ? value.toFixed(digits) : String(Math.round(value))) + suffix,
      tone: metricTone(key, value) as Tone | null,
      bar: withBar ? cloudBarPct(value) : null,
    }
  }
}

const rows = computed<MatrixRow[]>(() => [
  buildRow({ key: 'weather', label: '天气', render: 'icon' }, hour => ({
    icon: weatherIcon(hour.weather_code as number, hour.is_day),
    title: hour.condition || '',
  })),
  buildRow({ key: 'cloud', label: '云量', unit: '%', render: 'chip' }, numeric('cloud_cover_pct', 0, '', true)),
  buildRow({ key: 'low', label: '低云', unit: '%', render: 'chip' }, numeric('cloud_cover_low', 0, '', true)),
  buildRow({ key: 'high', label: '高云', unit: '%', render: 'chip' }, numeric('cloud_cover_high', 0, '', true)),
  buildRow({ key: 'temp', label: '气温', unit: '°C', render: 'chip' }, numeric('temp_c', 0, '', false)),
  buildRow({ key: 'humidity', label: '湿度', unit: '%', render: 'chip' }, numeric('humidity_percent', 0, '', false)),
  buildRow({ key: 'precip', label: '降水', unit: '%', render: 'chip' }, numeric('precip_prob_pct', 0, '', false)),
  buildRow({ key: 'wind', label: '风', unit: 'km/h', render: 'wind' }, hour => {
    if (!Number.isFinite(hour.wind_speed_kmh)) return {}
    const speed = Number(hour.wind_speed_kmh)
    return {
      text: String(Math.round(speed)),
      title: windDirectionLabel(hour.wind_direction_deg ?? NaN) + '风 ' + Math.round(speed) + ' km/h',
      rotate: Number.isFinite(hour.wind_direction_deg) ? Number(hour.wind_direction_deg) : NaN,
      tone: metricTone('wind_speed_kmh', speed) as Tone | null,
    }
  }),
  buildRow({ key: 'visibility', label: '能见度', unit: 'km', render: 'chip' }, numeric('visibility_km', 0, '', false)),
  buildRow({ key: 'aod', label: '气溶胶 AOD', render: 'chip' }, numeric('aod', 2, '', false)),
  buildRow({ key: 'mid', label: '中云', unit: '%', render: 'chip', secondary: true }, numeric('cloud_cover_mid', 0, '', true)),
  buildRow({ key: 'dew', label: '露点', unit: '°C', render: 'chip', secondary: true }, numeric('dew_point_c', 0, '', false)),
  buildRow({ key: 'apparent', label: '体感', unit: '°C', render: 'chip', secondary: true }, numeric('apparent_temp_c', 0, '', false)),
  buildRow({ key: 'gust', label: '阵风', unit: 'km/h', render: 'chip', secondary: true }, numeric('wind_gust_kmh', 0, '', false)),
  buildRow({ key: 'pressure', label: '气压', unit: 'hPa', render: 'chip', secondary: true }, numeric('pressure_hpa', 0, '', false)),
  buildRow({ key: 'uv', label: 'UV', render: 'chip', secondary: true }, numeric('uv_index', 1, '', false)),
  buildRow({ key: 'pm25', label: 'PM2.5', unit: 'μg/m³', render: 'chip', secondary: true }, numeric('pm25', 0, '', false)),
])

const visibleRows = computed(() => rows.value.filter(row => secondaryOpen.value || !row.secondary))
const hiddenRowCount = computed(() => rows.value.filter(row => row.secondary).length)

/**
 * 整行缺测时必须给出解释，否则一排破折号会被读成"这一行有问题"。
 * 气溶胶与 PM2.5 来自 CAMS 空气质量预报，窗口只有约 5 天。
 */
const missingNote = computed(() => {
  const empty = visibleRows.value
    .filter(row => row.cells.length > 0 && row.cells.every(cell => cell.empty))
    .map(row => row.label)
  if (empty.length === 0) return ''
  const airLabels = ['气溶胶 AOD', 'PM2.5']
  if (empty.some(label => airLabels.indexOf(label) >= 0)) {
    return '气溶胶 AOD 与 PM2.5 取自 CAMS 空气质量预报，只覆盖最近约 5 天；超出窗口的日期如实显示为缺测，临近再查更可靠。'
  }
  return empty.join('、') + ' 在所选日期内无可用数据。'
})

function astroFor(date: string) {
  return forecastDays.value.find(item => item.date === date) || null
}

function arcFor(date: string) {
  const item = astroFor(date)
  if (!item) return ''
  return sunArcPath(item as unknown as Record<string, unknown>, ARC_HEIGHT, 10)
}

function moonArcFor(date: string) {
  const item = astroFor(date)
  if (!item) return ''
  return moonArcPath(item as unknown as Record<string, unknown>, ARC_HEIGHT, 26)
}

/** 把 "HH:MM" 换算成横向百分比，用于把日升月落标记钉在对应时刻。 */
function clockPercent(clock?: string) {
  const minutes = clockMinutes(clock || '')
  if (minutes === null) return '0%'
  return ((minutes / 1440) * 100).toFixed(3) + '%'
}

function arrowStyle(rotate: number | null) {
  // 风向是"风的来向"：箭头指向上游，而不是吹向下游。
  if (rotate === null) return { opacity: '0.28' }
  return { transform: 'rotate(' + rotate + 'deg)' }
}

function focusDay(date: string) {
  selectedDate.value = date
  const scroller = matrixScrollEl.value
  if (!scroller) return
  const target = scroller.querySelector('[data-day-start="' + date + '"]') as HTMLElement | null
  if (!target) return
  const host = scroller.getBoundingClientRect()
  const rect = target.getBoundingClientRect()
  // 减去冻结行标签列的实测宽度，否则跳转后当天第一列会被标签挡住。
  const rail = scroller.querySelector('.matrix-label') as HTMLElement | null
  const offset = (rail ? rail.getBoundingClientRect().width : 86) + 12
  scroller.scrollTo({ left: scroller.scrollLeft + rect.left - host.left - offset, behavior: 'smooth' })
}

function stargazingFor(date: string) {
  return (detail.value?.indices || []).find(index => index.kind === 'stargazing' && index.date === date && index.available)
}

function stargazingScore(date: string) {
  const hit = stargazingFor(date)
  return hit ? hit.score : '—'
}

function stargazingTone(date: string) {
  const hit = stargazingFor(date)
  return hit ? indexTone(hit) : 'none'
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

function dayRange(date: string) {
  return temperatureRange(hoursForDate(detail.value?.hours || [], date))
}
</script>

<template>
  <div v-if="point" class="modal-backdrop weather-detail-backdrop" @click.self="emit('close')">
    <section class="modal-panel weather-detail-panel" role="dialog" aria-modal="true" aria-labelledby="weather-detail-title">
      <svg class="weather-icon-sprite" aria-hidden="true" focusable="false">
        <symbol id="wi-sun"><circle cx="12" cy="12" r="4" fill="currentColor"/><g stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M12 2.6v2.4M12 19v2.4M2.6 12h2.4M19 12h2.4M5.3 5.3l1.7 1.7M17 17l1.7 1.7M18.7 5.3 17 7M7 17l-1.7 1.7"/></g></symbol>
        <symbol id="wi-moon"><path d="M16 3.4a8.8 8.8 0 1 0 4.6 12.2A7 7 0 0 1 16 3.4z" fill="currentColor"/></symbol>
        <symbol id="wi-cloud"><path d="M7 18.5h9.2a3.3 3.3 0 0 0 .3-6.6 5 5 0 0 0-9.4-1.3A3.5 3.5 0 0 0 7 18.5z" fill="currentColor"/></symbol>
        <symbol id="wi-cloud-sun"><circle cx="8" cy="7.6" r="2.7" fill="currentColor"/><path d="M9 19h7.4a3 3 0 0 0 .3-6 4.4 4.4 0 0 0-8.3-1.2A3.2 3.2 0 0 0 9 19z" fill="currentColor" opacity=".72"/></symbol>
        <symbol id="wi-cloud-moon"><path d="M10 3.6a4.8 4.8 0 1 0 2.6 6.8A3.8 3.8 0 0 1 10 3.6z" fill="currentColor"/><path d="M9 19h7.4a3 3 0 0 0 .3-6 4.4 4.4 0 0 0-8.3-1.2A3.2 3.2 0 0 0 9 19z" fill="currentColor" opacity=".72"/></symbol>
        <symbol id="wi-fog"><path d="M7 15.4h9.2a3.3 3.3 0 0 0 .3-6.6 5 5 0 0 0-9.4-1.3A3.5 3.5 0 0 0 7 15.4z" fill="currentColor"/><path d="M6 19h12" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></symbol>
        <symbol id="wi-drizzle"><path d="M7 15.2h9.2a3.3 3.3 0 0 0 .3-6.6 5 5 0 0 0-9.4-1.3A3.5 3.5 0 0 0 7 15.2z" fill="currentColor"/><circle cx="9.4" cy="18.6" r="1.1" fill="currentColor"/><circle cx="14.6" cy="18.6" r="1.1" fill="currentColor"/></symbol>
        <symbol id="wi-rain"><path d="M7 15h9.2a3.3 3.3 0 0 0 .3-6.6 5 5 0 0 0-9.4-1.3A3.5 3.5 0 0 0 7 15z" fill="currentColor"/><g stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M9.6 17.4 8.5 20.2M13.1 17.4l-1.1 2.8M16.6 17.4l-1.1 2.8"/></g></symbol>
        <symbol id="wi-snow"><path d="M7 15h9.2a3.3 3.3 0 0 0 .3-6.6 5 5 0 0 0-9.4-1.3A3.5 3.5 0 0 0 7 15z" fill="currentColor"/><g stroke="currentColor" stroke-width="1.3" stroke-linecap="round"><path d="M9.4 17.4v3M8 18.2l2.8 1.5M10.8 18.2 8 19.7"/></g></symbol>
        <symbol id="wi-thunder"><path d="M7 14.8h9.2a3.3 3.3 0 0 0 .3-6.6 5 5 0 0 0-9.4-1.3A3.5 3.5 0 0 0 7 14.8z" fill="currentColor"/><path d="M13.1 16.2 10.2 20h2.1l-1 3.2 3.6-4.7h-2.2l1.4-2.3z" fill="currentColor"/></symbol>
        <symbol id="wi-wind"><path d="M12 3.2 6.4 12.4h3.4v8.4h4.4v-8.4h3.4z" fill="currentColor"/></symbol>
      </svg>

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
            @click="focusDay(item.date)"
          >
            <span class="day-tab-label">{{ dayTabLabel(item.date) }}</span>
            <span class="day-tab-hint">{{ item.polar_day ? '极昼' : item.polar_night ? '极夜' : dayRange(item.date) }}</span>
            <span class="day-tab-score" :class="'tone-' + stargazingTone(item.date)">
              <i aria-hidden="true"></i>{{ stargazingScore(item.date) }}<small>观星</small>
            </span>
          </button>
        </nav>

        <section class="hourly-matrix" aria-label="三日逐时气象矩阵">
          <div class="matrix-toolbar">
            <h3>逐时矩阵</h3>
            <span class="matrix-hint">横向滚动 · 共 {{ axis.length }} 小时</span>
            <button type="button" class="matrix-toggle" @click="secondaryOpen = !secondaryOpen">
              {{ secondaryOpen ? '收起次要字段' : '展开次要字段（' + hiddenRowCount + '）' }}
            </button>
          </div>
          <div class="matrix-card">
          <div ref="matrixScrollEl" class="matrix-scroll" role="region" tabindex="0" aria-label="三日逐时气象，可横向滚动">
            <table class="matrix-table">
              <thead>
                <tr class="matrix-days">
                  <th scope="col" class="matrix-corner">日期</th>
                  <th
                    v-for="group in groups"
                    :key="'day-' + group.date"
                    scope="colgroup"
                    :colspan="group.hours.length"
                    class="matrix-day"
                    :class="{ 'is-active': group.date === activeDate }"
                    :data-day-start="group.date"
                  >{{ dayTabLabel(group.date) }}</th>
                </tr>
                <tr class="matrix-hours">
                  <th scope="col" class="matrix-corner">时间</th>
                  <th
                    v-for="hour in axis"
                    :key="'h-' + hour.time"
                    scope="col"
                    class="matrix-hour"
                    :class="{ 'is-night': isNight(hour), 'is-now': hour.time === nowStamp }"
                  >{{ hourlyClock(hour.time).slice(0, 2) }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="row in visibleRows"
                  :key="row.key"
                  :class="['matrix-row', 'row-' + row.key, { 'is-secondary': row.secondary }]"
                >
                  <th scope="row" class="matrix-label">
                    <span class="row-text">{{ row.label }}</span>
                    <small v-if="row.unit" class="row-unit">{{ row.unit }}</small>
                  </th>
                  <td
                    v-for="cell in row.cells"
                    :key="row.key + cell.time"
                    class="matrix-cell"
                    :class="{
                      'is-night': cell.night,
                      'is-empty': cell.empty,
                      'is-now': cell.now,
                      'is-day-start': cell.dayStart,
                    }"
                  >
                    <span v-if="row.render === 'icon'" class="cell-icon" :title="cell.title" :aria-label="cell.title || '天气'">
                      <svg class="wi" viewBox="0 0 24 24" aria-hidden="true"><use :href="'#wi-' + (cell.icon || 'cloud')" /></svg>
                    </span>
                    <span v-else-if="row.render === 'wind'" class="cell-wind" :title="cell.title">
                      <svg class="wi wind-arrow" viewBox="0 0 24 24" aria-hidden="true" :style="arrowStyle(cell.rotate)"><use href="#wi-wind" /></svg>
                      <span class="cell-text">{{ cell.text }}</span>
                    </span>
                    <span
                      v-else
                      class="chip"
                      :data-kind="cell.kind || null"
                      :data-level="cell.level === null ? null : cell.level"
                    >
                      <span class="chip-text">{{ cell.text }}</span>
                      <i v-if="cell.bar !== null" class="chip-bar" :style="{ width: cell.bar + '%' }"></i>
                    </span>
                  </td>
                </tr>
              </tbody>
              <tfoot>
                <tr class="matrix-row row-arc">
                  <th scope="row" class="matrix-label">
                    <span class="row-text">日月</span>
                  </th>
                  <td v-for="group in groups" :key="'arc-' + group.date" :colspan="group.hours.length" class="arc-cell">
                    <template v-if="astroFor(group.date)">
                      <svg class="arc-svg" :viewBox="'0 0 1440 ' + ARC_HEIGHT" preserveAspectRatio="none" aria-hidden="true">
                        <line x1="0" :y1="ARC_HEIGHT - 10" x2="1440" :y2="ARC_HEIGHT - 10" class="arc-base" vector-effect="non-scaling-stroke" />
                        <path v-if="moonArcFor(group.date)" :d="moonArcFor(group.date)" class="arc-moon-line" vector-effect="non-scaling-stroke" />
                        <path v-if="arcFor(group.date)" :d="arcFor(group.date)" class="arc-sun" vector-effect="non-scaling-stroke" />
                      </svg>
                      <span v-if="astroFor(group.date)?.sunrise" class="arc-tag arc-rise" :style="{ left: clockPercent(astroFor(group.date)?.sunrise) }">↑{{ astroFor(group.date)?.sunrise }}</span>
                      <span v-if="astroFor(group.date)?.sunset" class="arc-tag arc-set" :style="{ left: clockPercent(astroFor(group.date)?.sunset) }">↓{{ astroFor(group.date)?.sunset }}</span>
                      <span v-if="astroFor(group.date)?.moon_rise" class="arc-moon" :style="{ left: clockPercent(astroFor(group.date)?.moon_rise) }">☾{{ astroFor(group.date)?.moon_rise }}</span>
                      <span v-if="astroFor(group.date)?.moon_set" class="arc-moon" :style="{ left: clockPercent(astroFor(group.date)?.moon_set) }">☾{{ astroFor(group.date)?.moon_set }}</span>
                    </template>
                  </td>
                </tr>
              </tfoot>
            </table>
          </div>
          </div>
          <p class="matrix-legend">
            <span class="legend-item"><i class="legend-chip"></i>色深表示量级，不代表好坏</span>
            <span class="legend-item"><i class="legend-night"></i>天文暗夜</span>
            <span class="legend-item"><i class="legend-now"></i>当前整点</span>
            <span class="legend-item">云量各层为独立覆盖率，不可相加；风向箭头指向风的来向</span>
          </p>
          <p v-if="missingNote" class="matrix-note">{{ missingNote }}</p>
        </section>

        <CloudProfileChart
          :profile="detail?.cloud_profile || null"
          :elevation-m="detail?.elevation_m"
          :terrain="detail?.terrain || null"
          :current-time="nowStamp"
        />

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

        <footer class="weather-detail-footer">
          <span v-if="detail?.attribution">数据来源 {{ detail.attribution }}</span>
          <span>逐时气象为模式格点预报，非观测实况；山区与沿海存在局部偏差。</span>
        </footer>
      </div>
    </section>
  </div>
</template>

<style scoped>
.weather-icon-sprite { position: absolute; width: 0; height: 0; overflow: hidden; }
/* 与全局 .modal-backdrop / .modal-panel 相同：遮罩留出安全区，面板最大高度必须扣除安全区，
   否则在 PWA 沉浸式状态下，居中撑满的面板会向上下溢出，顶进状态栏。 */
.weather-detail-backdrop {
  --weather-pad-y-top: max(16px, var(--safe-top));
  --weather-pad-y-bottom: max(16px, var(--safe-bottom));
  padding: var(--weather-pad-y-top) max(12px, var(--safe-right)) var(--weather-pad-y-bottom) max(12px, var(--safe-left));
}
.weather-detail-panel {
  width: min(920px, calc(100vw - max(12px, var(--safe-left)) - max(12px, var(--safe-right))));
  max-height: min(880px, calc(100dvh - var(--weather-pad-y-top) - var(--weather-pad-y-bottom)));
  display: flex; flex-direction: column; overflow: hidden; padding: 0;
}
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
/* 多日快速跳转：横向滚动，保证窄屏可用且触控目标 >= 44px。 */
.weather-day-tabs { display: flex; gap: 6px; margin: 12px 0 2px; padding-bottom: 2px; overflow-x: auto; scrollbar-width: none; }
.weather-day-tabs::-webkit-scrollbar { display: none; }
.weather-day-tab { display: grid; min-width: 118px; min-height: 44px; flex: 0 0 auto; gap: 1px; align-content: center; padding: 5px 11px; border: 1px solid var(--line); border-radius: 11px; color: var(--muted); background: var(--surface); text-align: left; cursor: pointer; transition: border-color .15s ease, background .15s ease; }
.weather-day-tab:hover, .weather-day-tab:focus-visible { border-color: color-mix(in srgb, var(--p) 55%, var(--line)); }
.weather-day-tab.active { border-color: var(--p); color: var(--md-on-primary); background: var(--p); }
.day-tab-label { font-size: 11px; font-weight: 850; white-space: nowrap; }
.day-tab-hint { font-size: 9px; font-variant-numeric: tabular-nums; opacity: .78; white-space: nowrap; }
.day-tab-score { display: inline-flex; align-items: center; gap: 4px; font-size: 11px; font-weight: 900; font-variant-numeric: tabular-nums; }
.day-tab-score i { width: 6px; height: 6px; border-radius: 50%; background: var(--muted); }
.day-tab-score small { font-size: 8.5px; font-weight: 700; opacity: .7; }
.day-tab-score.tone-good i { background: var(--md-success); }
.day-tab-score.tone-fair i { background: var(--md-warning); }
.day-tab-score.tone-poor i { background: var(--md-error); }

/* ---------------- 三日逐时矩阵 ---------------- */
.hourly-matrix { margin-top: 16px; }
.matrix-toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.matrix-toolbar h3 { margin: 0; font-size: 12.5px; font-weight: 850; letter-spacing: -.01em; }
.matrix-hint { color: var(--muted); font-size: 9.5px; }
/* 次要字段开关也是触控目标，强制 44px 命中区。 */
.matrix-toggle { min-height: 44px; margin-left: auto; padding: 0 14px; border: 1px solid var(--line); border-radius: 999px; color: var(--muted); background: var(--surface); font-size: 10.5px; font-weight: 800; cursor: pointer; }
.matrix-toggle:hover, .matrix-toggle:focus-visible { border-color: color-mix(in srgb, var(--p) 55%, var(--line)); color: var(--ink); }
/* 内边距必须留在卡片上，而不是滚动容器里。
   滚动容器一旦有左内边距，粘性行标签只能贴到内边距的内沿，
   两者之间会留一条缝，横向滚动时数据列会从缝里露出半截。 */
.matrix-card {
  margin-top: 8px;
  padding: 8px 10px 4px;
  border: 1px solid color-mix(in srgb, var(--line) 55%, transparent);
  border-radius: 16px;
  background: color-mix(in srgb, var(--panel) 62%, transparent);
}
.matrix-scroll {
  overflow-x: auto;
  overscroll-behavior-x: contain;
  scrollbar-width: thin;
  scrollbar-color: color-mix(in srgb, var(--ink) 26%, transparent) transparent;
}
.matrix-scroll::-webkit-scrollbar { height: 8px; }
.matrix-scroll::-webkit-scrollbar-track { background: transparent; }
.matrix-scroll::-webkit-scrollbar-thumb { border: 2px solid transparent; border-radius: 8px; background: color-mix(in srgb, var(--ink) 24%, transparent); background-clip: padding-box; }
.matrix-scroll:focus-visible { outline: 2px solid color-mix(in srgb, var(--p) 60%, transparent); outline-offset: 2px; }
.matrix-table { --hour-col: 36px; --rail: 84px; border-collapse: separate; border-spacing: 0; font-variant-numeric: tabular-nums; }
.matrix-table th, .matrix-table td { padding: 0; }

/* 左侧行标签是一根独立侧轨：不透明底色 + 左侧色条 + 柔和投影，
   横向滚动时右侧内容从投影下滑过，视觉上不会和标签糊在一起。 */
.matrix-corner, .matrix-label {
  position: sticky;
  left: 0;
  z-index: 3;
  width: var(--rail);
  min-width: var(--rail);
  background: color-mix(in srgb, var(--panel) 78%, var(--surface));
  box-shadow: 12px 0 16px -16px rgba(0, 0, 0, .7);
}
.matrix-corner { padding: 2px 8px 6px; color: var(--muted); font-size: 9px; font-weight: 850; letter-spacing: .06em; text-align: center; vertical-align: bottom; }
.matrix-label {
  padding: 0 8px;
  color: var(--ink);
  font-size: 11px;
  font-weight: 750;
  text-align: center;
  vertical-align: middle;
  white-space: nowrap;
  border-top: 1px solid color-mix(in srgb, var(--line) 34%, transparent);
}
.row-text { overflow: hidden; text-overflow: ellipsis; }
.row-unit { margin-left: 5px; color: var(--muted); font-size: 9px; font-weight: 650; opacity: .8; }

/* 表头两条：日期带 + 小时带，共用一块略深的底色，和内容区分开。 */
.matrix-days th, .matrix-hours th { background: color-mix(in srgb, var(--ink) 6%, var(--surface)); }
.matrix-day { padding: 8px 10px 7px; color: var(--muted); font-size: 10.5px; font-weight: 850; letter-spacing: .02em; text-align: left; white-space: nowrap; border-bottom: 1px solid color-mix(in srgb, var(--line) 30%, transparent); }
.matrix-day.is-active { color: var(--p); }
.matrix-day + .matrix-day { border-left: 1px solid color-mix(in srgb, var(--line) 60%, transparent); }
.matrix-hour { width: var(--hour-col); min-width: var(--hour-col); padding: 3px 0 7px; color: var(--muted); font-size: 10px; font-weight: 750; text-align: center; border-bottom: 1px solid var(--line); }
.matrix-hour.is-night { color: color-mix(in srgb, var(--ink) 52%, transparent); }
.matrix-hour.is-now { color: var(--p); box-shadow: inset 0 -2px 0 var(--p); }

/* 单元格只负责留缝，色块是里面的圆角瓷砖——贴边的色块会连成一堵墙。 */
.matrix-cell { width: var(--hour-col); min-width: var(--hour-col); height: 36px; padding: 3px 2.5px; text-align: center; }
.matrix-cell.is-day-start { border-left: 1px solid color-mix(in srgb, var(--line) 55%, transparent); }
.matrix-cell.is-night { background: color-mix(in srgb, #4a5aa0 11%, transparent); }
.matrix-cell.is-now { background: color-mix(in srgb, var(--p) 13%, transparent); }

.chip {
  position: relative;
  display: flex;
  height: 30px;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border-radius: 8px;
  color: var(--ink);
  background: color-mix(in srgb, var(--tone, var(--ink)) 13%, transparent);
  transition: background .12s ease;
}
/* 三套色阶：thermal 表示冷暖，density 表示量级，quality 表示大气通透度（越大越差）。 */
.chip[data-kind='thermal'][data-level='0'] { --tone: #5b86cf; }
.chip[data-kind='thermal'][data-level='1'] { --tone: #4f9ed6; }
.chip[data-kind='thermal'][data-level='2'] { --tone: #3fb4a2; }
.chip[data-kind='thermal'][data-level='3'] { --tone: #e3a44a; }
.chip[data-kind='thermal'][data-level='4'] { --tone: #e06950; }
.chip[data-kind='density'][data-level='0'] { --tone: #8ea3c4; }
.chip[data-kind='density'][data-level='1'] { --tone: #7d93b9; }
.chip[data-kind='density'][data-level='2'] { --tone: #6a83ae; }
.chip[data-kind='density'][data-level='3'] { --tone: #5570a2; }
.chip[data-kind='density'][data-level='4'] { --tone: #455e94; }
.chip[data-kind='quality'][data-level='0'] { --tone: #45b891; }
.chip[data-kind='quality'][data-level='1'] { --tone: #74bd64; }
.chip[data-kind='quality'][data-level='2'] { --tone: #d9ad46; }
.chip[data-kind='quality'][data-level='3'] { --tone: #e1924a; }
.chip[data-kind='quality'][data-level='4'] { --tone: #df5f52; }
.chip[data-level='1'] { background: color-mix(in srgb, var(--tone, var(--ink)) 20%, transparent); }
.chip[data-level='2'] { background: color-mix(in srgb, var(--tone, var(--ink)) 28%, transparent); }
.chip[data-level='3'] { background: color-mix(in srgb, var(--tone, var(--ink)) 37%, transparent); }
.chip[data-level='4'] { background: color-mix(in srgb, var(--tone, var(--ink)) 46%, transparent); }
.chip-text { font-size: 11px; font-weight: 700; letter-spacing: -.01em; }
/* 深色底会把半透明色块整体压暗，同一套比例下辨识度明显低于浅色主题。
   这里只调整混合比例，不改色相，保证两套主题的语义一致。 */
:root[data-theme='dark'] .chip { background: color-mix(in srgb, var(--tone, var(--ink)) 25%, transparent); }
:root[data-theme='dark'] .chip[data-level='1'] { background: color-mix(in srgb, var(--tone, var(--ink)) 34%, transparent); }
:root[data-theme='dark'] .chip[data-level='2'] { background: color-mix(in srgb, var(--tone, var(--ink)) 44%, transparent); }
:root[data-theme='dark'] .chip[data-level='3'] { background: color-mix(in srgb, var(--tone, var(--ink)) 55%, transparent); }
:root[data-theme='dark'] .chip[data-level='4'] { background: color-mix(in srgb, var(--tone, var(--ink)) 66%, transparent); }
:root[data-theme='dark'] .matrix-cell.is-night { background: color-mix(in srgb, #4a5aa0 15%, transparent); }
/* 云量基线：宽度等于覆盖率，弥补纯色块在小数值区间难以分辨的问题。 */
.chip-bar { position: absolute; bottom: 4px; left: 6px; height: 2px; border-radius: 2px; background: currentColor; opacity: .45; }
.matrix-cell.is-empty .chip { background: transparent; }
.matrix-cell.is-empty .chip-text::after { content: '—'; color: var(--muted); font-weight: 650; opacity: .5; }
.cell-icon { display: flex; height: 30px; align-items: center; justify-content: center; }
.wi { width: 19px; height: 19px; color: var(--ink); }
.cell-icon .wi { opacity: .9; }
.cell-wind { display: grid; height: 30px; place-content: center; gap: 2px; }
.wind-arrow { width: 12px; height: 12px; margin: 0 auto; color: var(--p); transform-origin: 50% 50%; }
.cell-text { color: var(--ink); font-size: 9.5px; font-weight: 700; line-height: 1; }

/* 日月升落：一天一格，横轴是 0..1440 分钟，因此曲线随日宽自动伸缩。 */
.arc-cell { position: relative; height: 56px; border-left: 1px solid color-mix(in srgb, var(--line) 60%, transparent); overflow: hidden; }
.arc-svg { position: absolute; inset: 0; width: 100%; height: 100%; }
.arc-base { stroke: color-mix(in srgb, var(--line) 78%, transparent); stroke-width: 1; }
.arc-sun { fill: none; stroke: #e0a53f; stroke-width: 1.8; stroke-linecap: round; }
.arc-moon-line { fill: none; stroke: color-mix(in srgb, var(--ink) 46%, transparent); stroke-width: 1.4; stroke-linecap: round; stroke-dasharray: 4 3; }
.arc-tag { position: absolute; bottom: 3px; transform: translateX(-50%); color: var(--muted); font-size: 8.5px; font-weight: 700; white-space: nowrap; }
.arc-rise, .arc-set { color: #d99a34; }
.arc-moon { position: absolute; top: 3px; transform: translateX(-50%); color: color-mix(in srgb, var(--ink) 55%, transparent); font-size: 8.5px; font-weight: 650; white-space: nowrap; }

.row-arc .matrix-label { border-top: 1px solid color-mix(in srgb, var(--line) 55%, transparent); }

.matrix-legend { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; margin: 8px 0 0; color: var(--muted); font-size: 9px; line-height: 1.5; }
.legend-item { display: inline-flex; align-items: center; gap: 4px; }
.legend-item i { display: inline-block; width: 9px; height: 9px; border-radius: 3px; }
.legend-chip { background: linear-gradient(135deg, #8ea3c4, #455e94); }
.legend-night { background: color-mix(in srgb, #4a5aa0 34%, transparent); }
.legend-now { background: color-mix(in srgb, var(--p) 40%, transparent); }
.matrix-note { margin: 6px 0 0; color: var(--md-warning); font-size: 9.5px; line-height: 1.5; }

.weather-detail-astro { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 6px 14px; margin: 18px 0 4px; padding: 12px 14px; border: 1px solid var(--line); border-radius: 14px; background: var(--md-surface-container-low); }
.astro-row { display: flex; min-width: 0; align-items: baseline; justify-content: space-between; gap: 8px; font-size: 11px; }
.astro-label { flex: 0 0 auto; color: var(--muted); }
.astro-row strong { overflow: hidden; color: var(--ink); font-size: 11.5px; font-variant-numeric: tabular-nums; text-overflow: ellipsis; white-space: nowrap; }
.astro-row strong small { color: var(--muted); font-size: 9.5px; font-weight: 700; }
.astro-golden { color: #b8741a !important; }
.astro-blue { color: #2f6fa8 !important; }
.astro-polar { grid-column: 1 / -1; }
.weather-detail-indices { margin-top: 14px; }
.weather-detail-indices h3 { margin: 0 0 8px; font-size: 12.5px; font-weight: 850; letter-spacing: -.01em; }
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
.weather-detail-footer { display: grid; gap: 3px; margin-top: 16px; padding-top: 10px; border-top: 1px solid var(--line); color: var(--muted); font-size: 9.5px; line-height: 1.5; }
@media (max-width: 620px) {
  .weather-detail-panel { width: calc(100vw - max(12px, var(--safe-left)) - max(12px, var(--safe-right))); }
  .weather-detail-header { padding: 16px 16px 12px; }
  .weather-detail-body { padding: 0 12px 16px; }
  .weather-detail-astro { grid-template-columns: 1fr; }
  .matrix-table { --hour-col: 34px; --rail: 76px; }
  .matrix-card { padding: 6px 6px 2px; }
  .matrix-label { padding: 0 5px; font-size: 10.5px; }
  .chip-text { font-size: 9.5px; }
  .factor-label { flex-basis: 66px; }
}
@media (prefers-reduced-motion: reduce) {
  .weather-detail-spinner { animation: none; }
  .matrix-scroll { scroll-behavior: auto; }
}
</style>
