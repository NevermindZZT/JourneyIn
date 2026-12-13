export function windDirectionLabel(degrees: number): string
export function weatherIndexLevel(score: number): string
export function hourlyClock(time: string): string
export function hourlyDate(time: string): string
export function hoursForDate(hours: Array<Record<string, unknown>>, date: string): Array<Record<string, unknown>>
export function cloudLayers(point: Record<string, unknown> | undefined): Array<{ key: string; label: string; value: number | null }>
export function temperaturePath(hours: Array<Record<string, unknown>>, width: number, height: number, padding?: number): string
export function temperatureRange(hours: Array<Record<string, unknown>>): string
export function splitWindow(window: string): { start: string; end: string } | null
export function isNightHour(clock: string, dusk: string, dawn: string): boolean
export function providerLabel(provider: string): string
export function fetchedAtLabel(fetchedAt: string, timezone?: string): string
export function dayTabLabel(date: string): string
export function unavailableReason(reason: string): string
