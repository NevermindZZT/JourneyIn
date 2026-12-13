// 逐时天气详情的纯格式化逻辑。
// 单独抽出为 .mjs 以便用 node --test 直接覆盖，不依赖 Vue 运行时。

const WIND_DIRECTIONS = ['北', '东北', '东', '东南', '南', '西南', '西', '西北']

/** 把角度换算成八方位中文。 */
export function windDirectionLabel(degrees) {
  if (!Number.isFinite(degrees)) return ''
  const normalized = ((degrees % 360) + 360) % 360
  return WIND_DIRECTIONS[Math.round(normalized / 45) % 8]
}

/** 把 0-100 的指数分映射为中文等级。 */
export function weatherIndexLevel(score) {
  if (!Number.isFinite(score)) return ''
  if (score >= 80) return '极佳'
  if (score >= 65) return '良好'
  if (score >= 45) return '一般'
  if (score >= 25) return '较差'
  return '不宜'
}

/** 取 "2026-12-13T14:00" 的时段 "14:00"；格式不符返回空串。 */
export function hourlyClock(time) {
  if (typeof time !== 'string' || time.length < 16) return ''
  const clock = time.slice(11, 16)
  return /^\d{2}:\d{2}$/.test(clock) ? clock : ''
}

/** 取日期部分；格式不符返回空串。 */
export function hourlyDate(time) {
  if (typeof time !== 'string' || time.length < 10) return ''
  const date = time.slice(0, 10)
  return /^\d{4}-\d{2}-\d{2}$/.test(date) ? date : ''
}

/** 返回某个日期下的全部逐时点。 */
export function hoursForDate(hours, date) {
  if (!Array.isArray(hours) || !date) return []
  return hours.filter(point => point && hourlyDate(point.time) === date)
}

const LAYER_KEYS = [
  { key: 'cloud_cover_low', label: '低云' },
  { key: 'cloud_cover_mid', label: '中云' },
  { key: 'cloud_cover_high', label: '高云' },
]

/**
 * 把逐时点转换为云量堆叠柱所需的百分比。
 * 缺失值返回 null，绝不当作 0 —— 那会显示成"万里无云"。
 */
export function cloudLayers(point) {
  if (!point) return LAYER_KEYS.map(layer => ({ key: layer.key, label: layer.label, value: null }))
  return LAYER_KEYS.map(layer => ({
    key: layer.key,
    label: layer.label,
    value: Number.isFinite(point[layer.key]) ? Math.max(0, Math.min(100, point[layer.key])) : null,
  }))
}

/** 生成某日逐时温度折线的 SVG path。 */
export function temperaturePath(hours, width, height, padding = 2) {
  const points = (Array.isArray(hours) ? hours : [])
    .map((point, index) => ({ index, value: point && Number.isFinite(point.temp_c) ? point.temp_c : null }))
    .filter(entry => entry.value !== null)
  if (points.length === 0) return ''
  const values = points.map(entry => entry.value)
  const min = Math.min(...values)
  const max = Math.max(...values)
  const span = max - min
  const usableWidth = Math.max(1, width - padding * 2)
  const usableHeight = Math.max(1, height - padding * 2)
  return points
    .map((entry, order) => {
      const x = padding + (points.length === 1 ? usableWidth / 2 : (order / (points.length - 1)) * usableWidth)
      // 单点或等温时集中在垂直居中位置，避免贴着顶/底边显得像极值。
      const ratio = span === 0 ? 0.5 : (entry.value - min) / span
      const y = padding + (1 - ratio) * usableHeight
      return (order === 0 ? 'M' : 'L') + x.toFixed(2) + ' ' + y.toFixed(2)
    })
    .join(' ')
}

/** 汇总某日逐时温度区间，用于头部摘要。 */
export function temperatureRange(hours) {
  const values = (Array.isArray(hours) ? hours : [])
    .map(point => (point && Number.isFinite(point.temp_c) ? point.temp_c : null))
    .filter(value => value !== null)
  if (values.length === 0) return ''
  const min = Math.round(Math.min(...values))
  const max = Math.round(Math.max(...values))
  return min === max ? min + '°C' : min + '～' + max + '°C'
}

/** 把 "17:35-18:25" 拆成可读的双段；无效返回空。 */
export function splitWindow(window) {
  if (typeof window !== 'string') return null
  const parts = window.split('-')
  if (parts.length !== 2) return null
  const [start, end] = parts.map(part => part.trim())
  if (!/^\d{2}:\d{2}$/.test(start) || !/^\d{2}:\d{2}$/.test(end)) return null
  return { start, end }
}

/** 判断某个时刻的整点是否落在天文暗黑时段内（跨零点安全）。 */
export function isNightHour(clock, dusk, dawn) {
  if (!/^\d{2}:\d{2}$/.test(clock || '') || !/^\d{2}:\d{2}$/.test(dusk || '') || !/^\d{2}:\d{2}$/.test(dawn || '')) return false
  return clock >= dusk || clock < dawn
}

/** 数据来源标记：许可证要求必须显式署名。 */
export function providerLabel(provider) {
  switch (provider) {
    case 'openmeteo': return 'Open-Meteo'
    case 'qweather': return '和风天气'
    case 'caiyun': return '彩云天气'
    case '7timer': return '7Timer! 晴天钟'
    case 'amap': return '高德天气'
    case 'baidu': return '百度天气'
    case 'weather_detail': return 'Open-Meteo'
    default: return ''
  }
}

/** 依据 ISO 时刻生成"更新于 HH:MM"文案。 */
export function fetchedAtLabel(fetchedAt, timezone) {
  if (!fetchedAt) return ''
  const date = new Date(fetchedAt)
  if (!Number.isFinite(date.getTime())) return ''
  try {
    return new Intl.DateTimeFormat('zh-CN', { timeZone: timezone || undefined, hour: '2-digit', minute: '2-digit', hour12: false }).format(date)
  } catch {
    return ''
  }
}

const WEEKDAY_LABELS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

/**
 * 生成逐时面板的日期切换标签，如 "12/14 周日"。
 * 只解析 YYYY-MM-DD 本身，不牵扯时区：日期已是数据源给出的本地日期。
 */
export function dayTabLabel(date) {
  if (typeof date !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(date)) return ''
  const [year, month, day] = date.split('-').map(Number)
  if (month < 1 || month > 12 || day < 1 || day > 31) return ''
  const parsed = new Date(Date.UTC(year, month - 1, day))
  if (!Number.isFinite(parsed.getTime())) return ''
  // 必须回读一致，否则 2026-02-30 这类越界日期会被 Date 静默滚动到下个月。
  if (parsed.getUTCFullYear() !== year || parsed.getUTCMonth() !== month - 1 || parsed.getUTCDate() !== day) return ''
  return month + '/' + day + ' ' + WEEKDAY_LABELS[parsed.getUTCDay()]
}

/** 生成"暂不可用"的统一文案。 */
export function unavailableReason(reason) {
  switch (reason) {
    case 'beyond_forecast_window': return '超出 16 天预报窗口，需临近再查'
    case 'historical_date_out_of_range': return '该日期已超出逐时观测可回溯范围'
    case 'no_hourly_data': return '数据源未返回逐时数据'
    case 'provider_has_no_hourly_detail': return '当前气象源不支持逐时预报'
    case 'no_detail_provider_available': return '暂无气象源可用'
    case 'request_failed': return '气象服务请求失败'
    default: return '逐时气象暂不可用'
  }
}
