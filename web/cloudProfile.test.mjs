import test from 'node:test'
import assert from 'node:assert/strict'
import {
  altitudeAxisTicks, altitudeLabel, altitudeRatio, altitudeY, bandCoverLevels, cloudBands,
  cloudLayerText, cloudSeaSummary, compassLabel, dayBoundaries, mergeRuns, profileColumns,
  profileMaxAltitude, quantizeCover, siteRatio, terrainSummary,
} from './src/cloudProfile.mjs'

test('altitudeRatio compresses the low kilometres but keeps 0 and max pinned', () => {
  assert.equal(altitudeRatio(0), 0)
  assert.equal(altitudeRatio(-100), 0)
  assert.equal(altitudeRatio(12000, 12000), 1)
  // 平方根刻度：3000 m 恰好落在一半高度。
  assert.equal(altitudeRatio(3000, 12000), 0.5)
  assert.ok(altitudeRatio(1000, 12000) < altitudeRatio(2000, 12000))
  assert.ok(altitudeRatio(2000, 12000) < altitudeRatio(5000, 12000))
  assert.ok(altitudeRatio(1548, 12000) > 0.3 && altitudeRatio(1548, 12000) < 0.4)
})

test('altitudeLabel switches to kilometres above 1000 m', () => {
  assert.equal(altitudeLabel(0), '0 m')
  assert.equal(altitudeLabel(856), '856 m')
  assert.equal(altitudeLabel(1548), '1.5 km')
  assert.equal(altitudeLabel(10000), '10 km')
  assert.equal(altitudeLabel(12050), '12 km')
  assert.equal(altitudeLabel(NaN), '')
})

const sampleProfile = {
  levels_hpa: [850, 700],
  hours: [
    { time: '2026-12-14T20:00', altitude_m: [1548, 3167], cover_pct: [70, 0], cloud_base_m: 1297, cloud_top_m: 2608, blh_m: 395 },
    { time: '2026-12-14T19:00', altitude_m: [1540, null], cover_pct: [55, 12], cloud_base_m: null, cloud_top_m: null },
    { time: 'bad' },
  ],
}

test('profileColumns sorts, drops unusable hours and keeps missing cover as null', () => {
  const columns = profileColumns(sampleProfile)
  assert.equal(columns.length, 2)
  assert.equal(columns[0].time, '2026-12-14T19:00')
  assert.equal(columns[0].clock, '19:00')
  // 700 hPa 缺高度：该层必须整层消失，而不是变成 0 m。
  assert.equal(columns[0].points.length, 1)
  assert.equal(columns[1].points.length, 2)
  assert.equal(columns[1].points[0].cover, 70)
  assert.equal(columns[1].points[1].cover, 0)
  assert.equal(columns[1].cloudBase, 1297)
  assert.equal(columns[0].cloudTop, null)
  assert.deepEqual(profileColumns(null), [])
})

test('profileColumns treats a null cover as unknown instead of zero', () => {
  const columns = profileColumns({
    levels_hpa: [850],
    hours: [{ time: '2026-12-14T20:00', altitude_m: [1548], cover_pct: [null] }],
  })
  assert.equal(columns.length, 1)
  assert.equal(columns[0].points[0].cover, null)
})

test('profileMaxAltitude rounds up to the next 2 km', () => {
  const columns = profileColumns(sampleProfile)
  assert.equal(profileMaxAltitude(columns), 4000)
  assert.equal(profileMaxAltitude([]), 12000)
})

test('cloudBands averages level heights across columns', () => {
  const columns = profileColumns(sampleProfile)
  const bands = cloudBands(columns)
  assert.equal(bands.length, 1)
  assert.equal(bands[0].levelFrom, 850)
  assert.equal(bands[0].levelTo, 700)
  assert.equal(bands[0].fromM, 1548)
  assert.equal(bands[0].toM, 3167)
})

test('quantizeCover buckets percentages into five drawable levels', () => {
  assert.equal(quantizeCover(0), 0)
  assert.equal(quantizeCover(10), 0)
  assert.equal(quantizeCover(11), 1)
  assert.equal(quantizeCover(30), 1)
  assert.equal(quantizeCover(31), 2)
  assert.equal(quantizeCover(55), 2)
  assert.equal(quantizeCover(56), 3)
  assert.equal(quantizeCover(80), 3)
  assert.equal(quantizeCover(81), 4)
  assert.equal(quantizeCover(100), 4)
  assert.equal(quantizeCover(null), null)
  assert.equal(quantizeCover(undefined), null)
})

test('bandCoverLevels averages the two bounding levels and keeps gaps as null', () => {
  const columns = profileColumns(sampleProfile)
  const band = cloudBands(columns)[0]
  const levels = bandCoverLevels(band, columns)
  assert.equal(levels.length, 2)
  // 第一列只有一层高度，取不到平均。
  assert.equal(levels[0], null)
  // 第二列 (70 + 0) / 2 = 35 -> 档位 2。
  assert.equal(levels[1], 2)
})

test('mergeRuns skips empty columns and joins contiguous equal levels', () => {
  const runs = mergeRuns([null, 0, 1, 1, 2, 1, null, 1])
  assert.deepEqual(runs, [
    { level: 1, start: 2, end: 3 },
    { level: 2, start: 4, end: 4 },
    { level: 1, start: 5, end: 5 },
    { level: 1, start: 7, end: 7 },
  ])
  assert.deepEqual(mergeRuns([]), [])
})

