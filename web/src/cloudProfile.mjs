// 云层「高度 × 时间」剖面的纯几何与文案逻辑。
// 与 weatherDetail.mjs 一样抽成 .mjs，便于用 node --test 直接覆盖，不依赖 Vue 运行时。
//
// 硬约束：缺测层一律返回 null，绝不折算成 0% ——
// 那会把「没有数据」画成「万里无云」，正是本次改造要消除的假读数。

/** 剖面纵轴默认上限（米）。实际上限由 profileMaxAltitude 按数据决定。 */
export const CLOUD_PROFILE_DEFAULT_MAX_ALTITUDE = 12000

/** 纵轴刻度（米）。低空更密，与主流天文 App 的高度轴一致。 */
export const CLOUD_ALTITUDE_TICKS = [500, 1000, 2000, 3000, 5000, 10000]

/** 云量分档（%），用于把连续云量压成 5 个可绘制档位。 */
export const CLOUD_COVER_BANDS = [10, 30, 55, 80]

/**
 * 把高度映射到 0–1 的纵轴比例。
 * 采用平方根压缩：0–2 km 占可见高度约四成，10 km 仍然读得出来。
 * 线性轴会把全部低云挤在底部几个像素里，而观星与云海恰恰只关心低云。
 */
export function altitudeRatio(meters, maxMeters) {
  if (!Number.isFinite(meters) || meters <= 0) return 0
  const max = Number.isFinite(maxMeters) && maxMeters > 0 ? maxMeters : CLOUD_PROFILE_DEFAULT_MAX_ALTITUDE
  const ratio = Math.sqrt(meters / max)
  if (!Number.isFinite(ratio)) return 0
  return Math.max(0, Math.min(1, ratio))
}

/** 把高度格式化成 "856 m" / "1.5 km" / "10 km"。 */
export function altitudeLabel(meters) {
  if (!Number.isFinite(meters)) return ""
  if (Math.abs(meters) < 1000) return Math.round(meters) + " m"
  const km = meters / 1000
  const text = km >= 10 ? String(Math.round(km)) : (Math.round(km * 10) / 10).toFixed(1)
  return text + " km"
}

/**
 * 归一化后端下发的云层剖面。
 * 返回按时间升序的列，每列的 points 只保留既有高度又有云量口径的层。
 */
export function profileColumns(profile) {
  const hours = profile && Array.isArray(profile.hours) ? profile.hours : []
  const levels = profile && Array.isArray(profile.levels_hpa) ? profile.levels_hpa : []
  const columns = []
  for (const hour of hours) {
    if (!hour || typeof hour.time !== "string" || hour.time.length < 16) continue
    const altitudes = Array.isArray(hour.altitude_m) ? hour.altitude_m : []
    const covers = Array.isArray(hour.cover_pct) ? hour.cover_pct : []
    const points = []
    for (let index = 0; index < levels.length; index += 1) {
      const altitude = altitudes[index]
      if (!Number.isFinite(altitude)) continue
      const raw = covers[index]
      const cover = Number.isFinite(raw) ? Math.max(0, Math.min(100, raw)) : null
      points.push({ level: levels[index], altitude: altitude, cover: cover })
    }
    if (points.length === 0) continue
    columns.push({
      time: hour.time,
      date: hour.time.slice(0, 10),
      clock: hour.time.slice(11, 16),
      points: points,
      cloudBase: Number.isFinite(hour.cloud_base_m) ? hour.cloud_base_m : null,
      cloudTop: Number.isFinite(hour.cloud_top_m) ? hour.cloud_top_m : null,
      blh: Number.isFinite(hour.blh_m) ? hour.blh_m : null,
    })
  }
  columns.sort(function (a, b) { return a.time < b.time ? -1 : a.time > b.time ? 1 : 0 })
  return columns
}

/** 纵轴上限：取实际最高层向上取整到 2 km；没有数据时退回默认值。 */
export function profileMaxAltitude(columns) {
  let max = 0
  for (const column of columns || []) {
    for (const point of column.points || []) {
      if (Number.isFinite(point.altitude)) max = Math.max(max, point.altitude)
    }
  }
  if (max <= 0) return CLOUD_PROFILE_DEFAULT_MAX_ALTITUDE
  return Math.ceil(max / 2000) * 2000
}

