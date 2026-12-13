package astronomy

import (
	"math"
	"time"
)

// GeoPoint 是 WGS-84 经纬度（北纬、东经为正）。
type GeoPoint struct {
	Lat float64
	Lng float64
}

// Moment 表示一个可能不存在的时刻（例如极夜的日出）。
type Moment struct {
	Time  time.Time
	Valid bool
}

// Window 表示一个可能不存在的时段（例如极昼的黄金时刻）。
type Window struct {
	Start time.Time
	End   time.Time
	Valid bool
}

// Hours 返回时段长度（小时）；无效时段返回 0。
func (w Window) Hours() float64 {
	if !w.Valid {
		return 0
	}
	return w.End.Sub(w.Start).Hours()
}

// Contains 判断时刻是否落在时段内。
func (w Window) Contains(t time.Time) bool {
	return w.Valid && !t.Before(w.Start) && t.Before(w.End)
}

// SunEvents 描述某本地日期在某地点的太阳事件。
type SunEvents struct {
	Date          string
	SolarNoon     time.Time
	Sunrise       Moment
	Sunset        Moment
	CivilDawn     Moment
	CivilDusk     Moment
	NauticalDawn  Moment
	NauticalDusk  Moment
	AstroDawn     Moment
	AstroDusk     Moment
	GoldenMorning Window
	GoldenEvening Window
	BlueMorning   Window
	BlueEvening   Window
	Daylight      time.Duration
}

// 太阳高度判定基准（几何高度，单位度）。
const (
	altitudeSunrise      = -0.833 // 大气折射 34' + 太阳视半径 16'
	altitudeCivil        = -6.0
	altitudeNautical     = -12.0
	altitudeAstronomical = -18.0
	altitudeGoldenTop    = 6.0  // 黄金时刻上界
	altitudeGoldenBottom = -4.0 // 黄金时刻下界
	altitudeBlueBottom   = -6.0 // 蓝调时刻下界
)

type sunPosition struct {
	apparentLongitude float64
	rightAscension    float64
	declination       float64
	equationOfTime    float64 // 分钟；为正值表示日晷快于平太阳时
}

// sunPositionAt 返回给定儒略日的太阳视位置与均时差。
func sunPositionAt(jd float64) sunPosition {
	t := julianCenturies(jd)

	l0 := norm360(280.46646 + t*(36000.76983+0.0003032*t))
	m := 357.52911 + t*(35999.05029-0.0001537*t)
	e := 0.016708634 - t*(0.000042037+0.0000001267*t)
	mRad := rad(m)

	center := math.Sin(mRad)*(1.914602-t*(0.004817+0.000014*t)) +
		math.Sin(2*mRad)*(0.019993-0.000101*t) +
		math.Sin(3*mRad)*0.000289
	trueLongitude := l0 + center
	omega := 125.04 - 1934.136*t
	apparent := trueLongitude - 0.00569 - 0.00478*math.Sin(rad(omega))

	obliquity := meanObliquity(t) + 0.00256*math.Cos(rad(omega))
	declination := deg(math.Asin(math.Sin(rad(obliquity)) * math.Sin(rad(apparent))))
	rightAscension := norm360(deg(math.Atan2(
		math.Cos(rad(obliquity))*math.Sin(rad(apparent)),
		math.Cos(rad(apparent)),
	)))

	y := math.Tan(rad(obliquity) / 2)
	y *= y
	equation := y*math.Sin(2*rad(l0)) -
		2*e*math.Sin(mRad) +
		4*e*y*math.Sin(mRad)*math.Cos(2*rad(l0)) -
		0.5*y*y*math.Sin(4*rad(l0)) -
		1.25*e*e*math.Sin(2*mRad)

	return sunPosition{
		apparentLongitude: norm360(apparent),
		rightAscension:    rightAscension,
		declination:       declination,
		equationOfTime:    4 * deg(equation),
	}
}

// SunAt 返回给定时刻太阳的地平坐标（几何高度，不含折射）。
func SunAt(t time.Time, geo GeoPoint) (altitude, azimuth float64) {
	jd := JulianDay(t)
	pos := sunPositionAt(jd)
	return horizontalFromEquatorial(geo.Lat, geo.Lng, pos.rightAscension, pos.declination, jd)
}

