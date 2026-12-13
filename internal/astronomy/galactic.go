package astronomy

import (
	"math"
	"time"
)

// 银河系中心（人马座 A*）的 J2000 赤道坐标。
const (
	galacticCoreRA  = 266.41683
	galacticCoreDec = -29.00781
)

// GalacticCoreAt 返回给定时刻银河系中心的地平高度与方位角。
func GalacticCoreAt(t time.Time, geo GeoPoint) (altitude, azimuth float64) {
	return horizontalFromEquatorial(geo.Lat, geo.Lng, galacticCoreRA, galacticCoreDec, JulianDay(t))
}

// GalacticCoreWindow 返回本夜天文暗黑时段内银心高于 minAltitude 的最长连续时段。
// 若整夜都不可见则返回无效 Window。
func GalacticCoreWindow(date time.Time, geo GeoPoint, tz *time.Location, minAltitude float64) Window {
	if tz == nil {
		tz = time.UTC
	}
	events := SunEventsFor(date, geo, tz)
	next := SunEventsFor(date.AddDate(0, 0, 1), geo, tz)

	start := events.AstroDusk
	end := next.AstroDawn
	// 极昼或极夜导致天文暗夜缺失时，退化为民用昏影判断。
	if !start.Valid || !end.Valid || !end.Time.After(start.Time) {
		if !events.CivilDusk.Valid || !next.CivilDawn.Valid || !next.CivilDawn.Time.After(events.CivilDusk.Time) {
			return Window{}
		}
		start = events.CivilDusk
		end = next.CivilDawn
	}

	const step = 5 * time.Minute
	var best Window
	var runStart time.Time
	inRun := false
	for cursor := start.Time; !cursor.After(end.Time); cursor = cursor.Add(step) {
		alt, _ := GalacticCoreAt(cursor, geo)
		visible := alt >= minAltitude
		if visible && !inRun {
			runStart = cursor
			inRun = true
		}
		if !visible && inRun {
			candidate := Window{Start: runStart, End: cursor, Valid: true}
			if candidate.Hours() > best.Hours() {
				best = candidate
			}
			inRun = false
		}
	}
	if inRun {
		candidate := Window{Start: runStart, End: end.Time, Valid: true}
		if candidate.Hours() > best.Hours() {
			best = candidate
		}
	}
	// 端点细化：把起止各自推进到真实的高度交叉点。
	if best.Valid {
		best.Start = bisectAltitude(best.Start.Add(-step), best.Start, geo, minAltitude, true)
		best.End = bisectAltitude(best.End, best.End.Add(step), geo, minAltitude, false)
	}
	return best
}

// bisectAltitude 二分求银心高度等于 threshold 的时刻。
func bisectAltitude(lo, hi time.Time, geo GeoPoint, threshold float64, rising bool) time.Time {
	for hi.Sub(lo) > time.Second {
		mid := lo.Add(hi.Sub(lo) / 2)
		alt, _ := GalacticCoreAt(mid, geo)
		above := alt >= threshold
		if above == rising {
			hi = mid
		} else {
			lo = mid
		}
	}
	return lo.Add(hi.Sub(lo) / 2)
}

// AngularSeparation 返回两个方位角/高度角坐标之间的球面角距（度）。
func AngularSeparation(alt1, az1, alt2, az2 float64) float64 {
	phi1, phi2 := rad(alt1), rad(alt2)
	dAz := rad(az1 - az2)
	cosSep := math.Sin(phi1)*math.Sin(phi2) + math.Cos(phi1)*math.Cos(phi2)*math.Cos(dAz)
	return deg(math.Acos(clampUnit(cosSep)))
}