/**
 * 把剖面切成相邻两层之间的「云带」。
 * 每带的高度取全部列的平均值：三天内同一气压层的位势高度只差几十米，
 * 逐列取值会让画面出现没有物理意义的斜条。
 */
export function cloudBands(columns) {
  const list = (columns || []).filter(function (column) { return column && column.points && column.points.length > 1 })
  if (list.length === 0) return []
  let count = Infinity
  for (const column of list) count = Math.min(count, column.points.length)
  const bands = []
  for (let index = 0; index + 1 < count; index += 1) {
    let fromSum = 0
    let toSum = 0
    let samples = 0
    for (const column of list) {
      const lower = column.points[index]
      const upper = column.points[index + 1]
      if (!lower || !upper) continue
      if (!Number.isFinite(lower.altitude) || !Number.isFinite(upper.altitude)) continue
      fromSum += lower.altitude
      toSum += upper.altitude
      samples += 1
    }
    if (samples === 0) continue
    bands.push({
      index: index,
      levelFrom: list[0].points[index].level,
      levelTo: list[0].points[index + 1].level,
      fromM: fromSum / samples,
      toM: toSum / samples,
    })
  }
  return bands
}

/** 把连续云量压成 0–4 档；缺测返回 null。 */
export function quantizeCover(percent) {
  if (!Number.isFinite(percent)) return null
  let level = 0
  for (const band of CLOUD_COVER_BANDS) {
    if (percent > band) level += 1
  }
  return Math.min(CLOUD_COVER_BANDS.length, level)
}

/** 某条云带在每一列上的云量档位（0–4，缺测为 null）。 */
export function bandCoverLevels(band, columns) {
  if (!band) return []
  return (columns || []).map(function (column) {
    if (!column || !column.points) return null
    const lower = column.points[band.index]
    const upper = column.points[band.index + 1]
    if (!lower || !upper) return null
    if (!Number.isFinite(lower.cover) || !Number.isFinite(upper.cover)) return null
    return quantizeCover((lower.cover + upper.cover) / 2)
  })
}

/**
 * 把逐列档位合并成连续区间，便于用一条 path 画完整段。
 * 0 档（<10% 云量）直接跳过：画出来只是一层灰雾，反而掩盖真正的云带。
 */
export function mergeRuns(levels) {
  const runs = []
  const list = levels || []
  for (let index = 0; index < list.length; index += 1) {
    const level = list[index]
    if (!Number.isFinite(level) || level <= 0) continue
    const last = runs[runs.length - 1]
    if (last && last.level === level && last.end === index - 1) {
      last.end = index
    } else {
      runs.push({ level: level, start: index, end: index })
    }
  }
  return runs
}

/** 跨日分隔线的列序号（在 00:00 之前断开）。 */
export function dayBoundaries(columns) {
  const marks = []
  const list = columns || []
  for (let index = 1; index < list.length; index += 1) {
    if (list[index].date !== list[index - 1].date) marks.push(index)
  }
  return marks
}

/** 观测点海拔在纵轴上的比例位置；缺测返回 null。 */
export function siteRatio(elevationM, maxMeters) {
  if (!Number.isFinite(elevationM)) return null
  return altitudeRatio(Math.max(0, elevationM), maxMeters)
}

/**
 * 把高度换算成 SVG 纵坐标（像素）。
 * padding 是顶部留白：0 米落到底边，纵轴上限落到 padding 处。
 */
export function altitudeY(meters, maxMeters, plotHeight, padding) {
  const height = Number.isFinite(plotHeight) && plotHeight > 0 ? plotHeight : 150
  const top = Number.isFinite(padding) ? padding : 0
  const usable = Math.max(1, height - top)
  return top + (1 - altitudeRatio(meters, maxMeters)) * usable
}

/**
 * 生成纵轴刻度，并把观测点海拔作为一条强调刻度插入。
 * 观测点与既有刻度靠得太近（<7px）时不插入——两个标签叠在一起等于都没有。
 */
