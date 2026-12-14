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

/** 把 "HH:MM" 换算成当日分钟数；非法输入返回 null。 */
export function clockMinutes(clock) {
  if (typeof clock !== 'string' || !/^\d{2}:\d{2}$/.test(clock)) return null
  const hours = Number(clock.slice(0, 2))
  const minutes = Number(clock.slice(3, 5))
  if (!Number.isFinite(hours) || !Number.isFinite(minutes)) return null
  if (hours > 23 || minutes > 59) return null
  return hours * 60 + minutes
}

/**
 * 把多日逐时点合并成一条连续时间轴。
 * 面板按「3 天 × 24 小时」横向铺开，必须先保证严格升序，
 * 否则同一天会被拆成多个表头分组。
 */
export function matrixHours(hours) {
  if (!Array.isArray(hours)) return []
  return hours
    .filter(point => point && hourlyClock(point.time))
    .slice()
    .sort((a, b) => (a.time < b.time ? -1 : a.time > b.time ? 1 : 0))
}

/** 按本地日期切分时间轴，返回连续分组（表头 colspan 与「跳转到某天」都依赖它）。 */
export function dayGroups(hours) {
  const groups = []
  let index = 0
  for (const point of matrixHours(hours)) {
    const date = hourlyDate(point.time)
    const last = groups[groups.length - 1]
    if (last && last.date === date) {
      last.hours.push(point)
    } else {
      groups.push({ date: date, hours: [point], startIndex: index })
    }
    index += 1
  }
  return groups
}

/** 汇总某日逐时温度区间，用于头部摘要。 */
export function temperatureRange(hours) {
  const values = (Array.isArray(hours) ? hours : [])
    .map(point => (point && Number.isFinite(point.temp_c) ? point.temp_c : null))
    .filter(value => value !== null)
  if (values.length === 0) return ''
  const min = Math.round(Math.min.apply(null, values))
  const max = Math.round(Math.max.apply(null, values))
  return min === max ? min + '°C' : min + '～' + max + '°C'
}

/** 把 "17:35-18:25" 拆成可读的双段；无效返回空。 */
export function splitWindow(window) {
  if (typeof window !== 'string') return null
  const parts = window.split('-')
  if (parts.length !== 2) return null
  const start = parts[0].trim()
  const end = parts[1].trim()
  if (!/^\d{2}:\d{2}$/.test(start) || !/^\d{2}:\d{2}$/.test(end)) return null
  return { start: start, end: end }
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
  } catch (error) {
    return ''
  }
}

const WEEKDAY_LABELS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

/**
 * 生成逐时面板的日期标签，如 "12/14 周一"。
 * 只解析 YYYY-MM-DD 本身，不牵扯时区：日期已是数据源给出的本地日期。
 */
export function dayTabLabel(date) {
  if (typeof date !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(date)) return ''
  const year = Number(date.slice(0, 4))
  const month = Number(date.slice(5, 7))
  const day = Number(date.slice(8, 10))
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

/* ---------------- 雷达：最近 3 天摘要 ---------------- */

/**
 * 把某日逐时数据压成一行摘要：温度区间、平均云量、最高降水概率与代表天气。
 * 没有任何逐时点时返回 null——界面必须显示缺测，而不是画一排 0。
 */
export function daySummary(hours, date) {
  const list = hoursForDate(hours, date)
  if (list.length === 0) return null
  const pick = key => list
    .map(point => (point && Number.isFinite(point[key]) ? point[key] : null))
    .filter(value => value !== null)
  const temps = pick('temp_c')
  const clouds = pick('cloud_cover_pct')
  const precips = pick('precip_prob_pct')
  // 取正午那一点作为代表天气：凌晨的"晴"不能代表全天。
  const noon = list.find(point => (point && point.time || '').slice(11, 13) === '12') || list[Math.floor(list.length / 2)]
  return {
    date: date,
    tempMin: temps.length ? Math.round(Math.min.apply(null, temps)) : null,
    tempMax: temps.length ? Math.round(Math.max.apply(null, temps)) : null,
    cloud: clouds.length ? Math.round(clouds.reduce((sum, value) => sum + value, 0) / clouds.length) : null,
    precip: precips.length ? Math.round(Math.max.apply(null, precips)) : null,
    condition: (noon && noon.condition) || '',
    hours: list.length,
  }
}

/** 把日期换算成"今天/明天/后天"；超出范围返回空串，交给调用方回退到 M/D。 */
export function relativeDayLabel(date, today) {
  if (typeof date !== 'string' || typeof today !== 'string') return ''
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date) || !/^\d{4}-\d{2}-\d{2}$/.test(today)) return ''
  const diff = Math.round((Date.parse(date + 'T00:00:00Z') - Date.parse(today + 'T00:00:00Z')) / 86400000)
  if (diff === 0) return '今天'
  if (diff === 1) return '明天'
  if (diff === 2) return '后天'
  return ''
}

