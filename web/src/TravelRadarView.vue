<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { daySummary, dayTabLabel, relativeDayLabel, unavailableReason } from './weatherDetail.mjs'

export interface EvaluationItem {
  id: string; monitor_id: string; window_start: string; window_end: string; score: number
  level: 'strongly_recommended' | 'acceptable' | 'waiting'
  details: {
    summary?: string
    moon_phase_name?: string
    moon_illumination?: number
    galactic_hours?: number
    holiday_name?: string
    leave_days_required?: number
    weather_condition?: string
    cloud_cover_avg?: number
    rain_prob_avg?: number
    visibility_km?: number
    aod?: number
    seeing?: number
    transparency?: number
    night_cloud_low?: number
    night_cloud_mid?: number
    night_cloud_high?: number
    night_hours?: number
    sunrise?: string
    sunset?: string
    golden_evening?: string
    blue_evening?: string
    moon_rise?: string
    moon_set?: string
    galactic_window?: string
    glow_evening_score?: number
    glow_evening_probability?: number
    glow_morning_score?: number
    glow_morning_probability?: number
    scores?: { astro_score?: number; weather_score?: number; calendar_score?: number; budget_score?: number }
  }
}
export interface MonitorItem {
  id: string; title: string; place_name: string; lat: number; lng: number; crs: string
  criteria: { months?: number[]; stargazing_mode?: boolean; glow_mode?: boolean; max_leave_days?: number; max_cloud_cover?: number; max_rain_prob?: number; min_duration_days?: number; max_duration_days?: number }
  origin_city?: string; max_budget?: number; enabled: boolean; latest_evaluation?: EvaluationItem
}
const props = defineProps<{ apiFetch: (path: string, options?: RequestInit) => Promise<Response> }>()
const emit = defineEmits<{
  (e: 'newMonitor'): void
  (e: 'editMonitor', item: MonitorItem): void
  (e: 'openTrip', tripID: string): void
  (e: 'monitorsUpdated', items: MonitorItem[]): void
  (e: 'visibleMonitorsChanged', monitorIDs: string[]): void
  (e: 'monitorSelected', monitorID: string | null): void
  (e: 'windowSelected', value: { monitorID: string; evaluation: EvaluationItem | null }): void
  (e: 'weatherDetailRequested', value: { monitor: MonitorItem; date: string }): void
  (e: 'sheetDragStart', event: PointerEvent): void
  (e: 'sheetHeaderClick', event: MouseEvent): void
}>()

const monitors = ref<MonitorItem[]>([])
const loading = ref(false)
const loadError = ref('')
const filterTab = ref<'all' | 'recommended' | 'watching'>('all')
const selectedMonitorID = ref<string | null>(null)
const evaluationsByMonitor = ref<Record<string, EvaluationItem[]>>({})
const selectedEvaluationID = ref<string | null>(null)
const convertingID = ref<string | null>(null)
const evaluatingID = ref<string | null>(null)
const deletingID = ref<string | null>(null)
const toastMsg = ref('')

/**
 * 最近 3 天天气与"未来出行窗口"是两件事：
 * 窗口回答"什么时候值得去"，最近 3 天回答"现在去会遇上什么"。
 * 后者的数据来自逐时详情端点，按监控点缓存，避免来回切换时反复请求。
 */
interface NearTermDay { date: string; tempMin: number | null; tempMax: number | null; cloud: number | null; precip: number | null; condition: string; hours: number }
interface NearTermState { loading: boolean; error: string; reason: string; today: string; days: NearTermDay[] }
const nearTerm = ref<Record<string, NearTermState>>({})

const selectedMonitor = computed(() => monitors.value.find(item => item.id === selectedMonitorID.value) || null)
const selectedEvaluations = computed(() => [...(evaluationsByMonitor.value[selectedMonitorID.value || ''] || [])].sort((a, b) => a.window_start.localeCompare(b.window_start)))
const selectedEvaluation = computed(() => {
  const list = evaluationsByMonitor.value[selectedMonitorID.value || ''] || []
  return list.find(item => item.id === selectedEvaluationID.value) || selectedMonitor.value?.latest_evaluation || list.slice().sort((a, b) => b.score - a.score)[0] || null
})
const currentNearTerm = computed<NearTermState | null>(() => nearTerm.value[selectedMonitorID.value || ''] || null)
const nearTermHint = computed(() => (currentNearTerm.value?.days?.length ? '点击卡片查看逐时' : ''))
const recommendedCount = computed(() => monitors.value.filter(item => item.latest_evaluation?.level === 'strongly_recommended').length)
const watchingCount = computed(() => monitors.value.length - recommendedCount.value)
const filteredMonitors = computed(() => {
  let items = monitors.value.slice()
  if (filterTab.value === 'recommended') items = items.filter(item => item.latest_evaluation?.level === 'strongly_recommended')
  if (filterTab.value === 'watching') items = items.filter(item => item.latest_evaluation?.level !== 'strongly_recommended')
  return items.slice().sort((a, b) => {
    const scoreA = a.latest_evaluation?.score ?? -1
    const scoreB = b.latest_evaluation?.score ?? -1
    if (scoreA !== scoreB) return scoreB - scoreA
    return (a.latest_evaluation?.window_start || '9999').localeCompare(b.latest_evaluation?.window_start || '9999')
  })
})

const radarSummary = ref<{ total_monitors: number; recommended_count: number; top_opportunity?: any; top_place_name?: string; last_evaluated_at?: string; is_evaluating?: boolean } | null>(null)

async function loadSummary() {
  try {
    const res = await props.apiFetch('/api/v1/monitors/radar-summary')
    if (res.ok) {
      radarSummary.value = await res.json()
    }
  } catch { /* best effort */ }
}

function formatSyncTime(isoTime?: string) {
  if (!isoTime) return ''
  try {
    const d = new Date(isoTime)
    const now = new Date()
    const diffMs = now.getTime() - d.getTime()
    const diffMin = Math.floor(diffMs / 60000)
    if (diffMin < 2) return '刚刚'
    if (diffMin < 60) return diffMin + '分钟前'
    const hours = Math.floor(diffMin / 60)
    if (hours < 24) return hours + '小时前'
    return (d.getMonth() + 1) + '/' + d.getDate()
  } catch {
    return ''
  }
}