// solarNoon 返回本地日期上太阳正午的时刻及当时的太阳位置。
func solarNoon(date time.Time, geo GeoPoint, tz *time.Location) (time.Time, sunPosition) {
	midnight := localMidnight(date, tz)
	noon := midnight.Add(12 * time.Hour)
	pos := sunPositionAt(JulianDay(noon))
	for i := 0; i < 3; i++ {
		_, offset := noon.Zone()
		hours := 12 - geo.Lng/15 - pos.equationOfTime/60 + float64(offset)/3600
		noon = midnight.Add(time.Duration(hours * float64(time.Hour)))
		pos = sunPositionAt(JulianDay(noon))
	}
	return noon, pos
}

// sunCrossing 返回太阳高度等于 altitude 的时刻。rising 为 true 取上升段，否则取下降段。
func sunCrossing(noon time.Time, lat, declination, altitude float64, rising bool) (time.Time, bool) {
	phi := rad(lat)
	delta := rad(declination)
	denominator := math.Cos(phi) * math.Cos(delta)
	if math.Abs(denominator) < 1e-12 {
		return time.Time{}, false
	}
	cosHourAngle := (math.Sin(rad(altitude)) - math.Sin(phi)*math.Sin(delta)) / denominator
	if cosHourAngle > 1 || cosHourAngle < -1 {
		return time.Time{}, false
	}
	hours := deg(math.Acos(cosHourAngle)) / 15
	if rising {
		return noon.Add(-time.Duration(hours * float64(time.Hour))), true
	}
	return noon.Add(time.Duration(hours * float64(time.Hour))), true
}

// SunEventsFor 计算某本地日期的太阳事件。date 的日期部分按 tz 解释。
func SunEventsFor(date time.Time, geo GeoPoint, tz *time.Location) SunEvents {
	if tz == nil {
		tz = time.UTC
	}
	midnight := localMidnight(date, tz)
	noon, pos := solarNoon(date, geo, tz)
	events := SunEvents{
		Date:      midnight.Format("2006-01-02"),
		SolarNoon: noon,
	}

	moment := func(dst *Moment, altitude float64, rising bool) {
		if at, ok := sunCrossing(noon, geo.Lat, pos.declination, altitude, rising); ok {
			dst.Time = at
			dst.Valid = true
		}
	}
	window := func(dst *Window, startAltitude float64, startRising bool, endAltitude float64, endRising bool) {
		start, okStart := sunCrossing(noon, geo.Lat, pos.declination, startAltitude, startRising)
		end, okEnd := sunCrossing(noon, geo.Lat, pos.declination, endAltitude, endRising)
		if okStart && okEnd && end.After(start) {
			dst.Start = start
			dst.End = end
			dst.Valid = true
		}
	}

	moment(&events.Sunrise, altitudeSunrise, true)
	moment(&events.Sunset, altitudeSunrise, false)
	moment(&events.CivilDawn, altitudeCivil, true)
	moment(&events.CivilDusk, altitudeCivil, false)
	moment(&events.NauticalDawn, altitudeNautical, true)
	moment(&events.NauticalDusk, altitudeNautical, false)
	moment(&events.AstroDawn, altitudeAstronomical, true)
	moment(&events.AstroDusk, altitudeAstronomical, false)

	// 黄金时刻：太阳高度介于 -4° 与 +6° 之间。
	window(&events.GoldenMorning, altitudeGoldenBottom, true, altitudeGoldenTop, true)
	window(&events.GoldenEvening, altitudeGoldenTop, false, altitudeGoldenBottom, false)
	// 蓝调时刻：太阳高度介于 -6° 与 -4° 之间。
	window(&events.BlueMorning, altitudeBlueBottom, true, altitudeGoldenBottom, true)
	window(&events.BlueEvening, altitudeGoldenBottom, false, altitudeBlueBottom, false)

	if events.Sunrise.Valid && events.Sunset.Valid {
		events.Daylight = events.Sunset.Time.Sub(events.Sunrise.Time)
	}
	return events
}
