import test from 'node:test'
import assert from 'node:assert/strict'
import {
  cloudLayers, dayTabLabel, fetchedAtLabel, hourlyClock, hourlyDate, hoursForDate, isNightHour,
  providerLabel, splitWindow, temperaturePath, temperatureRange, unavailableReason,
  weatherIndexLevel, windDirectionLabel,
} from './src/weatherDetail.mjs'

test('windDirectionLabel maps degrees to eight Chinese compass points', () => {
  assert.equal(windDirectionLabel(0), '北')
  assert.equal(windDirectionLabel(45), '东北')
  assert.equal(windDirectionLabel(90), '东')
  assert.equal(windDirectionLabel(180), '南')
  assert.equal(windDirectionLabel(270), '西')
  assert.equal(windDirectionLabel(359), '北')
  assert.equal(windDirectionLabel(-90), '西')
  assert.equal(windDirectionLabel(NaN), '')
})

test('weatherIndexLevel follows the backend thresholds', () => {
  assert.equal(weatherIndexLevel(95), '极佳')
  assert.equal(weatherIndexLevel(80), '极佳')
  assert.equal(weatherIndexLevel(70), '良好')
  assert.equal(weatherIndexLevel(50), '一般')
  assert.equal(weatherIndexLevel(30), '较差')
  assert.equal(weatherIndexLevel(10), '不宜')
  assert.equal(weatherIndexLevel(undefined), '')
})

test('hourlyClock and hourlyDate parse ISO stamps safely', () => {
  assert.equal(hourlyClock('2026-12-13T14:00'), '14:00')
  assert.equal(hourlyDate('2026-12-13T14:00'), '2026-12-13')
  assert.equal(hourlyClock('2026-12-13'), '')
  assert.equal(hourlyDate('bad'), '')
  assert.equal(hourlyClock(undefined), '')
})

test('hoursForDate filters by local calendar date', () => {
  const hours = [
    { time: '2026-12-13T23:00', temp_c: 5 },
    { time: '2026-12-14T00:00', temp_c: 4 },
    { time: '2026-12-13T01:00', temp_c: 6 },
  ]
  const picked = hoursForDate(hours, '2026-12-13')
  assert.equal(picked.length, 2)
  assert.deepEqual(hoursForDate(hours, '2026-01-01'), [])
  assert.deepEqual(hoursForDate(null, '2026-12-13'), [])
})

test('cloudLayers keeps missing values as null instead of zero', () => {
  const layers = cloudLayers({ cloud_cover_low: 12, cloud_cover_mid: 45 })
  assert.deepEqual(layers.map(layer => layer.label), ['低云', '中云', '高云'])
  assert.equal(layers[0].value, 12)
  assert.equal(layers[1].value, 45)
  assert.equal(layers[2].value, null)
  const clamped = cloudLayers({ cloud_cover_low: 400, cloud_cover_mid: -20 })
  assert.equal(clamped[0].value, 100)
  assert.equal(clamped[1].value, 0)
})

test('temperaturePath produces a usable polyline', () => {
  const hours = [
    { temp_c: 10 }, { temp_c: 12 }, { temp_c: 8 }, { temp_c: 14 },
  ]
  const path = temperaturePath(hours, 100, 40, 0)
  assert.equal(path.startsWith('M'), true)
  assert.equal((path.match(/L/g) || []).length, 3)
  assert.equal(temperaturePath([], 100, 40), '')
  assert.equal(temperaturePath([{ temp_c: null }], 100, 40), '')
  // 单点也应落在中间，而不是贴着左上角。
  assert.equal(temperaturePath([{ temp_c: 20 }], 100, 40, 0), 'M50.00 20.00')
})

test('temperatureRange summarises the daily spread', () => {
  assert.equal(temperatureRange([{ temp_c: 3.2 }, { temp_c: 11.7 }]), '3～12°C')
  assert.equal(temperatureRange([{ temp_c: 5 }, { temp_c: 5 }]), '5°C')
  assert.equal(temperatureRange([]), '')
  assert.equal(temperatureRange([{ temp_c: null }]), '')
})

test('splitWindow validates HH:MM-HH:MM', () => {
  assert.deepEqual(splitWindow('17:35-18:25'), { start: '17:35', end: '18:25' })
  assert.equal(splitWindow('17:35'), null)
  assert.equal(splitWindow('aa:bb-cc:dd'), null)
  assert.equal(splitWindow(null), null)
})

test('isNightHour handles windows crossing midnight', () => {
  assert.equal(isNightHour('22:00', '19:40', '04:20'), true)
  assert.equal(isNightHour('02:00', '19:40', '04:20'), true)
  assert.equal(isNightHour('12:00', '19:40', '04:20'), false)
  assert.equal(isNightHour('19:40', '19:40', '04:20'), true)
  assert.equal(isNightHour('04:20', '19:40', '04:20'), false)
  assert.equal(isNightHour('', '19:40', '04:20'), false)
})

test('providerLabel covers every supported source', () => {
  assert.equal(providerLabel('openmeteo'), 'Open-Meteo')
  assert.equal(providerLabel('qweather'), '和风天气')
  assert.equal(providerLabel('caiyun'), '彩云天气')
  assert.equal(providerLabel('7timer'), '7Timer! 晴天钟')
  assert.equal(providerLabel('unknown'), '')
})

test('fetchedAtLabel renders local clock time', () => {
  const label = fetchedAtLabel('2026-12-13T04:00:00Z', 'Asia/Shanghai')
  assert.equal(label, '12:00')
  assert.equal(fetchedAtLabel('', 'Asia/Shanghai'), '')
  assert.equal(fetchedAtLabel('not-a-date', 'Asia/Shanghai'), '')
})

test('dayTabLabel renders month/day with weekday', () => {
  assert.equal(dayTabLabel('2026-12-13'), '12/13 周日')
  assert.equal(dayTabLabel('2026-12-14'), '12/14 周一')
  assert.equal(dayTabLabel('2026-01-01'), '1/1 周四')
  assert.equal(dayTabLabel('bad'), '')
  assert.equal(dayTabLabel(undefined), '')
  assert.equal(dayTabLabel('2026-13-01'), '')
})

test('unavailableReason explains every degradation path', () => {
  assert.match(unavailableReason('beyond_forecast_window'), /16 天/)
  assert.match(unavailableReason('provider_has_no_hourly_detail'), /不支持逐时预报/)
  assert.equal(unavailableReason('totally-unknown'), '逐时气象暂不可用')
})