watch(filteredMonitors, items => emit('visibleMonitorsChanged', items.map(item => item.id)), { immediate: true })
onMounted(() => {
  void loadMonitors()
  void loadSummary()
})
async function loadMonitors() {
  loading.value = true; loadError.value = ''
  try {
    const res = await props.apiFetch('/api/v1/monitors')
    if (!res.ok) throw new Error('无法读取景点监控列表')
    const payload = await res.json() as MonitorItem[]
    monitors.value = Array.isArray(payload) ? payload : []
    emit('monitorsUpdated', monitors.value)
    void loadSummary()
    if (selectedMonitorID.value && !monitors.value.some(item => item.id === selectedMonitorID.value)) await returnToList()
  } catch (err) { loadError.value = err instanceof Error ? err.message : '读取监控列表失败' }
  finally { loading.value = false }
}
async function loadEvaluations(monitorID: string, force = false) {
  if (!force && evaluationsByMonitor.value[monitorID]) return evaluationsByMonitor.value[monitorID]
  try {
    const res = await props.apiFetch('/api/v1/monitors/' + encodeURIComponent(monitorID) + '/evaluations?limit=100')
    if (!res.ok) throw new Error('无法读取未来机会窗口')
    const payload = await res.json() as EvaluationItem[]
    const items = Array.isArray(payload) ? payload : []
    evaluationsByMonitor.value = { ...evaluationsByMonitor.value, [monitorID]: items }
    return items
  } catch (err) { loadError.value = err instanceof Error ? err.message : '读取机会窗口失败'; return [] }
}
async function loadNearTerm(monitorID: string, force = false) {
  if (!monitorID) return
  const existing = nearTerm.value[monitorID]
  if (!force && existing && (existing.loading || existing.days.length > 0)) return
  nearTerm.value = { ...nearTerm.value, [monitorID]: { loading: true, error: '', reason: '', today: '', days: [] } }
  try {
    const res = await props.apiFetch('/api/v1/monitors/' + encodeURIComponent(monitorID) + '/weather-detail?days=3&timezone=' + encodeURIComponent('Asia/Shanghai'))
    if (!res.ok) throw new Error('最近三天天气获取失败（' + res.status + '）')
    const data = await res.json() as {
      available?: boolean; reason?: string; local_date?: string
      days?: Array<{ date: string }>; hours?: Array<Record<string, unknown>>
    }
    const list = (data.days || [])
      .map(day => daySummary(data.hours || [], day.date) as NearTermDay | null)
      .filter((item): item is NearTermDay => Boolean(item))
    nearTerm.value = {
      ...nearTerm.value,
      [monitorID]: {
        loading: false,
        error: '',
        reason: data.reason || '',
        today: data.local_date || (list[0] ? list[0].date : ''),
        days: data.available === false ? [] : list,
      },
    }
  } catch (err) {
    nearTerm.value = { ...nearTerm.value, [monitorID]: { loading: false, error: err instanceof Error ? err.message : '最近三天天气获取失败', reason: '', today: '', days: [] } }
  }
}

async function refreshMonitor(targetID?: string) {
  const idToRefresh = targetID || selectedMonitorID.value
  if (idToRefresh) {
    const next = { ...evaluationsByMonitor.value }
    delete next[idToRefresh]
    evaluationsByMonitor.value = next
  }
  await loadMonitors()
  if (idToRefresh && selectedMonitorID.value === idToRefresh) {
    const freshEvals = await loadEvaluations(idToRefresh, true)
    const currentMon = monitors.value.find(item => item.id === idToRefresh)
    selectedEvaluationID.value = currentMon?.latest_evaluation?.id || (freshEvals[0]?.id ?? null)
    emit('windowSelected', { monitorID: idToRefresh, evaluation: selectedEvaluation.value })
  }
}
async function openMonitorDetails(monitorID: string) {
  const item = monitors.value.find(candidate => candidate.id === monitorID)
  if (!item) return
  selectedMonitorID.value = monitorID
  selectedEvaluationID.value = item.latest_evaluation?.id || null
  loadError.value = ''
  emit('monitorSelected', monitorID)
  void loadNearTerm(monitorID)
  const items = await loadEvaluations(monitorID)
  if (selectedMonitorID.value !== monitorID) return
  if (!selectedEvaluationID.value && items.length) selectedEvaluationID.value = items.slice().sort((a, b) => b.score - a.score)[0]?.id || null
  emit('windowSelected', { monitorID, evaluation: selectedEvaluation.value })
}
function selectMonitorFromMap(monitorID: string) { void openMonitorDetails(monitorID) }
async function returnToList() {
  selectedMonitorID.value = null; selectedEvaluationID.value = null; loadError.value = ''
  emit('monitorSelected', null); emit('windowSelected', { monitorID: '', evaluation: null })
}
function selectEvaluation(evaluation: EvaluationItem) {
  selectedEvaluationID.value = evaluation.id
  if (selectedMonitorID.value) emit('windowSelected', { monitorID: selectedMonitorID.value, evaluation })
}
function formatMonths(months?: number[]) {
  if (!months?.length || months.length === 12) return '全年适游'
  return months.slice().sort((a,b)=>a-b).map(month => month + '月').join('、')
}
function formatLeaveDays(days?: number) { return days == null || days <= 0 ? '免请假' : '最多请' + days + '天' }
function levelLabel(level?: EvaluationItem['level']) {
  if (level === 'strongly_recommended') return '强烈推荐'
  if (level === 'acceptable') return '备选时机'
  if (level === 'waiting') return '待观察'
  return '等待评估'
}
// calendarLabel 说明这个窗口的假期来源。
// 没有节假日名不等于"周末"：也可能是请了年假的工作日窗口，必须分开说。
function calendarLabel(item: EvaluationItem | null) {
  if (!item) return '—'
  if (item.details.holiday_name) return item.details.holiday_name
  return (item.details.leave_days_required ?? 0) === 0 ? '周末连休' : '需请假窗口'
}
function levelClass(level?: EvaluationItem['level']) { return level === 'strongly_recommended' ? 'strongly_recommended' : level === 'acceptable' ? 'acceptable' : 'waiting' }

// percentText 把浮点百分比收敛成整数展示。
// 后端夜间云量是分层加权结果（如 6.380000000000001），直接插值会污染界面。
function percentText(value?: number | null) {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  return Math.round(value) + '%'
}

// DETAIL_FORECAST_DAYS 与后端逐时详情窗口一致（Open-Meteo 16 天）。
const DETAIL_FORECAST_DAYS = 16