/* ---------------- 逐时矩阵：天气图标 ---------------- */

/**
 * 把 WMO 天气代码映射到图标键。
 * 昼夜只影响晴与少云两类——夜里画太阳是肉眼可见的错误。
 */
export function weatherIcon(code, isDay) {
  const night = isDay === false
  if (!Number.isFinite(code)) return night ? 'moon' : 'sun'
  if (code === 0) return night ? 'moon' : 'sun'
  if (code <= 2) return night ? 'cloud-moon' : 'cloud-sun'
  if (code === 3) return 'cloud'
  if (code === 45 || code === 48) return 'fog'
  if (code >= 51 && code <= 57) return 'drizzle'
  if (code >= 61 && code <= 67) return 'rain'
  if (code >= 71 && code <= 77) return 'snow'
  if (code >= 80 && code <= 82) return 'rain'
  if (code >= 85 && code <= 86) return 'snow'
  if (code >= 95) return 'thunder'
  return night ? 'moon' : 'sun'
}

/* ---------------- 逐时矩阵：色阶 ---------------- */

// 分档阈值。thermal 只表示冷暖梯度，density 表示量级，quality 表示大气通透度。
// 三个 kind 刻意分开：云量高对观星是坏事、对晚霞是好事，
// 用统一的"红=差"色阶会给出错误的暗示。
const METRIC_SPECS = {
  temp_c: { kind: 'thermal', bands: [0, 8, 16, 24] },
  apparent_temp_c: { kind: 'thermal', bands: [0, 8, 16, 24] },
  dew_point_c: { kind: 'thermal', bands: [0, 8, 16, 24] },
  cloud_cover_pct: { kind: 'density', bands: [10, 30, 60, 85] },
  cloud_cover_mid: { kind: 'density', bands: [10, 30, 60, 85] },
  cloud_cover_high: { kind: 'density', bands: [10, 30, 60, 85] },
  humidity_percent: { kind: 'density', bands: [35, 55, 75, 90] },
  precip_prob_pct: { kind: 'density', bands: [5, 25, 55, 80] },
  wind_speed_kmh: { kind: 'density', bands: [6, 15, 30, 45] },
  wind_gust_kmh: { kind: 'density', bands: [15, 30, 50, 70] },
  uv_index: { kind: 'density', bands: [1, 3, 6, 9] },
  visibility_km: { kind: 'quality', bands: [2, 5, 10, 20], reversed: true },
  aod: { kind: 'quality', bands: [0.1, 0.25, 0.45, 0.7] },
  pm25: { kind: 'quality', bands: [15, 35, 75, 150] },
}

/**
 * 把指标值映射到 { kind, level } 色档；缺失值返回 null。
 * 缺失绝不折算成 0 —— 那会把"没有数据"画成"万里无云"。
 */
export function metricTone(key, value) {
  const spec = METRIC_SPECS[key]
  if (!spec || !Number.isFinite(value)) return null
  let level = 0
  for (const band of spec.bands) {
    if (value > band) level += 1
  }
  if (spec.reversed) level = 4 - Math.min(4, level)
  return { kind: spec.kind, level: Math.min(4, level) }
}

/** 云量行在数字下方画一条与覆盖率等宽的基线，便于快速读出量级。 */
export function cloudBarPct(value) {
  if (!Number.isFinite(value)) return null
  return Math.max(0, Math.min(100, Math.round(value)))
}

/* ---------------- 逐时矩阵：日月轨迹 ---------------- */

/**
 * 太阳弧线的 SVG path。
 * 横轴直接用当日分钟数（0..1440），纵轴 0..height，
 * 因此一天一格时只要把 viewBox 设成 "0 0 1440 height" 就能自动铺满。
 */
