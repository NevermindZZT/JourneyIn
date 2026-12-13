package monitor

import (
	"math"
	"time"

	"journeyin/internal/astronomy"
)

// SynodicMonth 是平均朔望月长度（天），保留导出以兼容既有调用方。
const SynodicMonth = astronomy.SynodicMonth

// MoonPhase 返回月龄（天）、照亮比例 [0,1] 与中文月相名。
// 底层复用 internal/astronomy 的 Meeus 截断月球理论，
// 不再使用"线性朔望周期"近似——那会在月相临界区间产生一整天的偏差。
func MoonPhase(t time.Time) (age float64, illumination float64, phaseName string) {
	info := astronomy.MoonPhaseAt(t)
	return info.AgeDays, info.Illumination, astronomy.MoonPhaseName(info)
}

// MoonDetail 返回完整月相信息（含盈缺方向与地心距）。
func MoonDetail(t time.Time) astronomy.MoonPhaseInfo {
	return astronomy.MoonPhaseAt(t)
}

// GalacticCoreHours 返回某地某夜银河核心可见的小时数与是否达到理想时长。
//
// 这里不再使用"按月份查表"的经验值：查表既无法反映纬度差异，也会在
// 春秋交界给出明显错误的结果。改为真实计算银心赤经赤纬的高度角轨迹，
// 并要求太阳已落入天文暗黑（-18°）以下。
//
// 只给纬度时无法确定当地经度，可见时长会因此出现小时级偏差；
// 需要精确结果时请改用 GalacticCoreWindowFor。
func GalacticCoreHours(t time.Time, lat float64) (hours float64, isOptimal bool) {
	window := astronomy.GalacticCoreWindow(t, astronomy.GeoPoint{Lat: lat, Lng: 0}, time.UTC, 15)
	hours = window.Hours()
	return hours, hours >= 2.5
}

// locationForLongitude 依据经度构造一个固定偏移时区，用于按当地日界线切分"夜"。
// 银心高度角只取决于 UTC 时刻与经纬度，时区仅决定"哪一夜"的归属；
// 每 15° 经度对应 1 小时偏移，足以正确划分夜晚。
func locationForLongitude(lng float64) *time.Location {
	offset := int(math.Round(lng/15.0)) * 3600
	return time.FixedZone("local", offset)
}

// GalacticCoreHoursAt 返回指定经纬度某夜银心可见的小时数。
func GalacticCoreHoursAt(t time.Time, lat, lng float64) float64 {
	window := astronomy.GalacticCoreWindow(t, astronomy.GeoPoint{Lat: lat, Lng: lng}, locationForLongitude(lng), 15)
	return window.Hours()
}

// GalacticCoreWindowFor 返回指定地点与日期下银心可见的具体时段。
func GalacticCoreWindowFor(t time.Time, lat, lng float64, loc *time.Location) (start, end time.Time, hours float64) {
	geo := astronomy.GeoPoint{Lat: lat, Lng: lng}
	window := astronomy.GalacticCoreWindow(t, geo, loc, 15)
	if !window.Valid {
		return time.Time{}, time.Time{}, 0
	}
	return window.Start, window.End, window.Hours()
}