test('dayBoundaries marks every midnight column break', () => {
  const columns = [
    { date: '2026-12-14' }, { date: '2026-12-14' },
    { date: '2026-12-15' }, { date: '2026-12-15' },
    { date: '2026-12-16' },
  ]
  assert.deepEqual(dayBoundaries(columns), [2, 4])
  assert.deepEqual(dayBoundaries([]), [])
})

test('siteRatio maps the observer elevation onto the same scale', () => {
  assert.equal(siteRatio(null), null)
  assert.equal(siteRatio(43, 12000), altitudeRatio(43, 12000))
  assert.ok(siteRatio(2200, 12000) > siteRatio(43, 12000))
})

test('compassLabel returns eight Chinese directions', () => {
  assert.equal(compassLabel(0), '北')
  assert.equal(compassLabel(45), '东北')
  assert.equal(compassLabel(180), '南')
  assert.equal(compassLabel(359), '北')
  assert.equal(compassLabel(-90), '西')
  assert.equal(compassLabel(NaN), '')
})

test('terrainSummary spells out the drop instead of inventing zero', () => {
  assert.equal(terrainSummary(null), '地形数据不可用')
  assert.equal(
    terrainSummary({ site_elevation_m: 43, lowest_m: 7, relief_m: 36, openness_ratio: 0.75, best_azimuth_deg: 180, best_drop_m: 36 }),
    '海拔 43 m · 谷底 7 m · 落差 36 m · 开阔 75% · 南向落差 36 m',
  )
  assert.equal(
    terrainSummary({ site_elevation_m: 2200, lowest_m: 1300, relief_m: 900, openness_ratio: 1, best_azimuth_deg: 0, best_drop_m: 900 }),
    '海拔 2200 m · 谷底 1300 m · 落差 900 m · 开阔 100% · 北向落差 900 m',
  )
})

test('cloudLayerText never fabricates a base it does not have', () => {
  assert.equal(cloudLayerText({ cloudBase: 1297, cloudTop: 2608 }), '1.3 km–2.6 km')
  assert.equal(cloudLayerText({ cloudBase: null, cloudTop: 2608 }), '云顶 2.6 km')
  assert.equal(cloudLayerText({ cloudBase: 606, cloudTop: null }), '云底 606 m')
  assert.equal(cloudLayerText({ cloudBase: null, cloudTop: null }), '无成片云')
  assert.equal(cloudLayerText(null), '')
})

test('cloudSeaSummary keeps probability and score apart', () => {
  assert.equal(cloudSeaSummary(null), null)
  const unavailable = cloudSeaSummary({ available: false, kind: 'cloud_sea', label: '云海条件', note: '缺少观测点海拔' })
  assert.equal(unavailable.available, false)
  assert.equal(unavailable.level, '暂不判断')
  assert.equal(unavailable.note, '缺少观测点海拔')
  const ready = cloudSeaSummary({
    available: true, label: '云海条件', level: '良好', score: 72, probability: 68,
    window: '19:01-08:56', summary: '云顶 1900 m 低于观测点，具备俯瞰条件',
    factors: [{ key: 'terrain', label: '地形落差', value: '落差 900 m', impact: 2, weight: 0.22 }],
  })
  assert.equal(ready.available, true)
  assert.equal(ready.score, 72)
  assert.equal(ready.probability, 68)
  assert.equal(ready.factors.length, 1)
})

test('altitudeY pins 0 m to the bottom and the ceiling to the padding', () => {
  assert.equal(altitudeY(0, 6000, 150, 8), 150)
  assert.equal(altitudeY(6000, 6000, 150, 8), 8)
  // 平方根刻度：3000 m 在 6 km 上限下是 70.7% 的高度。
  assert.equal(altitudeY(3000, 6000, 150, 8), 8 + (1 - Math.sqrt(0.5)) * 142)
  assert.ok(altitudeY(3000, 6000, 150, 8) < altitudeY(1000, 6000, 150, 8))
})

test('altitudeAxisTicks lists the standard scale below the ceiling', () => {
  const ticks = altitudeAxisTicks(6000, 150, { padding: 8 })
  assert.deepEqual(ticks.map(tick => tick.meters), [5000, 3000, 2000, 1000, 500])
  assert.ok(ticks.every(tick => tick.isSite === false))
  for (let index = 1; index < ticks.length; index += 1) {
    assert.ok(ticks[index].y > ticks[index - 1].y)
  }
})

test('the observer tick replaces whichever standard tick it would overlap', () => {
  // 1947 m 与 2 km 刻度只差 1 px：必须让掉 2 km，保留观测点。
  const shangri = altitudeAxisTicks(6000, 150, { padding: 8, elevationM: 1947 })
  assert.deepEqual(shangri.map(tick => tick.meters), [5000, 3000, 1947, 1000, 500])
  const site = shangri.find(tick => tick.isSite)
  assert.equal(site.label, '1947 m')
  // 正好压在 3 km 刻度上时同样只留一个标签。
  const exact = altitudeAxisTicks(6000, 150, { padding: 8, elevationM: 3000 })
  assert.deepEqual(exact.map(tick => tick.meters), [5000, 3000, 2000, 1000, 500])
  assert.equal(exact.filter(tick => tick.isSite).length, 1)
})