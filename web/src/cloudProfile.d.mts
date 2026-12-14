export interface CloudColumnPoint {
  level: number
  altitude: number
  cover: number | null
}

export interface CloudProfileColumn {
  time: string
  date: string
  clock: string
  points: CloudColumnPoint[]
  cloudBase: number | null
  cloudTop: number | null
  blh: number | null
}

export interface CloudBand {
  index: number
  levelFrom: number
  levelTo: number
  fromM: number
  toM: number
}

export interface CloudRun {
  level: number
  start: number
  end: number
}

export interface CloudSeaFactor {
  key: string
  label: string
  value: string
  impact: number
  weight: number
}

export interface CloudSeaSummary {
  available: boolean
  label: string
  level: string
  score: number | null
  probability: number | null
  window: string
  summary: string
  note: string
  factors?: CloudSeaFactor[]
}

export const CLOUD_PROFILE_DEFAULT_MAX_ALTITUDE: number
export const CLOUD_ALTITUDE_TICKS: number[]
export const CLOUD_COVER_BANDS: number[]

export function altitudeRatio(meters: number, maxMeters?: number): number
export function altitudeLabel(meters: number): string
export function profileColumns(profile: unknown): CloudProfileColumn[]
export function profileMaxAltitude(columns: CloudProfileColumn[]): number
export function cloudBands(columns: CloudProfileColumn[]): CloudBand[]
export function quantizeCover(percent: number | null | undefined): number | null
export function bandCoverLevels(band: CloudBand, columns: CloudProfileColumn[]): Array<number | null>
export function mergeRuns(levels: Array<number | null>): CloudRun[]
export function dayBoundaries(columns: CloudProfileColumn[]): number[]
export function siteRatio(elevationM: number | null | undefined, maxMeters?: number): number | null
export interface AltitudeTick {
  meters: number
  label: string
  y: number
  isSite: boolean
}

export function altitudeY(meters: number, maxMeters: number, plotHeight: number, padding?: number): number
export function altitudeAxisTicks(maxMeters: number, plotHeight: number, options?: { padding?: number; elevationM?: number }): AltitudeTick[]
export function compassLabel(degrees: number): string
export function terrainSummary(terrain: unknown): string
export function cloudLayerText(column: CloudProfileColumn | null): string
export function cloudSeaSummary(index: unknown): CloudSeaSummary | null