// forecastableWindow 判断某个候选窗口的起始日是否还在逐时预报期内。
// 雷达看的是 45 天视野，其中大部分日子逐时数据根本尚不存在；
// 若不做区分，用户点进去只会看到"超出预报窗口"，是一个纯死路。
function forecastableWindow(date?: string): boolean {
  if (!date || !/^\d{4}-\d{2}-\d{2}$/.test(date)) return false
  const today = new Date()
  const todayKey = today.getFullYear() + '-' + String(today.getMonth() + 1).padStart(2, '0') + '-' + String(today.getDate()).padStart(2, '0')
  const diffDays = Math.round((Date.parse(date + 'T00:00:00Z') - Date.parse(todayKey + 'T00:00:00Z')) / 86400000)
  return diffDays >= 0 && diffDays < DETAIL_FORECAST_DAYS
}

// requestWeatherDetail 把"逐时气象"入口交给 App.vue 统一打开详情面板。
// 雷达自身不持有天气详情状态，避免两处面板互相打架。
function requestWeatherDetail(monitor: MonitorItem | null, date?: string) {
  if (!monitor) return
  const target = date || monitor.latest_evaluation?.window_start || ''
  if (!forecastableWindow(target)) return
  emit('weatherDetailRequested', { monitor, date: target })
}
function showToast(message: string) { toastMsg.value = message; window.setTimeout(() => { if (toastMsg.value === message) toastMsg.value = '' }, 3200) }
async function triggerEvaluate(item: MonitorItem) {
  evaluatingID.value = item.id; loadError.value = ''
  try {
    const res = await props.apiFetch('/api/v1/monitors/' + encodeURIComponent(item.id) + '/evaluate', { method: 'POST' })
    if (!res.ok) throw new Error('重新评估失败')
    const data = await res.json() as { evaluations?: EvaluationItem[] }
    if (data.evaluations) evaluationsByMonitor.value = { ...evaluationsByMonitor.value, [item.id]: data.evaluations }
    await refreshMonitor(item.id); showToast('时机评估已更新')
  } catch (err) { loadError.value = err instanceof Error ? err.message : '重新评估失败' }
  finally { evaluatingID.value = null }
}
async function deleteMonitor(item: MonitorItem) {
  if (!window.confirm('确认删除对「' + item.place_name + '」的景点监控吗？')) return
  deletingID.value = item.id
  try {
    const res = await props.apiFetch('/api/v1/monitors/' + encodeURIComponent(item.id), { method: 'DELETE' })
    if (!res.ok) throw new Error('删除监控失败')
    if (selectedMonitorID.value === item.id) await returnToList()
    const next = { ...evaluationsByMonitor.value }; delete next[item.id]; evaluationsByMonitor.value = next
    await loadMonitors(); showToast('监控已删除')
  } catch (err) { loadError.value = err instanceof Error ? err.message : '删除监控失败' }
  finally { deletingID.value = null }
}
async function convertToTrip(item: MonitorItem, evaluation: EvaluationItem | null) {
  if (!evaluation) return
  convertingID.value = item.id; loadError.value = ''
  try {
    const res = await props.apiFetch('/api/v1/monitors/' + encodeURIComponent(item.id) + '/convert-trip', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ window_start: evaluation.window_start, window_end: evaluation.window_end }),
    })
    if (!res.ok) { const payload = await res.json() as { error?: { message?: string } }; throw new Error(payload.error?.message || '转换行程失败') }
    const data = await res.json() as { trip_id?: string }
    if (data.trip_id) { showToast('已生成行程草稿，正在打开…'); emit('openTrip', data.trip_id) }
  } catch (err) { loadError.value = err instanceof Error ? err.message : '创建行程草稿失败' }
  finally { convertingID.value = null }
}
function onHeaderPointerDown(event: PointerEvent) {
  if ((event.target as HTMLElement | null)?.closest('button, a, input, select, textarea, [role="button"]')) return
  emit('sheetDragStart', event)
}

function onHeaderClick(event: MouseEvent) {
  if ((event.target as HTMLElement | null)?.closest('button, a, input, select, textarea, [role="button"]')) return
  emit('sheetHeaderClick', event)
}

defineExpose({ loadMonitors, refreshMonitor, selectMonitorFromMap, returnToList })
</script>

