export type MetricToneKind = 'thermal' | 'density' | 'quality'

export interface MetricTone {
  kind: MetricToneKind
  level: number
}

export interface DayGroup {
  date: string
  hours: Array<Record<string, unknown>>
  startIndex: number
}

export function windDirectionLabel(degrees: number): string
export function weatherIndexLevel(score: number): string
export function hourlyClock(time: string): string
export function hourlyDate(time: string): string
export function hoursForDate(hours: Array<Record<string, unknown>>, date: string): Array<Record<string, unknown>>
export function clockMinutes(clock: string): number | null
export function matrixHours(hours: Array<Record<string, unknown>>): Array<Record<string, unknown>>
export function dayGroups(hours: Array<Record<string, unknown>>): DayGroup[]
export function temperatureRange(hours: Array<Record<string, unknown>>): string
export function splitWindow(window: string): { start: string; end: string } | null
export function isNightHour(clock: string, dusk: string, dawn: string): boolean
export function providerLabel(provider: string): string
export function fetchedAtLabel(fetchedAt: string, timezone?: string): string
export function dayTabLabel(date: string): string
export function unavailableReason(reason: string): string
export function weatherIcon(code: number, isDay?: boolean): string
export function metricTone(key: string, value: number): MetricTone | null
export function cloudBarPct(value: number): number | null
export function sunArcPath(day: Record<string, unknown> | null, height?: number, padding?: number): string
export function moonUpIntervals(day: Record<string, unknown> | null): number[][]
export function moonArcPath(day: Record<string, unknown> | null, height?: number, padding?: number): string
export interface DaySummary {
  date: string
  tempMin: number | null
  tempMax: number | null
  cloud: number | null
  precip: number | null
  condition: string
  hours: number
}
export function daySummary(hours: Array<Record<string, unknown>>, date: string): DaySummary | null
export function relativeDayLabel(date: string, today: string): string
export function currentHourStamp(timezone?: string, now?: Date): string
