import test from 'node:test'
import assert from 'node:assert/strict'
import {
  clockMinutes, cloudBarPct, currentHourStamp, dayGroups, dayTabLabel, fetchedAtLabel,
  hourlyClock, hourlyDate, hoursForDate, isNightHour, matrixHours, metricTone,
  daySummary, moonArcPath, moonUpIntervals, providerLabel, relativeDayLabel, splitWindow, sunArcPath,
  temperatureRange, unavailableReason,
  weatherIcon, weatherIndexLevel, windDirectionLabel,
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

test('clockMinutes converts HH:MM into minutes and rejects garbage', () => {
  assert.equal(clockMinutes('00:00'), 0)
  assert.equal(clockMinutes('06:55'), 415)
  assert.equal(clockMinutes('23:59'), 1439)
  assert.equal(clockMinutes('24:00'), null)
  assert.equal(clockMinutes('12:60'), null)
  assert.equal(clockMinutes('noon'), null)
  assert.equal(clockMinutes(undefined), null)
})

test('matrixHours sorts the timeline and drops unparseable stamps', () => {
  const hours = [
    { time: '2026-12-15T00:00' },
    { time: 'garbage' },
    { time: '2026-12-13T23:00' },
    null,
    { time: '2026-12-14T00:00' },
  ]
  const axis = matrixHours(hours)
  assert.equal(axis.length, 3)
  assert.deepEqual(axis.map(point => point.time), [
    '2026-12-13T23:00', '2026-12-14T00:00', '2026-12-15T00:00',
  ])
  assert.deepEqual(matrixHours(null), [])
})

test('dayGroups keeps contiguous days together and records column offsets', () => {
  const hours = [
    { time: '2026-12-13T22:00' }, { time: '2026-12-13T23:00' },
    { time: '2026-12-14T00:00' }, { time: '2026-12-14T01:00' }, { time: '2026-12-14T02:00' },
    { time: '2026-12-15T00:00' },
  ]
  const groups = dayGroups(hours)
  assert.equal(groups.length, 3)
  assert.deepEqual(groups.map(group => group.date), ['2026-12-13', '2026-12-14', '2026-12-15'])
  assert.deepEqual(groups.map(group => group.hours.length), [2, 3, 1])
  // 起始列必须累加，之前的实现把每天都算成 0，跳转永远回到第一列。
  assert.deepEqual(groups.map(group => group.startIndex), [0, 2, 5])
  assert.deepEqual(dayGroups([]), [])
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

test('weatherIcon never draws a sun at night', () => {
  assert.equal(weatherIcon(0, true), 'sun')
  assert.equal(weatherIcon(0, false), 'moon')
  assert.equal(weatherIcon(2, true), 'cloud-sun')
  assert.equal(weatherIcon(2, false), 'cloud-moon')
  assert.equal(weatherIcon(3, true), 'cloud')
  assert.equal(weatherIcon(45, true), 'fog')
  assert.equal(weatherIcon(53, true), 'drizzle')
  assert.equal(weatherIcon(65, true), 'rain')
  assert.equal(weatherIcon(75, true), 'snow')
  assert.equal(weatherIcon(82, false), 'rain')
  assert.equal(weatherIcon(96, true), 'thunder')
  // 缺失天气码时按昼夜兜底，而不是留空。
  assert.equal(weatherIcon(undefined, false), 'moon')
})

test('metricTone separates thermal, density and quality ramps', () => {
  assert.deepEqual(metricTone('temp_c', -8), { kind: 'thermal', level: 0 })
  assert.deepEqual(metricTone('temp_c', 4), { kind: 'thermal', level: 1 })
  assert.deepEqual(metricTone('temp_c', 12), { kind: 'thermal', level: 2 })
  assert.deepEqual(metricTone('temp_c', 20), { kind: 'thermal', level: 3 })
  assert.deepEqual(metricTone('temp_c', 31), { kind: 'thermal', level: 4 })
  // 云量：越厚越显眼，但不做"好/坏"判断。
  assert.deepEqual(metricTone('cloud_cover_pct', 0), { kind: 'density', level: 0 })
  assert.deepEqual(metricTone('cloud_cover_pct', 100), { kind: 'density', level: 4 })
  // 能见度是反向档：公里数越大，档位越靠"通透"。
  assert.deepEqual(metricTone('visibility_km', 30), { kind: 'quality', level: 0 })
  assert.deepEqual(metricTone('visibility_km', 15), { kind: 'quality', level: 1 })
  assert.deepEqual(metricTone('visibility_km', 8), { kind: 'quality', level: 2 })
  assert.deepEqual(metricTone('visibility_km', 4), { kind: 'quality', level: 3 })
  assert.deepEqual(metricTone('visibility_km', 1), { kind: 'quality', level: 4 })
  // AOD：数值越大越浑浊。
  assert.deepEqual(metricTone('aod', 0.05), { kind: 'quality', level: 0 })
  assert.deepEqual(metricTone('aod', 0.2), { kind: 'quality', level: 1 })
  assert.deepEqual(metricTone('aod', 0.9), { kind: 'quality', level: 4 })
  // 缺值与未知字段都必须返回 null，界面才能显示破折号。
  assert.equal(metricTone('aod', undefined), null)
  assert.equal(metricTone('aod', null), null)
  assert.equal(metricTone('unknown_metric', 3), null)
})

test('cloudBarPct clamps coverage into a 0-100 bar', () => {
  assert.equal(cloudBarPct(0), 0)
  assert.equal(cloudBarPct(42.4), 42)
  assert.equal(cloudBarPct(180), 100)
  assert.equal(cloudBarPct(-5), 0)
  assert.equal(cloudBarPct(undefined), null)
})

test('sunArcPath spans sunrise to sunset in day-minute space', () => {
  const path = sunArcPath({ sunrise: '06:00', sunset: '18:00' }, 44, 7)
  assert.match(path, /^M360\.0 /)
  assert.match(path, /L1080\.0 /)
  // 端点落在基线（height - padding），顶点抬到 padding。
  const numbers = path.match(/-?\d+(?:\.\d+)?/g).map(Number)
  const ys = numbers.filter((value, index) => index % 2 === 1)
  assert.equal(numbers[0], 360)
  assert.equal(numbers[1], 37)
  assert.equal(numbers[numbers.length - 2], 1080)
  assert.equal(Math.min(...ys), 7)
  // 极昼/极夜/缺数据时必须返回空串，而不是画一条误导性的直线。
  assert.equal(sunArcPath({ sunrise: '', sunset: '' }, 44, 7), '')
  assert.equal(sunArcPath({ sunrise: '18:00', sunset: '06:00' }, 44, 7), '')
  assert.equal(sunArcPath(null, 44, 7), '')
})

test('currentHourStamp resolves the current hour in the trip timezone', () => {
  const now = new Date('2026-12-13T14:35:00Z')
  assert.equal(currentHourStamp('Asia/Shanghai', now), '2026-12-13T22:00')
  assert.equal(currentHourStamp('UTC', now), '2026-12-13T14:00')
  // 跨日：UTC 20:10 在上海已经是次日 04 点。
  assert.equal(currentHourStamp('Asia/Shanghai', new Date('2026-12-13T20:10:00Z')), '2026-12-14T04:00')
  // 未给时区时按宿主时区解释，而不是当成 UTC——绝不能整体偏移 8 小时。
  assert.equal(currentHourStamp('', now), currentHourStamp(Intl.DateTimeFormat().resolvedOptions().timeZone, now))
  assert.equal(currentHourStamp('Asia/Shanghai', new Date('nope')), '')
})
test('moonUpIntervals splits the visibility window when rise and set cross midnight', () => {
  // 同一天内升起又落下：单段。
  assert.deepEqual(moonUpIntervals({ moon_rise: '14:09', moon_set: '22:30' }), [[849, 1350]])
  // 深夜升起、次日凌晨落下：当天应拆成两段，否则曲线会倒着走。
  assert.deepEqual(moonUpIntervals({ moon_rise: '22:10', moon_set: '09:20' }), [[0, 560], [1330, 1440]])
  // 缺一半时按已知端点补足到当天边界。
  assert.deepEqual(moonUpIntervals({ moon_rise: '20:00', moon_set: '' }), [[1200, 1440]])
  assert.deepEqual(moonUpIntervals({ moon_rise: '', moon_set: '03:00' }), [[0, 180]])
  assert.deepEqual(moonUpIntervals({ moon_rise: '', moon_set: '' }), [])
  assert.deepEqual(moonUpIntervals(null), [])
})

test('moonArcPath emits one subpath per visibility interval', () => {
  const single = moonArcPath({ moon_rise: '06:00', moon_set: '18:00' }, 56, 26)
  assert.equal((single.match(/M/g) || []).length, 1)
  const split = moonArcPath({ moon_rise: '22:10', moon_set: '09:20' }, 56, 26)
  assert.equal((split.match(/M/g) || []).length, 2)
  // 零点那一段必须是"月亮已在天上"：起点抬到顶点，而不是从基线升起。
  assert.match(split, /^M0\.0 26\.00/)
  // 与太阳弧共用基线：height - 10。
  assert.match(single, /^M360\.0 46\.00/)
  assert.equal(moonArcPath({ moon_rise: '', moon_set: '' }, 56, 26), '')
  assert.equal(moonArcPath(null, 56, 26), '')
})
test('daySummary collapses hourly data into one line per day', () => {
  const hours = [
    { time: '2026-12-14T12:00', temp_c: 18.4, cloud_cover_pct: 30, precip_prob_pct: 10, condition: '晴' },
    { time: '2026-12-14T23:00', temp_c: 6.2, cloud_cover_pct: 60, precip_prob_pct: 45, condition: '多云' },
  ]
  const summary = daySummary(hours, '2026-12-14')
  assert.equal(summary.tempMin, 6)
  assert.equal(summary.tempMax, 18)
  assert.equal(summary.cloud, 45)
  // 降水取最大值：只要有一天可能下雨，就该按最坏情况提示。
  assert.equal(summary.precip, 45)
  // 代表天气取正午那一点，而不是凌晨的"晴"。
  assert.equal(summary.condition, '晴')
  assert.equal(summary.hours, 2)
  // 缺测必须返回 null，界面才能显示"—"而不是 0%。
  assert.equal(daySummary(hours, '2026-12-15'), null)
  assert.equal(daySummary(null, '2026-12-14'), null)
  const bare = daySummary([{ time: '2026-12-14T03:00', condition: '阴' }], '2026-12-14')
  assert.equal(bare.tempMin, null)
  assert.equal(bare.cloud, null)
  assert.equal(bare.condition, '阴')
})

test('relativeDayLabel only names the first three days', () => {
  assert.equal(relativeDayLabel('2026-12-14', '2026-12-14'), '今天')
  assert.equal(relativeDayLabel('2026-12-15', '2026-12-14'), '明天')
  assert.equal(relativeDayLabel('2026-12-16', '2026-12-14'), '后天')
  assert.equal(relativeDayLabel('2026-12-17', '2026-12-14'), '')
  assert.equal(relativeDayLabel('bad', '2026-12-14'), '')
  assert.equal(relativeDayLabel('2026-12-14', undefined), '')
})