export function altitudeAxisTicks(maxMeters, plotHeight, options) {
  const opts = options || {}
  const padding = Number.isFinite(opts.padding) ? opts.padding : 0
  const ceiling = Number.isFinite(maxMeters) && maxMeters > 0 ? maxMeters : CLOUD_PROFILE_DEFAULT_MAX_ALTITUDE
  const ticks = CLOUD_ALTITUDE_TICKS
    .filter(function (meters) { return meters <= ceiling })
    .map(function (meters) {
      return {
        meters: meters,
        label: altitudeLabel(meters),
        y: altitudeY(meters, ceiling, plotHeight, padding),
        isSite: false,
      }
    })
  const elevation = opts.elevationM
  if (Number.isFinite(elevation) && elevation > 0) {
    const y = altitudeY(elevation, ceiling, plotHeight, padding)
    // 观测点永远优先：与它重叠的常规刻度让位，
    // 否则 1947 m 这种刚好贴在 2 km 刻度旁的海拔会被整条丢掉。
    for (let index = ticks.length - 1; index >= 0; index -= 1) {
      if (Math.abs(ticks[index].y - y) < 7) ticks.splice(index, 1)
    }
    ticks.push({ meters: elevation, label: Math.round(elevation) + " m", y: y, isSite: true })
  }
  ticks.sort(function (a, b) { return a.y - b.y })
  return ticks
}
/** 八方位中文名。 */
export function compassLabel(degrees) {
  if (!Number.isFinite(degrees)) return ""
  const directions = ["北", "东北", "东", "东南", "南", "西南", "西", "西北"]
  const normalized = ((degrees % 360) + 360) % 360
  return directions[Math.round(normalized / 45) % 8]
}

/** 地形落差的单行摘要；缺数据时明确说"不可用"，不写 0 m。 */
export function terrainSummary(terrain) {
  if (!terrain || !Number.isFinite(terrain.relief_m)) return "地形数据不可用"
  const parts = []
  if (Number.isFinite(terrain.site_elevation_m)) parts.push("海拔 " + Math.round(terrain.site_elevation_m) + " m")
  if (Number.isFinite(terrain.lowest_m)) parts.push("谷底 " + Math.round(terrain.lowest_m) + " m")
  parts.push("落差 " + Math.round(terrain.relief_m) + " m")
  if (Number.isFinite(terrain.openness_ratio)) parts.push("开阔 " + Math.round(terrain.openness_ratio * 100) + "%")
  if (Number.isFinite(terrain.best_azimuth_deg) && Number.isFinite(terrain.best_drop_m) && terrain.best_drop_m > 0) {
    parts.push(compassLabel(terrain.best_azimuth_deg) + "向落差 " + Math.round(terrain.best_drop_m) + " m")
  }
  return parts.join(" · ")
}

/** 某一列的云层文案："1.2–2.5 km" / "无成片云"。 */
export function cloudLayerText(column) {
  if (!column) return ""
  const base = column.cloudBase
  const top = column.cloudTop
  if (!Number.isFinite(base) && !Number.isFinite(top)) return "无成片云"
  if (!Number.isFinite(base)) return "云顶 " + altitudeLabel(top)
  if (!Number.isFinite(top)) return "云底 " + altitudeLabel(base)
  return altitudeLabel(base) + "–" + altitudeLabel(top)
}

/**
 * 云海指数的展示摘要。
 * 概率（会不会有）与分数（值不值得去）必须分开展示，
 * 否则用户会把"有云海但我这儿看不见"读成"今天有云海"。
 */
export function cloudSeaSummary(index) {
  if (!index) return null
  const probability = Number.isFinite(index.probability) ? index.probability : null
  if (index.available === false) {
    return { available: false, label: index.label || "云海条件", level: "暂不判断", score: null, probability: null, window: index.window || "", summary: index.summary || "", note: index.note || "" }
  }
  return {
    available: true,
    label: index.label || "云海条件",
    level: index.level || "",
    score: Number.isFinite(index.score) ? index.score : null,
    probability: probability,
    window: index.window || "",
    summary: index.summary || "",
    note: index.note || "",
    factors: Array.isArray(index.factors) ? index.factors : [],
  }
}