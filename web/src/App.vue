<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  IonApp, IonChip, IonIcon,
} from '@ionic/vue'
import BMapLoader from '@baidumap/jsapi-loader'
import AMapLoader from '@amap/amap-jsapi-loader'
import { addOutline, chevronBackOutline, notificationsOutline, radioOutline, chevronDownOutline, chevronForwardOutline, chevronUpOutline, closeOutline, cloudOfflineOutline, copyOutline, createOutline, eyeOffOutline, eyeOutline, footstepsOutline, imageOutline, linkOutline, logInOutline, mapOutline, menuOutline, navigateOutline, partlySunnyOutline, refreshOutline, searchOutline, settingsOutline, sunnyOutline, timeOutline } from 'ionicons/icons'
import MarkdownIt from 'markdown-it'
import DOMPurify from 'dompurify'
import PrototypePreview from './PrototypePreview.vue'
import UiSelect from './UiSelect.vue'
import MarkdownEditor from './MarkdownEditor.vue'
import TripPosterModal from './TripPosterModal.vue'
import TripAnimationModal from './TripAnimationModal.vue'
import TravelRadarView, { type EvaluationItem, type MonitorItem } from './TravelRadarView.vue'
import MonitorEditModal, { type MonitorFormData } from './MonitorEditModal.vue'
import WeatherDetailSheet from './WeatherDetailSheet.vue'
import BrandLogo from './BrandLogo.vue'
import MapLoadingState from './MapLoadingState.vue'
import ShareBundleDialog from './ShareBundleDialog.vue'
import ShareTransferDialog from './ShareTransferDialog.vue'
import ShareImportDialog from './ShareImportDialog.vue'
import { formatDayWeatherBadge, iconForWeatherLabel, visibleWeatherLabelIDs } from './weatherMapLabel'
import { isCalendarDateWithinDays, isPastTripDate, localDateInTimezone } from './tripDate.mjs'
import { shortMarkdownPreview } from './planningPointPreview'
import { collaborationAPIPath, collaborationTokenFromHash } from './collaborationShare.mjs'

type Theme = 'system' | 'light' | 'dark'
type LightPalette = 'paper' | 'cloud' | 'mist'
type DarkPalette = 'graphite' | 'near-black' | 'soft-charcoal'
type Coord = { lat: number; lng: number }
type LocationData = { preferred?: string; coordinates?: Record<string, Coord & { crs?: string }>; source?: string; provider_refs?: Record<string, unknown>; citycode?: string; adcode?: string; geocoded_at?: string; precision?: string; confidence?: number }
type LinkData = { id?: string; title: string; url: string; kind?: string }
type Stop = { id: string; sequence: number; kind?: string; title: string; address?: string; location?: LocationData; time_window?: { arrival?: string; departure?: string }; description_markdown?: string; links?: LinkData[]; weather?: Record<string, unknown>; exclude_from_route?: boolean; children?: SubStop[] }
type SubStop = { id: string; sequence: number; kind?: string; title: string; address?: string; location?: LocationData; time_window?: { arrival?: string; departure?: string }; description_markdown?: string; links?: LinkData[]; weather?: Record<string, unknown> }
type Leg = { id: string; from_stop_id: string; to_stop_id: string; mode?: string; snapshots?: Array<{ provider?: string; coordinate_system?: string; mode?: string; strategy?: string; source?: string; geometry?: Array<[number, number]> | Array<Coord>; distance_m?: number; duration_s?: number; fetched_at?: string }> }
type Day = { id: string; date: string; title?: string; notes_markdown?: string; stops: Stop[]; legs?: Leg[] }
type TripMutationDelta = { days: Array<{ id: string; stops: Stop[]; legs_cleared?: boolean }> }
type TripDocument = { title: string; show_in_atlas?: boolean; date_range?: { start: string; end: string }; timezone: string; description_markdown?: string; links?: LinkData[]; map?: { preferred_provider?: 'baidu' | 'amap'; enabled_providers?: Array<'baidu' | 'amap'>; default_mode?: TravelMode }; days: Day[] }
type SharedBootstrap = { trip: TripDocument & { id?: string; status?: string }; browser_key?: string; amap_browser_key?: string; amap_security_proxy_path?: string; amap_security_js_code_configured?: boolean; default_map_provider?: 'baidu' | 'amap'; revision?: number }
type TripSummary = { id: string; title: string; status: string; start_date: string; end_date: string; timezone: string; revision: number; days?: number; stops?: number; show_in_atlas?: boolean; can_edit?: boolean; updated_at?: string }
type UserAccessMode = 'read_only' | 'selected_trip_edit' | 'all_trips_edit'
type CurrentUser = { id: string; username: string; role: 'admin' | 'user'; access_mode: UserAccessMode; is_admin: boolean }
type AdminUser = CurrentUser & { enabled: boolean; editable_trip_ids: string[]; created_at: string; updated_at: string }
type AdminUserToken = { id: string; name: string; created_at: string; last_used_at?: string; expires_at?: string }
type TripHistoryEntry = { id: string; history_id?: string; trip_id: string; source_revision: number; title: string; start_date: string; end_date: string; label?: string; content_hash: string; created_at: string; read_only?: boolean }
type CollaborationShareSummary = { id: string; trip_id: string; permission: 'editor'; status: 'active' | 'expired' | 'revoked'; created_at: string; expires_at: string; revoked_at?: string }
type TripSortMode = 'updated' | 'date'
type Capabilities = { version?: string; default_map_provider?: 'baidu' | 'amap'; map_providers?: { baidu?: { browser_key_configured?: boolean; browser_key?: string }; amap?: { browser_key_configured?: boolean; browser_key?: string; security_proxy_path?: string; security_js_code_configured?: boolean } }; features?: { planning_point_edit?: boolean; coordinate_repair?: boolean }; mcp?: { http_endpoint?: string; transports?: string[]; token_configured?: boolean } }
type KeySettings = { map?: { default_provider?: 'baidu' | 'amap'; baidu?: { browser_key_configured?: boolean; server_key_configured?: boolean }; amap?: { js_key_configured?: boolean; server_key_configured?: boolean; security_js_code_configured?: boolean } }; poi?: { provider_priority?: 'amap' | 'baidu'; local_directory_count?: number }; photos?: { root_dir?: string; configured?: boolean; match_missing_gps?: boolean; match_window_minutes?: number; match_across_devices?: boolean }; weather?: { default_provider?: 'auto' | 'openmeteo' | 'qweather' | 'caiyun' | 'amap' | 'baidu'; openmeteo?: { available?: boolean }; qweather?: { key_configured?: boolean; host?: string }; caiyun?: { token_configured?: boolean } }; mcp?: { http_endpoint?: string; token_configured?: boolean; token?: string } }
type PlaceCandidate = { id?: string; name: string; address?: string; location: Coord & { crs?: string }; provider?: string; citycode?: string; adcode?: string; typecode?: string }
type TravelMode = 'driving' | 'walking' | 'cycling' | 'transit'

const mapProviderOptions = [
  { value: 'amap', label: '高德地图', description: 'AMap' },
  { value: 'baidu', label: '百度地图', description: 'Baidu Maps' },
]
const planningPointCategoryOptions = [
  { value: 'poi', label: '景点', description: '游览景点与目的地' },
  { value: 'lodging', label: '住宿', description: '酒店、民宿与营地' },
  { value: 'waypoint', label: '途径点', description: '途中经过或短暂停靠' },
  { value: 'restaurant', label: '餐饮', description: '餐厅、咖啡与小吃' },
  { value: 'transport', label: '交通', description: '车站、机场与码头' },
  { value: 'shopping', label: '购物', description: '商场、市场与采购点' },
  { value: 'other', label: '其他', description: '其他规划点' },
]
const planningPointCategoryByValue = new Map(planningPointCategoryOptions.map(option => [option.value, option]))
const planningPointCategoryColorTokens: Record<string, string> = {
  poi: '--map-kind-poi', lodging: '--map-kind-lodging', waypoint: '--map-kind-waypoint',
  restaurant: '--map-kind-restaurant', transport: '--map-kind-transport', shopping: '--map-kind-shopping', other: '--map-kind-other',
}
function planningPointCategoryKey(kind?: string) {
  const value = String(kind || '').trim().toLowerCase()
  if (!value) return 'poi'
  if (['poi', 'attraction', 'sightseeing', '景点', '景區', '景区'].includes(value)) return 'poi'
  if (['lodging', 'accommodation', 'hotel', '住宿', '酒店', '民宿'].includes(value)) return 'lodging'
  if (['waypoint', 'via', '途径点', '途經點', '途经点'].includes(value)) return 'waypoint'
  if (['restaurant', 'dining', 'food', '餐饮', '餐廳', '餐厅', '美食'].includes(value)) return 'restaurant'
  if (['transport', 'station', '交通', '车站', '机场', '碼頭', '码头'].includes(value)) return 'transport'
  if (['shopping', '购物', '購物', 'market'].includes(value)) return 'shopping'
  if (['other', '其他'].includes(value)) return 'other'
  return 'other'
}
function planningPointCategoryLabel(kind?: string) {
  const key = planningPointCategoryKey(kind)
  const raw = String(kind || '').trim()
  if (key === 'other' && raw && !planningPointCategoryByValue.has(raw.toLowerCase()) && !['其他', '購物', '购物', 'market', 'transport', 'station', '交通', '车站', '机场', '碼頭', '码头'].includes(raw.toLowerCase())) return raw
  return planningPointCategoryByValue.get(key)?.label || '其他'
}
function planningPointCategoryColor(kind?: string) {
  const key = planningPointCategoryKey(kind)
  const token = planningPointCategoryColorTokens[key] || planningPointCategoryColorTokens.other
  return getComputedStyle(document.documentElement).getPropertyValue(token).trim() || '#64748b'
}
const weatherProviderOptions = [
  { value: 'auto', label: '智能自动 (推荐)', description: '有和风或彩云优先使用，无配置自动使用 Open-Meteo 16天全球预报' },
  { value: 'openmeteo', label: 'Open-Meteo (16天免Key · 全球)', description: "零配置开箱即用，支持最高16天长预报与网格降水" },
  { value: 'qweather', label: '和风天气 (10天预报 · QWeather)', description: "原生经纬度10天每日预报与分钟级天气状况" },
  { value: 'caiyun', label: '彩云天气 (3~15天 · Caiyun)', description: "支持实时天气与短期预报" },
  { value: 'baidu', label: '百度天气 (7天)', description: "支持当天及未来7天国内预报" },
  { value: 'amap', label: '高德天气 (3天)', description: "支持当天及未来3天国内预报" },
]
const photoMatchWindowOptions = [
  { value: '15', label: '15 分钟' },
  { value: '30', label: '30 分钟（推荐）' },
  { value: '60', label: '1 小时' },
  { value: '120', label: '2 小时' },
]
const travelModeOptions = [
  { value: 'walking', label: '步行' },
  { value: 'driving', label: '驾车' },
  { value: 'cycling', label: '骑行' },
  { value: 'transit', label: '公交' },
]
const drivingStrategyOptions = [
  { value: '32', label: '高德推荐' },
  { value: '33', label: '躲避拥堵' },
  { value: '34', label: '高速优先' },
  { value: '35', label: '不走高速' },
  { value: '36', label: '少收费' },
]
const searchCategoryOptions = [
  { value: 'all', label: '全部地点' },
  { value: '旅游景点', label: '景点' },
  { value: '酒店', label: '酒店' },
  { value: '餐饮', label: '餐饮' },
]
const poiPriorityOptions = [
  { value: 'amap', label: '高德优先' },
  { value: 'baidu', label: '百度优先' },
]
const tripSortOptions = [
  { value: 'updated', label: '最后修改' },
  { value: 'date', label: '行程日期' },
]

const APP_VERSION = import.meta.env.VITE_JOURNEYIN_VERSION
const APP_SLOGAN = '在地图上规划每一段旅程'
const GITHUB_URL = 'https://github.com/NevermindZZT/JourneyIn'
function formatDate(value?: string) {
  const raw = String(value || '').trim()
  if (!raw) return ''
  const match = /^(\d{4})-(\d{2})-(\d{2})/.exec(raw)
  return match ? match[1] + '/' + match[2] + '/' + match[3] : raw.replaceAll('-', '/')
}
function formatDateTime(value?: string) {
  const raw = String(value || '').trim()
  if (!raw) return ''
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return formatDate(raw)
  const pad = (part: number) => String(part).padStart(2, '0')
  return date.getFullYear() + '/' + pad(date.getMonth() + 1) + '/' + pad(date.getDate()) + ' ' + pad(date.getHours()) + ':' + pad(date.getMinutes())
}
function formatDateRange(start?: string, end?: string) {
  return [formatDate(start), formatDate(end)].filter(Boolean).join(' — ')
}
function inclusiveDayCount(start: string, end: string) {
  if (!start || !end) return 0
  const startTime = Date.parse(start + 'T00:00:00Z')
  const endTime = Date.parse(end + 'T00:00:00Z')
  if (Number.isNaN(startTime) || Number.isNaN(endTime) || endTime < startTime) return 0
  return Math.floor((endTime - startTime) / 86400000) + 1
}
const markdownRenderer = new MarkdownIt({ html: false, breaks: true, linkify: false, typographer: false })
markdownRenderer.validateLink = (url: string) => /^https?:\/\//i.test(url.trim())
const markdownRendererConfig = {
  ALLOW_DATA_ATTR: false,
  ALLOWED_ATTR: ['alt', 'class', 'height', 'href', 'loading', 'referrerpolicy', 'rel', 'src', 'start', 'target', 'title', 'width'],
  ALLOWED_TAGS: ['a', 'blockquote', 'br', 'code', 'del', 'em', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'hr', 'img', 'li', 'ol', 'p', 'pre', 's', 'strong', 'table', 'tbody', 'td', 'tfoot', 'th', 'thead', 'tr', 'ul'],
  ALLOWED_URI_REGEXP: /^https?:\/\//i,
}
markdownRenderer.renderer.rules.link_open = (tokens, index, options, _env, self) => {
  tokens[index].attrSet('target', '_blank')
  tokens[index].attrSet('rel', 'noopener noreferrer')
  return self.renderToken(tokens, index, options)
}
markdownRenderer.renderer.rules.image = (tokens, index, options, _env, self) => {
  tokens[index].attrSet('loading', 'lazy')
  tokens[index].attrSet('referrerpolicy', 'no-referrer')
  return self.renderToken(tokens, index, options)
}
const shareMode = window.location.pathname.startsWith('/s/') && !window.location.pathname.endsWith('.json')
const collaborationMode = window.location.pathname === '/c' || window.location.pathname === '/c/'
const prototypeMode = new URLSearchParams(window.location.search).get('prototype') === '1'
const redesignMode = true

declare global { interface Window { BMap?: any; BMapGL?: any; BMAP_NORMAL_MAP?: any; BMAP_SATELLITE_MAP?: any; _AMapSecurityConfig?: { securityJsCode?: string; serviceHost?: string } } }

const trips = ref<TripSummary[]>([])
const savedTripSortMode = localStorage.getItem('journeyin.tripSort')
const tripSortMode = ref<TripSortMode>(savedTripSortMode === 'date' ? 'date' : 'updated')
const sortedTrips = computed(() => {
  const items = [...trips.value]
  return items.sort((a, b) => {
    if (tripSortMode.value === 'date') {
      // 最近的行程排在最前面（降序）
      const dateOrder = b.start_date.localeCompare(a.start_date) || b.end_date.localeCompare(a.end_date)
      if (dateOrder) return dateOrder
    }
    const updatedA = Date.parse(a.updated_at || '') || 0
    const updatedB = Date.parse(b.updated_at || '') || 0
    return updatedB - updatedA || a.title.localeCompare(b.title)
  })
})
watch(tripSortMode, value => localStorage.setItem('journeyin.tripSort', value))
const selected = ref<TripSummary | null>(null)
const tripDocument = ref<TripDocument | null>(null)
const capabilities = ref<Capabilities | null>(null)
const selectedStopId = ref('')
const selectedSubStopId = ref('')
const selectedLegId = ref('')
const searchParentStopId = ref('')
const weatherLoading = ref(false)
const weatherBatchLoading = ref(false)
// 逐时气象详情：纯只读，不写入 Trip 文档、不产生 revision。
type WeatherDetailTarget = { lat: number; lng: number; crs: string; date: string; timezone: string }
const weatherDetailTarget = ref<WeatherDetailTarget | null>(null)
const weatherDetailPlace = ref('')
const weatherBatchMessage = ref('')
const descriptionEditing = ref(false)
const descriptionDraft = ref('')
const arrivalTimeDraft = ref('')
const departureTimeDraft = ref('')
const descriptionEditorMode = ref<MarkdownEditorMode>('edit')
const descriptionSaving = ref(false)
const pointEditorOpen = ref(false)
const pointEditorTargetID = ref('')
const pointEditorDayID = ref('')
const pointEditorTitleDraft = ref('')
const pointEditorAddressDraft = ref('')
const pointEditorKindDraft = ref('poi')
const pointEditorSaving = ref(false)
const pointEditorTitleInput = ref<HTMLInputElement | null>(null)
const pointUpdateNotice = ref('')
const descriptionFullscreen = ref(false)
const tripDescriptionEditing = ref(false)
const tripDescriptionFullscreen = ref(false)
const tripDescriptionDraft = ref('')
const tripDescriptionEditorMode = ref<MarkdownEditorMode>('edit')
const tripDescriptionSaving = ref(false)
const dailyContentEditingDayID = ref('')
const dailyContentTitleDraft = ref('')
const dailyContentNotesDraft = ref('')
const dailyContentEditorMode = ref<'edit' | 'preview'>('edit')
const dailyContentSaving = ref(false)
const dailyContentNotice = ref('')
const tripDetailsEditing = ref(false)
const tripDetailsTitleDraft = ref('')
const tripDetailsStartDateDraft = ref('')
const tripDetailsEndDateDraft = ref('')
const tripDetailsShowInAtlasDraft = ref(true)

type AtlasStopSummary = {
  id: string
  sequence: number
  title: string
  day_index: number
  point?: Coord & { crs?: string }
}
type AtlasLegSummary = {
  id: string
  from_stop_id: string
  to_stop_id: string
  mode?: string
  distance_m?: number
  duration_s?: number
  geometry?: Array<[number, number]>
  crs?: string
}
type AtlasTripItem = {
  id: string
  title: string
  start_date: string
  end_date: string
  days_count: number
  stops_count: number
  distance_m: number
  duration_s: number
  key_stops: AtlasStopSummary[]
  legs: AtlasLegSummary[]
}
type AtlasSummaryResponse = {
  total_trips: number
  total_days: number
  total_stops: number
  total_distance_m: number
  total_duration_s: number
  trips: AtlasTripItem[]
}

const atlasLoading = ref(false)
const atlasData = ref<AtlasSummaryResponse | null>(null)
const selectedAtlasTripID = ref<string>('')

interface PhotoStatus {
  enabled: boolean
  root_dir?: string
  total_photos?: number
  gps_photos?: number
  scanning?: boolean
  last_scan_at?: string
}

interface PhotoCapture {
  camera_make?: string
  camera_model?: string
  lens_model?: string
  exposure_time_s?: number
  f_number?: number
  iso?: number
  focal_length_mm?: number
  exposure_bias_ev?: number
}

interface PhotoAtlasItem {
  id: string
  file_name: string
  taken_at: string
  lat: number
  lng: number
  thumb_url: string
  preview_url: string
  cache_version: number
  location_source?: 'gps' | 'time_match'
  matched_photo_id?: string
  match_delta_seconds?: number
  capture?: PhotoCapture | null
}

function photoCacheVersion(photo: PhotoAtlasItem) {
  return Number.isFinite(photo.cache_version) ? String(photo.cache_version) : '0'
}
function photoThumbnailURL(photo: PhotoAtlasItem, size = 120) {
  const base = photo.thumb_url || '/api/v1/photos/' + encodeURIComponent(photo.id) + '/thumbnail'
  return base + '?size=' + size + '&v=' + encodeURIComponent(photoCacheVersion(photo))
}
function photoPreviewURL(photo: PhotoAtlasItem, maxEdge: 960 | 1600) {
  const base = photo.preview_url || '/api/v1/photos/' + encodeURIComponent(photo.id) + '/preview'
  return base + '?max_edge=' + maxEdge + '&v=' + encodeURIComponent(photoCacheVersion(photo))
}
function photoOriginalURL(photo: PhotoAtlasItem) {
  return '/api/v1/photos/' + encodeURIComponent(photo.id) + '/file'
}
function photoPreviewCacheKey(photo: PhotoAtlasItem) {
  return photo.id + ':' + photoCacheVersion(photo)
}

function formatPhotoNumber(value: number, maxDigits = 1) {
  return new Intl.NumberFormat('zh-CN', { maximumFractionDigits: maxDigits }).format(value)
}
function formatPhotoShutter(value?: number) {
  if (!value || !Number.isFinite(value) || value <= 0) return ''
  if (value >= 1) return formatPhotoNumber(value, value >= 10 ? 0 : 1) + ' s'
  const denominator = Math.round(1 / value)
  return denominator > 0 ? '1/' + denominator + ' s' : ''
}
function formatPhotoMatchDelta(seconds?: number) {
  if (typeof seconds !== 'number' || !Number.isFinite(seconds) || seconds < 0) return '时间未知'
  if (seconds < 60) return Math.round(seconds) + ' 秒'
  const minutes = Math.round(seconds / 60)
  if (minutes < 60) return minutes + ' 分钟'
  const hours = Math.floor(minutes / 60)
  const remainder = minutes % 60
  return hours + ' 小时' + (remainder ? remainder + ' 分钟' : '')
}
function photoCaptureCore(capture?: PhotoCapture | null) {
  if (!capture) return ''
  const values = [
    capture.focal_length_mm ? formatPhotoNumber(capture.focal_length_mm) + ' mm' : '',
    capture.f_number ? 'f/' + formatPhotoNumber(capture.f_number) : '',
    formatPhotoShutter(capture.exposure_time_s),
    capture.iso ? 'ISO ' + formatPhotoNumber(capture.iso, 0) : '',
  ].filter(Boolean)
  return values.join(' · ')
}
function photoCaptureCamera(capture?: PhotoCapture | null) {
  if (!capture) return ''
  return [capture.camera_make, capture.camera_model].filter(Boolean).join(' ')
}
function photoCaptureDetailsAvailable(capture?: PhotoCapture | null) {
  return Boolean(photoCaptureCamera(capture) || capture?.lens_model || typeof capture?.exposure_bias_ev === 'number')
}
function formatPhotoExposureBias(value?: number) {
  if (typeof value !== 'number' || !Number.isFinite(value)) return ''
  const prefix = value > 0 ? '+' : value < 0 ? '−' : ''
  return prefix + formatPhotoNumber(Math.abs(value)) + ' EV'
}

interface PhotoCluster {
  id: string
  lat: number
  lng: number
  count: number
  cover: PhotoAtlasItem
  photos: PhotoAtlasItem[]
}

const photoStatus = ref<PhotoStatus | null>(null)
const atlasPhotos = ref<PhotoAtlasItem[]>([])
const atlasShowTrips = ref(true)
const atlasShowPhotos = ref<boolean>(localStorage.getItem('journeyin.atlasShowPhotos') !== 'false')
const tripMapShowPhotos = ref<boolean>(localStorage.getItem('journeyin.tripMapShowPhotos') === 'true')
let atlasPhotoMarkers: any[] = []
const selectedPhotoCluster = ref<PhotoCluster | null>(null)
const previewPhotoList = ref<PhotoAtlasItem[]>([])
const previewPhotoIndex = ref<number>(-1)
const previewPhotoLoading = ref<boolean>(false)
const previewPhotoError = ref<boolean>(false)
const previewPhotoLoadingElapsedSeconds = ref(0)
const photoPreviewMaxEdge = ref<960 | 1600>(typeof window !== 'undefined' && window.matchMedia('(max-width: 900px)').matches ? 960 : 1600)
let previewLoadTimer: number | null = null
let previewLoadElapsedTimer: number | null = null
const loadedPhotoMap = ref<Record<string, boolean>>({})
const previewPhoto = computed(() => {
  if (previewPhotoIndex.value >= 0 && previewPhotoIndex.value < previewPhotoList.value.length) {
    const p = previewPhotoList.value[previewPhotoIndex.value]
    const previewEdge = photoPreviewMaxEdge.value
    const cacheKey = photoPreviewCacheKey(p)
    return {
      id: p.id,
      file_name: p.file_name,
      taken_at: p.taken_at,
      cache_key: cacheKey,
      load_key: cacheKey + ':preview-' + previewEdge,
      thumbnail_url: photoThumbnailURL(p),
      preview_url: photoPreviewURL(p, previewEdge),
      original_url: photoOriginalURL(p),
      location_source: p.location_source,
      matched_photo_id: p.matched_photo_id,
      match_delta_seconds: p.match_delta_seconds,
      capture: p.capture || null,
    }
  }
  return null
})
const photoSyncing = ref(false)
const ATLAS_PALETTE = [
  '#24695c',
  '#e56a4d',
  '#0284c7',
  '#8b5cf6',
  '#d97706',
  '#059669',
  '#db2777',
  '#4f46e5',
]

const tripDetailsSaving = ref(false)
const tripDetailsIdempotencyKey = ref('')
const tripDetailsTitleInput = ref<HTMLInputElement | null>(null)
const tripDetailsNotice = ref('')
const historyOpen = ref(false)
const historyLoading = ref(false)
const historySaving = ref(false)
const historyRestoringID = ref('')
const historyDeletingID = ref('')
const historyEntries = ref<TripHistoryEntry[]>([])
const historyLabelDraft = ref('')
const historyMessage = ref('')
const historyError = ref('')
const historyView = ref<TripHistoryEntry | null>(null)
const collaborationToken = ref(collaborationMode ? collaborationTokenFromHash(window.location.hash) : '')
const collaborationTripID = ref('')
const collaborationReady = ref(false)
const collaborationFailure = ref('')
const currentUser = ref<CurrentUser | null>(null)
const isAdmin = computed(() => currentUser.value?.is_admin === true)
const readOnlyView = computed(() => shareMode || Boolean(historyView.value) || (collaborationMode && !collaborationReady.value) || (!collaborationMode && selected.value !== null && !isAdmin.value && selected.value.can_edit !== true))
// 逐时气象走需要登录会话的 /api/v1/weather/detail：
// 分享页与共创页都是匿名凭据（credentials: 'omit'），调用只会拿到 401。
// 因此只在这两类场景之外暴露入口，避免用户点到必然失败的按钮。
const canOpenWeatherDetail = computed(() => !shareMode && !collaborationMode)
const ownerWorkspace = computed(() => !shareMode && !collaborationMode && !historyView.value)
const historyTitle = computed(() => historyView.value?.title || selected.value?.title || tripDocument.value?.title || '行程地图')
const historyDateRange = computed(() => historyView.value ? formatDateRange(historyView.value.start_date, historyView.value.end_date) : selected.value ? formatDateRange(selected.value.start_date, selected.value.end_date) : tripDateRangeFor(tripDocument.value).start ? formatDateRange(tripDateRangeFor(tripDocument.value).start, tripDateRangeFor(tripDocument.value).end) : '')
const stopDateEditing = ref(false)
const stopDateDraftDayID = ref('')
const stopDateSaving = ref(false)
const selectedDay = ref<number | 'all'>('all')
const loading = ref(false)
const detailLoading = ref(false)
const error = ref('')
let errorDismissTimer: number | null = null
watch(error, (newVal) => {
  if (errorDismissTimer !== null) window.clearTimeout(errorDismissTimer)
  if (newVal) {
    errorDismissTimer = window.setTimeout(() => {
      error.value = ''
    }, 7000)
  }
})
function closeError() {
  if (errorDismissTimer !== null) window.clearTimeout(errorDismissTimer)
  error.value = ''
}

let noticeDismissTimer: number | null = null
watch(tripDetailsNotice, (newVal) => {
  if (noticeDismissTimer !== null) window.clearTimeout(noticeDismissTimer)
  if (newVal) {
    noticeDismissTimer = window.setTimeout(() => {
      tripDetailsNotice.value = ''
    }, 6000)
  }
})
function closeNotice() {
  if (noticeDismissTimer !== null) window.clearTimeout(noticeDismissTimer)
  tripDetailsNotice.value = ''
}
const mapError = ref('')
const mapWarning = ref('')
const mapReady = ref(false)
const mapContainer = ref<HTMLElement | null>(null)
const tripListScroll = ref<HTMLElement | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
const shareURL = ref('')
const shareID = ref('')
const shareExpiresAt = ref('')
const shareCopyMessage = ref('')
const shareNoticeVisible = ref(false)
const shareNoticeTitle = ref('只读分享已创建')
const shareModalOpen = ref(false)
const shareTransferDialogOpen = ref(false)
const shareBundleDialogOpen = ref(false)
const shareImportDialogOpen = ref(false)
const shareKind = ref<'readonly' | 'collaboration'>('readonly')
const collaborationExpiryDays = ref(7)
const collaborationShares = ref<CollaborationShareSummary[]>([])
const collaborationShareURLs = ref<Record<string, string>>({})
const collaborationSharingLoading = ref(false)
const collaborationShareCreating = ref(false)
const collaborationShareCopyingID = ref('')
const collaborationShareMessage = ref('')
watch(shareModalOpen, open => { if (!open) collaborationShareURLs.value = {} })
watch(shareKind, kind => { if (kind !== 'collaboration') collaborationShareURLs.value = {} })
const shareExpiryType = ref<'1d' | '7d' | '30d' | '90d' | 'permanent' | 'custom'>('7d')
const shareCustomDays = ref(30)
const shareGenerating = ref(false)
const posterModalOpen = ref(false)
const animationModalOpen = ref(false)
const actionLoading = ref(false)
const settingsOpen = ref(false)
type SettingsSection = 'appearance' | 'connection' | 'maps' | 'weather' | 'photos' | 'search' | 'sharing' | 'mcp' | 'users' | 'about'
type MarkdownEditorMode = 'edit' | 'preview'
const settingsSection = ref<SettingsSection>('appearance')
const managedUsers = ref<AdminUser[]>([])
const managedUsersLoading = ref(false)
const managedUsersSaving = ref(false)
const managedUsersMessage = ref('')
const managedUsersError = ref('')
const editingManagedUserID = ref('')
const managedUserFormOpen = ref(false)
const managedUsernameDraft = ref('')
const managedPasswordDraft = ref('')
const managedNewPasswordDraft = ref('')
const managedRoleDraft = ref<'admin' | 'user'>('user')
const managedAccessModeDraft = ref<UserAccessMode>('read_only')
const managedRoleOptions = [
  { value: 'user', label: '普通用户' },
  { value: 'admin', label: '管理员' },
]
const managedAccessModeOptions = [
  { value: 'read_only', label: '只读（查看所有行程）' },
  { value: 'selected_trip_edit', label: '指定行程可编辑（其他行程只读）' },
  { value: 'all_trips_edit', label: '所有行程可编辑' },
]
const managedEnabledDraft = ref(true)
const managedEditableTripIDsDraft = ref<string[]>([])
const managedTripSearchDraft = ref('')
const managedEditableTripOptions = computed(() => {
  const query = managedTripSearchDraft.value.trim().toLocaleLowerCase()
  if (!query) return trips.value
  return trips.value.filter(trip => `${trip.title} ${trip.id} ${trip.start_date} ${trip.end_date}`.toLocaleLowerCase().includes(query))
})
const managedSelectedEditableTrips = computed(() => {
  const selected = new Set(managedEditableTripIDsDraft.value)
  return trips.value.filter(trip => selected.has(trip.id))
})
const tokenUserID = ref('')
const userAPITokens = ref<AdminUserToken[]>([])
const userAPITokenNameDraft = ref('MCP Agent')
const newlyCreatedUserToken = ref('')
const newTripOpen = ref(false)
const authOpen = ref(false)
const loginUsername = ref('')
const loginPassword = ref('')
const loginMessage = ref('')
const loginLoading = ref(false)
const canCreateTrips = computed(() => currentUser.value?.is_admin === true || currentUser.value?.access_mode === 'all_trips_edit')
const shareableTrips = computed(() => trips.value.filter(trip => isAdmin.value || trip.can_edit === true))
const canShareBundles = computed(() => shareableTrips.value.length > 0)
const authTokenInput = ref(localStorage.getItem('journeyin.apiToken') || '')
const serverURL = ref(window.location.origin)
const theme = ref<Theme>((localStorage.getItem('journeyin.theme') as Theme) || 'system')
const storedLightPalette = localStorage.getItem('journeyin.lightPalette')
const lightPalette = ref<LightPalette>(storedLightPalette === 'cloud' || storedLightPalette === 'mist' ? storedLightPalette : 'paper')
const storedDarkPalette = localStorage.getItem('journeyin.darkPalette')
const darkPalette = ref<DarkPalette>(storedDarkPalette === 'near-black' || storedDarkPalette === 'soft-charcoal' ? storedDarkPalette : 'graphite')
const newTitle = ref('我的旅行规划')
const newStartDate = ref(new Date().toISOString().slice(0, 10))
const newEndDate = ref(new Date().toISOString().slice(0, 10))
const newTimezone = ref('Asia/Shanghai')
const newDescription = ref('')
const settingsMessage = ref('')
const settingsData = ref<KeySettings | null>(null)
const defaultMapProvider = ref<'baidu' | 'amap'>(localStorage.getItem('journeyin.mapProvider') === 'baidu' ? 'baidu' : 'amap')
const baiduBrowserKeyInput = ref('')
const baiduServerKeyInput = ref('')
const amapJSKeyInput = ref('')
const amapServerKeyInput = ref('')
const amapSecurityJSCodeInput = ref('')
const poiProviderPriority = ref<'amap' | 'baidu'>('amap')
const photosRootDirInput = ref('')
const photoMatchMissingGPS = ref(false)
const photoMatchWindowMinutes = ref('30')
const photoMatchAcrossDevices = ref(false)
const defaultWeatherProvider = ref<'auto' | 'openmeteo' | 'qweather' | 'caiyun' | 'amap' | 'baidu'>('auto')
const qweatherKeyInput = ref('')
const qweatherHostInput = ref('')
const caiyunTokenInput = ref('')
const localDirectoryCount = ref(0)
const settingsSaving = ref(false)
const mcpTokenVisible = ref(false)
const mcpEndpointCopied = ref(false)
const mcpTokenCopied = ref(false)
const mcpEndpointPath = computed(() => settingsData.value?.mcp?.http_endpoint || capabilities.value?.mcp?.http_endpoint || '/mcp')
const mcpFullEndpoint = computed(() => {
  const endpoint = mcpEndpointPath.value
  const origin = serverURL.value ? serverURL.value.replace(/\/+$/, '') : window.location.origin
  return origin + endpoint
})
const mcpTokenValue = computed(() => settingsData.value?.mcp?.token || '')
const mcpTokenConfigured = computed(() => Boolean(settingsData.value?.mcp?.token_configured ?? (capabilities.value?.mcp?.token_configured || mcpTokenValue.value)))
const panelOpen = ref(localStorage.getItem('journeyin.panelOpen') !== 'false')
const panelCollapsed = ref(localStorage.getItem('journeyin.panelCollapsed') === 'true')
const mobileMapToolsOpen = ref(false)
const detailCollapsed = ref(localStorage.getItem('journeyin.detailCollapsed') === 'true')
const tripView = ref<'list' | 'detail' | 'atlas' | 'radar'>('list')
type SheetBreakpoint = 'peek' | 'half' | 'expanded'
type JourneyLayer = 'list' | 'trip' | 'stop' | 'substop' | 'atlas' | 'radar'
const sheetBreakpoint = ref<SheetBreakpoint>('half')
type JourneySection = 'overview' | 'itinerary'
const journeySection = ref<JourneySection>('itinerary')
const tripMenuID = ref('')
const detailMoreOpen = ref(false)
const sheetDragActive = ref(false)
const sheetDragHeight = ref<number | null>(null)
const sheetDragStyle = computed<Record<string, string> | undefined>(() => {
  if (sheetDragHeight.value === null) return undefined
  return {
    height: sheetDragHeight.value + 'px',
    maxHeight: 'none',
    top: sheetDragActive.value ? 'auto' : sheetBreakpoint.value === 'expanded' ? '60px' : 'auto',
  }
})
const navigationApplying = ref(false)
let navigationSequence = 0
const mapType = ref<'normal' | 'satellite'>((localStorage.getItem('journeyin.mapType') as 'normal' | 'satellite') || 'normal')

export type RouteColorTheme = 'teal' | 'orange' | 'blue' | 'magenta'
export interface RouteColorPreset {
  id: RouteColorTheme
  label: string
  normalColor: string
  satelliteColor: string
  desc: string
}
const ROUTE_COLOR_PRESETS: Record<RouteColorTheme, RouteColorPreset> = {
  teal: {
    id: 'teal',
    label: '经典青绿',
    normalColor: '#24695c',
    satelliteColor: '#ff6b35',
    desc: '系统默认。标准图下为优雅墨绿（#24695c）；开启自动高对比后，卫星图自动适配为高亮落日暖橙（#ff6b35），避免融入草原或森林。',
  },
  orange: {
    id: 'orange',
    label: '落日暖橙',
    normalColor: '#ff6b35',
    satelliteColor: '#ff5722',
    desc: '全天候高对比度推荐。无论绿草、雪山还是暗色路网均一眼可见，户外与越野规划首选。',
  },
  blue: {
    id: 'blue',
    label: '极光天蓝',
    normalColor: '#0284c7',
    satelliteColor: '#00d2ff',
    desc: '清爽冷光风格。标准图下为深天蓝（#0284c7），卫星图下呈现电光青蓝（#00d2ff）。',
  },
  magenta: {
    id: 'magenta',
    label: '探险洋红',
    normalColor: '#e11d48',
    satelliteColor: '#f43f5e',
    desc: '运动轨迹经典配色（如 Strava 风格）。自然界极少存在大面积洋红色地貌，绝不与任何卫星底图撞色。',
  },
}
const ROUTE_COLOR_PRESETS_LIST: RouteColorPreset[] = [
  ROUTE_COLOR_PRESETS.teal,
  ROUTE_COLOR_PRESETS.orange,
  ROUTE_COLOR_PRESETS.blue,
  ROUTE_COLOR_PRESETS.magenta,
]
const routeColorTheme = ref<RouteColorTheme>(
  (localStorage.getItem('journeyin.routeColorTheme') as RouteColorTheme) || 'teal'
)
const routeSatelliteContrast = ref<boolean>(
  localStorage.getItem('journeyin.routeSatelliteContrast') !== 'false'
)
const currentRouteThemeDesc = computed(() => {
  const p = ROUTE_COLOR_PRESETS[routeColorTheme.value] || ROUTE_COLOR_PRESETS.teal
  return p.desc
})

function setRouteColorTheme(theme: RouteColorTheme) {
  if (routeColorTheme.value === theme) return
  routeColorTheme.value = theme
  localStorage.setItem('journeyin.routeColorTheme', theme)
  if (tripView.value === 'atlas') {
    void renderAtlasMap(true)
  } else {
    void renderMap({ preserveView: true })
  }
}

function toggleRouteSatelliteContrast() {
  routeSatelliteContrast.value = !routeSatelliteContrast.value
  localStorage.setItem('journeyin.routeSatelliteContrast', String(routeSatelliteContrast.value))
  if (tripView.value === 'atlas') {
    void renderAtlasMap(true)
  } else {
    void renderMap({ preserveView: true })
  }
}

function getRoutePolylineStyle(options?: { isSelected?: boolean; legId?: string }) {
  const isSatellite = mapType.value === 'satellite'
  const isSelected = Boolean(options?.isSelected || (options?.legId && selectedLegId.value === options.legId))
  const preset = ROUTE_COLOR_PRESETS[routeColorTheme.value] || ROUTE_COLOR_PRESETS.teal

  let coreColor = preset.normalColor
  if (isSatellite && routeSatelliteContrast.value) {
    coreColor = preset.satelliteColor
  }

  // 轮廓描边：卫星图使用深色底边（#0f172a）提供荧光反差；标准矢量图使用纯白微边（#ffffff）隔开路网
  const outlineColor = isSatellite ? '#0f172a' : '#ffffff'
  const outlineOpacity = isSatellite ? 0.88 : 0.95
  const strokeOpacity = isSelected ? 1.0 : (isSatellite ? 0.95 : 0.85)
  const strokeWeight = isSelected ? 6.5 : (isSatellite ? 5.5 : 5)
  const borderWeight = isSelected ? 2.5 : 2

  return {
    strokeColor: coreColor,
    strokeWeight,
    strokeOpacity,
    outlineColor,
    outlineOpacity,
    borderWeight,
    hasOutline: true,
  }
}
type MapLabelMode = 'auto' | 'always' | 'none'
const mapLabelMode = ref<MapLabelMode>((localStorage.getItem('journeyin.mapLabelMode') as MapLabelMode) || (localStorage.getItem('journeyin.mapLabels') === 'false' ? 'none' : 'auto'))
const showMapLabels = computed(() => mapLabelMode.value !== 'none')
const mapScale = ref<{ width: number; label: string } | null>(null)
const mapPickMode = ref(false)
const mapPickOpen = ref(false)
const mapPickTitle = ref('')
const mapPickAddress = ref('')
const mapPickDayID = ref('')
const mapPickLocation = ref<Coord & { crs: string } | null>(null)
const mapPickTargetID = ref('')
type MapPickKind = 'stop' | 'substop'
const mapPickKind = ref<MapPickKind>('stop')
const mapPickCategory = ref('poi')
const mapPickParentStopId = ref<string>('')
const panelMode = ref<'journey' | 'search'>('journey')
const searchQuery = ref('')
const searchRegion = ref('')
const searchCategory = ref<'all' | '旅游景点' | '酒店' | '餐饮'>('all')
const searchPointCategory = ref('poi')
const searchResults = ref<PlaceCandidate[]>([])
const selectedSearchResultIndex = ref(-1)
const searchResultMarkers: any[] = []
const searchLoading = ref(false)
const searchMessage = ref('')
type LocationSearchMode = 'add' | 'repair'
const locationSearchMode = ref<LocationSearchMode>('add')
const locationSearchTargetID = ref('')
const locationSearchTargetDayID = ref('')
const locationSearchTitleDraft = ref('')
const planningMode = ref<TravelMode>('walking')
const planningStrategy = ref('32')
const planningProvider = ref<'baidu' | 'amap'>(localStorage.getItem('journeyin.planningProvider') === 'baidu' ? 'baidu' : 'amap')
const selectedMapProvider = ref<'baidu' | 'amap'>(localStorage.getItem('journeyin.mapProvider') === 'baidu' ? 'baidu' : 'amap')
const supportsDrivingStrategy = computed(() => planningProvider.value === 'amap')
const availableDrivingStrategyOptions = computed(() => supportsDrivingStrategy.value ? drivingStrategyOptions : [])
const planningLoading = ref(false)
watch([planningProvider, planningMode], () => {
  if (planningMode.value !== 'driving' || !supportsDrivingStrategy.value) planningStrategy.value = ''
  else if (!drivingStrategyOptions.some(option => option.value === planningStrategy.value)) planningStrategy.value = drivingStrategyOptions[0]?.value || ''
})
const reorderMessage = ref('')
const reorderMode = ref(false)
let mapInstance: any = null
let mapAPI: any = null
let mapScriptPromise: Promise<void> | null = null
let amapScriptPromise: Promise<void> | null = null
let mapOverlays: any[] = []
let currentStopMarkers: any[] = []
let weatherLabelOverlays: any[] = []
let weatherLabelExpiryTimer: number | null = null
let atlasStopMarkers: any[] = []
let atlasTripLabels: any[] = []
let radarMonitorMarkers: any[] = []
let radarMonitorLabels: any[] = []
let amapSatelliteLayer: any = null
let mediaQuery: MediaQueryList | null = null
let mapReadyTimer: number | null = null
let loadedMapKey = ''
let loadedAMapKey = ''
let mapRenderVersion = 0
let mapFocusVersion = 0
let queuedMapRender: Promise<void> | null = null
let queuedMapRenderPreserveView = false

const baiduKey = computed(() => capabilities.value?.map_providers?.baidu?.browser_key || '')
const amapKey = computed(() => capabilities.value?.map_providers?.amap?.browser_key || '')
const key = computed(() => selectedMapProvider.value === 'amap' ? amapKey.value : baiduKey.value)
const keyConfigured = computed(() => Boolean(key.value))
const mapProviderLabel = computed(() => selectedMapProvider.value === 'amap' ? '高德地图' : '百度地图')
function hasUsableRoute(document: TripDocument | null, provider: 'baidu' | 'amap', mode?: TravelMode) {
  return Boolean(document?.days.some(day => (day.legs || []).some(leg => (leg.snapshots || []).some(snapshot => snapshot.provider === provider && (!mode || !snapshot.mode || snapshot.mode === mode) && (snapshot.geometry?.length || 0) > 1))))
}
function firstRouteMode(document: TripDocument | null, provider: 'baidu' | 'amap'): TravelMode | null {
  for (const day of document?.days || []) for (const leg of day.legs || []) for (const snapshot of leg.snapshots || []) {
    if (snapshot.provider !== provider || (snapshot.geometry?.length || 0) < 2) continue
    if (snapshot.mode === 'driving' || snapshot.mode === 'walking' || snapshot.mode === 'cycling' || snapshot.mode === 'transit') return snapshot.mode
  }
  return null
}
function syncProviderFromDocument(document: TripDocument | null) {
  const preferred = document?.map?.preferred_provider
  let provider = preferred === 'baidu' || preferred === 'amap' ? preferred : defaultMapProvider.value
  if (!hasUsableRoute(document, provider)) {
    const alternate = provider === 'amap' ? 'baidu' : 'amap'
    if (hasUsableRoute(document, alternate)) provider = alternate
  }
  const configuredMode = document?.map?.default_mode
  let mode: TravelMode = configuredMode === 'driving' || configuredMode === 'walking' || configuredMode === 'cycling' || configuredMode === 'transit' ? configuredMode : planningMode.value
  if (!hasUsableRoute(document, provider, mode)) mode = firstRouteMode(document, provider) || mode
  const changed = selectedMapProvider.value !== provider
  selectedMapProvider.value = provider
  planningProvider.value = provider
  planningMode.value = mode
  if (changed) resetMapSDK()
}
const visibleDays = computed(() => {
  if (!tripDocument.value) return []
  return selectedDay.value === 'all' ? tripDocument.value.days : tripDocument.value.days.filter((_, index) => index + 1 === selectedDay.value)
})
const tripMapPhotoMatches = computed(() => {
  if (!tripMapShowPhotos.value || !isAdmin.value || !ownerWorkspace.value || !photoStatus.value?.enabled || !tripDocument.value) return []
  const days = visibleDays.value
  if (!days.length) return []
  return atlasPhotos.value.filter(photo => {
    const photoDate = localDateInTimezone(photo.taken_at, tripDocument.value!.timezone)
    return photoDate && days.some(day => isCalendarDateWithinDays(photoDate, day.date, 1))
  })
})
const selectedDailyOverviewDay = computed(() => {
  if (!tripDocument.value || selectedDay.value === 'all') return null
  return tripDocument.value.days[selectedDay.value - 1] || null
})
const tripDayOptions = computed(() => (tripDocument.value?.days || []).map((day, index) => ({ value: day.id, label: 'D' + (index + 1) + ' · ' + formatDate(day.date), description: day.title || '第 ' + (index + 1) + ' 天' })))
const mapPickAvailableParentStops = computed(() => {
  if (!tripDocument.value || !mapPickDayID.value) return []
  const targetDay = tripDocument.value.days.find(d => d.id === mapPickDayID.value)
  return targetDay?.stops || []
})
const mapPickParentStopOptions = computed(() => {
  return mapPickAvailableParentStops.value.map((stop, idx) => ({
    value: stop.id,
    label: String(idx + 1).padStart(2, '0') + '. ' + stop.title,
    description: stop.address || (stop.children?.length ? stop.children.length + ' 个子地点' : '无子地点')
  }))
})
const mapPickParentStopTitle = computed(() => {
  if (!mapPickParentStopId.value) return ''
  return findPlanningPoint(mapPickParentStopId.value)?.title || ''
})
function orderedStops(stops: Stop[]) { return [...stops].sort((a, b) => a.sequence - b.sequence) }
function orderedSubStops(stops: SubStop[]) { return [...stops].sort((a, b) => a.sequence - b.sequence) }
const visibleStops = computed(() => visibleDays.value.flatMap(day => orderedStops(day.stops || [])))
const carryOverStop = computed<Stop | null>(() => {
  if (!tripDocument.value || selectedDay.value === 'all' || selectedDay.value <= 1) return null
  const previousDay = tripDocument.value.days[selectedDay.value - 2]
  const previousStops = orderedStops(previousDay?.stops || [])
  return previousStops[previousStops.length - 1] || null
})
const mapStops = computed(() => {
  const carryOver = carryOverStop.value
  if (!carryOver || !visibleStops.value.length || visibleStops.value.some(stop => stop.id === carryOver.id)) return visibleStops.value
  return [carryOver, ...visibleStops.value]
})
// 单日地图同时展示当天每个主规划点的子规划点；全程视图保持仅展开当前主点，避免全程地图过密。
const mapSubStops = computed(() => {
  if (selectedDay.value === 'all') {
    return (selectedStop.value?.children || []).map(child => ({ child, parent: selectedStop.value! }))
  }
  return visibleStops.value.flatMap(parent => orderedSubStops(parent.children || []).map(child => ({ child, parent })))
})
// 让自动避让在主点、跨日衔接点及子点之间统一计算，而不是各自独立计算后互相遮挡。
const mapLabelPoints = computed<(Stop | SubStop)[]>(() => [...mapStops.value, ...mapSubStops.value.map(item => item.child)])
const visibleRouteSummary = computed(() => {
  let distanceM = 0; let durationS = 0; let segments = 0; let zeroSegments = 0
  for (const day of visibleDays.value) for (const leg of day.legs || []) {
    const snapshot = chooseSnapshotMetadata(leg, selectedMapProvider.value, planningMode.value)
    if (!snapshot) continue
    if (!snapshot.geometry || snapshot.geometry.length < 2) {
      if (snapshot.source === 'journeyin-same-location') zeroSegments++
      continue
    }
    distanceM += snapshot.distance_m || 0; durationS += snapshot.duration_s || 0; segments++
  }
  return { distanceM, durationS, segments, zeroSegments }
})
const hasCarryOverRoute = computed(() => {
  const carryOver = carryOverStop.value
  return Boolean(carryOver && visibleDays.value.some(day => (day.legs || []).some(leg => leg.from_stop_id === carryOver.id && chooseSnapshot(leg, selectedMapProvider.value, planningMode.value))))
})
function routeEligibleStops(stops: Stop[]) {
  return orderedStops(stops).filter(stop => !stop.exclude_from_route)
}
function canPlanDay(day: Day) {
  const stops = routeEligibleStops(day.stops || [])
  if (stops.length >= 2) return true
  if (stops.length !== 1 || !tripDocument.value) return false
  const dayIndex = tripDocument.value.days.indexOf(day)
  return dayIndex > 0 && routeEligibleStops(tripDocument.value.days[dayIndex - 1].stops || []).length > 0
}
const plannableDays = computed(() => visibleDays.value.filter(canPlanDay))
const selectedStop = computed(() => visibleStops.value.find(stop => stop.id === selectedStopId.value) || null)
const selectedSubStop = computed(() => selectedStop.value?.children?.find(child => child.id === selectedSubStopId.value) || null)
const selectedTarget = computed<Stop | SubStop | null>(() => selectedSubStop.value || selectedStop.value || null)
const selectedPointNavigation = computed(() => {
  const target = selectedTarget.value
  if (!target) return { index: -1, total: 0 }
  const siblings: Array<Stop | SubStop> = selectedSubStop.value && selectedStop.value
    ? orderedSubStops(selectedStop.value.children || [])
    : visibleStops.value
  return { index: siblings.findIndex(point => point.id === target.id), total: siblings.length }
})
const unlocatedMainStops = computed(() => (tripDocument.value?.days || []).flatMap(day => day.stops || []).filter(stop => !pointFor(stop)))
const unlocatedRouteStops = computed(() => unlocatedMainStops.value.filter(stop => !stop.exclude_from_route))
const unlocatedPlanningPoints = computed(() => (tripDocument.value?.days || []).flatMap(day => (day.stops || []).flatMap(stop => [stop, ...(stop.children || [])])).filter(stop => !pointFor(stop)))
const canPlanRoutes = computed(() => plannableDays.value.length > 0 && unlocatedRouteStops.value.length === 0)
function tripDateRangeFor(document: TripDocument | null, summary: TripSummary | null = selected.value) {
  return {
    start: document?.date_range?.start || summary?.start_date || document?.days[0]?.date || '',
    end: document?.date_range?.end || summary?.end_date || document?.days[document.days.length - 1]?.date || '',
  }
}
function planningPointCount(day: Day) {
  return (day.stops || []).reduce((count, stop) => count + 1 + (stop.children?.length || 0), 0)
}
const tripDetailsTitleCount = computed(() => Array.from(tripDetailsTitleDraft.value).length)
const tripDetailsDayCount = computed(() => inclusiveDayCount(tripDetailsStartDateDraft.value, tripDetailsEndDateDraft.value))
const tripDetailsOriginalDateRange = computed(() => tripDateRangeFor(tripDocument.value, selected.value))
const tripDetailsDateChanged = computed(() => Boolean(tripDetailsStartDateDraft.value && tripDetailsEndDateDraft.value) && (tripDetailsStartDateDraft.value !== tripDetailsOriginalDateRange.value.start || tripDetailsEndDateDraft.value !== tripDetailsOriginalDateRange.value.end))
const tripDetailsRemovedDays = computed(() => {
  const days = tripDocument.value?.days || []
  const count = tripDetailsDayCount.value
  return count > 0 && count < days.length ? days.slice(count) : []
})
const tripDetailsBlockingDays = computed(() => tripDetailsRemovedDays.value.filter(day => planningPointCount(day) > 0))
const tripDetailsDateError = computed(() => {
  const start = tripDetailsStartDateDraft.value
  const end = tripDetailsEndDateDraft.value
  if (!start || !end) return '请选择开始日期和结束日期'
  const count = tripDetailsDayCount.value
  if (count <= 0) return '请输入有效的日期范围'
  if (count > 60) return '行程最多支持 60 天'
  return ''
})
const tripDetailsDateHint = computed(() => {
  if (!tripDetailsDateChanged.value || tripDetailsDateError.value) return ''
  const currentDays = tripDocument.value?.days.length || 0
  const nextDays = tripDetailsDayCount.value
  if (nextDays > currentDays) return '保存后会按 D1、D2 的顺序保留现有安排，并新增 ' + (nextDays - currentDays) + ' 个空白日。'
  if (nextDays < currentDays) return '保存后会移除末尾 ' + (currentDays - nextDays) + ' 个日期；包含规划点的日期不能被移除。'
  return '现有安排会按 D1、D2 的顺序对应到新的开始日期。'
})
const tripDetailsCanSave = computed(() => Boolean(selected.value && tripDocument.value && tripDetailsTitleDraft.value.trim() && !tripDetailsDateError.value && !tripDetailsBlockingDays.value.length && !tripDetailsSaving.value))
function stopDate(stop: Stop | SubStop) {
  const day = tripDocument.value?.days.find(item => item.stops.some(stopItem => stopItem.id === stop.id || stopItem.children?.some(child => child.id === stop.id)))
  return formatDate(day?.date) || '日期待定'
}
function dayForStop(stop: Stop | SubStop) { return tripDocument.value?.days.find(day => day.stops.some(item => item.id === stop.id || item.children?.some(child => child.id === stop.id))) || null }
function planningPointWeatherPreview(stop: Stop | SubStop) {
  const day = dayForStop(stop)
  const timezone = tripDocument.value?.timezone
  return day && timezone ? formatDayWeatherBadge(stop.weather, day.date, Date.now(), timezone) : ''
}
function planningPointDescriptionPreview(stop: Stop | SubStop) {
  return shortMarkdownPreview(stop.description_markdown)
}
function stopTime(stop: Stop | SubStop) {
  const arrival = stop.time_window?.arrival?.trim() || ''
  const departure = stop.time_window?.departure?.trim() || ''
  if (!arrival && !departure) return ''
  if (arrival && departure) return arrival + ' — ' + departure
  return arrival || departure
}

function beginEditStopDate() {
  if (readOnlyView.value || selectedSubStop.value || !selectedStop.value) return
  stopDateDraftDayID.value = dayForStop(selectedStop.value)?.id || ''
  stopDateEditing.value = Boolean(stopDateDraftDayID.value)
}
function cancelEditStopDate() {
  stopDateEditing.value = false
  stopDateDraftDayID.value = ''
}
async function saveStopDate() {
  if (!selected.value || !tripDocument.value || !selectedStop.value) return
  const stop = selectedStop.value
  const sourceDay = dayForStop(stop)
  const targetDay = tripDocument.value.days.find(day => day.id === stopDateDraftDayID.value)
  if (!sourceDay || !targetDay) { error.value = '无法确定规划点日期'; return }
  if (sourceDay.id === targetDay.id) { cancelEditStopDate(); return }
  const stopID = stop.id
  const previousDay = selectedDay.value
  const targetDayIndex = tripDocument.value.days.indexOf(targetDay)
  stopDateSaving.value = true
  error.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/days/' + encodeURIComponent(sourceDay.id) + '/stops/' + encodeURIComponent(stopID) + '/move', { method: 'POST', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + selected.value.revision, 'Prefer': 'return=delta' }, body: JSON.stringify({ target_day_id: targetDay.id }) })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '修改规划点日期失败')
    applyTripPayload(payload)
    selectedStopId.value = stopID
    selectedSubStopId.value = ''
    if (previousDay !== 'all' && targetDayIndex >= 0) selectedDay.value = targetDayIndex + 1
    cancelEditStopDate()
    reorderMessage.value = '规划点已移动到 D' + (targetDayIndex + 1)
    syncNavigationURL('replace')
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '修改规划点日期失败' } finally { stopDateSaving.value = false }
}
const themeLabel = computed(() => theme.value === 'system' ? '跟随系统' : theme.value === 'dark' ? '深色' : '浅色')
const displayVersion = computed(() => capabilities.value?.version || APP_VERSION)

function collaborationRequestPath(input: RequestInfo | URL) {
  if (!collaborationMode) return null
  return collaborationAPIPath(input, collaborationTripID.value, window.location.origin)
}
function apiFetch(input: RequestInfo | URL, init: RequestInit = {}) {
  const headers = new Headers(init.headers)
  let requestInput: RequestInfo | URL = input
  let credentials: RequestCredentials = 'same-origin'
  if (collaborationMode) {
    const collaborationPath = collaborationRequestPath(input)
    headers.delete('Authorization')
    if (collaborationPath) requestInput = collaborationPath
    else credentials = 'omit'
  } else {
    const token = authTokenInput.value.trim()
    if (token) headers.set('Authorization', 'Bearer ' + token)
  }
  return fetch(requestInput, { ...init, headers, credentials }).then(response => {
    if (response.status === 410 && collaborationMode) {
      collaborationReady.value = false
      collaborationFailure.value = '共创链接已过期或撤销，当前无法继续编辑'
      error.value = collaborationFailure.value
    }
    if (response.status === 401 && collaborationMode) {
      collaborationReady.value = false
      collaborationFailure.value = '共创会话已失效，请重新打开收到的共创链接'
      error.value = collaborationFailure.value
    }
    if (response.status === 401 && !collaborationMode) { authOpen.value = true; settingsMessage.value = '当前服务需要登录令牌' }
    return response
  })
}

type NavigationURLState = {
  layer: JourneyLayer
  tripID?: string
  stopID?: string
  subStopID?: string
  day?: number | 'all'
  sheet?: SheetBreakpoint
}

type JourneyHistoryState = { journeyin?: NavigationURLState & { depth: number; overlayGuard?: number } }

// 所有会遮挡当前页面的弹层、抽屉、菜单与编辑态都按打开顺序压入返回栈。
// 历史栈中只额外保留一条守卫记录（overlayGuard），返回时逐级关闭栈顶弹层。
const backLayerStack: string[] = []
let overlayGuardSequence = 0
let overlayGuardActiveId = 0
let pendingOverlayGuardPop = false
let guardReconcileScheduled = false
let guardReconcileSuppressed = false
type PendingNavigationWrite = { mode: 'push' | 'replace'; state: NavigationURLState; url: string }
const pendingNavigationWrites: PendingNavigationWrite[] = []

function validSheet(value: string | null): SheetBreakpoint {
  return value === 'peek' || value === 'expanded' ? value : 'half'
}

function readNavigationURL(): NavigationURLState {
  const params = new URLSearchParams(window.location.search)
  const tripID = params.get('trip') || undefined
  const stopID = params.get('stop') || undefined
  const subStopID = params.get('substop') || undefined
  const viewValue = params.get('view')
  const dayValue = params.get('day')
  const parsedDay = dayValue && dayValue !== 'all' ? Number(dayValue) : 'all'
  const day = parsedDay === 'all' || Number.isInteger(parsedDay) && parsedDay > 0 ? parsedDay : 'all'
  const layer: JourneyLayer = subStopID ? 'substop' : stopID ? 'stop' : tripID ? 'trip' : viewValue === 'atlas' ? 'atlas' : viewValue === 'radar' ? 'radar' : 'list'
  return { layer, tripID, stopID, subStopID, day, sheet: validSheet(params.get('sheet')) }
}

function currentNavigationState(): NavigationURLState {
  if (tripView.value === 'detail' && selected.value) {
    return {
      layer: selectedSubStopId.value ? 'substop' : selectedStopId.value ? 'stop' : 'trip',
      tripID: selected.value.id,
      stopID: selectedStopId.value || undefined,
      subStopID: selectedSubStopId.value || undefined,
      day: selectedDay.value,
      sheet: sheetBreakpoint.value,
    }
  }
  if (tripView.value === 'atlas') return { layer: 'atlas' }
  if (tripView.value === 'radar') return { layer: 'radar' }
  return { layer: 'list' }
}

function buildNavigationURL(state: NavigationURLState) {
  const url = new URL(window.location.href)
  for (const key of ['view', 'trip', 'stop', 'substop', 'day', 'sheet']) url.searchParams.delete(key)
  if (state.layer === 'atlas' || state.layer === 'radar') {
    url.searchParams.set('view', state.layer)
  } else if (state.tripID && state.layer !== 'list') {
    url.searchParams.set('trip', state.tripID)
    if (state.stopID) url.searchParams.set('stop', state.stopID)
    if (state.subStopID) url.searchParams.set('substop', state.subStopID)
    if (state.day !== undefined) url.searchParams.set('day', String(state.day))
    if (state.sheet) url.searchParams.set('sheet', state.sheet)
  }
  return url.toString()
}

function currentHistoryEntry(): JourneyHistoryState['journeyin'] | null {
  return (window.history.state as JourneyHistoryState | null)?.journeyin || null
}

function pushOverlayHistoryGuard() {
  if (typeof window === 'undefined') return
  const current = currentHistoryEntry()
  if (current?.overlayGuard) {
    overlayGuardActiveId = current.overlayGuard
    return
  }
  overlayGuardSequence += 1
  const base: NavigationURLState & { depth: number } = current ? { ...current } : { ...readNavigationURL(), depth: 0 }
  delete (base as { overlayGuard?: number }).overlayGuard
  window.history.pushState({ journeyin: { ...base, overlayGuard: overlayGuardSequence } }, '', window.location.href)
  overlayGuardActiveId = overlayGuardSequence
}

function writeNavigationHistoryEntryNow(mode: 'push' | 'replace', state: NavigationURLState, url: string) {
  const current = currentHistoryEntry()
  const onGuard = Boolean(current?.overlayGuard)
  const depth = current?.depth || 0
  if (mode === 'push' && !onGuard) {
    window.history.pushState({ journeyin: { ...state, depth: depth + 1 } }, '', url)
  } else if (mode === 'push' && onGuard) {
    window.history.replaceState({ journeyin: { ...state, depth: depth + 1 } }, '', url)
    overlayGuardActiveId = 0
  } else {
    window.history.replaceState({ journeyin: { ...state, depth } }, '', url)
    if (onGuard) overlayGuardActiveId = 0
  }
  if (backLayerStack.length > 0) pushOverlayHistoryGuard()
}

function writeNavigationHistoryEntry(mode: 'push' | 'replace', state: NavigationURLState, url: string) {
  if (pendingOverlayGuardPop) {
    pendingNavigationWrites.push({ mode, state, url })
    return
  }
  writeNavigationHistoryEntryNow(mode, state, url)
}

function reconcileOverlayHistoryGuard() {
  if (typeof window === 'undefined' || guardReconcileSuppressed || pendingOverlayGuardPop) return
  const hasLayers = backLayerStack.length > 0
  const current = currentHistoryEntry()
  const onGuard = Boolean(current?.overlayGuard)
  if (hasLayers && !onGuard) {
    pushOverlayHistoryGuard()
  } else if (!hasLayers && onGuard) {
    pendingOverlayGuardPop = true
    overlayGuardActiveId = 0
    window.history.back()
  }
}

function scheduleOverlayHistoryGuardReconcile() {
  if (guardReconcileScheduled) return
  guardReconcileScheduled = true
  queueMicrotask(() => {
    guardReconcileScheduled = false
    reconcileOverlayHistoryGuard()
  })
}

function syncNavigationURL(mode: 'push' | 'replace' = 'replace', state = currentNavigationState()) {
  if (readOnlyView.value || prototypeMode || collaborationMode) return
  writeNavigationHistoryEntry(mode, state, buildNavigationURL(state))
}

function ensureNavigationHistory() {
  if (prototypeMode) return
  const existing = currentHistoryEntry()
  if (existing?.overlayGuard) {
    // 刷新时若停在弹层守卫记录上，先退回底层记录，避免返回键多出一层同路由空跳。
    pendingOverlayGuardPop = true
    overlayGuardActiveId = 0
    window.history.back()
    return
  }
  if (readOnlyView.value || collaborationMode || existing) return
  syncNavigationURL('replace', readNavigationURL())
}

const SHEET_TOP_OFFSET = 60
const SHEET_BOTTOM_OFFSET = 8
function sheetViewportHeight() { return window.visualViewport?.height || window.innerHeight }

function measureActiveSheetPeekHeight(): number {
  if (typeof document === 'undefined') return 116
  const panel = document.querySelector<HTMLElement>('.stop-detail-panel:not([style*="display: none"]), .workspace-panel:not([style*="display: none"]), .atlas-floating-panel:not([style*="display: none"])')
  if (!panel) return tripView.value === 'atlas' ? 84 : 116

  if (panel.classList.contains('sheet-peek') && !sheetDragActive.value && sheetDragHeight.value === null) {
    const rendered = panel.getBoundingClientRect().height
    if (rendered > 30) return Math.round(rendered)
  }

  const handle = panel.querySelector<HTMLElement>('.sheet-handle, .detail-sheet-handle')
  const head = panel.querySelector<HTMLElement>('.workspace-panel-head, .atlas-panel-head, .radar-panel-header, .detail-sticky-header')
  let h = 0
  if (handle && window.getComputedStyle(handle).display !== 'none') {
    h += handle.offsetHeight || 14
  }
  if (head && window.getComputedStyle(head).display !== 'none') {
    h += head.offsetHeight || 58
  }
  if (panel.classList.contains('itinerary-panel')) {
    const dayTabs = panel.querySelector<HTMLElement>('.journey-day-tabs')
    if (dayTabs && window.getComputedStyle(dayTabs).display !== 'none') {
      h += dayTabs.offsetHeight || 42
    }
  }
  return h > 30 ? Math.round(h) : 116
}

const dynamicSheetPeekHeight = ref(116)

function updateDynamicSheetPeekHeight() {
  if (typeof document === 'undefined') return
  const h = measureActiveSheetPeekHeight()
  if (h > 30 && Math.abs(h - dynamicSheetPeekHeight.value) >= 1) {
    dynamicSheetPeekHeight.value = h
    document.documentElement.style.setProperty('--sheet-peek-height', `${h}px`)
  }
}

function currentSheetPeekHeight() {
  return measureActiveSheetPeekHeight()
}
function activeSheetTopOffset(): number {
  if (typeof window === 'undefined' || typeof document === 'undefined') return 60
  const topbar = document.querySelector<HTMLElement>('.workspace-topbar, .atlas-topbar')
  if (topbar) {
    const bottom = topbar.getBoundingClientRect().bottom
    if (bottom > 30) return Math.round(bottom + 8)
  }
  return 60
}
function sheetHeightBounds() {
  const viewportHeight = sheetViewportHeight()
  const peekHeight = currentSheetPeekHeight()
  const topOffset = activeSheetTopOffset()
  const max = Math.max(peekHeight, viewportHeight - topOffset - SHEET_BOTTOM_OFFSET)
  const half = Math.min(max, Math.max(peekHeight, Math.round(viewportHeight * 0.53)))
  return { min: peekHeight, half, max }
}
function sheetHeightForBreakpoint(breakpoint: SheetBreakpoint) {
  const bounds = sheetHeightBounds()
  return breakpoint === 'peek' ? bounds.min : breakpoint === 'half' ? bounds.half : bounds.max
}
function nearestSheetBreakpoint(height: number) {
  const bounds = sheetHeightBounds()
  const options: Array<[SheetBreakpoint, number]> = [['peek', bounds.min], ['half', bounds.half], ['expanded', bounds.max]]
  return options.reduce((closest, option) => Math.abs(option[1] - height) < Math.abs(closest[1] - height) ? option : closest)[0]
}

function setSheetBreakpoint(next: SheetBreakpoint, mode: 'push' | 'replace' = 'replace', sync = true) {
  const previous = sheetBreakpoint.value
  sheetBreakpoint.value = next
  panelCollapsed.value = next === 'peek'
  detailCollapsed.value = next === 'peek'
  if (sync) syncNavigationURL(mode)
  if (previous !== next && !sheetDragActive.value && typeof window !== 'undefined' && window.matchMedia('(max-width: 900px)').matches) {
    const targetH = sheetHeightForBreakpoint(next)
    sheetDragHeight.value = targetH
    if (sheetDragReleaseTimer !== null) window.clearTimeout(sheetDragReleaseTimer)
    sheetDragReleaseTimer = window.setTimeout(() => {
      sheetDragHeight.value = null
      sheetDragReleaseTimer = null
      updateDynamicSheetPeekHeight()
    }, 220)
  }
  updateDynamicSheetPeekHeight()
  void nextTick().then(() => {
    mapInstance?.resize?.()
    if (tripView.value !== 'atlas') {
      if (panelMode.value === 'search' && selectedSearchResultIndex.value >= 0 && searchResults.value[selectedSearchResultIndex.value]) {
        focusMapOnSearchResult(searchResults.value[selectedSearchResultIndex.value])
      } else if (selectedTarget.value) {
        focusSelectedMapTarget()
      }
    }
  })
  if (sheetRecenterTimer !== null) { window.clearTimeout(sheetRecenterTimer); sheetRecenterTimer = null }
  sheetRecenterTimer = window.setTimeout(() => {
    sheetRecenterTimer = null
    mapInstance?.resize?.()
    if (tripView.value === 'atlas') {
      void renderAtlasMap(false)
    } else if (panelMode.value === 'search' && selectedSearchResultIndex.value >= 0 && searchResults.value[selectedSearchResultIndex.value]) {
      focusMapOnSearchResult(searchResults.value[selectedSearchResultIndex.value])
    } else if (selectedTarget.value) {
      focusSelectedMapTarget()
    } else {
      fitVisibleMapContent()
    }
  }, 260)
}

let sheetDragCleanup: (() => void) | null = null
let sheetDragReleaseTimer: number | null = null
let sheetRecenterTimer: number | null = null
let suppressSheetClick = false

type TouchGestureState = { pointerId: number; startX: number; startY: number; moved: boolean; target: EventTarget | null }
let touchGesture: TouchGestureState | null = null

function isEditableTouchTarget(target: EventTarget | null) {
  const element = target instanceof Element ? target : null
  return Boolean(element?.closest('input, textarea, select, [contenteditable="true"], [contenteditable=""]'))
}

function blurNonEditableTouchFocus() {
  const active = document.activeElement
  if (active instanceof HTMLElement && !isEditableTouchTarget(active)) active.blur()
}

function handleTouchPointerDown(event: PointerEvent) {
  if (event.pointerType === 'mouse') return
  document.documentElement.classList.add('journey-touch-gesture')
  touchGesture = { pointerId: event.pointerId, startX: event.clientX, startY: event.clientY, moved: false, target: event.target }
}

function handleTouchPointerMove(event: PointerEvent) {
  if (!touchGesture || touchGesture.pointerId !== event.pointerId || touchGesture.moved) return
  if (Math.hypot(event.clientX - touchGesture.startX, event.clientY - touchGesture.startY) < 8) return
  touchGesture.moved = true
  if (!isEditableTouchTarget(touchGesture.target)) blurNonEditableTouchFocus()
}

function finishTouchPointer(event: PointerEvent) {
  if (!touchGesture || touchGesture.pointerId !== event.pointerId) return
  const gesture = touchGesture
  touchGesture = null
  document.documentElement.classList.remove('journey-touch-gesture')
  if (isEditableTouchTarget(gesture.target)) return
  if (gesture.moved) blurNonEditableTouchFocus()
  else window.setTimeout(blurNonEditableTouchFocus, 0)
}

function cycleSheetBreakpoint(event: MouseEvent) {
  if (suppressSheetClick) {
    suppressSheetClick = false
    event.preventDefault()
    return
  }
  setSheetBreakpoint(sheetBreakpoint.value === 'peek' ? 'half' : 'peek')
}

function handleSheetHeaderPointerDown(event: PointerEvent) {
  if (window.matchMedia('(min-width: 901px)').matches) return
  if ((event.target as HTMLElement | null)?.closest('button, a, input, select, textarea, .ui-select, [role="button"], [role="combobox"]')) return
  startSheetDrag(event)
}

function handleSheetHeaderClick(event: MouseEvent) {
  if (window.matchMedia('(min-width: 901px)').matches) return
  if (suppressSheetClick) return
  if ((event.target as HTMLElement | null)?.closest('button, a, input, select, textarea, .ui-select, [role="button"], [role="combobox"]')) return
  if (sheetBreakpoint.value === 'peek') {
    setSheetBreakpoint('half')
  }
}

function toggleDetailSheet() {
  const next = sheetBreakpoint.value === 'peek' ? 'half' : sheetBreakpoint.value === 'half' ? 'expanded' : 'half'
  setSheetBreakpoint(next)
}

function toggleDetailMore() {
  detailMoreOpen.value = !detailMoreOpen.value
}
function editSelectedDescriptionFromMenu() {
  detailMoreOpen.value = false
  beginEditPoint()
}
function editSelectedContentFromMenu() {
  detailMoreOpen.value = false
  beginEditDescription()
}
function deleteSelectedPointFromMenu() {
  detailMoreOpen.value = false
  const target = selectedTarget.value
  if (target) void deletePlanningPoint(target)
}

function startSheetDrag(event: PointerEvent) {
  if (window.matchMedia('(min-width: 901px)').matches) return
  sheetDragCleanup?.()
  if (sheetDragReleaseTimer !== null) {
    window.clearTimeout(sheetDragReleaseTimer)
    sheetDragReleaseTimer = null
  }
  const targetEl = (event.currentTarget || event.target) as HTMLElement | null
  const panel = targetEl?.closest<HTMLElement>('.workspace-panel, .stop-detail-panel, .atlas-floating-panel')
  const startHeight = panel?.getBoundingClientRect().height || sheetHeightForBreakpoint(sheetBreakpoint.value)
  const startY = event.clientY
  let moved = false
  sheetDragHeight.value = startHeight
  sheetDragActive.value = true
  const onMove = (moveEvent: PointerEvent) => {
    const delta = startY - moveEvent.clientY
    if (Math.abs(delta) > 8) moved = true
    if (!moved) return
    moveEvent.preventDefault()
    const bounds = sheetHeightBounds()
    sheetDragHeight.value = Math.min(bounds.max, Math.max(bounds.min, startHeight + delta))
  }
  const onUp = () => {
    if (moved) {
      const currentHeight = sheetDragHeight.value ?? startHeight
      const next = nearestSheetBreakpoint(currentHeight)
      suppressSheetClick = true
      sheetDragActive.value = false
      setSheetBreakpoint(next)
      sheetDragHeight.value = sheetHeightForBreakpoint(next)
      sheetDragReleaseTimer = window.setTimeout(() => {
        sheetDragHeight.value = null
        sheetDragReleaseTimer = null
      }, 220)
      window.setTimeout(() => { suppressSheetClick = false }, 0)
    } else {
      sheetDragActive.value = false
      sheetDragHeight.value = null
    }
    cleanup()
  }
  const onCancel = () => {
    sheetDragActive.value = false
    sheetDragHeight.value = null
    cleanup()
  }
  const cleanup = () => {
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onUp)
    window.removeEventListener('pointercancel', onCancel)
    sheetDragCleanup = null
  }
  sheetDragCleanup = cleanup
  window.addEventListener('pointermove', onMove, { passive: false })
  window.addEventListener('pointerup', onUp)
  window.addEventListener('pointercancel', onCancel)
}

function navigateToList(mode: 'push' | 'replace' = 'push') {
  if (readOnlyView.value || collaborationMode) return
  const alreadyList = tripView.value === 'list' && !selected.value
  historyOpen.value = false
  historyView.value = null
  cancelEditTripDetails()
  selected.value = null
  tripDocument.value = null
  tripView.value = 'list'
  selectedStopId.value = ''
  selectedSubStopId.value = ''
  panelMode.value = 'journey'
  journeySection.value = 'itinerary'
  panelOpen.value = false
  mobileMapToolsOpen.value = false
  tripMenuID.value = ''
  detailMoreOpen.value = false
  cancelEditStopDate()
  resetMapSDK()
  syncNavigationURL(mode === 'push' && alreadyList ? 'replace' : mode, { layer: 'list' })
}

function navigateToTrip(trip: TripSummary, mode: 'push' | 'replace' = 'push') {
  historyOpen.value = false
  historyView.value = null
  cancelEditTripDetails()
  selected.value = trip
  tripView.value = 'detail'
  selectedStopId.value = ''
  selectedSubStopId.value = ''
  panelMode.value = 'journey'
  journeySection.value = 'itinerary'
  panelOpen.value = true
  mobileMapToolsOpen.value = false
  tripMenuID.value = ''
  detailMoreOpen.value = false
  cancelEditStopDate()
  setSheetBreakpoint('half', 'replace', false)
  syncNavigationURL(mode, { layer: 'trip', tripID: trip.id, day: 'all', sheet: 'half' })
  void loadDetail(trip)
}

function navigateToStop(stop: Stop | SubStop, parent: Stop | null = null, mode: 'push' | 'replace' = 'push') {
  const resolvedParent = parent || parentForStop(stop)
  if (!resolvedParent) return
  selectedStopId.value = resolvedParent.id
  selectedSubStopId.value = stop.id === resolvedParent.id ? '' : stop.id
  panelMode.value = 'journey'
  panelOpen.value = true
  mobileMapToolsOpen.value = false
  detailMoreOpen.value = false
  cancelEditStopDate()
  setSheetBreakpoint('half', 'replace', false)
  syncNavigationURL(mode)
  void renderMap()
}

async function applyNavigationRoute(route: NavigationURLState) {
  if (route.layer === 'atlas' || route.layer === 'radar') {
    if (!ownerWorkspace.value) {
      if (!readOnlyView.value) navigateToList('replace')
      return
    }
    if (route.layer === 'atlas') {
      if (tripView.value !== 'atlas' || selected.value) activateAtlasView()
      syncNavigationURL('replace', { layer: 'atlas' })
    } else {
      if (tripView.value !== 'radar' || selected.value) activateRadarView()
      syncNavigationURL('replace', { layer: 'radar' })
    }
    return
  }
  if (route.layer === 'list' || !route.tripID) {
    if (readOnlyView.value) return
    navigateToList('replace')
    return
  }
  const trip = trips.value.find(item => item.id === route.tripID) || (readOnlyView.value && selected.value?.id === route.tripID ? selected.value : null)
  if (!trip) {
    if (readOnlyView.value) return
    navigateToList('replace')
    return
  }
  if (selected.value?.id !== trip.id || !tripDocument.value) await loadDetail(trip)
  selected.value = trip
  tripView.value = 'detail'
  panelMode.value = 'journey'
  journeySection.value = route.layer === 'trip' ? 'itinerary' : 'itinerary'
  panelOpen.value = true
  detailMoreOpen.value = false
  selectedDay.value = route.day && route.day !== 'all' && route.day <= (tripDocument.value?.days.length || 0) ? route.day : 'all'
  setSheetBreakpoint(route.sheet || (route.layer === 'trip' ? 'half' : 'expanded'), 'replace', false)
  selectedStopId.value = ''
  selectedSubStopId.value = ''
  const targetID = route.subStopID || route.stopID
  const target = targetID ? findPlanningPoint(targetID) : null
  if (target) {
    const parent = parentForStop(target)
    if (parent) {
      selectedStopId.value = parent.id
      selectedSubStopId.value = target.id === parent.id ? '' : target.id
    }
  }
  await nextTick()
  await renderMap()
  syncNavigationURL('replace')
}

async function handleNavigationPopState() {
  if (prototypeMode) return
  // 手动关闭最后一个弹层时会 history.back() 移除守卫，这次 popstate 只负责收尾。
  if (pendingOverlayGuardPop) {
    pendingOverlayGuardPop = false
    overlayGuardActiveId = 0
    const queued = pendingNavigationWrites.splice(0, pendingNavigationWrites.length)
    for (const write of queued) writeNavigationHistoryEntryNow(write.mode, write.state, write.url)
    reconcileOverlayHistoryGuard()
    return
  }
  const historyEntry = currentHistoryEntry()
  // 前进到已失效的守卫记录时，不重复应用路由。
  if (historyEntry?.overlayGuard) {
    if (backLayerStack.length > 0) {
      overlayGuardActiveId = historyEntry.overlayGuard
      return
    }
    // 前进到已关闭弹层留下的守卫记录：清理标记并退回底层记录，避免多出一层同路由历史。
    const { overlayGuard: _staleGuard, ...rest } = historyEntry
    window.history.replaceState({ journeyin: rest }, '', window.location.href)
    pendingOverlayGuardPop = true
    overlayGuardActiveId = 0
    window.history.back()
    return
  }
  // 系统返回/浏览器返回消费了守卫记录：逐级关闭最上层弹层。
  if (overlayGuardActiveId > 0) {
    overlayGuardActiveId = 0
    closeTopBackLayerFromHistory()
    reconcileOverlayHistoryGuard()
    return
  }
  if (readOnlyView.value || collaborationMode) return
  const sequence = ++navigationSequence
  navigationApplying.value = true
  try {
    await applyNavigationRoute(readNavigationURL())
  } finally {
    if (sequence === navigationSequence) navigationApplying.value = false
  }
}

function handleGlobalKeyDown(event: KeyboardEvent) {
  if (previewPhoto.value) {
    if (event.key === 'Escape') {
      closePhotoPreview()
      event.preventDefault()
      return
    }
    if (event.key === 'ArrowLeft') {
      prevPreviewPhoto()
      event.preventDefault()
      return
    }
    if (event.key === 'ArrowRight') {
      nextPreviewPhoto()
      event.preventDefault()
      return
    }
  }
  if (event.key !== 'Escape') return
  if (descriptionFullscreen.value && descriptionEditing.value) { closeDescriptionFullscreen(); event.preventDefault(); return }
  if (tripDescriptionFullscreen.value && tripDescriptionEditing.value) { closeTripDescriptionFullscreen(); event.preventDefault(); return }
  if (pointEditorOpen.value) { cancelEditPoint(); event.preventDefault(); return }
  if (tripDetailsEditing.value) { cancelEditTripDetails(); event.preventDefault(); return }
  if (historyOpen.value) { historyOpen.value = false; event.preventDefault(); return }
  if (historyView.value) { void exitTripHistory(); event.preventDefault(); return }
  if (mapPickOpen.value || mapPickMode.value) { cancelMapPick(); event.preventDefault(); return }
  if (newTripOpen.value) { newTripOpen.value = false; event.preventDefault(); return }
  if (shareTransferDialogOpen.value) { shareTransferDialogOpen.value = false; event.preventDefault(); return }
  if (shareBundleDialogOpen.value) { shareBundleDialogOpen.value = false; event.preventDefault(); return }
  if (shareImportDialogOpen.value) { shareImportDialogOpen.value = false; event.preventDefault(); return }
  if (shareModalOpen.value) { shareModalOpen.value = false; event.preventDefault(); return }
  if (managedUserFormOpen.value) { resetManagedUserForm(); event.preventDefault(); return }
  if (tokenUserID.value) { closeUserTokenDialog(); event.preventDefault(); return }
  if (settingsOpen.value) { settingsOpen.value = false; event.preventDefault(); return }
  if (authOpen.value) { authOpen.value = false; event.preventDefault(); return }
  if (mobileMapToolsOpen.value) { mobileMapToolsOpen.value = false; event.preventDefault(); return }
  if (panelMode.value === 'search') { closeJourneySearch(); event.preventDefault(); return }
  if (detailMoreOpen.value) { detailMoreOpen.value = false; event.preventDefault(); return }
  if (selectedSubStopId.value) { navigateBackFromSubStop(); event.preventDefault(); return }
  if (selectedStopId.value) { navigateBackFromStop(); event.preventDefault(); return }
  if (tripView.value === 'detail') { if (!readOnlyView.value) navigateBackToList(); event.preventDefault() }
}

function focusSelectedMapTarget() {
  const target = selectedTarget.value
  if (!target || !mapInstance) return
  if (selectedMapProvider.value === 'amap') focusAMapPoint(target)
  else focusMapOnPoint(target)
}

function mapVisibleRect(): { left: number; top: number; right: number; bottom: number } | null {
  const container = mapContainer.value
  if (!container) return null
  const containerRect = container.getBoundingClientRect()
  const size = mapInstance?.getContainerSize?.()
  const width = Number(size?.width) || container.clientWidth || containerRect.width
  const height = Number(size?.height) || container.clientHeight || containerRect.height
  if (!(width > 0) || !(height > 0)) return null

  let left = 0
  let top = 0
  let right = width
  let bottom = height

  const isMobile = isMobileViewport()

  if (isMobile) {
    // 手机端避让：
    // 1. 顶部避让：.workspace-topbar 和 .workspace-status
    const topbar = document.querySelector<HTMLElement>('.workspace-topbar')
    if (topbar && topbar.offsetHeight > 0) {
      const topbarRect = topbar.getBoundingClientRect()
      top = Math.max(top, topbarRect.bottom - containerRect.top + 8)
    }
    const statusPill = document.querySelector<HTMLElement>('.workspace-status')
    if (statusPill && statusPill.offsetHeight > 0) {
      const statusRect = statusPill.getBoundingClientRect()
      top = Math.max(top, statusRect.bottom - containerRect.top + 8)
    }
    if (top < 70) top = 88

    // 2. 底部避让：底部抽屉 (.stop-detail-panel 或 .workspace-panel / .atlas-floating-panel)
    let sheetTop: number | null = null

    // 优先匹配当前活动状态的抽屉
    let activeSheet: HTMLElement | null = null
    if (panelMode.value === 'search') {
      activeSheet = document.querySelector<HTMLElement>('.itinerary-panel.panel-search-mode')
    } else if (selectedStop.value) {
      activeSheet = document.querySelector<HTMLElement>('.stop-detail-panel')
    }
    if (!activeSheet || !(activeSheet.offsetHeight > 0)) {
      const candidates = Array.from(document.querySelectorAll<HTMLElement>('.stop-detail-panel, .workspace-panel, .atlas-floating-panel'))
      activeSheet = candidates.find(el => el.offsetHeight > 0 && window.getComputedStyle(el).display !== 'none') || null
    }

    if (activeSheet && activeSheet.offsetHeight > 0) {
      const sheetRect = activeSheet.getBoundingClientRect()
      if (sheetRect.top < containerRect.bottom && sheetRect.top > containerRect.top) {
        sheetTop = sheetRect.top - containerRect.top
      }
    }

    // 抽屉目标高度保护：处理 CSS transition 过渡期间或尚未渲染完成时的几何位置
    if (selectedStop.value) {
      const expectedHeight = sheetHeightForBreakpoint(sheetBreakpoint.value)
      const expectedTop = height - expectedHeight
      // 若元素尚未挂载，或者仍在由底部弹起的过渡动画中（测量到的 top 大于预期 top），采用目标稳定高度
      if (sheetTop === null || sheetTop > expectedTop + 8) {
        sheetTop = expectedTop
      }
    } else if (sheetTop === null && panelOpen.value) {
      const expectedHeight = sheetHeightForBreakpoint(sheetBreakpoint.value)
      sheetTop = height - expectedHeight
    }

    if (sheetTop !== null) {
      bottom = Math.min(bottom, sheetTop - 12)
    } else {
      bottom = height - 16
    }
    left = 12
    right = width - 12
  } else {
    // PC / 桌面端避让：
    // 1. 左侧避让：行程规划卡片 .workspace-panel
    const leftPanel = document.querySelector<HTMLElement>('.workspace-panel.itinerary-panel, .workspace-panel.atlas-floating-panel')
    if (leftPanel && leftPanel.offsetWidth > 0 && panelOpen.value) {
      const panelRect = leftPanel.getBoundingClientRect()
      if (panelRect.right > containerRect.left) {
        // 卡片右侧边缘 + 24px 呼吸间距，避免贴边
        left = Math.max(left, panelRect.right - containerRect.left + 24)
      }
    } else {
      left = 24
    }

    // 2. 右侧避让：若右侧地点详情抽屉打开 (.stop-detail-panel)
    const rightPanel = document.querySelector<HTMLElement>('.stop-detail-panel')
    if (rightPanel && rightPanel.offsetWidth > 0) {
      const rightRect = rightPanel.getBoundingClientRect()
      if (rightRect.left < containerRect.right) {
        right = Math.min(right, rightRect.left - containerRect.left - 24)
      }
    } else {
      right = width - 24
    }

    // 3. 上下安全边距
    top = 24
    bottom = height - 24
  }

  // 兜底安全校验，确保有效可视尺寸至少有 100px
  if (right <= left + 100 || bottom <= top + 100) {
    return { left: 0, top: 0, right: width, bottom: height }
  }

  return { left, top, right, bottom }
}

function visibleMapPoints(): any[] {
  if (!mapAPI) return []
  const provider = selectedMapProvider.value
  const points: any[] = []
  const pushPoint = (point: Coord | null) => {
    if (!point || !Number.isFinite(point.lat) || !Number.isFinite(point.lng)) return
    if (provider === 'amap') points.push([point.lng, point.lat])
    else if (typeof mapAPI.Point === 'function') points.push(new mapAPI.Point(point.lng, point.lat))
  }
  for (const stop of mapStops.value) {
    pushPoint(pointForProvider(stop, provider))
  }
  for (const { child } of mapSubStops.value) {
    pushPoint(pointForProvider(child, provider))
  }
  // 采样加入可见路段的关键坐标，确保路线弧度也能被纳入视野
  for (const day of visibleDays.value) {
    for (const leg of day.legs || []) {
      const snapshot = chooseSnapshot(leg, provider, planningMode.value)
      if (!snapshot?.geometry?.length) continue
      const geo = snapshot.geometry
      const step = Math.max(1, Math.floor(geo.length / 8))
      for (let i = 0; i < geo.length; i += step) {
        const pt = mapRoutePointFor(geo[i], snapshot.coordinate_system || (provider === 'amap' ? 'gcj02' : 'bd09ll'), provider)
        if (pt) pushPoint(pt)
      }
      const lastPt = mapRoutePointFor(geo[geo.length - 1], snapshot.coordinate_system || (provider === 'amap' ? 'gcj02' : 'bd09ll'), provider)
      if (lastPt) pushPoint(lastPt)
    }
  }
  return points
}

function fitVisibleMapContent() {
  if (!mapInstance || !mapAPI) return
  if (tripView.value === 'atlas') {
    void renderAtlasMap(false)
    return
  }
  const rect = mapVisibleRect()
  if (!rect) return
  const container = mapContainer.value
  const fullW = container?.clientWidth || 0
  const fullH = container?.clientHeight || 0
  const points = visibleMapPoints()
  if (!points.length) return
  const provider = selectedMapProvider.value

  const isMobile = isMobileViewport()
  let padTop = 24
  let padBottom = 24
  let padLeft = 24
  let padRight = 24

  if (isMobile) {
    padTop = Math.max(20, Math.round(rect.top + 8))
    // 手机端左右对称居中
    padLeft = 24
    padRight = 24
    if (sheetBreakpoint.value === 'expanded') {
      padBottom = 40
    } else {
      padBottom = Math.max(24, Math.round((fullH - rect.bottom) + 12))
    }
  } else {
    // 桌面端：左侧避让行程卡片，右侧预留舒适边距
    padTop = 32
    padBottom = 32
    padLeft = Math.max(36, Math.round(rect.left))
    padRight = Math.max(48, Math.round(fullW - rect.right + 24))
  }

  if (provider === 'amap') {
    const overlays = mapOverlays.filter(Boolean)
    if (overlays.length && typeof mapInstance.setFitView === 'function') {
      try {
        // 高德 JSAPI 2.0 避让参数 avoid 为：[上, 下, 左, 右] (上下左右)
        mapInstance.setFitView(overlays, false, [padTop, padBottom, padLeft, padRight])
        return
      } catch {
        /* fallback to manual calculation */
      }
    }
  } else if (provider === 'baidu') {
    if (typeof mapInstance.getViewport === 'function' && points.length) {
      try {
        // 百度 JSAPI 4.0 margins 参数为：[上, 右, 下, 左] (上右下左)
        const view = mapInstance.getViewport(points, { margins: [padTop, padRight, padBottom, padLeft] })
        if (view) {
          mapInstance.centerAndZoom(view.center, view.zoom)
          return
        }
      } catch {
        /* fallback to manual calculation */
      }
    }
  }

  const visibleW = rect.right - rect.left
  const visibleH = rect.bottom - rect.top
  const readPixel = (value: any): { x: number; y: number } | null => {
    try {
      if (provider === 'amap') {
        const lnglat = Array.isArray(value) ? new mapAPI.LngLat(Number(value[0]), Number(value[1])) : value
        const pixel = mapInstance.lngLatToContainer?.(lnglat)
        if (Array.isArray(pixel)) return { x: Number(pixel[0]), y: Number(pixel[1]) }
        if (pixel && typeof pixel.getX === 'function') return { x: Number(pixel.getX()), y: Number(pixel.getY()) }
        return pixel && typeof pixel.x === 'number' ? { x: pixel.x, y: pixel.y } : null
      }
      const pixel = mapInstance.pointToPixel?.(value)
      return pixel && typeof pixel.x === 'number' ? { x: pixel.x, y: pixel.y } : null
    } catch { return null }
  }
  const measure = () => {
    let minX = Infinity; let minY = Infinity; let maxX = -Infinity; let maxY = -Infinity
    for (const point of points) {
      const pixel = readPixel(point)
      if (!pixel) continue
      minX = Math.min(minX, pixel.x); minY = Math.min(minY, pixel.y)
      maxX = Math.max(maxX, pixel.x); maxY = Math.max(maxY, pixel.y)
    }
    return Number.isFinite(minX) ? { minX, minY, maxX, maxY } : null
  }
  const first = measure()
  if (!first) return
  const pad = 36
  const contentW = Math.max(1, first.maxX - first.minX)
  const contentH = Math.max(1, first.maxY - first.minY)
  const targetW = Math.max(1, visibleW - pad * 2)
  const targetH = Math.max(1, visibleH - pad * 2)
  const factor = Math.min(targetW / contentW, targetH / contentH)
  const currentZoom = mapInstance.getZoom?.() ?? 5
  const newZoom = Math.min(19, Math.max(3, Math.round(currentZoom + Math.log2(factor))))
  if (provider === 'amap') mapInstance.setZoom?.(newZoom, true)
  else mapInstance.setZoom?.(newZoom, { noAnimation: true })
  const second = measure()
  if (!second) return
  const centerX = (second.minX + second.maxX) / 2
  const centerY = (second.minY + second.maxY) / 2
  const visibleCenterX = (rect.left + rect.right) / 2
  const visibleCenterY = (rect.top + rect.bottom) / 2
  const newCenterX = fullW / 2 + centerX - visibleCenterX
  const newCenterY = fullH / 2 + centerY - visibleCenterY
  if (provider === 'amap') {
    const pixel = new mapAPI.Pixel(newCenterX, newCenterY)
    const center = mapInstance.containerToLngLat?.(pixel)
    if (center) mapInstance.setCenter?.(center, true)
    return
  }
  const center = mapInstance.pixelToPoint?.(new mapAPI.Pixel(newCenterX, newCenterY))
  if (center) mapInstance.setCenter?.(center, { noAnimation: true })
}

function recenterMapToVisibleViewport() {
  if (!mapInstance || !mapAPI) return
  const rect = mapVisibleRect()
  if (!rect) return
  const container = mapContainer.value
  const fullW = container?.clientWidth || 0
  const fullH = container?.clientHeight || 0
  const visibleCenterX = (rect.left + rect.right) / 2
  const visibleCenterY = (rect.top + rect.bottom) / 2
  const offsetX = visibleCenterX - fullW / 2
  const offsetY = visibleCenterY - fullH / 2
  if (Math.abs(offsetX) < 2 && Math.abs(offsetY) < 2) return
  if (selectedMapProvider.value === 'amap') {
    if (typeof mapInstance.containerToLngLat !== 'function' || typeof mapInstance.setCenter !== 'function') return
    const targetPixel = new mapAPI.Pixel(fullW / 2 - offsetX, fullH / 2 - offsetY)
    const shifted = mapInstance.containerToLngLat(targetPixel)
    if (shifted) mapInstance.setCenter(shifted, true)
    return
  }
  if (typeof mapAPI.Pixel !== 'function' || typeof mapInstance.pixelToPoint !== 'function' || typeof mapInstance.setCenter !== 'function') return
  const targetPixel = new mapAPI.Pixel(fullW / 2 - offsetX, fullH / 2 - offsetY)
  const center = mapInstance.pixelToPoint(targetPixel)
  if (center) mapInstance.setCenter(center, { noAnimation: true })
}

function handleViewportResize() {
  updatePhotoPreviewMaxEdge()
  window.requestAnimationFrame(() => {
    mapInstance?.resize?.()
    if (tripView.value === 'atlas') {
      void renderAtlasMap(false)
      updateAtlasLabelsVisibility()
    } else if (panelMode.value === 'search' && selectedSearchResultIndex.value >= 0 && searchResults.value[selectedSearchResultIndex.value]) {
      focusMapOnSearchResult(searchResults.value[selectedSearchResultIndex.value])
    } else {
      if (selectedTarget.value) focusSelectedMapTarget()
      else fitVisibleMapContent()
      updateStopLabelsVisibility()
    }
  })
}

function navigateBackTo(fallback: NavigationURLState) {
  if (readOnlyView.value) {
    if (fallback.layer === 'trip') {
      closeDesktopStopDetail()
      setSheetBreakpoint(fallback.sheet || 'half', 'replace', false)
      return
    }
    if (fallback.layer === 'stop') {
      selectedSubStopId.value = ''
      detailMoreOpen.value = false
      setSheetBreakpoint(fallback.sheet || 'half', 'replace', false)
      void renderMap()
      return
    }
    return
  }
  const state = window.history.state as JourneyHistoryState | null
  if (state?.journeyin && (state.journeyin.depth || 0) > 0) window.history.back()
  else void applyNavigationRoute(fallback).then(() => syncNavigationURL('replace'))
}

function navigateBackFromSubStop() {
  if (!selected.value) return
  if (readOnlyView.value) {
    selectedSubStopId.value = ''
    detailMoreOpen.value = false
    setSheetBreakpoint('half', 'replace', false)
    void renderMap()
    return
  }
  navigateBackTo({ layer: 'stop', tripID: selected.value.id, stopID: selectedStopId.value, day: selectedDay.value, sheet: 'half' })
}

function closeDesktopStopDetail() {
  selectedStopId.value = ''
  selectedSubStopId.value = ''
  detailMoreOpen.value = false
  descriptionEditing.value = false
  descriptionFullscreen.value = false
  descriptionDraft.value = ''
  descriptionEditorMode.value = 'edit'
  syncNavigationURL('replace')
  void renderMap()
}

function navigateBackFromStop() {
  if (!selected.value) return
  if (readOnlyView.value) {
    closeDesktopStopDetail()
    setSheetBreakpoint('half', 'replace', false)
    return
  }
  if (window.matchMedia('(min-width: 901px)').matches) {
    closeDesktopStopDetail()
    return
  }
  navigateBackTo({ layer: 'trip', tripID: selected.value.id, day: selectedDay.value, sheet: 'half' })
}

function navigateBackToList() {
  if (readOnlyView.value || collaborationMode) return
  navigateBackTo({ layer: 'list' })
}

function selectJourneySection(section: JourneySection) {
  if (dailyContentSaving.value || (dailyContentEditingDayID.value && section !== 'overview') || (tripDescriptionEditing.value && section !== 'overview')) return
  journeySection.value = section
}
function selectJourneyDay(day: number | 'all') {
  if (dailyContentSaving.value || (tripDescriptionEditing.value && day !== 'all')) return
  if (dailyContentEditingDayID.value) {
    const editingIndex = tripDocument.value?.days.findIndex(item => item.id === dailyContentEditingDayID.value) ?? -1
    if (day === 'all' || editingIndex + 1 !== day) return
  }
  dailyContentNotice.value = ''
  selectedPhotoCluster.value = null
  selectedDay.value = day
  if (selectedStopId.value && !visibleStops.value.some(stop => stop.id === selectedStopId.value)) {
    selectedStopId.value = ''
    selectedSubStopId.value = ''
  }
  syncNavigationURL('replace')
  void renderMap()
}

function openJourneySearch(parentID = '') {
  if (readOnlyView.value) return
  locationSearchMode.value = 'add'
  locationSearchTargetID.value = ''
  locationSearchTargetDayID.value = ''
  locationSearchTitleDraft.value = ''
  searchParentStopId.value = parentID
  searchQuery.value = ''
  searchRegion.value = ''
  searchResults.value = []
  selectedSearchResultIndex.value = -1
  clearSearchResultMarkers()
  panelMode.value = 'search'
  panelOpen.value = true
  setSheetBreakpoint('expanded', 'replace')
  mobileMapToolsOpen.value = false
  searchMessage.value = parentID ? '为当前主规划点添加子规划点' : ''
}

function openPointSearch(target: Stop | SubStop) {
  if (readOnlyView.value || !tripDocument.value) return
  const day = dayForStop(target)
  if (!day) { error.value = '无法确定规划点所属日期'; return }
  locationSearchMode.value = 'repair'
  locationSearchTargetID.value = target.id
  locationSearchTargetDayID.value = day.id
  locationSearchTitleDraft.value = target.title
  searchParentStopId.value = ''
  searchQuery.value = target.title
  if (!searchRegion.value && target.address) searchRegion.value = target.address
  searchResults.value = []
  selectedSearchResultIndex.value = -1
  clearSearchResultMarkers()
  panelMode.value = 'search'
  panelOpen.value = true
  setSheetBreakpoint('expanded', 'replace')
  mobileMapToolsOpen.value = false
  searchMessage.value = '选择候选后会更新坐标；受影响的路线和天气会被清除。'
  error.value = ''
}

function closeJourneySearch() {
  panelMode.value = 'journey'
  searchParentStopId.value = ''
  locationSearchMode.value = 'add'
  locationSearchTargetID.value = ''
  locationSearchTargetDayID.value = ''
  locationSearchTitleDraft.value = ''
  searchMessage.value = ''
  searchResults.value = []
  selectedSearchResultIndex.value = -1
  clearSearchResultMarkers()
  setSheetBreakpoint('half', 'replace')
}

function focusTripListScroll() {
  if (!window.matchMedia('(max-width: 900px)').matches) return
  tripListScroll.value?.focus({ preventScroll: true })
}

function toggleTripMenu(tripID: string) {
  tripMenuID.value = tripMenuID.value === tripID ? '' : tripID
}

function clearAdminOnlyData() {
  managedUsers.value = []
  managedUserFormOpen.value = false
  managedUsersError.value = ''
  managedUsersMessage.value = ''
  settingsData.value = null
  photoStatus.value = null
  atlasPhotos.value = []
  selectedPhotoCluster.value = null
  previewPhotoList.value = []
  previewPhotoIndex.value = -1
  shareURL.value = ''; shareID.value = ''; shareExpiresAt.value = ''; shareCopyMessage.value = ''; shareNoticeVisible.value = false
  collaborationShares.value = []; collaborationShareURLs.value = {}; userAPITokens.value = []; tokenUserID.value = ''; newlyCreatedUserToken.value = ''
}

async function loadCurrentUser() {
  if (shareMode || collaborationMode) { currentUser.value = null; clearAdminOnlyData(); return }
  try {
    const response = await apiFetch('/api/v1/auth/me')
    if (response.status === 401) { currentUser.value = null; clearAdminOnlyData(); return }
    if (!response.ok) { currentUser.value = null; clearAdminOnlyData(); return }
    currentUser.value = await response.json() as CurrentUser
    if (!currentUser.value.is_admin) clearAdminOnlyData()
  } catch { currentUser.value = null; clearAdminOnlyData() }
}

function openUserManagement() {
  if (!isAdmin.value) return
  settingsSection.value = 'users'
  managedUsersMessage.value = ''
  resetManagedUserForm()
  void loadManagedUsers()
}

function openNewManagedUser() {
  if (!isAdmin.value) return
  resetManagedUserForm()
  managedUserFormOpen.value = true
}

function closeUserTokenDialog() {
  tokenUserID.value = ''
  userAPITokens.value = []
  newlyCreatedUserToken.value = ''
}

function onManagedRoleChange() {
  if (managedRoleDraft.value === 'admin') { managedAccessModeDraft.value = 'all_trips_edit'; managedEditableTripIDsDraft.value = []; managedTripSearchDraft.value = '' }
  else if (managedAccessModeDraft.value === 'all_trips_edit') managedAccessModeDraft.value = 'read_only'
}
function handleManagedRoleSelect(role: string) {
  managedRoleDraft.value = role as 'admin' | 'user'
  onManagedRoleChange()
}

function onManagedAccessModeChange() {
  if (managedAccessModeDraft.value !== 'selected_trip_edit') { managedEditableTripIDsDraft.value = []; managedTripSearchDraft.value = '' }
}
function handleManagedAccessModeSelect(mode: string) {
  managedAccessModeDraft.value = mode as UserAccessMode
  onManagedAccessModeChange()
}

function toggleManagedTripGrant(tripID: string) {
  const selected = new Set(managedEditableTripIDsDraft.value)
  if (selected.has(tripID)) selected.delete(tripID)
  else selected.add(tripID)
  managedEditableTripIDsDraft.value = [...selected]
}

function removeManagedTripGrant(tripID: string) {
  managedEditableTripIDsDraft.value = managedEditableTripIDsDraft.value.filter(id => id !== tripID)
}

function selectFilteredManagedTrips() {
  const selected = new Set(managedEditableTripIDsDraft.value)
  for (const trip of managedEditableTripOptions.value) selected.add(trip.id)
  managedEditableTripIDsDraft.value = [...selected]
}

function clearManagedTripGrants() { managedEditableTripIDsDraft.value = [] }

function resetManagedUserForm() {
  managedUserFormOpen.value = false
  editingManagedUserID.value = ''
  managedUsernameDraft.value = ''
  managedPasswordDraft.value = ''
  managedNewPasswordDraft.value = ''
  managedRoleDraft.value = currentUser.value?.id === 'system' ? 'admin' : 'user'
  managedAccessModeDraft.value = managedRoleDraft.value === 'admin' ? 'all_trips_edit' : 'read_only'
  managedEnabledDraft.value = true
  managedEditableTripIDsDraft.value = []
  managedTripSearchDraft.value = ''
  managedUsersError.value = ''
  managedUsersMessage.value = ''
  tokenUserID.value = ''
  userAPITokens.value = []
  newlyCreatedUserToken.value = ''
}

function editManagedUser(user: AdminUser) {
  managedUserFormOpen.value = true
  editingManagedUserID.value = user.id
  managedUsernameDraft.value = user.username
  managedPasswordDraft.value = ''
  managedNewPasswordDraft.value = ''
  managedRoleDraft.value = user.role
  managedAccessModeDraft.value = user.access_mode
  managedEnabledDraft.value = user.enabled
  managedEditableTripIDsDraft.value = [...user.editable_trip_ids]
  managedTripSearchDraft.value = ''
  managedUsersError.value = ''
  managedUsersMessage.value = ''
  tokenUserID.value = ''
  userAPITokens.value = []
  newlyCreatedUserToken.value = ''
}

async function loadManagedUsers() {
  if (!isAdmin.value) return
  managedUsersLoading.value = true
  managedUsersError.value = ''
  try {
    const response = await apiFetch('/api/v1/admin/users')
    const payload = await response.json() as { items?: AdminUser[]; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '无法读取用户列表')
    managedUsers.value = payload.items || []
  } catch (cause) {
    managedUsersError.value = cause instanceof Error ? cause.message : '无法读取用户列表'
  } finally { managedUsersLoading.value = false }
}

async function saveManagedUser() {
  if (!isAdmin.value || managedUsersSaving.value) return
  managedUsersSaving.value = true
  managedUsersError.value = ''
  const wasBootstrap = !editingManagedUserID.value && currentUser.value?.id === 'system'
  try {
    const isEditing = Boolean(editingManagedUserID.value)
    const url = isEditing ? '/api/v1/admin/users/' + encodeURIComponent(editingManagedUserID.value) : '/api/v1/admin/users'
    const body = isEditing
      ? { username: managedUsernameDraft.value, role: managedRoleDraft.value, access_mode: managedAccessModeDraft.value, enabled: managedEnabledDraft.value, editable_trip_ids: managedEditableTripIDsDraft.value, new_password: managedNewPasswordDraft.value || undefined }
      : { username: managedUsernameDraft.value, password: managedPasswordDraft.value, role: managedRoleDraft.value, access_mode: managedAccessModeDraft.value, editable_trip_ids: managedEditableTripIDsDraft.value }
    const response = await apiFetch(url, { method: isEditing ? 'PATCH' : 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
    const payload = await response.json() as { error?: { message?: string }; username?: string }
    if (!response.ok) throw new Error(payload.error?.message || '保存用户失败')
    const successMessage = isEditing ? '用户权限已更新' : '用户已创建'
    const createdUsername = managedUsernameDraft.value
    resetManagedUserForm()
    managedUsersMessage.value = successMessage
    if (wasBootstrap && !authTokenInput.value.trim()) {
      await loadCurrentUser()
      if (authOpen.value) {
        settingsOpen.value = false
        currentUser.value = null
        loginUsername.value = createdUsername
        loginMessage.value = '首个管理员已创建，请登录继续。'
        authOpen.value = true
        return
      }
    }
    await loadCurrentUser()
    await loadManagedUsers()
  } catch (cause) {
    managedUsersError.value = cause instanceof Error ? cause.message : '保存用户失败'
  } finally { managedUsersSaving.value = false }
}

async function deleteManagedUser(user: AdminUser) {
  if (!isAdmin.value || user.id === currentUser.value?.id) return
  if (!window.confirm('删除账号「' + user.username + '」？该账号将立即失去登录、行程和 MCP 令牌访问。')) return
  try {
    const response = await apiFetch('/api/v1/admin/users/' + encodeURIComponent(user.id), { method: 'DELETE' })
    const payload = response.status === 204 ? {} : await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '删除用户失败')
    managedUsersMessage.value = '用户已删除'
    if (tokenUserID.value === user.id) { tokenUserID.value = ''; userAPITokens.value = [] }
    await loadManagedUsers()
  } catch (cause) {
    managedUsersError.value = cause instanceof Error ? cause.message : '删除用户失败'
  }
}

async function loadUserAPITokens(user: AdminUser) {
  if (!isAdmin.value) return
  const changedUser = tokenUserID.value !== user.id
  tokenUserID.value = user.id
  if (changedUser) newlyCreatedUserToken.value = ''
  userAPITokens.value = []
  try {
    const response = await apiFetch('/api/v1/admin/users/' + encodeURIComponent(user.id) + '/tokens')
    const payload = await response.json() as { items?: AdminUserToken[]; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '无法读取 MCP 令牌')
    userAPITokens.value = payload.items || []
  } catch (cause) {
    managedUsersError.value = cause instanceof Error ? cause.message : '无法读取 MCP 令牌'
  }
}

async function createUserAPIToken() {
  if (!isAdmin.value || !tokenUserID.value || !userAPITokenNameDraft.value.trim()) return
  try {
    const response = await apiFetch('/api/v1/admin/users/' + encodeURIComponent(tokenUserID.value) + '/tokens', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: userAPITokenNameDraft.value.trim() }) })
    const payload = await response.json() as { token?: string; error?: { message?: string } }
    if (!response.ok || !payload.token) throw new Error(payload.error?.message || '无法创建 MCP 令牌')
    newlyCreatedUserToken.value = payload.token
    managedUsersMessage.value = '令牌仅显示这一次，请立即复制并安全保存。'
    const user = managedUsers.value.find(item => item.id === tokenUserID.value)
    if (user) await loadUserAPITokens(user)
  } catch (cause) {
    managedUsersError.value = cause instanceof Error ? cause.message : '无法创建 MCP 令牌'
  }
}

async function revokeUserAPIToken(token: AdminUserToken) {
  if (!isAdmin.value || !tokenUserID.value) return
  if (!window.confirm('撤销令牌「' + token.name + '」？使用该令牌的 MCP 客户端将立即失去访问。')) return
  try {
    const response = await apiFetch('/api/v1/admin/users/' + encodeURIComponent(tokenUserID.value) + '/tokens/' + encodeURIComponent(token.id), { method: 'DELETE' })
    const payload = response.status === 204 ? {} : await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '撤销令牌失败')
    userAPITokens.value = userAPITokens.value.filter(item => item.id !== token.id)
  } catch (cause) {
    managedUsersError.value = cause instanceof Error ? cause.message : '撤销令牌失败'
  }
}

async function copyNewUserToken() {
  if (!newlyCreatedUserToken.value) return
  try { await navigator.clipboard.writeText(newlyCreatedUserToken.value); managedUsersMessage.value = 'MCP 令牌已复制' }
  catch { managedUsersError.value = '无法访问剪贴板，请手动复制令牌' }
}

async function loadTrips() {
  loading.value = true
  error.value = ''
  try {
    const [tripResponse, capabilityResponse, settingsResponse] = await Promise.all([apiFetch('/api/v1/trips'), apiFetch('/api/v1/capabilities'), isAdmin.value ? apiFetch('/api/v1/settings') : Promise.resolve(null)])
    if (tripResponse.status === 401) return
    if (!tripResponse.ok) throw new Error('无法读取旅行规划')
    // The home page also displays the top radar opportunity; fetch its summary
    // whenever authenticated home data is loaded, not only after opening Radar.
    void loadRadarSummary()
    trips.value = ((await tripResponse.json()) as { items?: TripSummary[] }).items || []
    capabilities.value = capabilityResponse.ok ? await capabilityResponse.json() as Capabilities : null
    let configuredDefault = defaultMapProvider.value
    if (capabilities.value?.default_map_provider === 'baidu' || capabilities.value?.default_map_provider === 'amap') configuredDefault = capabilities.value.default_map_provider
    if (settingsResponse?.ok) {
      const settings = await settingsResponse.json() as KeySettings
      settingsData.value = settings
      if (settings.map?.default_provider === 'baidu' || settings.map?.default_provider === 'amap') configuredDefault = settings.map.default_provider
      poiProviderPriority.value = settings.poi?.provider_priority === 'baidu' ? 'baidu' : 'amap'
      localDirectoryCount.value = settings.poi?.local_directory_count || 0
    }
    defaultMapProvider.value = configuredDefault
    if (!tripDocument.value?.map?.preferred_provider) {
      const changed = selectedMapProvider.value !== configuredDefault
      selectedMapProvider.value = configuredDefault
      planningProvider.value = configuredDefault
      if (changed) resetMapSDK()
    }
    const route = readNavigationURL()
    const nextTrip = route.tripID ? trips.value.find(trip => trip.id === route.tripID) : null
    if (nextTrip) await applyNavigationRoute(route)
    else if ((route.layer === 'atlas' || route.layer === 'radar') && ownerWorkspace.value) await applyNavigationRoute(route)
    else {
      selected.value = null
      tripDocument.value = null
      tripView.value = 'list'
      selectedStopId.value = ''
      selectedSubStopId.value = ''
      panelMode.value = 'journey'
      resetMapSDK()
      syncNavigationURL('replace', { layer: 'list' })
    }
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '网络请求失败'
  } finally {
    loading.value = false
  }
}

async function loadSharedTrip() {
  const bootstrap = (window as any).__JOURNEYIN_SHARE__ as SharedBootstrap | undefined
  if (!bootstrap?.trip) { error.value = '分享数据不可用或已过期'; return }
  const document = bootstrap.trip
  const stops = document.days.reduce((total, day) => total + (day.stops || []).length, 0)
  tripDocument.value = document
  selected.value = { id: document.id || 'shared', title: document.title, status: document.status || 'shared', start_date: document.days[0]?.date || '', end_date: document.days[document.days.length - 1]?.date || '', timezone: document.timezone, revision: bootstrap.revision || 1, days: document.days.length, stops }
  if (bootstrap.default_map_provider === 'baidu' || bootstrap.default_map_provider === 'amap') defaultMapProvider.value = bootstrap.default_map_provider
  capabilities.value = { version: APP_VERSION, default_map_provider: defaultMapProvider.value, map_providers: { baidu: { browser_key_configured: Boolean(bootstrap.browser_key), browser_key: bootstrap.browser_key || '' }, amap: { browser_key_configured: Boolean(bootstrap.amap_browser_key), browser_key: bootstrap.amap_browser_key || '', security_proxy_path: bootstrap.amap_security_proxy_path || '/_AMapService', security_js_code_configured: bootstrap.amap_security_js_code_configured } } }
  syncProviderFromDocument(document)
  selectedDay.value = 'all'; tripView.value = 'detail'; panelMode.value = 'journey'; panelOpen.value = true; panelCollapsed.value = false; mobileMapToolsOpen.value = false; selectedStopId.value = ''; selectedSubStopId.value = ''; reorderMode.value = false; descriptionEditing.value = false; tripDescriptionEditing.value = false
  await nextTick(); await renderMap()
}
async function loadCollaborativeTrip() {
  const token = collaborationToken.value.trim()
  loading.value = true
  collaborationFailure.value = ''
  error.value = ''
  try {
    const headers = new Headers()
    if (token) headers.set('Authorization', 'Bearer ' + token)
    const response = await fetch('/api/v1/collaboration/current', { headers, credentials: 'same-origin', cache: 'no-store' })
    const payload = await response.json() as SharedBootstrap & { trip_id?: string; error?: { message?: string } }
    if (!response.ok || !payload.trip) {
      throw new Error(payload.error?.message || (response.status === 410 ? '共创链接已过期或撤销' : '共创链接无效或已失效'))
    }
    const document = payload.trip
    const tripID = payload.trip_id || document.id || ''
    if (!tripID) throw new Error('共创行程数据缺少行程标识')
    document.id = tripID
    if (token && window.location.hash) {
      window.history.replaceState(window.history.state, '', window.location.pathname + window.location.search)
      collaborationToken.value = ''
    }
    collaborationTripID.value = tripID
    tripDocument.value = document
    const stopCount = document.days.reduce((total, day) => total + (day.stops || []).length, 0)
    selected.value = { id: tripID, title: document.title, status: document.status || 'draft', start_date: document.days[0]?.date || '', end_date: document.days[document.days.length - 1]?.date || '', timezone: document.timezone, revision: payload.revision || 1, days: document.days.length, stops: stopCount, show_in_atlas: document.show_in_atlas ?? false }
    if (payload.default_map_provider === 'baidu' || payload.default_map_provider === 'amap') defaultMapProvider.value = payload.default_map_provider
    capabilities.value = { version: APP_VERSION, default_map_provider: defaultMapProvider.value, map_providers: { baidu: { browser_key_configured: Boolean(payload.browser_key), browser_key: payload.browser_key || '' }, amap: { browser_key_configured: Boolean(payload.amap_browser_key), browser_key: payload.amap_browser_key || '', security_proxy_path: payload.amap_security_proxy_path || '/_AMapService', security_js_code_configured: payload.amap_security_js_code_configured } } }
    syncProviderFromDocument(document)
    selectedDay.value = 'all'; tripView.value = 'detail'; panelMode.value = 'journey'; panelOpen.value = true; panelCollapsed.value = false; mobileMapToolsOpen.value = false; selectedStopId.value = ''; selectedSubStopId.value = ''; reorderMode.value = false
    collaborationReady.value = true
    await nextTick()
    ensureNavigationHistory()
    await renderMap()
  } catch (cause) {
    collaborationReady.value = false
    collaborationFailure.value = cause instanceof Error ? cause.message : '无法打开共创行程'
    error.value = collaborationFailure.value
  } finally {
    loading.value = false
  }
}
function selectTrip(trip: TripSummary) { navigateToTrip(trip) }
async function deleteTrip(trip: TripSummary) {
  if (!isAdmin.value && trip.can_edit !== true) return
  if (!window.confirm('确认删除“' + trip.title + '”吗？该行程及其规划点、路线和天气快照都会删除。')) return
  actionLoading.value = true; error.value = ''
  try { const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(trip.id), { method: 'DELETE', headers: { 'If-Match': 'revision-' + trip.revision } }); if (!response.ok) { const payload = await response.json() as { error?: { message?: string } }; throw new Error(payload.error?.message || '删除行程失败') }; if (selected.value?.id === trip.id) { selected.value = null; tripDocument.value = null; tripView.value = 'list' }; await loadTrips() } catch (cause) { error.value = cause instanceof Error ? cause.message : '删除行程失败' } finally { actionLoading.value = false }
}
function deleteSelectedTrip() { if (selected.value) void deleteTrip(selected.value) }

async function loadDetail(trip: TripSummary) {
  historyOpen.value = false
  historyView.value = null
  selected.value = trip
  selectedPhotoCluster.value = null
  dailyContentEditingDayID.value = ''
  dailyContentTitleDraft.value = ''
  dailyContentNotesDraft.value = ''
  dailyContentEditorMode.value = 'edit'
  dailyContentNotice.value = ''
  restoreShareState(trip.id)
  detailMoreOpen.value = false
  pointEditorOpen.value = false
  pointEditorTargetID.value = ''
  pointEditorDayID.value = ''
  pointUpdateNotice.value = ''
  weatherBatchMessage.value = ''
  dailyContentEditingDayID.value = ''
  dailyContentTitleDraft.value = ''
  dailyContentNotesDraft.value = ''
  dailyContentEditorMode.value = 'edit'
  dailyContentNotice.value = ''
  cancelMapPick()
  selectedStopId.value = ''
  detailLoading.value = true
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(trip.id))
    if (response.status === 401) return
    if (!response.ok) throw new Error('无法读取行程详情')
    const payload = await response.json() as { document?: TripDocument }
    tripDocument.value = payload.document || null
    syncProviderFromDocument(tripDocument.value)
    selectedDay.value = 'all'
    if (isAdmin.value && ownerWorkspace.value) void ensureTripMapPhotoData()
    await nextTick()
    void renderMap()
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '行程详情读取失败'
    tripDocument.value = null
  } finally {
    detailLoading.value = false
  }
}

async function refreshTripHistoryList(tripID: string) {
  const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(tripID) + '/history?limit=100')
  const payload = await response.json() as { items?: TripHistoryEntry[]; error?: { message?: string } }
  if (response.status === 401) return
  if (!response.ok) throw new Error(payload.error?.message || '无法读取版本历史')
  historyEntries.value = payload.items || []
}
async function openTripHistory() {
  if (!ownerWorkspace.value || !selected.value) return
  historyOpen.value = true
  historyLoading.value = true
  historyError.value = ''
  historyMessage.value = ''
  historyLabelDraft.value = ''
  try {
    await refreshTripHistoryList(selected.value.id)
  } catch (cause) {
    historyError.value = cause instanceof Error ? cause.message : '无法读取版本历史'
  } finally {
    historyLoading.value = false
  }
}
async function openTripHistoryFromList(trip: TripSummary) {
  tripMenuID.value = ''
  if (selected.value?.id === trip.id && tripDocument.value && !historyView.value) {
    await openTripHistory()
    return
  }
  selected.value = trip
  tripView.value = 'detail'
  selectedStopId.value = ''
  selectedSubStopId.value = ''
  panelMode.value = 'journey'
  journeySection.value = 'itinerary'
  panelOpen.value = true
  mobileMapToolsOpen.value = false
  setSheetBreakpoint('half', 'replace', false)
  syncNavigationURL('push', { layer: 'trip', tripID: trip.id, day: 'all', sheet: 'half' })
  await loadDetail(trip)
  await openTripHistory()
}
async function saveTripHistory() {
  if (readOnlyView.value || !selected.value || historySaving.value) return
  const tripID = selected.value.id
  const revision = selected.value.revision
  historySaving.value = true
  historyError.value = ''
  historyMessage.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(tripID) + '/history', { method: 'POST', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + revision, 'Idempotency-Key': makeID('history-save') }, body: JSON.stringify({ label: historyLabelDraft.value.trim() }) })
    const payload = await response.json() as TripHistoryEntry & { already_saved?: boolean; idempotency_replay?: boolean; error?: { message?: string } }
    if (!response.ok) {
      if (response.status === 409) throw new Error(payload.error?.message || '行程已被其他操作更新，请重新加载后再保存历史版本')
      throw new Error(payload.error?.message || '保存历史版本失败')
    }
    await refreshTripHistoryList(tripID)
    historyMessage.value = payload.already_saved ? '当前版本已经保存过，已返回原历史版本。' : '当前版本已保存到历史。'
    historyLabelDraft.value = ''
  } catch (cause) {
    historyError.value = cause instanceof Error ? cause.message : '保存历史版本失败'
  } finally {
    historySaving.value = false
  }
}
async function viewTripHistory(entry: TripHistoryEntry) {
  if (readOnlyView.value || !selected.value) return
  historyLoading.value = true
  historyError.value = ''
  try {
    const historyID = entry.history_id || entry.id
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/history/' + encodeURIComponent(historyID))
    const payload = await response.json() as TripHistoryEntry & { document?: TripDocument; error?: { message?: string } }
    if (!response.ok || !payload.document) throw new Error(payload.error?.message || '无法读取历史版本')
    historyView.value = { ...entry, ...payload, id: payload.history_id || payload.id || historyID, history_id: payload.history_id || historyID }
    historyOpen.value = false
    selectedStopId.value = ''
    selectedSubStopId.value = ''
    selectedLegId.value = ''
    panelMode.value = 'journey'
    reorderMode.value = false
    descriptionEditing.value = false
    tripDescriptionEditing.value = false
    cancelEditStopDate()
    tripDocument.value = payload.document
    syncProviderFromDocument(tripDocument.value)
    selectedDay.value = 'all'
    await nextTick()
    await renderMap()
  } catch (cause) {
    historyError.value = cause instanceof Error ? cause.message : '无法读取历史版本'
  } finally {
    historyLoading.value = false
  }
}
async function exitTripHistory() {
  const trip = selected.value
  historyView.value = null
  historyOpen.value = false
  historyError.value = ''
  historyMessage.value = ''
  if (trip) await loadDetail(trip)
}
async function restoreTripHistory(entry: TripHistoryEntry) {
  if (readOnlyView.value || !selected.value || historyRestoringID.value) return
  const historyID = entry.history_id || entry.id
  const label = entry.label || '保存于 ' + formatDateTime(entry.created_at)
  if (!window.confirm('确认使用“' + label + '”覆盖当前行程吗？当前未保存的修改将丢失，行程工作版本会递增；该历史版本会保留，不会被删除。')) return
  const tripID = selected.value.id
  const revision = selected.value.revision
  historyRestoringID.value = historyID
  historyError.value = ''
  historyMessage.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(tripID) + '/history/' + encodeURIComponent(historyID) + '/restore', { method: 'POST', headers: { 'If-Match': 'revision-' + revision, 'Idempotency-Key': makeID('history-restore') } })
    const payload = await response.json() as { document?: TripDocument; title?: string; start_date?: string; end_date?: string; revision?: number; stops?: number; days?: number; updated_at?: string; idempotency_replay?: boolean; error?: { message?: string } }
    if (!response.ok) {
      if (response.status === 409 && selected.value) {
        await loadDetail(selected.value)
        await refreshTripHistoryList(tripID)
        throw new Error(payload.error?.message || '行程已被其他操作更新，请重新确认后再覆盖')
      }
      throw new Error(payload.error?.message || '覆盖当前行程失败')
    }
    applyTripPayload(payload)
    selectedStopId.value = ''
    selectedSubStopId.value = ''
    selectedLegId.value = ''
    await refreshTripHistoryList(tripID)
    historyMessage.value = payload.idempotency_replay ? '已确认当前行程已由该历史版本覆盖。' : '已用“' + label + '”覆盖当前行程；历史版本已保留。'
    await nextTick()
    await renderMap()
  } catch (cause) {
    historyError.value = cause instanceof Error ? cause.message : '覆盖当前行程失败'
  } finally {
    historyRestoringID.value = ''
  }
}

async function deleteTripHistory(entry: TripHistoryEntry) {
  if (!selected.value || historyDeletingID.value) return
  const historyID = entry.history_id || entry.id
  const label = entry.label || '保存于 ' + formatDateTime(entry.created_at)
  if (!window.confirm('确认删除“' + label + '”吗？删除后不可恢复，且不会影响当前行程。')) return
  historyDeletingID.value = historyID
  historyError.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/history/' + encodeURIComponent(historyID), { method: 'DELETE', headers: { 'Idempotency-Key': makeID('history-delete') } })
    if (!response.ok) { const payload = await response.json() as { error?: { message?: string } }; throw new Error(payload.error?.message || '删除历史版本失败') }
    historyEntries.value = historyEntries.value.filter(item => (item.history_id || item.id) !== historyID)
    historyMessage.value = '历史版本已删除。'
  } catch (cause) {
    historyError.value = cause instanceof Error ? cause.message : '删除历史版本失败'
  } finally {
    historyDeletingID.value = ''
  }
}

function makeID(prefix: string) {
  const uuid = crypto.randomUUID ? crypto.randomUUID() : Math.random().toString(36).slice(2)
  return prefix + '_' + uuid.replaceAll('-', '')
}
function dateAfter(value: string, offset: number) {
  const date = new Date(value + 'T12:00:00')
  date.setDate(date.getDate() + offset)
  return date.toISOString().slice(0, 10)
}

async function createTrip() {
  if (!canCreateTrips.value) { error.value = '当前权限不允许创建行程'; return }
  if (!newTitle.value.trim()) { error.value = '请填写旅行规划名称'; return }
  const start = newStartDate.value
  const end = newEndDate.value < start ? start : newEndDate.value
  const days: Day[] = []
  const total = Math.min(60, Math.max(1, Math.floor((Date.parse(end) - Date.parse(start)) / 86400000) + 1))
  for (let index = 0; index < total; index++) days.push({ id: makeID('day'), date: dateAfter(start, index), title: '第 ' + (index + 1) + ' 天', notes_markdown: '', stops: [], legs: [] })
  actionLoading.value = true
  try {
    const response = await apiFetch('/api/v1/trips', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        schema_version: 1,
        title: newTitle.value.trim(),
        status: 'draft',
        locale: 'zh-CN',
        timezone: newTimezone.value,
        date_range: { start, end },
        description_markdown: newDescription.value,
        links: [],
        map: { preferred_provider: defaultMapProvider.value, enabled_providers: ['baidu', 'amap'], default_mode: 'walking' },
        days,
        metadata: { source: 'human' }
      })
    })
    const payload = await response.json() as { error?: { message?: string } } & TripSummary & { document?: TripDocument }
    if (!response.ok) throw new Error(payload.error?.message || '新建旅行规划失败')
    newTripOpen.value = false
    await loadTrips()
    if (payload.id) {
      const summaryItem: TripSummary = {
        id: payload.id,
        title: payload.title || newTitle.value.trim(),
        status: payload.status || 'draft',
        start_date: payload.start_date || start,
        end_date: payload.end_date || end,
        timezone: payload.timezone || newTimezone.value,
        revision: payload.revision || 1,
        days: payload.days ?? total,
        stops: payload.stops ?? 0,
        show_in_atlas: payload.show_in_atlas ?? true,
        can_edit: payload.can_edit ?? (isAdmin.value || currentUser.value?.access_mode === 'all_trips_edit'),
        updated_at: payload.updated_at
      }
      navigateToTrip(summaryItem, 'push')
    }
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '新建旅行规划失败' } finally { actionLoading.value = false }
}

function outOfChina(point: Coord) { return point.lng < 72.004 || point.lng > 137.8347 || point.lat < 0.8293 || point.lat > 55.8271 }
function transformLat(x: number, y: number) { let ret = -100 + 2 * x + 3 * y + 0.2 * y * y + 0.1 * x * y + 0.2 * Math.sqrt(Math.abs(x)); ret += (20 * Math.sin(6 * x * Math.PI) + 20 * Math.sin(2 * x * Math.PI)) * 2 / 3; ret += (20 * Math.sin(y * Math.PI) + 40 * Math.sin(y / 3 * Math.PI)) * 2 / 3; ret += (160 * Math.sin(y / 12 * Math.PI) + 320 * Math.sin(y * Math.PI / 30)) * 2 / 3; return ret }
function transformLng(x: number, y: number) { let ret = 300 + x + 2 * y + 0.1 * x * x + 0.1 * x * y + 0.1 * Math.sqrt(Math.abs(x)); ret += (20 * Math.sin(6 * x * Math.PI) + 20 * Math.sin(2 * x * Math.PI)) * 2 / 3; ret += (20 * Math.sin(x * Math.PI) + 40 * Math.sin(x / 3 * Math.PI)) * 2 / 3; ret += (150 * Math.sin(x / 12 * Math.PI) + 300 * Math.sin(x / 30 * Math.PI)) * 2 / 3; return ret }
function wgs84ToGcj02(point: Coord) {
  if (outOfChina(point)) return { ...point, crs: 'gcj02' }
  const a = 6378245; const ee = 0.00669342162296594323; const dLat = transformLat(point.lng - 105, point.lat - 35); const dLng = transformLng(point.lng - 105, point.lat - 35); const radLat = point.lat / 180 * Math.PI; let magic = Math.sin(radLat); magic = 1 - ee * magic * magic; const sqrtMagic = Math.sqrt(magic); return { lng: point.lng + dLng * 180 / (a / sqrtMagic * Math.cos(radLat) * Math.PI), lat: point.lat + dLat * 180 / ((a * (1 - ee)) / (magic * sqrtMagic) * Math.PI), crs: 'gcj02' }
}
function gcj02ToBd09(point: Coord) { const x = point.lng; const y = point.lat; const z = Math.sqrt(x * x + y * y) + 0.00002 * Math.sin(y * Math.PI * 3000 / 180); const theta = Math.atan2(y, x) + 0.000003 * Math.cos(x * Math.PI * 3000 / 180); return { lng: z * Math.cos(theta) + 0.0065, lat: z * Math.sin(theta) + 0.006, crs: 'bd09ll' } }
function bd09ToGcj02(point: Coord) { const x = point.lng - 0.0065; const y = point.lat - 0.006; const z = Math.sqrt(x * x + y * y) - 0.00002 * Math.sin(y * Math.PI * 3000 / 180); const theta = Math.atan2(y, x) - 0.000003 * Math.cos(x * Math.PI * 3000 / 180); return { lng: z * Math.cos(theta), lat: z * Math.sin(theta), crs: 'gcj02' } }
function normalizeCoordinateCRS(raw: string | undefined, fallback = '') { const value = String(raw || '').trim().toLowerCase().replaceAll('-', '').replaceAll('_', ''); if (value === 'wgs84' || value === 'wgs84ll' || value === 'gps') return 'wgs84'; if (value === 'gcj02' || value === 'gcj02ll' || value === 'amap' || value === 'autonavi') return 'gcj02'; if (value === 'bd09' || value === 'bd09ll' || value === 'baidu') return 'bd09ll'; return fallback }
function candidateCoordinateCRS(candidate: PlaceCandidate) { const raw = String(candidate.location?.crs || '').trim(); return raw ? normalizeCoordinateCRS(raw) : candidate.provider === 'amap' ? 'gcj02' : 'bd09ll' }
function savedLocationFor(candidate: PlaceCandidate): LocationData { const sourceCRS = candidateCoordinateCRS(candidate); const coordinates: Record<string, Coord & { crs?: string }> = { [sourceCRS]: { lat: candidate.location.lat, lng: candidate.location.lng, crs: sourceCRS } }; if (sourceCRS === 'gcj02') coordinates.bd09ll = gcj02ToBd09(candidate.location); const provider = candidate.provider === 'amap' ? 'amap' : 'baidu'; return { preferred: coordinates.bd09ll ? 'bd09ll' : sourceCRS, coordinates, source: provider + '-place-search', provider_refs: candidate.id ? { [provider + '_uid']: candidate.id } : {}, citycode: candidate.citycode, adcode: candidate.adcode, geocoded_at: new Date().toISOString(), precision: 'poi' } }
function locationForMapPoint(point: Coord & { crs: string }, provider: 'baidu' | 'amap'): LocationData { const crs = normalizeCoordinateCRS(point.crs, provider === 'amap' ? 'gcj02' : 'bd09ll'); return { preferred: crs, coordinates: { [crs]: { lat: point.lat, lng: point.lng, crs } }, source: provider + '-map-click', geocoded_at: new Date().toISOString(), precision: 'map-click' } }
function pointFor(stop: Stop | SubStop): (Coord & { crs: string }) | null { const coordinates = stop.location?.coordinates; if (!coordinates) return null; const preferredKey = stop.location?.preferred && coordinates[stop.location.preferred] ? stop.location.preferred : Object.keys(coordinates)[0]; const point = preferredKey ? coordinates[preferredKey] : null; const crs = normalizeCoordinateCRS(preferredKey); if (!point || !crs || !Number.isFinite(point.lat) || !Number.isFinite(point.lng)) return null; return { ...point, crs } }
function locationStatus(stop: Stop | SubStop) { return pointFor(stop) ? '已定位' : '待定位' }
function locationSource(stop: Stop | SubStop) { return stop.location?.source?.trim() || '来源未记录' }
function pointForProvider(stop: Stop | SubStop, provider: 'baidu' | 'amap'): (Coord & { crs: string }) | null { const point = pointFor(stop); if (!point) return null; if (provider === 'amap') { if (point.crs === 'gcj02') return point; if (point.crs === 'bd09ll') return bd09ToGcj02(point); if (point.crs === 'wgs84') return wgs84ToGcj02(point) } else { if (point.crs === 'bd09ll') return point; if (point.crs === 'gcj02') return gcj02ToBd09(point); if (point.crs === 'wgs84') return gcj02ToBd09(wgs84ToGcj02(point)) } return null }
function navigationPointFor(stop: Stop | SubStop, provider: 'baidu' | 'amap'): (Coord & { crs: string }) | null { const coordinates = stop.location?.coordinates; if (!coordinates) return null; const order = provider === 'amap' ? ['gcj02', 'bd09ll', 'wgs84'] : ['bd09ll', 'gcj02', 'wgs84']; for (const crs of order) { const point = coordinates[crs]; if (point && Number.isFinite(point.lat) && Number.isFinite(point.lng)) return { ...point, crs } } return null }
function navigationPlatform(): 'android' | 'ios' | 'web' { const userAgent = navigator.userAgent; if (/Android/i.test(userAgent)) return 'android'; if (/iPhone|iPad|iPod/i.test(userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)) return 'ios'; return 'web' }
function reserveNavigationWindow(platform: 'android' | 'ios' | 'web') { if (platform !== 'web') return null; const opened = window.open('about:blank', '_blank'); if (opened) { try { opened.opener = null } catch { /* best effort */ } } return opened }
function openNavigationURL(url: string, platform: 'android' | 'ios' | 'web', reservedWindow: Window | null, fallbackURL = '') { if (platform === 'web' && reservedWindow && !reservedWindow.closed) { reservedWindow.location.replace(url); return } if (platform === 'web') { window.location.assign(url); return } let appOpened = false; const onPageHide = () => { appOpened = true }; const onVisibilityChange = () => { if (document.visibilityState === 'hidden') appOpened = true }; document.addEventListener('visibilitychange', onVisibilityChange); window.addEventListener('pagehide', onPageHide, { once: true }); window.location.assign(url); if (fallbackURL) window.setTimeout(() => { document.removeEventListener('visibilitychange', onVisibilityChange); window.removeEventListener('pagehide', onPageHide); if (!appOpened && document.visibilityState === 'visible') window.location.assign(fallbackURL) }, 1800) }
function mapPointFor(stop: Stop | SubStop): (Coord & { crs: string }) | null { return pointForProvider(stop, 'baidu') }
function routePoint(value: [number, number] | Coord, crs: string) { if (Array.isArray(value)) return { lng: value[0], lat: value[1], crs }; return { lng: value.lng, lat: value.lat, crs: (value as Coord & { crs?: string }).crs || crs } }
function mapRoutePointFor(value: [number, number] | Coord, crs: string, provider: 'baidu' | 'amap'): (Coord & { crs: string }) | null { const point = routePoint(value, crs); return pointForProvider({ location: { preferred: point.crs, coordinates: { [point.crs]: point } } } as unknown as Stop, provider) }
function mapRoutePoint(value: [number, number] | Coord, crs: string): (Coord & { crs: string }) | null { return mapRoutePointFor(value, crs, 'baidu') }
const SELECTED_STOP_ZOOM = 16
function defaultRouteStrategy(provider: 'baidu' | 'amap', mode: TravelMode) {
  return provider === 'amap' && mode === 'driving' ? planningStrategy.value : ''
}
function chooseSnapshotMetadata(leg: Leg, provider: 'baidu' | 'amap' = selectedMapProvider.value, mode: TravelMode = planningMode.value, strategy: string = defaultRouteStrategy(provider, mode)) {
  const candidates = (leg.snapshots || []).filter(snapshot => snapshot.provider === provider && (!snapshot.mode || snapshot.mode === mode))
  if (!strategy) return candidates[0] || null
  return candidates.find(snapshot => !snapshot.strategy || snapshot.strategy === strategy) || candidates[0] || null
}
function chooseSnapshot(leg: Leg, provider: 'baidu' | 'amap' = selectedMapProvider.value, mode: TravelMode = planningMode.value, strategy: string = defaultRouteStrategy(provider, mode)) { return chooseSnapshotMetadata(leg, provider, mode, strategy)?.geometry && chooseSnapshotMetadata(leg, provider, mode, strategy)!.geometry!.length > 1 ? chooseSnapshotMetadata(leg, provider, mode, strategy) : null }
function mapFocusViewport(): { width: number; height: number; x: number; y: number } | null {
  const rect = mapVisibleRect()
  if (!rect) return null
  const width = rect.right - rect.left
  const height = rect.bottom - rect.top
  return {
    width,
    height,
    x: (rect.left + rect.right) / 2,
    y: (rect.top + rect.bottom) / 2
  }
}
function focusMapOnPoint(stop: Stop | SubStop) {
  if (!mapInstance || !mapAPI || typeof mapAPI.Point !== 'function') return
  const point = mapPointFor(stop)
  if (!point || point.crs !== 'bd09ll') return
  const mapPoint = new mapAPI.Point(point.lng, point.lat)
  const focusVersion = ++mapFocusVersion
  mapInstance.resize?.()
  if (typeof mapInstance.centerAndZoom === 'function') mapInstance.centerAndZoom(mapPoint, SELECTED_STOP_ZOOM, { noAnimation: true })
  else { mapInstance.setCenter?.(mapPoint); mapInstance.setZoom?.(SELECTED_STOP_ZOOM, { zoomCenter: mapPoint }) }
  const alignVisibleCenter = () => {
    if (focusVersion !== mapFocusVersion || typeof mapAPI.Pixel !== 'function' || typeof mapInstance.pixelToPoint !== 'function' || typeof mapInstance.setCenter !== 'function') return
    const viewport = mapFocusViewport()
    if (!viewport) return
    const container = mapContainer.value
    const fullW = container?.clientWidth || 0
    const fullH = container?.clientHeight || 0
    if (!(fullW > 0) || !(fullH > 0)) return

    const currentPixel = getMapPointScreenPixel(point)
    const curX = currentPixel ? currentPixel.x : fullW / 2
    const curY = currentPixel ? currentPixel.y : fullH / 2

    const targetX = viewport.x
    const targetY = isMobileViewport() ? Math.min(fullH - 36, viewport.y + 10) : viewport.y
    const deltaX = targetX - curX
    const deltaY = targetY - curY
    if (Math.abs(deltaX) < 1.5 && Math.abs(deltaY) < 1.5) return

    const shiftedPixel = new mapAPI.Pixel(fullW / 2 - deltaX, fullH / 2 - deltaY)
    const adjustedCenter = mapInstance.pixelToPoint(shiftedPixel)
    if (adjustedCenter) mapInstance.setCenter(adjustedCenter, { noAnimation: true })
  }
  window.requestAnimationFrame(() => {
    alignVisibleCenter()
    window.setTimeout(() => {
      if (focusVersion === mapFocusVersion) alignVisibleCenter()
    }, 120)
  })
}
function selectStop(stop: Stop) { navigateToStop(stop) }
function selectSubStop(child: SubStop, parent: Stop) { navigateToStop(child, parent) }
function navigateAdjacentPlanningPoint(direction: -1 | 1) {
  const siblings: Array<Stop | SubStop> = selectedSubStop.value && selectedStop.value
    ? orderedSubStops(selectedStop.value.children || [])
    : visibleStops.value
  const current = selectedTarget.value
  const currentIndex = siblings.findIndex(point => point.id === current?.id)
  const next = siblings[currentIndex + direction]
  if (!next || currentIndex < 0 || actionLoading.value || descriptionSaving.value || stopDateSaving.value) return
  if ((descriptionEditing.value || stopDateEditing.value) && !window.confirm('当前规划点有未保存的编辑内容，切换后将丢弃这些修改。继续切换吗？')) return
  const isChild = Boolean(selectedSubStop.value && selectedStop.value)
  if (isChild) selectedSubStopId.value = next.id
  else { selectedStopId.value = next.id; selectedSubStopId.value = '' }
  panelMode.value = 'journey'
  panelOpen.value = true
  mobileMapToolsOpen.value = false
  detailMoreOpen.value = false
  cancelEditStopDate()
  descriptionEditing.value = false
  descriptionDraft.value = ''
  descriptionEditorMode.value = 'edit'
  syncNavigationURL('replace')
  void nextTick().then(() => {
    const scroll = document.querySelector<HTMLElement>('.stop-detail-panel .redesign-detail-scroll')
    scroll?.scrollTo({ top: 0, behavior: 'auto' })
    void renderMap()
  })
}
function openChildSearch(parent: Stop) {
  if (readOnlyView.value) return
  selectedStopId.value = parent.id; selectedSubStopId.value = ''; openJourneySearch(parent.id); searchMessage.value = '为“' + parent.title + '”添加子规划点' }

type PlanningPointPatch = { title?: string; address?: string; kind?: string; location?: LocationData; exclude_from_route?: boolean }
type PlanningPointUpdatePayload = { document?: TripDocument; revision?: number; stops?: number; days?: number; updated_at?: string; changes?: { changed?: boolean; title_changed?: boolean; address_changed?: boolean; kind_changed?: boolean; location_changed?: boolean; route_excluded_changed?: boolean; route_invalidated?: boolean; weather_cleared?: boolean }; error?: { message?: string } }

function pointEditorTarget() {
  return pointEditorTargetID.value ? findPlanningPoint(pointEditorTargetID.value) : selectedTarget.value
}

function pointEditorPoint() {
  const target = pointEditorTarget()
  return target ? pointFor(target) : null
}

function pointEditorLocationStatus() {
  const target = pointEditorTarget()
  return target ? locationStatus(target) : '待定位'
}

function pointEditorLocationSource() {
  const target = pointEditorTarget()
  return target ? locationSource(target) : '来源未记录'
}

function restoreSelectedPoint(pointID: string) {
  const point = findPlanningPoint(pointID)
  if (!point) return
  const parent = parentForStop(point)
  if (!parent) return
  selectedStopId.value = parent.id
  selectedSubStopId.value = point.id === parent.id ? '' : point.id
}

async function persistPlanningPointUpdate(target: Stop | SubStop, patch: PlanningPointPatch) {
  if (readOnlyView.value || !selected.value || !tripDocument.value) throw new Error('当前行程不可编辑')
  const day = dayForStop(target)
  if (!day) throw new Error('无法确定规划点所属日期')
  const body: Record<string, unknown> = {}
  if (patch.title !== undefined) body.title = patch.title
  if (patch.address !== undefined) body.address = patch.address
  if (patch.kind !== undefined) body.kind = patch.kind
  if (patch.location !== undefined) body.location = patch.location
  if (patch.exclude_from_route !== undefined) body.exclude_from_route = patch.exclude_from_route
  const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/days/' + encodeURIComponent(day.id) + '/stops/' + encodeURIComponent(target.id), { method: 'PATCH', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + selected.value.revision, 'Prefer': 'return=delta' }, body: JSON.stringify(body) })
  const payload = await response.json() as PlanningPointUpdatePayload
  if (!response.ok) {
    if (response.status === 409 && selected.value) {
      const pointID = target.id
      const reopenEditor = pointEditorOpen.value
      const titleDraft = pointEditorTitleDraft.value
      const addressDraft = pointEditorAddressDraft.value
      const kindDraft = pointEditorKindDraft.value
      await loadDetail(selected.value)
      restoreSelectedPoint(pointID)
      if (reopenEditor) {
        pointEditorTargetID.value = pointID
        pointEditorTitleDraft.value = titleDraft
        pointEditorAddressDraft.value = addressDraft
        pointEditorKindDraft.value = kindDraft
        pointEditorOpen.value = true
      }
      throw new Error(payload.error?.message || '行程已被其他操作更新，请重新确认规划点修改')
    }
    throw new Error(payload.error?.message || '保存规划点信息失败')
  }
  applyTripPayload(payload)
  restoreSelectedPoint(target.id)
  if (payload.changes?.route_excluded_changed) {
    pointUpdateNotice.value = patch.exclude_from_route ? '该规划点已排除在路线外；受影响路线已清除，请重新生成路线。' : '该规划点已加入路线；受影响路线已清除，请重新生成路线。'
  } else if (payload.changes?.location_changed) {
    pointUpdateNotice.value = '位置已更新；受影响的路线和天气已清除，请重新生成路线或刷新天气。'
  } else if (payload.changes?.kind_changed) {
    pointUpdateNotice.value = '规划点标签已更新，地图图钉颜色已同步。'
  } else if (payload.changes?.title_changed || payload.changes?.address_changed) {
    pointUpdateNotice.value = '规划点信息已更新。'
  }
  return payload
}

async function toggleRouteExclusion() {
  const stop = selectedStop.value
  if (readOnlyView.value || !stop || selectedSubStop.value) return
  try {
    await persistPlanningPointUpdate(stop, { exclude_from_route: !stop.exclude_from_route })
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '更新路线设置失败'
  }
}

function beginEditPoint() {
  if (readOnlyView.value || !selectedTarget.value) return
  const target = selectedTarget.value
  pointEditorTargetID.value = target.id
  pointEditorDayID.value = dayForStop(target)?.id || ''
  pointEditorTitleDraft.value = target.title
  pointEditorAddressDraft.value = target.address || ''
  pointEditorKindDraft.value = planningPointCategoryKey(target.kind)
  pointUpdateNotice.value = ''
  pointEditorOpen.value = true
  detailMoreOpen.value = false
  error.value = ''
  void nextTick(() => pointEditorTitleInput.value?.focus())
}

function cancelEditPoint() {
  if (pointEditorSaving.value) return
  pointEditorOpen.value = false
  pointEditorTargetID.value = ''
  pointEditorDayID.value = ''
  pointEditorTitleDraft.value = ''
  pointEditorAddressDraft.value = ''
  pointEditorKindDraft.value = 'poi'
}

function openPointSearchFromEditor() {
  const target = pointEditorTarget()
  if (!target) return
  pointEditorOpen.value = false
  openPointSearch(target)
}

function startMapPickFromEditor() {
  const target = pointEditorTarget()
  if (!target) return
  pointEditorOpen.value = false
  startMapPickForPoint(target)
}

function beginEditDescriptionFromPointEditor() {
  pointEditorOpen.value = false
  beginEditDescription()
}

async function savePointDetails() {
  const target = pointEditorTarget()
  if (!target || !selected.value || !tripDocument.value) return
  const title = pointEditorTitleDraft.value.trim()
  if (!title) { error.value = '请填写规划点名称'; return }
  const address = pointEditorAddressDraft.value.trim()
  const kind = pointEditorKindDraft.value
  const kindChanged = kind !== planningPointCategoryKey(target.kind)
  if (title === target.title.trim() && address === (target.address || '').trim() && !kindChanged) { cancelEditPoint(); return }
  pointEditorSaving.value = true
  error.value = ''
  try {
    const patch: PlanningPointPatch = { title, address }
    if (kindChanged) patch.kind = kind
    await persistPlanningPointUpdate(target, patch)
    pointEditorSaving.value = false
    cancelEditPoint()
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '保存规划点信息失败'
  } finally {
    pointEditorSaving.value = false
  }
}

function beginEditDescription() {
  if (readOnlyView.value) return
  const target = selectedTarget.value
  descriptionDraft.value = target?.description_markdown || ''
  arrivalTimeDraft.value = target?.time_window?.arrival || ''
  departureTimeDraft.value = target?.time_window?.departure || ''
  descriptionEditorMode.value = 'edit'
  descriptionEditing.value = true
}
function cancelEditDescription() {
  descriptionEditing.value = false
  descriptionDraft.value = ''
  arrivalTimeDraft.value = ''
  departureTimeDraft.value = ''
  descriptionEditorMode.value = 'edit'
  descriptionFullscreen.value = false
}
function openDescriptionFullscreen() { descriptionFullscreen.value = true }
function closeDescriptionFullscreen() { descriptionFullscreen.value = false }
function beginEditTripDescription() {
  if (readOnlyView.value) return
  tripDescriptionDraft.value = tripDocument.value?.description_markdown || ''; tripDescriptionEditorMode.value = 'edit'; tripDescriptionEditing.value = true }
function openTripDescriptionFullscreen() { tripDescriptionFullscreen.value = true }
function closeTripDescriptionFullscreen() { tripDescriptionFullscreen.value = false }
function cancelEditTripDescription() { tripDescriptionEditing.value = false; tripDescriptionDraft.value = ''; tripDescriptionEditorMode.value = 'edit'; tripDescriptionFullscreen.value = false }
function beginEditTripDetails() {
  if (readOnlyView.value || !selected.value || !tripDocument.value) return
  const range = tripDateRangeFor(tripDocument.value, selected.value)
  tripDetailsTitleDraft.value = tripDocument.value.title || selected.value.title
  tripDetailsStartDateDraft.value = range.start
  tripDetailsEndDateDraft.value = range.end
  tripDetailsShowInAtlasDraft.value = tripDocument.value.show_in_atlas !== false
  tripDetailsIdempotencyKey.value = makeID('trip-details')
  tripDetailsNotice.value = ''
  tripDetailsEditing.value = true
  error.value = ''
  void nextTick(() => tripDetailsTitleInput.value?.focus())
}
function cancelEditTripDetails() {
  if (tripDetailsSaving.value) return
  tripDetailsEditing.value = false
  tripDetailsTitleDraft.value = ''
  tripDetailsStartDateDraft.value = ''
  tripDetailsEndDateDraft.value = ''
  tripDetailsIdempotencyKey.value = ''
}
function tripDetailsConflictMessage(days: Array<{ day_id?: string; date?: string; stop_count?: number }>) {
  if (!days.length) return '不能移除仍包含规划点的日期，请先移动规划点或恢复结束日期。'
  const detail = days.map(day => {
    const count = day.stop_count || 0
    return (day.date ? formatDate(day.date) : day.day_id || '目标日期') + '（' + count + ' 个规划点）'
  }).join('、')
  return '不能缩短日期范围：' + detail + '仍有规划点，请先移动规划点或恢复结束日期。'
}
async function toggleTripAtlasFromList(trip: TripSummary) {
  if (!isAdmin.value && trip.can_edit !== true) return
  tripMenuID.value = ''
  const nextVal = trip.show_in_atlas === false
  actionLoading.value = true
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(trip.id), {
      method: 'PATCH',
      headers: {
        'Content-Type': 'application/json',
        'If-Match': 'revision-' + trip.revision,
        'Idempotency-Key': makeID('toggle-atlas'),
      },
      body: JSON.stringify({ show_in_atlas: nextVal }),
    })
    if (!response.ok) {
      const payload = (await response.json()) as { error?: { message?: string } }
      throw new Error(payload.error?.message || '设置足迹状态失败')
    }
    const payload = (await response.json()) as { revision?: number; document?: TripDocument }
    trip.show_in_atlas = nextVal
    if (payload.revision !== undefined) trip.revision = payload.revision
    if (selected.value?.id === trip.id) {
      selected.value.show_in_atlas = nextVal
      if (tripDocument.value) tripDocument.value.show_in_atlas = nextVal
    }
    tripDetailsNotice.value = nextVal ? '已将“' + trip.title + '”加入足迹漫游' : '已从足迹漫游中移除“' + trip.title + '”'
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '设置足迹状态失败'
  } finally {
    actionLoading.value = false
  }
}
async function editTripDetailsFromList(trip: TripSummary) {
  if (!isAdmin.value && trip.can_edit !== true) return
  tripMenuID.value = ''
  if (selected.value?.id === trip.id && tripDocument.value) {
    beginEditTripDetails()
    return
  }
  selected.value = trip
  tripView.value = 'detail'
  selectedStopId.value = ''
  selectedSubStopId.value = ''
  panelMode.value = 'journey'
  journeySection.value = 'itinerary'
  panelOpen.value = true
  mobileMapToolsOpen.value = false
  setSheetBreakpoint('half', 'replace', false)
  syncNavigationURL('push', { layer: 'trip', tripID: trip.id, day: 'all', sheet: 'half' })
  await loadDetail(trip)
  if (selected.value?.id === trip.id && tripDocument.value) beginEditTripDetails()
}
async function saveTripDetails() {
  if (readOnlyView.value || !selected.value || !tripDocument.value || tripDetailsSaving.value) return
  const title = tripDetailsTitleDraft.value.trim()
  if (!title) { error.value = '请填写行程名称'; return }
  if (tripDetailsDateError.value) { error.value = tripDetailsDateError.value; return }
  if (tripDetailsBlockingDays.value.length) { error.value = tripDetailsConflictMessage(tripDetailsBlockingDays.value.map(day => ({ day_id: day.id, date: day.date, stop_count: planningPointCount(day) }))); return }
  const previousDayID = selectedDay.value !== 'all' ? tripDocument.value.days[selectedDay.value - 1]?.id || '' : ''
  const tripID = selected.value.id
  const revision = selected.value.revision
  tripDetailsSaving.value = true
  error.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(tripID), { method: 'PATCH', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + revision, 'Idempotency-Key': tripDetailsIdempotencyKey.value || makeID('trip-details') }, body: JSON.stringify({ title, date_range: { start: tripDetailsStartDateDraft.value, end: tripDetailsEndDateDraft.value }, show_in_atlas: tripDetailsShowInAtlasDraft.value }) })
    const payload = await response.json() as { document?: TripDocument; title?: string; start_date?: string; end_date?: string; revision?: number; stops?: number; days?: number; updated_at?: string; changes?: { added_days?: number; removed_days?: number; cleared_weather_stops?: number }; error?: { code?: string; message?: string; details?: { days?: Array<{ day_id?: string; date?: string; stop_count?: number }> } } }
    if (!response.ok) {
      if (response.status === 409 && payload.error?.code === 'date_range_conflict') throw new Error(tripDetailsConflictMessage(payload.error.details?.days || []))
      if (response.status === 409) {
        const current = selected.value
        if (current) await loadDetail(current)
        throw new Error('行程已被其他操作更新，请重新编辑后再保存')
      }
      throw new Error(payload.error?.message || '保存行程信息失败')
    }
    applyTripPayload(payload)
    if (previousDayID && tripDocument.value) {
      const dayIndex = tripDocument.value.days.findIndex(day => day.id === previousDayID)
      selectedDay.value = dayIndex >= 0 ? dayIndex + 1 : 'all'
    } else if (selectedDay.value !== 'all' && selectedDay.value > (tripDocument.value?.days.length || 0)) {
      selectedDay.value = 'all'
    }
    const changes = payload.changes || {}
    const notices: string[] = []
    if ((changes.added_days || 0) > 0) notices.push('已新增 ' + changes.added_days + ' 个空白日')
    if ((changes.removed_days || 0) > 0) notices.push('已移除 ' + changes.removed_days + ' 个空白日')
    if ((changes.cleared_weather_stops || 0) > 0) notices.push('日期变化，已清除 ' + changes.cleared_weather_stops + ' 个天气快照')
    tripDetailsNotice.value = notices.join('；')
    tripDetailsSaving.value = false
    cancelEditTripDetails()
    syncNavigationURL('replace')
    await renderMap()
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '保存行程信息失败'
  } finally {
    tripDetailsSaving.value = false
  }
}
function beginEditDailyContent(day: Day) {
  if (readOnlyView.value || dailyContentSaving.value) return
  dailyContentEditingDayID.value = day.id
  dailyContentTitleDraft.value = day.title || ''
  dailyContentNotesDraft.value = day.notes_markdown || ''
  dailyContentEditorMode.value = 'edit'
  dailyContentNotice.value = ''
  error.value = ''
}
function cancelEditDailyContent() {
  if (dailyContentSaving.value) return
  dailyContentEditingDayID.value = ''
  dailyContentTitleDraft.value = ''
  dailyContentNotesDraft.value = ''
  dailyContentEditorMode.value = 'edit'
}
async function saveDailyContent() {
  if (readOnlyView.value || !selected.value || !tripDocument.value || dailyContentSaving.value) return
  const dayID = dailyContentEditingDayID.value
  const dayExists = tripDocument.value.days.some(day => day.id === dayID)
  if (!dayID || !dayExists) { error.value = '找不到要保存的日期，请重新加载行程'; return }
  const tripID = selected.value.id
  const revision = selected.value.revision
  const title = dailyContentTitleDraft.value.trim()
  const notes = dailyContentNotesDraft.value.trim()
  const document: TripDocument = { ...tripDocument.value, days: tripDocument.value.days.map(day => day.id === dayID ? { ...day, title: title || undefined, notes_markdown: notes || undefined } : day) }
  dailyContentSaving.value = true
  dailyContentNotice.value = ''
  error.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(tripID), { method: 'PUT', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + revision }, body: JSON.stringify(document) })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; updated_at?: string; error?: { message?: string } }
    if (!response.ok) {
      if (response.status === 409 && selected.value?.id === tripID) {
        await loadDetail(selected.value)
        throw new Error('行程已被其他操作更新，请检查最新每日内容后再保存')
      }
      throw new Error(payload.error?.message || '保存每日安排失败')
    }
    if (selected.value?.id !== tripID) throw new Error('行程已切换，保存结果未应用到当前页面')
    applyTripPayload(payload)
    dailyContentEditingDayID.value = ''
    dailyContentTitleDraft.value = ''
    dailyContentNotesDraft.value = ''
    dailyContentEditorMode.value = 'edit'
    dailyContentNotice.value = '每日安排已保存，分享海报内容已同步'
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '保存每日安排失败'
  } finally {
    dailyContentSaving.value = false
  }
}
async function saveTripDescription() {
  if (readOnlyView.value || !selected.value || !tripDocument.value) return
  const previous = tripDocument.value.description_markdown || ''; tripDocument.value.description_markdown = tripDescriptionDraft.value.trim(); tripDescriptionSaving.value = true; error.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id), { method: 'PUT', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + selected.value.revision }, body: JSON.stringify(tripDocument.value) })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '保存行程说明失败')
    applyTripPayload(payload); tripDescriptionEditing.value = false; tripDescriptionDraft.value = ''; tripDescriptionEditorMode.value = 'edit'
  } catch (cause) { if (tripDocument.value) tripDocument.value.description_markdown = previous; error.value = cause instanceof Error ? cause.message : '保存行程说明失败' } finally { tripDescriptionSaving.value = false }
}
async function saveDescription() {
  if (readOnlyView.value || !selected.value || !tripDocument.value || !selectedTarget.value) return
  const target = selectedTarget.value
  const previousDescription = target.description_markdown || ''
  const previousTimeWindow = target.time_window ? { ...target.time_window } : undefined
  const arrival = arrivalTimeDraft.value.trim()
  const departure = departureTimeDraft.value.trim()
  if (arrival && departure && arrival > departure) {
    error.value = '到达时间不能晚于离开时间'
    return
  }
  target.description_markdown = descriptionDraft.value.trim()
  target.time_window = arrival || departure ? { ...(arrival ? { arrival } : {}), ...(departure ? { departure } : {}) } : undefined
  descriptionSaving.value = true
  error.value = ''
  const parentID = selectedStop.value?.id || ''
  const childID = selectedSubStop.value?.id || ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id), { method: 'PUT', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + selected.value.revision }, body: JSON.stringify(tripDocument.value) })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; updated_at?: string; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '保存规划点信息失败')
    applyTripPayload(payload)
    selectedStopId.value = parentID
    selectedSubStopId.value = childID
    cancelEditDescription()
  } catch (cause) {
    target.description_markdown = previousDescription
    target.time_window = previousTimeWindow
    error.value = cause instanceof Error ? cause.message : '保存规划点信息失败'
  } finally { descriptionSaving.value = false }
}


async function renderBaiduMap(preserveView = false) {
  if (!baiduKey.value || !mapContainer.value || !tripDocument.value) return
  const renderVersion = ++mapRenderVersion
  ++mapFocusVersion
  try {
    await loadBaiduMap()
    if (renderVersion !== mapRenderVersion) return
    if (!mapAPI || typeof mapAPI.Map !== 'function' || !mapContainer.value) throw new Error('百度 JSAPI 未提供可用的 Map 构造器；请检查浏览器端 AK、服务权限、域名白名单和当前浏览器环境')
    if (!mapInstance) {
      mapReady.value = false
      mapInstance = new mapAPI.Map(mapContainer.value, { enableIconClick: true, enableMapClick: true, fixCenterWhenResize: true })
      mapInstance.enableScrollWheelZoom()
      mapInstance.addEventListener?.('click', handleMapClick)
      mapInstance.addEventListener?.('spotclick', handleBaiduSpotClick)
      mapInstance.addEventListener?.('zoomend', handleMapZoomChange)
      mapInstance.addEventListener?.('moveend', handleMapZoomChange)
      mapInstance.addEventListener?.('tilesloaded', () => { mapReady.value = true; mapError.value = ''; mapWarning.value = ''; updateMapScale(); alignBaiduAttributionElements() })
      if (mapReadyTimer !== null) window.clearTimeout(mapReadyTimer)
      mapReadyTimer = window.setTimeout(() => {
        if (!mapReady.value) mapWarning.value = '百度地图底图加载较慢；请检查浏览器端 AK、' + window.location.hostname + ' 域名白名单和网络连接。地图仍可继续尝试加载。'
      }, 8000)
    }
    clearWeatherLabelExpiryTimer()
    mapInstance.clearOverlays()
    weatherLabelOverlays = []
    currentStopMarkers = []
    const points: any[] = []
    const visibleLabelIDs = computeVisibleLabelStopIDs(mapLabelPoints.value)
    for (const stop of mapStops.value) {
      const point = mapPointFor(stop)
      if (!point || point.crs !== 'bd09ll') continue
      const mapPoint = new mapAPI.Point(point.lng, point.lat)
      points.push(mapPoint)
      const carryOver = carryOverStop.value?.id === stop.id && selectedDay.value !== 'all'
      const isTarget = selectedTarget.value?.id === stop.id
      const icon = baiduPlanningPointIcon(stop.sequence, stop.kind, isTarget, carryOver, false)
      const marker = new mapAPI.Marker(mapPoint, icon ? { icon } : undefined)
      marker.__journeyinStopId = stop.id
      marker.__journeyinCarryOver = carryOver
      marker.__journeyinStop = stop
      marker.__journeyinTitle = carryOver ? '前日终点 · ' + stop.title : stop.title
      marker.__journeyinBadge = carryOver ? '' : stopDayBadge(stop)
      marker.__journeyinIsSubStop = false
      currentStopMarkers.push(marker)
      marker.addEventListener?.('click', () => {
        if (mapPickMode.value) { handleMapClick({ point: mapPoint }); return }
        if (carryOver) {
          const carryOverDayIndex = tripDocument.value?.days.findIndex(day => day.stops.some(item => item.id === stop.id)) ?? -1
          if (carryOverDayIndex >= 0) { selectedDay.value = carryOverDayIndex + 1; selectStop(stop) }
          return
        }
        selectStop(stop)
      })
      const badge = stopDayBadge(stop)
      const shouldShow = visibleLabelIDs.has(stop.id)
      attachMapLabel(marker, carryOver ? '前日终点 · ' + stop.title : stop.title, carryOver ? '' : badge, isTarget, shouldShow)
      mapInstance.addOverlay(marker)
    }
    for (const { child, parent } of mapSubStops.value) {
      const point = mapPointFor(child)
      if (!point || point.crs !== 'bd09ll') continue
      const mapPoint = new mapAPI.Point(point.lng, point.lat)
      const isChildTarget = selectedTarget.value?.id === child.id
      const icon = baiduPlanningPointIcon(child.sequence, child.kind, isChildTarget, false, true)
      const marker = new mapAPI.Marker(mapPoint, icon ? { icon } : undefined)
      marker.__journeyinSubStopId = child.id
      marker.__journeyinParentStopId = parent.id
      marker.__journeyinStop = child
      marker.__journeyinTitle = child.title
      marker.__journeyinBadge = ''
      marker.__journeyinIsSubStop = true
      currentStopMarkers.push(marker)
      marker.addEventListener?.('click', () => { if (mapPickMode.value) { handleMapClick({ point: mapPoint }); return }; selectSubStop(child, parent) })
      const shouldShow = visibleLabelIDs.has(child.id)
      attachMapLabel(marker, child.title, '', isChildTarget, shouldShow)
      mapInstance.addOverlay(marker)
    }
    updateWeatherLabelsVisibility(visibleLabelIDs)
    for (const day of visibleDays.value) for (const leg of day.legs || []) {
      const snapshot = chooseSnapshot(leg, 'baidu', planningMode.value)
      if (!snapshot || !snapshot.geometry) continue
      const line = snapshot.geometry.map(value => mapRoutePoint(value, snapshot.coordinate_system || 'bd09ll')).filter((point): point is Coord & { crs: string } => Boolean(point)).map(point => new mapAPI.Point(point.lng, point.lat))
      if (line.length > 1) {
        const style = getRoutePolylineStyle({ legId: leg.id })
        if (style.hasOutline) {
          const outlinePolyline = new mapAPI.Polyline(line, {
            strokeColor: style.outlineColor,
            strokeWeight: style.strokeWeight + style.borderWeight * 2,
            strokeOpacity: style.outlineOpacity,
          })
          outlinePolyline.__journeyinLegId = leg.id
          outlinePolyline.addEventListener?.('click', () => { selectedLegId.value = leg.id })
          mapInstance.addOverlay(outlinePolyline)
        }
        const polyline = new mapAPI.Polyline(line, {
          strokeColor: style.strokeColor,
          strokeWeight: style.strokeWeight,
          strokeOpacity: style.strokeOpacity,
        })
        polyline.__journeyinLegId = leg.id
        polyline.addEventListener?.('click', () => { selectedLegId.value = leg.id })
        mapInstance.addOverlay(polyline)
        attachRouteLabel(snapshot, leg.id, style.strokeColor)
      }
    }
    if (!preserveView) {
      const focusTarget = selectedTarget.value
      if (focusTarget) {
        await nextTick()
        if (renderVersion !== mapRenderVersion) return
        focusMapOnPoint(focusTarget)
      } else if (points.length) fitVisibleMapContent()
      else mapInstance.centerAndZoom('中国', 5)
    }
    applyMapType()
    mapError.value = ''
    renderSearchResultMarkers()
  } catch (cause) { mapReady.value = false; mapWarning.value = ''; mapError.value = safeMapError(cause, '地图初始化失败') }
}
function resetMapSDK() {
  try { mapInstance?.destroy?.() } catch { /* SDK cleanup is best effort */ }
  mapInstance = null
  mapAPI = null
  mapOverlays = []
  clearWeatherLabelExpiryTimer()
  currentStopMarkers = []
  weatherLabelOverlays = []
  atlasStopMarkers = []
  atlasTripLabels = []
  atlasPhotoMarkers = []
  radarMonitorMarkers = []
  radarMonitorLabels = []
  radarMapInitialFitDone = false
  if (radarMapRefreshTimer !== null) { window.clearTimeout(radarMapRefreshTimer); radarMapRefreshTimer = null }
  if (mapZoomDebounceTimer !== null) { window.clearTimeout(mapZoomDebounceTimer); mapZoomDebounceTimer = null }
  amapSatelliteLayer = null
  mapReady.value = false
  mapScale.value = null
  baiduAttributionObserver?.disconnect()
  baiduAttributionObserver = null
  mapWarning.value = ''
  if (mapReadyTimer !== null) { window.clearTimeout(mapReadyTimer); mapReadyTimer = null }
  if (mapContainer.value) {
    try { mapContainer.value.innerHTML = '' } catch { /* best effort */ }
  }
  try { BMapLoader.reset() } catch { /* loader reset is best effort */ }
  try { (AMapLoader as any).reset?.() } catch { /* loader reset is best effort */ }
  try {
    delete (window as any).AMap
    delete (window as any).AMapUI
    delete (window as any).Loca
  } catch { /* cleanup is best effort */ }
  mapScriptPromise = null
  amapScriptPromise = null
  loadedMapKey = ''
  loadedAMapKey = ''
}
async function loadBaiduMap() {
  const currentKey = baiduKey.value.trim()
  if (!currentKey) return
  if (loadedMapKey && loadedMapKey !== currentKey) resetMapSDK()
  if (mapAPI && typeof mapAPI.Map === 'function') return
  if (!mapScriptPromise) {
    mapScriptPromise = BMapLoader.load({ ak: currentKey, version: '4.0', timeout: 8000 }).then(namespace => {
      mapAPI = namespace
      loadedMapKey = currentKey
    })
  }
  try { await mapScriptPromise } catch (cause) { resetMapSDK(); throw cause }
}
async function loadAMap() {
  const currentKey = amapKey.value.trim()
  if (!currentKey) return
  if (loadedAMapKey && loadedAMapKey !== currentKey) resetMapSDK()
  if (mapAPI && typeof mapAPI.Map === 'function' && loadedAMapKey === currentKey) return
  if (!amapScriptPromise) {
    const proxyPath = capabilities.value?.map_providers?.amap?.security_proxy_path || '/_AMapService'
    if (capabilities.value?.map_providers?.amap?.security_js_code_configured !== false && proxyPath) {
      window._AMapSecurityConfig = { serviceHost: new URL(proxyPath, window.location.origin).toString().replace(/\/$/, '') }
    } else {
      delete (window as any)._AMapSecurityConfig
    }
    amapScriptPromise = AMapLoader.load({ key: currentKey, version: '2.0', plugins: ['AMap.Scale', 'AMap.TileLayer.Satellite'] }).then(namespace => {
      mapAPI = namespace
      loadedAMapKey = currentKey
    })
  }
  try { await amapScriptPromise } catch (cause) { resetMapSDK(); throw cause }
}
function safeMapError(cause: unknown, fallback: string) { const message = cause instanceof Error ? cause.message : String(cause || ''); return (message || fallback).replace(/([?&](?:ak|key|jscode)=)[^&\s'\"]+/gi, '$1<redacted>') }
function amapPointToArray(point: Coord) { return [point.lng, point.lat] }
function addAMapOverlay(overlay: any) { mapInstance?.add?.(overlay); mapOverlays.push(overlay); return overlay }
function clearWeatherLabelExpiryTimer() { if (weatherLabelExpiryTimer !== null) { window.clearTimeout(weatherLabelExpiryTimer); weatherLabelExpiryTimer = null } }
function clearAMapOverlays() { clearWeatherLabelExpiryTimer(); mapInstance?.clearMap?.(); mapOverlays = []; currentStopMarkers = []; weatherLabelOverlays = []; atlasStopMarkers = []; atlasTripLabels = []; radarMonitorMarkers = []; radarMonitorLabels = [] }
function renderStopPinHTML(sequence: number | string, isTarget: boolean, isCarryOver: boolean, kind?: string): string {
  const bg = planningPointCategoryColor(kind)
  const text = isCarryOver ? '‹' : String(sequence)
  const strokePath = isTarget
    ? '<path d="M11 1C5.48 1 1 5.48 1 11C1 18.6 11 28.5 11 28.5C11 28.5 21 18.6 21 11C21 5.48 16.52 1 11 1Z" stroke="#ffe58f" stroke-width="1.2"/>'
    : ''
  const targetClass = isTarget ? ' is-target' : isCarryOver ? ' is-carry-over' : ''
  return '<div class="journey-stop-pin' + targetClass + '">' +
    '<svg width="20" height="27" viewBox="0 0 22 30" fill="none" xmlns="http://www.w3.org/2000/svg">' +
    '<path d="M11 0C4.925 0 0 4.925 0 11C0 19.25 11 30 11 30C11 30 22 19.25 22 11C22 4.925 17.075 0 11 0Z" fill="' + bg + '"/>' +
    strokePath +
    '<text x="11" y="14.5" text-anchor="middle" fill="#ffffff" font-size="10.5" font-weight="900" font-family="-apple-system, sans-serif">' + text + '</text>' +
    '</svg>' +
    '</div>'
}

function renderSubStopPinHTML(sequence: number | string, isTarget: boolean, kind?: string): string {
  const bg = planningPointCategoryColor(kind)
  const targetClass = isTarget ? ' is-target' : ''
  const strokePath = isTarget ? ' stroke="#ffe58f" stroke-width="1.2"' : ''
  return '<div class="journey-stop-pin is-sub-stop' + targetClass + '">' +
    '<svg width="18" height="18" viewBox="0 0 18 18" fill="none" xmlns="http://www.w3.org/2000/svg">' +
    '<circle cx="9" cy="9" r="8.5" fill="' + bg + '"' + strokePath + '/>' +
    '<text x="9" y="12.5" text-anchor="middle" fill="#ffffff" font-size="9.5" font-weight="800" font-family="-apple-system, sans-serif">' + sequence + '</text>' +
    '</svg>' +
    '</div>'
}

function dayMapWeatherLabel(stop: Stop | SubStop, carryOver = false): string {
  if (selectedDay.value === 'all' || carryOver || !tripDocument.value) return ''
  const day = tripDocument.value.days[selectedDay.value - 1]
  if (!day || dayForStop(stop)?.id !== day.id) return ''
  return formatDayWeatherBadge(stop.weather, day.date, Date.now(), tripDocument.value.timezone)
}
function weatherOverlayHTML(text: string): string {
  return '<span class="journey-map-weather-badge"><span class="journey-map-weather-icon" aria-hidden="true">' + iconForWeatherLabel(text) + '</span>' + escapeHTML(text) + '</span>'
}
function updateWeatherLabelsVisibility(nameIDs = computeVisibleLabelStopIDs(mapLabelPoints.value)) {
  clearWeatherLabelExpiryTimer()
  for (const overlay of weatherLabelOverlays) {
    try {
      if (selectedMapProvider.value === 'amap') mapInstance?.remove?.(overlay)
      else mapInstance?.removeOverlay?.(overlay)
    } catch { /* overlay may have been cleared by a map redraw */ }
  }
  weatherLabelOverlays = []
  if (!mapInstance || !mapAPI || selectedDay.value === 'all' || mapLabelMode.value === 'none') return
  let nextWeatherExpiry = Number.POSITIVE_INFINITY
  const now = Date.now()
  const candidates = currentStopMarkers.map(marker => {
    const stop = marker.__journeyinStop as Stop | SubStop
    const id = marker.__journeyinIsSubStop ? marker.__journeyinSubStopId : marker.__journeyinStopId
    const point = pointForProvider(stop, selectedMapProvider.value)
    const pixel = point ? getMapPointScreenPixel(point) : null
    const weatherText = dayMapWeatherLabel(stop, Boolean(marker.__journeyinCarryOver))
    const expiry = stop.weather?.expires_at
    const expiresAt = typeof expiry === 'string' ? Date.parse(expiry) : Number.NaN
    if (weatherText && Number.isFinite(expiresAt) && expiresAt > now) nextWeatherExpiry = Math.min(nextWeatherExpiry, expiresAt)
    return { id: String(id || ''), x: pixel?.x ?? null, y: pixel?.y ?? null, hasWeather: Boolean(weatherText), nameVisible: nameIDs.has(id), labelWidth: Math.min(150, 30 + [...weatherText].length * 9) }
  })
  const visible = visibleWeatherLabelIDs(candidates, mapLabelMode.value, mapVisibleRect())
  for (const marker of currentStopMarkers) {
    const id = marker.__journeyinIsSubStop ? marker.__journeyinSubStopId : marker.__journeyinStopId
    if (!visible.has(id)) continue
    const text = dayMapWeatherLabel(marker.__journeyinStop, Boolean(marker.__journeyinCarryOver))
    const position = marker.getPosition?.()
    if (!position || !text) continue
    if (selectedMapProvider.value === 'amap') {
      const overlay = new mapAPI.Marker({ position, content: weatherOverlayHTML(text), offset: new mapAPI.Pixel(14, 18), zIndex: 70, clickable: false })
      mapInstance.add?.(overlay)
      weatherLabelOverlays.push(overlay)
    } else if (typeof mapAPI.Label === 'function' && typeof mapAPI.Size === 'function') {
      const overlay = new mapAPI.Label(weatherOverlayHTML(text), { offset: new mapAPI.Size(16, 12) })
      overlay.setPosition?.(position)
      overlay.setStyle?.({ border: '0', padding: '0', backgroundColor: 'transparent', boxShadow: 'none', pointerEvents: 'none', zIndex: 5 })
      mapInstance.addOverlay?.(overlay)
      weatherLabelOverlays.push(overlay)
    }
  }
  if (Number.isFinite(nextWeatherExpiry)) {
    const delay = Math.max(1, Math.min(2_147_483_647, nextWeatherExpiry - Date.now() + 1))
    weatherLabelExpiryTimer = window.setTimeout(() => {
      weatherLabelExpiryTimer = null
      updateWeatherLabelsVisibility()
    }, delay)
  }
}
function attachAMapLabel(marker: any, title: string, dayBadge = '', isTarget = false, shouldShow = true) {
  if (typeof marker.setLabel !== 'function') return
  if (!shouldShow) {
    try { marker.setLabel({ content: '' }) } catch { /* best effort */ }
    return
  }
  const badgeHtml = dayBadge ? '<span style="display:inline-block;margin-left:5px;padding:1px 5px;background:#0284c7;color:#fff;border-radius:4px;font-size:10px;line-height:13px;font-weight:700;">' + escapeHTML(dayBadge) + '</span>' : ''
  const highlightStyle = isTarget ? 'border-color:#ff9a78;background:#13373fee;box-shadow:0 0 0 2px #ff9a7888, 0 4px 14px #0008;z-index:999;' : ''
  const content = '<span class="journey-map-marker-label' + (isTarget ? ' is-target' : '') + '" style="display:inline-flex;align-items:center;padding:4px 8px;border:1px solid #0b2f35;border-radius:8px;color:#ffffff;background:#173f47ee;box-shadow:0 3px 10px #0006;font-size:12px;font-weight:700;line-height:16px;white-space:nowrap;text-shadow:0 1px 2px #0008;' + highlightStyle + '">' + escapeHTML(title) + badgeHtml + '</span>'

  // 智能自适应展开方向：若图钉位于视口右侧边缘附近，自动改为向左展开
  let direction: 'right' | 'left' = 'right'
  let offset = new mapAPI.Pixel(14, -8)
  try {
    const pos = marker.getPosition?.()
    if (pos && mapInstance?.lngLatToContainer) {
      const pixel = mapInstance.lngLatToContainer(pos)
      const px = Array.isArray(pixel) ? pixel[0] : typeof pixel?.getX === 'function' ? pixel.getX() : pixel?.x
      const containerW = mapContainer.value?.clientWidth || window.innerWidth
      const rect = mapVisibleRect()
      const rightLimit = rect ? rect.right : containerW
      if (typeof px === 'number' && px > rightLimit - 180) {
        direction = 'left'
        offset = new mapAPI.Pixel(-14, -8)
      }
    }
  } catch {}

  marker.setLabel({ content, direction, offset })
  if (isTarget && typeof marker.setTop === 'function') {
    marker.setTop(true)
  }
}
function attachAMapRouteLabel(snapshot: { geometry?: Array<[number, number]> | Array<Coord>; coordinate_system?: string; distance_m?: number; duration_s?: number }, legId = '', routeColor = '#24695c') {
  if (!snapshot.geometry?.length || typeof mapAPI?.Text !== 'function') return
  const isLegSelected = Boolean(legId && selectedLegId.value === legId)
  if (!shouldShowRouteLabel(snapshot.distance_m, isLegSelected)) return
  const text = [formatDistance(snapshot.distance_m), formatDuration(snapshot.duration_s)].filter(Boolean).join(' · ')
  if (!text) return
  const middle = mapRoutePointFor(snapshot.geometry[Math.floor(snapshot.geometry.length / 2)], snapshot.coordinate_system || 'gcj02', 'amap')
  if (!middle) return
  addAMapOverlay(new mapAPI.Text({
    text,
    position: amapPointToArray(middle),
    collision: true,
    allowCollision: false,
    zIndex: isLegSelected ? 120 : 60,
    style: {
      backgroundColor: isLegSelected ? '#e56a4ded' : (routeColor.startsWith('#') && routeColor.length === 7 ? routeColor + 'dd' : '#24695cdd'),
      color: '#ffffff',
      border: '0',
      borderRadius: '999px',
      padding: '4px 8px',
      fontSize: '11px',
      lineHeight: '15px',
      whiteSpace: 'nowrap',
      boxShadow: '0 3px 10px #0003',
    }
  }))
}
function focusAMapPoint(stop: Stop | SubStop) {
  if (!mapInstance || selectedMapProvider.value !== 'amap') return
  const point = pointForProvider(stop, 'amap')
  if (!point) return
  const focusVersion = ++mapFocusVersion
  mapInstance.resize?.()
  const pt = amapPointToArray(point)

  if (typeof mapInstance.setZoomAndCenter === 'function') {
    mapInstance.setZoomAndCenter(SELECTED_STOP_ZOOM, pt, true)
  } else {
    mapInstance.setZoom?.(SELECTED_STOP_ZOOM, true)
    mapInstance.setCenter?.(pt, true)
  }

  const alignVisibleCenter = () => {
    if (focusVersion !== mapFocusVersion || !mapAPI?.Pixel || !mapInstance?.containerToLngLat) return
    const viewport = mapFocusViewport()
    if (!viewport) return
    const container = mapContainer.value
    const fullW = container?.clientWidth || 0
    const fullH = container?.clientHeight || 0
    if (!(fullW > 0) || !(fullH > 0)) return

    const currentPixel = getMapPointScreenPixel(point)
    const curX = currentPixel ? currentPixel.x : fullW / 2
    const curY = currentPixel ? currentPixel.y : fullH / 2

    const targetX = viewport.x
    const targetY = isMobileViewport() ? Math.min(fullH - 36, viewport.y + 10) : viewport.y
    const deltaX = targetX - curX
    const deltaY = targetY - curY
    if (Math.abs(deltaX) < 1.5 && Math.abs(deltaY) < 1.5) return

    const targetPixel = new mapAPI.Pixel(fullW / 2 - deltaX, fullH / 2 - deltaY)
    const adjustedCenter = mapInstance.containerToLngLat(targetPixel)
    if (adjustedCenter) mapInstance.setCenter(adjustedCenter, true)
  }

  window.requestAnimationFrame(() => {
    alignVisibleCenter()
    window.setTimeout(() => {
      if (focusVersion === mapFocusVersion) alignVisibleCenter()
    }, 120)
  })
}

function searchResultMapPoint(result: PlaceCandidate, provider: 'baidu' | 'amap'): (Coord & { crs: string }) | null {
  const location = result.location
  if (!location || !Number.isFinite(location.lat) || !Number.isFinite(location.lng)) return null
  const crs = candidateCoordinateCRS(result)
  if (!crs) return null
  return mapRoutePointFor({ lat: location.lat, lng: location.lng } as Coord, crs, provider)
}

function searchResultBaiduIcon(selected: boolean, label: string): any {
  if (typeof mapAPI?.Icon !== 'function' || typeof mapAPI?.Size !== 'function') return undefined
  const color = selected ? '#e56a4d' : '#0e7490'
  const svg = '<svg xmlns="http://www.w3.org/2000/svg" width="26" height="26" viewBox="0 0 26 26"><circle cx="13" cy="13" r="11" fill="' + color + '" stroke="#ffffff" stroke-width="2"/><text x="13" y="16.5" text-anchor="middle" font-size="11" font-weight="700" fill="#ffffff" font-family="sans-serif">' + label + '</text></svg>'
  return new mapAPI.Icon('data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg), new mapAPI.Size(26, 26))
}



function baiduPlanningPointIcon(sequence: number | string, kind?: string, isTarget = false, isCarryOver = false, isChild = false): any {
  if (typeof mapAPI?.Icon !== 'function' || typeof mapAPI?.Size !== 'function') return undefined
  const color = planningPointCategoryColor(kind)
  const text = isCarryOver ? '‹' : String(sequence)
  const selectedStroke = isTarget ? ' stroke="#ffe58f" stroke-width="2"' : ' stroke="#ffffff" stroke-width="1.5"'
  const svg = isChild
    ? '<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20"><circle cx="10" cy="10" r="8.5" fill="' + color + '"' + selectedStroke + '/><text x="10" y="13.5" text-anchor="middle" font-size="9" font-weight="800" fill="#ffffff" font-family="sans-serif">' + text + '</text></svg>'
    : '<svg xmlns="http://www.w3.org/2000/svg" width="26" height="34" viewBox="0 0 26 34"><path d="M13 1C6.4 1 1 6.4 1 13c0 8.5 12 20 12 20s12-11.5 12-20C25 6.4 19.6 1 13 1Z" fill="' + color + '"' + selectedStroke + '/><text x="13" y="16" text-anchor="middle" font-size="10" font-weight="900" fill="#ffffff" font-family="sans-serif">' + text + '</text></svg>'
  const width = isChild ? 20 : 26
  const height = isChild ? 20 : 34
  return new mapAPI.Icon('data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg), new mapAPI.Size(width, height), { anchor: new mapAPI.Size(width / 2, height) })
}

function clearSearchResultMarkers() {
  for (const overlay of searchResultMarkers) {
    try {
      if (selectedMapProvider.value === 'amap') mapInstance?.remove?.(overlay)
      else mapInstance?.removeOverlay?.(overlay)
    } catch { /* best effort */ }
  }
  searchResultMarkers.length = 0
}

function focusMapOnSearchResult(result: PlaceCandidate) {
  if (!mapInstance || !mapAPI) return
  const point = searchResultMapPoint(result, selectedMapProvider.value)
  if (!point) return
  const focusVersion = ++mapFocusVersion
  mapInstance.resize?.()
  if (selectedMapProvider.value === 'amap') {
    const pt = amapPointToArray(point)
    if (typeof mapInstance.setZoomAndCenter === 'function') mapInstance.setZoomAndCenter(SELECTED_STOP_ZOOM, pt, true)
    else { mapInstance.setZoom?.(SELECTED_STOP_ZOOM, true); mapInstance.setCenter?.(pt, true) }
  } else {
    const mapPoint = new mapAPI.Point(point.lng, point.lat)
    if (typeof mapInstance.centerAndZoom === 'function') mapInstance.centerAndZoom(mapPoint, SELECTED_STOP_ZOOM, { noAnimation: true })
    else { mapInstance.setCenter?.(mapPoint); mapInstance.setZoom?.(SELECTED_STOP_ZOOM, { zoomCenter: mapPoint }) }
  }
  const alignVisibleCenter = () => {
    if (focusVersion !== mapFocusVersion) return
    const rect = mapVisibleRect()
    if (!rect) return
    const container = mapContainer.value
    const fullW = container?.clientWidth || 0
    const fullH = container?.clientHeight || 0
    if (!(fullW > 0) || !(fullH > 0)) return
    const visibleCenterX = (rect.left + rect.right) / 2
    const visibleCenterY = (rect.top + rect.bottom) / 2
    const targetX = visibleCenterX
    const targetY = isMobileViewport() ? Math.min(fullH - 36, visibleCenterY + 10) : visibleCenterY
    const offsetX = targetX - fullW / 2
    const offsetY = targetY - fullH / 2
    if (Math.abs(offsetX) < 2 && Math.abs(offsetY) < 2) return
    if (selectedMapProvider.value === 'amap') {
      if (!mapAPI?.Pixel || !mapInstance?.containerToLngLat) return
      const targetPixel = new mapAPI.Pixel(fullW / 2 - offsetX, fullH / 2 - offsetY)
      const adjustedCenter = mapInstance.containerToLngLat(targetPixel)
      if (adjustedCenter) mapInstance.setCenter(adjustedCenter, true)
    } else {
      if (!mapAPI?.Pixel || !mapInstance?.pixelToPoint) return
      const targetPixel = new mapAPI.Pixel(fullW / 2 - offsetX, fullH / 2 - offsetY)
      const adjustedCenter = mapInstance.pixelToPoint(targetPixel)
      if (adjustedCenter) mapInstance.setCenter(adjustedCenter, { noAnimation: true })
    }
  }
  window.requestAnimationFrame(() => {
    alignVisibleCenter()
    window.setTimeout(() => {
      if (focusVersion === mapFocusVersion) alignVisibleCenter()
    }, 120)
  })
}

function renderSearchResultMarkers() {
  if (!mapInstance || !mapAPI || panelMode.value !== 'search' || !searchResults.value.length) { clearSearchResultMarkers(); return }
  clearSearchResultMarkers()
  const containerW = mapContainer.value?.clientWidth || window.innerWidth
  const rect = mapVisibleRect()
  const rightLimit = rect ? rect.right : containerW

  searchResults.value.forEach((result, index) => {
    const point = searchResultMapPoint(result, selectedMapProvider.value)
    if (!point) return
    const selected = index === selectedSearchResultIndex.value
    const label = String(index + 1)
    let marker: any = null
    if (selectedMapProvider.value === 'amap') {
      marker = new mapAPI.Marker({
        position: amapPointToArray(point),
        title: result.name,
        content: '<div class="search-result-pin' + (selected ? ' selected' : '') + '"><span>' + label + '</span></div>',
        offset: new mapAPI.Pixel(-13, -13),
        zIndex: selected ? 150 : 120
      })
      marker.on?.('click', () => selectSearchResult(index))
      if (selected && typeof marker.setLabel === 'function') {
        let dir: 'right' | 'left' = 'right'
        let off = new mapAPI.Pixel(14, -6)
        try {
          const px = mapInstance.lngLatToContainer?.(new mapAPI.LngLat(point.lng, point.lat))
          const screenX = Array.isArray(px) ? px[0] : typeof px?.getX === 'function' ? px.getX() : px?.x
          if (typeof screenX === 'number' && screenX > rightLimit - 180) {
            dir = 'left'
            off = new mapAPI.Pixel(-14, -6)
          }
        } catch {}
        marker.setLabel({
          content: '<span style="display:inline-block;padding:3px 8px;border-radius:6px;background:#173f47ee;color:#fff;font-size:11px;font-weight:700;box-shadow:0 3px 10px rgba(0,0,0,0.3);border:1.5px solid #e56a4d;white-space:nowrap;cursor:pointer;">' + escapeHTML(result.name) + '</span>',
          direction: dir,
          offset: off
        })
      }
      mapInstance.add?.(marker)
    } else {
      const mapPoint = new mapAPI.Point(point.lng, point.lat)
      const icon = searchResultBaiduIcon(selected, label)
      marker = new mapAPI.Marker(mapPoint, icon ? { icon } : undefined)
      marker.addEventListener?.('click', () => selectSearchResult(index))
      if (selected && mapAPI?.Label) {
        let off = new mapAPI.Size(16, -18)
        try {
          const px = mapInstance.pointToPixel?.(mapPoint)
          const screenX = typeof px?.x === 'number' ? px.x : null
          if (typeof screenX === 'number' && screenX > rightLimit - 180) {
            const estWidth = Math.max(60, result.name.length * 12 + 20)
            off = new mapAPI.Size(-estWidth - 10, -18)
          }
        } catch {}
        const labelObj = new mapAPI.Label(result.name, { offset: off })
        labelObj.setStyle?.({
          color: '#fff',
          backgroundColor: '#173f47ee',
          border: '1.5px solid #e56a4d',
          borderRadius: '6px',
          padding: '3px 7px',
          fontSize: '11px',
          fontWeight: '700',
          cursor: 'pointer'
        })
        marker.setLabel(labelObj)
      }
      mapInstance.addOverlay(marker)
    }
    searchResultMarkers.push(marker)
  })
}

function selectSearchResult(index: number) {
  const result = searchResults.value[index]
  if (!result) return
  selectedSearchResultIndex.value = index
  focusMapOnSearchResult(result)
  renderSearchResultMarkers()
}

async function renderAMapMap(preserveView = false) {
  if (!amapKey.value || !mapContainer.value || !tripDocument.value) return
  const renderVersion = ++mapRenderVersion
  ++mapFocusVersion
  try {
    await loadAMap()
    if (renderVersion !== mapRenderVersion) return
    if (!mapAPI || typeof mapAPI.Map !== 'function' || !mapContainer.value) throw new Error('高德 JS API 2.0 未提供可用的 Map 构造器；请检查 JS Key、安全密钥、域名白名单和网络连接')
    if (!mapInstance || loadedMapKey) {
      if (mapInstance) { try { mapInstance.destroy?.() } catch { /* best effort */ } }
      mapReady.value = false
      const first = mapStops.value.map(stop => pointForProvider(stop, 'amap')).find(Boolean)
      mapInstance = new mapAPI.Map(mapContainer.value, {
        viewMode: '2D',
        zoom: first ? 12 : 5,
        center: first ? amapPointToArray(first) : [116.397428, 39.90923],
        resizeEnable: true,
        isHotspot: true,
      })
      mapInstance.on?.('click', (event: any) => {
        const lnglat = event?.lnglat
        const lng = Number(lnglat?.lng ?? lnglat?.getLng?.())
        const lat = Number(lnglat?.lat ?? lnglat?.getLat?.())
        if (Number.isFinite(lng) && Number.isFinite(lat)) handleMapClick({ point: { lng, lat, crs: 'gcj02' } })
      })
      mapInstance.on?.('hotspotclick', handleAMapHotspotClick)
      mapInstance.on?.('zoomend', handleMapZoomChange)
      mapInstance.on?.('moveend', handleMapZoomChange)
      mapInstance.on?.('complete', () => { mapReady.value = true; mapError.value = ''; mapWarning.value = ''; updateMapScale() })
      mapInstance.on?.('error', (err: any) => {
        console.error('AMap runtime error:', err)
        mapError.value = safeMapError(err, '高德地图运行异常')
      })
      if (mapReadyTimer !== null) window.clearTimeout(mapReadyTimer)
      mapReadyTimer = window.setTimeout(() => { if (!mapReady.value) mapWarning.value = '高德地图底图加载较慢；请检查 JS Key、安全密钥、域名白名单和网络连接。地图仍可继续尝试加载。' }, 8000)
      loadedMapKey = ''
    }
    mapInstance.resize?.()
    clearAMapOverlays()
    currentStopMarkers = []
    const points: any[] = []
    const visibleLabelIDs = computeVisibleLabelStopIDs(mapLabelPoints.value)
    for (const stop of mapStops.value) {
      const point = pointForProvider(stop, 'amap')
      if (!point) continue
      const mapPoint = amapPointToArray(point)
      points.push(mapPoint)
      const carryOver = carryOverStop.value?.id === stop.id && selectedDay.value !== 'all'
      const isTarget = selectedTarget.value?.id === stop.id
      const marker = addAMapOverlay(new mapAPI.Marker({
        position: mapPoint,
        title: carryOver ? '前日终点 · ' + stop.title : stop.title,
        content: renderStopPinHTML(stop.sequence, isTarget, carryOver, stop.kind),
        offset: new mapAPI.Pixel(-10, -27),
        zIndex: isTarget ? 150 : 100
      }))
      marker.__journeyinStopId = stop.id
      marker.__journeyinCarryOver = carryOver
      marker.__journeyinStop = stop
      marker.__journeyinTitle = carryOver ? '前日终点 · ' + stop.title : stop.title
      marker.__journeyinBadge = carryOver ? '' : stopDayBadge(stop)
      marker.__journeyinIsSubStop = false
      currentStopMarkers.push(marker)
      marker.on?.('click', () => {
        if (mapPickMode.value) { handleMapClick({ point: { lng: point.lng, lat: point.lat, crs: 'gcj02' } }); return }
        if (carryOver) {
          const carryOverDayIndex = tripDocument.value?.days.findIndex(day => day.stops.some(item => item.id === stop.id)) ?? -1
          if (carryOverDayIndex >= 0) { selectedDay.value = carryOverDayIndex + 1; selectStop(stop) }
          return
        }
        selectStop(stop)
      })
      const badge = stopDayBadge(stop)
      const shouldShow = visibleLabelIDs.has(stop.id)
      attachAMapLabel(marker, carryOver ? '前日终点 · ' + stop.title : stop.title, carryOver ? '' : badge, isTarget, shouldShow)
    }
    for (const { child, parent } of mapSubStops.value) {
      const point = pointForProvider(child, 'amap')
      if (!point) continue
      const mapPoint = amapPointToArray(point)
      const isChildTarget = selectedTarget.value?.id === child.id
      const marker = addAMapOverlay(new mapAPI.Marker({
        position: mapPoint,
        title: child.title,
        content: renderSubStopPinHTML(child.sequence, isChildTarget, child.kind),
        offset: new mapAPI.Pixel(-9, -9),
        zIndex: isChildTarget ? 150 : 90
      }))
      marker.__journeyinSubStopId = child.id
      marker.__journeyinParentStopId = parent.id
      marker.__journeyinStop = child
      marker.__journeyinTitle = child.title
      marker.__journeyinBadge = ''
      marker.__journeyinIsSubStop = true
      currentStopMarkers.push(marker)
      marker.on?.('click', () => { if (mapPickMode.value) { handleMapClick({ point: { lng: point.lng, lat: point.lat, crs: 'gcj02' } }); return }; selectSubStop(child, parent) })
      const shouldShow = visibleLabelIDs.has(child.id)
      attachAMapLabel(marker, child.title, '', isChildTarget, shouldShow)
    }
    updateWeatherLabelsVisibility(visibleLabelIDs)
    for (const day of visibleDays.value) for (const leg of day.legs || []) {
      const snapshot = chooseSnapshot(leg, 'amap', planningMode.value)
      if (!snapshot?.geometry?.length) continue
      const line = snapshot.geometry.map(value => mapRoutePointFor(value, snapshot.coordinate_system || 'gcj02', 'amap')).filter((point): point is Coord & { crs: string } => Boolean(point)).map(point => amapPointToArray(point))
      if (line.length < 2) continue
      const style = getRoutePolylineStyle({ legId: leg.id })
      const polylineOptions: any = {
        path: line,
        strokeColor: style.strokeColor,
        strokeWeight: style.strokeWeight,
        strokeOpacity: style.strokeOpacity,
        lineJoin: 'round',
        showDir: true,
        zIndex: 50,
      }
      if (style.hasOutline) {
        polylineOptions.isOutline = true
        polylineOptions.outlineColor = style.outlineColor
        polylineOptions.borderWeight = style.borderWeight
      }
      const polyline = addAMapOverlay(new mapAPI.Polyline(polylineOptions))
      polyline.__journeyinLegId = leg.id
      polyline.on?.('click', () => { selectedLegId.value = leg.id })
      attachAMapRouteLabel(snapshot, leg.id, style.strokeColor)
    }
    if (!preserveView) {
      const focusTarget = selectedTarget.value
      if (focusTarget) { await nextTick(); if (renderVersion !== mapRenderVersion) return; focusAMapPoint(focusTarget) }
      else if (points.length) fitVisibleMapContent()
      else mapInstance.setCenter?.([116.397428, 39.90923])
    }
    applyMapType()
    mapError.value = ''
    renderSearchResultMarkers()
  } catch (cause) {
    mapReady.value = false
    mapWarning.value = ''
    mapError.value = safeMapError(cause, '高德地图初始化失败')
  }
}
// Coalesce map work requested by reactive updates and explicit UI actions into
// one animation frame. A non-preserving request wins so explicit navigation can
// still refit the view, while small document mutations retain the current view.
function renderMap(options?: { preserveView?: boolean }): Promise<void> {
  const preserveView = options?.preserveView ?? false
  if (queuedMapRender) {
    queuedMapRenderPreserveView = queuedMapRenderPreserveView && preserveView
    return queuedMapRender
  }
  queuedMapRenderPreserveView = preserveView
  queuedMapRender = new Promise(resolve => {
    window.requestAnimationFrame(() => {
      const pending = queuedMapRenderPreserveView
      queuedMapRender = null
      void renderMapNow({ preserveView: pending }).then(resolve, resolve)
    })
  })
  return queuedMapRender
}

async function renderMapNow(options?: { preserveView?: boolean }) {
  if (!mapContainer.value) return
  const preserveView = options?.preserveView ?? false
  if (tripView.value === 'atlas') return renderAtlasMap(preserveView)
  if (tripView.value === 'radar') return renderRadarMap(preserveView)
  if (!tripDocument.value) return
  if (!key.value) { resetMapSDK(); return }
  if (selectedMapProvider.value === 'amap') await renderAMapMap(preserveView)
  else await renderBaiduMap(preserveView)
  renderTripPhotoMarkers()
}

function toggleAtlasSheetBreakpoint() {
  const next: SheetBreakpoint = sheetBreakpoint.value === 'peek' ? 'half' : 'peek'
  setSheetBreakpoint(next)
}
const atlasPanelCollapsed = computed(() => sheetBreakpoint.value === 'peek')

async function loadAtlasData() {
  atlasLoading.value = true
  try {
    const resp = await apiFetch('/api/v1/atlas')
    if (!resp.ok) throw new Error('无法读取足迹漫游数据')
    atlasData.value = (await resp.json()) as AtlasSummaryResponse
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '读取足迹数据失败'
  } finally {
    atlasLoading.value = false
  }
}

async function loadPhotoStatus() {
  try {
    const resp = await apiFetch('/api/v1/photos/status')
    if (resp.ok) {
      photoStatus.value = (await resp.json()) as PhotoStatus
    }
  } catch {
    /* ignore */
  }
}

async function loadAtlasPhotos() {
  if (!photoStatus.value?.enabled) return
  try {
    const crs = selectedMapProvider.value === 'baidu' ? 'bd09ll' : 'gcj02'
    const resp = await apiFetch('/api/v1/photos/atlas?crs=' + crs)
    if (resp.ok) {
      atlasPhotos.value = (await resp.json()) as PhotoAtlasItem[]
    }
  } catch (cause) {
    console.warn('load atlas photos failed:', cause)
  }
}

async function ensureTripMapPhotoData() {
  if (!isAdmin.value || !ownerWorkspace.value) return
  if (!photoStatus.value) await loadPhotoStatus()
  if (tripMapShowPhotos.value && photoStatus.value?.enabled) await loadAtlasPhotos()
  renderTripPhotoMarkers()
}

async function triggerPhotoSync() {
  if (photoSyncing.value) return
  photoSyncing.value = true
  try {
    await apiFetch('/api/v1/photos/sync', { method: 'POST' })
    window.setTimeout(async () => {
      await loadPhotoStatus()
      await loadAtlasPhotos()
      photoSyncing.value = false
      if (tripView.value === 'atlas') void renderAtlasMap(true)
      else renderTripPhotoMarkers()
    }, 1500)
  } catch {
    photoSyncing.value = false
  }
}

function clusterPhotos(photos: PhotoAtlasItem[], zoom: number): PhotoCluster[] {
  if (!photos || !photos.length) return []
  if (zoom >= 17) {
    return photos.map(p => ({
      id: 'single_' + p.id,
      lat: p.lat,
      lng: p.lng,
      count: 1,
      cover: p,
      photos: [p]
    }))
  }
  // 按照屏幕像素聚合跨度 64px 动态计算经纬度网格步长
  const gridSize = (360 / (Math.pow(2, zoom) * 256)) * 64
  const grid = new Map<string, PhotoAtlasItem[]>()
  for (const p of photos) {
    const gx = Math.floor(p.lng / gridSize)
    const gy = Math.floor(p.lat / gridSize)
    const key = gx + '_' + gy
    const list = grid.get(key)
    if (list) list.push(p)
    else grid.set(key, [p])
  }

  const clusters: PhotoCluster[] = []
  grid.forEach((items, key) => {
    let sumLat = 0
    let sumLng = 0
    for (const item of items) {
      sumLat += item.lat
      sumLng += item.lng
    }
    const sorted = [...items].sort((a, b) => b.taken_at.localeCompare(a.taken_at))
    clusters.push({
      id: 'cluster_' + key,
      lat: sumLat / items.length,
      lng: sumLng / items.length,
      count: items.length,
      cover: sorted[0],
      photos: sorted
    })
  })
  return clusters
}

function clearAtlasPhotoMarkers() {
  if (selectedMapProvider.value === 'amap') {
    atlasPhotoMarkers.forEach(m => {
      try { mapInstance?.remove?.(m) } catch {}
    })
  } else {
    atlasPhotoMarkers.forEach(m => {
      try { mapInstance?.removeOverlay?.(m) } catch {}
    })
  }
  atlasPhotoMarkers = []
}

function renderPhotoMarkers(photos: PhotoAtlasItem[], enabled: boolean) {
  clearAtlasPhotoMarkers()
  if (!enabled || !photoStatus.value?.enabled || !photos.length || !mapInstance) return
  const zoom = mapInstance.getZoom?.() || 5
  const clusters = clusterPhotos(photos, zoom)

  clusters.forEach(cluster => {
    const badgeHTML = cluster.count > 1 ? '<span class="photo-cluster-badge">' + cluster.count + '</span>' : ''
    const estimatedCount = cluster.photos.filter(photo => photo.location_source === 'time_match').length
    const estimatedBadgeHTML = estimatedCount ? '<span class="photo-atlas-estimate-badge" title="含时间匹配估算位置">估' + (cluster.count > 1 ? estimatedCount : '') + '</span>' : ''
    const pinClass = estimatedCount ? 'photo-atlas-pin has-estimated-photo' : 'photo-atlas-pin'
    const markerHTML = '<div class="' + pinClass + '" data-cluster-id="' + cluster.id + '">' +
      '<div class="photo-atlas-pin-box">' +
        '<img src="' + photoThumbnailURL(cluster.cover) + '" class="photo-atlas-pin-img" loading="lazy" />' +
      '</div>' +
      estimatedBadgeHTML +
      badgeHTML +
      '<div class="photo-atlas-pin-triangle"></div>' +
    '</div>'

    if (selectedMapProvider.value === 'amap') {
      const marker = addAMapOverlay(new mapAPI.Marker({
        position: [cluster.lng, cluster.lat],
        content: markerHTML,
        offset: new mapAPI.Pixel(-22, -50),
        zIndex: 140 + (cluster.count > 1 ? 20 : 0)
      }))
      // Do not cancel or stop the provider's pointer/click sequence here: the map
      // needs its matching mouseup/pointerup to clear its drag state. The drawer's
      // click-through guard is handled by photoClusterOpenedAt and CSS instead.
      marker.on?.('click', () => handlePhotoClusterClick(cluster))
      atlasPhotoMarkers.push(marker)
    } else {
      const pt = new mapAPI.Point(cluster.lng, cluster.lat)
      const label = new mapAPI.Label(markerHTML, {
        position: pt,
        offset: new mapAPI.Size(-22, -50)
      })
      label.setStyle({
        backgroundColor: 'transparent',
        border: 'none',
        padding: '0',
        cursor: 'pointer'
      })
      // Preserve the map provider's pointer sequence so map dragging is released normally.
      label.addEventListener?.('click', () => handlePhotoClusterClick(cluster))
      mapInstance.addOverlay(label)
      atlasPhotoMarkers.push(label)
    }
  })
}

function renderAtlasPhotoMarkers() {
  renderPhotoMarkers(atlasPhotos.value, atlasShowPhotos.value)
}
function renderTripPhotoMarkers() {
  renderPhotoMarkers(tripMapPhotoMatches.value, tripMapShowPhotos.value && isAdmin.value && ownerWorkspace.value)
}

let photoClusterOpenedAt = 0

function handlePhotoClusterClick(cluster: PhotoCluster) {
  photoClusterOpenedAt = Date.now()
  selectedPhotoCluster.value = cluster
  if (cluster.count > 1) {
    const currentZoom = mapInstance?.getZoom?.() || 8
    if (currentZoom < 17) {
      if (selectedMapProvider.value === 'amap') {
        mapInstance?.setZoomAndCenter?.(Math.min(currentZoom + 2, 17), [cluster.lng, cluster.lat])
      } else {
        mapInstance?.centerAndZoom?.(new mapAPI.Point(cluster.lng, cluster.lat), Math.min(currentZoom + 2, 17))
      }
    }
  } else {
    openPhotoPreview(cluster.cover)
  }
}

function handlePhotoCardClick(photo: PhotoAtlasItem) {
  // 防穿透/点透保护：如果距离抽屉呼出少于 350ms，判定为由打开抽屉的同一次地图手势/点击穿透残余，予以静默拦截
  if (Date.now() - photoClusterOpenedAt < 350) {
    return
  }
  openPhotoPreview(photo, selectedPhotoCluster.value?.photos)
}

function openPhotoPreview(photo: PhotoAtlasItem, list?: PhotoAtlasItem[]) {
  let activeList = list
  if (!activeList || !activeList.length) {
    if (selectedPhotoCluster.value && selectedPhotoCluster.value.photos.some(p => p.id === photo.id)) {
      activeList = selectedPhotoCluster.value.photos
    } else {
      activeList = atlasPhotos.value
    }
  }
  previewPhotoList.value = activeList && activeList.length ? activeList : [photo]
  const idx = previewPhotoList.value.findIndex(p => p.id === photo.id)
  setPreviewIndex(idx >= 0 ? idx : 0)
}

const photoPreviewLoadTimeoutMS = 15000

function clearPhotoPreviewLoadTimer() {
  if (previewLoadTimer !== null) {
    window.clearTimeout(previewLoadTimer)
    previewLoadTimer = null
  }
  if (previewLoadElapsedTimer !== null) {
    window.clearInterval(previewLoadElapsedTimer)
    previewLoadElapsedTimer = null
  }
  previewPhotoLoadingElapsedSeconds.value = 0
}

function beginPhotoPreviewLoad() {
  clearPhotoPreviewLoadTimer()
  const loadKey = previewPhoto.value?.load_key
  if (!loadKey) return
  previewPhotoLoading.value = true
  previewPhotoError.value = false
  previewLoadElapsedTimer = window.setInterval(() => {
    previewPhotoLoadingElapsedSeconds.value++
  }, 1000)
  previewLoadTimer = window.setTimeout(() => {
    if (previewPhoto.value?.load_key === loadKey) {
      clearPhotoPreviewLoadTimer()
      previewPhotoLoading.value = false
      previewPhotoError.value = true
    }
  }, photoPreviewLoadTimeoutMS)
}

function setPreviewIndex(idx: number) {
  if (idx < 0 || idx >= previewPhotoList.value.length) return
  previewPhotoIndex.value = idx
  const current = previewPhotoList.value[idx]
  if (!current) return
  beginPhotoPreviewLoad()
  preloadNeighborPhotos(idx)
}

function onPreviewPhotoLoaded(loadKey: string) {
  if (previewPhoto.value?.load_key === loadKey) {
    clearPhotoPreviewLoadTimer()
    previewPhotoLoading.value = false
    previewPhotoError.value = false
  }
  loadedPhotoMap.value[loadKey] = true
}

function onPreviewPhotoError(loadKey: string) {
  if (previewPhoto.value?.load_key === loadKey) {
    clearPhotoPreviewLoadTimer()
    previewPhotoLoading.value = false
    previewPhotoError.value = true
  }
}

function preloadNeighborPhotos(idx: number) {
  const list = previewPhotoList.value
  if (!list.length) return
  const nextIdx = (idx + 1) % list.length
  const prevIdx = (idx - 1 + list.length) % list.length
  const previewEdge = photoPreviewMaxEdge.value
  const photosToPreload = [list[nextIdx], list[prevIdx]].filter((photo): photo is PhotoAtlasItem => Boolean(photo))
  photosToPreload.forEach(photo => {
    const cacheKey = photoPreviewCacheKey(photo) + ':preview-' + previewEdge
    if (!loadedPhotoMap.value[cacheKey]) {
      const img = new Image()
      img.onload = () => { loadedPhotoMap.value[cacheKey] = true }
      // 与当前设备实际使用的档位一致，避免移动端误拉取 1600px 图。
      img.src = photoPreviewURL(photo, previewEdge)
    }
  })
}

function updatePhotoPreviewMaxEdge() {
  const nextEdge: 960 | 1600 = isMobileViewport() ? 960 : 1600
  if (photoPreviewMaxEdge.value === nextEdge) return
  photoPreviewMaxEdge.value = nextEdge
  if (previewPhoto.value) beginPhotoPreviewLoad()
}

function closePhotoPreview() {
  clearPhotoPreviewLoadTimer()
  previewPhotoIndex.value = -1
  previewPhotoList.value = []
  previewPhotoLoading.value = false
  previewPhotoError.value = false
}

function prevPreviewPhoto() {
  if (!previewPhotoList.value.length) return
  const nextIdx = previewPhotoIndex.value > 0 ? previewPhotoIndex.value - 1 : previewPhotoList.value.length - 1
  setPreviewIndex(nextIdx)
}

function nextPreviewPhoto() {
  if (!previewPhotoList.value.length) return
  const nextIdx = previewPhotoIndex.value < previewPhotoList.value.length - 1 ? previewPhotoIndex.value + 1 : 0
  setPreviewIndex(nextIdx)
}

let lightboxTouchStartX = 0
let lightboxTouchStartY = 0
let lightboxTouchDeltaX = 0
let lightboxTouchDeltaY = 0

function handleLightboxTouchStart(e: TouchEvent) {
  if (!e.touches || e.touches.length !== 1) return
  lightboxTouchStartX = e.touches[0].clientX
  lightboxTouchStartY = e.touches[0].clientY
  lightboxTouchDeltaX = 0
  lightboxTouchDeltaY = 0
}

function handleLightboxTouchMove(e: TouchEvent) {
  if (!e.touches || e.touches.length !== 1) return
  lightboxTouchDeltaX = e.touches[0].clientX - lightboxTouchStartX
  lightboxTouchDeltaY = e.touches[0].clientY - lightboxTouchStartY
}

function handleLightboxTouchEnd() {
  if (Math.abs(lightboxTouchDeltaX) > 40 && Math.abs(lightboxTouchDeltaX) > Math.abs(lightboxTouchDeltaY) * 1.1) {
    if (lightboxTouchDeltaX < 0) {
      nextPreviewPhoto()
    } else {
      prevPreviewPhoto()
    }
  }
  lightboxTouchDeltaX = 0
  lightboxTouchDeltaY = 0
}

function toggleAtlasPhotos(val?: boolean) {
  const next = typeof val === 'boolean' ? val : !atlasShowPhotos.value
  atlasShowPhotos.value = next
  localStorage.setItem('journeyin.atlasShowPhotos', next ? 'true' : 'false')
  renderAtlasPhotoMarkers()
  if (next && (!atlasPhotos.value || !atlasPhotos.value.length)) {
    void loadAtlasPhotos().then(() => renderAtlasPhotoMarkers())
  }
}

async function toggleTripMapPhotos(show: boolean) {
  if (!isAdmin.value || !ownerWorkspace.value || readOnlyView.value) return
  tripMapShowPhotos.value = show
  if (!show) selectedPhotoCluster.value = null
  localStorage.setItem('journeyin.tripMapShowPhotos', show ? 'true' : 'false')
  if (show) await ensureTripMapPhotoData()
  else renderTripPhotoMarkers()
}

function formatPhotoTime(val?: string) {
  if (!val) return ''
  const d = new Date(val)
  if (isNaN(d.getTime())) return val
  return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0') + ' ' + String(d.getHours()).padStart(2, '0') + ':' + String(d.getMinutes()).padStart(2, '0')
}


// --- 旅行时机雷达 (Travel Opportunity Radar) 状态与方法 ---
const radarSummary = ref<{ total_monitors: number; recommended_count: number; top_opportunity?: any; top_place_name?: string } | null>(null)
const radarMonitors = ref<MonitorItem[]>([])
const visibleRadarMonitorIDs = ref<string[] | null>(null)
const selectedRadarMonitorID = ref('')
const selectedRadarEvaluation = ref<EvaluationItem | null>(null)
let radarMapInitialFitDone = false
let radarMapRefreshTimer: number | null = null
const monitorEditModalOpen = ref(false)
const monitorEditInitialData = ref<MonitorFormData | null>(null)
const travelRadarViewRef = ref<any>(null)

async function loadRadarSummary() {
  try {
    const res = await apiFetch('/api/v1/monitors/radar-summary')
    if (res.ok) radarSummary.value = await res.json()
  } catch { /* best effort */ }
}

function handleRadarMonitorsUpdated(items: MonitorItem[]) {
  radarMonitors.value = items
  if (tripView.value === 'radar') void renderMap({ preserveView: radarMapInitialFitDone })
}

function handleVisibleRadarMonitorsChanged(monitorIDs: string[]) {
  const previous = visibleRadarMonitorIDs.value
  const changed = !previous || previous.length !== monitorIDs.length || previous.some((id, index) => id !== monitorIDs[index])
  visibleRadarMonitorIDs.value = monitorIDs
  if (tripView.value === 'radar' && changed) void renderMap({ preserveView: false })
}

function visibleRadarMonitors() {
  const ids = visibleRadarMonitorIDs.value
  return ids ? radarMonitors.value.filter(item => ids.includes(item.id)) : radarMonitors.value
}

async function handleRadarMonitorSelected(monitorID: string | null) {
  selectedRadarMonitorID.value = monitorID || ''
  selectedRadarEvaluation.value = null
  if (tripView.value !== 'radar') return
  await renderMap({ preserveView: true })
  const item = radarMonitors.value.find(candidate => candidate.id === monitorID)
  if (item) focusRadarMapOnMonitor(item)
}

// onRadarWeatherDetailRequested 打开时机雷达监控点的逐时气象详情。
// 雷达来自景点监控而非 Trip，因此时区固定用 Asia/Shanghai 与评估器一致。
function onRadarWeatherDetailRequested(value: { monitor: MonitorItem; date: string }) {
  if (!value?.monitor || !canOpenWeatherDetail.value) return
  weatherDetailPlace.value = value.monitor.place_name || ''
  weatherDetailTarget.value = {
    lat: value.monitor.lat,
    lng: value.monitor.lng,
    crs: value.monitor.crs || 'wgs84',
    date: value.date || value.monitor.latest_evaluation?.window_start || localDateInTimezone(Date.now(), 'Asia/Shanghai'),
    timezone: 'Asia/Shanghai',
  }
}

function handleRadarWindowSelected(value: { monitorID: string; evaluation: EvaluationItem | null }) {
  selectedRadarMonitorID.value = value.monitorID
  selectedRadarEvaluation.value = value.evaluation
  if (tripView.value === 'radar') void renderMap({ preserveView: true })
}

function selectRadarMonitorFromMap(monitorID: string) {
  travelRadarViewRef.value?.selectMonitorFromMap?.(monitorID)
}

function activateRadarView() {
  const alreadyRadar = tripView.value === 'radar'
  historyOpen.value = false
  historyView.value = null
  selected.value = null
  tripDocument.value = null
  tripView.value = 'radar'
  selectedStopId.value = ''
  selectedSubStopId.value = ''
  panelOpen.value = false
  mobileMapToolsOpen.value = false
  tripMenuID.value = ''
  detailMoreOpen.value = false
  selectedRadarMonitorID.value = ''
  selectedRadarEvaluation.value = null
  visibleRadarMonitorIDs.value = null
  radarMapInitialFitDone = false
  selectedPhotoCluster.value = null
  mapError.value = ''
  mapWarning.value = ''
  resetMapSDK()
  void loadRadarSummary()
  void nextTick().then(() => { void renderMap({ preserveView: false }) })
  return alreadyRadar
}

function navigateToRadar() {
  const alreadyRadar = activateRadarView()
  syncNavigationURL(alreadyRadar ? 'replace' : 'push', { layer: 'radar' })
}

function openNewMonitor() {
  monitorEditInitialData.value = null
  monitorEditModalOpen.value = true
}

function openEditMonitor(item: MonitorItem) {
  monitorEditInitialData.value = {
    id: item.id,
    title: item.title,
    place_name: item.place_name,
    lat: item.lat,
    lng: item.lng,
    crs: item.crs,
    criteria: item.criteria,
    origin_city: item.origin_city,
    max_budget: item.max_budget,
  }
  monitorEditModalOpen.value = true
}

function addStopToMonitor(stop: Stop | SubStop | null) {
  if (!stop) return
  const pt = pointFor(stop)
  monitorEditInitialData.value = {
    title: `${stop.title} · 最佳游玩时机监控`,
    place_name: stop.title,
    lat: pt?.lat || 0,
    lng: pt?.lng || 0,
    crs: pt?.crs || 'gcj02',
    criteria: {
      months: [5, 6, 7, 8, 9, 10],
      stargazing_mode: false,
      max_leave_days: 1,
    },
  }
  monitorEditModalOpen.value = true
}

function addCandidateToMonitor(candidate: PlaceCandidate) {
  monitorEditInitialData.value = {
    title: `${candidate.name} · 最佳游玩时机监控`,
    place_name: candidate.name,
    lat: candidate.location.lat,
    lng: candidate.location.lng,
    crs: candidate.location.crs || 'gcj02',
    criteria: {
      months: [5, 6, 7, 8, 9, 10],
      stargazing_mode: false,
      max_leave_days: 1,
    },
  }
  monitorEditModalOpen.value = true
}

async function handleSaveMonitor(data: MonitorFormData) {
  try {
    const isEdit = Boolean(data.id)
    const url = isEdit ? `/api/v1/monitors/${data.id}` : '/api/v1/monitors'
    const method = isEdit ? 'PATCH' : 'POST'
    const res = await apiFetch(url, {
      method,
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    })
    if (!res.ok) {
      const err = await res.json() as { error?: { message?: string } }
      throw new Error(err.error?.message || '保存监控规则失败')
    }
    const saved = await res.json().catch(() => null) as MonitorItem | null
    monitorEditModalOpen.value = false
    monitorEditInitialData.value = null
    await loadRadarSummary()
    const targetID = data.id || saved?.id
    if (travelRadarViewRef.value) {
      if (targetID) {
        await travelRadarViewRef.value.refreshMonitor(targetID)
      } else {
        await travelRadarViewRef.value.loadMonitors()
      }
    }
    if (tripView.value === 'radar') {
      void renderMap({ preserveView: true })
    }
    settingsMessage.value = isEdit ? '监控规则已更新' : '已添加新的景点时机监控规则'
  } catch (err) {
    alert(err instanceof Error ? err.message : '保存监控规则失败')
  }
}

async function handleRadarOpenTrip(tripID: string) {
  await loadTrips()
  const target = trips.value.find(t => t.id === tripID)
  if (target) {
    await selectTrip(target)
  }
}

function activateAtlasView() {
  const alreadyAtlas = tripView.value === 'atlas'
  historyOpen.value = false
  historyView.value = null
  selected.value = null
  tripDocument.value = null
  tripView.value = 'atlas'
  selectedPhotoCluster.value = null
  selectedStopId.value = ''
  selectedSubStopId.value = ''
  panelOpen.value = false
  mobileMapToolsOpen.value = false
  tripMenuID.value = ''
  detailMoreOpen.value = false
  resetMapSDK()
  const atlasTasks: Promise<unknown>[] = [loadAtlasData()]
  if (isAdmin.value) atlasTasks.push(loadPhotoStatus().then(() => loadAtlasPhotos()))
  else atlasPhotos.value = []
  void Promise.all(atlasTasks).then(() => { void nextTick().then(() => renderAtlasMap()) })
  return alreadyAtlas
}

function navigateToAtlas() {
  const alreadyAtlas = activateAtlasView()
  syncNavigationURL(alreadyAtlas ? 'replace' : 'push', { layer: 'atlas' })
}

function selectAtlasTrip(item: AtlasTripItem) {
  if (selectedAtlasTripID.value === item.id) {
    clearSelectedAtlasTrip()
    return
  }
  selectedAtlasTripID.value = item.id
  void renderAtlasMap()
}

function clearSelectedAtlasTrip() {
  selectedAtlasTripID.value = ''
  void renderAtlasMap()
}

async function gotoTripFromAtlas(tripID: string) {
  const trip = trips.value.find(t => t.id === tripID)
  if (trip) {
    navigateToTrip(trip)
  } else {
    try {
      const resp = await apiFetch('/api/v1/trips/' + encodeURIComponent(tripID))
      if (!resp.ok) throw new Error('无法读取行程')
      const payload = (await resp.json()) as { document: TripDocument; revision: number; id: string; title: string; start_date: string; end_date: string; timezone: string }
      const summaryItem: TripSummary = {
        id: payload.id,
        title: payload.title,
        status: 'draft',
        start_date: payload.start_date,
        end_date: payload.end_date,
        timezone: payload.timezone,
        revision: payload.revision,
      }
      navigateToTrip(summaryItem)
    } catch (e) {
      error.value = e instanceof Error ? e.message : '跳转行程失败'
    }
  }
}

function getTripRouteMidpoint(tripItem: AtlasTripItem, provider: 'baidu' | 'amap'): Coord | null {
  let longestLeg: AtlasLegSummary | null = null
  let maxLen = 0
  for (const leg of tripItem.legs || []) {
    if (leg.geometry && leg.geometry.length >= 2) {
      const len = leg.distance_m || leg.geometry.length
      if (len > maxLen) {
        maxLen = len
        longestLeg = leg
      }
    }
  }
  if (longestLeg && longestLeg.geometry?.length) {
    const midIdx = Math.floor(longestLeg.geometry.length / 2)
    const val = longestLeg.geometry[midIdx]
    return mapRoutePointFor(val, longestLeg.crs || (provider === 'amap' ? 'gcj02' : 'bd09ll'), provider)
  }
  const firstStop = tripItem.key_stops?.[0]
  if (firstStop?.point) {
    const pt = pointForProvider({ location: { preferred: firstStop.point.crs || 'gcj02', coordinates: { [firstStop.point.crs || 'gcj02']: firstStop.point } } } as any, provider)
    return pt || firstStop.point
  }
  return null
}

function updateAtlasLabelsVisibility() {
  if (tripView.value !== 'atlas' || !mapInstance || !mapAPI) return
  if (!atlasStopMarkers.length && !atlasTripLabels.length) return

  const mode = mapLabelMode.value
  const hasSelection = Boolean(selectedAtlasTripID.value)
  const isAMap = selectedMapProvider.value === 'amap'
  const containerW = mapContainer.value?.clientWidth || window.innerWidth
  const rect = mapVisibleRect()
  const rightLimit = rect ? rect.right : containerW

  // 1. 轨迹路线名称标签显隐与高亮
  for (const item of atlasTripLabels) {
    const tripItem = item.__atlasTrip as AtlasTripItem
    const isSelected = selectedAtlasTripID.value === tripItem?.id
    const shouldShow = mode !== 'none' && (!hasSelection || isSelected)
    const baseColor = item.__atlasColor || '#24695c'

    if (isAMap) {
      if (!shouldShow) {
        item.hide?.()
      } else {
        item.show?.()
        item.setZIndex?.(isSelected ? 100 : 40)
        item.setStyle?.({
          backgroundColor: baseColor,
          color: '#ffffff',
          border: isSelected ? '1.5px solid #ffffff' : '1px solid rgba(255,255,255,0.4)',
          borderRadius: '999px',
          padding: '4px 10px',
          fontSize: '11px',
          fontWeight: '700',
          lineHeight: '15px',
          maxWidth: '220px',
          overflow: 'hidden',
          textOverflow: 'ellipsis',
          whiteSpace: 'nowrap',
          boxShadow: isSelected ? '0 0 0 2px #ffffff, 0 4px 16px rgba(0,0,0,0.45)' : '0 3px 10px rgba(0,0,0,0.3)',
          cursor: 'pointer',
          opacity: hasSelection && !isSelected ? '0.35' : '0.95',
        })
      }
    } else {
      // Baidu
      if (!shouldShow) {
        item.hide?.()
      } else {
        item.show?.()
        item.setStyle?.({
          backgroundColor: baseColor,
          color: '#ffffff',
          border: isSelected ? '1.5px solid #ffffff' : '1px solid rgba(255,255,255,0.4)',
          borderRadius: '999px',
          padding: '4px 10px',
          fontSize: '11px',
          fontWeight: '700',
          lineHeight: '15px',
          maxWidth: '220px',
          overflow: 'hidden',
          textOverflow: 'ellipsis',
          whiteSpace: 'nowrap',
          boxShadow: isSelected ? '0 0 0 2px #ffffff, 0 4px 16px rgba(0,0,0,0.45)' : '0 3px 10px rgba(0,0,0,0.3)',
          cursor: 'pointer',
          opacity: hasSelection && !isSelected ? 0.35 : 0.95,
          zIndex: isSelected ? 100 : 40,
        })
      }
    }
  }

  // 2. 关键规划点标签显示计算 (避让冲突)
  const visibleStopIDs = new Set<string>()
  if (mode !== 'none') {
    if (mode === 'always') {
      for (const m of atlasStopMarkers) {
        const stop = m.__atlasStop as AtlasStopSummary
        const tripItem = m.__atlasTrip as AtlasTripItem
        const isSelected = selectedAtlasTripID.value === tripItem?.id
        if (!hasSelection || isSelected) {
          visibleStopIDs.add(stop.id)
        }
      }
    } else {
      // auto 模式：根据屏幕像素距离避让
      const displayedPixels: { x: number; y: number }[] = []

      if (hasSelection) {
        for (const m of atlasStopMarkers) {
          const stop = m.__atlasStop as AtlasStopSummary
          const tripItem = m.__atlasTrip as AtlasTripItem
          if (tripItem?.id === selectedAtlasTripID.value) {
            visibleStopIDs.add(stop.id)
            if (stop.point) {
              const pt = pointForProvider({ location: { preferred: stop.point.crs || 'gcj02', coordinates: { [stop.point.crs || 'gcj02']: stop.point } } } as any, selectedMapProvider.value) || stop.point
              const pix = getMapPointScreenPixel(pt)
              if (pix) displayedPixels.push(pix)
            }
          }
        }
      } else {
        for (const m of atlasStopMarkers) {
          const stop = m.__atlasStop as AtlasStopSummary
          if (!stop.point) continue
          const pt = pointForProvider({ location: { preferred: stop.point.crs || 'gcj02', coordinates: { [stop.point.crs || 'gcj02']: stop.point } } } as any, selectedMapProvider.value) || stop.point
          if (!pt) continue
          const pix = getMapPointScreenPixel(pt)
          if (!pix) {
            visibleStopIDs.add(stop.id)
            continue
          }

          let conflict = false
          for (const occupied of displayedPixels) {
            const dist = Math.hypot(pix.x - occupied.x, pix.y - occupied.y)
            if (dist < 55) {
              conflict = true
              break
            }
          }

          if (!conflict) {
            visibleStopIDs.add(stop.id)
            displayedPixels.push(pix)
          }
        }
      }
    }
  }

  // 3. 应用关键规划点标签与边缘自适应
  for (const m of atlasStopMarkers) {
    const stop = m.__atlasStop as AtlasStopSummary
    const tripItem = m.__atlasTrip as AtlasTripItem
    const isSelected = selectedAtlasTripID.value === tripItem?.id
    const baseColor = m.__atlasColor || '#24695c'
    const shouldShow = visibleStopIDs.has(stop.id)

    if (isAMap) {
      if (!shouldShow) {
        try { m.setLabel({ content: '' }) } catch {}
      } else {
        const highlightBorder = isSelected ? 'border: 1.5px solid #ffffff;' : 'border: 1px solid ' + baseColor + ';'
        const labelContent = '<span style="display:inline-block;padding:3px 8px;border-radius:6px;background:#173f47ee;color:#fff;font-size:11px;font-weight:700;box-shadow:0 3px 10px rgba(0,0,0,0.3);' + highlightBorder + 'white-space:nowrap;cursor:pointer;">' + escapeHTML(stop.title) + '</span>'
        let dir: 'right' | 'left' = 'right'
        let off = new mapAPI.Pixel(10, -6)
        try {
          const pos = m.getPosition?.()
          if (pos && mapInstance?.lngLatToContainer) {
            const px = mapInstance.lngLatToContainer(pos)
            const screenX = Array.isArray(px) ? px[0] : typeof px?.getX === 'function' ? px.getX() : px?.x
            if (typeof screenX === 'number' && screenX > rightLimit - 170) {
              dir = 'left'
              off = new mapAPI.Pixel(-10, -6)
            }
          }
        } catch {}
        m.setLabel({ content: labelContent, direction: dir, offset: off })
      }
    } else {
      // Baidu
      if (!shouldShow) {
        try { m.setLabel(null) } catch {}
      } else {
        let off = new mapAPI.Size(14, -18)
        try {
          const pos = m.getPosition?.()
          if (pos && mapInstance?.pointToPixel) {
            const px = mapInstance.pointToPixel(pos)
            const screenX = typeof px?.x === 'number' ? px.x : null
            if (typeof screenX === 'number' && screenX > rightLimit - 170) {
              const estWidth = Math.max(60, stop.title.length * 12 + 20)
              off = new mapAPI.Size(-estWidth - 10, -18)
            }
          }
        } catch {}
        const label = new mapAPI.Label(stop.title, { offset: off })
        label.setStyle?.({
          color: '#fff',
          backgroundColor: '#173f47ee',
          border: isSelected ? '1.5px solid #ffffff' : '1px solid ' + baseColor,
          borderRadius: '6px',
          padding: '3px 7px',
          fontSize: '11px',
          fontWeight: '700',
          cursor: 'pointer'
        })
        m.setLabel(label)
      }
    }
  }
}



function radarMonitorAsStop(item: MonitorItem): Stop | null {
  const crs = normalizeCoordinateCRS(item.crs)
  if (!crs || !Number.isFinite(item.lat) || !Number.isFinite(item.lng) || Math.abs(item.lat) > 90 || Math.abs(item.lng) > 180 || (item.lat === 0 && item.lng === 0)) return null
  const point = { lat: item.lat, lng: item.lng, crs }
  return { location: { preferred: crs, coordinates: { [crs]: point } } } as unknown as Stop
}

function radarPointForProvider(item: MonitorItem, provider: 'baidu' | 'amap'): (Coord & { crs: string }) | null {
  const stop = radarMonitorAsStop(item)
  return stop ? pointForProvider(stop, provider) : null
}

function radarVisibleMonitors() {
  const ids = visibleRadarMonitorIDs.value
  return ids ? radarMonitors.value.filter(item => ids.includes(item.id)) : radarMonitors.value
}




type RadarMapGroup = { items: MonitorItem[]; point: Coord & { crs: string }; points: Array<Coord & { crs: string }> }

function groupRadarMapPoints(provider: 'baidu' | 'amap'): RadarMapGroup[] {
  const entries = radarVisibleMonitors().flatMap(item => {
    const point = radarPointForProvider(item, provider)
    return point ? [{ item, point, pixel: getMapPointScreenPixel(point) }] : []
  })
  const parents = entries.map((_, index) => index)
  const find = (index: number): number => parents[index] === index ? index : (parents[index] = find(parents[index]))
  const join = (left: number, right: number) => { const a = find(left); const b = find(right); if (a !== b) parents[b] = a }
  const buckets = new Map<string, number[]>()
  entries.forEach((entry, index) => {
    if (!entry.pixel) {
      const key = 'geo:' + entry.point.lng.toFixed(5) + ':' + entry.point.lat.toFixed(5)
      const siblings = buckets.get(key) || []
      siblings.forEach(other => join(index, other))
      siblings.push(index); buckets.set(key, siblings)
      return
    }
    const cx = Math.floor(entry.pixel.x / 48), cy = Math.floor(entry.pixel.y / 48)
    for (let dx = -1; dx <= 1; dx++) for (let dy = -1; dy <= 1; dy++) {
      for (const other of buckets.get('px:' + (cx + dx) + ':' + (cy + dy)) || []) {
        const pixel = entries[other].pixel
        if (pixel && Math.hypot(entry.pixel.x - pixel.x, entry.pixel.y - pixel.y) < 46) join(index, other)
      }
    }
    const key = 'px:' + cx + ':' + cy
    const siblings = buckets.get(key) || []
    siblings.push(index); buckets.set(key, siblings)
  })
  const groups = new Map<number, typeof entries>()
  entries.forEach((entry, index) => {
    const root = find(index)
    const values = groups.get(root) || []
    values.push(entry); groups.set(root, values)
  })
  const rank = (item: MonitorItem) => item.latest_evaluation?.level === 'strongly_recommended' ? 3 : item.latest_evaluation?.level === 'acceptable' ? 2 : item.latest_evaluation?.level === 'waiting' ? 1 : 0
  return [...groups.values()].map(values => {
    values.sort((a, b) => rank(b.item) - rank(a.item) || (b.item.latest_evaluation?.score || 0) - (a.item.latest_evaluation?.score || 0))
    const points = values.map(value => value.point)
    return { items: values.map(value => value.item), points, point: { lng: points.reduce((sum, point) => sum + point.lng, 0) / points.length, lat: points.reduce((sum, point) => sum + point.lat, 0) / points.length, crs: points[0].crs } }
  })
}

function scheduleRadarMapRefresh() {
  if (tripView.value !== 'radar') return
  if (radarMapRefreshTimer !== null) window.clearTimeout(radarMapRefreshTimer)
  radarMapRefreshTimer = window.setTimeout(() => {
    radarMapRefreshTimer = null
    void renderMap({ preserveView: true })
  }, 140)
}

function handleRadarMapGroupClick(group: RadarMapGroup) {
  if (group.items.length === 1) { selectRadarMonitorFromMap(group.items[0].id); return }
  const zoom = Math.min(Number(mapInstance?.getZoom?.() || 10) + 2, 18)
  if (selectedMapProvider.value === 'amap') mapInstance?.setZoomAndCenter?.(zoom, amapPointToArray(group.point), true)
  else if (typeof mapAPI?.Point === 'function') mapInstance?.centerAndZoom?.(new mapAPI.Point(group.point.lng, group.point.lat), zoom, { noAnimation: true })
  scheduleRadarMapRefresh()
}


function radarEvaluationForMap(item: MonitorItem): EvaluationItem | undefined {
  if (selectedRadarMonitorID.value === item.id && selectedRadarEvaluation.value?.monitor_id === item.id) return selectedRadarEvaluation.value
  return item.latest_evaluation
}

function radarMarkerLevel(item: MonitorItem): 'strongly_recommended' | 'acceptable' | 'waiting' {
  const level = radarEvaluationForMap(item)?.level
  return level === 'strongly_recommended' || level === 'acceptable' ? level : 'waiting'
}

function radarMarkerColor(item: MonitorItem): string {
  const level = radarMarkerLevel(item)
  return level === 'strongly_recommended' ? '#ff6b35' : level === 'acceptable' ? '#2980b9' : '#75828c'
}

function radarMarkerSVG(item: MonitorItem, selected: boolean, clusterCount = 0): string {
  const evaluation = radarEvaluationForMap(item)
  const label = clusterCount > 0 ? String(clusterCount) : evaluation && Number.isFinite(evaluation.score) ? String(Math.round(evaluation.score)) : '·'
  const color = radarMarkerColor(item)
  const size = selected || clusterCount > 0 ? 48 : 42
  const radius = selected || clusterCount > 0 ? 20 : 18
  const outerRing = selected ? '<circle cx="24" cy="24" r="22" fill="none" stroke="#ffffff" stroke-width="2"/>' : ''
  return '<svg xmlns="http://www.w3.org/2000/svg" width="' + size + '" height="' + size + '" viewBox="0 0 48 48" aria-hidden="true"><circle cx="24" cy="24" r="' + radius + '" fill="' + color + '" stroke="#ffffff" stroke-width="3"/>' + outerRing + '<text x="24" y="28" text-anchor="middle" fill="#ffffff" font-family="-apple-system,BlinkMacSystemFont,sans-serif" font-size="' + (label.length > 2 ? 12 : 14) + '" font-weight="900">' + label + '</text></svg>'
}

function radarMapLabelText(item: MonitorItem): string {
  const evaluation = radarEvaluationForMap(item)
  return item.place_name + (evaluation ? ' · ' + Math.round(evaluation.score) + '分' : ' · 等待评估')
}

function radarFitBounds(points: any[], preserveView: boolean, provider: 'baidu' | 'amap') {
  if (preserveView) return
  if (!points.length) return
  if (points.length === 1) {
    if (provider === 'amap') mapInstance?.setZoomAndCenter?.(12, points[0], true)
    else mapInstance?.centerAndZoom?.(points[0], 12, { noAnimation: true })
    radarMapInitialFitDone = true
    return
  }
  try {
    const rect = mapVisibleRect()
    const container = mapContainer.value
    const fullW = container?.clientWidth || 0
    const fullH = container?.clientHeight || 0
    const mobile = isMobileViewport()
    let top = 32, bottom = 32, left = 32, right = 32
    if (mobile) {
      top = rect ? Math.max(20, Math.round(rect.top + 8)) : 60
      bottom = rect ? (sheetBreakpoint.value === 'expanded' ? 40 : Math.max(24, Math.round(fullH - rect.bottom + 12))) : 60
      left = 24; right = 24
    } else {
      left = rect ? Math.max(36, Math.round(rect.left)) : 60
      right = rect ? Math.max(48, Math.round(fullW - rect.right + 24)) : 60
    }
    if (provider === 'amap') mapInstance?.setFitView?.(mapOverlays.filter(Boolean), false, [top, bottom, left, right])
    else {
      const viewport = mapInstance?.getViewport?.(points, { margins: [top, right, bottom, left] })
      if (viewport) mapInstance.centerAndZoom(viewport.center, viewport.zoom)
    }
    radarMapInitialFitDone = true
  } catch {
    if (provider === 'amap') mapInstance?.setCenter?.(points[0])
    else if (points[0]) mapInstance?.setCenter?.(points[0])
  }
}

function focusRadarMapOnMonitor(item: MonitorItem) {
  const stop = radarMonitorAsStop(item)
  if (!stop || !mapInstance || !mapAPI) return
  if (selectedMapProvider.value === 'amap') focusAMapPoint(stop)
  else focusMapOnPoint(stop)
}

function radarMarkersHtml(item: MonitorItem, selected: boolean, clusterCount = 0): string {
  const level = radarMarkerLevel(item)
  return '<div class="radar-map-pin ' + level + (selected ? ' is-selected' : '') + (clusterCount > 1 ? ' is-cluster' : '') + '">' + radarMarkerSVG(item, selected, clusterCount) + '</div>'
}

async function renderRadarMap(preserveView = false) {
  if (tripView.value !== 'radar' || !mapContainer.value) return
  if (!key.value) { mapReady.value = false; return }
  mapError.value = ''
  if (selectedMapProvider.value === 'amap') await renderRadarAMap(preserveView)
  else await renderRadarBaidu(preserveView)
}

async function renderRadarAMap(preserveView = false) {
  if (!mapContainer.value) return
  const version = ++mapRenderVersion
  try {
    await loadAMap()
    if (version !== mapRenderVersion || !mapAPI || typeof mapAPI.Map !== 'function') return
    if (!mapInstance) {
      mapReady.value = false
      mapInstance = new mapAPI.Map(mapContainer.value, { viewMode: '2D', zoom: 5, center: [105, 35], resizeEnable: true })
      mapInstance.on?.('complete', () => { mapReady.value = true; mapError.value = ''; mapWarning.value = ''; updateMapScale() })
      mapInstance.on?.('zoomend', () => { handleMapZoomChange(); scheduleRadarMapRefresh() })
      mapInstance.on?.('moveend', () => { updateMapScale(); scheduleRadarMapRefresh() })
    }
    mapInstance.resize?.()
    clearAMapOverlays()
    const positions: any[] = []
    for (const group of groupRadarMapPoints('amap')) {
      const position = amapPointToArray(group.point)
      positions.push(position)
      const selectedItem = group.items.find(item => item.id === selectedRadarMonitorID.value)
      const item = selectedItem || group.items[0]
      const selected = Boolean(selectedItem)
      const clusterCount = group.items.length > 1 ? group.items.length : 0
      const bestScore = Math.round(group.items[0].latest_evaluation?.score || 0)
      const names = group.items.slice(0, 3).map(value => value.place_name).join('、')
      const title = clusterCount ? names + (clusterCount > 3 ? ' 等' : '') + ' · ' + clusterCount + ' 个景点 · 最高 ' + bestScore + ' 分' : radarMapLabelText(item)
      const size = selected || clusterCount > 0 ? 48 : 42
      const marker = addAMapOverlay(new mapAPI.Marker({
        position, title,
        content: radarMarkersHtml(item, selected, clusterCount),
        offset: new mapAPI.Pixel(-size / 2, -size / 2),
        zIndex: selected ? 180 : radarMarkerLevel(item) === 'strongly_recommended' ? 120 : 80,
      }))
      marker.__journeyinRadarMonitorIDs = group.items.map(value => value.id)
      marker.on?.('click', () => handleRadarMapGroupClick(group))
      radarMonitorMarkers.push(marker)
      const showLabel = mapLabelMode.value === 'always' || (mapLabelMode.value === 'auto' && selected)
      if (showLabel) {
        const label = addAMapOverlay(new mapAPI.Text({
          text: clusterCount ? clusterCount + ' 个景点' : radarMapLabelText(item), position, anchor: 'center', zIndex: 190,
          style: { backgroundColor: 'rgba(20,32,29,.96)', color: '#f7faf8', border: '1px solid rgba(255,255,255,.45)', borderRadius: '999px', padding: '4px 9px', fontSize: '11px', fontWeight: '800', lineHeight: '15px', maxWidth: '190px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', boxShadow: '0 4px 14px rgba(0,0,0,.32)' }
        }))
        radarMonitorLabels.push(label)
      }
    }
    radarFitBounds(positions, preserveView && radarMapInitialFitDone, 'amap')
    applyMapType()
    mapError.value = ''
  } catch (cause) {
    mapReady.value = false; mapWarning.value = ''; mapError.value = safeMapError(cause, '高德地图初始化失败')
  }
}
async function renderRadarBaidu(preserveView = false) {
  if (!mapContainer.value) return
  const version = ++mapRenderVersion
  try {
    await loadBaiduMap()
    if (version !== mapRenderVersion || !mapAPI || typeof mapAPI.Map !== 'function') return
    if (!mapInstance) {
      mapReady.value = false
      mapInstance = new mapAPI.Map(mapContainer.value, { enableIconClick: false, fixCenterWhenResize: true })
      mapInstance.centerAndZoom?.('中国', 4)
      mapInstance.enableScrollWheelZoom?.()
      mapInstance.addEventListener?.('zoomend', () => { handleMapZoomChange(); scheduleRadarMapRefresh() })
      mapInstance.addEventListener?.('moveend', () => { updateMapScale(); scheduleRadarMapRefresh() })
      mapInstance.addEventListener?.('tilesloaded', () => { mapReady.value = true; mapError.value = ''; mapWarning.value = ''; updateMapScale(); alignBaiduAttributionElements() })
      if (mapReadyTimer !== null) window.clearTimeout(mapReadyTimer)
      mapReadyTimer = window.setTimeout(() => { if (!mapReady.value) mapWarning.value = '百度地图底图加载较慢；请检查浏览器端 AK、域名白名单和网络连接。' }, 8000)
    }
    mapInstance.resize?.()
    mapInstance.clearOverlays?.()
    radarMonitorMarkers = []; radarMonitorLabels = []
    const positions: any[] = []
    for (const group of groupRadarMapPoints('baidu')) {
      if (typeof mapAPI.Point !== 'function') continue
      const position = new mapAPI.Point(group.point.lng, group.point.lat)
      positions.push(position)
      const selectedItem = group.items.find(item => item.id === selectedRadarMonitorID.value)
      const item = selectedItem || group.items[0]
      const selected = Boolean(selectedItem)
      const clusterCount = group.items.length > 1 ? group.items.length : 0
      const bestScore = Math.round(group.items[0].latest_evaluation?.score || 0)
      const names = group.items.slice(0, 3).map(value => value.place_name).join('、')
      const title = clusterCount ? names + (clusterCount > 3 ? ' 等' : '') + ' · ' + clusterCount + ' 个景点 · 最高 ' + bestScore + ' 分' : item.place_name
      const size = selected || clusterCount > 0 ? 48 : 42
      const icon = typeof mapAPI.Icon === 'function' && typeof mapAPI.Size === 'function'
        ? new mapAPI.Icon('data:image/svg+xml;charset=utf-8,' + encodeURIComponent(radarMarkerSVG(item, selected, clusterCount)), new mapAPI.Size(size, size), { anchor: new mapAPI.Size(size / 2, size / 2) })
        : undefined
      const marker = new mapAPI.Marker(position, icon ? { icon, title } : undefined)
      marker.__journeyinRadarMonitorIDs = group.items.map(value => value.id)
      marker.addEventListener?.('click', () => handleRadarMapGroupClick(group))
      mapInstance.addOverlay(marker)
      radarMonitorMarkers.push(marker)
      const showLabel = mapLabelMode.value === 'always' || (mapLabelMode.value === 'auto' && selected)
      if (showLabel && typeof mapAPI.Label === 'function' && typeof mapAPI.Size === 'function') {
        const labelText = clusterCount ? clusterCount + ' 个景点' : radarMapLabelText(item)
        const label = new mapAPI.Label(labelText, { position, offset: new mapAPI.Size(-90, -34) })
        label.setStyle?.({ color: '#f7faf8', backgroundColor: '#14201d', border: '1px solid rgba(255,255,255,.45)', borderRadius: '999px', padding: '4px 9px', fontSize: '11px', fontWeight: '800', lineHeight: '15px', maxWidth: '190px', boxShadow: '0 4px 14px rgba(0,0,0,.32)' })
        mapInstance.addOverlay(label); radarMonitorLabels.push(label)
      }
    }
    radarFitBounds(positions, preserveView && radarMapInitialFitDone, 'baidu')
    applyMapType()
    mapError.value = ''
    observeBaiduAttribution()
  } catch (cause) {
    mapReady.value = false; mapWarning.value = ''; mapError.value = safeMapError(cause, '百度地图初始化失败')
  }
}
async function renderAtlasMap(preserveView = false) {
  if (tripView.value !== 'atlas' || !mapContainer.value) return
  const currentKey = selectedMapProvider.value === 'amap' ? amapKey.value.trim() : baiduKey.value.trim()
  if (!currentKey) {
    resetMapSDK()
    return
  }
  if (selectedMapProvider.value === 'amap') {
    await renderAtlasAMap(preserveView)
  } else {
    await renderAtlasBaidu(preserveView)
  }
}

async function renderAtlasAMap(preserveView = false) {
  if (!mapContainer.value) return
  await loadAMap()
  if (!mapAPI || typeof mapAPI.Map !== 'function') return
  if (!mapInstance || loadedMapKey) {
    if (mapInstance) { try { mapInstance.destroy?.() } catch {} }
    mapReady.value = false
    mapInstance = new mapAPI.Map(mapContainer.value, { viewMode: '2D', zoom: 5, center: [105, 35], resizeEnable: true })
    mapInstance.on?.('complete', () => { mapReady.value = true; mapError.value = ''; mapWarning.value = ''; updateMapScale() })
    mapInstance.on?.('zoomend', handleMapZoomChange)
    mapInstance.on?.('moveend', updateMapScale)
    loadedMapKey = ''
  }
  mapInstance.resize?.()
  clearAMapOverlays()
  atlasStopMarkers = []
  atlasTripLabels = []
  atlasPhotoMarkers = []

  const allPoints: any[] = []
  const tripsToRender = atlasShowTrips.value ? (atlasData.value?.trips || []) : []

  tripsToRender.forEach((tripItem, tIdx) => {
    const isSelected = selectedAtlasTripID.value === tripItem.id
    const hasSelection = Boolean(selectedAtlasTripID.value)
    const baseColor = ATLAS_PALETTE[tIdx % ATLAS_PALETTE.length]
    const strokeColor = hasSelection ? (isSelected ? baseColor : '#94a3b8') : baseColor
    const strokeOpacity = hasSelection ? (isSelected ? 0.95 : 0.25) : 0.82
    const strokeWeight = hasSelection ? (isSelected ? 6 : 3) : 5
    const zIndex = isSelected ? 80 : 30

    // 1. 绘制路线
    tripItem.legs.forEach(leg => {
      if (!leg.geometry || leg.geometry.length < 2) return
      const line = leg.geometry.map(val => {
        const pt = mapRoutePointFor(val, leg.crs || 'gcj02', 'amap')
        return pt ? amapPointToArray(pt) : null
      }).filter(Boolean)

      if (line.length >= 2) {
        if (!hasSelection || isSelected) {
          line.forEach(p => allPoints.push(p))
        }
        const isSatellite = mapType.value === 'satellite'
        const outlineColor = isSatellite ? '#0f172a' : '#ffffff'
        const polyline = addAMapOverlay(new mapAPI.Polyline({
          path: line,
          strokeColor,
          strokeWeight,
          strokeOpacity,
          lineJoin: 'round',
          showDir: false,
          isOutline: true,
          outlineColor,
          borderWeight: 1.5,
          zIndex,
        }))
        polyline.on?.('click', () => {
          selectAtlasTrip(tripItem)
        })
      }
    })

    // 2. 绘制代表性地标节点
    for (const stop of tripItem.key_stops || []) {
      if (!stop.point) continue
      const pt = pointForProvider({ location: { coordinates: { [stop.point.crs || 'gcj02']: stop.point }, preferred: stop.point.crs || 'gcj02' } } as any, 'amap')
      if (!pt) continue
      const mapPt = amapPointToArray(pt)
      allPoints.push(mapPt)
      
      const markerContent = '<div style="display:flex;align-items:center;justify-content:center;width:22px;height:22px;border-radius:50%;background:' + baseColor + ';color:#fff;font-size:11px;font-weight:800;border:2px solid #fff;box-shadow:0 3px 8px rgba(0,0,0,0.3);cursor:pointer;">' + stop.day_index + '</div>'
      const marker = addAMapOverlay(new mapAPI.Marker({
        position: mapPt,
        title: tripItem.title + ' · ' + stop.title,
        content: markerContent,
        offset: new mapAPI.Pixel(-11, -11),
        zIndex: zIndex + 5,
      }))
      marker.__atlasStop = stop
      marker.__atlasTrip = tripItem
      marker.__atlasColor = baseColor
      marker.on?.('click', () => {
        selectAtlasTrip(tripItem)
      })
      atlasStopMarkers.push(marker)
    }

    // 3. 绘制旅程轨迹名称标签 (Trip Title Badge)
    const midPoint = getTripRouteMidpoint(tripItem, 'amap')
    if (midPoint) {
      const mapMid = amapPointToArray(midPoint)
      allPoints.push(mapMid)
      const textOverlay = addAMapOverlay(new mapAPI.Text({
        text: '✦ ' + tripItem.title,
        position: mapMid,
        anchor: 'center',
        zIndex: zIndex + 10,
        style: {
          backgroundColor: baseColor,
          color: '#ffffff',
          border: isSelected ? '1.5px solid #ffffff' : '1px solid rgba(255,255,255,0.4)',
          borderRadius: '999px',
          padding: '4px 10px',
          fontSize: '11px',
          fontWeight: '700',
          lineHeight: '15px',
          maxWidth: '220px',
          overflow: 'hidden',
          textOverflow: 'ellipsis',
          whiteSpace: 'nowrap',
          boxShadow: isSelected ? '0 0 0 2px #ffffff, 0 4px 16px rgba(0,0,0,0.45)' : '0 3px 10px rgba(0,0,0,0.3)',
          cursor: 'pointer',
          opacity: hasSelection && !isSelected ? '0.35' : '0.95',
        }
      }))
      textOverlay.__atlasTrip = tripItem
      textOverlay.__atlasColor = baseColor
      textOverlay.on?.('click', () => {
        selectAtlasTrip(tripItem)
      })
      atlasTripLabels.push(textOverlay)
    }
  })

  updateAtlasLabelsVisibility()
  renderAtlasPhotoMarkers()

  if (allPoints.length === 0 && atlasShowPhotos.value && atlasPhotos.value.length > 0) {
    atlasPhotos.value.slice(0, 50).forEach(p => allPoints.push([p.lng, p.lat]))
  }

  if (!preserveView) {
    if (allPoints.length > 0) {
      try {
        const rect = mapVisibleRect()
        const container = mapContainer.value
        const fullW = container?.clientWidth || 0
        const fullH = container?.clientHeight || 0
        const isMobile = isMobileViewport()
        let padTop = 32, padBottom = 32, padLeft = 32, padRight = 32
        if (isMobile) {
          padTop = rect ? Math.max(20, Math.round(rect.top + 8)) : 60
          padBottom = rect ? (sheetBreakpoint.value === 'expanded' ? 40 : Math.max(24, Math.round((fullH - rect.bottom) + 12))) : 60
          padLeft = 24
          padRight = 24
        } else {
          padLeft = rect ? Math.max(36, Math.round(rect.left)) : 60
          padRight = rect ? Math.max(48, Math.round(fullW - rect.right + 24)) : 60
          padTop = 32
          padBottom = 32
        }
        // 高德 JSAPI 2.0 避让参数 avoid 为：[上, 下, 左, 右]
        mapInstance.setFitView?.(mapOverlays.filter(Boolean), false, [padTop, padBottom, padLeft, padRight])
      } catch {
        mapInstance.setCenter?.(allPoints[0])
      }
    } else {
      mapInstance.setCenter?.([105, 35])
      mapInstance.setZoom?.(4)
    }
  }
  applyMapType()
}

async function renderAtlasBaidu(preserveView = false) {
  if (!mapContainer.value) return
  await loadBaiduMap()
  if (!mapAPI || typeof mapAPI.Map !== 'function') return
  if (!mapInstance) {
    mapReady.value = false
    mapInstance = new mapAPI.Map(mapContainer.value, { enableIconClick: false, fixCenterWhenResize: true })
    mapInstance.enableScrollWheelZoom()
    mapInstance.addEventListener?.('zoomend', handleMapZoomChange)
    mapInstance.addEventListener?.('moveend', updateMapScale)
    mapInstance.addEventListener?.('tilesloaded', () => { mapReady.value = true; mapError.value = ''; mapWarning.value = ''; updateMapScale(); alignBaiduAttributionElements() })
  }
  mapInstance.clearOverlays()
  atlasStopMarkers = []
  atlasTripLabels = []
  atlasPhotoMarkers = []

  const allPoints: any[] = []
  const tripsToRender = atlasShowTrips.value ? (atlasData.value?.trips || []) : []

  tripsToRender.forEach((tripItem, tIdx) => {
    const isSelected = selectedAtlasTripID.value === tripItem.id
    const hasSelection = Boolean(selectedAtlasTripID.value)
    const baseColor = ATLAS_PALETTE[tIdx % ATLAS_PALETTE.length]
    const strokeColor = hasSelection ? (isSelected ? baseColor : '#94a3b8') : baseColor
    const strokeOpacity = hasSelection ? (isSelected ? 0.95 : 0.25) : 0.82
    const strokeWeight = hasSelection ? (isSelected ? 6 : 3) : 5
    const zIndex = isSelected ? 80 : 30

    tripItem.legs.forEach(leg => {
      if (!leg.geometry || leg.geometry.length < 2) return
      const line = leg.geometry.map(val => {
        const pt = mapRoutePoint(val, leg.crs || 'bd09ll')
        return pt ? new mapAPI.Point(pt.lng, pt.lat) : null
      }).filter(Boolean)

      if (line.length >= 2) {
        if (!hasSelection || isSelected) {
          line.forEach(p => allPoints.push(p))
        }
        const isSatellite = mapType.value === 'satellite'
        const outlineColor = isSatellite ? '#0f172a' : '#ffffff'
        const outlinePolyline = new mapAPI.Polyline(line, {
          strokeColor: outlineColor,
          strokeWeight: strokeWeight + 3,
          strokeOpacity: strokeOpacity > 0.5 ? 0.75 : 0.2,
        })
        mapInstance.addOverlay(outlinePolyline)
        const polyline = new mapAPI.Polyline(line, {
          strokeColor,
          strokeWeight,
          strokeOpacity,
        })
        polyline.addEventListener?.('click', () => {
          selectAtlasTrip(tripItem)
        })
        mapInstance.addOverlay(polyline)
      }
    })

    for (const stop of tripItem.key_stops || []) {
      if (!stop.point) continue
      const pt = mapPointFor({ location: { coordinates: { [stop.point.crs || 'bd09ll']: stop.point }, preferred: stop.point.crs || 'bd09ll' } } as any)
      if (!pt) continue
      const mapPt = new mapAPI.Point(pt.lng, pt.lat)
      allPoints.push(mapPt)
      const marker = new mapAPI.Marker(mapPt)
      marker.__atlasStop = stop
      marker.__atlasTrip = tripItem
      marker.__atlasColor = baseColor
      marker.addEventListener?.('click', () => {
        selectAtlasTrip(tripItem)
      })
      mapInstance.addOverlay(marker)
      atlasStopMarkers.push(marker)
    }

    // 3. 绘制旅程轨迹名称标签 (Trip Title Badge)
    const midPoint = getTripRouteMidpoint(tripItem, 'baidu')
    if (midPoint) {
      const mapMid = new mapAPI.Point(midPoint.lng, midPoint.lat)
      allPoints.push(mapMid)
      const labelText = '✦ ' + tripItem.title
      const estW = Math.min(220, Math.max(80, labelText.length * 11 + 24))
      const label = new mapAPI.Label(labelText, {
        position: mapMid,
        offset: new mapAPI.Size(-Math.round(estW / 2), -12)
      })
      label.setStyle?.({
        color: '#ffffff',
        backgroundColor: baseColor,
        border: isSelected ? '1.5px solid #ffffff' : '1px solid rgba(255,255,255,0.4)',
        borderRadius: '999px',
        padding: '4px 10px',
        fontSize: '11px',
        fontWeight: '700',
        lineHeight: '15px',
        maxWidth: '220px',
        overflow: 'hidden',
        textOverflow: 'ellipsis',
        whiteSpace: 'nowrap',
        boxShadow: isSelected ? '0 0 0 2px #ffffff, 0 4px 16px rgba(0,0,0,0.45)' : '0 3px 10px rgba(0,0,0,0.3)',
        cursor: 'pointer',
        opacity: hasSelection && !isSelected ? 0.35 : 0.95,
        zIndex: zIndex + 10,
      })
      label.addEventListener?.('click', () => {
        selectAtlasTrip(tripItem)
      })
      mapInstance.addOverlay(label)
      label.__atlasTrip = tripItem
      label.__atlasColor = baseColor
      atlasTripLabels.push(label)
    }
  })

  updateAtlasLabelsVisibility()
  renderAtlasPhotoMarkers()

  if (allPoints.length === 0 && atlasShowPhotos.value && atlasPhotos.value.length > 0) {
    atlasPhotos.value.slice(0, 50).forEach(p => allPoints.push(new mapAPI.Point(p.lng, p.lat)))
  }

  if (!preserveView) {
    if (allPoints.length > 0) {
      try {
        const rect = mapVisibleRect()
        const container = mapContainer.value
        const fullW = container?.clientWidth || 0
        const fullH = container?.clientHeight || 0
        const isMobile = isMobileViewport()
        let padTop = 32, padBottom = 32, padLeft = 32, padRight = 32
        if (isMobile) {
          padTop = rect ? Math.max(20, Math.round(rect.top + 8)) : 60
          padBottom = rect ? (sheetBreakpoint.value === 'expanded' ? 40 : Math.max(24, Math.round((fullH - rect.bottom) + 12))) : 60
          padLeft = 24
          padRight = 24
        } else {
          padLeft = rect ? Math.max(36, Math.round(rect.left)) : 60
          padRight = rect ? Math.max(48, Math.round(fullW - rect.right + 24)) : 60
          padTop = 32
          padBottom = 32
        }
        // 百度 JSAPI 4.0 margins 参数为：[上, 右, 下, 左]
        const view = mapInstance.getViewport?.(allPoints, { margins: [padTop, padRight, padBottom, padLeft] })
        if (view) mapInstance.centerAndZoom(view.center, view.zoom)
      } catch {}
    } else {
      mapInstance.centerAndZoom('中国', 4)
    }
  }
  applyMapType()
  observeBaiduAttribution()
}

function setMapProvider(provider: 'baidu' | 'amap') {
  if (provider !== 'baidu' && provider !== 'amap') return
  if (selectedMapProvider.value === provider) return
  selectedMapProvider.value = provider
  planningProvider.value = provider
  localStorage.setItem('journeyin.mapProvider', provider)
  localStorage.setItem('journeyin.planningProvider', provider)
  resetMapSDK()
  mapError.value = ''
  mapWarning.value = ''
  void nextTick().then(async () => {
    if (isAdmin.value && ownerWorkspace.value && photoStatus.value?.enabled && (tripView.value === 'atlas' ? atlasShowPhotos.value : tripMapShowPhotos.value)) await loadAtlasPhotos()
    await renderMap()
  })
}
function retryMap() { mapError.value = ''; mapWarning.value = ''; resetMapSDK(); void nextTick().then(() => renderMap()) }

function togglePanel() {
  panelOpen.value = !panelOpen.value
  mobileMapToolsOpen.value = false
  localStorage.setItem('journeyin.panelOpen', String(panelOpen.value))
}
function togglePanelCollapsed() {
  setSheetBreakpoint(sheetBreakpoint.value === 'peek' ? 'half' : 'peek')
  localStorage.setItem('journeyin.panelCollapsed', String(sheetBreakpoint.value === 'peek'))
}
function toggleMobileMapTools() { mobileMapToolsOpen.value = !mobileMapToolsOpen.value }
function toggleDetailCollapsed() {
  setSheetBreakpoint(sheetBreakpoint.value === 'peek' ? 'expanded' : 'peek')
  localStorage.setItem('journeyin.detailCollapsed', String(sheetBreakpoint.value === 'peek'))
}
function applyMapType() {
  if (!mapInstance || !mapAPI) return
  if (selectedMapProvider.value === 'amap') {
    if (typeof mapAPI.TileLayer?.Satellite !== 'function') return
    if (mapType.value === 'satellite') {
      if (!amapSatelliteLayer) {
        amapSatelliteLayer = new mapAPI.TileLayer.Satellite({ zIndex: 10 })
      }
      mapInstance.add?.(amapSatelliteLayer)
    } else if (amapSatelliteLayer) {
      mapInstance.remove?.(amapSatelliteLayer)
      amapSatelliteLayer = null
    }
    return
  }
  if (typeof mapInstance.setMapType !== 'function') return
  const type = mapType.value === 'satellite' ? mapAPI.BMAP_SATELLITE_MAP || (window as any).BMAP_SATELLITE_MAP : mapAPI.BMAP_NORMAL_MAP || (window as any).BMAP_NORMAL_MAP
  if (type) mapInstance.setMapType(type)
}
function setMapType(type: 'normal' | 'satellite') {
  if (mapType.value === type) return
  mapType.value = type
  localStorage.setItem('journeyin.mapType', mapType.value)
  applyMapType()
  if (tripView.value === 'atlas') {
    void renderAtlasMap(true)
  } else {
    void renderMap({ preserveView: true })
  }
}
function isMobileViewport(): boolean {
  return typeof window !== 'undefined' && window.matchMedia('(max-width: 900px)').matches
}

function stopDayBadge(stop: Stop | SubStop): string {
  if (!tripDocument.value?.days?.length) return ''
  const day = dayForStop(stop)
  if (!day) return ''
  const index = tripDocument.value.days.findIndex(d => d.id === day.id)
  return index >= 0 ? 'D' + (index + 1) : ''
}

function getMapPointScreenPixel(point: Coord): { x: number; y: number } | null {
  if (!mapInstance || !mapAPI) return null
  try {
    if (selectedMapProvider.value === 'amap') {
      const lnglat = Array.isArray(point) ? new mapAPI.LngLat(Number(point[0]), Number(point[1])) : new mapAPI.LngLat(Number(point.lng), Number(point.lat))
      const pixel = mapInstance.lngLatToContainer?.(lnglat)
      if (Array.isArray(pixel)) return { x: Number(pixel[0]), y: Number(pixel[1]) }
      if (pixel && typeof pixel.getX === 'function') return { x: Number(pixel.getX()), y: Number(pixel.getY()) }
      return pixel && typeof pixel.x === 'number' ? { x: pixel.x, y: pixel.y } : null
    }
    const pt = new mapAPI.Point(point.lng, point.lat)
    const pixel = mapInstance.pointToPixel?.(pt)
    return pixel && typeof pixel.x === 'number' ? { x: pixel.x, y: pixel.y } : null
  } catch {
    return null
  }
}

function computeVisibleLabelStopIDs(stops: (Stop | SubStop)[]): Set<string> {
  const visibleIDs = new Set<string>()
  if (mapLabelMode.value === 'none') {
    return visibleIDs
  }
  if (mapLabelMode.value === 'always' || !isMobileViewport()) {
    for (const stop of stops) visibleIDs.add(stop.id)
    return visibleIDs
  }

  // 手机端 auto 模式：有空间就显示，空间不够就优化！
  const targetID = selectedTarget.value?.id
  if (targetID) {
    visibleIDs.add(targetID)
  }

  // 如果点数较少（<= 7 个点），视野开阔，全量显示
  if (stops.length <= 7) {
    for (const stop of stops) visibleIDs.add(stop.id)
    return visibleIDs
  }

  // 点数较多时，通过真实屏幕像素距离进行几何避让
  const displayedPixels: { x: number; y: number }[] = []
  if (targetID) {
    const targetStop = stops.find(s => s.id === targetID)
    if (targetStop) {
      const pt = pointForProvider(targetStop, selectedMapProvider.value)
      if (pt) {
        const pix = getMapPointScreenPixel(pt)
        if (pix) displayedPixels.push(pix)
      }
    }
  }

  for (const stop of stops) {
    if (stop.id === targetID) continue
    const pt = pointForProvider(stop, selectedMapProvider.value)
    if (!pt) continue
    const pix = getMapPointScreenPixel(pt)
    if (!pix) {
      visibleIDs.add(stop.id)
      continue
    }

    let conflict = false
    for (const occupied of displayedPixels) {
      const dist = Math.hypot(pix.x - occupied.x, pix.y - occupied.y)
      if (dist < 60) {
        conflict = true
        break
      }
    }

    if (!conflict) {
      visibleIDs.add(stop.id)
      displayedPixels.push(pix)
    }
  }

  return visibleIDs
}

function shouldShowRouteLabel(distanceM: number | undefined, isLegSelected: boolean): boolean {
  if (mapLabelMode.value === 'none') return false
  if (mapLabelMode.value === 'always') return true
  if (isLegSelected) return true
  if (!isMobileViewport()) return true
  // 短程行程（< 500m）在小屏下避让，长途行程正常显示
  const isShortDistance = typeof distanceM === 'number' && distanceM > 0 && distanceM < 500
  return !isShortDistance
}

function updateStopLabelsVisibility() {
  if (!mapInstance || !mapAPI || !currentStopMarkers.length) return
  const visibleLabelIDs = computeVisibleLabelStopIDs(mapLabelPoints.value)

  const isAMap = selectedMapProvider.value === 'amap'
  for (const marker of currentStopMarkers) {
    const isSubStop = Boolean(marker.__journeyinIsSubStop)
    const stopId = isSubStop ? marker.__journeyinSubStopId : marker.__journeyinStopId
    if (!stopId) continue
    const isTarget = selectedTarget.value?.id === stopId
    const shouldShow = visibleLabelIDs.has(stopId)
    const title = marker.__journeyinTitle || ''
    const badge = marker.__journeyinBadge || ''
    if (isAMap) {
      if (typeof marker.setContent === 'function') {
        const isCarryOver = Boolean(marker.__journeyinCarryOver)
        const seq = marker.__journeyinStop?.sequence ?? ''
        const pinHTML = isSubStop
          ? renderSubStopPinHTML(seq, isTarget, marker.__journeyinStop?.kind)
          : renderStopPinHTML(seq, isTarget, isCarryOver, marker.__journeyinStop?.kind)
        marker.setContent(pinHTML)
        if (typeof marker.setzIndex === 'function') {
          marker.setzIndex(isTarget ? 150 : isSubStop ? 90 : 100)
        }
      }
      attachAMapLabel(marker, title, badge, isTarget, shouldShow)
    } else {
      attachMapLabel(marker, title, badge, isTarget, shouldShow)
    }
  }
  updateWeatherLabelsVisibility(visibleLabelIDs)
}

const SCALE_STEPS = [
  1, 2, 5, 10, 20, 50, 100, 200, 500,
  1000, 2000, 5000, 10000, 20000, 50000,
  100000, 200000, 500000, 1000000, 2000000
]

function updateMapScale() {
  if (!mapInstance || !mapAPI) {
    mapScale.value = null
    return
  }
  try {
    const zoom = typeof mapInstance.getZoom === 'function' ? Number(mapInstance.getZoom()) : 0
    if (!(zoom > 0)) {
      mapScale.value = null
      return
    }
    const center = mapInstance.getCenter?.()
    const lat = Number(center?.lat ?? center?.getLat?.() ?? 35)
    if (!Number.isFinite(lat)) {
      mapScale.value = null
      return
    }

    const rad = (lat * Math.PI) / 180
    const metersPerPx = (156543.03392 * Math.cos(rad)) / Math.pow(2, zoom)
    if (!(metersPerPx > 0)) {
      mapScale.value = null
      return
    }

    const targetMeters = metersPerPx * 68
    let bestStep = SCALE_STEPS[0]
    let minDiff = Infinity
    for (const step of SCALE_STEPS) {
      const diff = Math.abs(step - targetMeters)
      if (diff < minDiff) {
        minDiff = diff
        bestStep = step
      }
    }

    const width = Math.max(36, Math.min(120, Math.round(bestStep / metersPerPx)))
    const label = bestStep >= 1000 ? (bestStep / 1000) + ' km' : bestStep + ' m'
    mapScale.value = { width, label }
    if (selectedMapProvider.value === 'baidu') {
      alignBaiduAttributionElements()
    }
  } catch {
    mapScale.value = null
  }
}

let baiduAttributionObserver: MutationObserver | null = null
function alignBaiduAttributionElements() {
  if (!mapContainer.value) return
  const anchors = Array.from(mapContainer.value.querySelectorAll<HTMLElement>('.anchorBL, .BMap_cpyCtrl_w'))
  for (const el of anchors) {
    if (el.querySelector('img') || el.tagName === 'IMG') {
      el.classList.add('journeyin-baidu-logo')
      el.classList.remove('journeyin-baidu-copyright')
    } else {
      el.classList.add('journeyin-baidu-copyright')
      el.classList.remove('journeyin-baidu-logo')
    }
  }
}

function observeBaiduAttribution() {
  baiduAttributionObserver?.disconnect()
  if (!mapContainer.value) return
  alignBaiduAttributionElements()
  baiduAttributionObserver = new MutationObserver(() => {
    alignBaiduAttributionElements()
  })
  baiduAttributionObserver.observe(mapContainer.value, { childList: true, subtree: true })
}

let mapZoomDebounceTimer: number | null = null
function handleMapZoomChange() {
  updateMapScale()
  if (tripView.value === 'atlas') {
    if (mapZoomDebounceTimer !== null) window.clearTimeout(mapZoomDebounceTimer)
    mapZoomDebounceTimer = window.setTimeout(() => {
      if (mapLabelMode.value === 'auto') updateAtlasLabelsVisibility()
      renderAtlasPhotoMarkers()
    }, 120)
    return
  }
  if (mapZoomDebounceTimer !== null) window.clearTimeout(mapZoomDebounceTimer)
  mapZoomDebounceTimer = window.setTimeout(() => {
    if (mapLabelMode.value === 'auto') {
      if (isMobileViewport()) updateStopLabelsVisibility()
      else updateWeatherLabelsVisibility()
    }
    renderTripPhotoMarkers()
  }, 120)
}

function setMapLabelMode(mode: MapLabelMode) {
  mapLabelMode.value = mode
  localStorage.setItem('journeyin.mapLabelMode', mode)
  localStorage.setItem('journeyin.mapLabels', mode === 'none' ? 'false' : 'true')
  if (tripView.value === 'atlas') {
    updateAtlasLabelsVisibility()
  } else {
    void renderMap({ preserveView: true })
  }
}

function toggleMapLabels() {
  const nextMode: MapLabelMode = mapLabelMode.value === 'none' ? 'auto' : 'none'
  setMapLabelMode(nextMode)
}
function toggleMapPick() {
  if (readOnlyView.value) return
  if (!mapReady.value || !tripDocument.value) { error.value = '地图加载完成后才能使用地图选点'; return }
  mapPickTargetID.value = ''
  mapPickMode.value = !mapPickMode.value
  if (!mapPickMode.value) mapPickLocation.value = null
  error.value = ''
}

function startMapPickForPoint(target: Stop | SubStop) {
  if (readOnlyView.value) return
  if (!mapReady.value || !tripDocument.value) { error.value = '地图加载完成后才能使用地图选点'; return }
  const day = dayForStop(target)
  if (!day) { error.value = '无法确定规划点所属日期'; return }
  mapPickTargetID.value = target.id
  mapPickDayID.value = day.id
  mapPickTitle.value = target.title
  mapPickAddress.value = target.address || ''
  mapPickLocation.value = null
  mapPickOpen.value = false
  mapPickMode.value = true
  pointEditorOpen.value = false
  error.value = ''
  if (window.matchMedia('(max-width: 900px)').matches) setSheetBreakpoint('peek', 'replace')
}

async function fetchAddressForPoint(point: Coord & { crs: string }, provider: 'baidu' | 'amap'): Promise<{ address: string; name: string }> {
  try {
    const resp = await apiFetch('/api/v1/maps/reverse-geocode', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        provider,
        location: { lat: point.lat, lng: point.lng, crs: point.crs }
      })
    })
    if (!resp.ok) return { address: '', name: '' }
    const payload = await resp.json() as { address?: string; name?: string }
    return { address: payload.address || '', name: payload.name || '' }
  } catch {
    return { address: '', name: '' }
  }
}

function promptAddMapPoint(info: { point: Coord & { crs: string }; title: string; address?: string; provider: 'baidu' | 'amap' }) {
  if (tripView.value !== 'detail' || readOnlyView.value || !selected.value || !tripDocument.value) return
  const target = mapPickTargetID.value ? findPlanningPoint(mapPickTargetID.value) : null
  mapPickLocation.value = info.point
  const initialTitle = target?.title || (info.title && info.title !== '地图地点' ? info.title : '')
  mapPickTitle.value = initialTitle
  mapPickAddress.value = target?.address || info.address || ''
  mapPickCategory.value = planningPointCategoryKey(target?.kind)

  if (selectedStop.value && !selectedSubStopId.value && !mapPickTargetID.value) {
    mapPickKind.value = 'substop'
    mapPickParentStopId.value = selectedStop.value.id
    const parentDay = dayForStop(selectedStop.value)
    mapPickDayID.value = parentDay?.id || tripDocument.value.days[0]?.id || ''
  } else {
    mapPickKind.value = 'stop'
    const day = target ? dayForStop(target) : selectedDay.value === 'all' ? tripDocument.value.days[0] : tripDocument.value.days[selectedDay.value - 1]
    mapPickDayID.value = day?.id || tripDocument.value.days[0]?.id || ''
    mapPickParentStopId.value = (day?.stops && day.stops[0]?.id) || ''
  }

  mapPickMode.value = false
  mapPickOpen.value = true
  error.value = ''

  void fetchAddressForPoint(info.point, info.provider).then(res => {
    if (mapPickOpen.value) {
      if (!mapPickAddress.value && res.address) mapPickAddress.value = res.address
      if ((!mapPickTitle.value.trim() || mapPickTitle.value === '地图地点') && res.name) {
        mapPickTitle.value = res.name
      }
    }
  })
}

function handleAMapHotspotClick(event: any) {
  if (tripView.value !== 'detail' || readOnlyView.value || !selected.value || !tripDocument.value) return
  const lnglat = event?.lnglat
  const lng = Number(lnglat?.lng ?? lnglat?.getLng?.())
  const lat = Number(lnglat?.lat ?? lnglat?.getLat?.())
  if (!Number.isFinite(lng) || !Number.isFinite(lat)) return

  const point = { lat, lng, crs: 'gcj02' }
  const name = String(event?.name || '').trim() || '地图地点'

  promptAddMapPoint({
    point,
    title: name,
    provider: 'amap'
  })
}

const BAIDU_MCBAND = [12890594.86, 8362377.87, 5591021, 3481989.83, 1678043.12, 0]
const BAIDU_MC2LL = [
  [1.410526172116255e-8, 0.00000898305509648872, -1.9939833816331, 200.9824383106796, -187.2403703815547, 91.6087516669843, -23.38765649603339, 2.57121317296198, -0.03801003308653, 17337981.2],
  [-7.435856389565537e-9, 0.000008983055097726239, -0.78625201886289, 96.32687599759846, -1.85204757529826, -59.36935905485877, 47.40033549296737, -16.50741931063887, 2.28786674699375, 10260144.86],
  [-3.030883460898826e-8, 0.00000898305509983578, 0.30071316287616, 59.74293618442277, 7.357984074871, -25.38371002664745, 13.45380521110908, -3.29883767235584, 0.32710905363475, 6856817.37],
  [-1.981981304930552e-8, 0.000008983055099779535, 0.03278182852591, 40.31678527705744, 0.65659298677277, -4.44255534477492, 0.85341911805263, 0.12923347998204, -0.04625736007561, 4482777.06],
  [3.09191371068437e-9, 0.000008983055096812155, 0.00006995724062, 23.10934304144901, -0.00023663490511, -0.6321817810242, -0.00663494467273, 0.03430082397953, -0.00466043876332, 2555164.4],
  [2.890871144776878e-9, 0.000008983055095805407, -3.068298e-8, 7.47137025468032, -0.00000353937994, -0.02145144861037, -0.00001234426596, 0.00010322952773, -0.00000323890364, 826088.5]
]

function baiduConvertMC2LL(mcLng: number, mcLat: number): { lng: number; lat: number } {
  if (mapInstance && typeof mapInstance.mercatorToLnglat === 'function') {
    try {
      const res = mapInstance.mercatorToLnglat(mcLng, mcLat)
      if (Array.isArray(res) && res.length >= 2 && Number.isFinite(res[0]) && Number.isFinite(res[1])) {
        return { lng: Number(res[0]), lat: Number(res[1]) }
      }
    } catch {}
  }
  if (mapInstance && typeof mapInstance.mercatorToLngLat === 'function') {
    try {
      const res = mapInstance.mercatorToLngLat(mcLng, mcLat)
      if (Array.isArray(res) && res.length >= 2 && Number.isFinite(res[0]) && Number.isFinite(res[1])) {
        return { lng: Number(res[0]), lat: Number(res[1]) }
      }
    } catch {}
  }
  const absLng = Math.abs(mcLng)
  const absLat = Math.abs(mcLat)
  let nl: number[] | null = null
  for (let t = 0; t < BAIDU_MCBAND.length; t++) {
    if (absLat >= BAIDU_MCBAND[t]) {
      nl = BAIDU_MC2LL[t]
      break
    }
  }
  if (!nl) return { lng: 0, lat: 0 }
  const e = nl[0] + nl[1] * absLng
  const i = absLat / nl[9]
  const l = nl[2] + nl[3] * i + nl[4] * i * i + nl[5] * i * i * i + nl[6] * i * i * i * i + nl[7] * i * i * i * i * i + nl[8] * i * i * i * i * i * i
  return {
    lng: e * (mcLng < 0 ? -1 : 1),
    lat: l * (mcLat < 0 ? -1 : 1)
  }
}

function handleBaiduSpotClick(event: any) {
  if (tripView.value !== 'detail' || readOnlyView.value || !selected.value || !tripDocument.value) return
  const spot = event?.spots?.[0]
  if (!spot) return
  const pt = spot.point || spot.pt
  if (!pt) return
  let lng = Number(pt.lng)
  let lat = Number(pt.lat)
  if (Math.abs(lng) > 180 || Math.abs(lat) > 90) {
    const converted = baiduConvertMC2LL(lng, lat)
    lng = converted.lng
    lat = converted.lat
  }
  if (!Number.isFinite(lng) || !Number.isFinite(lat)) return

  let name = ''
  if (typeof mapInstance?.getIconByClickPosition === 'function' && event.pixel) {
    try {
      const icon = mapInstance.getIconByClickPosition(event.pixel)
      if (icon?.name) name = String(icon.name).trim()
    } catch {}
  }
  if (!name) {
    const raw = String(spot.n || spot.userdata?.name || spot.name || spot.title || event?.name || event?.title || '').replace(/<[^>]+>/g, '').trim()
    if (raw && raw !== '地图地点') name = raw
  }

  promptAddMapPoint({
    point: { lat, lng, crs: 'bd09ll' },
    title: name,
    provider: 'baidu'
  })

  const uid = spot.userdata?.uid || spot.uid
  if (uid && typeof mapInstance?.getPoiByUid === 'function') {
    try {
      mapInstance.getPoiByUid(uid, (poi: any) => {
        if (mapPickOpen.value && (!mapPickTitle.value.trim() || mapPickTitle.value === '地图地点')) {
          const poiName = String(poi?.name || poi?.title || '').trim()
          if (poiName) mapPickTitle.value = poiName
        }
      })
    } catch {}
  }
}

function handleMapClick(event: any) {
  if (readOnlyView.value || !mapPickMode.value || !event?.point || !tripDocument.value) return
  let lat = Number(event.point.lat)
  let lng = Number(event.point.lng)
  if (selectedMapProvider.value === 'baidu' && (Math.abs(lng) > 180 || Math.abs(lat) > 90)) {
    const converted = baiduConvertMC2LL(lng, lat)
    lng = converted.lng
    lat = converted.lat
  }
  const point = { lat, lng, crs: selectedMapProvider.value === 'amap' ? 'gcj02' : 'bd09ll' }
  if (!Number.isFinite(point.lat) || !Number.isFinite(point.lng)) return
  const target = mapPickTargetID.value ? findPlanningPoint(mapPickTargetID.value) : null
  mapPickLocation.value = point
  mapPickTitle.value = target?.title || ''
  mapPickAddress.value = target?.address || ''
  mapPickCategory.value = planningPointCategoryKey(target?.kind)

  if (selectedStop.value && !selectedSubStopId.value && !mapPickTargetID.value) {
    mapPickKind.value = 'substop'
    mapPickParentStopId.value = selectedStop.value.id
    const parentDay = dayForStop(selectedStop.value)
    mapPickDayID.value = parentDay?.id || tripDocument.value.days[0]?.id || ''
  } else {
    mapPickKind.value = 'stop'
    const day = target ? dayForStop(target) : selectedDay.value === 'all' ? tripDocument.value.days[0] : tripDocument.value.days[selectedDay.value - 1]
    mapPickDayID.value = day?.id || tripDocument.value.days[0]?.id || ''
    mapPickParentStopId.value = (day?.stops && day.stops[0]?.id) || ''
  }

  mapPickMode.value = false
  mapPickOpen.value = true
  if (!mapPickAddress.value) {
    void fetchAddressForPoint(point, selectedMapProvider.value).then(res => {
      if (mapPickOpen.value) {
        if (!mapPickAddress.value && res.address) mapPickAddress.value = res.address
        if (!mapPickTitle.value.trim() && res.name) mapPickTitle.value = res.name
      }
    })
  }
}

function cancelMapPick() {
  mapPickOpen.value = false
  mapPickMode.value = false
  mapPickTargetID.value = ''
  mapPickDayID.value = ''
  mapPickKind.value = 'stop'
  mapPickCategory.value = 'poi'
  mapPickParentStopId.value = ''
  mapPickLocation.value = null
  mapPickTitle.value = ''
  mapPickAddress.value = ''
}

async function saveMapPick() {
  if (readOnlyView.value || !selected.value || !tripDocument.value || !mapPickLocation.value || !mapPickTitle.value.trim()) { error.value = '请填写地点名称'; return }
  actionLoading.value = true
  error.value = ''
  const point = mapPickLocation.value
  const provider = selectedMapProvider.value
  const addedTitle = mapPickTitle.value.trim()
  const category = mapPickCategory.value
  try {
    if (mapPickTargetID.value) {
      const target = findPlanningPoint(mapPickTargetID.value)
      if (!target) throw new Error('找不到要更新的规划点')
      const patch: PlanningPointPatch = { title: addedTitle, address: mapPickAddress.value.trim(), location: locationForMapPoint(point, provider) }
      if (category !== planningPointCategoryKey(target.kind)) patch.kind = category
      await persistPlanningPointUpdate(target, patch)
      cancelMapPick()
      return
    }
    if (!mapPickDayID.value) { error.value = '请选择行程日期'; return }

    if (mapPickKind.value === 'substop') {
      const parentID = mapPickParentStopId.value
      if (!parentID) { error.value = '请选择所属主规划点'; return }
      const endpoint = '/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/days/' + encodeURIComponent(mapPickDayID.value) + '/stops/' + encodeURIComponent(parentID) + '/children'
      const response = await apiFetch(endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + selected.value.revision, 'Prefer': 'return=delta' },
        body: JSON.stringify({ stop: { title: addedTitle, address: mapPickAddress.value.trim(), kind: category, location: locationForMapPoint(point, provider) } })
      })
      const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; error?: { message?: string } }
      if (!response.ok) throw new Error(payload.error?.message || '保存子规划点失败')
      applyTripPayload(payload)
      selectedDay.value = tripDocument.value.days.findIndex(day => day.id === mapPickDayID.value) + 1
      selectedStopId.value = parentID
      selectedSubStopId.value = ''
      const parentTitle = findPlanningPoint(parentID)?.title || '主规划点'
      cancelMapPick()
      tripDetailsNotice.value = '已将“' + addedTitle + '”添加为“' + parentTitle + '”的子规划点'
      return
    }

    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/days/' + encodeURIComponent(mapPickDayID.value) + '/stops', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + selected.value.revision, 'Prefer': 'return=delta' },
      body: JSON.stringify({ stop: { title: addedTitle, address: mapPickAddress.value.trim(), kind: category, location: locationForMapPoint(point, provider) } })
    })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '保存规划点失败')
    applyTripPayload(payload)
    selectedDay.value = tripDocument.value.days.findIndex(day => day.id === mapPickDayID.value) + 1
    cancelMapPick()
    tripDetailsNotice.value = '已将“' + addedTitle + '”添加至行程规划'
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '保存规划点失败'
  } finally {
    actionLoading.value = false
  }
}
function attachMapLabel(marker: any, title: string, dayBadge = '', isTarget = false, shouldShow = true) {
  if (!mapAPI?.Label || !mapAPI?.Size || typeof marker.setLabel !== 'function') return
  if (!shouldShow) {
    try { marker.setLabel(null) } catch { /* best effort */ }
    return
  }
  const text = dayBadge ? title + ' · ' + dayBadge : title

  // 智能自适应展开方向：若图钉位于视口右侧边缘附近，自动改为向左偏移
  let offset = new mapAPI.Size(16, -20)
  try {
    const pos = marker.getPosition?.()
    if (pos && mapInstance?.pointToPixel) {
      const pixel = mapInstance.pointToPixel(pos)
      const px = typeof pixel?.x === 'number' ? pixel.x : null
      const containerW = mapContainer.value?.clientWidth || window.innerWidth
      const rect = mapVisibleRect()
      const rightLimit = rect ? rect.right : containerW
      if (typeof px === 'number' && px > rightLimit - 180) {
        const estWidth = Math.max(70, text.length * 13 + 24)
        offset = new mapAPI.Size(-estWidth - 12, -20)
      }
    }
  } catch {}

  const label = new mapAPI.Label(text, { offset })
  const border = isTarget ? '2px solid #e56a4d' : '1px solid #6f797a'
  label.setStyle?.({
    color: '#172624',
    backgroundColor: '#fffffffa',
    border,
    borderRadius: '8px',
    padding: '4px 7px',
    fontSize: '12px',
    fontWeight: '700',
    lineHeight: '16px',
    whiteSpace: 'nowrap',
    boxShadow: isTarget ? '0 0 0 2px #ff9a7855, 0 4px 12px #0004' : '0 3px 10px #0003',
    zIndex: isTarget ? 999 : 10,
  })
  marker.setLabel(label)
  if (isTarget && typeof marker.setTop === 'function') {
    marker.setTop(true)
  }
}
function formatDistance(meters?: number) { if (!meters || meters < 0) return ''; return meters < 1000 ? Math.round(meters) + ' m' : (Math.round(meters / 100) / 10).toFixed(1).replace(/\.0$/, '') + ' km' }
function formatDuration(seconds?: number) { if (!seconds || seconds < 0) return ''; const minutes = Math.max(1, Math.round(seconds / 60)); return minutes < 60 ? minutes + ' 分钟' : Math.floor(minutes / 60) + ' 小时' + (minutes % 60 ? ' ' + minutes % 60 + ' 分钟' : '') }
function attachRouteLabel(snapshot: { geometry?: Array<[number, number]> | Array<Coord>; distance_m?: number; duration_s?: number; coordinate_system?: string }, legId = '', routeColor = '#24695c') {
  if (!mapAPI?.Label || !mapAPI?.Size || !snapshot.geometry?.length) return
  const isLegSelected = Boolean(legId && selectedLegId.value === legId)
  if (!shouldShowRouteLabel(snapshot.distance_m, isLegSelected)) return
  const text = [formatDistance(snapshot.distance_m), formatDuration(snapshot.duration_s)].filter(Boolean).join(' · '); if (!text) return
  const middle = mapRoutePoint(snapshot.geometry[Math.floor(snapshot.geometry.length / 2)], snapshot.coordinate_system || 'bd09ll'); if (!middle) return
  const label = new mapAPI.Label(text, { offset: new mapAPI.Size(-24, -10) })
  label.setStyle?.({
    color: '#ffffff',
    backgroundColor: isLegSelected ? '#e56a4ded' : (routeColor.startsWith('#') && routeColor.length === 7 ? routeColor + 'dd' : '#24695cdd'),
    border: '0',
    borderRadius: '999px',
    padding: '4px 8px',
    fontSize: '11px',
    lineHeight: '15px',
    whiteSpace: 'nowrap',
    boxShadow: '0 3px 10px #0003',
    zIndex: isLegSelected ? 120 : 60,
  })
  label.setPosition?.(new mapAPI.Point(middle.lng, middle.lat)); mapInstance.addOverlay(label)
}
function applyTripPayload(payload: { document?: TripDocument; delta?: TripMutationDelta; title?: string; start_date?: string; end_date?: string; revision?: number; stops?: number; days?: number; updated_at?: string }) {
  const previousStopID = selectedStopId.value
  const previousSubStopID = selectedSubStopId.value
  const previousSelected = selected.value
  if (payload.document) {
    tripDocument.value = payload.document
  } else if (payload.delta && tripDocument.value) {
    const changes = new Map(payload.delta.days.map(day => [day.id, day]))
    tripDocument.value = {
      ...tripDocument.value,
      days: tripDocument.value.days.map(day => {
        const change = changes.get(day.id)
        return change ? { ...day, stops: change.stops, legs: change.legs_cleared ? [] : day.legs } : day
      }),
    }
  }
  if (selected.value) {
    const range = tripDateRangeFor(payload.document || tripDocument.value, previousSelected)
    const nextTitle = payload.title || payload.document?.title || selected.value.title
    const nextStartDate = payload.start_date || range.start || selected.value.start_date
    const nextEndDate = payload.end_date || range.end || selected.value.end_date
    selected.value = { ...selected.value, title: nextTitle, start_date: nextStartDate, end_date: nextEndDate, revision: payload.revision ?? selected.value.revision, stops: payload.stops ?? selected.value.stops, days: payload.days ?? selected.value.days, updated_at: payload.updated_at ?? selected.value.updated_at }
    const index = trips.value.findIndex(trip => trip.id === selected.value?.id)
    if (index >= 0) trips.value[index] = { ...trips.value[index], title: nextTitle, start_date: nextStartDate, end_date: nextEndDate, revision: selected.value.revision, stops: selected.value.stops, days: selected.value.days, updated_at: payload.updated_at ?? trips.value[index].updated_at }
  }
  const previousStop = previousStopID ? findPlanningPoint(previousStopID) : null
  selectedStopId.value = previousStop && !isChildStop(previousStop) ? previousStop.id : previousStop ? parentForStop(previousStop)?.id || '' : ''
  selectedSubStopId.value = previousSubStopID && selectedStopId.value ? previousSubStopID : ''
  syncNavigationURL('replace')
}
async function searchPlaces() {
  if (!searchQuery.value.trim()) { searchMessage.value = '请输入景点、酒店、餐厅或地址'; return }
  searchLoading.value = true; searchMessage.value = ''; searchResults.value = []; selectedSearchResultIndex.value = -1; clearSearchResultMarkers()
  try {
    const response = await apiFetch('/api/v1/maps/pois/search', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ provider: poiProviderPriority.value, query: searchQuery.value.trim(), region: searchRegion.value.trim(), category: searchCategory.value === 'all' ? undefined : searchCategory.value, page: 1, page_size: 10 }) })
    const payload = await response.json() as { items?: PlaceCandidate[]; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '地点搜索失败')
    searchResults.value = payload.items || []
    if (!searchResults.value.length) {
      searchMessage.value = '没有找到结果，请补充城市或更换关键词'
      renderSearchResultMarkers()
    } else {
      if (document.activeElement instanceof HTMLElement) {
        document.activeElement.blur()
      }
      if (isMobileViewport() && sheetBreakpoint.value === 'expanded') {
        setSheetBreakpoint('half', 'replace')
      }
      selectSearchResult(0)
    }
  } catch (cause) { searchMessage.value = cause instanceof Error ? cause.message : '地点搜索失败' } finally { searchLoading.value = false }
}
async function addPlaceToTrip(candidate: PlaceCandidate) {
  if (readOnlyView.value || !selected.value || !tripDocument.value) { searchMessage.value = '请先创建或选择一条旅行规划'; return }
  const day = selectedDay.value === 'all' ? tripDocument.value.days[0] : tripDocument.value.days[selectedDay.value - 1]
  if (!day) { searchMessage.value = '当前规划没有可用日期'; return }
  const location = candidate.location
  if (!location || !Number.isFinite(location.lat) || !Number.isFinite(location.lng) || !candidateCoordinateCRS(candidate)) { searchMessage.value = '搜索结果没有可靠坐标或 CRS，未添加'; return }
  actionLoading.value = true
  const parentID = searchParentStopId.value
  const endpoint = parentID ? '/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/days/' + encodeURIComponent(day.id) + '/stops/' + encodeURIComponent(parentID) + '/children' : '/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/days/' + encodeURIComponent(day.id) + '/stops'
  try {
    const response = await apiFetch(endpoint, { method: 'POST', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + selected.value.revision, 'Prefer': 'return=delta' }, body: JSON.stringify({ stop: { title: candidate.name, address: candidate.address, kind: searchPointCategory.value, location: savedLocationFor(candidate) } }) })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '添加规划点失败')
    applyTripPayload(payload)
    if (parentID) { selectedStopId.value = parentID; selectedSubStopId.value = ''; searchMessage.value = '已添加“' + candidate.name + '”为子规划点' } else { searchMessage.value = '已添加“' + candidate.name + '”，路线尚未生成' }
    locationSearchMode.value = 'add'; locationSearchTargetID.value = ''; locationSearchTargetDayID.value = ''; locationSearchTitleDraft.value = ''
    searchParentStopId.value = ''; panelMode.value = 'journey'; searchResults.value = []
    setSheetBreakpoint('half', 'replace')
  } catch (cause) { searchMessage.value = cause instanceof Error ? cause.message : '添加规划点失败' } finally { actionLoading.value = false }
}

async function updatePlanningPointFromCandidate(candidate: PlaceCandidate) {
  if (readOnlyView.value || !selected.value || !tripDocument.value) { searchMessage.value = '当前行程不可编辑'; return }
  const target = locationSearchTargetID.value ? findPlanningPoint(locationSearchTargetID.value) : null
  if (!target) { searchMessage.value = '找不到要重新定位的规划点'; return }
  const location = candidate.location
  if (!location || !Number.isFinite(location.lat) || !Number.isFinite(location.lng) || !candidateCoordinateCRS(candidate)) { searchMessage.value = '搜索结果没有可靠坐标或 CRS，未更新'; return }
  const title = locationSearchTitleDraft.value.trim() || candidate.name.trim()
  if (!title) { searchMessage.value = '请填写规划点名称'; return }
  const address = candidate.address?.trim() || target.address || ''
  actionLoading.value = true
  searchMessage.value = ''
  try {
    await persistPlanningPointUpdate(target, { title, address, location: savedLocationFor(candidate) })
    locationSearchMode.value = 'add'; locationSearchTargetID.value = ''; locationSearchTargetDayID.value = ''; locationSearchTitleDraft.value = ''
    searchParentStopId.value = ''; panelMode.value = 'journey'; searchResults.value = []
    searchMessage.value = '已更新“' + title + '”的位置；受影响路线和天气已清除。'
    setSheetBreakpoint('half', 'replace')
  } catch (cause) {
    searchMessage.value = cause instanceof Error ? cause.message : '更新规划点位置失败'
  } finally {
    actionLoading.value = false
  }
}

function applySearchResult(candidate: PlaceCandidate) {
  if (locationSearchMode.value === 'repair') void updatePlanningPointFromCandidate(candidate)
  else void addPlaceToTrip(candidate)
}

async function planRoutes() {
  if (readOnlyView.value || planningLoading.value) return
  if (!selected.value || !tripDocument.value) { error.value = '请先选择一条旅行规划'; return }
  if (unlocatedRouteStops.value.length) { error.value = '还有 ' + unlocatedRouteStops.value.length + ' 个参与路线的主规划点待定位，请先重新搜索或使用地图选点'; return }
  if (!plannableDays.value.length) { error.value = '至少有两个相邻的带坐标规划点后才能生成路线'; return }
  planningLoading.value = true; error.value = ''
  try {
    const day = selectedDay.value === 'all' ? undefined : tripDocument.value.days[selectedDay.value - 1]?.id
    const provider = planningProvider.value
    localStorage.setItem('journeyin.planningProvider', provider)
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/plan', { method: 'POST', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + selected.value.revision }, body: JSON.stringify({ provider, mode: planningMode.value, strategy: planningMode.value === 'driving' && supportsDrivingStrategy.value ? planningStrategy.value : undefined, day_id: day }) })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '路线生成失败')
    applyTripPayload(payload)
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '路线生成失败' } finally { planningLoading.value = false }
}

function openImportPicker() { if (canCreateTrips.value) fileInput.value?.click() }
function importErrorMessage(payload: { error?: { message?: string; details?: { issues?: Array<{ path?: string; message?: string }> } } }, fallback: string) {
  const issues = payload.error?.details?.issues || []
  const detail = issues.map(issue => [issue.path, issue.message].filter(Boolean).join(': ')).filter(Boolean).join('；')
  return detail ? fallback + '：' + detail : payload.error?.message || fallback
}
async function importTrip(event: Event) {
  if (!canCreateTrips.value) { error.value = '当前权限不允许导入行程'; return }
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  actionLoading.value = true; error.value = ''
  try {
    const document = await file.text()
    try { JSON.parse(document) } catch { throw new Error('导入文件不是有效的 JSON') }
    const validation = await apiFetch('/api/v1/validate', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: document })
    const validationPayload = await validation.json() as { error?: { message?: string; details?: { issues?: Array<{ path?: string; message?: string }> } } }
    if (!validation.ok) throw new Error(importErrorMessage(validationPayload, 'Trip 校验失败'))
    const response = await apiFetch('/api/v1/import', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: document })
    const payload = await response.json() as { error?: { message?: string; details?: { issues?: Array<{ path?: string; message?: string }> } } } & TripSummary
    if (!response.ok) throw new Error(importErrorMessage(payload, '导入失败'))
    await loadTrips()
    if (payload.id) {
      const summaryItem: TripSummary = {
        id: payload.id,
        title: payload.title,
        status: payload.status || 'draft',
        start_date: payload.start_date,
        end_date: payload.end_date,
        timezone: payload.timezone,
        revision: payload.revision || 1,
        days: payload.days,
        stops: payload.stops,
        show_in_atlas: payload.show_in_atlas ?? true,
        can_edit: payload.can_edit ?? (isAdmin.value || currentUser.value?.access_mode === 'all_trips_edit'),
        updated_at: payload.updated_at
      }
      navigateToTrip(summaryItem, 'push')
    }
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '导入失败' } finally { actionLoading.value = false; input.value = '' }
}
async function downloadTrip() {
  if (!selected.value) return
  actionLoading.value = true; error.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/export.json')
    if (!response.ok) { const payload = await response.json() as { error?: { message?: string } }; throw new Error(payload.error?.message || '导出失败') }
    const blob = await response.blob(); const url = URL.createObjectURL(blob); const anchor = document.createElement('a'); anchor.href = url; anchor.download = (selected.value.title || 'journeyin-trip').replace(/[\\/:*?"<>|]/g, '_') + '.json'; document.body.appendChild(anchor); anchor.click(); anchor.remove(); URL.revokeObjectURL(url)
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '导出失败' } finally { actionLoading.value = false }
}
function shareStorageKey(tripID: string) { return 'journeyin.share.' + tripID }
function shareTokenFromURL(url: string) { try { const parsed = new URL(url, window.location.origin); const match = parsed.pathname.match(/^\/s\/([^/]+)$/); return match?.[1] || '' } catch { return '' } }
function saveShareState(tripID: string) { if (shareURL.value) localStorage.setItem(shareStorageKey(tripID), JSON.stringify({ id: shareID.value, url: shareURL.value, expires_at: shareExpiresAt.value, expiry_type: shareExpiryType.value, custom_days: shareCustomDays.value })) }
async function loadCollaborationShares(tripID: string) {
  if (!isAdmin.value) return
  collaborationSharingLoading.value = true
  collaborationShareMessage.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(tripID) + '/collaboration-shares')
    const payload = await response.json() as { items?: CollaborationShareSummary[]; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '无法读取共创分享')
    collaborationShares.value = payload.items || []
    const activeIDs = new Set(collaborationShares.value.filter(item => item.status === 'active').map(item => item.id))
    collaborationShareURLs.value = Object.fromEntries(Object.entries(collaborationShareURLs.value).filter(([id, url]) => activeIDs.has(id) && typeof url === 'string'))
  } catch (cause) {
    collaborationShareMessage.value = cause instanceof Error ? cause.message : '无法读取共创分享'
  } finally {
    collaborationSharingLoading.value = false
  }
}
async function createCollaborationShare() {
  if (!isAdmin.value || !selected.value || collaborationShareCreating.value) return
  if (!window.confirm('共创链接默认有效 7 天，最长 90 天。任何持有此链接的人都可以查看并编辑当前行程，包括添加、修改、删除规划点、重新规划路线和刷新天气。请只发送给可信的人。确认创建？')) return
  const tripID = selected.value.id
  collaborationShareCreating.value = true
  collaborationShareMessage.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(tripID) + '/collaboration-shares', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ttl_seconds: collaborationExpiryDays.value * 86400 }),
    })
    const payload = await response.json() as { id?: string; url?: string; error?: { message?: string } }
    if (!response.ok || !payload.id || !payload.url) throw new Error(payload.error?.message || '创建共创链接失败')
    await loadCollaborationShares(tripID)
    if (shareModalOpen.value && shareKind.value === 'collaboration' && selected.value?.id === tripID) {
      collaborationShareURLs.value = { ...collaborationShareURLs.value, [payload.id]: payload.url }
      collaborationShareMessage.value = '共创链接已创建；请立即复制并发送。链接持有者可编辑此行程。'
    }
  } catch (cause) {
    collaborationShareMessage.value = cause instanceof Error ? cause.message : '创建共创链接失败'
  } finally {
    collaborationShareCreating.value = false
  }
}
async function copyCollaborationShareURL(shareID: string) {
  const value = collaborationShareURLs.value[shareID]
  if (!value) { collaborationShareMessage.value = '此页面未保留链接原文；若无法从已发送的位置找回，请撤销后重新创建。'; return }
  collaborationShareCopyingID.value = shareID
  try {
    await copyText(value)
    collaborationShareMessage.value = '共创链接已复制。持有者可编辑当前行程。'
  } catch { collaborationShareMessage.value = '复制失败，请检查浏览器剪贴板权限后重试。' } finally { collaborationShareCopyingID.value = '' }
}
async function revokeCollaborationShare(share: CollaborationShareSummary) {
  if (!isAdmin.value || !selected.value) return
  if (!window.confirm('撤销后，此共创链接的所有持有者将立即失去访问和编辑权限。确认撤销？')) return
  actionLoading.value = true
  collaborationShareMessage.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/collaboration-shares/' + encodeURIComponent(share.id) + '/revoke', { method: 'POST' })
    if (!response.ok) { const payload = await response.json() as { error?: { message?: string } }; throw new Error(payload.error?.message || '撤销共创链接失败') }
    delete collaborationShareURLs.value[share.id]
    await loadCollaborationShares(selected.value.id)
    collaborationShareMessage.value = '共创链接已撤销'
  } catch (cause) {
    collaborationShareMessage.value = cause instanceof Error ? cause.message : '撤销共创链接失败'
  } finally { actionLoading.value = false }
}
function restoreShareState(tripID: string) {
  if (!isAdmin.value) { shareURL.value = ""; shareID.value = ""; shareExpiresAt.value = ""; shareNoticeVisible.value = false; return }
  shareURL.value = ''; shareID.value = ''; shareExpiresAt.value = ''; shareCopyMessage.value = ''; shareNoticeVisible.value = false; shareNoticeTitle.value = '只读分享已创建'
  try {
    const saved = JSON.parse(localStorage.getItem(shareStorageKey(tripID)) || 'null') as { id?: string; url?: string; expires_at?: string; expiry_type?: '1d' | '7d' | '30d' | '90d' | 'permanent' | 'custom'; custom_days?: number } | null
    if (!saved?.url) { localStorage.removeItem(shareStorageKey(tripID)); return }
    if (saved.expires_at && !Number.isNaN(Date.parse(saved.expires_at)) && Date.parse(saved.expires_at) <= Date.now()) {
      localStorage.removeItem(shareStorageKey(tripID))
      return
    }
    shareID.value = saved.id || ''; shareURL.value = saved.url; shareExpiresAt.value = saved.expires_at || ''
    shareExpiryType.value = saved.expiry_type || '7d'
    if (typeof saved.custom_days === 'number' && Number.isFinite(saved.custom_days)) shareCustomDays.value = Math.max(1, Math.min(3650, saved.custom_days))
  } catch { localStorage.removeItem(shareStorageKey(tripID)) }
}
function openShareModal() {
  if (!isAdmin.value || !selected.value) return
  shareCopyMessage.value = ''
  error.value = ''
  if (shareURL.value && !shareExpiresAt.value) {
    shareExpiryType.value = 'permanent'
  }
  shareKind.value = 'readonly'
  shareModalOpen.value = true
  void loadCollaborationShares(selected.value.id)
}
function openTripPosterFromShare() {
  openTripPoster()
}
async function createShare(options?: { expiryType?: '1d' | '7d' | '30d' | '90d' | 'permanent' | 'custom'; customDays?: number; refreshExisting?: boolean }): Promise<boolean> {
  if (!isAdmin.value || !selected.value || shareGenerating.value) return false
  const tripID = selected.value.id
  const type = options?.expiryType || shareExpiryType.value
  let ttlSeconds: number | undefined = undefined
  let permanent: boolean | undefined = undefined

  if (type === 'permanent') {
    permanent = true
  } else if (type === '1d') {
    ttlSeconds = 86400
  } else if (type === '7d') {
    ttlSeconds = 7 * 86400
  } else if (type === '30d') {
    ttlSeconds = 30 * 86400
  } else if (type === '90d') {
    ttlSeconds = 90 * 86400
  } else if (type === 'custom') {
    const rawDays = Number(options?.customDays ?? shareCustomDays.value)
    const days = Math.max(1, Math.min(3650, Number.isFinite(rawDays) ? rawDays : 30))
    shareCustomDays.value = days
    ttlSeconds = days * 86400
  }

  const existingToken = shareTokenFromURL(shareURL.value) || (() => {
    try {
      const saved = JSON.parse(localStorage.getItem(shareStorageKey(tripID)) || 'null') as { url?: string } | null
      return saved?.url ? shareTokenFromURL(saved.url) : ''
    } catch { return '' }
  })()
  if (options?.refreshExisting && !existingToken) {
    error.value = '找不到当前分享链接，请先创建分享链接'
    return false
  }

  shareExpiryType.value = type
  shareGenerating.value = true
  actionLoading.value = true
  error.value = ''
  shareCopyMessage.value = ''

  try {
    const body: Record<string, any> = { trip_id: tripID }
    if (permanent) {
      body.permanent = true
    } else if (typeof ttlSeconds === 'number') {
      body.ttl_seconds = ttlSeconds
    }
    if (existingToken) {
      body.existing_token = existingToken
    }
    if (options?.refreshExisting) {
      body.refresh_existing_snapshot = true
    }

    const response = await apiFetch('/api/v1/shares', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    const payload = await response.json() as { id?: string; url?: string; expires_at?: string; permanent?: boolean; refreshed?: boolean; error?: { message?: string } }
    if (!response.ok || !payload.url) throw new Error(payload.error?.message || '分享链接创建失败')
    shareID.value = payload.id || ''
    shareURL.value = payload.url
    shareExpiresAt.value = payload.expires_at || ''
    shareNoticeTitle.value = payload.refreshed ? '只读分享已更新' : '只读分享已创建'
    shareNoticeVisible.value = true
    saveShareState(tripID)
    return true
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '分享链接创建失败'
    return false
  } finally {
    actionLoading.value = false
    shareGenerating.value = false
  }
}
async function copyText(value: string) {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(value)
      return
    }
  } catch { /* HTTP pages may expose clipboard but reject it as insecure. */ }
  const textarea = document.createElement('textarea')
  textarea.value = value
  textarea.setAttribute('readonly', '')
  textarea.style.position = 'fixed'
  textarea.style.top = '0'
  textarea.style.left = '-9999px'
  textarea.style.opacity = '0'
  document.body.appendChild(textarea)
  textarea.focus()
  textarea.select()
  textarea.setSelectionRange(0, textarea.value.length)
  let copied = false
  try { copied = document.execCommand('copy') } finally { textarea.remove() }
  if (!copied) throw new Error('clipboard_unavailable')
}
async function copyShareURL() {
  if (!shareURL.value) return
  shareCopyMessage.value = ''
  error.value = ''
  try { await copyText(shareURL.value); shareCopyMessage.value = '分享链接已复制' } catch { error.value = '当前浏览器禁止自动复制，请长按或手动复制分享链接' }
}
async function copyMCPEndpoint() {
  if (!mcpFullEndpoint.value) return
  settingsMessage.value = ''
  try {
    await copyText(mcpFullEndpoint.value)
    mcpEndpointCopied.value = true
    settingsMessage.value = 'MCP 服务端点已复制到剪贴板'
    window.setTimeout(() => { mcpEndpointCopied.value = false }, 2000)
  } catch {
    settingsMessage.value = '复制失败，请手动选择端点地址进行复制'
  }
}
async function copyMCPToken() {
  if (!mcpTokenValue.value) return
  settingsMessage.value = ''
  try {
    await copyText(mcpTokenValue.value)
    mcpTokenCopied.value = true
    settingsMessage.value = 'MCP 访问令牌已复制到剪贴板'
    window.setTimeout(() => { mcpTokenCopied.value = false }, 2000)
  } catch {
    settingsMessage.value = '复制失败，请手动选择令牌进行复制'
  }
}
function dismissShareNotice() {
  shareNoticeVisible.value = false
}
const effectiveTheme = computed<'light' | 'dark'>(() => {
  if (theme.value === 'system') {
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  }
  return theme.value === 'dark' ? 'dark' : 'light'
})
const posterShareLinkVisible = computed(() => shareMode || (ownerWorkspace.value && Boolean(shareURL.value)))
let posterOpeningPromise: Promise<void> | null = null
async function openTripPoster() {
  if (posterModalOpen.value) return
  if (posterOpeningPromise) return posterOpeningPromise
  posterOpeningPromise = (async () => {
    if (ownerWorkspace.value && isAdmin.value && selected.value && !shareURL.value) {
      // 海报里的二维码必须指向可访问的公开分享链接；行程尚未分享时先生成只读分享。
      const created = await createShare({ expiryType: '7d' })
      if (!created || !shareURL.value) {
        window.alert('无法创建行程分享链接，海报暂未打开：' + (error.value || '请稍后重试'))
        return
      }
    }
    posterModalOpen.value = true
  })()
  try {
    await posterOpeningPromise
  } finally {
    posterOpeningPromise = null
  }
}
function openTripAnimation() {
  animationModalOpen.value = true
}
async function openPosterForTrip(trip: TripSummary) {
  tripMenuID.value = ''
  if (selected.value?.id !== trip.id) {
    await selectTrip(trip)
  }
  await openTripPoster()
}
async function openAnimationForTrip(trip: TripSummary) {
  tripMenuID.value = ''
  if (selected.value?.id !== trip.id) {
    await selectTrip(trip)
  }
  animationModalOpen.value = true
}
async function revokeShare() {
  if (!isAdmin.value || !shareID.value || !window.confirm('确认撤销当前在线分享吗？撤销后链接将无法访问。')) return
  actionLoading.value = true
  try {
    const response = await apiFetch('/api/v1/shares/' + encodeURIComponent(shareID.value) + '/revoke', { method: 'POST' })
    if (!response.ok) { const payload = await response.json() as { error?: { message?: string } }; throw new Error(payload.error?.message || '撤销分享失败') }
    shareURL.value = ''; shareID.value = ''; shareExpiresAt.value = ''; shareCopyMessage.value = ''; shareNoticeVisible.value = false; if (selected.value) localStorage.removeItem(shareStorageKey(selected.value.id)); settingsMessage.value = '在线分享已撤销'
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '撤销分享失败' } finally { actionLoading.value = false }
}
function safeURL(raw: string) { try { const parsed = new URL(raw); return parsed.protocol === 'http:' || parsed.protocol === 'https:' ? parsed.toString() : '#' } catch { return '#' } }
function escapeHTML(value: string) { return value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('\"', '&quot;').replaceAll("'", '&#39;') }
function renderMarkdown(source: string) {
  return DOMPurify.sanitize(markdownRenderer.render(source), markdownRendererConfig)
}
async function openNavigation(provider: 'baidu' | 'amap') {
  const stop = selectedTarget.value
  const point = stop && navigationPointFor(stop, provider)
  if (!stop || !point) { error.value = '该规划点没有可靠坐标，无法生成导航链接'; return }
  const platform = navigationPlatform()
  const reservedWindow = reserveNavigationWindow(platform)
  try {
    const response = await apiFetch('/api/v1/maps/navigation', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ provider, target: { name: stop.title, address: stop.address, location: point }, mode: 'walking', platform }) })
    const payload = await response.json() as { url?: string; fallback_url?: string; error?: { message?: string } }
    if (!response.ok || !payload.url) throw new Error(payload.error?.message || '导航链接生成失败')
    openNavigationURL(payload.url, platform, reservedWindow, payload.fallback_url || '')
  } catch (cause) {
    if (reservedWindow && !reservedWindow.closed) reservedWindow.close()
    error.value = cause instanceof Error ? cause.message : '导航失败'
  }
}
function isPastWeatherDay(stop: Stop | SubStop) {
  const day = dayForStop(stop)
  const timezone = tripDocument.value?.timezone
  return Boolean(day && timezone && isPastTripDate(day.date, timezone))
}
function weatherDetails(stop: Stop | SubStop) {
  const currentOnly = isPastWeatherDay(stop)
  const weather = stop.weather || {}
  const provider = weather.provider === 'openmeteo' ? 'Open-Meteo' : weather.provider === '7timer' ? '7Timer! 晴天钟' : weather.provider === 'qweather' ? '和风天气' : weather.provider === 'caiyun' ? '彩云天气' : weather.provider === 'amap' ? '高德天气' : weather.provider === 'baidu' ? '百度天气' : ''
  if (Object.keys(weather).length === 0) {
    return currentOnly ? { condition: '', rangeText: '', liveText: '', metricsText: '', provider, unavailable: true, currentOnly: true } : null
  }
  if (weather.available === false) {
    return { condition: currentOnly ? '' : '暂无可用预报', rangeText: '', liveText: '', metricsText: '', provider, unavailable: true, currentOnly }
  }
  const condition = String(weather.condition || weather.text_day || weather.text || '')
  const tempMin = weather.temp_min_c ?? weather.low
  const tempMax = weather.temp_max_c ?? weather.high
  const tempAvg = weather.temperature_c ?? weather.temp
  const currentCondition = weather.current_condition ? String(weather.current_condition) : ''
  const currentTemp = weather.current_temp_c

  let rangeText = ''
  if (tempMin !== undefined && tempMax !== undefined && tempMin !== null && tempMax !== null) {
    rangeText = Math.round(Number(tempMin)) + '°C ~ ' + Math.round(Number(tempMax)) + '°C'
  } else if (tempAvg !== undefined && tempAvg !== null) {
    rangeText = Math.round(Number(tempAvg)) + '°C'
  }

  let liveText = ''
  if (currentCondition || currentTemp !== undefined) {
    if (currentCondition && currentTemp !== undefined && currentTemp !== null) {
      liveText = currentCondition + ' ' + Math.round(Number(currentTemp)) + '°C'
    } else if (currentCondition) {
      liveText = currentCondition
    } else if (currentTemp !== undefined && currentTemp !== null) {
      liveText = Math.round(Number(currentTemp)) + '°C'
    }
  }
  if (currentOnly) return { condition: '', rangeText: '', liveText, metricsText: '', provider, unavailable: false, currentOnly: true }

  // 更多气象指标：体感、能见度、云量、降水率、湿度、风力、气压、紫外线、空气质量与气溶胶
  const metrics: string[] = []
  if (weather.apparent_temp_c !== undefined && weather.apparent_temp_c !== null) {
    metrics.push('体感 ' + Math.round(Number(weather.apparent_temp_c)) + '°C')
  }
  if (weather.visibility_km !== undefined && weather.visibility_km !== null) {
    metrics.push('能见度 ' + Math.round(Number(weather.visibility_km)) + 'km')
  }
  if (weather.cloud_cover_pct !== undefined && weather.cloud_cover_pct !== null) {
    metrics.push('云量 ' + weather.cloud_cover_pct + '%')
  }
  if (weather.rain_prob_pct !== undefined && weather.rain_prob_pct !== null) {
    metrics.push('降水概率 ' + weather.rain_prob_pct + '%')
  }
  if (weather.humidity_percent !== undefined && weather.humidity_percent !== null) {
    metrics.push('湿度 ' + Math.round(Number(weather.humidity_percent)) + '%')
  }
  const windParts: string[] = []
  if (weather.wind_direction) windParts.push(String(weather.wind_direction))
  if (weather.wind_power) {
    const power = String(weather.wind_power)
    windParts.push(power.includes('级') ? power : power + '级')
  }
  if (windParts.length > 0) {
    metrics.push(windParts.join(' '))
  }
  if (weather.pressure_hpa !== undefined && weather.pressure_hpa !== null) {
    metrics.push(Math.round(Number(weather.pressure_hpa)) + ' hPa')
  }
  if (weather.uv_index !== undefined && weather.uv_index !== null) {
    metrics.push('紫外线 UV ' + Number(weather.uv_index).toFixed(1))
  }
  if (weather.aqi !== undefined && weather.aqi !== null) {
    metrics.push('AQI ' + weather.aqi)
  }
  if (weather.pm25 !== undefined && weather.pm25 !== null) {
    metrics.push('PM2.5 ' + Number(weather.pm25).toFixed(1))
  }
  if (weather.aod !== undefined && weather.aod !== null) {
    metrics.push('气溶胶 AOD ' + Number(weather.aod).toFixed(2))
  }
  if (weather.seeing !== undefined && weather.seeing !== null) {
    metrics.push('晴天钟视宁度 ' + Number(weather.seeing).toFixed(1) + '级')
  }
  if (weather.transparency !== undefined && weather.transparency !== null) {
    metrics.push('晴天钟透明度 ' + Number(weather.transparency).toFixed(1) + '级')
  }

  return { condition: condition || '天气预报', rangeText, liveText, metricsText: metrics.join(' · '), provider, unavailable: false, currentOnly: false }
}
function weatherText(stop: Stop | SubStop) {
  const details = weatherDetails(stop)
  if (!details) return '暂无天气快照'
  if (details.currentOnly) return details.liveText ? '当前 ' + details.liveText : '暂无当前天气'
  const parts: string[] = []
  if (details.liveText) parts.push('当前 ' + details.liveText)
  if (details.condition) parts.push(String(details.condition))
  if (details.rangeText) parts.push(details.rangeText)
  return parts.join(' · ')
}
function weatherUpdatedAt(stop: Stop | SubStop) { if (stop.weather?.available === false) return ''; const value = stop.weather?.fetched_at; return value ? formatDateTime(String(value)) : '' }
async function refreshTripWeather() {
  if (readOnlyView.value || !selected.value || !tripDocument.value || weatherBatchLoading.value || weatherLoading.value) return
  const tripID = selected.value.id
  weatherBatchLoading.value = true
  weatherBatchMessage.value = '准备刷新行程天气（已过日期查询当前天气）…'
  error.value = ''
  let offset = 0, updated = 0, skipped = 0, failed = 0, total = 0
  const failures: string[] = []
  try {
    do {
      if (selected.value?.id !== tripID || readOnlyView.value) throw new Error('行程已切换，天气刷新已停止')
      const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(tripID) + '/weather/refresh', { method: 'POST', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + selected.value.revision, 'Prefer': 'return=delta' }, body: JSON.stringify({ provider: defaultWeatherProvider.value || 'auto', offset }) })
      const payload = await response.json() as { document?: TripDocument; delta?: TripMutationDelta; revision?: number; stops?: number; days?: number; progress?: { total: number; next_offset: number; updated: number; skipped: number; failed: number; items: Array<{ title: string; date: string; status: string; reason?: string }> }; error?: { message?: string } }
      if (!response.ok) {
        if (response.status === 409 && selected.value?.id === tripID) { await loadDetail(selected.value); throw new Error('行程已被其他操作更新，已停止刷新；请检查已完成的天气并重新启动') }
        throw new Error(payload.error?.message || '刷新行程天气失败')
      }
      if (selected.value?.id !== tripID) throw new Error('行程已切换，天气刷新已停止')
      if (!payload.progress || (!payload.document && !payload.delta) || typeof payload.revision !== 'number') throw new Error('天气批次响应不完整，请重新加载行程')
      applyTripPayload(payload)
      updated += payload.progress.updated; skipped += payload.progress.skipped; failed += payload.progress.failed
      for (const item of payload.progress.items) if (item.status === 'failed' && failures.length < 5) failures.push(item.date + ' ' + item.title + '：' + (item.reason || '不可用'))
      total = payload.progress.total
      if (payload.progress.next_offset <= offset && offset < total) throw new Error('天气刷新未前进，请稍后重试')
      offset = payload.progress.next_offset
      weatherBatchMessage.value = '行程天气 ' + offset + '/' + total + ' · 成功 ' + updated + ' · 跳过 ' + skipped + ' · 失败 ' + failed
    } while (offset < total)
    weatherBatchMessage.value = '行程天气刷新完成：成功 ' + updated + '，跳过 ' + skipped + '，失败 ' + failed + (failures.length ? '；' + failures.join('；') : '')
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '刷新行程天气失败'
    weatherBatchMessage.value = '已处理 ' + offset + '/' + total + '，成功 ' + updated + '，跳过 ' + skipped + '，失败 ' + failed + '；未完成的规划点可重新刷新'
  } finally { weatherBatchLoading.value = false }
}

// openWeatherDetailForStop 打开某个规划点的逐时气象详情。
// 只读端点：不修改 Trip、不需要编辑权限，因此分享/历史视图也可用。
function openWeatherDetailForStop(stop: Stop | SubStop | null) {
  if (!stop) return
  const point = pointFor(stop)
  if (!point) { error.value = '该规划点缺少可靠坐标，无法查询逐时气象'; return }
  const day = dayForStop(stop)
  const date = day?.date || ''
  if (!date) { error.value = '无法确定该规划点所属日期'; return }
  weatherDetailPlace.value = stop.title || ''
  weatherDetailTarget.value = {
    lat: point.lat,
    lng: point.lng,
    crs: point.crs,
    date,
    timezone: tripDocument.value?.timezone || 'UTC',
  }
}

function closeWeatherDetail() { weatherDetailTarget.value = null; weatherDetailPlace.value = '' }

async function refreshWeather() {
  if (weatherBatchLoading.value) return
  if (readOnlyView.value || !selected.value || !tripDocument.value || !selectedTarget.value) { error.value = '请先选择一个有坐标的规划点'; return }
  const day = dayForStop(selectedTarget.value); const parent = selectedStop.value; if (!day || !parent) { error.value = '无法确定天气对应日期'; return }
  weatherLoading.value = true; error.value = ''
  const childID = selectedSubStop.value?.id || ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/days/' + encodeURIComponent(day.id) + '/stops/' + encodeURIComponent(selectedTarget.value.id) + '/weather', { method: 'POST', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + selected.value.revision }, body: JSON.stringify({ provider: defaultWeatherProvider.value || 'auto', local_date: day.date }) })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '天气查询失败')
    applyTripPayload(payload); selectedStopId.value = parent.id; selectedSubStopId.value = childID
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '天气查询失败' } finally { weatherLoading.value = false }
}
function closeDetail() {
  if (selectedSubStopId.value) {
    navigateBackFromSubStop()
  } else if (selectedStopId.value) {
    navigateBackFromStop()
  } else if (selected.value) {
    selectedStopId.value = ''
    selectedSubStopId.value = ''
    syncNavigationURL('replace')
    void renderMap()
  } else {
    navigateBackToList()
  }
}
function findPlanningPoint(id: string): Stop | SubStop | null {
  if (!tripDocument.value) return null
  for (const day of tripDocument.value.days) for (const stop of day.stops || []) {
    if (stop.id === id) return stop
    const child = stop.children?.find(item => item.id === id)
    if (child) return child
  }
  return null
}

function parentForStop(stop: Stop | SubStop, day: Day | null = dayForStop(stop)) {
  if (!day) return null
  return day.stops.find(parent => parent.id === stop.id) || day.stops.find(parent => parent.children?.some(child => child.id === stop.id)) || null
}
function isChildStop(stop: Stop | SubStop) {
  const parent = parentForStop(stop)
  return Boolean(parent && parent.id !== stop.id)
}
function selectPlanningPointFromList(stop: Stop | SubStop) {
  const day = dayForStop(stop)
  const dayIndex = day && tripDocument.value ? tripDocument.value.days.findIndex(item => item.id === day.id) : -1
  if (selectedDay.value !== 'all' && dayIndex >= 0) selectedDay.value = dayIndex + 1
  selectStop(stop)
}



function toggleReorderMode() {
  if (readOnlyView.value) return
  reorderMode.value = !reorderMode.value
  reorderMessage.value = reorderMode.value ? '点击规划点右侧的上移或下移按钮调整顺序。' : ''
}
type PlanningPointMoveTarget = { day: Day; sequence: number }

function planningPointNeighbors(stop: Stop) {
  const days = tripDocument.value?.days || []
  const day = dayForStop(stop)
  const dayIndex = day ? days.findIndex(item => item.id === day.id) : -1
  if (!day || dayIndex < 0) return { day: null, index: -1, previous: null as PlanningPointMoveTarget | null, next: null as PlanningPointMoveTarget | null }
  const stops = orderedStops(day.stops || [])
  const index = stops.findIndex(item => item.id === stop.id)
  if (index < 0) return { day, index, previous: null as PlanningPointMoveTarget | null, next: null as PlanningPointMoveTarget | null }
  const previousDay = days[dayIndex - 1]
  const nextDay = days[dayIndex + 1]
  const previousStops = orderedStops(previousDay?.stops || [])
  return {
    day,
    index,
    previous: index > 0 ? { day, sequence: index } : previousDay ? { day: previousDay, sequence: previousStops.length + 1 } : null,
    next: index < stops.length - 1 ? { day, sequence: index + 2 } : nextDay ? { day: nextDay, sequence: 1 } : null,
  }
}

function canMovePlanningPoint(stop: Stop, direction: -1 | 1) {
  const neighbors = planningPointNeighbors(stop)
  return Boolean(direction < 0 ? neighbors.previous : neighbors.next)
}

async function movePlanningPoint(stop: Stop, direction: -1 | 1) {
  if (readOnlyView.value || actionLoading.value) return
  const neighbors = planningPointNeighbors(stop)
  const target = direction < 0 ? neighbors.previous : neighbors.next
  if (!neighbors.day || !target) return
  if (target.day.id !== neighbors.day.id) {
    await movePlanningPointToDay(stop, target)
    return
  }
  await reorderPlanningPointTo(stop, target.sequence)
}

async function movePlanningPointToDay(stop: Stop, target: PlanningPointMoveTarget) {
  if (readOnlyView.value || !selected.value) return
  const sourceDay = dayForStop(stop)
  const targetDayIndex = tripDocument.value?.days.findIndex(day => day.id === target.day.id) ?? -1
  if (!sourceDay || targetDayIndex < 0) return
  const revision = selected.value.revision
  actionLoading.value = true; error.value = ''; reorderMessage.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/days/' + encodeURIComponent(sourceDay.id) + '/stops/' + encodeURIComponent(stop.id) + '/move', { method: 'POST', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + revision, 'Prefer': 'return=delta' }, body: JSON.stringify({ target_day_id: target.day.id, target_sequence: target.sequence }) })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; updated_at?: string; error?: { message?: string } }
    if (!response.ok) {
      if (response.status === 409 && selected.value) { await loadDetail(selected.value); throw new Error('行程已被其他操作更新，请重新选择后再排序') }
      throw new Error(payload.error?.message || '调整规划点日期失败')
    }
    applyTripPayload(payload)
    if (selectedDay.value !== 'all') selectedDay.value = targetDayIndex + 1
    reorderMessage.value = '规划点已移动到 D' + (targetDayIndex + 1) + '，路线已清除，请点击“生成路线”重新规划'
    syncNavigationURL('replace')
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '调整规划点日期失败' } finally { actionLoading.value = false }
}
async function reorderPlanningPointTo(stop: Stop | SubStop, targetSequence: number) {
  if (readOnlyView.value || !selected.value) return
  const day = dayForStop(stop); const parent = parentForStop(stop, day); if (!day || !parent) return
  const child = isChildStop(stop); const stopID = stop.id; const revision = selected.value.revision
  actionLoading.value = true; error.value = ''; reorderMessage.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/days/' + encodeURIComponent(day.id) + '/stops/' + encodeURIComponent(stopID) + '/move', { method: 'POST', headers: { 'Content-Type': 'application/json', 'If-Match': 'revision-' + revision, 'Prefer': 'return=delta' }, body: JSON.stringify({ target_sequence: targetSequence }) })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; error?: { message?: string } }
    if (!response.ok) {
      if (response.status === 409 && selected.value) { await loadDetail(selected.value); throw new Error('行程已被其他操作更新，请重新选择后再排序') }
      throw new Error(payload.error?.message || '调整规划点顺序失败')
    }
    applyTripPayload(payload)
    reorderMessage.value = child ? '子规划点顺序已更新' : '规划点顺序已更新，路线已清除，请点击“生成路线”重新规划'
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '调整规划点顺序失败' } finally { actionLoading.value = false }
}
async function deletePlanningPoint(stop: Stop | SubStop) {
  if (readOnlyView.value || !selected.value) return
  const day = dayForStop(stop)
  if (!day) { error.value = '无法确定规划点所属日期'; return }
  const isChild = isChildStop(stop)
  const label = isChild ? '子规划点' : '规划点'
  if (!window.confirm('确认删除“' + stop.title + '”这个' + label + '吗？')) return
  const parent = isChild ? parentForStop(stop) : null
  const wasSelectedStop = selectedStopId.value === stop.id
  const wasSelectedSubStop = selectedSubStopId.value === stop.id
  actionLoading.value = true
  error.value = ''
  try {
    const response = await apiFetch('/api/v1/trips/' + encodeURIComponent(selected.value.id) + '/days/' + encodeURIComponent(day.id) + '/stops/' + encodeURIComponent(stop.id), {
      method: 'DELETE',
      headers: { 'If-Match': 'revision-' + selected.value.revision, 'Prefer': 'return=delta' }
    })
    const payload = await response.json() as { document?: TripDocument; revision?: number; stops?: number; days?: number; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '删除规划点失败')
    applyTripPayload(payload)
    if (isChild) {
      if (wasSelectedSubStop && parent) {
        selectedStopId.value = parent.id
        selectedSubStopId.value = ''
        syncNavigationURL('replace')
      }
    } else {
      if (wasSelectedStop) {
        selectedStopId.value = ''
        selectedSubStopId.value = ''
        detailMoreOpen.value = false
        descriptionEditing.value = false
        descriptionFullscreen.value = false
        descriptionDraft.value = ''
        syncNavigationURL('replace')
      }
    }
    if (isMobileViewport() && (wasSelectedStop || wasSelectedSubStop)) {
      setSheetBreakpoint('half', 'replace')
    }
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '删除规划点失败'
  } finally {
    actionLoading.value = false
  }
}
async function openSettings() {
  if (!ownerWorkspace.value || !isAdmin.value) return
  settingsOpen.value = true
  try {
    const response = await apiFetch('/api/v1/settings')
    if (!response.ok) throw new Error('无法读取设置')
    settingsData.value = await response.json() as KeySettings
    if (settingsData.value.map?.default_provider === 'baidu' || settingsData.value.map?.default_provider === 'amap') defaultMapProvider.value = settingsData.value.map.default_provider
    poiProviderPriority.value = settingsData.value.poi?.provider_priority === 'baidu' ? 'baidu' : 'amap'
    localDirectoryCount.value = settingsData.value.poi?.local_directory_count || 0
    baiduBrowserKeyInput.value = ''
    baiduServerKeyInput.value = ''
    amapJSKeyInput.value = ''
    amapServerKeyInput.value = ''
    amapSecurityJSCodeInput.value = ''
    photosRootDirInput.value = settingsData.value.photos?.root_dir || photoStatus.value?.root_dir || ''
    photoMatchMissingGPS.value = settingsData.value.photos?.match_missing_gps === true
    photoMatchWindowMinutes.value = ['15', '30', '60', '120'].includes(String(settingsData.value.photos?.match_window_minutes || 30)) ? String(settingsData.value.photos?.match_window_minutes || 30) : '30'
    photoMatchAcrossDevices.value = settingsData.value.photos?.match_across_devices === true
    if (settingsData.value.weather?.default_provider) {
      defaultWeatherProvider.value = settingsData.value.weather.default_provider
    } else {
      defaultWeatherProvider.value = 'auto'
    }
    qweatherKeyInput.value = ''
    qweatherHostInput.value = settingsData.value.weather?.qweather?.host || ''
    caiyunTokenInput.value = ''
  } catch (cause) { settingsMessage.value = cause instanceof Error ? cause.message : '无法读取设置' }
}

async function saveDefaultWeatherProvider() {
  settingsSaving.value = true
  try {
    const response = await apiFetch('/api/v1/settings/weather', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ default_provider: defaultWeatherProvider.value })
    })
    const payload = await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '保存默认天气失败')
    await openSettings()
    settingsMessage.value = '默认天气服务商已保存'
  } catch (cause) {
    settingsMessage.value = cause instanceof Error ? cause.message : '保存默认天气失败'
  } finally {
    settingsSaving.value = false
  }
}

async function saveQWeatherSettings() {
  settingsSaving.value = true
  try {
    const body: Record<string, string> = {}
    if (qweatherKeyInput.value.trim() !== '') {
      body.qweather_key = qweatherKeyInput.value.trim()
    }
    if (qweatherHostInput.value.trim() !== '') {
      body.qweather_host = qweatherHostInput.value.trim()
    }
    const response = await apiFetch('/api/v1/settings/weather', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    const payload = await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '保存和风天气设置失败')
    await openSettings()
    settingsMessage.value = '和风天气设置已保存到数据库'
  } catch (cause) {
    settingsMessage.value = cause instanceof Error ? cause.message : '保存和风天气设置失败'
  } finally {
    settingsSaving.value = false
  }
}

async function clearQWeatherKey() {
  settingsSaving.value = true
  try {
    const response = await apiFetch('/api/v1/settings/weather', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ qweather_key: '' })
    })
    const payload = await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '清除和风天气 Key 失败')
    await openSettings()
    settingsMessage.value = '和风天气 Key 已清除'
  } catch (cause) {
    settingsMessage.value = cause instanceof Error ? cause.message : '清除和风天气 Key 失败'
  } finally {
    settingsSaving.value = false
  }
}
async function saveCaiyunToken() {
  settingsSaving.value = true
  try {
    const response = await apiFetch('/api/v1/settings/weather', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ caiyun_token: caiyunTokenInput.value.trim() })
    })
    const payload = await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '保存彩云 Token 失败')
    await openSettings()
    settingsMessage.value = '彩云 Token 已保存到数据库'
  } catch (cause) {
    settingsMessage.value = cause instanceof Error ? cause.message : '保存彩云 Token 失败'
  } finally {
    settingsSaving.value = false
  }
}

async function clearCaiyunToken() {
  settingsSaving.value = true
  try {
    const response = await apiFetch('/api/v1/settings/weather', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ caiyun_token: '' })
    })
    const payload = await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '清除彩云 Token 失败')
    await openSettings()
    settingsMessage.value = '彩云天气 Token 已清除'
  } catch (cause) {
    settingsMessage.value = cause instanceof Error ? cause.message : '清除彩云 Token 失败'
  } finally {
    settingsSaving.value = false
  }
}

async function savePhotosRootDir() {
  settingsSaving.value = true
  try {
    const response = await apiFetch('/api/v1/settings/photos', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        root_dir: photosRootDirInput.value.trim(),
        match_missing_gps: photoMatchMissingGPS.value,
        match_window_minutes: Number(photoMatchWindowMinutes.value),
        match_across_devices: photoMatchAcrossDevices.value
      })
    })
    const payload = await response.json() as { root_dir?: string; enabled?: boolean; match_missing_gps?: boolean; match_window_minutes?: number; match_across_devices?: boolean; scan_triggered?: boolean; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '保存照片设置失败')
    photoMatchMissingGPS.value = payload.match_missing_gps === true
    photoMatchWindowMinutes.value = String(payload.match_window_minutes || 30)
    photoMatchAcrossDevices.value = payload.match_across_devices === true
    await loadPhotoStatus()
    if (photoStatus.value?.enabled) {
      await loadAtlasPhotos()
      if (tripView.value === 'atlas') renderAtlasPhotoMarkers()
      else renderTripPhotoMarkers()
    }
    settingsMessage.value = payload.scan_triggered ? '照片设置已保存；扫描目录正在后台更新' : '照片匹配设置已保存并立即生效'
  } catch (cause) {
    settingsMessage.value = cause instanceof Error ? cause.message : '保存照片设置失败'
  } finally {
    settingsSaving.value = false
  }
}

async function saveDefaultMapProvider() {
  settingsSaving.value = true
  try {
    const response = await apiFetch('/api/v1/settings/map', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ default_provider: defaultMapProvider.value }) })
    const payload = await response.json() as { default_provider?: 'baidu' | 'amap'; error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '保存默认地图失败')
    const provider = payload.default_provider === 'amap' ? 'amap' : 'baidu'
    defaultMapProvider.value = provider
    if (settingsData.value) settingsData.value = { ...settingsData.value, map: { ...settingsData.value.map, default_provider: provider } }
    if (capabilities.value) capabilities.value = { ...capabilities.value, default_map_provider: provider }
    if (!tripDocument.value?.map?.preferred_provider) {
      const changed = selectedMapProvider.value !== provider
      selectedMapProvider.value = provider
      planningProvider.value = provider
      localStorage.setItem('journeyin.mapProvider', provider)
      localStorage.setItem('journeyin.planningProvider', provider)
      if (changed) {
        resetMapSDK()
        await nextTick()
        await renderMap()
      }
    }
    settingsMessage.value = '默认地图已保存：' + (provider === 'amap' ? '高德地图' : '百度地图')
  } catch (cause) { settingsMessage.value = cause instanceof Error ? cause.message : '保存默认地图失败' } finally { settingsSaving.value = false }
}

async function savePOIPreferences() {
  try {
    const response = await apiFetch('/api/v1/settings/poi', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ provider_priority: poiProviderPriority.value }) })
    const payload = await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '保存地点检索优先级失败')
    settingsMessage.value = '地点检索优先级已保存：' + (poiProviderPriority.value === 'amap' ? '高德优先' : '百度优先')
  } catch (cause) { settingsMessage.value = cause instanceof Error ? cause.message : '保存地点检索优先级失败' }
}
async function clearLocalDirectory() {
  if (!window.confirm('确认清除本地地点检索记录吗？已保存到 Trip 的规划点不会被删除。')) return
  try {
    const response = await apiFetch('/api/v1/settings/place-directory', { method: 'DELETE' })
    const payload = await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '清除本地地点记录失败')
    localDirectoryCount.value = 0; settingsMessage.value = '本地地点检索记录已清除；Trip 中已保存的规划点不受影响。'
  } catch (cause) { settingsMessage.value = cause instanceof Error ? cause.message : '清除本地地点记录失败' }
}
async function saveMapKeys() {
  settingsSaving.value = true
  try {
    const body: Record<string, string> = {}
    if (baiduBrowserKeyInput.value.trim()) body.baidu_browser_key = baiduBrowserKeyInput.value.trim()
    if (baiduServerKeyInput.value.trim()) body.baidu_server_key = baiduServerKeyInput.value.trim()
    if (amapJSKeyInput.value.trim()) body.amap_js_key = amapJSKeyInput.value.trim()
    if (amapServerKeyInput.value.trim()) body.amap_server_key = amapServerKeyInput.value.trim()
    if (amapSecurityJSCodeInput.value.trim()) body.amap_security_js_code = amapSecurityJSCodeInput.value.trim()
    if (!Object.keys(body).length) { settingsMessage.value = '未填写新的 Key，现有配置保持不变。'; return }
    const response = await apiFetch('/api/v1/settings/map-keys', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
    const payload = await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '保存地图 Key 失败')
    settingsMessage.value = '地图 Key 已保存到 SQLite；浏览器端 Key 已立即生效。'
    baiduServerKeyInput.value = ''; amapJSKeyInput.value = ''; amapServerKeyInput.value = ''; amapSecurityJSCodeInput.value = ''
    await loadTrips(); await openSettings()
  } catch (cause) { settingsMessage.value = cause instanceof Error ? cause.message : '保存地图 Key 失败' } finally { settingsSaving.value = false }
}
async function login() {
  if (!loginUsername.value.trim() || !loginPassword.value) { loginMessage.value = '请输入账号和密码'; return }
  loginLoading.value = true; loginMessage.value = ''
  try {
    const response = await fetch('/api/v1/auth/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, credentials: 'same-origin', body: JSON.stringify({ username: loginUsername.value, password: loginPassword.value }) })
    const payload = await response.json() as { error?: { message?: string } }
    if (!response.ok) throw new Error(payload.error?.message || '登录失败')
    authTokenInput.value = ''; localStorage.removeItem('journeyin.apiToken')
    authOpen.value = false; loginPassword.value = ''; loginMessage.value = ''; settingsMessage.value = '登录成功'; await loadCurrentUser(); await loadTrips()
  } catch (cause) { loginMessage.value = cause instanceof Error ? cause.message : '登录失败' } finally { loginLoading.value = false }
}
function saveAuth() { authTokenInput.value = authTokenInput.value.trim(); if (authTokenInput.value) localStorage.setItem('journeyin.apiToken', authTokenInput.value); else localStorage.removeItem('journeyin.apiToken'); authOpen.value = false; settingsMessage.value = '兼容 API Token 已保存'; void loadCurrentUser().then(() => loadTrips())
  void loadRadarSummary() }
async function logout() { authTokenInput.value = ''; localStorage.removeItem('journeyin.apiToken'); await fetch('/api/v1/auth/logout', { method: 'POST', credentials: 'same-origin' }).catch(() => undefined); currentUser.value = null; authOpen.value = false; settingsMessage.value = '已退出登录'; await loadCurrentUser(); await loadTrips() }
function applyTheme() {
  const actual = theme.value === 'system' ? (window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light') : theme.value
  const root = document.documentElement
  root.dataset.theme = actual
  root.dataset.lightPalette = lightPalette.value
  root.dataset.darkPalette = darkPalette.value
  localStorage.setItem('journeyin.theme', theme.value)
  localStorage.setItem('journeyin.lightPalette', lightPalette.value)
  localStorage.setItem('journeyin.darkPalette', darkPalette.value)
}
function setTheme(value: Theme) { theme.value = value; applyTheme() }
function setLightPalette(value: LightPalette) { lightPalette.value = value; applyTheme() }
function setDarkPalette(value: DarkPalette) { darkPalette.value = value; applyTheme() }
function systemThemeChanged() { if (theme.value === 'system') applyTheme() }

type BackLayerDefinition = { key: string; active: () => boolean; close: () => void }

function closeRadarMonitorDetail() {
  const view = travelRadarViewRef.value
  if (typeof view?.returnToList === 'function') {
    void view.returnToList()
    return
  }
  selectedRadarMonitorID.value = ''
  selectedRadarEvaluation.value = null
}

// 定义顺序用于同一时刻变化时的稳定排序；实际层级顺序按打开先后动态维护。
const backLayerDefs: BackLayerDefinition[] = [
  { key: 'substop-local', active: () => (readOnlyView.value || collaborationMode) && Boolean(selectedSubStopId.value), close: navigateBackFromSubStop },
  { key: 'stop-local', active: () => (readOnlyView.value || collaborationMode) && Boolean(selectedStopId.value), close: navigateBackFromStop },
  { key: 'history-view', active: () => Boolean(historyView.value), close: () => { void exitTripHistory() } },
  { key: 'radar-monitor', active: () => tripView.value === 'radar' && Boolean(selectedRadarMonitorID.value), close: closeRadarMonitorDetail },
  { key: 'trip-menu', active: () => Boolean(tripMenuID.value), close: () => { tripMenuID.value = '' } },
  { key: 'mobile-map-tools', active: () => mobileMapToolsOpen.value, close: () => { mobileMapToolsOpen.value = false } },
  { key: 'detail-more', active: () => detailMoreOpen.value, close: () => { detailMoreOpen.value = false } },
  { key: 'reorder-mode', active: () => reorderMode.value, close: () => { reorderMode.value = false; reorderMessage.value = '' } },
  { key: 'stop-date-edit', active: () => stopDateEditing.value, close: cancelEditStopDate },
  { key: 'daily-content-edit', active: () => Boolean(dailyContentEditingDayID.value), close: cancelEditDailyContent },
  { key: 'description-edit', active: () => descriptionEditing.value, close: cancelEditDescription },
  { key: 'description-fullscreen', active: () => descriptionFullscreen.value && descriptionEditing.value, close: closeDescriptionFullscreen },
  { key: 'trip-description-edit', active: () => tripDescriptionEditing.value, close: cancelEditTripDescription },
  { key: 'trip-description-fullscreen', active: () => tripDescriptionFullscreen.value && tripDescriptionEditing.value, close: closeTripDescriptionFullscreen },
  { key: 'search-panel', active: () => panelMode.value === 'search', close: closeJourneySearch },
  { key: 'map-pick-mode', active: () => mapPickMode.value, close: cancelMapPick },
  { key: 'map-pick', active: () => mapPickOpen.value, close: cancelMapPick },
  { key: 'point-editor', active: () => pointEditorOpen.value, close: cancelEditPoint },
  { key: 'trip-details-edit', active: () => tripDetailsEditing.value, close: cancelEditTripDetails },
  { key: 'history-modal', active: () => historyOpen.value, close: () => { historyOpen.value = false } },
  { key: 'photo-drawer', active: () => Boolean(selectedPhotoCluster.value), close: () => { selectedPhotoCluster.value = null } },
  { key: 'photo-preview', active: () => Boolean(previewPhoto.value), close: () => closePhotoPreview() },
  { key: 'weather-detail', active: () => Boolean(weatherDetailTarget.value), close: closeWeatherDetail },
  { key: 'share-transfer', active: () => shareTransferDialogOpen.value, close: () => { shareTransferDialogOpen.value = false } },
  { key: 'share-bundle', active: () => shareBundleDialogOpen.value, close: () => { shareBundleDialogOpen.value = false } },
  { key: 'share-import', active: () => shareImportDialogOpen.value, close: () => { shareImportDialogOpen.value = false } },
  { key: 'share-modal', active: () => shareModalOpen.value, close: () => { shareModalOpen.value = false } },
  { key: 'poster', active: () => posterModalOpen.value, close: () => { posterModalOpen.value = false } },
  { key: 'animation', active: () => animationModalOpen.value, close: () => { animationModalOpen.value = false } },
  { key: 'monitor-edit', active: () => monitorEditModalOpen.value, close: () => { monitorEditModalOpen.value = false } },
  { key: 'settings', active: () => settingsOpen.value, close: () => { settingsOpen.value = false } },
  { key: 'managed-user-form', active: () => managedUserFormOpen.value, close: resetManagedUserForm },
  { key: 'token-dialog', active: () => Boolean(tokenUserID.value), close: closeUserTokenDialog },
  { key: 'new-trip', active: () => newTripOpen.value, close: () => { newTripOpen.value = false } },
  { key: 'auth', active: () => authOpen.value, close: () => { authOpen.value = false } },
]

const backLayerSnapshot = computed(() => backLayerDefs.map(layer => layer.active() ? '1' : '0').join(''))

function closeTopBackLayerFromHistory() {
  const key = backLayerStack[backLayerStack.length - 1]
  if (!key) return false
  const definition = backLayerDefs.find(layer => layer.key === key)
  if (!definition) return false
  guardReconcileSuppressed = true
  try {
    definition.close()
  } finally {
    guardReconcileSuppressed = false
  }
  return true
}

watch(backLayerSnapshot, (now, previous = '') => {
  for (let index = 0; index < backLayerDefs.length; index += 1) {
    const key = backLayerDefs[index].key
    const active = now[index] === '1'
    const wasActive = previous[index] === '1'
    if (!active && wasActive) {
      const stackIndex = backLayerStack.indexOf(key)
      if (stackIndex >= 0) backLayerStack.splice(stackIndex, 1)
    } else if (active && !wasActive) {
      const stackIndex = backLayerStack.indexOf(key)
      if (stackIndex >= 0) backLayerStack.splice(stackIndex, 1)
      backLayerStack.push(key)
    }
  }
  scheduleOverlayHistoryGuardReconcile()
}, { flush: 'sync' })

watch(selectedDay, () => { void renderMap() })
watch(tripDocument, () => { void renderMap({ preserveView: true }) }, { deep: true })
watch([sheetBreakpoint, tripView, selectedStopId, selectedSubStopId], () => {
  void nextTick(() => updateDynamicSheetPeekHeight())
})
onMounted(() => {
  if (prototypeMode) return
  ensureNavigationHistory()
  window.addEventListener('popstate', handleNavigationPopState)
  window.addEventListener('keydown', handleGlobalKeyDown)
  window.addEventListener('resize', handleViewportResize)
  window.addEventListener('resize', updateDynamicSheetPeekHeight)
  window.addEventListener('pointerdown', handleTouchPointerDown, true)
  window.addEventListener('pointermove', handleTouchPointerMove, true)
  window.addEventListener('pointerup', finishTouchPointer, true)
  window.addEventListener('pointercancel', finishTouchPointer, true)
  applyTheme(); mediaQuery = window.matchMedia('(prefers-color-scheme: dark)'); mediaQuery.addEventListener?.('change', systemThemeChanged); if (shareMode) void loadSharedTrip(); else if (collaborationMode) void loadCollaborativeTrip(); else void loadCurrentUser().then(() => loadTrips())
  updateDynamicSheetPeekHeight()
})
onUnmounted(() => {
  clearWeatherLabelExpiryTimer()
  mediaQuery?.removeEventListener?.('change', systemThemeChanged)
  window.removeEventListener('popstate', handleNavigationPopState)
  window.removeEventListener('keydown', handleGlobalKeyDown)
  window.removeEventListener('resize', handleViewportResize)
  window.removeEventListener('resize', updateDynamicSheetPeekHeight)
  window.removeEventListener('pointerdown', handleTouchPointerDown, true)
  window.removeEventListener('pointermove', handleTouchPointerMove, true)
  window.removeEventListener('pointerup', finishTouchPointer, true)
  window.removeEventListener('pointercancel', finishTouchPointer, true)
  touchGesture = null
  document.documentElement.classList.remove('journey-touch-gesture')
  sheetDragCleanup?.()
  if (sheetDragReleaseTimer !== null) { window.clearTimeout(sheetDragReleaseTimer); sheetDragReleaseTimer = null }
  sheetDragActive.value = false
  sheetDragHeight.value = null
})
</script>

<template>
  <PrototypePreview v-if="prototypeMode" />
  <IonApp v-else>
    <div class="journey-page redesign-page">
      <div class="redesign-content">
        <main class="journey-redesign" :class="{ 'is-list-view': tripView === 'list', 'is-detail-view': tripView === 'detail', 'is-atlas-view': tripView === 'atlas', 'has-stop-selection': Boolean(selectedStop), 'is-shared-view': shareMode || collaborationMode, 'is-history-view': Boolean(historyView) }">
          <input ref="fileInput" class="visually-hidden" type="file" accept="application/json,.json" aria-hidden="true" tabindex="-1" @change="importTrip" />
          <aside class="journey-rail" aria-label="JourneyIn 主导航">
            <button v-if="ownerWorkspace" class="rail-brand" type="button" aria-label="返回行程列表" @click="navigateToList()"><BrandLogo :size="38" variant="mark" shape="squircle" class="rail-brand-mark-logo" /><span class="rail-brand-name">JourneyIn</span></button>
            <nav class="rail-nav" aria-label="工作区">
              <button v-if="ownerWorkspace" class="rail-nav-item" :class="{ selected: tripView === 'list' }" type="button" @click="navigateToList()"><IonIcon :icon="menuOutline" /><span>行程</span></button>
              <button v-if="ownerWorkspace" class="rail-nav-item" :class="{ selected: tripView === 'atlas' }" type="button" @click="navigateToAtlas()"><IonIcon :icon="footstepsOutline" /><span>足迹</span></button>
              <button v-if="ownerWorkspace" class="rail-nav-item" :class="{ selected: tripView === 'radar' }" type="button" @click="navigateToRadar()"><IonIcon :icon="radioOutline" /><span>雷达</span><em v-if="radarSummary?.recommended_count" class="rail-badge">{{ radarSummary.recommended_count }}</em></button>
            </nav>
            <div class="rail-spacer"></div>
            <a v-if="ownerWorkspace" class="rail-nav-item rail-link" :href="GITHUB_URL" target="_blank" rel="noopener noreferrer"><IonIcon :icon="linkOutline" /><span>项目</span></a>
            <button v-if="ownerWorkspace && isAdmin" class="rail-nav-item" type="button" @click="openSettings()"><IonIcon :icon="settingsOutline" /><span>设置</span></button><button v-if="ownerWorkspace && currentUser && !isAdmin" class="rail-nav-item" type="button" @click="logout"><IonIcon :icon="logInOutline" /><span>退出</span></button>
          </aside>



          <section v-if="tripView === 'list' && ownerWorkspace" class="trip-list-view" aria-labelledby="trip-list-title">
            <div ref="tripListScroll" class="trip-list-scroll" tabindex="0" role="region" aria-label="行程列表" @pointerdown="focusTripListScroll">
            <header class="list-page-header">
              <div>
                <p class="eyebrow">JOURNEYIN WORKSPACE</p>
                <h1 id="trip-list-title">你的行程</h1>
                <p class="list-page-subtitle">把下一段旅程放在地图上</p>
              </div>
              <div class="list-page-actions">
                <button v-if="canCreateTrips || canShareBundles" class="secondary-action" type="button" @click="shareTransferDialogOpen = true"><IonIcon :icon="linkOutline" /> 导入与分享</button>
                <button v-if="canCreateTrips" class="primary-action" type="button" @click="newTripOpen = true"><IonIcon :icon="addOutline" /> 新建行程</button>
              </div>
            </header>

            <!-- 移动端主功能快捷入口卡片 (足迹漫游与时机雷达) -->
            <nav class="mobile-feature-cards" aria-label="全景与监控">
              <button type="button" class="feature-launch-card feature-atlas" @click="navigateToAtlas">
                <div class="feature-card-icon-wrap">
                  <IonIcon :icon="footstepsOutline" />
                </div>
                <div class="feature-card-main">
                  <div class="feature-card-title-row">
                    <strong>足迹漫游</strong>
                    <span class="feature-tag">全景</span>
                  </div>
                  <p class="feature-card-desc">汇总全部行程轨迹与图集</p>
                </div>
                <span class="feature-card-chevron" aria-hidden="true">›</span>
              </button>

              <button type="button" class="feature-launch-card feature-radar" @click="navigateToRadar">
                <div class="feature-card-icon-wrap">
                  <IonIcon :icon="radioOutline" />
                  <em v-if="radarSummary?.recommended_count" class="feature-radar-badge">{{ radarSummary.recommended_count }}</em>
                </div>
                <div class="feature-card-main">
                  <div class="feature-card-title-row">
                    <strong>时机雷达</strong>
                    <span v-if="radarSummary?.recommended_count" class="feature-tag highlight">{{ radarSummary.recommended_count }}个推荐</span>
                    <span v-else class="feature-tag">监控</span>
                  </div>
                  <p class="feature-card-desc">{{ radarSummary?.recommended_count ? (radarSummary.top_place_name ? radarSummary.top_place_name + '迎来良机' : '迎来绝佳出行时机') : '心愿景点最佳出行时机' }}</p>
                </div>
                <span class="feature-card-chevron" aria-hidden="true">›</span>
              </button>
            </nav>

            <!-- 首页时机推荐横幅 (大屏独立成行，不与标题和操作按钮争抢同一行) -->
            <div v-if="radarSummary?.top_opportunity && radarSummary.recommended_count > 0" class="home-radar-banner" @click="navigateToRadar">
              <div class="banner-badge">
                <svg width="12" height="12" viewBox="0 0 24 24" fill="currentColor"><path d="M12 23c-4.97 0-9-4.03-9-9 0-3.64 2.2-6.77 5.38-8.11C8.75 8.13 9 10.45 9 11.5c0 1.25.54 2.39 1.41 3.17.65.59 1.48.97 2.39 1.07.72.08 1.45-.11 2.05-.51.87-.58 1.4-1.57 1.4-2.64 0-1.22-.39-2.35-1.07-3.29C17.2 11.08 19 13.56 19 16.5c0 3.59-2.91 6.5-6.5 6.5h-.5z"/></svg>
                <span>旅行雷达良机</span>
              </div>
              <div class="banner-body">
                <strong>{{ radarSummary.top_place_name }}</strong>
                <span>{{ radarSummary.top_opportunity.details?.summary || '近期迎来绝佳游玩窗口' }}</span>
              </div>
            </div>

            <section class="list-summary-bar" aria-label="行程筛选">
              <span>全部行程 <strong>{{ trips.length }}</strong></span>
              <div class="list-summary-controls"><span class="list-summary-note">{{ loading ? '正在同步…' : tripSortMode === 'date' ? '按行程开始日期排序' : '按最后修改时间排序' }}</span><label class="list-sort-control"><span>排序</span><UiSelect v-model="tripSortMode" aria-label="行程列表排序方式" :options="tripSortOptions" /></label></div>
            </section>

            <div v-if="error" class="inline-error"><IonIcon :icon="cloudOfflineOutline" /><span>{{ error }}</span><button type="button" aria-label="关闭错误" @click="error = ''">×</button></div>
            <div v-if="loading" class="list-loading"><span class="loading-dot"></span><span>正在加载行程…</span></div>
            <div v-else-if="!trips.length" class="list-empty-state"><div class="empty-mark"><IonIcon :icon="mapOutline" /></div><h2>还没有旅行规划</h2><p>创建一条行程，开始把地点和路线整理到地图上。</p><div class="empty-actions"><button v-if="canCreateTrips" class="primary-action" type="button" @click="newTripOpen = true"><IonIcon :icon="addOutline" /> 新建规划</button><button v-if="canCreateTrips" class="secondary-action" type="button" @click="shareTransferDialogOpen = true">导入与分享</button></div></div>
            <div v-else class="trip-list-grid">
              <article v-for="(trip, index) in sortedTrips" :key="trip.id" class="trip-list-card" :class="{ active: selected?.id === trip.id }">
                <button class="trip-card-main" type="button" @click="selectTrip(trip)">
                  <span class="trip-card-visual" :class="'trip-card-visual-' + (index % 4)" aria-hidden="true"><span>{{ trip.title.slice(0, 2) }}</span></span>
                  <span class="trip-card-copy"><strong>{{ trip.title }}</strong><span>{{ formatDateRange(trip.start_date, trip.end_date) }}</span><small>
                    {{ trip.days ?? '—' }} 天 · {{ trip.stops ?? '—' }} 个规划点 · revision {{ trip.revision }}
                    <span v-if="trip.show_in_atlas !== false" class="trip-atlas-tag" title="已汇聚在足迹漫游地图"><IonIcon :icon="footstepsOutline" /><span>足迹</span></span>
                  </small><small v-if="trip.updated_at" class="trip-card-updated">最后修改 {{ formatDateTime(trip.updated_at) }}</small></span>
                  <span class="trip-card-arrow">›</span>
                </button>
                <button class="trip-card-menu-button" type="button" :aria-expanded="tripMenuID === trip.id" :aria-label="'打开 ' + trip.title + ' 更多操作'" @click.stop="toggleTripMenu(trip.id)">⋯</button>
                <div v-if="tripMenuID === trip.id" class="trip-card-menu" role="menu"><button type="button" role="menuitem" @click="openPosterForTrip(trip)"><IonIcon :icon="imageOutline" /> 分享行程海报</button><button type="button" role="menuitem" @click="openAnimationForTrip(trip)"><span aria-hidden="true">▶</span> 行程路线动画</button><button v-if="trip.can_edit || isAdmin" type="button" role="menuitem" @click="toggleTripAtlasFromList(trip)"><IonIcon :icon="footstepsOutline" /> {{ trip.show_in_atlas === false ? '加入足迹漫游' : '从足迹中隐藏' }}</button><button v-if="trip.can_edit || isAdmin" type="button" role="menuitem" @click="editTripDetailsFromList(trip)"><IonIcon :icon="createOutline" /> 编辑行程信息</button><button type="button" role="menuitem" @click="openTripHistoryFromList(trip)"><span aria-hidden="true">↶</span> 版本历史</button><button v-if="trip.can_edit || isAdmin" type="button" role="menuitem" class="danger-menu-item" @click="tripMenuID = ''; deleteTrip(trip)"><IonIcon :icon="closeOutline" /> 删除行程</button></div>
              </article>
            </div>
            </div>
          </section>

          <!-- 足迹漫游 (Atlas) 汇总全景视图 -->
          <section
            v-else-if="tripView === 'atlas'"
            class="journey-workspace atlas-workspace"
            :class="'sheet-' + sheetBreakpoint"
            :style="{
              '--scale-width': (mapScale?.width ?? 50) + 'px',
              '--map-logo-width': selectedMapProvider === 'amap' ? '92px' : '76px'
            }"
            aria-label="足迹漫游工作区"
          >
            <div class="map-canvas redesign-map-canvas">
              <div v-if="keyConfigured && !mapError" :key="selectedMapProvider + '_atlas'" ref="mapContainer" id="map"></div>

              <!-- 跨 Provider 比例尺胶囊 -->
              <div v-if="mapReady && mapScale" class="journey-map-scale-chip" :class="['map-type-' + mapType]" aria-label="地图比例尺">
                <span class="scale-bar-line" :style="{ width: mapScale.width + 'px' }"></span>
                <span class="scale-bar-label">{{ mapScale.label }}</span>
              </div>

              <!-- 足迹漫游微动效加载层 -->
              <MapLoadingState
                v-if="atlasLoading || (keyConfigured && !mapError && !mapReady && !mapWarning)"
                title="正在绘制足迹漫游…"
                subtitle="正在汇总历史行程路线与地标网络"
                :hint="atlasLoading ? '汇总行程数据中' : (mapProviderLabel + '底图连接中')"
                mode="atlas"
                :sheet="sheetBreakpoint"
              />

              <div v-else-if="!keyConfigured || mapError" class="map-fallback">
                <IonIcon :icon="footstepsOutline" />
                <strong>{{ mapError || (mapProviderLabel + '未配置') }}</strong>
                <span>配置 {{ mapProviderLabel }} 浏览器端 Key 后即可呈现所有历史行程路线与足迹网络。</span>
                <button v-if="mapError" type="button" class="secondary-action compact-action" @click="retryMap">重新尝试加载</button>
                <button v-else-if="isAdmin" type="button" class="primary-action compact-action" @click="openSettings()">前往设置配置 Key</button>
              </div>

              <div v-if="mapWarning" class="map-warning"><span>{{ mapWarning }}</span><button type="button" @click="retryMap">重新加载</button></div>
            </div>

            <!-- 足迹漫游顶栏：左侧返回按钮与右侧地图选项/设置操作 -->
            <header class="workspace-topbar atlas-topbar">
              <button class="workspace-back atlas-back-btn" type="button" aria-label="返回行程列表" @click="navigateBackToList">
                <span>‹</span><small>行程</small>
              </button>
              <div class="workspace-top-actions">
                <button class="workspace-tool-trigger" type="button" :aria-expanded="mobileMapToolsOpen" aria-label="打开地图选项" @click="toggleMobileMapTools">
                  <IonIcon :icon="mapOutline" /><span>地图选项</span>
                </button>
                <button v-if="isAdmin" class="workspace-more" type="button" aria-label="打开更多操作" @click="openSettings">
                  <span>⋯</span>
                </button>
              </div>
            </header>

            <div v-if="mobileMapToolsOpen" class="map-tools-backdrop" @click="mobileMapToolsOpen = false"></div>
            <div v-if="mobileMapToolsOpen" class="map-tools-card" role="dialog" aria-label="地图选项">
              <div class="map-tools-heading"><div><span class="eyebrow">MAP OPTIONS</span><strong>地图选项</strong></div><button type="button" aria-label="关闭地图选项" @click="toggleMobileMapTools"><IonIcon :icon="closeOutline" /></button></div>
              <div class="map-tool-row"><span>底图 Provider</span><div class="provider-segment"><button type="button" :class="{ active: selectedMapProvider === 'amap' }" @click="setMapProvider('amap')">高德</button><button type="button" :class="{ active: selectedMapProvider === 'baidu' }" @click="setMapProvider('baidu')">百度</button></div></div>
              <div class="map-tool-row"><span>图层</span><div class="provider-segment layer-segment" role="group" aria-label="地图图层"><button type="button" :class="{ active: mapType === 'normal' }" :aria-pressed="mapType === 'normal'" @click="setMapType('normal')">标准图</button><button type="button" :class="{ active: mapType === 'satellite' }" :aria-pressed="mapType === 'satellite'" @click="setMapType('satellite')">卫星图</button></div></div>
              <div class="map-tool-row"><span>地图标签</span><div class="provider-segment label-segment" role="group" aria-label="地图标签显示模式"><button type="button" :class="{ active: mapLabelMode === 'auto' }" @click="setMapLabelMode('auto')">自动</button><button type="button" :class="{ active: mapLabelMode === 'always' }" @click="setMapLabelMode('always')">全部</button><button type="button" :class="{ active: mapLabelMode === 'none' }" @click="setMapLabelMode('none')">隐藏</button></div></div>
              <p class="map-tool-hint">{{ mapLabelMode === 'auto' ? '自动：有空间时显示，密集时自动防重叠' : mapLabelMode === 'always' ? '全部：始终展开全部地名与路线标签' : '隐藏：仅保留图钉，隐藏浮动文字' }}</p>
              <div v-if="isAdmin && photoStatus?.enabled" class="map-tool-row">
                <span>足迹相片</span>
                <div class="provider-segment">
                  <button type="button" :class="{ active: atlasShowPhotos }" @click="toggleAtlasPhotos(true)">显示 ({{ atlasPhotos.length }})</button>
                  <button type="button" :class="{ active: !atlasShowPhotos }" @click="toggleAtlasPhotos(false)">隐藏</button>
                </div>
              </div>
            </div>

            <!-- 足迹漫游浮层：成就看板与行程高亮列表 (完全复用 workspace-panel / stop-detail-panel 的设计与结构) -->
            <aside
              class="floating-panel workspace-panel atlas-floating-panel"
              :class="['sheet-' + sheetBreakpoint, { 'is-sheet-dragging': sheetDragActive, 'has-photo-drawer-open': Boolean(selectedPhotoCluster) }]"
              :style="sheetDragStyle"
              aria-label="足迹漫游看板"
            >
              <!-- 移动端拖拽手柄 (复用与行程卡片完全一致的 sheet-handle) -->
              <button
                class="sheet-handle"
                type="button"
                :aria-label="sheetBreakpoint === 'peek' ? '展开足迹面板' : '收起足迹面板'"
                @pointerdown="startSheetDrag"
                @click="cycleSheetBreakpoint"
              >
                <span></span>
              </button>

              <header class="workspace-panel-head atlas-panel-head" @pointerdown="handleSheetHeaderPointerDown" @click="handleSheetHeaderClick">
                <div class="atlas-brand-badge">
                  <div class="atlas-badge-icon-wrap">
                    <IonIcon :icon="footstepsOutline" />
                  </div>
                  <div>
                    <div class="workspace-panel-kicker">
                      <p class="eyebrow">JOURNEYIN ATLAS</p>
                      <span class="history-status-tag">全景</span>
                    </div>
                    <h1>足迹漫游</h1>
                  </div>
                </div>
                <div class="panel-head-actions">
                  <button
                    type="button"
                    class="panel-action-button collapse-action"
                    :aria-label="sheetBreakpoint === 'peek' ? '展开面板' : '收起面板'"
                    @click="setSheetBreakpoint(sheetBreakpoint === 'peek' ? 'half' : 'peek')"
                  >
                    <IonIcon :icon="sheetBreakpoint === 'peek' ? chevronUpOutline : chevronDownOutline" />
                  </button>
                  <button type="button" class="panel-action-button" aria-label="返回行程列表" @click="navigateBackToList">
                    <IonIcon :icon="closeOutline" />
                  </button>
                </div>
              </header>

              <!-- 统一的可滚动区域：信息小卡片、图层过滤与行程列表整体参与滚动，优化小屏视野 -->
              <div class="atlas-trip-scroll">
                <!-- 成就数据卡片 -->
                <div class="atlas-metrics-grid">
                  <div class="atlas-metric-card">
                    <span>点亮行程</span>
                    <strong>{{ atlasData?.total_trips || 0 }} <em>次</em></strong>
                  </div>
                  <div class="atlas-metric-card">
                    <span>累计天数</span>
                    <strong>{{ atlasData?.total_days || 0 }} <em>天</em></strong>
                  </div>
                  <div class="atlas-metric-card">
                    <span>规划地点</span>
                    <strong>{{ atlasData?.total_stops || 0 }} <em>处</em></strong>
                  </div>
                  <div class="atlas-metric-card highlight">
                    <span>足迹总里程</span>
                    <strong>{{ formatDistance(atlasData?.total_distance_m) || '0 km' }}</strong>
                  </div>
                  <div v-if="photoStatus?.enabled" class="atlas-metric-card highlight-photo">
                    <span>足迹照片</span>
                    <strong>{{ photoStatus.gps_photos || 0 }} <em>张</em></strong>
                  </div>
                </div>

                <!-- 图层切换与照片库同步：M3 胶囊 Chip 风格，完全融入整体质感 -->
                <div class="atlas-filter-toolbar">
                  <div class="atlas-filter-chips">
                    <button
                      type="button"
                      class="atlas-pill-btn"
                      :class="{ active: atlasShowTrips }"
                      :aria-pressed="atlasShowTrips"
                      @click="atlasShowTrips = !atlasShowTrips; renderAtlasMap(true)"
                    >
                      <IonIcon :icon="footstepsOutline" />
                      <span>路线轨迹</span>
                    </button>
                    <button
                      v-if="photoStatus?.enabled"
                      type="button"
                      class="atlas-pill-btn"
                      :class="{ active: atlasShowPhotos }"
                      :aria-pressed="atlasShowPhotos"
                      @click="toggleAtlasPhotos()"
                    >
                      <IonIcon :icon="imageOutline" />
                      <span>足迹照片</span>
                      <span v-if="atlasPhotos.length" class="atlas-pill-badge">{{ atlasPhotos.length }}</span>
                    </button>
                  </div>
                  <button
                    v-if="photoStatus?.enabled"
                    type="button"
                    class="atlas-refresh-action"
                    :disabled="photoSyncing || photoStatus.scanning"
                    @click="triggerPhotoSync"
                    title="重新扫描照片目录"
                  >
                    <IonIcon :icon="refreshOutline" :class="{ 'atlas-sync-spin': photoSyncing || photoStatus.scanning }" />
                    <span>{{ photoSyncing || photoStatus.scanning ? '扫描中…' : '刷新' }}</span>
                  </button>
                </div>

                <!-- 行程列表与筛选 -->
                <div class="atlas-list-title">
                  <span>全部足迹路线</span>
                  <small v-if="selectedAtlasTripID">已聚焦 1 条路线 · <a href="javascript:void(0)" @click="clearSelectedAtlasTrip">重置全景</a></small>
                </div>

                <div v-if="atlasLoading" class="atlas-loading">
                  <span class="loading-dot"></span>
                  <span>正在汇总各行程轨迹…</span>
                </div>
                <div v-else-if="!atlasData?.trips?.length" class="atlas-empty">
                  <span>暂无纳入足迹漫游的行程</span>
                  <small>在行程卡片菜单或行程编辑中勾选“在足迹漫游中汇总显示”即可汇聚到此</small>
                </div>
                <div v-else class="atlas-trip-cards">
                  <article
                    v-for="(item, idx) in atlasData.trips"
                    :key="item.id"
                    class="atlas-trip-card"
                    :class="{ active: selectedAtlasTripID === item.id }"
                    :style="{ '--trip-accent': ATLAS_PALETTE[idx % ATLAS_PALETTE.length] }"
                    @click="selectAtlasTrip(item)"
                  >
                    <span class="atlas-color-indicator"></span>
                    <div class="atlas-trip-info">
                      <strong>{{ item.title }}</strong>
                      <span>{{ formatDateRange(item.start_date, item.end_date) }} · {{ item.days_count }}天 · {{ item.stops_count }}点</span>
                      <small v-if="item.distance_m > 0">路线里程 ~{{ formatDistance(item.distance_m) }}</small>
                    </div>
                    <div class="atlas-card-actions">
                      <button type="button" class="atlas-goto-btn" title="进入该行程规划地图" @click.stop="gotoTripFromAtlas(item.id)">
                        <span>直达</span>
                      </button>
                    </div>
                  </article>
                </div>
              </div>
            </aside>

            <!-- 照片聚类详情抽屉 (点击聚簇 Marker 呼出，小屏幕作为高层级底部半屏抽屉滑出，桌面端作为居中悬浮卡片) -->
            <div v-if="selectedPhotoCluster" class="atlas-photo-drawer">
              <div class="atlas-photo-drawer-head">
                <strong>该区域照片 ({{ selectedPhotoCluster.photos.length }} 张)</strong>
                <button type="button" aria-label="关闭照片列表" @click="selectedPhotoCluster = null">×</button>
              </div>
              <div class="atlas-photo-grid">
                <div
                  v-for="p in selectedPhotoCluster.photos"
                  :key="p.id"
                  class="atlas-photo-item-card"
                  @click="handlePhotoCardClick(p)"
                >
                  <img :src="p.thumb_url + '?size=120'" class="atlas-photo-item-img" loading="lazy" />
                  <span class="atlas-photo-item-date">{{ formatPhotoTime(p.taken_at) }}</span>
                </div>
              </div>
            </div>
          </section>

          <!-- 旅行时机雷达：地图主画布 + 监控列表/详情浮层，与足迹漫游统一交互 -->
          <section
            v-else-if="tripView === 'radar'"
            class="journey-workspace atlas-workspace radar-workspace"
            :class="'sheet-' + sheetBreakpoint"
            :style="{
              '--scale-width': (mapScale?.width ?? 50) + 'px',
              '--map-logo-width': selectedMapProvider === 'amap' ? '92px' : '76px'
            }"
            aria-label="旅行时机雷达地图工作区"
          >
            <div class="map-canvas redesign-map-canvas">
              <div v-if="keyConfigured && !mapError" :key="selectedMapProvider + '_radar'" ref="mapContainer" id="map"></div>

              <div v-if="mapReady && mapScale" class="journey-map-scale-chip" :class="['map-type-' + mapType]" aria-label="地图比例尺">
                <span class="scale-bar-line" :style="{ width: mapScale.width + 'px' }"></span>
                <span class="scale-bar-label">{{ mapScale.label }}</span>
              </div>
              <div v-if="mapReady" class="radar-map-legend" aria-label="推荐度图例">
                <span><i class="strongly_recommended"></i>强烈推荐</span>
                <span><i class="acceptable"></i>备选</span>
                <span><i class="waiting"></i>待观察</span>
              </div>

              <MapLoadingState
                v-if="keyConfigured && !mapError && !mapReady && !mapWarning"
                title="正在绘制旅行时机雷达…"
                subtitle="正在定位心愿景点与推荐窗口"
                :hint="mapProviderLabel + '底图连接中'"
                mode="atlas"
                :sheet="sheetBreakpoint"
              />

              <div v-else-if="!keyConfigured || mapError" class="map-fallback">
                <IonIcon :icon="radioOutline" />
                <strong>{{ mapError || (mapProviderLabel + '未配置') }}</strong>
                <span>{{ mapError ? '请确认浏览器端 Key、域名白名单和网络连接。监控列表仍可继续使用。' : '配置' + mapProviderLabel + '浏览器端 Key 后即可在地图上查看受监控景点；监控列表仍可继续使用。' }}</span>
                <button v-if="mapError" type="button" class="secondary-action compact-action" @click="retryMap">重新尝试加载</button>
                <button v-else-if="isAdmin" type="button" class="primary-action compact-action" @click="openSettings()">前往设置配置 Key</button>
              </div>
              <div v-if="mapWarning" class="map-warning"><span>{{ mapWarning }}</span><button type="button" @click="retryMap">重新加载</button></div>
            </div>

            <header class="workspace-topbar atlas-topbar radar-topbar">
              <button class="workspace-back atlas-back-btn" type="button" aria-label="返回行程列表" @click="navigateBackToList"><span>‹</span><small>行程</small></button>
              <div class="workspace-top-actions">
                <button class="workspace-tool-trigger" type="button" :aria-expanded="mobileMapToolsOpen" aria-label="打开地图选项" @click="toggleMobileMapTools"><IonIcon :icon="mapOutline" /><span>地图选项</span></button>
                <button v-if="isAdmin" class="workspace-more" type="button" aria-label="打开更多操作" @click="openSettings"><span>⋯</span></button>
              </div>
            </header>

            <div v-if="mobileMapToolsOpen" class="map-tools-backdrop" @click="mobileMapToolsOpen = false"></div>
            <div v-if="mobileMapToolsOpen" class="map-tools-card" role="dialog" aria-label="地图选项">
              <div class="map-tools-heading"><div><span class="eyebrow">MAP OPTIONS</span><strong>地图选项</strong></div><button type="button" aria-label="关闭地图选项" @click="toggleMobileMapTools"><IonIcon :icon="closeOutline" /></button></div>
              <div class="map-tool-row"><span>底图 Provider</span><div class="provider-segment"><button type="button" :class="{ active: selectedMapProvider === 'amap' }" @click="setMapProvider('amap')">高德</button><button type="button" :class="{ active: selectedMapProvider === 'baidu' }" @click="setMapProvider('baidu')">百度</button></div></div>
              <div class="map-tool-row"><span>图层</span><div class="provider-segment layer-segment" role="group" aria-label="地图图层"><button type="button" :class="{ active: mapType === 'normal' }" :aria-pressed="mapType === 'normal'" @click="setMapType('normal')">标准图</button><button type="button" :class="{ active: mapType === 'satellite' }" :aria-pressed="mapType === 'satellite'" @click="setMapType('satellite')">卫星图</button></div></div>
              <div class="map-tool-row"><span>地图标签</span><div class="provider-segment label-segment" role="group" aria-label="地图标签显示模式"><button type="button" :class="{ active: mapLabelMode === 'auto' }" @click="setMapLabelMode('auto')">自动</button><button type="button" :class="{ active: mapLabelMode === 'always' }" @click="setMapLabelMode('always')">全部</button><button type="button" :class="{ active: mapLabelMode === 'none' }" @click="setMapLabelMode('none')">隐藏</button></div></div>
              <p class="map-tool-hint">景点名称在选中监控点时显示；评分数字始终保留在标记上。</p>
            </div>

            <aside class="floating-panel workspace-panel atlas-floating-panel radar-floating-panel" :class="['sheet-' + sheetBreakpoint, { 'is-sheet-dragging': sheetDragActive }]" :style="sheetDragStyle" aria-label="旅行时机雷达监控面板">
              <button class="sheet-handle" type="button" :aria-label="sheetBreakpoint === 'peek' ? '展开雷达面板' : '收起雷达面板'" @pointerdown="startSheetDrag" @click="cycleSheetBreakpoint"><span></span></button>
              <TravelRadarView
                ref="travelRadarViewRef"
                :api-fetch="apiFetch"
                @sheet-drag-start="startSheetDrag"
                @sheet-header-click="handleSheetHeaderClick"
                @new-monitor="openNewMonitor"
                @edit-monitor="openEditMonitor"
                @open-trip="handleRadarOpenTrip"
                @monitors-updated="handleRadarMonitorsUpdated"
                @visible-monitors-changed="handleVisibleRadarMonitorsChanged"
                @monitor-selected="handleRadarMonitorSelected"
                @window-selected="handleRadarWindowSelected"
                @weather-detail-requested="onRadarWeatherDetailRequested"
              />
            </aside>
          </section>

          <section
            v-else
            class="journey-workspace"
            :class="'sheet-' + sheetBreakpoint"
            :style="{
              '--scale-width': (mapScale?.width ?? 50) + 'px',
              '--map-logo-width': selectedMapProvider === 'amap' ? '92px' : '76px'
            }"
            aria-label="地图工作区"
          >
            <section v-if="collaborationMode && !collaborationReady" class="collaboration-entry-state" role="status">
              <div class="collaboration-entry-icon">{{ loading ? "…" : "!" }}</div>
              <div><strong>{{ loading ? "正在验证共创链接" : "无法打开共创行程" }}</strong><p>{{ collaborationFailure || "正在读取链接授权的行程…" }}</p></div>
            </section>
            <div class="map-canvas redesign-map-canvas" :class="{ 'map-pick-active': mapPickMode }">
              <div v-if="keyConfigured && tripDocument && !mapError" :key="selectedMapProvider" ref="mapContainer" id="map"></div>

              <!-- 跨 Provider 比例尺胶囊 -->
              <div v-if="mapReady && mapScale" class="journey-map-scale-chip" :class="['map-type-' + mapType]" aria-label="地图比例尺">
                <span class="scale-bar-line" :style="{ width: mapScale.width + 'px' }"></span>
                <span class="scale-bar-label">{{ mapScale.label }}</span>
              </div>

              <!-- 全新旅行微动效加载层 -->
              <MapLoadingState
                v-if="!tripDocument || (keyConfigured && !mapError && !mapReady && !mapWarning)"
                :title="!tripDocument ? '正在绘制旅途地图…' : '正在连接' + mapProviderLabel + '…'"
                :subtitle="!tripDocument ? '正在解析地点坐标与路线拓扑' : '正在绘制图钉与路线网络'"
                :hint="!tripDocument ? '读取行程规划中' : (mapProviderLabel + '底图连接中')"
                :sheet="sheetBreakpoint"
              />

              <!-- 真异常或未配置 Key 降级面板 -->
              <div v-else-if="!keyConfigured || mapError" class="map-fallback">
                <IonIcon :icon="mapOutline" />
                <strong>{{ mapError || (mapProviderLabel + '未配置') }}</strong>
                <span>{{ mapError ? '请确认浏览器端 Key、域名白名单和网络连接。当前页面：' + serverURL : '配置' + mapProviderLabel + '浏览器端 Key 后显示真实地图；已保存的行程数据仍然可查看。' }}</span>
                <button v-if="mapError" type="button" class="secondary-action compact-action" @click="retryMap">重新尝试加载</button>
                <button v-else-if="isAdmin" type="button" class="primary-action compact-action" @click="openSettings()">前往设置配置 Key</button>
              </div>

              <div v-if="mapWarning" class="map-warning"><span>{{ mapWarning }}</span><button type="button" @click="retryMap">重新加载</button></div>
            </div>

            <div v-if="selectedPhotoCluster" class="atlas-photo-drawer trip-photo-drawer" role="dialog" aria-label="地图区域照片">
  <div class="atlas-photo-drawer-head"><strong>该区域照片 ({{ selectedPhotoCluster.photos.length }} 张)</strong><button type="button" aria-label="关闭照片列表" @click="selectedPhotoCluster = null">×</button></div>
  <div class="atlas-photo-grid"><div v-for="photo in selectedPhotoCluster.photos" :key="photo.id" class="atlas-photo-item-card" @click="handlePhotoCardClick(photo)"><img :src="photo.thumb_url + '?size=120'" class="atlas-photo-item-img" loading="lazy" /><span class="atlas-photo-item-date">{{ formatPhotoTime(photo.taken_at) }}</span></div></div>
</div>
<aside v-if="tripDocument" class="floating-panel workspace-panel itinerary-panel" :class="['sheet-' + sheetBreakpoint, { 'panel-search-mode': panelMode === 'search', 'is-sheet-dragging': sheetDragActive, 'has-photo-drawer-open': Boolean(selectedPhotoCluster) }]" :style="sheetDragStyle" aria-label="行程时间线">
              <button class="sheet-handle" type="button" :aria-label="sheetBreakpoint === 'peek' ? '展开行程' : '收起行程'" @pointerdown="startSheetDrag" @click="cycleSheetBreakpoint"><span></span></button>
              <header class="workspace-panel-head" @pointerdown="handleSheetHeaderPointerDown" @click="handleSheetHeaderClick">
                <div><div class="workspace-panel-kicker"><p class="eyebrow">{{ historyView ? 'HISTORY VERSION' : shareMode ? 'SHARED JOURNEY' : collaborationMode ? 'COLLABORATION EDIT' : 'CURRENT JOURNEY' }}</p><span v-if="historyView" class="history-status-tag">只读</span><span v-else-if="shareURL" class="share-status-tag">已分享</span><span v-else-if="collaborationMode" class="share-status-tag">共创编辑</span></div><h1>{{ historyTitle }}</h1><p>{{ historyDateRange || '选择一条行程查看详情' }}</p></div>
                <div class="panel-head-actions"><button v-if="ownerWorkspace" class="panel-action-button" type="button" aria-label="返回行程列表" @click="navigateBackToList"><span>‹</span><small>行程</small></button><button v-if="ownerWorkspace" class="panel-action-button history-action" type="button" aria-label="打开版本历史" @click="openTripHistory"><span>↶</span><small>版本</small></button><button v-if="!readOnlyView" class="panel-action-button edit-trip-action" type="button" aria-label="编辑行程信息" @click="beginEditTripDetails"><IonIcon :icon="createOutline" /><small>编辑</small></button><button class="panel-action-button collapse-action" type="button" :aria-label="sheetBreakpoint === 'peek' ? '展开行程' : '收起到 Peek'" @click="setSheetBreakpoint(sheetBreakpoint === 'peek' ? 'half' : 'peek')"><IonIcon :icon="sheetBreakpoint === 'peek' ? chevronUpOutline : chevronDownOutline" /></button></div>
              </header>
              <nav v-if="panelMode === 'journey'" class="journey-view-tabs" aria-label="行程内容"><button type="button" :class="{ selected: journeySection === 'itinerary' }" @click="selectJourneySection('itinerary')">规划点 <small>{{ visibleStops.length }}</small></button><button type="button" :class="{ selected: journeySection === 'overview' }" @click="selectJourneySection('overview')">说明</button></nav>
              <div v-if="panelMode === 'journey'" class="journey-day-tabs" aria-label="行程日期"><button type="button" :disabled="dailyContentSaving || (dailyContentEditingDayID !== '' && selectedDay !== 'all')" :class="{ selected: selectedDay === 'all' }" @click="selectJourneyDay('all')">全程</button><button v-for="(day, index) in tripDocument.days" :key="day.id" type="button" :disabled="dailyContentSaving || tripDescriptionEditing || (dailyContentEditingDayID !== '' && dailyContentEditingDayID !== day.id)" :class="{ selected: selectedDay === index + 1 }" @click="selectJourneyDay(index + 1)">D{{ index + 1 }} <small>{{ formatDate(day.date).slice(5) }}</small></button></div>

              <div v-if="panelMode === 'search'" class="panel-scroll panel-search-scroll">
                <div class="search-panel-heading"><button class="inline-back-button" type="button" @click="closeJourneySearch"><span>‹</span> 返回行程</button><span class="eyebrow">{{ locationSearchMode === 'repair' ? 'RELOCATE POINT' : searchParentStopId ? 'ADD CHILD POINT' : 'ADD A PLACE' }}</span><h2>{{ locationSearchMode === 'repair' ? '重新定位规划点' : searchParentStopId ? '添加子规划点' : '搜索地点' }}</h2><p>{{ locationSearchMode === 'repair' ? '为“' + (findPlanningPoint(locationSearchTargetID)?.title || '当前规划点') + '”查找新的坐标；名称可以一起调整。' : searchParentStopId && selectedStop ? '添加到：' + selectedStop.title : '搜索结果会保留名称、地址、坐标系和 Provider 引用。' }}</p></div>
                <form class="redesign-search-form" @submit.prevent="searchPlaces"><label>{{ locationSearchMode === 'repair' ? '搜索关键词' : '地点或关键词' }}<input v-model="searchQuery" :placeholder="locationSearchMode === 'repair' ? '可改用别名、完整地址或附近地标' : '例如：西湖、咖啡馆、观景台'" autocomplete="off" /></label><label v-if="locationSearchMode === 'repair'" class="location-search-title-field">保存名称<input v-model="locationSearchTitleDraft" maxlength="200" placeholder="保留当前名称或改成更准确的名称" autocomplete="off" /></label><label>城市/区域（可选）<input v-model="searchRegion" placeholder="例如：杭州市西湖区" autocomplete="address-level2" /></label><label class="select-field">搜索类型<UiSelect v-model="searchCategory" aria-label="搜索类型" :options="searchCategoryOptions" /></label><label v-if="locationSearchMode === 'add'" class="select-field">规划点标签<UiSelect v-model="searchPointCategory" aria-label="新增规划点标签" :options="planningPointCategoryOptions" /></label><button class="primary-action search-submit" type="submit" :disabled="searchLoading"><IonIcon :icon="searchOutline" /> {{ searchLoading ? '搜索中…' : locationSearchMode === 'repair' ? '重新搜索候选' : '搜索地点' }}</button></form>
                <p class="search-help">{{ locationSearchMode === 'repair' ? '只会在你点击“替换位置”后写入；候选会显示完整地址、Provider 和 CRS。位置变更会清除受影响路线与该点天气。' : '先查询本地地点目录，未命中后调用当前优先 Provider；选择结果后才会保存到 Trip。' }}</p><p v-if="searchMessage" class="inline-message">{{ searchMessage }}</p>
                <div class="search-results"><article v-for="(result, index) in searchResults" :key="result.id || result.name + index" class="search-result" :class="{ selected: selectedSearchResultIndex === index }" @click="selectSearchResult(index)"><div><strong>{{ result.name }}</strong><span>{{ result.address || '地址待补充' }}</span><small v-if="result.location">{{ candidateCoordinateCRS(result) }} · {{ result.location.lat.toFixed(5) }}, {{ result.location.lng.toFixed(5) }} · {{ result.provider || 'Provider 未知' }}</small></div><div class="search-result-actions"><button class="text-action search-locate-button" type="button" @click.stop="selectSearchResult(index)">定位</button><button class="secondary-action compact-action" type="button" :disabled="actionLoading" @click.stop="applySearchResult(result)">{{ locationSearchMode === 'repair' ? '替换位置' : searchParentStopId ? '添加子点' : '添加' }}</button><button class="btn-search-monitor" type="button" title="加入时机监控" @click.stop="addCandidateToMonitor(result)"><IonIcon :icon="notificationsOutline" /></button></div></article></div>
              </div>

              <div v-else class="panel-scroll itinerary-scroll">
                <div class="peek-summary" @pointerdown="handleSheetHeaderPointerDown" @click="handleSheetHeaderClick"><div><span class="eyebrow">{{ selectedDay === 'all' ? 'FULL JOURNEY' : 'DAY ' + selectedDay }}</span><strong>{{ visibleStops.length }} 个规划点</strong></div><span>{{ formatDistance(visibleRouteSummary.distanceM) || '距离待生成' }} · {{ formatDuration(visibleRouteSummary.durationS) || '时间待生成' }}</span></div>
                <div v-if="journeySection === 'overview' && selectedDay === 'all'" class="trip-overview redesign-overview"><div class="section-title-row"><div><span class="eyebrow">JOURNEY NOTE</span><h2>行程说明</h2></div><div v-if="!readOnlyView" class="section-actions"><button class="text-action" type="button" @click="beginEditTripDescription">{{ tripDescriptionEditing ? '编辑中' : '编辑' }}</button><button v-if="tripDescriptionEditing" class="text-action" type="button" @click="openTripDescriptionFullscreen">全屏</button></div></div><template v-if="tripDescriptionEditing && !readOnlyView"><MarkdownEditor v-model="tripDescriptionDraft" v-model:mode="tripDescriptionEditorMode" :preview-html="renderMarkdown(tripDescriptionDraft)" :rows="4" editor-label="MARKDOWN" preview-label="行程说明预览" editor-aria-label="行程说明 Markdown 原始文本" placeholder="补充整个行程的背景、节奏和注意事项" /><div class="editor-actions"><button class="secondary-action compact-action" type="button" @click="cancelEditTripDescription">取消</button><button class="primary-action compact-action" type="button" :disabled="tripDescriptionSaving" @click="saveTripDescription">{{ tripDescriptionSaving ? '保存中…' : '保存说明' }}</button></div></template><div v-else-if="tripDocument.description_markdown" class="markdown" v-html="renderMarkdown(tripDocument.description_markdown)"></div><p v-else class="muted">{{ shareMode ? '暂无行程总体说明。' : '暂无行程总体说明，点击“编辑”添加。' }}</p></div>
                <div v-else-if="journeySection === 'overview' && selectedDailyOverviewDay" class="trip-overview redesign-overview daily-overview">
  <div class="daily-overview-heading"><div><span class="eyebrow">D{{ selectedDay }} · {{ formatDate(selectedDailyOverviewDay.date) }}</span><h2>{{ selectedDailyOverviewDay.title || ('第 ' + selectedDay + ' 天') }}</h2></div><button v-if="!readOnlyView && dailyContentEditingDayID !== selectedDailyOverviewDay.id" class="text-action daily-overview-edit" type="button" @click="beginEditDailyContent(selectedDailyOverviewDay)">编辑每日内容</button></div>
  <p class="daily-content-help">每日内容和说明会同步显示在分享海报中。</p>
  <p v-if="dailyContentNotice" class="inline-message daily-content-notice" role="status">{{ dailyContentNotice }}</p>
  <template v-if="dailyContentEditingDayID === selectedDailyOverviewDay.id && !readOnlyView">
    <label class="daily-content-title-field"><span>每日内容 / 路线标题</span><input v-model="dailyContentTitleDraft" type="text" placeholder="例如：兰州 → 黄河汇流 → 刘家峡" autocomplete="off" /></label>
    <MarkdownEditor v-model="dailyContentNotesDraft" v-model:mode="dailyContentEditorMode" :preview-html="renderMarkdown(dailyContentNotesDraft)" :rows="7" editor-label="每日说明" preview-label="每日说明预览" editor-aria-label="每日说明 Markdown 文本" placeholder="补充当天安排、交通、住宿、注意事项等" />
    <div class="editor-actions daily-content-actions"><button class="secondary-action compact-action" type="button" :disabled="dailyContentSaving" @click="cancelEditDailyContent">取消</button><button class="primary-action compact-action" type="button" :disabled="dailyContentSaving" @click="saveDailyContent">{{ dailyContentSaving ? '保存中…' : '保存每日安排' }}</button></div>
  </template>
  <div v-else-if="selectedDailyOverviewDay.notes_markdown" class="markdown daily-arrangement-notes" v-html="renderMarkdown(selectedDailyOverviewDay.notes_markdown)"></div>
  <p v-else class="muted daily-arrangement-empty">{{ readOnlyView ? '暂无每日说明。' : '暂无每日说明，点击“编辑每日内容”添加。' }}</p>
</div>

<div v-else class="itinerary-section"><div class="section-title-row"><div><span class="eyebrow">ITINERARY</span><h2>规划点</h2></div><div class="section-actions"><span>{{ visibleStops.length }} 个</span><button v-if="!readOnlyView" class="text-action weather-batch-action" type="button" :disabled="weatherBatchLoading || weatherLoading || !tripDocument" @click="refreshTripWeather">{{ weatherBatchLoading ? "刷新天气中…" : "一键刷新天气" }}</button><button v-if="!readOnlyView" class="text-action" type="button" :class="{ selected: reorderMode }" @click="toggleReorderMode">{{ reorderMode ? '完成排序' : '调整顺序' }}</button></div></div>
                  <div v-if="!readOnlyView" class="redesign-plan-controls"><label class="select-field">路线 Provider<UiSelect v-model="planningProvider" aria-label="路线 Provider" :options="mapProviderOptions" /></label><label class="select-field">出行方式<UiSelect v-model="planningMode" aria-label="出行方式" :options="travelModeOptions" /></label><label v-if="planningMode === 'driving' && supportsDrivingStrategy" class="select-field">驾车策略<UiSelect v-model="planningStrategy" aria-label="驾车策略" :options="availableDrivingStrategyOptions" /></label><button class="primary-action compact-action plan-button" type="button" :disabled="planningLoading || !canPlanRoutes" @click="planRoutes"><IonIcon :icon="navigateOutline" /> {{ planningLoading ? '规划中…' : '生成路线' }}</button></div>
                  <div v-if="unlocatedPlanningPoints.length" class="location-readiness-banner"><div><strong>{{ unlocatedPlanningPoints.length }} 个规划点待定位</strong><span v-if="unlocatedRouteStops.length">参与路线的主规划点没有可靠坐标前，路线和导航不会启用。</span><span v-else-if="unlocatedMainStops.length">已排除路线的规划点不影响路线生成，但仍建议补充坐标以便导航。</span><span v-else>子规划点不参与主路线，但仍建议补充坐标。</span></div><button v-if="!readOnlyView" class="text-action" type="button" @click="selectPlanningPointFromList(unlocatedRouteStops[0] || unlocatedMainStops[0] || unlocatedPlanningPoints[0])">去定位</button><span v-else class="location-readiness-readonly">只读</span></div><div class="redesign-route-summary"><div><span>{{ selectedDay === 'all' ? '全程路线' : 'D' + selectedDay + ' 当天路线' }}</span><strong v-if="visibleRouteSummary.segments">{{ formatDistance(visibleRouteSummary.distanceM) || '距离未知' }} · {{ formatDuration(visibleRouteSummary.durationS) || '时间未知' }}</strong><em v-else-if="visibleRouteSummary.zeroSegments">有 {{ visibleRouteSummary.zeroSegments }} 段为同一地点</em><em v-else>尚未生成路线</em></div><small v-if="visibleRouteSummary.segments">{{ visibleRouteSummary.segments }} 段 · {{ mapProviderLabel }}</small></div>
                  <p v-if="weatherBatchMessage" class="inline-message" role="status" aria-live="polite">{{ weatherBatchMessage }}</p><p v-if="hasCarryOverRoute" class="route-hint">路线从前一天最后一个规划点“{{ carryOverStop?.title }}”开始。</p><p v-if="reorderMessage" class="inline-message">{{ reorderMessage }}</p><p v-if="pointUpdateNotice" class="inline-message">{{ pointUpdateNotice }}</p><p v-if="!plannableDays.length" class="muted">{{ shareMode ? '当前选择范围暂无可生成的路线。' : '添加至少两个相邻的带坐标规划点后，可以生成路线。' }}</p>
                  <div v-if="visibleStops.length" class="redesign-stop-list"><article v-for="stop in visibleStops" :key="stop.id" class="redesign-stop-row" :class="{ selected: selectedStopId === stop.id, 'reorder-active': reorderMode, 'location-missing': !pointFor(stop), 'route-excluded': stop.exclude_from_route }"><button class="redesign-stop-main" type="button" @click="selectPlanningPointFromList(stop)"><span class="stop-number">{{ stop.sequence }}</span><span><strong>{{ stop.title }}</strong><small>{{ stopDate(stop) }} · {{ stop.address || '地址待补充' }}</small><small v-if="planningPointWeatherPreview(stop)" class="stop-weather-preview"><span aria-hidden="true">{{ iconForWeatherLabel(planningPointWeatherPreview(stop)) }}</span><span class="stop-weather-text">{{ planningPointWeatherPreview(stop) }}</span></small><small v-if="planningPointDescriptionPreview(stop)" class="stop-description-preview">{{ planningPointDescriptionPreview(stop) }}</small><span class="planning-point-badge-row"><em class="planning-point-kind-badge" :style="{ '--kind-color': planningPointCategoryColor(stop.kind) }">{{ planningPointCategoryLabel(stop.kind) }}</em><em class="stop-location-badge" :class="{ missing: !pointFor(stop) }">{{ locationStatus(stop) }}</em><em v-if="stop.exclude_from_route" class="stop-route-excluded-badge">已排除路线</em></span></span><span class="row-chevron">›</span></button><div v-if="reorderMode && !readOnlyView" class="reorder-actions" @click.stop><button class="reorder-move-button" type="button" :disabled="actionLoading || !canMovePlanningPoint(stop, -1)" :aria-label="'上移规划点 ' + stop.title" @click="movePlanningPoint(stop, -1)"><IonIcon :icon="chevronUpOutline" /></button><button class="reorder-move-button" type="button" :disabled="actionLoading || !canMovePlanningPoint(stop, 1)" :aria-label="'下移规划点 ' + stop.title" @click="movePlanningPoint(stop, 1)"><IonIcon :icon="chevronDownOutline" /></button></div><button v-if="!readOnlyView" class="stop-delete-button" type="button" :aria-label="'删除规划点 ' + stop.title" @click.stop="deletePlanningPoint(stop)">×</button></article></div><p v-else class="muted compact-empty">当前日期还没有规划点。</p>
                  <button v-if="!readOnlyView" class="add-place-action" type="button" @click="openJourneySearch()"><IonIcon :icon="searchOutline" /> 搜索并添加规划点</button>
                </div>
                <div v-if="ownerWorkspace" class="panel-data-actions"><button v-if="canCreateTrips" type="button" @click="openImportPicker">导入</button><button type="button" :disabled="actionLoading" @click="downloadTrip">导出 JSON</button><button v-if="isAdmin" type="button" :disabled="actionLoading" @click="openShareModal">{{ shareURL ? '分享管理' : '在线分享' }}</button><button type="button" @click="openTripPoster">生成海报</button><button type="button" class="anim-btn" @click="openTripAnimation">路线动画</button></div><div v-else class="panel-data-actions"><button type="button" @click="openTripPoster">保存为图片</button><button type="button" class="anim-btn" @click="openTripAnimation">路线动画</button></div>
              </div>
            </aside>

            <aside v-if="selectedStop" class="details-drawer stop-detail-panel" :class="['sheet-' + sheetBreakpoint, { 'is-child-detail': Boolean(selectedSubStop), 'is-sheet-dragging': sheetDragActive }]" :style="sheetDragStyle" aria-label="规划点详情">
              <div class="detail-sheet-handle"><button type="button" :aria-label="sheetBreakpoint === 'expanded' ? '收起规划点详情到最低' : sheetBreakpoint === 'peek' ? '展开规划点详情到半屏' : '收起规划点详情到最低'" @pointerdown="startSheetDrag" @click="cycleSheetBreakpoint"><span></span></button></div>
              <header class="detail-sticky-header" @pointerdown="handleSheetHeaderPointerDown" @click="handleSheetHeaderClick">
                <div class="detail-topbar">
                  <button type="button" class="detail-back-button" @click="selectedSubStop ? navigateBackFromSubStop() : navigateBackFromStop()"><span>‹</span><span class="detail-back-label">{{ selectedSubStop ? '主规划点' : selectedDay === 'all' ? '行程' : 'D' + selectedDay + ' 行程' }}</span></button>
                  <div class="detail-topbar-actions">
                    <div v-if="selectedPointNavigation.total > 1" class="detail-point-switcher" role="group" aria-label="切换规划点">
                      <button type="button" :disabled="selectedPointNavigation.index <= 0 || actionLoading || descriptionSaving || stopDateSaving" aria-label="上一个规划点" title="上一个规划点" @click="navigateAdjacentPlanningPoint(-1)"><IonIcon :icon="chevronBackOutline" /></button>
                      <span aria-live="polite">{{ selectedPointNavigation.index + 1 }}/{{ selectedPointNavigation.total }}</span>
                      <button type="button" :disabled="selectedPointNavigation.index < 0 || selectedPointNavigation.index >= selectedPointNavigation.total - 1 || actionLoading || descriptionSaving || stopDateSaving" aria-label="下一个规划点" title="下一个规划点" @click="navigateAdjacentPlanningPoint(1)"><IonIcon :icon="chevronForwardOutline" /></button>
                    </div>
                    <button class="detail-sheet-toggle" type="button" :aria-label="sheetBreakpoint === 'expanded' ? '收起到半屏' : sheetBreakpoint === 'peek' ? '展开到半屏' : '展开规划点详情'" @click="toggleDetailSheet"><IonIcon :icon="sheetBreakpoint === 'expanded' ? chevronDownOutline : chevronUpOutline" /></button>
                    <div v-if="!readOnlyView" class="detail-more-wrap"><button type="button" class="detail-more-button" :aria-expanded="detailMoreOpen" aria-label="规划点更多操作" @click.stop="toggleDetailMore">⋯</button><div v-if="detailMoreOpen" class="detail-more-menu" role="menu"><button type="button" role="menuitem" @click="editSelectedDescriptionFromMenu">编辑规划点</button><button type="button" role="menuitem" @click="editSelectedContentFromMenu">编辑说明与时间</button><button type="button" role="menuitem" class="danger-menu-item" @click="deleteSelectedPointFromMenu">删除{{ selectedSubStop ? '子规划点' : '规划点' }}</button></div></div>
                  </div>
                </div>
                <p class="detail-kicker"><span>{{ selectedSubStop ? 'SUB-STOP ' + selectedSubStop.sequence : 'STOP ' + selectedStop.sequence }}</span><span class="planning-point-kind-badge" :style="{ '--kind-color': planningPointCategoryColor(selectedTarget?.kind) }">{{ planningPointCategoryLabel(selectedTarget?.kind) }}</span></p>
                <h1>{{ selectedTarget?.title }}</h1>
                <p class="detail-address">{{ selectedTarget?.address || '地址待解析' }}</p>
                <div class="detail-date-row"><p class="detail-date">{{ stopDate(selectedTarget || selectedStop) }}<span v-if="stopTime(selectedTarget || selectedStop)"> · {{ stopTime(selectedTarget || selectedStop) }}</span></p><button v-if="!readOnlyView && !selectedSubStop" class="text-action detail-date-edit" type="button" @click="beginEditStopDate">修改日期</button><span v-if="selectedSubStop" class="detail-date-follow-note">跟随主规划点</span></div>
                <div v-if="stopDateEditing && !selectedSubStop && !readOnlyView" class="detail-date-editor"><label class="select-field">移动到日期<UiSelect v-model="stopDateDraftDayID" aria-label="规划点目标日期" :options="tripDayOptions" /></label><div class="editor-actions"><button class="secondary-action compact-action" type="button" @click="cancelEditStopDate">取消</button><button class="primary-action compact-action" type="button" :disabled="stopDateSaving" @click="saveStopDate">{{ stopDateSaving ? '保存中…' : '保存日期' }}</button></div></div>
              </header>
              <div class="detail-scroll redesign-detail-scroll">
                <div class="detail-location" :class="{ 'location-missing': !pointFor(selectedTarget || selectedStop) }"><div class="detail-location-heading"><span><span class="location-status-icon" :class="{ missing: !pointFor(selectedTarget || selectedStop) }" aria-hidden="true">{{ pointFor(selectedTarget || selectedStop) ? '●' : '!' }}</span>{{ locationStatus(selectedTarget || selectedStop) }}</span><span class="location-state-label">{{ pointFor(selectedTarget || selectedStop) ? '可用于路线与导航' : '需要处理' }}</span></div><small v-if="pointFor(selectedTarget || selectedStop)">{{ pointFor(selectedTarget || selectedStop)?.crs }} · {{ pointFor(selectedTarget || selectedStop)?.lat.toFixed(6) }}, {{ pointFor(selectedTarget || selectedStop)?.lng.toFixed(6) }}</small><small v-else>暂无可靠坐标，路线和导航暂不可用。</small><small v-if="pointFor(selectedTarget || selectedStop)">来源：{{ locationSource(selectedTarget || selectedStop) }}</small><div v-if="!readOnlyView" class="detail-location-actions"><button class="text-action" type="button" @click="beginEditPoint">编辑名称/地址</button><button class="text-action" type="button" @click="openPointSearch(selectedTarget || selectedStop)">重新搜索</button><button class="text-action" type="button" :disabled="!mapReady" @click="startMapPickForPoint(selectedTarget || selectedStop)">地图选点</button></div></div>
                <section v-if="!selectedSubStop" class="detail-route-participation" :class="{ excluded: selectedStop.exclude_from_route }"><div><strong>路线规划</strong><small>{{ selectedStop.exclude_from_route ? '此规划点仍会显示在地图和行程中，但生成路线时会跳过。' : '此规划点会作为路线途经点参与生成。' }}</small></div><button v-if="!readOnlyView" type="button" :aria-pressed="selectedStop.exclude_from_route ? 'true' : 'false'" @click="toggleRouteExclusion">{{ selectedStop.exclude_from_route ? '加入路线' : '排除路线' }}</button></section><div class="detail-primary-actions"><button class="detail-navigation-button" type="button" :disabled="!pointFor(selectedTarget || selectedStop)" @click="openNavigation('amap')"><IonIcon :icon="navigateOutline" /> 高德导航</button><button class="detail-navigation-button" type="button" :disabled="!pointFor(selectedTarget || selectedStop)" @click="openNavigation('baidu')"><IonIcon :icon="navigateOutline" /> 百度导航</button><button class="detail-navigation-button" type="button" :disabled="!pointFor(selectedTarget || selectedStop)" @click="addStopToMonitor(selectedTarget || selectedStop)"><IonIcon :icon="notificationsOutline" /> 监控时机</button></div>
                <div class="detail-weather">
                  <IonIcon :icon="sunnyOutline" />
                  <span class="weather-text-wrap">
                    <strong class="weather-title">
                      <span v-if="weatherDetails(selectedTarget || selectedStop)?.currentOnly" class="weather-live-chip">{{ weatherDetails(selectedTarget || selectedStop)?.liveText ? '当前 ' + weatherDetails(selectedTarget || selectedStop)?.liveText : '暂无当前天气' }}</span>
                      <template v-else>
                        <span v-if="weatherDetails(selectedTarget || selectedStop)?.liveText" class="weather-live-chip">当前 {{ weatherDetails(selectedTarget || selectedStop)?.liveText }}</span>
                        <span class="weather-forecast-str">{{ weatherDetails(selectedTarget || selectedStop) ? (weatherDetails(selectedTarget || selectedStop)?.condition + (weatherDetails(selectedTarget || selectedStop)?.rangeText ? ' · ' + weatherDetails(selectedTarget || selectedStop)?.rangeText : '')) : '暂无天气快照' }}</span>
                      </template>
                    </strong>
                    <span v-if="!weatherDetails(selectedTarget || selectedStop)?.currentOnly && weatherDetails(selectedTarget || selectedStop)?.metricsText" class="weather-metrics-line">
                      {{ weatherDetails(selectedTarget || selectedStop)?.metricsText }}
                    </span>
                    <small v-if="weatherUpdatedAt(selectedTarget || selectedStop)">
                      <span v-if="weatherDetails(selectedTarget || selectedStop)?.provider">{{ weatherDetails(selectedTarget || selectedStop)?.provider }} · </span>更新于 {{ weatherUpdatedAt(selectedTarget || selectedStop) }}
                    </small>
                  </span>
                  <button v-if="canOpenWeatherDetail" class="detail-weather-more" type="button" :disabled="!pointFor(selectedTarget || selectedStop)" @click="openWeatherDetailForStop(selectedTarget || selectedStop)">
                    <IonIcon :icon="timeOutline" aria-hidden="true" /><span>逐时气象</span>
                  </button>
                  <button v-if="!readOnlyView" type="button" :disabled="weatherLoading || weatherBatchLoading || !pointFor(selectedTarget || selectedStop)" @click="refreshWeather">{{ weatherLoading ? '查询中…' : '刷新' }}</button>
                </div>
                <section v-if="!selectedSubStop" class="detail-section"><div class="section-title-row"><h2>子规划点 <span>{{ selectedStop.children?.length || 0 }}</span></h2><button v-if="!readOnlyView" class="text-action" type="button" @click="openChildSearch(selectedStop)">添加</button></div><p v-if="selectedStop.children?.length" class="detail-section-help">点击子点进入下一层，返回箭头会回到主规划点。</p><div v-if="selectedStop.children?.length" class="detail-child-list"><button v-for="child in selectedStop.children" :key="child.id" type="button" class="detail-child-row" @click="selectSubStop(child, selectedStop)"><span class="child-number">{{ child.sequence }}</span><span><strong>{{ child.title }}</strong><small>{{ stopDate(child) }} · {{ child.address || '地址待补充' }}</small><span class="planning-point-badge-row"><em class="planning-point-kind-badge" :style="{ '--kind-color': planningPointCategoryColor(child.kind) }">{{ planningPointCategoryLabel(child.kind) }}</em><em class="stop-location-badge" :class="{ missing: !pointFor(child) }">{{ locationStatus(child) }}</em></span></span><span>›</span></button></div><button v-if="!readOnlyView" class="add-place-action" type="button" @click="openChildSearch(selectedStop)"><IonIcon :icon="searchOutline" /> 添加子规划点</button></section>
                <button v-else class="detail-parent-button" type="button" @click="navigateBackFromSubStop">‹ 返回主规划点：{{ selectedStop.title }}</button>
                <section class="detail-section"><div class="section-title-row"><h2>地点说明与时间</h2><div v-if="!readOnlyView" class="section-actions"><button class="text-action" type="button" @click="beginEditDescription">{{ descriptionEditing ? '编辑中' : '编辑规划点' }}</button><button v-if="descriptionEditing" class="text-action" type="button" @click="openDescriptionFullscreen">全屏</button></div></div><template v-if="descriptionEditing && !readOnlyView"><div class="detail-time-editor"><div class="detail-time-editor-heading"><strong>时间窗口</strong><small>到达和离开时间均为可选，留空表示未设置</small></div><div class="detail-time-fields"><label>到达<input v-model="arrivalTimeDraft" type="time" /></label><label>离开<input v-model="departureTimeDraft" type="time" /></label></div></div><MarkdownEditor v-model="descriptionDraft" v-model:mode="descriptionEditorMode" :preview-html="renderMarkdown(descriptionDraft)" :rows="7" editor-label="MARKDOWN" preview-label="地点说明预览" editor-aria-label="地点说明 Markdown 原始文本" placeholder="补充门票、开放时间、行程备注等信息" /><div class="editor-actions"><button class="secondary-action compact-action" type="button" @click="cancelEditDescription">取消</button><button class="primary-action compact-action" type="button" :disabled="descriptionSaving" @click="saveDescription">{{ descriptionSaving ? '保存中…' : '保存规划点' }}</button></div></template><div v-else-if="selectedTarget?.description_markdown" class="markdown" v-html="renderMarkdown(selectedTarget.description_markdown)"></div><p v-else class="muted">{{ shareMode ? '暂无地点说明。' : '暂无地点说明，点击“编辑说明与时间”添加。' }}</p></section>
                <button v-if="!readOnlyView" class="detail-danger-button" type="button" @click="deletePlanningPoint(selectedTarget || selectedStop)">删除{{ selectedSubStop ? '子规划点' : '规划点' }}</button>
              </div>
            </aside>

            <header class="workspace-topbar">
              <button v-if="ownerWorkspace" class="workspace-back" type="button" aria-label="返回行程列表" @click="navigateBackToList"><span>‹</span><small>行程</small></button>
              <div class="workspace-title"><strong>{{ historyTitle }}</strong><span>{{ historyDateRange || '地图工作区' }}</span></div>
              <div class="workspace-top-actions">
                <button class="workspace-tool-trigger" type="button" :aria-expanded="mobileMapToolsOpen" aria-label="打开地图选项" @click="toggleMobileMapTools"><IonIcon :icon="mapOutline" /><span>地图选项</span></button>
                <button v-if="isAdmin" class="workspace-more" type="button" aria-label="打开更多操作" @click="openSettings"><span>⋯</span></button>
              </div>
            </header>

            <div v-if="tripDocument" class="workspace-status"><span class="status-dot" :class="{ ready: keyConfigured && mapReady && !mapError }"></span><span>{{ !keyConfigured ? '离线数据可用' : mapError ? mapProviderLabel + '不可用' : mapReady ? mapProviderLabel + '已连接' : mapProviderLabel + '加载中' }} · {{ visibleStops.length }} 个规划点<span v-if="unlocatedMainStops.length"> · 待定位 {{ unlocatedMainStops.length }}</span></span></div>

            <div v-if="mobileMapToolsOpen" class="map-tools-backdrop" @click="mobileMapToolsOpen = false"></div>
            <div v-if="mobileMapToolsOpen" class="map-tools-card" role="dialog" aria-label="地图选项">
              <div class="map-tools-heading"><div><span class="eyebrow">MAP OPTIONS</span><strong>地图选项</strong></div><button type="button" aria-label="关闭地图选项" @click="toggleMobileMapTools"><IonIcon :icon="closeOutline" /></button></div>
              <div class="map-tool-row"><span>底图 Provider</span><div class="provider-segment"><button type="button" :class="{ active: selectedMapProvider === 'amap' }" @click="setMapProvider('amap')">高德</button><button type="button" :class="{ active: selectedMapProvider === 'baidu' }" @click="setMapProvider('baidu')">百度</button></div></div>
              <div class="map-tool-row"><span>图层</span><div class="provider-segment layer-segment" role="group" aria-label="地图图层"><button type="button" :class="{ active: mapType === 'normal' }" :aria-pressed="mapType === 'normal'" @click="setMapType('normal')">标准图</button><button type="button" :class="{ active: mapType === 'satellite' }" :aria-pressed="mapType === 'satellite'" @click="setMapType('satellite')">卫星图</button></div></div>
              <div class="map-tool-row"><span>地图标签</span><div class="provider-segment label-segment" role="group" aria-label="地图标签显示模式"><button type="button" :class="{ active: mapLabelMode === 'auto' }" @click="setMapLabelMode('auto')">自动</button><button type="button" :class="{ active: mapLabelMode === 'always' }" @click="setMapLabelMode('always')">全部</button><button type="button" :class="{ active: mapLabelMode === 'none' }" @click="setMapLabelMode('none')">隐藏</button></div></div>
              <p class="map-tool-hint">{{ mapLabelMode === 'auto' ? '自动：有空间时显示，密集时自动防重叠' : mapLabelMode === 'always' ? '全部：始终展开全部地名与路线标签' : '隐藏：仅保留图钉，隐藏浮动文字' }}</p>
              <div v-if="isAdmin && photoStatus?.enabled" class="map-tool-row"><span>行程照片</span><div class="provider-segment"><button type="button" :class="{ active: tripMapShowPhotos }" :aria-pressed="tripMapShowPhotos" @click="toggleTripMapPhotos(true)">显示 ({{ tripMapPhotoMatches.length }})</button><button type="button" :class="{ active: !tripMapShowPhotos }" :aria-pressed="!tripMapShowPhotos" @click="toggleTripMapPhotos(false)">隐藏</button></div></div>
              <p v-if="tripMapShowPhotos && isAdmin" class="map-tool-hint">按行程时区匹配日期前后 1 天的定位照片。</p>
              <div v-if="tripDocument" class="map-category-legend" aria-label="规划点标签颜色图例"><span v-for="category in planningPointCategoryOptions" :key="category.value" :style="{ '--kind-color': planningPointCategoryColor(category.value) }"><i aria-hidden="true"></i>{{ category.label }}</span></div>
               <button v-if="!readOnlyView" class="map-pick-action" type="button" :disabled="!mapReady || !tripDocument" @click="toggleMapPick"><IonIcon :icon="mapOutline" /> {{ mapPickMode ? mapPickTargetID ? '取消更新选点' : '取消地图选点' : '地图选点' }}</button>
            </div>

            <section v-if="error || tripDetailsNotice || historyView || (shareNoticeVisible && shareURL)" class="map-notices redesign-notices">
              <div v-if="historyView" class="history-readonly-banner"><span><strong>历史版本 · 只读</strong><small>{{ historyView.label || '保存于 ' + formatDateTime(historyView.created_at) }} · 工作版本 {{ historyView.source_revision }}</small></span><button type="button" @click="exitTripHistory">返回当前版本</button></div>
              <div v-if="error" class="global-error"><IonIcon :icon="cloudOfflineOutline" /><span>{{ error }}</span><button type="button" class="notice-close-btn" aria-label="关闭错误提示" @click="closeError">×</button></div>
              <div v-if="tripDetailsNotice" class="global-notice"><IonIcon :icon="createOutline" /><span>{{ tripDetailsNotice }}</span><button type="button" class="notice-close-btn" aria-label="关闭提示" @click="closeNotice">×</button></div>
              <div v-if="shareNoticeVisible && shareURL && isAdmin" class="share-banner">
                <div class="share-banner-top">
                  <div class="share-banner-meta">
                    <strong>{{ shareNoticeTitle }}</strong>
                    <span v-if="shareExpiresAt" class="share-expiry-pill">有效期至 {{ formatDateTime(shareExpiresAt) }}</span>
                    <span v-else class="permanent-badge">永久有效</span>
                  </div>
                  <button type="button" class="notice-close-btn" aria-label="关闭分享提示" @click="dismissShareNotice">×</button>
                </div>
                <div class="share-banner-link-row">
                  <a :href="shareURL" target="_blank" rel="noopener noreferrer" class="share-banner-link" :title="shareURL">
                    <span class="share-banner-link-text">{{ shareURL }}</span>
                    <span class="share-banner-open-icon">↗</span>
                  </a>
                  <small v-if="shareCopyMessage" class="share-copy-feedback">{{ shareCopyMessage }}</small>
                </div>
                <div class="share-actions">
                  <button type="button" class="share-btn-primary" @click="copyShareURL">复制链接</button>
                  <button type="button" @click="openShareModal">分享设置</button>
                  <button type="button" @click="openTripPoster">生成海报</button>
                  <button type="button" @click="openTripAnimation">路线动画</button>
                  <button v-if="shareID" type="button" class="share-btn-danger" @click="revokeShare">撤销</button>
                </div>
              </div>
            </section>
          </section>
        </main>
      </div>

      <div v-if="pointEditorOpen && !readOnlyView" class="modal-backdrop point-editor-backdrop" @click.self="cancelEditPoint"><section class="modal-panel point-editor-panel" role="dialog" aria-modal="true" aria-labelledby="point-editor-title" aria-describedby="point-editor-description"><header class="point-editor-header"><div><p class="eyebrow">POINT EDITOR</p><h2 id="point-editor-title">编辑规划点</h2><p id="point-editor-description">名称、地址和坐标分开处理；不会因为改名而替换位置。</p></div><button class="modal-close" type="button" :disabled="pointEditorSaving" aria-label="关闭规划点编辑" @click="cancelEditPoint">×</button></header><form id="point-editor-form" class="point-editor-form" @submit.prevent="savePointDetails"><label>规划点名称<input ref="pointEditorTitleInput" v-model="pointEditorTitleDraft" maxlength="200" required placeholder="例如：西湖断桥" /></label><label>地址或补充定位线索<input v-model="pointEditorAddressDraft" maxlength="500" placeholder="用于确认候选，不会自动猜坐标" /></label><label class="select-field">规划点标签<UiSelect v-model="pointEditorKindDraft" aria-label="规划点标签" :options="planningPointCategoryOptions" /></label><section class="point-editor-location" :class="{ missing: !pointEditorPoint() }"><div class="point-editor-location-head"><div><strong>{{ pointEditorLocationStatus() }}</strong><small v-if="pointEditorPoint()">{{ pointEditorPoint()?.crs }} · {{ pointEditorPoint()?.lat.toFixed(6) }}, {{ pointEditorPoint()?.lng.toFixed(6) }}</small><small v-else>没有可靠坐标，路线与导航暂不可用。</small></div><span class="location-state-label">{{ pointEditorPoint() ? '已保存' : '待处理' }}</span></div><small v-if="pointEditorPoint()">来源：{{ pointEditorLocationSource() }}</small><p v-else>请从候选中选择一个明确地点，或在地图上点击准确位置。不会根据数字外观补造 CRS。</p><div class="point-editor-location-actions"><button class="secondary-action compact-action" type="button" @click="openPointSearchFromEditor">重新搜索候选</button><button class="secondary-action compact-action" type="button" :disabled="!mapReady" @click="startMapPickFromEditor">地图选点更新</button></div></section><p class="point-editor-note">重新搜索或地图选点会清除受影响的路线和该点天气；保存名称和地址本身不会改变路线。</p><p v-if="error" class="point-editor-error" role="alert">{{ error }}</p><div class="point-editor-related"><span><strong>更多编辑</strong><small>说明、时间窗口、日期、顺序和删除仍在详情页中管理。</small></span><button class="text-action" type="button" @click="beginEditDescriptionFromPointEditor">编辑说明与时间</button></div></form><div class="modal-actions point-editor-actions"><button type="button" :disabled="pointEditorSaving" @click="cancelEditPoint">取消</button><button class="primary" type="submit" form="point-editor-form" :disabled="pointEditorSaving || !pointEditorTitleDraft.trim()">{{ pointEditorSaving ? '保存中…' : '保存名称和地址' }}</button></div></section></div>
      <div v-if="descriptionFullscreen && descriptionEditing && !readOnlyView" class="fullscreen-editor-backdrop"><section class="fullscreen-editor" role="dialog" aria-modal="true" aria-labelledby="fullscreen-description-title"><header><h2 id="fullscreen-description-title">编辑规划点信息</h2><button class="modal-close" type="button" aria-label="退出全屏编辑" @click="closeDescriptionFullscreen">×</button></header><MarkdownEditor class="fullscreen-markdown-editor" v-model="descriptionDraft" v-model:mode="descriptionEditorMode" :preview-html="renderMarkdown(descriptionDraft)" :rows="12" editor-label="MARKDOWN" preview-label="地点说明预览" editor-aria-label="地点说明 Markdown 原始文本" placeholder="补充门票、开放时间、行程备注等信息" /><div class="description-actions"><button class="text-button" type="button" @click="cancelEditDescription">取消</button><button class="primary-text-button" type="button" :disabled="descriptionSaving" @click="saveDescription">{{ descriptionSaving ? '保存中…' : '保存规划点' }}</button></div></section></div>
      <div v-if="tripDescriptionFullscreen && tripDescriptionEditing && !readOnlyView" class="fullscreen-editor-backdrop"><section class="fullscreen-editor" role="dialog" aria-modal="true" aria-labelledby="fullscreen-trip-description-title"><header><h2 id="fullscreen-trip-description-title">编辑行程总体说明</h2><button class="modal-close" type="button" aria-label="退出全屏编辑" @click="closeTripDescriptionFullscreen">×</button></header><MarkdownEditor class="fullscreen-markdown-editor" v-model="tripDescriptionDraft" v-model:mode="tripDescriptionEditorMode" :preview-html="renderMarkdown(tripDescriptionDraft)" :rows="12" editor-label="MARKDOWN" preview-label="行程说明预览" editor-aria-label="行程说明 Markdown 原始文本" placeholder="补充整个行程的背景、节奏和注意事项" /><div class="description-actions"><button class="text-button" type="button" @click="cancelEditTripDescription">取消</button><button class="primary-text-button" type="button" :disabled="tripDescriptionSaving" @click="saveTripDescription">{{ tripDescriptionSaving ? '保存中…' : '保存说明' }}</button></div></section></div>
      <div v-if="mapPickOpen" class="modal-backdrop" @click.self="cancelMapPick">
        <section class="modal-panel map-pick-panel" role="dialog" aria-modal="true" aria-labelledby="map-pick-title">
          <button class="modal-close" aria-label="取消添加" @click="cancelMapPick">×</button>
          <p class="eyebrow">MAP POINT</p>
          <h2 id="map-pick-title">
            {{
              mapPickTargetID ? '更新规划点位置' :
              mapPickKind === 'substop' ? '添加子规划点' :
              (mapPickTitle && mapPickTitle !== '地图地点') ? '添加地点到行程' : '保存地图选点'
            }}
          </h2>
          <p class="map-pick-coordinate">{{ mapPickLocation?.crs }} · {{ mapPickLocation?.lat.toFixed(6) }}, {{ mapPickLocation?.lng.toFixed(6) }}</p>
          <p class="map-pick-context">
            {{
              mapPickTargetID ? '点击保存后会替换当前坐标，并清除受影响的路线和天气。' :
              (mapPickKind === 'substop' && mapPickParentStopTitle) ?
                ('确认将地图上的「' + (mapPickTitle || '此地点') + '」添加为「' + mapPickParentStopTitle + '」的子规划点吗？') :
              (mapPickTitle && mapPickTitle !== '地图地点') ?
                ('确认将地图上的「' + mapPickTitle + '」添加至当前规划吗？') :
              '确认将该地图地点添加至当前规划吗？'
            }}
          </p>
          <label>地点名称<input v-model="mapPickTitle" required autofocus placeholder="请输入地点名称" /></label>
          <label>地址或备注（可选）<input v-model="mapPickAddress" placeholder="补充位置说明" /></label>
          <label class="select-field">规划点标签<UiSelect v-model="mapPickCategory" aria-label="规划点标签" :options="planningPointCategoryOptions" /></label>

          <!-- 仅在新增地点（非更新坐标）时显示级别分段器与关联设置 -->
          <template v-if="!mapPickTargetID">
            <div class="map-pick-segment-row">
              <span>规划点类型</span>
              <div class="provider-segment">
                <button
                  type="button"
                  :class="{ active: mapPickKind === 'stop' }"
                  @click="mapPickKind = 'stop'"
                >
                  主规划点
                </button>
                <button
                  type="button"
                  :class="{ active: mapPickKind === 'substop' }"
                  :disabled="!mapPickAvailableParentStops.length"
                  @click="mapPickKind = 'substop'"
                >
                  子规划点 {{ mapPickAvailableParentStops.length ? '' : '(当天无主点)' }}
                </button>
              </div>
            </div>

            <label class="select-field">
              加入日期
              <UiSelect v-model="mapPickDayID" aria-label="加入日期" :options="tripDayOptions" />
            </label>

            <label v-if="mapPickKind === 'substop'" class="select-field">
              所属主规划点
              <UiSelect
                v-model="mapPickParentStopId"
                aria-label="所属主规划点"
                :options="mapPickParentStopOptions"
              />
            </label>
          </template>

          <p v-if="error" class="modal-form-error" role="alert">{{ error }}</p>
          <div class="modal-actions">
            <button type="button" @click="cancelMapPick">取消</button>
            <button
              type="button"
              class="primary"
              :disabled="actionLoading || !mapPickTitle.trim() || (mapPickKind === 'substop' && !mapPickParentStopId)"
              @click="saveMapPick"
            >
              {{ actionLoading ? '保存中…' : mapPickTargetID ? '更新规划点' : mapPickKind === 'substop' ? '确认添加为子点' : '确认添加' }}
            </button>
          </div>
        </section>
      </div>
      <div v-if="tripDetailsEditing && !readOnlyView" class="modal-backdrop trip-details-backdrop" @click.self="cancelEditTripDetails">
        <section class="modal-panel trip-details-panel" role="dialog" aria-modal="true" aria-labelledby="trip-details-title">
          <header class="trip-details-header"><div><p class="eyebrow">TRIP DETAILS</p><h2 id="trip-details-title">编辑行程信息</h2><p>名称和日期会作为一次更改保存。</p></div><button class="modal-close" type="button" :disabled="tripDetailsSaving" aria-label="关闭编辑行程信息" @click="cancelEditTripDetails">×</button></header>
          <form class="trip-details-form" @submit.prevent="saveTripDetails">
            <div class="trip-details-field-head"><label>行程名称<input ref="tripDetailsTitleInput" v-model="tripDetailsTitleDraft" maxlength="120" required placeholder="例如：杭州春日慢游" /></label><span>{{ tripDetailsTitleCount }}/120</span></div>
            <div class="trip-details-date-grid"><label>开始日期<input v-model="tripDetailsStartDateDraft" type="date" required /></label><label>结束日期<input v-model="tripDetailsEndDateDraft" type="date" :min="tripDetailsStartDateDraft" required /></label></div>
            <div class="trip-details-duration"><strong v-if="tripDetailsDayCount > 0">共 {{ tripDetailsDayCount }} 天</strong><strong v-else>日期范围待确认</strong><span>日期按本地日历计算，最多支持 60 天</span></div>
            <p v-if="tripDetailsDateError" class="trip-details-error" role="alert">{{ tripDetailsDateError }}</p>
            <div v-if="tripDetailsBlockingDays.length" class="trip-details-error" role="alert"><strong>不能缩短到当前日期范围</strong><span v-for="day in tripDetailsBlockingDays" :key="day.id">{{ formatDate(day.date) }} 仍有 {{ planningPointCount(day) }} 个规划点。</span><small>请先移动这些规划点，或恢复结束日期。</small></div>
            <p v-if="tripDetailsDateHint" class="trip-details-hint"><IonIcon :icon="createOutline" /> {{ tripDetailsDateHint }}</p>
            <div class="trip-details-atlas-toggle">
              <label class="atlas-checkbox-label">
                <input type="checkbox" v-model="tripDetailsShowInAtlasDraft" />
                <span class="atlas-checkbox-text">
                  <strong>在足迹漫游中汇总显示此行程</strong>
                  <small>开启后，本行程的轨迹路线与代表性地标将汇聚在全景“足迹漫游”总图中</small>
                </span>
              </label>
            </div>
            <p v-if="tripDetailsDateChanged" class="trip-details-note">日期变化后，受影响规划点的天气快照会清除；已有路线不会自动重新规划。</p>
            <div class="modal-actions"><button type="button" :disabled="tripDetailsSaving" @click="cancelEditTripDetails">取消</button><button class="primary" type="submit" :disabled="!tripDetailsCanSave">{{ tripDetailsSaving ? '保存中…' : '保存更改' }}</button></div>
          </form>
        </section>
      </div>
      <div v-if="historyOpen && ownerWorkspace" class="modal-backdrop trip-history-backdrop" @click.self="historyOpen = false">
        <section class="modal-panel trip-history-panel" role="dialog" aria-modal="true" aria-labelledby="trip-history-title">
          <header class="trip-history-header"><div><p class="eyebrow">VERSION HISTORY</p><h2 id="trip-history-title">版本历史</h2><p>普通编辑不会自动记录，只有你主动保存的当前版本才会出现在这里。</p></div><button class="modal-close" type="button" aria-label="关闭版本历史" @click="historyOpen = false">×</button></header>
          <div class="trip-history-current"><div><span class="eyebrow">CURRENT VERSION</span><strong>{{ selected?.title || tripDocument?.title || '当前行程' }}</strong><small>{{ historyDateRange || '当前日期范围' }} · 工作版本 {{ selected?.revision || '—' }}</small></div><span class="history-current-tag">当前</span></div>
          <form class="trip-history-save-form" @submit.prevent="saveTripHistory"><label>版本说明 <span>可选</span><input v-model="historyLabelDraft" maxlength="120" placeholder="例如：出发前最终版" /></label><button class="primary-action" type="submit" :disabled="historySaving || !selected"><span v-if="historySaving">保存中…</span><span v-else>保存当前版本</span></button></form>
          <p v-if="historyError" class="trip-history-error" role="alert">{{ historyError }}</p>
          <p v-if="historyMessage" class="trip-history-message" role="status">{{ historyMessage }}</p>
          <div v-if="historyLoading" class="trip-history-loading"><span class="loading-dot"></span><span>正在读取版本历史…</span></div>
          <div v-else-if="!historyEntries.length" class="trip-history-empty"><span class="history-empty-mark">↶</span><strong>还没有历史版本</strong><p>保存当前状态后，可以随时回来查看它。删除历史版本不会影响当前行程。</p></div>
          <div v-else class="trip-history-list">
            <article v-for="version in historyEntries" :key="version.history_id || version.id" class="trip-history-item"><div class="trip-history-item-main"><strong>{{ version.label || '保存于 ' + formatDateTime(version.created_at) }}</strong><span>{{ formatDateRange(version.start_date, version.end_date) }} · 工作版本 {{ version.source_revision }}</span><small>{{ version.title }} · {{ formatDateTime(version.created_at) }}</small></div><div class="trip-history-item-actions"><button class="secondary-action compact-action" type="button" :disabled="historyLoading || Boolean(historyRestoringID)" @click="viewTripHistory(version)">查看</button><button class="history-restore-action" type="button" :disabled="Boolean(historyRestoringID) || historyDeletingID === (version.history_id || version.id)" @click="restoreTripHistory(version)">{{ historyRestoringID === (version.history_id || version.id) ? '覆盖中…' : '覆盖当前' }}</button><button class="danger-text-action" type="button" :disabled="Boolean(historyRestoringID) || historyDeletingID === (version.history_id || version.id)" @click="deleteTripHistory(version)">{{ historyDeletingID === (version.history_id || version.id) ? '删除中…' : '删除' }}</button></div></article>
          </div>
        </section>
      </div>
      <div v-if="newTripOpen && canCreateTrips" class="new-trip-backdrop" @click.self="newTripOpen = false">
        <section class="new-trip-window" role="dialog" aria-modal="true" aria-labelledby="new-trip-title">
          <aside class="new-trip-hero"><span class="new-trip-mark">✦</span><p class="eyebrow">START A JOURNEY</p><h2>把下一段路，<br />放到地图上。</h2><p>先建立一个轻量的行程容器，之后再逐日添加地点、说明和路线。</p><div class="new-trip-hero-orbit"></div></aside>
          <div class="new-trip-form-area"><header class="new-trip-header"><div><p class="eyebrow">NEW JOURNEY</p><h2 id="new-trip-title">新建旅行规划</h2><p>创建后会先保存为草稿，你可以稍后继续完善。</p></div><button class="settings-close" type="button" aria-label="关闭新建行程" @click="newTripOpen = false">×</button></header><div class="new-trip-steps"><span class="active"><b>01</b> 基本信息</span><span><b>02</b> 规划地点</span><span><b>03</b> 生成路线</span></div><form class="new-trip-form" @submit.prevent="createTrip"><label>规划名称<input v-model="newTitle" maxlength="120" required placeholder="例如：甘南自驾" /></label><div class="new-trip-date-grid"><label>开始日期<input v-model="newStartDate" type="date" required /></label><label>结束日期<input v-model="newEndDate" type="date" required /></label></div><label>时区<input v-model="newTimezone" placeholder="Asia/Shanghai" required /></label><label>总体说明 <span class="optional-label">可选 · 支持 Markdown</span><textarea v-model="newDescription" rows="5" placeholder="写下这次旅行的背景、节奏和注意事项"></textarea></label><div class="new-trip-actions"><button class="secondary-action" type="button" @click="newTripOpen = false">取消</button><button class="primary-action" type="submit" :disabled="actionLoading"><IonIcon :icon="addOutline" /> {{ actionLoading ? '创建中…' : '创建草稿' }}</button></div></form></div>
        </section>
      </div>
      <div v-if="false && newTripOpen" class="modal-backdrop" @click.self="newTripOpen = false"><section class="modal-panel" role="dialog" aria-modal="true" aria-labelledby="new-trip-title"><button class="modal-close" aria-label="关闭" @click="newTripOpen = false">×</button><p class="eyebrow">NEW JOURNEY</p><h2 id="new-trip-title">新建旅行规划</h2><form @submit.prevent="createTrip"><label>规划名称<input v-model="newTitle" maxlength="120" required /></label><div class="form-grid"><label>开始日期<input v-model="newStartDate" type="date" required /></label><label>结束日期<input v-model="newEndDate" type="date" required /></label></div><label>时区<input v-model="newTimezone" placeholder="Asia/Shanghai" required /></label><label>总体说明（Markdown）<textarea v-model="newDescription" rows="5" placeholder="写下这次旅行的总体说明"></textarea></label><div class="modal-actions"><button type="button" @click="newTripOpen = false">取消</button><button class="primary" type="submit" :disabled="actionLoading">创建草稿</button></div></form></section></div>
      <div v-if="settingsOpen && ownerWorkspace && isAdmin" class="settings-backdrop" @click.self="settingsOpen = false">
        <section class="settings-window" role="dialog" aria-modal="true" aria-labelledby="settings-title">
          <header class="settings-header">
            <div><p class="eyebrow">JOURNEYIN / SETTINGS</p><h2 id="settings-title">设置</h2><p>把服务连接、地图能力和外观偏好集中到一个设置工作区。</p></div>
            <button class="settings-close" type="button" aria-label="关闭设置" @click="settingsOpen = false">×</button>
          </header>
          <div class="settings-layout">
            <nav class="settings-nav" aria-label="设置分区">
              <button type="button" :class="{ active: settingsSection === 'appearance' }" @click="settingsSection = 'appearance'"><span class="settings-nav-icon">☼</span><span>外观</span><small>主题与阅读</small></button>
              <button type="button" :class="{ active: settingsSection === 'connection' }" @click="settingsSection = 'connection'"><span class="settings-nav-icon">↗</span><span>连接</span><small>服务与令牌</small></button>
              <button type="button" :class="{ active: settingsSection === 'maps' }" @click="settingsSection = 'maps'"><span class="settings-nav-icon">⌖</span><span>地图</span><small>Provider 与 Key</small></button>
              <button type="button" :class="{ active: settingsSection === 'weather' }" @click="settingsSection = 'weather'"><span class="settings-nav-icon"><IonIcon :icon="partlySunnyOutline" /></span><span>天气服务</span><small>彩云与 15 天预报</small></button>
              <button type="button" :class="{ active: settingsSection === 'photos' }" @click="settingsSection = 'photos'"><span class="settings-nav-icon"><IonIcon :icon="imageOutline" /></span><span>足迹相册</span><small>相册扫描目录</small></button>
              <button type="button" :class="{ active: settingsSection === 'search' }" @click="settingsSection = 'search'"><span class="settings-nav-icon">⌕</span><span>地点检索</span><small>搜索优先级</small></button>
              <button type="button" :class="{ active: settingsSection === 'sharing' }" @click="settingsSection = 'sharing'"><span class="settings-nav-icon">↗</span><span>分享</span><small>链接与权限</small></button>
              <button v-if="isAdmin" type="button" :class="{ active: settingsSection === 'users' }" @click="openUserManagement"><span class="settings-nav-icon">♙</span><span>用户管理</span><small>账号与行程权限</small></button>
              <button type="button" :class="{ active: settingsSection === 'mcp' }" @click="settingsSection = 'mcp'"><span class="settings-nav-icon">◇</span><span>MCP</span><small>Agent 连接</small></button>
              <button type="button" :class="{ active: settingsSection === 'about' }" @click="settingsSection = 'about'"><span class="settings-nav-icon">ⓘ</span><span>关于</span><small>版本与项目</small></button>
            </nav>
            <div class="settings-body">
              <section v-if="settingsSection === 'appearance'" class="settings-page-section">
                <div class="settings-section-heading"><span class="eyebrow">APPEARANCE</span><h3>外观与主题</h3><p>主题默认跟随系统，也可以在这里固定为浅色或深色。</p></div>
                <div class="settings-choice-grid"><button type="button" :class="{ selected: theme === 'system' }" :aria-pressed="theme === 'system'" @click="setTheme('system')"><strong>跟随系统</strong><small>根据设备的浅色/深色偏好自动切换</small></button><button type="button" :class="{ selected: theme === 'light' }" :aria-pressed="theme === 'light'" @click="setTheme('light')"><strong>浅色</strong><small>固定使用浅色主题</small></button><button type="button" :class="{ selected: theme === 'dark' }" :aria-pressed="theme === 'dark'" @click="setTheme('dark')"><strong>深色</strong><small>固定使用深色主题</small></button></div>
                <section class="appearance-palette-group" aria-label="浅色背景预设">
                  <div class="appearance-palette-heading"><strong>浅色背景</strong><small>跟随系统或固定浅色时生效</small></div>
                  <div class="appearance-palette-grid">
                    <button type="button" class="appearance-palette-card" :class="{ selected: lightPalette === 'paper' }" :aria-pressed="lightPalette === 'paper'" @click="setLightPalette('paper')"><span class="appearance-palette-swatch palette-paper"><i></i><b></b></span><span class="appearance-palette-copy"><strong>暖纸白</strong><small>保留当前暖白风格</small></span></button>
                    <button type="button" class="appearance-palette-card" :class="{ selected: lightPalette === 'cloud' }" :aria-pressed="lightPalette === 'cloud'" @click="setLightPalette('cloud')"><span class="appearance-palette-swatch palette-cloud"><i></i><b></b></span><span class="appearance-palette-copy"><strong>云雾白</strong><small>中性、清爽的浅白</small></span></button>
                    <button type="button" class="appearance-palette-card" :class="{ selected: lightPalette === 'mist' }" :aria-pressed="lightPalette === 'mist'" @click="setLightPalette('mist')"><span class="appearance-palette-swatch palette-mist"><i></i><b></b></span><span class="appearance-palette-copy"><strong>浅雾灰</strong><small>稍深一档的中性灰</small></span></button>
                  </div>
                </section>
                <section class="appearance-palette-group" aria-label="深色背景预设">
                  <div class="appearance-palette-heading"><strong>深色背景</strong><small>跟随系统或固定深色时生效</small></div>
                  <div class="appearance-palette-grid">
                    <button type="button" class="appearance-palette-card" :class="{ selected: darkPalette === 'graphite' }" :aria-pressed="darkPalette === 'graphite'" @click="setDarkPalette('graphite')"><span class="appearance-palette-swatch palette-graphite"><i></i><b></b></span><span class="appearance-palette-copy"><strong>石墨灰</strong><small>推荐 · 均衡的中性深灰</small></span></button>
                    <button type="button" class="appearance-palette-card" :class="{ selected: darkPalette === 'near-black' }" :aria-pressed="darkPalette === 'near-black'" @click="setDarkPalette('near-black')"><span class="appearance-palette-swatch palette-near-black"><i></i><b></b></span><span class="appearance-palette-copy"><strong>近黑灰</strong><small>更接近黑色，适合暗环境</small></span></button>
                    <button type="button" class="appearance-palette-card" :class="{ selected: darkPalette === 'soft-charcoal' }" :aria-pressed="darkPalette === 'soft-charcoal'" @click="setDarkPalette('soft-charcoal')"><span class="appearance-palette-swatch palette-soft-charcoal"><i></i><b></b></span><span class="appearance-palette-copy"><strong>柔和炭灰</strong><small>亮度稍高的深灰背景</small></span></button>
                  </div>
                </section>
                <div class="settings-note"><span class="settings-note-mark">i</span><span>当前主题：<strong>{{ themeLabel }}</strong>。地图 Provider 的底图会保持各自的官方样式，JourneyIn 只对周围的工作区控件做主题适配。</span></div>
              </section>

              <section v-else-if="settingsSection === 'connection'" class="settings-page-section">
                <div class="settings-section-heading"><span class="eyebrow">CONNECTION</span><h3>服务端连接</h3><p>管理当前 JourneyIn 服务地址和兼容 API Token。</p></div>
                <div class="settings-form-grid"><label>当前服务地址<input v-model="serverURL" readonly /></label><label>兼容 REST API Token<input v-model="authTokenInput" type="password" placeholder="仅用于兼容旧客户端，可留空" autocomplete="off" /></label></div>
                <div class="settings-actions"><button class="secondary-action" type="button" @click="logout">清除令牌</button><button class="primary-action" type="button" @click="saveAuth">保存令牌</button></div>
                <p v-if="settingsMessage" class="settings-feedback">{{ settingsMessage }}</p>
              </section>

              <section v-else-if="settingsSection === 'maps'" class="settings-page-section">
                <div class="settings-section-heading"><span class="eyebrow">MAP PROVIDERS</span><h3>地图与路线</h3><p>选择默认 Provider，并分别管理浏览器端和服务端能力。</p></div>
                <div class="settings-card"><div class="settings-card-heading"><div><strong>默认地图 Provider</strong><small>用于没有单独地图偏好的新行程</small></div><span class="settings-status-dot"></span></div><label class="select-field">默认地图 Provider<UiSelect v-model="defaultMapProvider" aria-label="默认地图 Provider" :options="mapProviderOptions" /></label><p class="settings-help">单个行程已保存的地图偏好不会被覆盖；地图工作区仍可临时切换底图。</p><button class="primary-action" type="button" :disabled="settingsSaving" @click="saveDefaultMapProvider">{{ settingsSaving ? '保存中…' : '保存默认地图' }}</button></div>
                <div class="settings-card">
                  <div class="settings-card-heading">
                    <div>
                      <strong>轨迹线配色与高对比度</strong>
                      <small>自定义路线在地图上的渲染颜色与卫星图对比策略</small>
                    </div>
                  </div>
                  <div class="route-theme-options">
                    <button
                      v-for="preset in ROUTE_COLOR_PRESETS_LIST"
                      :key="preset.id"
                      type="button"
                      class="route-theme-btn"
                      :class="{ selected: routeColorTheme === preset.id }"
                      @click="setRouteColorTheme(preset.id)"
                    >
                      <span class="route-theme-dot" :style="{ backgroundColor: preset.normalColor }"></span>
                      <span class="route-theme-label">{{ preset.label }}</span>
                    </button>
                  </div>
                  <p class="settings-help">
                    {{ currentRouteThemeDesc }}
                  </p>
                  <label class="photo-match-toggle" style="margin-top: 14px;">
                    <span>
                      <strong>卫星图自动高对比度切换</strong>
                      <small>处于卫星图时，自动采用高对比度互补色（如落日暖橙）并强化深色边缘描边，防止在草原或山林中融于地貌背景。</small>
                    </span>
                    <input
                      type="checkbox"
                      :checked="routeSatelliteContrast"
                      @change="toggleRouteSatelliteContrast"
                    />
                  </label>
                </div>
                <div class="settings-provider-grid">
                  <article class="settings-card provider-card">
                    <div class="settings-card-heading">
                      <div>
                        <strong>高德地图</strong>
                        <small>JS API 2.0 / Web Service</small>
                      </div>
                      <span class="provider-status">{{ settingsData?.map?.amap?.js_key_configured ? 'JS 已配置' : '待配置' }}</span>
                    </div>
                    <p class="settings-status-line">
                      JS Key：<strong>{{ settingsData?.map?.amap?.js_key_configured ? '已配置' : '未配置' }}</strong><br />
                      服务端 Key：<strong>{{ settingsData?.map?.amap?.server_key_configured ? '已配置' : '未配置' }}</strong><br />
                      安全密钥：<strong>{{ settingsData?.map?.amap?.security_js_code_configured ? '已配置' : '未配置' }}</strong>
                    </p>
                    <label>
                      JS Key
                      <input v-model="amapJSKeyInput" type="password" placeholder="用于浏览器端地图" autocomplete="off" />
                    </label>
                    <label>
                      服务端 Key
                      <input v-model="amapServerKeyInput" type="password" placeholder="留空保持当前值" autocomplete="off" />
                    </label>
                    <label>
                      JS 安全密钥
                      <input v-model="amapSecurityJSCodeInput" type="password" placeholder="用于安全代理" autocomplete="off" />
                    </label>
                    <a href="https://console.amap.com/dev/key/app" target="_blank" rel="noopener noreferrer">申请/管理高德 Key ↗</a>
                  </article>

                  <article class="settings-card provider-card">
                    <div class="settings-card-heading">
                      <div>
                        <strong>百度地图</strong>
                        <small>JSAPI 4.0 / Web Service</small>
                      </div>
                      <span class="provider-status">{{ baiduKey ? '浏览器已配置' : '待配置' }}</span>
                    </div>
                    <p class="settings-status-line">
                      浏览器端 Key：<strong>{{ baiduKey ? '已配置' : '未配置' }}</strong><br />
                      服务端 Key：<strong>{{ settingsData?.map?.baidu?.server_key_configured ? '已配置' : '未配置' }}</strong>
                    </p>
                    <label>
                      浏览器端 Key
                      <input
                        v-model="baiduBrowserKeyInput"
                        type="password"
                        :placeholder="settingsData?.map?.baidu?.browser_key_configured ? '已配置，输入新 Key 可替换' : '用于浏览器端地图'"
                        autocomplete="off"
                      />
                    </label>
                    <label>
                      服务端 Key
                      <input v-model="baiduServerKeyInput" type="password" placeholder="留空保持当前值" autocomplete="off" />
                    </label>
                    <a href="https://lbsyun.baidu.com/apiconsole/key" target="_blank" rel="noopener noreferrer">申请/管理百度 Key ↗</a>
                  </article>
                </div>

                <div class="settings-card settings-footer-card">
                  <p class="settings-help">保存地图 Key 到数据库后，浏览器端 Key 会立即生效；服务端 Key 和安全密钥只返回配置状态，不会回显原文。</p>
                  <div class="settings-actions">
                    <button class="primary-action" type="button" :disabled="settingsSaving" @click="saveMapKeys">{{ settingsSaving ? '保存中…' : '保存地图 Key 到数据库' }}</button>
                  </div>
                </div><p v-if="settingsMessage" class="settings-feedback">{{ settingsMessage }}</p>
              </section>


              <section v-else-if="settingsSection === 'photos'" class="settings-page-section">
                <div class="settings-section-heading">
                  <span class="eyebrow">ATLAS PHOTOS</span>
                  <h3>足迹相册扫描目录</h3>
                  <p>配置本地或容器内的照片目录，自动提取拍摄时间与 GPS 地理信息并在足迹漫游中打点呈现。</p>
                </div>
                <div class="settings-card">
                  <div class="settings-card-heading">
                    <div>
                      <strong>相册扫描根目录 (Photos Directory)</strong>
                      <small>递归扫描所有子文件夹，支持 JPG、PNG、HEIC、WEBP、TIFF 等格式</small>
                    </div>
                    <span class="provider-status">{{ photoStatus?.enabled ? '已启用 (' + (photoStatus?.gps_photos || 0) + ' 处)' : '未启用' }}</span>
                  </div>
                  <label>
                    照片目录路径
                    <input
                      v-model="photosRootDirInput"
                      type="text"
                      placeholder="例如：D:/Photos 或 /photos (留空保存可清除)"
                      autocomplete="off"
                    />
                  </label>
                  <p class="settings-help">
                    若留空保存将清除配置；若宿主机配置了环境变量 <code>JOURNEYIN_PHOTOS_DIR</code>，将在未保存设置时自动生效。保存新目录后，系统将自动开始增量扫描并清理已失效点位。
                  </p>
                  <label class="photo-match-toggle">
                    <span><strong>按拍摄时间估算缺少 GPS 的位置</strong><small>只对同目录且有可靠 EXIF 拍摄时间的照片尝试匹配；不会修改原图。</small></span>
                    <input v-model="photoMatchMissingGPS" type="checkbox" />
                  </label>
                  <label class="select-field photo-match-window">最大匹配时间差<UiSelect v-model="photoMatchWindowMinutes" aria-label="照片最大匹配时间差" :options="photoMatchWindowOptions" :disabled="!photoMatchMissingGPS" /></label>
                  <label class="photo-match-toggle" style="margin-top: 10px;">
                    <span><strong>允许跨设备匹配位置</strong><small>开启后，允许使用同目录下其他带 GPS 信息的设备（如手机）的照片，为未带 GPS 的设备（如相机）估算拍摄位置；关闭时则严格限制必须为同一相机型号。</small></span>
                    <input v-model="photoMatchAcrossDevices" type="checkbox" :disabled="!photoMatchMissingGPS" />
                  </label>
                  <p class="settings-help">仅使用原本带 GPS 的照片作为参考；若拍摄时间前后的位置差异较大，则不推断。估算点会在地图与照片详情中明确标注。</p>
                  <div v-if="photoStatus?.enabled" class="settings-cache-row">
                    <span>已索引照片</span>
                    <strong>{{ photoStatus?.total_photos || 0 }} 张 (含 GPS：{{ photoStatus?.gps_photos || 0 }} 处)</strong>
                  </div>
                  <div v-if="photoStatus?.last_scan_at" class="settings-cache-row">
                    <span>最近扫描时间</span>
                    <small>{{ formatPhotoTime(photoStatus.last_scan_at) }}</small>
                  </div>
                  <div class="settings-actions">
                    <button class="primary-action" type="button" :disabled="settingsSaving" @click="savePhotosRootDir">
                      {{ settingsSaving ? '保存中…' : '保存照片设置' }}
                    </button>
                    <button
                      v-if="photoStatus?.enabled"
                      class="secondary-action"
                      type="button"
                      :disabled="photoSyncing || photoStatus?.scanning"
                      @click="triggerPhotoSync"
                    >
                      {{ photoSyncing || photoStatus?.scanning ? '扫描中…' : '立即增量重新扫描' }}
                    </button>
                  </div>
                </div>
                <p v-if="settingsMessage" class="settings-feedback">{{ settingsMessage }}</p>
              </section>

              <section v-else-if="settingsSection === 'weather'" class="settings-page-section">
                <div class="settings-section-heading">
                  <span class="eyebrow">WEATHER SERVICE</span>
                  <h3>天气服务与 16 天长预报</h3>
                  <p>解耦地图与天气能力，支持免 Key 开箱即用的 Open-Meteo 16 天全球预报，以及和风天气、彩云天气商业服务。</p>
                </div>
                <div class="settings-card">
                  <div class="settings-card-heading">
                    <div>
                      <strong>默认天气服务商</strong>
                      <small>行程规划点刷新天气时默认使用的气象服务源</small>
                    </div>
                    <span class="settings-status-dot"></span>
                  </div>
                  <label class="select-field">
                    默认天气服务商
                    <UiSelect v-model="defaultWeatherProvider" aria-label="默认天气服务商" :options="weatherProviderOptions" />
                  </label>
                  <p class="settings-help">智能自动模式下，配置和风或彩云后优先调用；未配置任何 Key 时，系统将自动使用 Open-Meteo 提供最高 16 天的免费全球逐日预报与降水数据。<br />🌟 <strong>专业天文气象增强</strong>：系统已内建集成 <strong>7Timer!（晴天钟）</strong> 作为自动伴随补充源。在查询主天气时，系统会自动连带获取前 3 天的高精大气视宁度（Seeing）与透明度（Transparency），无需在主天气源中二选一。</p>
                  <button class="primary-action" type="button" :disabled="settingsSaving" @click="saveDefaultWeatherProvider">{{ settingsSaving ? '保存中…' : '保存默认天气' }}</button>
                </div>

                <div class="settings-provider-grid">
                  <article class="settings-card provider-card">
                    <div class="settings-card-heading">
                      <div>
                        <strong>7Timer! (晴天钟)</strong>
                        <small>中科院/NOAA GFS · 伴随天文增强源</small>
                      </div>
                      <span class="provider-status" style="border-color: #24695c; color: #24695c;">自动并联增强</span>
                    </div>
                    <p class="settings-status-line">
                      工作模式：<strong>伴生增强源 (与主数据源并发查询)</strong><br />
                      核心维度：<strong>视宁度 (Seeing) · 透明度 (Transparency)</strong><br />
                      生效场景：<strong>临近 3 天行程点气象与星空摄影时机雷达</strong>
                    </p>
                    <p class="settings-help" style="margin-top: 0; min-height: 48px;">
                      作为专业补充信息源，在查询主天气时系统自动连带请求 7Timer ASTRO 产品，为规划点和观星雷达注入高精天文观测指标，免 Key 开箱即用。
                    </p>
                    <a href="http://www.7timer.info" target="_blank" rel="noopener noreferrer">访问 7Timer! 官网 ↗</a>
                  </article>

                  <article class="settings-card provider-card">
                    <div class="settings-card-heading">
                      <div>
                        <strong>Open-Meteo</strong>
                        <small>全球气象开放数据网格 · 16 天逐日预报</small>
                      </div>
                      <span class="provider-status">免 Key 开箱即用</span>
                    </div>
                    <p class="settings-status-line">
                      服务状态：<strong>可用 (全球覆盖)</strong><br />
                      预报跨度：<strong>最高 16 天逐日天气与降水</strong><br />
                      配置要求：<strong>零配置，无需申请 API Key</strong>
                    </p>
                    <p class="settings-help" style="margin-top: 0; min-height: 48px;">
                      基于各国家气象机构数值模式聚合，开箱即用，特别适合多天长途旅行的超长程逐日气象与降水预测。
                    </p>
                    <a href="https://open-meteo.com" target="_blank" rel="noopener noreferrer">访问 Open-Meteo 官网 ↗</a>
                  </article>

                  <article class="settings-card provider-card">
                    <div class="settings-card-heading">
                      <div>
                        <strong>和风天气 (QWeather)</strong>
                        <small>v7 / v1 API · 10~30 天每日预报</small>
                      </div>
                      <span class="provider-status">{{ settingsData?.weather?.qweather?.key_configured ? 'Key 已配置' : '待配置' }}</span>
                    </div>
                    <p class="settings-status-line">
                      API Key：<strong>{{ settingsData?.weather?.qweather?.key_configured ? '已配置' : '未配置' }}</strong><br />
                      专属 Host：<strong>{{ settingsData?.weather?.qweather?.host || 'api.qweather.com' }}</strong>
                    </p>
                    <label>
                      API Key
                      <input
                        v-model="qweatherKeyInput"
                        type="password"
                        :placeholder="settingsData?.weather?.qweather?.key_configured ? '已配置，输入新 Key 可替换' : '输入和风天气 API Key'"
                        autocomplete="off"
                      />
                    </label>
                    <label>
                      专属 API Host
                      <input
                        v-model="qweatherHostInput"
                        type="text"
                        placeholder="例如：xxxx.xy.qweatherapi.com (默认 api.qweather.com)"
                        autocomplete="off"
                      />
                    </label>
                    <a href="https://console.qweather.com" target="_blank" rel="noopener noreferrer">申请/管理和风天气 Key ↗</a>
                    <p class="settings-help">保存和风天气 Key 后立即生效；Key 仅存凭据状态不回显。控制台可免费获取每月 50,000 次额度。</p>
                    <div class="settings-actions">
                      <button class="primary-action" type="button" :disabled="settingsSaving" @click="saveQWeatherSettings">{{ settingsSaving ? '保存中…' : '保存设置' }}</button>
                      <button v-if="settingsData?.weather?.qweather?.key_configured" class="secondary-action" type="button" :disabled="settingsSaving" @click="clearQWeatherKey">清除 Key</button>
                    </div>
                  </article>

                  <article class="settings-card provider-card">
                    <div class="settings-card-heading">
                      <div>
                        <strong>彩云天气 (ColorfulClouds)</strong>
                        <small>v2.6 开放平台 API · 个人免费版 3 天 / 付费套餐最高 15 天</small>
                      </div>
                      <span class="provider-status">{{ settingsData?.weather?.caiyun?.token_configured ? 'Token 已配置' : '待配置' }}</span>
                    </div>
                    <p class="settings-status-line">
                      彩云 API 令牌：<strong>{{ settingsData?.weather?.caiyun?.token_configured ? '已配置 (受保护存储)' : '未配置' }}</strong>
                    </p>
                    <label>
                      彩云开放平台 Token
                      <input
                        v-model="caiyunTokenInput"
                        type="password"
                        :placeholder="settingsData?.weather?.caiyun?.token_configured ? '已配置，输入新 Token 可替换' : '输入彩云天气开放平台 Token'"
                        autocomplete="off"
                      />
                    </label>
                    <a href="https://platform.caiyunapp.com" target="_blank" rel="noopener noreferrer">申请彩云开放平台 Token ↗</a>
                    <p class="settings-help">保存彩云 Token 后立即生效；Token 仅存凭据状态不回显。注：个人免费版限制返回最多 3 天预报。</p>
                    <div class="settings-actions">
                      <button class="primary-action" type="button" :disabled="settingsSaving" @click="saveCaiyunToken">{{ settingsSaving ? '保存中…' : '保存设置' }}</button>
                      <button v-if="settingsData?.weather?.caiyun?.token_configured" class="secondary-action" type="button" :disabled="settingsSaving" @click="clearCaiyunToken">清除 Token</button>
                    </div>
                  </article>
                </div>
                <p v-if="settingsMessage" class="settings-feedback">{{ settingsMessage }}</p>
              </section>

              <section v-else-if="settingsSection === 'search'" class="settings-page-section">
                <div class="settings-section-heading"><span class="eyebrow">PLACE SEARCH</span><h3>地点检索</h3><p>调整搜索 Provider 优先级，管理本地地点目录缓存。</p></div>
                <div class="settings-card"><div class="settings-card-heading"><div><strong>搜索优先级</strong><small>未命中本地目录后使用所选 Provider</small></div><span class="provider-status">{{ poiProviderPriority === 'amap' ? '高德优先' : '百度优先' }}</span></div><label class="select-field">优先 Provider<UiSelect v-model="poiProviderPriority" aria-label="地点检索优先 Provider" :options="poiPriorityOptions" /></label><p class="settings-help">Provider 不可用时会自动尝试另一家；新搜索结果只保留 7 天。</p><div class="settings-cache-row"><span>本地地点记录</span><strong>{{ localDirectoryCount }} 条</strong></div><div class="settings-actions"><button class="primary-action" type="button" @click="savePOIPreferences">保存检索优先级</button><button class="secondary-action" type="button" @click="clearLocalDirectory">清除本地记录</button></div></div><p v-if="settingsMessage" class="settings-feedback">{{ settingsMessage }}</p>
              </section>

              <section v-else-if="settingsSection === 'sharing'" class="settings-page-section">
                <div class="settings-section-heading"><span class="eyebrow">ONLINE SHARING</span><h3>在线分享</h3><p>集中管理当前行程的只读分享链接；分享状态不会遮挡地图。</p></div>
                <div class="settings-card settings-share-card"><div class="settings-card-heading"><div><strong>{{ selected?.title || '当前行程' }}</strong><small>持有链接即可查看当前行程快照</small></div><span class="provider-status">{{ shareURL ? '已分享' : '未分享' }}</span></div><template v-if="selected"><a v-if="shareURL" class="settings-share-url" :href="shareURL" target="_blank" rel="noopener noreferrer">{{ shareURL }}</a><p v-if="shareExpiresAt" class="settings-share-expiry">有效期至 {{ formatDateTime(shareExpiresAt) }}</p><p v-else-if="shareURL" class="settings-share-expiry settings-share-permanent">永久有效</p><p v-if="!shareURL" class="settings-help">当前行程还没有在线分享；点击下方按钮设置有效期并创建只读链接。</p><div class="settings-actions"><button v-if="shareURL" class="primary-action" type="button" @click="copyShareURL">复制链接</button><button class="secondary-action" type="button" @click="openTripPoster">分享海报</button><button class="secondary-action" type="button" @click="openTripAnimation">路线动画</button><button v-if="shareURL" class="secondary-action" type="button" @click="openShareModal">分享设置</button><button v-if="shareURL && shareID" class="secondary-action" type="button" :disabled="actionLoading" @click="revokeShare">撤销分享</button><button v-else class="primary-action" type="button" :disabled="actionLoading" @click="openShareModal">{{ actionLoading ? '创建中…' : '在线分享' }}</button></div><p v-if="shareCopyMessage" class="settings-feedback">{{ shareCopyMessage }}</p></template><p v-else class="settings-help">请先选择一条行程，再管理它的在线分享链接。</p></div>
                <div class="settings-note"><span class="settings-note-mark">i</span><span>分享链接是只读快照，默认有效期为 7 天。撤销后，持有链接的人将无法继续查看。</span></div>
              </section>

              <section v-else-if="settingsSection === 'users'" class="settings-page-section settings-users-section">
                <div class="settings-section-heading"><span class="eyebrow">ACCOUNT ACCESS</span><h3>用户与行程权限</h3><p>只读用户可查看所有行程；指定行程编辑者只能修改被授予的行程；全行程编辑者可修改和创建所有行程。管理员额外拥有系统设置和用户管理权限。</p></div>
                <p v-if="managedUsersMessage" class="settings-feedback" role="status">{{ managedUsersMessage }}</p>
                <p v-if="managedUsersError" class="settings-feedback settings-error" role="alert">{{ managedUsersError }}</p>
                <div class="settings-user-grid">
                  <section class="settings-card settings-user-list-card">
                    <div class="settings-card-heading"><div><strong>账户</strong><small>{{ managedUsers.length }} 个用户</small></div><div class="settings-user-list-toolbar"><button class="secondary-action compact-action" type="button" :disabled="managedUsersLoading" @click="loadManagedUsers">刷新</button><button class="primary-action compact-action" type="button" @click="openNewManagedUser">新增用户</button></div></div>
                    <p v-if="managedUsersLoading" class="settings-help">正在读取用户列表…</p>
                    <p v-else-if="!managedUsers.length" class="settings-help">尚无用户。请先创建管理员账户。</p>
                    <article v-for="user in managedUsers" :key="user.id" class="settings-user-row">
                      <div class="settings-user-row-info"><strong>{{ user.username }}<span v-if="user.id === currentUser?.id" class="settings-user-self">当前用户</span></strong><small>{{ user.role === 'admin' ? '管理员' : user.access_mode === 'read_only' ? '只读' : user.access_mode === 'selected_trip_edit' ? '指定行程可编辑' : '所有行程可编辑' }} · {{ user.enabled ? '启用' : '已停用' }}</small><small v-if="user.access_mode === 'selected_trip_edit'">可编辑 {{ user.editable_trip_ids.length }} 条行程</small></div>
                      <div class="settings-user-row-actions"><button type="button" class="text-action" @click="editManagedUser(user)">修改</button><button type="button" class="text-action" @click="void loadUserAPITokens(user)">令牌</button><button v-if="user.id !== currentUser?.id" type="button" class="text-action danger-menu-item" @click="deleteManagedUser(user)">删除</button></div>
                    </article>
                  </section>

                </div>

              </section>

              <section v-else-if="settingsSection === 'about'" class="settings-page-section settings-about-section">
                <div class="settings-section-heading"><span class="eyebrow">ABOUT JOURNEYIN</span><h3>关于 JourneyIn</h3><p>了解当前版本、项目作者和 JourneyIn 的开源项目信息。</p></div>
                <div class="settings-card settings-about-hero"><BrandLogo :size="52" variant="mark" shape="squircle" class="settings-about-logo" /><div><strong>JourneyIn</strong><p>{{ APP_SLOGAN }}</p><a :href="GITHUB_URL" target="_blank" rel="noopener noreferrer">访问项目主页 ↗</a></div></div>
                <div class="settings-about-meta"><div class="settings-about-meta-item"><span>版本</span><strong>v{{ displayVersion }}</strong></div><div class="settings-about-meta-item"><span>作者</span><strong>NevermindZZT</strong></div><div class="settings-about-meta-item"><span>开源协议</span><strong>MIT License</strong></div></div>
                <div class="settings-card settings-about-description"><span class="eyebrow">PROJECT INTRODUCTION</span><p>JourneyIn 是一款地图优先的旅行规划工具，将地点、顺序、路线、天气和 Markdown 说明组织在同一份可保存的行程中。</p><p>项目提供百度地图与高德地图 Provider、Trip JSON、只读分享、同步、MCP 和 Docker 部署能力，帮助你把下一段旅程清晰地放到地图上。</p></div>
              </section>

              <section v-else class="settings-page-section">
                <div class="settings-section-heading"><span class="eyebrow">MODEL CONTEXT PROTOCOL</span><h3>MCP 连接</h3><p>为 AI Agent (Cursor / Claude / DSH 等) 提供行程校验、规划点增补与确认保存能力。</p></div>

                <div class="settings-card">
                  <div class="settings-card-heading">
                    <div>
                      <strong>MCP 服务端点 (Endpoint)</strong>
                      <small>Streamable HTTP 端点完整地址</small>
                    </div>
                    <span class="provider-status">已就绪</span>
                  </div>
                  <div class="settings-copy-input-row">
                    <input
                      type="text"
                      :value="mcpFullEndpoint"
                      readonly
                      class="settings-code-input"
                      aria-label="MCP 端点完整地址"
                    />
                    <button
                      type="button"
                      class="secondary-action compact-action settings-copy-btn"
                      :class="{ copied: mcpEndpointCopied }"
                      @click="copyMCPEndpoint"
                    >
                      <IonIcon :icon="copyOutline" />
                      <span>{{ mcpEndpointCopied ? "已复制" : "复制端点" }}</span>
                    </button>
                  </div>
                  <p class="settings-help">
                    AI Agent 客户端连接时填入此 URL。相对路径：<code>{{ mcpEndpointPath }}</code>。
                  </p>
                </div>

                <div class="settings-card">
                  <div class="settings-card-heading">
                    <div>
                      <strong>MCP 访问令牌 (Token)</strong>
                      <small>用于 Bearer 身份认证，保护 /mcp 接口安全</small>
                    </div>
                    <span class="provider-status" :class="{ 'status-warning': !mcpTokenConfigured }">
                      {{ mcpTokenConfigured ? "已配置" : "未配置" }}
                    </span>
                  </div>

                  <div v-if="mcpTokenConfigured" class="settings-copy-input-row">
                    <div class="settings-password-wrap">
                      <input
                        :type="mcpTokenVisible ? 'text' : 'password'"
                        :value="mcpTokenValue"
                        readonly
                        class="settings-code-input settings-password-input"
                        aria-label="MCP 访问令牌"
                      />
                      <button
                        type="button"
                        class="settings-password-toggle"
                        :title="mcpTokenVisible ? '隐藏密文' : '查看明文'"
                        :aria-label="mcpTokenVisible ? '隐藏密文' : '查看明文'"
                        @click="mcpTokenVisible = !mcpTokenVisible"
                      >
                        <IonIcon :icon="mcpTokenVisible ? eyeOffOutline : eyeOutline" />
                      </button>
                    </div>
                    <button
                      type="button"
                      class="secondary-action compact-action settings-copy-btn"
                      :class="{ copied: mcpTokenCopied }"
                      :disabled="!mcpTokenValue"
                      @click="copyMCPToken"
                    >
                      <IonIcon :icon="copyOutline" />
                      <span>{{ mcpTokenCopied ? "已复制" : "复制 Token" }}</span>
                    </button>
                  </div>

                  <div v-else class="settings-mcp-empty">
                    <p>当前未配置 <code>JOURNEYIN_MCP_TOKEN</code>。本地 localhost 调试可免令牌连接；如需在远程环境限制 Agent 访问，请在启动参数或容器环境变量中指定 <code>JOURNEYIN_MCP_TOKEN</code>。</p>
                  </div>

                  <p class="settings-help">
                    {{ mcpTokenConfigured
                      ? "在 MCP 客户端配置中加入请求头 Authorization: Bearer <token>。Token 默认以密文保护显示，点击眼睛图标可临时切换查看明文。"
                      : "本地调试时 MCP 客户端可直接连接 Endpoint 无需 Authorization 请求头。" }}
                  </p>
                </div>

                <div class="settings-card settings-mcp-guide">
                  <div class="settings-card-heading">
                    <div>
                      <strong>Agent 快速配置说明</strong>
                      <small>支持 Cursor / Claude Desktop / DSH / Cherry Studio 等客户端</small>
                    </div>
                  </div>
                  <p class="settings-help" style="margin-top: 0;">
                    传输方式：<strong>Streamable HTTP</strong>（填入上方端点与 Token）或本地 <strong>stdio</strong> (<code>journeyin mcp stdio</code>)。
                    Agent 可调用 <code>journeyin.validate_trip</code>、<code>journeyin.preview_save_trip</code>、<code>journeyin.commit_save_trip</code>、<code>journeyin.plan_trip</code> 等全套工具。
                  </p>
                </div>
              </section>
            </div>
          </div>
        </section>
      </div>
      <div v-if="managedUserFormOpen && isAdmin" class="modal-backdrop settings-user-dialog-backdrop" @click.self="resetManagedUserForm">
        <section class="modal-panel settings-user-dialog" role="dialog" aria-modal="true" aria-labelledby="managed-user-dialog-title">
          <header class="settings-user-dialog-header"><div><p class="eyebrow">ACCOUNT ACCESS</p><h2 id="managed-user-dialog-title">{{ editingManagedUserID ? '修改用户' : '新增用户' }}</h2><p>密码以哈希保存；已保存密码不会回显。</p></div><button type="button" class="modal-close" aria-label="关闭用户表单" @click="resetManagedUserForm">×</button></header>
          <div class="settings-user-dialog-body">
            <p v-if="managedUsersError" class="settings-feedback settings-error" role="alert">{{ managedUsersError }}</p>
            <form class="settings-user-form" @submit.prevent="saveManagedUser">
              <label>用户名<input v-model="managedUsernameDraft" maxlength="80" required autocomplete="off" /></label>
              <label v-if="!editingManagedUserID">初始密码<input v-model="managedPasswordDraft" type="password" required minlength="12" autocomplete="new-password" placeholder="至少 12 个字符" /></label>
              <label v-else>重置密码 <span class="optional-label">留空保持不变</span><input v-model="managedNewPasswordDraft" type="password" minlength="12" autocomplete="new-password" placeholder="至少 12 个字符" /></label>
              <label class="select-field">账户角色<UiSelect :model-value="managedRoleDraft" aria-label="账户角色" :options="managedRoleOptions" @update:model-value="handleManagedRoleSelect" /></label>
              <label class="select-field">行程权限<UiSelect :model-value="managedAccessModeDraft" aria-label="行程权限" :options="managedAccessModeOptions" :disabled="managedRoleDraft === 'admin'" @update:model-value="handleManagedAccessModeSelect" /></label>
              <div v-if="managedRoleDraft === 'user' && managedAccessModeDraft === 'selected_trip_edit'" class="settings-user-trip-grants" role="group" aria-labelledby="managed-trip-grants-label">
                <div class="settings-user-trip-grant-heading"><div><strong id="managed-trip-grants-label">允许编辑的行程</strong><small>已选 {{ managedEditableTripIDsDraft.length }} 条 · 可查看全部 {{ trips.length }} 条</small></div><div class="settings-user-trip-grant-actions"><button type="button" class="text-action" :disabled="!managedEditableTripOptions.length" @click="selectFilteredManagedTrips">选择当前结果</button><button type="button" class="text-action" :disabled="!managedEditableTripIDsDraft.length" @click="clearManagedTripGrants">清空</button></div></div>
                <label class="settings-user-trip-search"><span class="visually-hidden">搜索行程</span><input v-model="managedTripSearchDraft" type="search" placeholder="搜索行程名称或日期" aria-label="搜索可编辑行程" /><span>{{ managedEditableTripOptions.length }} 条结果</span></label>
                <div class="settings-user-trip-selected" aria-label="已选行程"><div v-if="managedSelectedEditableTrips.length" class="settings-user-trip-chips"><span v-for="trip in managedSelectedEditableTrips" :key="trip.id" class="settings-user-trip-chip"><span>{{ trip.title }}</span><button type="button" :aria-label="'移除 ' + trip.title" @click="removeManagedTripGrant(trip.id)">×</button></span></div><p v-else class="settings-user-trip-empty">尚未选择行程；该用户仍可查看所有行程，但暂时没有行程编辑权限。</p></div>
                <div class="settings-user-trip-options" role="group" aria-label="行程编辑权限列表"><label v-for="trip in managedEditableTripOptions" :key="trip.id" class="settings-user-trip-option" :class="{ selected: managedEditableTripIDsDraft.includes(trip.id) }"><input type="checkbox" :checked="managedEditableTripIDsDraft.includes(trip.id)" @change="toggleManagedTripGrant(trip.id)" /><span><strong>{{ trip.title }}</strong><small>{{ formatDateRange(trip.start_date, trip.end_date) }}</small></span></label><p v-if="!managedEditableTripOptions.length" class="settings-user-trip-no-results">没有找到匹配的行程。</p></div>
                <small class="settings-user-trip-hint">勾选或取消勾选即可授予或移除权限；也可在上方已选标签中逐条移除。</small>
              </div>
              <label v-if="editingManagedUserID" class="settings-user-enabled"><input v-model="managedEnabledDraft" type="checkbox" />允许登录</label>
              <p class="settings-help">只读与指定行程编辑权限均可查看所有行程；只有管理员和所有行程编辑者能创建行程。</p>
              <div class="settings-actions"><button type="button" class="secondary-action" @click="resetManagedUserForm">取消</button><button class="primary-action" type="submit" :disabled="managedUsersSaving">{{ managedUsersSaving ? '保存中…' : editingManagedUserID ? '保存用户' : '创建用户' }}</button></div>
            </form>
          </div>
        </section>
      </div>
      <div v-if="tokenUserID && isAdmin" class="modal-backdrop settings-user-dialog-backdrop settings-user-token-dialog-backdrop" @click.self="closeUserTokenDialog">
        <section class="modal-panel settings-user-dialog settings-user-token-dialog" role="dialog" aria-modal="true" aria-labelledby="settings-user-token-title">
          <div class="settings-user-dialog-body settings-user-token-dialog-body">
                <section class="settings-card settings-user-token-card settings-user-token-dialog-content">
                  <div class="settings-card-heading"><div><strong id="settings-user-token-title">MCP / API 令牌</strong><small>{{ managedUsers.find(user => user.id === tokenUserID)?.username }} · 每个令牌继承该用户的行程权限</small></div><button type="button" class="text-action" @click="closeUserTokenDialog">关闭</button></div>
                  <form class="settings-user-token-create" @submit.prevent="createUserAPIToken"><label>令牌名称<input v-model="userAPITokenNameDraft" maxlength="80" required placeholder="例如：Claude Desktop" /></label><button class="primary-action" type="submit" :disabled="!managedUsers.find(user => user.id === tokenUserID)?.enabled">生成令牌</button></form>
                  <div v-if="newlyCreatedUserToken" class="settings-user-token-once"><strong>请立即复制；关闭页面后将无法再次查看</strong><div><input :value="newlyCreatedUserToken" readonly aria-label="新创建的 MCP 令牌" /><button type="button" class="secondary-action" @click="copyNewUserToken">复制</button></div></div>
                  <div v-if="userAPITokens.length" class="settings-user-token-list"><article v-for="token in userAPITokens" :key="token.id"><span><strong>{{ token.name }}</strong><small>创建于 {{ formatDateTime(token.created_at) }} · {{ token.last_used_at ? '最近使用 ' + formatDateTime(token.last_used_at) : '尚未使用' }} · {{ token.expires_at ? '有效期至 ' + formatDateTime(token.expires_at) : '永久' }}</small></span><button type="button" class="text-action danger-menu-item" @click="revokeUserAPIToken(token)">撤销</button></article></div>
                  <p v-else-if="!newlyCreatedUserToken" class="settings-help">暂无活动令牌。生成后可在 MCP 客户端使用 Bearer 认证；服务端只保存令牌哈希。</p>
                </section>
          </div>
        </section>
      </div>
      <div v-if="false && settingsOpen" class="modal-backdrop" @click.self="settingsOpen = false"><section class="modal-panel settings-panel" role="dialog" aria-modal="true" aria-labelledby="settings-title"><button class="modal-close" aria-label="关闭" @click="settingsOpen = false">×</button><p class="eyebrow">JOURNEYIN SETTINGS</p><h2 id="settings-title">设置</h2><p class="settings-intro">当前主题：{{ themeLabel }}。Key 配置保存到 SQLite，服务端 Key 不会回显。</p><section class="settings-section"><h3>外观</h3><p class="settings-label">主题：{{ themeLabel }}</p><div class="theme-options"><button type="button" :class="{ selected: theme === 'system' }" @click="setTheme('system')">跟随系统</button><button type="button" :class="{ selected: theme === 'light' }" @click="setTheme('light')">浅色</button><button type="button" :class="{ selected: theme === 'dark' }" @click="setTheme('dark')">深色</button></div></section><section class="settings-section"><h3>服务端连接</h3><label>当前服务地址<input v-model="serverURL" readonly /></label><label>兼容 REST API Token<input v-model="authTokenInput" type="password" placeholder="仅用于兼容旧客户端，可留空" autocomplete="off" /></label><div class="modal-actions"><button type="button" @click="logout">清除令牌</button><button type="button" class="primary" @click="saveAuth">保存令牌</button></div><p v-if="settingsMessage" class="settings-message">{{ settingsMessage }}</p></section><section class="settings-section"><h3>默认地图</h3><label>默认地图 Provider<select v-model="defaultMapProvider"><option value="baidu">百度地图</option><option value="amap">高德地图</option></select></label><p class="key-help">用于没有单独地图偏好的新行程和查看页面；单个行程已保存的地图 Provider 不会被覆盖。地图工具仍可临时切换 Provider。</p><div class="modal-actions"><button type="button" class="primary" :disabled="settingsSaving" @click="saveDefaultMapProvider">{{ settingsSaving ? '保存中…' : '保存默认地图' }}</button></div></section><section class="settings-section"><h3>百度地图</h3><p class="key-status">浏览器端 Key：<strong>{{ baiduKey ? '已配置' : '未配置' }}</strong> · 服务端 Key：<strong>{{ settingsData?.map?.baidu?.server_key_configured ? '已配置' : '未配置' }}</strong></p><label>百度浏览器端 Key<input v-model="baiduBrowserKeyInput" type="password" :placeholder="settingsData?.map?.baidu?.browser_key_configured ? '已配置，输入新 Key 可替换' : '用于 JSAPI 4.0/BMap 网页地图'" autocomplete="off" /></label><label>百度服务端 Key<input v-model="baiduServerKeyInput" type="password" placeholder="已配置时输入新 Key 可替换；留空保持当前值" autocomplete="off" /></label><p class="key-help">浏览器端 Key 用于地图底图；服务端 Key 用于 POI 搜索、地理编码、路线和天气。请确认当前访问 host 在百度控制台白名单内。</p><a href="https://lbsyun.baidu.com/apiconsole/key" target="_blank" rel="noopener noreferrer">申请/管理百度地图 Key ↗</a></section><section class="settings-section"><h3>高德地图</h3><p class="key-status">JS Key：<strong>{{ settingsData?.map?.amap?.js_key_configured ? '已配置' : '未配置' }}</strong> · 服务端 Key：<strong>{{ settingsData?.map?.amap?.server_key_configured ? '已配置' : '未配置' }}</strong> · 安全密钥：<strong>{{ settingsData?.map?.amap?.security_js_code_configured ? '已配置' : '未配置' }}</strong></p><label>高德 JS Key<input v-model="amapJSKeyInput" type="password" placeholder="用于高德 Web 地图" autocomplete="off" /></label><label>高德服务端 Key<input v-model="amapServerKeyInput" type="password" placeholder="已配置时输入新 Key 可替换；留空保持当前值" autocomplete="off" /></label><label>高德 JS 安全密钥<input v-model="amapSecurityJSCodeInput" type="password" placeholder="用于 JSAPI 安全代理；已配置时输入新密钥可替换" autocomplete="off" /></label><a href="https://console.amap.com/dev/key/app" target="_blank" rel="noopener noreferrer">申请/管理高德 Key ↗</a><p class="key-help">保存后，规划点会优先使用已经保存的坐标，不会因为重新绘制地图重复查询。</p><div class="modal-actions"><button type="button" class="primary" :disabled="settingsSaving" @click="saveMapKeys">{{ settingsSaving ? '保存中…' : '保存地图 Key 到数据库' }}</button></div></section><section class="settings-section"><h3>地点检索</h3><label>优先 Provider<select v-model="poiProviderPriority"><option value="amap">高德优先</option><option value="baidu">百度优先</option></select></label><p class="key-help">当前策略会先查询本地地点目录；未命中后使用所选 Provider，Provider 不可用时自动尝试另一家。新搜索结果只保留 7 天。</p><p class="key-status">本地地点记录：<strong>{{ localDirectoryCount }}</strong> 条</p><div class="modal-actions"><button type="button" @click="savePOIPreferences">保存检索优先级</button><button type="button" @click="clearLocalDirectory">清除本地记录</button></div></section><section class="settings-section"><h3>MCP</h3><p>MCP 地址：{{ capabilities?.mcp?.http_endpoint || '/mcp' }}</p><p class="key-help">Docker 远程部署时设置 JOURNEYIN_MCP_TOKEN；本地 localhost 调试可不设置。</p></section></section></div>
      <div v-if="authOpen" class="modal-backdrop" @click.self="authOpen = false"><section class="modal-panel auth-panel" role="dialog" aria-modal="true" aria-labelledby="auth-title"><IonIcon class="auth-icon" :icon="logInOutline" /><h2 id="auth-title">登录 JourneyIn</h2><p>请输入管理员创建的 JourneyIn 账号和密码。登录成功后会在当前浏览器保存一个 HttpOnly 会话。</p><form class="auth-form" @submit.prevent="login"><label>账号<input v-model="loginUsername" type="text" autofocus autocomplete="username" /></label><label>密码<input v-model="loginPassword" type="password" autocomplete="current-password" /></label><p v-if="loginMessage" class="auth-error">{{ loginMessage }}</p><div class="modal-actions"><button type="button" @click="authOpen = false">稍后</button><button type="submit" class="primary" :disabled="loginLoading">{{ loginLoading ? '登录中…' : '登录' }}</button></div></form></section></div>
      <!-- 在线分享设置弹窗 -->
      <div v-if="shareModalOpen && ownerWorkspace && isAdmin" class="modal-backdrop share-modal-backdrop" @click.self="shareModalOpen = false">
        <section class="modal-panel share-modal-panel" role="dialog" aria-modal="true" aria-labelledby="share-modal-title">
          <header class="share-modal-header">
            <div>
              <p class="eyebrow">SHARE JOURNEY</p>
              <h2 id="share-modal-title">{{ shareKind === 'collaboration' ? '共创分享管理' : (shareURL ? '管理在线分享' : '在线分享行程') }}</h2>
              <p class="share-modal-subtitle">只读分享固定当前快照；共创链接允许持有者在有效期内编辑当前行程。</p>
            </div>
            <button class="modal-close" type="button" aria-label="关闭分享窗口" @click="shareModalOpen = false">×</button>
          </header>

          <div class="share-modal-content">
            <!-- 行程简述 -->
            <div class="share-trip-meta-box">
              <span class="share-trip-meta-title">{{ selected?.title || '当前行程' }}</span>
              <span class="share-trip-meta-detail">
                {{ selected?.days || tripDocument?.days?.length || 0 }} 天行程
                <template v-if="selected?.start_date && selected?.end_date"> · {{ selected.start_date }} 至 {{ selected.end_date }}</template>
              </span>
            </div>

            <div class="share-kind-toggle" role="tablist" aria-label="分享类型">
              <button type="button" role="tab" :aria-selected="shareKind === 'readonly'" :class="{ selected: shareKind === 'readonly' }" @click="shareKind = 'readonly'">只读快照</button>
              <button type="button" role="tab" :aria-selected="shareKind === 'collaboration'" :class="{ selected: shareKind === 'collaboration' }" @click="shareKind = 'collaboration'; selected && loadCollaborationShares(selected.id)">共创编辑</button>
            </div>

            <!-- 当前已分享状态卡片 -->
            <div v-if="shareKind === 'readonly' && shareURL" class="share-active-box">
              <div class="share-active-head">
                <span class="share-status-pill">
                  <span class="share-status-dot"></span>
                  分享已开启
                </span>
                <span class="share-expiry-pill" :class="{ permanent: !shareExpiresAt }">
                  {{ shareExpiresAt ? ('有效期至 ' + formatDateTime(shareExpiresAt)) : '永久有效' }}
                </span>
              </div>

              <div class="share-url-row">
                <input type="text" readonly :value="shareURL" class="share-url-field" @focus="($event.target as HTMLInputElement)?.select()" />
                <button type="button" class="share-copy-btn" :class="{ copied: !!shareCopyMessage }" @click="copyShareURL">
                  {{ shareCopyMessage ? '已复制 ✓' : '复制链接' }}
                </button>
              </div>
              <p v-if="shareCopyMessage" class="share-copy-inline-hint">{{ shareCopyMessage }}</p>

              <div class="share-action-buttons">
                <a :href="shareURL" target="_blank" rel="noopener noreferrer" class="share-ext-link">打开预览 ↗</a>
                <button type="button" class="share-sec-btn" @click="openTripPosterFromShare">分享海报</button>
                <button type="button" class="share-danger-btn" :disabled="actionLoading" @click="revokeShare">撤销分享</button>
              </div>

              <!-- 修改有效期设置 -->
              <details class="share-change-expiry-details">
                <summary>修改有效期 / 重新分享</summary>
                <div class="share-reconfig-pane">
                  <p class="share-reconfig-hint">只有点击下方按钮，当前分享链接才会更新为最新行程快照和所选有效期；所有持有此链接的人都将看到更新后的内容。仅保存行程不会改变已分享内容。</p>
                  <div class="share-expiry-grid">
                    <button type="button" class="share-expiry-card" :class="{ selected: shareExpiryType === '1d' }" @click="shareExpiryType = '1d'">
                      <strong>1 天</strong>
                      <small>临时浏览</small>
                    </button>
                    <button type="button" class="share-expiry-card" :class="{ selected: shareExpiryType === '7d' }" @click="shareExpiryType = '7d'">
                      <strong>7 天</strong>
                      <small>常用推荐</small>
                    </button>
                    <button type="button" class="share-expiry-card" :class="{ selected: shareExpiryType === '30d' }" @click="shareExpiryType = '30d'">
                      <strong>30 天</strong>
                      <small>月度规划</small>
                    </button>
                    <button type="button" class="share-expiry-card" :class="{ selected: shareExpiryType === '90d' }" @click="shareExpiryType = '90d'">
                      <strong>90 天</strong>
                      <small>季度留存</small>
                    </button>
                    <button type="button" class="share-expiry-card permanent-card" :class="{ selected: shareExpiryType === 'permanent' }" @click="shareExpiryType = 'permanent'">
                      <strong>永久有效</strong>
                      <small>永不过期</small>
                    </button>
                    <button type="button" class="share-expiry-card" :class="{ selected: shareExpiryType === 'custom' }" @click="shareExpiryType = 'custom'">
                      <strong>自定义</strong>
                      <small>{{ shareExpiryType === 'custom' ? (shareCustomDays + ' 天') : '指定天数' }}</small>
                    </button>
                  </div>

                  <div v-if="shareExpiryType === 'custom'" class="share-custom-row">
                    <label>有效天数：</label>
                    <input type="number" v-model.number="shareCustomDays" min="1" max="3650" placeholder="天数" />
                    <span>天（可填 1 ~ 3650 天）</span>
                  </div>

                  <div class="share-reconfig-actions">
                    <button type="button" class="share-reconfig-submit-btn" :disabled="actionLoading || shareGenerating" @click="createShare({ refreshExisting: true })">
                      {{ shareGenerating ? '正在更新…' : '重新分享并更新原链接' }}
                    </button>
                  </div>
                </div>
              </details>
            </div>

            <!-- 未分享时：选择有效期并创建 -->
            <div v-else-if="shareKind === 'readonly'" class="share-create-box">
              <label class="share-section-title">设置分享有效期限</label>
              <div class="share-expiry-grid">
                <button type="button" class="share-expiry-card" :class="{ selected: shareExpiryType === '1d' }" @click="shareExpiryType = '1d'">
                  <strong>1 天</strong>
                  <small>临时查看</small>
                </button>
                <button type="button" class="share-expiry-card" :class="{ selected: shareExpiryType === '7d' }" @click="shareExpiryType = '7d'">
                  <strong>7 天</strong>
                  <small>常用推荐</small>
                </button>
                <button type="button" class="share-expiry-card" :class="{ selected: shareExpiryType === '30d' }" @click="shareExpiryType = '30d'">
                  <strong>30 天</strong>
                  <small>月度行程</small>
                </button>
                <button type="button" class="share-expiry-card" :class="{ selected: shareExpiryType === '90d' }" @click="shareExpiryType = '90d'">
                  <strong>90 天</strong>
                  <small>季度规划</small>
                </button>
                <button type="button" class="share-expiry-card permanent-card" :class="{ selected: shareExpiryType === 'permanent' }" @click="shareExpiryType = 'permanent'">
                  <strong>永久有效</strong>
                  <small>永不过期</small>
                </button>
                <button type="button" class="share-expiry-card" :class="{ selected: shareExpiryType === 'custom' }" @click="shareExpiryType = 'custom'">
                  <strong>自定义</strong>
                  <small>{{ shareExpiryType === 'custom' ? (shareCustomDays + ' 天') : '指定天数' }}</small>
                </button>
              </div>

              <div v-if="shareExpiryType === 'custom'" class="share-custom-row">
                <label>自定义有效天数：</label>
                <input type="number" v-model.number="shareCustomDays" min="1" max="3650" placeholder="天数" />
                <span>天（支持 1 ~ 3650 天）</span>
              </div>

              <div class="share-privacy-note">
                <p><strong>隐私提示：</strong>分享将创建当前行程的只读快照；持有该链接的任何人均可查看，但不具备编辑权限，也不会泄露您的账户与敏感配置。您可以随时在此撤销。</p>
              </div>

              <div class="modal-actions share-modal-footer">
                <button type="button" class="share-cancel-btn" @click="shareModalOpen = false">取消</button>
                <button type="button" class="share-submit-btn" :disabled="actionLoading || shareGenerating" @click="createShare()">
                  {{ shareGenerating ? '正在生成…' : '生成分享链接' }}
                </button>
              </div>
            </div>
            <section v-else class="share-active-box collaboration-share-box">
              <div class="share-active-head">
                <span class="share-status-pill"><span class="share-status-dot"></span>共创编辑链接</span>
                <span class="share-expiry-pill">默认 7 天 · 最长 90 天</span>
              </div>
              <div class="share-privacy-note">
                <p><strong>编辑权限提示：</strong>持有共创链接的人都可以编辑此行程、重新规划路线并刷新天气。共用链接无法区分具体编辑者，请只发送给可信的人。普通只读链接仍保持只读快照。</p>
                <p><strong>链接保管：</strong>出于安全考虑，链接原文只暂存在当前共创管理页；离开此页后会清除，不会保存到浏览器。请创建后立即复制并妥善保存，可随时撤销。</p>
              </div>
              <label class="share-section-title">设置共创链接有效期</label>
              <div class="share-expiry-grid">
                <button type="button" class="share-expiry-card" :class="{ selected: collaborationExpiryDays === 1 }" @click="collaborationExpiryDays = 1"><strong>1 天</strong><small>短期协作</small></button>
                <button type="button" class="share-expiry-card" :class="{ selected: collaborationExpiryDays === 7 }" @click="collaborationExpiryDays = 7"><strong>7 天</strong><small>常用推荐</small></button>
                <button type="button" class="share-expiry-card" :class="{ selected: collaborationExpiryDays === 30 }" @click="collaborationExpiryDays = 30"><strong>30 天</strong><small>月度规划</small></button>
                <button type="button" class="share-expiry-card" :class="{ selected: collaborationExpiryDays === 90 }" @click="collaborationExpiryDays = 90"><strong>90 天</strong><small>最长有效期</small></button>
              </div>
              <div class="share-reconfig-actions">
                <button type="button" class="share-reconfig-submit-btn" :disabled="collaborationShareCreating" @click="createCollaborationShare">{{ collaborationShareCreating ? '正在创建…' : '创建共创链接' }}</button>
              </div>
              <p v-if="collaborationShareMessage" class="share-copy-inline-hint" role="status">{{ collaborationShareMessage }}</p>
              <div v-if="collaborationSharingLoading" class="share-copy-inline-hint" role="status">正在读取共创链接…</div>
              <div v-else-if="collaborationShares.length" class="collaboration-share-list">
                <article v-for="item in collaborationShares" :key="item.id" class="share-active-box collaboration-share-item">
                  <div class="share-active-head">
                    <span class="share-status-pill"><span class="share-status-dot" :class="{ 'status-revoked': item.status !== 'active' }"></span>{{ item.status === 'active' ? '共创中' : item.status === 'expired' ? '已过期' : '已撤销' }}</span>
                    <span class="share-expiry-pill">有效期至 {{ formatDateTime(item.expires_at) }}</span>
                  </div>
                  <div v-if="collaborationShareURLs[item.id] && item.status === 'active'" class="share-url-row">
                    <small class="share-copy-inline-hint">链接仅暂存在当前共创管理页；离开此页后将无法再次复制。</small>
                    <button type="button" class="share-copy-btn" :disabled="collaborationShareCopyingID === item.id" @click="copyCollaborationShareURL(item.id)">{{ collaborationShareCopyingID === item.id ? '复制中…' : '复制链接' }}</button>
                  </div>
                  <small v-else-if="item.status === 'active'" class="share-copy-inline-hint">此页面未保留链接原文；若无法从已发送的位置找回，请撤销后重新创建。</small>
                  <button v-if="item.status === 'active'" type="button" class="share-danger-btn" :disabled="actionLoading" @click="revokeCollaborationShare(item)">撤销共创链接</button>
                </article>
              </div>
              <p v-else-if="!collaborationSharingLoading" class="muted compact-empty">当前没有共创链接。</p>
            </section>
          </div>
        </section>
      </div>
      <!-- 全屏照片大图预览 Lightbox (防坍塌视口 + 渐进式模糊占位 + Loading动效 + 左右切换) -->
      <div
        v-if="previewPhoto"
        class="photo-lightbox-modal"
        @click.self="closePhotoPreview()"
      >
        <div
          class="photo-lightbox-card"
          @touchstart.passive="handleLightboxTouchStart"
          @touchmove.passive="handleLightboxTouchMove"
          @touchend="handleLightboxTouchEnd"
        >
          <button type="button" class="photo-lightbox-close" aria-label="关闭预览" @pointerdown.stop @click.stop="closePhotoPreview()">×</button>
          
          <!-- 左侧上一张切换按钮 -->
          <button
            v-if="previewPhotoList.length > 1"
            type="button"
            class="photo-lightbox-nav prev"
            aria-label="上一张照片"
            @pointerdown.stop @click.stop="prevPreviewPhoto"
          >
            <IonIcon :icon="chevronBackOutline" />
          </button>

          <!-- 稳定的固定比例图片视口：预览资源在当前窗口显示。 -->
          <div class="photo-lightbox-viewport">
            <!-- 1. 底层即时模糊缩略图占位（地图同源 120px 缩略图） -->
            <img
              :src="previewPhoto.thumbnail_url"
              class="photo-lightbox-blur-bg"
              aria-hidden="true"
            />

            <!-- 2. 等比清晰预览；原图由底部链接在新的浏览器标签页直接打开。 -->
            <img
              :key="previewPhoto.load_key"
              :src="previewPhoto.preview_url"
              class="photo-lightbox-img"
              :class="{ 'photo-loaded': !previewPhotoLoading && !previewPhotoError }"
              :alt="previewPhoto.file_name + ' 预览'"
              @load="onPreviewPhotoLoaded(previewPhoto.load_key)"
              @error="onPreviewPhotoError(previewPhoto.load_key)"
            />

            <!-- 3. 加载中微动效覆盖层 -->
            <div v-if="previewPhotoLoading" class="photo-lightbox-loading">
              <div class="photo-loading-spinner"></div>
              <span>正在加载清晰预览…</span>
              <small v-if="previewPhotoLoadingElapsedSeconds">已等待 {{ previewPhotoLoadingElapsedSeconds }} 秒</small>
            </div>

            <!-- 4. 加载异常提示与可恢复的返回预览入口。 -->
            <div v-if="previewPhotoError" class="photo-lightbox-error">
              <span>清晰预览生成或加载时间过长，可重试或查看原图</span>
              <button type="button" @click="setPreviewIndex(previewPhotoIndex)">重新加载预览</button>
            </div>
          </div>

          <!-- 右侧下一张切换按钮 -->
          <button
            v-if="previewPhotoList.length > 1"
            type="button"
            class="photo-lightbox-nav next"
            aria-label="下一张照片"
            @pointerdown.stop @click.stop="nextPreviewPhoto"
          >
            <IonIcon :icon="chevronForwardOutline" />
          </button>

          <div class="photo-lightbox-footer">
            <div class="photo-lightbox-info">
              <div class="photo-lightbox-title-wrap">
                <strong>{{ previewPhoto.file_name }}</strong>
                <small v-if="previewPhotoList.length > 1" class="photo-lightbox-counter">{{ previewPhotoIndex + 1 }} / {{ previewPhotoList.length }}</small>
              </div>
              <p v-if="photoCaptureCore(previewPhoto.capture)" class="photo-capture-core">{{ photoCaptureCore(previewPhoto.capture) }}</p>
              <p v-if="previewPhoto.location_source === 'time_match'" class="photo-location-match-note">位置估算 · 参考带 GPS 照片，时间差 {{ formatPhotoMatchDelta(previewPhoto.match_delta_seconds) }}</p>
              <details v-if="photoCaptureDetailsAvailable(previewPhoto.capture)" class="photo-capture-details">
                <summary>拍摄参数</summary>
                <div>
                  <span v-if="photoCaptureCamera(previewPhoto.capture)">{{ photoCaptureCamera(previewPhoto.capture) }}</span>
                  <span v-if="previewPhoto.capture?.lens_model">{{ previewPhoto.capture.lens_model }}</span>
                  <span v-if="formatPhotoExposureBias(previewPhoto.capture?.exposure_bias_ev)">{{ formatPhotoExposureBias(previewPhoto.capture?.exposure_bias_ev) }}</span>
                </div>
              </details>
            </div>
            <div class="photo-lightbox-footer-actions">
              <span>拍摄于 {{ formatPhotoTime(previewPhoto.taken_at) }}</span>
              <a :href="previewPhoto.original_url" target="_blank" rel="noopener noreferrer" class="photo-lightbox-original-link">查看原图 ↗</a>
            </div>
          </div>
        </div>
      </div>

      <ShareTransferDialog
        :open="shareTransferDialogOpen"
        :can-create-trips="canCreateTrips"
        :can-share-bundles="canShareBundles"
        @close="shareTransferDialogOpen = false"
        @import-file="openImportPicker"
        @import-share="shareImportDialogOpen = true"
        @share-bundle="shareBundleDialogOpen = true"
      />
      <ShareBundleDialog
        :open="shareBundleDialogOpen"
        :trips="shareableTrips"
        :api-fetch="apiFetch"
        @close="shareBundleDialogOpen = false"
      />
      <ShareImportDialog
        :open="shareImportDialogOpen"
        :api-fetch="apiFetch"
        @close="shareImportDialogOpen = false"
        @imported="loadTrips"
      />
      <TripPosterModal
        :is-open="posterModalOpen"
        :trip="tripDocument"
        :share-url="shareURL"
        :share-link-visible="posterShareLinkVisible"
        :collaboration-poster="collaborationMode"
        :current-theme="effectiveTheme"
        @close="posterModalOpen = false"
        @create-share="createShare"
      />
      <TripAnimationModal
        :is-open="animationModalOpen"
        :trip="tripDocument"
        :current-theme="effectiveTheme"
        @close="animationModalOpen = false"
      />
    </div>
        <MonitorEditModal
        :is-open="monitorEditModalOpen"
        :initial-data="monitorEditInitialData"
        :api-fetch="apiFetch"
        @close="monitorEditModalOpen = false"
        @save="handleSaveMonitor"
      />
      <WeatherDetailSheet
        :point="weatherDetailTarget"
        :place-name="weatherDetailPlace"
        :api-fetch="apiFetch"
        @close="closeWeatherDetail"
      />
    </IonApp>
</template>