export function sunArcPath(day, height, padding) {
  if (!day) return ''
  const rise = clockMinutes(day.sunrise)
  const set = clockMinutes(day.sunset)
  if (rise === null || set === null || set <= rise) return ''
  const top = Number.isFinite(padding) ? padding : 7
  const h = Number.isFinite(height) ? height : 44
  const bottom = h - top
  const steps = 24
  const segments = []
  for (let index = 0; index <= steps; index += 1) {
    const ratio = index / steps
    const minutes = rise + (set - rise) * ratio
    const y = bottom - Math.sin(ratio * Math.PI) * (bottom - top)
    segments.push((index === 0 ? 'M' : 'L') + minutes.toFixed(1) + ' ' + y.toFixed(2))
  }
  return segments.join(' ')
}

/* ---------------- 逐时矩阵：月亮可见区间 ---------------- */

/**
 * 月亮在某一天的可见区间（分钟），按 0–1440 切分。
 * 月出与月落经常不在同一天：rise > set 时月亮在凌晨与深夜各升起一次可见段，
 * 直接画一条 rise→set 的弧会得到一条倒着走的错误曲线。
 */
export function moonUpIntervals(day) {
  if (!day) return []
  const rise = clockMinutes(day.moon_rise)
  const set = clockMinutes(day.moon_set)
  if (rise === null && set === null) return []
  if (rise !== null && set === null) return [[rise, 1440]]
  if (rise === null && set !== null) return [[0, set]]
  if (rise < set) return [[rise, set]]
  if (rise === set) return []
  return [[0, set], [rise, 1440]]
}

/**
 * 月亮轨迹的 SVG path：每段可见区间画一条正弦弧，多段时返回多子路径。
 * 与太阳弧共用同一条基线，因此高度上的差异只表达"月亮升得更低"。
 *
 * 被当天 0/24 点裁断的区间不能画整条正弦：那会让人误以为月亮在零点才升起、
 * 或在零点正好落到地平线。裁断的那一侧改用四分之一弧，表示"月亮本来就在天上"。
 */
export function moonArcPath(day, height, padding) {
  const intervals = moonUpIntervals(day)
  if (intervals.length === 0) return ''
  const h = Number.isFinite(height) ? height : 56
  const top = Number.isFinite(padding) ? padding : 26
  const bottom = h - 10
  if (bottom <= top) return ''
  const steps = 18
  const parts = []
  for (const interval of intervals) {
    const start = interval[0]
    const end = interval[1]
    if (end - start < 1) continue
    const cutStart = start <= 0
    const cutEnd = end >= 1440
    const segment = []
    for (let index = 0; index <= steps; index += 1) {
      const ratio = index / steps
      const minutes = start + (end - start) * ratio
      let lift
      if (cutStart && !cutEnd) {
        lift = Math.cos(ratio * Math.PI / 2)
      } else if (!cutStart && cutEnd) {
        lift = Math.sin(ratio * Math.PI / 2)
      } else {
        lift = Math.sin(ratio * Math.PI)
      }
      const y = bottom - lift * (bottom - top)
      segment.push((index === 0 ? 'M' : 'L') + minutes.toFixed(1) + ' ' + y.toFixed(2))
    }
    parts.push(segment.join(' '))
  }
  return parts.join(' ')
}

/* ---------------- 逐时矩阵：当前时刻 ---------------- */

/**
 * 在预报所属时区里定位"当前整点"，用于在时间轴上高亮。
 * 必须走 Intl 而不是 Date.getHours()：用户设备时区未必等于行程时区。
 */
export function currentHourStamp(timezone, now) {
  const date = now instanceof Date ? now : new Date()
  if (!Number.isFinite(date.getTime())) return ''
  try {
    const formatter = new Intl.DateTimeFormat('en-CA', {
      timeZone: timezone || undefined,
      year: 'numeric', month: '2-digit', day: '2-digit',
      hour: '2-digit', hourCycle: 'h23',
    })
    const parts = formatter.formatToParts(date)
    const pick = type => {
      const hit = parts.find(part => part.type === type)
      return hit ? hit.value : ''
    }
    const year = pick('year')
    const month = pick('month')
    const day = pick('day')
    let hour = pick('hour')
    if (hour === '24') hour = '00'
    if (!year || !month || !day || !/^\d{2}$/.test(hour)) return ''
    return year + '-' + month + '-' + day + 'T' + hour + ':00'
  } catch (error) {
    return ''
  }
}