<template>
  <div class="travel-radar-view is-panel">
    <header class="radar-panel-header" @pointerdown="onHeaderPointerDown" @click="onHeaderClick">
      <div class="radar-panel-heading">
        <button v-if="selectedMonitor" type="button" class="radar-detail-back" aria-label="返回监控列表" @click="returnToList">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/><path d="M9 12h12"/></svg>
        </button>
        <div class="radar-panel-heading-copy">
          <span class="eyebrow">TRAVEL OPPORTUNITY RADAR</span>
          <h2>{{ selectedMonitor?.place_name || '旅行时机雷达' }}</h2>
          <p v-if="selectedMonitor">{{ selectedMonitor.title }}</p>
          <p v-else>监控 {{ monitors.length }} 个心愿景点 · {{ recommendedCount }} 个强烈推荐</p>
        </div>
      </div>
      <button v-if="!selectedMonitor" type="button" class="radar-add-button" aria-label="添加心愿景点监控" @click="emit('newMonitor')">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg><span>添加</span>
      </button>
    </header>

    <template v-if="!selectedMonitor">
      <div class="radar-list-summary">
        <span class="radar-list-count">{{ filteredMonitors.length }} 个景点</span>
        <span v-if="radarSummary?.is_evaluating" class="radar-sync-tag is-syncing" title="系统正在与外部最新天气预报和天文历算同步">
          <i class="radar-sync-pulse"></i> 自动巡检中…
        </span>
        <span v-else-if="radarSummary?.last_evaluated_at" class="radar-sync-tag" title="系统每 2 小时自动与最新天气、天文及日历同步最新出行窗口">
          <i class="radar-sync-dot"></i> {{ formatSyncTime(radarSummary.last_evaluated_at) }}巡检
        </span>
        <span v-else class="radar-list-hint">按推荐度排序</span>
      </div>
      <div class="radar-filter-pills" role="group" aria-label="监控点筛选">
        <button type="button" :class="{ active: filterTab === 'all' }" @click="filterTab = 'all'">全部 {{ monitors.length }}</button>
        <button type="button" :class="{ active: filterTab === 'recommended' }" @click="filterTab = 'recommended'">强烈推荐 {{ recommendedCount }}</button>
        <button type="button" :class="{ active: filterTab === 'watching' }" @click="filterTab = 'watching'">待观察 {{ watchingCount }}</button>
      </div>
      <div class="radar-list-scroll">
        <div v-if="loading" class="radar-state-message" role="status">正在读取景点监控…</div>
        <div v-else-if="loadError" class="radar-state-message radar-state-error" role="alert"><span>{{ loadError }}</span><button type="button" @click="loadMonitors">重试</button></div>
        <div v-else-if="filteredMonitors.length === 0" class="radar-state-message radar-empty-panel">
          <svg width="34" height="34" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="3"/><path d="M12 3v2M21 12h-2M12 21v-2M3 12h2"/></svg>
          <strong>{{ monitors.length ? '当前筛选下没有监控点' : '还没有心愿景点' }}</strong>
          <span>{{ monitors.length ? '切换筛选条件查看其他景点。' : '添加景点，雷达会持续寻找合适的出行窗口。' }}</span>
          <button v-if="!monitors.length" type="button" class="radar-add-button" @click="emit('newMonitor')">添加景点</button>
        </div>
        <div v-else class="radar-monitor-list">
          <button v-for="item in filteredMonitors" :key="item.id" type="button" class="radar-monitor-row" :class="levelClass(item.latest_evaluation?.level)" @click="openMonitorDetails(item.id)">
            <span class="radar-row-indicator" :class="levelClass(item.latest_evaluation?.level)" aria-hidden="true"></span>
            <span class="radar-row-main">
              <span class="radar-row-title"><strong>{{ item.place_name }}</strong><span class="radar-row-level" :class="levelClass(item.latest_evaluation?.level)">{{ levelLabel(item.latest_evaluation?.level) }}</span></span>
              <span class="radar-row-window">{{ item.latest_evaluation ? item.latest_evaluation.window_start + ' ~ ' + item.latest_evaluation.window_end : '暂无匹配的近期窗口' }}</span>
              <span class="radar-row-tags"><span>{{ formatMonths(item.criteria?.months) }}</span><span v-if="item.criteria?.stargazing_mode">星空监控</span><span>{{ formatLeaveDays(item.criteria?.max_leave_days) }}</span></span>
            </span>
            <span v-if="item.latest_evaluation" class="radar-row-score" :class="levelClass(item.latest_evaluation.level)">{{ Math.round(item.latest_evaluation.score) }}<small>分</small></span>
            <span v-else class="radar-row-score radar-row-score-empty" aria-label="尚无评分">—</span>
            <svg class="radar-row-chevron" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 18 6-6-6-6"/></svg>
          </button>
        </div>
      </div>
    </template>

    <template v-else>
      <div class="radar-detail-scroll">
        <div class="radar-detail-score-card" :class="levelClass(selectedEvaluation?.level)">
          <div class="radar-detail-score-copy"><span class="radar-detail-level">{{ levelLabel(selectedEvaluation?.level) }}</span><strong>{{ selectedEvaluation ? selectedEvaluation.window_start + ' ~ ' + selectedEvaluation.window_end : '暂无可用窗口' }}</strong><small>{{ selectedEvaluation?.details?.summary || '雷达尚未计算出可用的近期出行窗口。' }}</small></div>
          <div v-if="selectedEvaluation" class="radar-detail-score-value"><strong>{{ Math.round(selectedEvaluation.score) }}</strong><small>分</small></div>
        </div>
        <div class="radar-detail-tags"><span>{{ formatMonths(selectedMonitor.criteria?.months) }}</span><span v-if="selectedMonitor.criteria?.stargazing_mode">星空监控</span><span>{{ formatLeaveDays(selectedMonitor.criteria?.max_leave_days) }}</span><span v-if="selectedMonitor.origin_city">{{ selectedMonitor.origin_city }}出发</span><span v-if="selectedMonitor.max_budget">预算 ≤ {{ selectedMonitor.max_budget }} 元</span></div>
        <section class="radar-detail-section radar-near" aria-label="最近三天天气">
          <div class="radar-detail-section-heading">
            <h3>最近 3 天</h3>
            <span>{{ nearTermHint }}</span>
          </div>
          <div v-if="currentNearTerm?.loading" class="radar-near-state">正在获取最近三天天气…</div>
          <div v-else-if="currentNearTerm?.error" class="radar-near-state">{{ currentNearTerm?.error }}</div>
          <div v-else-if="!currentNearTerm?.days?.length" class="radar-near-state">
            {{ currentNearTerm?.reason ? unavailableReason(currentNearTerm?.reason || '') : '暂无最近三天的逐时气象' }}
          </div>
          <div v-else class="radar-near-grid">
            <button
              v-for="day in currentNearTerm?.days || []"
              :key="day.date"
              type="button"
              class="radar-near-card"
              :aria-label="'查看 ' + day.date + ' 的逐时气象'"
              @click="requestWeatherDetail(selectedMonitor, day.date)"
            >
              <span class="radar-near-day">
                <strong>{{ relativeDayLabel(day.date, currentNearTerm?.today || '') || dayTabLabel(day.date) }}</strong>
                <small>{{ day.date.slice(5).replace('-', '/') }}</small>
              </span>
              <span class="radar-near-cond">{{ day.condition || '—' }}</span>
              <span class="radar-near-temp">{{ day.tempMax != null ? day.tempMax + '°' : '—' }} <small>/ {{ day.tempMin != null ? day.tempMin + '°' : '—' }}</small></span>
              <span class="radar-near-meta">云量 {{ day.cloud != null ? day.cloud + '%' : '—' }} · 降水 {{ day.precip != null ? day.precip + '%' : '—' }}</span>
            </button>
          </div>
        </section>
        <section v-if="selectedEvaluation" class="radar-detail-section" aria-label="推荐因素">
          <h3>推荐因素</h3>
          <div class="radar-factor-list">
            <div class="radar-factor-row"><span>月相</span><strong>{{ selectedEvaluation.details.moon_phase_name || '未启用' }}</strong><small>{{ selectedEvaluation.details.moon_illumination != null ? '月面照亮 ' + Math.round(selectedEvaluation.details.moon_illumination * 100) + '%' : '暂无月相数据' }} · 天文 {{ selectedEvaluation.details.scores?.astro_score ?? '—' }}分</small></div>
            <div class="radar-factor-row"><span>银河核心</span><strong>{{ selectedEvaluation.details.galactic_hours ? selectedEvaluation.details.galactic_hours + ' 小时' : '不可见' }}</strong><small>纯黑夜有效时段 · 天文 {{ selectedEvaluation.details.scores?.astro_score ?? '—' }}分</small></div>
            <div class="radar-factor-row radar-factor-weather">
              <span>天气</span>
              <strong>{{ selectedEvaluation.details.weather_condition || '暂无预报' }}</strong>
              <small>{{ selectedEvaluation.details.cloud_cover_avg != null ? '云量 ' + percentText(selectedEvaluation.details.cloud_cover_avg) : '云量暂无' }}{{ selectedEvaluation.details.rain_prob_avg != null ? ' · 降水率 ' + percentText(selectedEvaluation.details.rain_prob_avg) : '' }} · 气象 {{ selectedEvaluation.details.scores?.weather_score ?? '—' }}分</small>
              <button
                v-if="forecastableWindow(selectedEvaluation.window_start)"
                class="radar-weather-detail-btn"
                type="button"
                :aria-label="'查看 ' + selectedEvaluation.window_start + ' 起的逐时气象与天文详情'"
                @click="requestWeatherDetail(selectedMonitor, selectedEvaluation.window_start)"
              >
                <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>
                <span>逐时气象</span>
              </button>
              <span v-else class="radar-weather-detail-hint" title="气象模式只提供未来 16 天逐时预报；该窗口需临近再查">
                临近<br>再查
              </span>
            </div>
            <div v-if="selectedEvaluation.details.night_cloud_low != null || selectedEvaluation.details.sunrise" class="radar-factor-row"><span>夜间与天文</span><strong>{{ selectedEvaluation.details.night_cloud_low != null ? '夜间低云 ' + Math.round(selectedEvaluation.details.night_cloud_low) + '%' : (selectedEvaluation.details.sunrise ? '日出 ' + selectedEvaluation.details.sunrise : '暂无夜间数据') }}</strong><small>{{ selectedEvaluation.details.night_cloud_mid != null ? '中云 ' + Math.round(selectedEvaluation.details.night_cloud_mid) + '%' : '' }}{{ selectedEvaluation.details.night_cloud_high != null ? ' · 高云 ' + Math.round(selectedEvaluation.details.night_cloud_high) + '%' : '' }}{{ selectedEvaluation.details.night_hours ? ' · 统计 ' + selectedEvaluation.details.night_hours + ' 个夜间整点' : '' }}{{ selectedEvaluation.details.sunset ? ' · 日落 ' + selectedEvaluation.details.sunset : '' }}{{ selectedEvaluation.details.golden_evening ? ' · 黄金 ' + selectedEvaluation.details.golden_evening : '' }}</small></div>
            <div v-if="selectedEvaluation.details.glow_evening_score != null" class="radar-factor-row"><span>霞光（实验性）</span><strong>晚霞 {{ selectedEvaluation.details.glow_evening_score }}分{{ selectedEvaluation.details.glow_evening_probability != null ? ' · 概率 ' + selectedEvaluation.details.glow_evening_probability + '%' : '' }}</strong><small>朝霞 {{ selectedEvaluation.details.glow_morning_score ?? '—' }}分{{ selectedEvaluation.details.glow_morning_probability != null ? ' · 概率 ' + selectedEvaluation.details.glow_morning_probability + '%' : '' }} · 基于分层云量估算，非官方霞光预报</small></div>
            <div v-if="selectedEvaluation.details.visibility_km != null || selectedEvaluation.details.aod != null || selectedEvaluation.details.transparency != null || selectedEvaluation.details.seeing != null" class="radar-factor-row"><span>大气通透 · 天文气象</span><strong>{{ selectedEvaluation.details.visibility_km != null ? '能见度 ' + selectedEvaluation.details.visibility_km + 'km' : (selectedEvaluation.details.transparency != null ? '7Timer 透明度 ' + selectedEvaluation.details.transparency + '级' : '通透良好') }}</strong><small>{{ selectedEvaluation.details.transparency != null ? '7Timer 透明度 ' + selectedEvaluation.details.transparency + '级 · ' : '' }}{{ selectedEvaluation.details.seeing != null ? '视宁度 ' + selectedEvaluation.details.seeing + '级 · ' : '' }}{{ selectedEvaluation.details.aod != null ? '气溶胶 AOD ' + selectedEvaluation.details.aod : (selectedEvaluation.details.visibility_km ? '地表视线极佳' : '') }}</small></div>
            <div class="radar-factor-row"><span>假期</span><strong>{{ calendarLabel(selectedEvaluation) }}</strong><small>{{ selectedEvaluation.details.leave_days_required === 0 ? '无需请假' : '需请假 ' + (selectedEvaluation.details.leave_days_required ?? 0) + ' 天' }} · 日历 {{ selectedEvaluation.details.scores?.calendar_score ?? '—' }}分</small></div>
          </div>
        </section>
        <section class="radar-detail-section" aria-label="未来出行窗口">
          <div class="radar-detail-section-heading"><h3>未来出行窗口</h3><span>45 天内</span></div>
          <div v-if="!selectedEvaluations.length" class="radar-state-message">{{ loadError || '暂无候选窗口；可以重新评估或继续等待条件变化。' }}</div>
          <div v-else class="radar-window-list">
            <div
              v-for="evaluation in selectedEvaluations"
              :key="evaluation.id"
              class="radar-window-card"
              :class="[levelClass(evaluation.level), { selected: selectedEvaluation?.id === evaluation.id }]"
              @click="selectEvaluation(evaluation)"
            >
              <div class="radar-window-main">
                <div class="radar-window-date-row">
                  <strong class="radar-window-date">{{ evaluation.window_start }} ~ {{ evaluation.window_end }}</strong>
                  <span v-if="evaluation.details.holiday_name" class="radar-window-holiday">{{ evaluation.details.holiday_name }}</span>
                  <span class="radar-window-level-tag">{{ levelLabel(evaluation.level) }}</span>
                </div>
                <div class="radar-window-summary" :title="evaluation.details.summary">
                  {{ evaluation.details.summary || '待临近观测' }}
                </div>
              </div>
              <div class="radar-window-side">
                <span class="radar-window-score">{{ Math.round(evaluation.score) }}<small>分</small></span>
                <button
                  type="button"
                  class="radar-window-convert-btn"
                  :disabled="convertingID === selectedMonitor.id"
                  @click.stop="convertToTrip(selectedMonitor, evaluation)"
                >
                  {{ convertingID === selectedMonitor.id ? '生成中…' : '生成' }}
                </button>
              </div>
            </div>
          </div>
        </section>
        <p v-if="loadError" class="radar-inline-error" role="alert">{{ loadError }}</p>
      </div>
      <footer class="radar-detail-actions">
        <button type="button" class="radar-create-trip" :disabled="!selectedEvaluation || convertingID === selectedMonitor.id" @click="convertToTrip(selectedMonitor, selectedEvaluation)">{{ convertingID === selectedMonitor.id ? '正在生成…' : '生成所选窗口行程草稿' }}</button>
        <button type="button" class="radar-icon-action" :disabled="evaluatingID === selectedMonitor.id" title="重新评估" aria-label="重新评估" @click="triggerEvaluate(selectedMonitor)"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M23 4v6h-6"/><path d="M1 20v-6h6"/><path d="M3.5 9a9 9 0 0 1 14.9-3.4L23 10M1 14l4.6 4.4A9 9 0 0 0 20.5 15"/></svg></button>
        <button type="button" class="radar-icon-action" title="编辑监控规则" aria-label="编辑监控规则" @click="emit('editMonitor', selectedMonitor)"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4 12.5-12.5z"/></svg></button>
        <button type="button" class="radar-icon-action danger" :disabled="deletingID === selectedMonitor.id" title="删除监控" aria-label="删除监控" @click="deleteMonitor(selectedMonitor)"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18M8 6V4h8v2m3 0-1 14H6L5 6m4 4v6m6-6v6"/></svg></button>
      </footer>
    </template>
    <div v-if="toastMsg" class="radar-toast">{{ toastMsg }}</div>
  </div>
</template>

<style scoped>
.travel-radar-view.is-panel { display:flex; min-width:0; min-height:0; width:100%; height:auto; flex:1 1 auto; flex-direction:column; gap:0; padding:0; margin:0; overflow:hidden; box-sizing:border-box; }
.radar-panel-header { display:flex; min-width:0; align-items:center; justify-content:space-between; gap:10px; padding:15px 18px 13px; border-bottom:1px solid var(--line); flex:0 0 auto; }
.radar-panel-heading,.radar-panel-heading-copy { display:flex; min-width:0; }
.radar-panel-heading { align-items:center; gap:10px; }
.radar-panel-heading-copy { flex-direction:column; gap:2px; }
.radar-panel-heading-copy .eyebrow { margin:0; color:var(--p); font-size:9px; font-weight:900; letter-spacing:.1em; }
.radar-panel-heading h2 { overflow:hidden; margin:0; color:var(--ink); font-size:18px; font-weight:850; text-overflow:ellipsis; white-space:nowrap; }
.radar-panel-heading-copy p { overflow:hidden; margin:0; color:var(--muted); font-size:10px; text-overflow:ellipsis; white-space:nowrap; }
/* 天气因素独占整行：逐时入口是主操作，塞在双列网格里会挤成难以点中的小药丸。 */
.radar-factor-weather { grid-column:1 / -1; display:grid; grid-template-columns:minmax(0,1fr) auto; grid-template-areas:"label action" "value action" "hint action"; align-items:center; column-gap:10px; }
.radar-factor-weather > span { grid-area:label; }
.radar-factor-weather > strong { grid-area:value; }
.radar-factor-weather > small { grid-area:hint; }
.radar-weather-detail-btn { grid-area:action; display:inline-flex; min-height:40px; flex:0 0 auto; align-items:center; justify-content:center; gap:5px; padding:0 12px; border:1px solid var(--p); border-radius:11px; color:var(--p); background:color-mix(in srgb,var(--p) 8%,transparent); font-size:11px; font-weight:850; white-space:nowrap; cursor:pointer; transition:background .15s ease; }
.radar-weather-detail-btn:hover,.radar-weather-detail-btn:focus-visible { color:var(--md-on-primary); background:var(--p); }
.radar-weather-detail-btn svg { flex:0 0 auto; }
/* 必须带父选择器：.radar-factor-weather > span 的特异性 (0,1,1) 高于单独的类选择器
   (0,1,0)，否则提示会被强制塞进 label 区域，压在"天气"那一行文字上。 */
.radar-factor-weather > .radar-weather-detail-hint { grid-area:action; display:inline-flex; align-items:center; justify-content:center; min-height:36px; padding:0 10px; border:1px dashed color-mix(in srgb,var(--line) 90%,transparent); border-radius:10px; color:var(--muted); font-size:9.5px; font-weight:800; line-height:1.35; text-align:center; }
.radar-detail-back,.radar-add-button { display:inline-flex; flex:0 0 auto; align-items:center; justify-content:center; gap:6px; min-height:38px; padding:0 11px; border:1px solid var(--line); border-radius:11px; color:var(--ink); background:var(--surface); font-size:11px; font-weight:800; cursor:pointer; }
.radar-detail-back { width:38px; padding:0; }
.radar-add-button { color:var(--md-on-primary); border-color:var(--p); background:var(--p); }
.radar-add-button svg,.radar-detail-back svg { display:block; flex-shrink:0; }
.radar-list-summary { display:flex; align-items:center; justify-content:space-between; gap:8px; padding:13px 18px 8px; color:var(--muted); font-size:10px; }
.radar-sync-tag { display:inline-flex; align-items:center; gap:5px; padding:2px 7px; border-radius:999px; font-size:9.5px; font-weight:750; color:var(--muted); background:color-mix(in srgb,var(--panel) 90%,transparent); border:1px solid color-mix(in srgb,var(--line) 60%,transparent); cursor:help; }
.radar-sync-dot { width:6px; height:6px; border-radius:50%; background:var(--p); }
.radar-sync-tag.is-syncing { color:var(--p); border-color:var(--p); }
.radar-sync-pulse { width:6px; height:6px; border-radius:50%; background:#ff6b35; animation:radarSyncPulse 1.4s ease-in-out infinite; }
@keyframes radarSyncPulse { 0%,100% { opacity:.3; transform:scale(.85); } 50% { opacity:1; transform:scale(1.2); } }
.radar-list-count { color:var(--ink); font-size:11px; font-weight:800; }
.radar-list-hint { text-align:right; }
.radar-filter-pills { display:flex; gap:6px; padding:4px 18px 12px; overflow-x:auto; scrollbar-width:none; }
.radar-filter-pills::-webkit-scrollbar { display:none; }
.radar-filter-pills button { display:inline-flex; min-height:32px; flex:0 0 auto; align-items:center; justify-content:center; padding:0 10px; border:1px solid var(--line); border-radius:999px; color:var(--muted); background:var(--surface); font-size:10px; font-weight:800; white-space:nowrap; cursor:pointer; }
.radar-filter-pills button.active { border-color:var(--p); color:var(--md-on-primary); background:var(--p); }
.radar-list-scroll,.radar-detail-scroll { min-width:0; min-height:0; flex:1 1 auto; overflow-y:auto; overscroll-behavior-y:contain; padding:0 14px 16px; scrollbar-color:var(--line) transparent; scrollbar-width:thin; }
.radar-monitor-list { display:grid; gap:7px; padding-top:2px; }
.radar-monitor-row { display:flex; min-width:0; align-items:center; gap:9px; padding:10px; border:1px solid var(--line); border-radius:13px; color:var(--ink); background:var(--surface); text-align:left; cursor:pointer; transition:border-color .15s ease,background .15s ease,transform .15s ease; }
.radar-monitor-row:hover,.radar-monitor-row:focus-visible { border-color:color-mix(in srgb,var(--p) 60%,var(--line)); background:color-mix(in srgb,var(--p) 5%,var(--surface)); }
.radar-monitor-row:active { transform:scale(.99); }
.radar-row-indicator { width:4px; align-self:stretch; flex:0 0 4px; border-radius:99px; background:#7b8790; }
.radar-row-indicator.strongly_recommended { background:#ff6b35; }
.radar-row-indicator.acceptable { background:#2980b9; }
.radar-row-main { display:grid; min-width:0; flex:1 1 auto; gap:4px; }
.radar-row-title { display:flex; min-width:0; align-items:center; justify-content:space-between; gap:6px; }
.radar-row-title strong { overflow:hidden; min-width:0; font-size:13px; font-weight:850; text-overflow:ellipsis; white-space:nowrap; }
.radar-row-level { flex:0 0 auto; color:var(--muted); font-size:9px; font-weight:800; white-space:nowrap; }
.radar-row-level.strongly_recommended { color:#ff6b35; }
.radar-row-level.acceptable { color:#2980b9; }
.radar-row-window { overflow:hidden; color:var(--p); font-size:10px; font-weight:750; text-overflow:ellipsis; white-space:nowrap; }
.radar-row-tags { display:flex; min-width:0; flex-wrap:wrap; gap:4px; }
.radar-row-tags span { padding:2px 5px; border-radius:5px; color:var(--muted); background:var(--panel); font-size:9px; font-weight:700; }
.radar-row-score { display:inline-flex; align-items:baseline; flex:0 0 auto; color:#ff6b35; font-size:19px; font-weight:900; font-variant-numeric:tabular-nums; }
.radar-row-score.acceptable { color:#2980b9; }
.radar-row-score.waiting,.radar-row-score-empty { color:var(--muted); font-size:14px; }
.radar-row-score small { margin-left:2px; font-size:9px; }
.radar-row-chevron { flex:0 0 auto; color:var(--muted); }
.radar-state-message { display:flex; min-width:0; flex-direction:column; align-items:center; gap:9px; padding:24px 14px; color:var(--muted); font-size:11px; line-height:1.45; text-align:center; }
.radar-state-error { color:#d34e3b; }
.radar-state-message button { padding:6px 12px; border:1px solid var(--line); border-radius:8px; color:var(--p); background:var(--surface); font-weight:800; cursor:pointer; }
.radar-empty-panel svg { color:var(--p); }
.radar-empty-panel strong { color:var(--ink); font-size:13px; }
.radar-detail-scroll { padding-top:13px; }
.radar-detail-score-card { display:flex; min-width:0; align-items:center; justify-content:space-between; gap:10px; padding:13px; border:1px solid var(--line); border-radius:14px; background:var(--panel); }
.radar-detail-score-card.strongly_recommended { border-color:color-mix(in srgb,#ff6b35 65%,var(--line)); background:color-mix(in srgb,#ff6b35 8%,var(--panel)); }
.radar-detail-score-card.acceptable { border-color:color-mix(in srgb,#2980b9 55%,var(--line)); background:color-mix(in srgb,#2980b9 7%,var(--panel)); }
.radar-detail-score-copy { display:grid; min-width:0; gap:4px; }
.radar-detail-level { color:var(--p); font-size:10px; font-weight:850; }
.radar-detail-score-card.strongly_recommended .radar-detail-level { color:#ff6b35; }
.radar-detail-score-copy > strong { overflow-wrap:anywhere; color:var(--ink); font-size:14px; font-weight:850; }
.radar-detail-score-copy > small { color:var(--muted); font-size:10px; line-height:1.35; }
.radar-detail-score-value { display:flex; flex:0 0 auto; align-items:baseline; color:#ff6b35; }
.radar-detail-score-value strong { font-size:26px; font-weight:950; font-variant-numeric:tabular-nums; }
.radar-detail-score-value small { font-size:10px; font-weight:800; }
.radar-detail-tags { display:flex; flex-wrap:wrap; gap:5px; margin:9px 0 14px; }
.radar-detail-tags span { padding:3px 7px; border-radius:6px; color:var(--muted); background:var(--panel); font-size:9px; font-weight:750; }
.radar-detail-section { margin-top:14px; }
.radar-detail-section h3 { margin:0; color:var(--ink); font-size:12px; font-weight:850; }
.radar-detail-section-heading { display:flex; align-items:center; justify-content:space-between; margin-bottom:8px; }
.radar-detail-section-heading span { color:var(--muted); font-size:9px; font-weight:750; }
.radar-factor-list { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:6px; margin-top:8px; }
.radar-factor-row { display:grid; min-width:0; gap:3px; padding:8px; border:1px solid var(--line); border-radius:10px; background:color-mix(in srgb,var(--surface) 78%,transparent); }
.radar-factor-row > span { color:var(--muted); font-size:9px; font-weight:800; }
.radar-factor-row > strong { overflow-wrap:anywhere; color:var(--ink); font-size:10px; font-weight:800; }
.radar-factor-row > small { overflow-wrap:anywhere; color:var(--muted); font-size:9px; }
.radar-window-list { display:flex; flex-direction:column; gap:8px; margin-top:10px; }
.radar-window-card { position:relative; display:flex; align-items:center; justify-content:space-between; gap:12px; min-width:0; padding:11px 13px; border:1px solid var(--line); border-radius:12px; color:var(--ink); background:var(--surface); text-align:left; cursor:pointer; user-select:none; transition:all .16s cubic-bezier(0.2,0,0,1); }
.radar-window-card:hover { border-color:color-mix(in srgb,var(--p) 45%,var(--line)); background:color-mix(in srgb,var(--p) 3%,var(--surface)); }
.radar-window-card.selected { border-color:var(--p); background:color-mix(in srgb,var(--p) 8%,var(--surface)); box-shadow:0 0 0 1.5px var(--p); }
.radar-window-main { flex:1 1 auto; min-width:0; display:flex; flex-direction:column; gap:5px; }
.radar-window-date-row { display:flex; align-items:center; gap:7px; min-width:0; }
.radar-window-date { font-size:13px; font-weight:850; color:var(--ink); letter-spacing:-.01em; white-space:nowrap; }
.radar-window-level-tag { display:inline-flex; align-items:center; padding:1px 6px; border-radius:999px; font-size:9.5px; font-weight:800; white-space:nowrap; }
.radar-window-card.strongly_recommended .radar-window-level-tag { color:#c2410c; background:#ffedd5; }
.radar-window-card.acceptable .radar-window-level-tag { color:#0369a1; background:#e0f2fe; }
.radar-window-card.waiting .radar-window-level-tag { color:var(--muted); background:var(--panel); }
.radar-window-summary { font-size:11px; color:var(--muted); line-height:1.4; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.radar-window-side { flex:0 0 auto; display:flex; flex-direction:column; align-items:flex-end; justify-content:center; gap:5px; min-width:60px; }
.radar-window-score { font-size:16px; font-weight:900; color:#ff6b35; line-height:1; white-space:nowrap; }
.radar-window-card.acceptable .radar-window-score { color:#0284c7; }
.radar-window-card.waiting .radar-window-score { color:#64748b; }
.radar-window-score small { font-size:10px; font-weight:750; margin-left:2px; }
.radar-window-convert-btn { display:inline-flex; align-items:center; justify-content:center; min-height:24px; padding:0 9px; border:1px solid color-mix(in srgb,var(--p) 35%,var(--line)); border-radius:999px; background:color-mix(in srgb,var(--surface) 90%,transparent); color:var(--p); font-size:10.5px; font-weight:800; white-space:nowrap; cursor:pointer; transition:all .15s ease; }
.radar-window-convert-btn:hover:not(:disabled) { background:var(--p); color:var(--md-on-primary); border-color:var(--p); }
.radar-window-convert-btn:disabled { opacity:.5; cursor:not-allowed; }
.radar-inline-error { color:#d34e3b; font-size:10px; }
.radar-detail-actions { display:flex; flex:0 0 auto; gap:6px; padding:10px 12px calc(10px + env(safe-area-inset-bottom)); border-top:1px solid var(--line); background:var(--surface); }
.radar-create-trip { display:flex; min-width:0; min-height:40px; flex:1 1 auto; align-items:center; justify-content:center; padding:0 9px; border:0; border-radius:10px; color:var(--md-on-primary); background:var(--p); font-size:10px; font-weight:850; cursor:pointer; }
.radar-create-trip:disabled { cursor:not-allowed; opacity:.5; }
.radar-icon-action { display:grid; width:40px; min-width:40px; height:40px; flex:0 0 40px; place-items:center; border:1px solid var(--line); border-radius:10px; color:var(--ink); background:var(--panel); cursor:pointer; }
.radar-icon-action.danger { color:#e5484d; }
.radar-icon-action:disabled { cursor:not-allowed; opacity:.5; }
.radar-toast { position:fixed; z-index:9999; right:20px; bottom:20px; padding:9px 14px; border-radius:999px; color:var(--surface); background:var(--ink); font-size:11px; font-weight:750; box-shadow:0 8px 24px rgba(0,0,0,.25); }
/* 最近 3 天：进雷达后第一眼要知道"现在去会遇上什么"，而不是 45 天后的窗口。 */
.radar-near-grid { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:6px; margin-top:8px; }
.radar-near-card { display:grid; min-width:0; gap:2px; padding:8px 7px; border:1px solid var(--line); border-radius:10px; color:var(--ink); background:color-mix(in srgb,var(--surface) 78%,transparent); text-align:left; cursor:pointer; transition:border-color .15s ease; }
.radar-near-card:hover,.radar-near-card:focus-visible { border-color:color-mix(in srgb,var(--p) 55%,var(--line)); }
.radar-near-day { display:flex; align-items:baseline; justify-content:space-between; gap:4px; color:var(--muted); font-size:9px; font-weight:800; }
.radar-near-day strong { color:var(--ink); font-size:10px; }
.radar-near-cond { overflow:hidden; color:var(--ink); font-size:11px; font-weight:800; text-overflow:ellipsis; white-space:nowrap; }
.radar-near-temp { color:var(--accent); font-size:12px; font-weight:850; font-variant-numeric:tabular-nums; }
.radar-near-temp small { color:var(--muted); font-size:10px; font-weight:750; }
.radar-near-meta { color:var(--muted); font-size:8.5px; font-variant-numeric:tabular-nums; }
.radar-near-state { margin-top:8px; padding:10px; border:1px dashed var(--line); border-radius:10px; color:var(--muted); font-size:10px; }
.radar-window-holiday { flex:0 0 auto; padding:1px 6px; border-radius:5px; color:var(--md-warning); background:color-mix(in srgb,var(--md-warning) 16%,transparent); font-size:9px; font-weight:800; }
@media (max-width:560px) {
  .radar-panel-header { padding:12px 13px 10px; gap:6px; }
  .radar-panel-heading { gap:7px; }
  .radar-panel-heading h2 { font-size:16px; }
  .radar-add-button { min-height:36px; padding-inline:8px; }
  .radar-list-summary { padding-inline:13px; }
  .radar-filter-pills { padding-inline:13px; }
  .radar-list-scroll,.radar-detail-scroll { padding-right:10px; padding-left:10px; }
  .radar-monitor-row { gap:7px; padding:9px 8px; }
  .radar-row-title { align-items:flex-start; flex-direction:column; gap:2px; }
  .radar-row-title strong { max-width:100%; }
  .radar-row-score { font-size:17px; }
  .radar-detail-actions { gap:4px; padding-inline:8px; }
  .radar-create-trip { font-size:9px; }
  .radar-icon-action { width:36px; min-width:36px; height:36px; flex-basis:36px; }
  .radar-window-card { padding:9px 11px; gap:8px; }
  .radar-window-date { font-size:12px; }
  .radar-window-summary { font-size:10.5px; }
  .radar-window-score { font-size:15px; }
  .radar-window-convert-btn { min-height:22px; padding:0 8px; font-size:10px; }
  /* 三列在手机上依然够读：并排才能一眼对比"今天/明天/后天"。 */
  .radar-near-grid { gap:5px; }
  .radar-near-card { padding:7px 6px; }
  .radar-near-meta { font-size:8px; }
}
</style>
