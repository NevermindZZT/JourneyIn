// Package astronomy 提供 JourneyIn 所需的太阳与月球星历计算。
//
// 太阳部分基于公开的 NOAA 太阳位置算法；月球部分基于 Meeus
// 《Astronomical Algorithms》第 47 章的截断 ELP-2000 理论。全部为纯 Go
// 浮点运算，不引入任何第三方依赖，可在 CGO_ENABLED=0 下交叉编译。
//
// 所有对外函数返回的时刻均使用调用方传入的 *time.Location。
package astronomy

import (
	"math"
	"time"
)

const (
	julianUnixEpoch = 2440587.5
	julianJ2000     = 2451545.0
)

func rad(deg float64) float64 { return deg * math.Pi / 180 }

func deg(r float64) float64 { return r * 180 / math.Pi }

// norm360 将角度归一化到 [0, 360)。
func norm360(v float64) float64 {
	v = math.Mod(v, 360)
	if v < 0 {
		v += 360
	}
	return v
}

// signedAngle 将角度归一化到 (-180, 180]。
func signedAngle(v float64) float64 {
	v = norm360(v)
	if v > 180 {
		v -= 360
	}
	return v
}

func clampUnit(v float64) float64 {
	if v > 1 {
		return 1
	}
	if v < -1 {
		return -1
	}
	return v
}

// JulianDay 返回时刻对应的儒略日。
func JulianDay(t time.Time) float64 {
	u := t.UTC()
	return julianUnixEpoch + float64(u.Unix())/86400 + float64(u.Nanosecond())/86400e9
}

func julianCenturies(jd float64) float64 { return (jd - julianJ2000) / 36525 }

// meanObliquity 返回给定儒略世纪数下的平黄赤交角（度）。
func meanObliquity(t float64) float64 {
	seconds := 21.448 - t*(46.8150+t*(0.00059-t*0.001813))
	return 23 + (26+seconds/60)/60
}

// nutationLongitude 返回黄经章动（度），采用 Meeus 第 22 章的低精度近似。
func nutationLongitude(t float64) float64 {
	omega := 125.04452 - 1934.136261*t
	lSun := 280.4665 + 36000.7698*t
	lMoon := 218.3165 + 481267.8813*t
	arcsec := -17.20*math.Sin(rad(omega)) -
		1.32*math.Sin(rad(2*lSun)) -
		0.23*math.Sin(rad(2*lMoon)) +
		0.21*math.Sin(rad(2*omega))
	return arcsec / 3600
}

// greenwichMeanSiderealTime 返回格林尼治平恒星时（度）。
func greenwichMeanSiderealTime(jd float64) float64 {
	t := julianCenturies(jd)
	theta := 280.46061837 + 360.98564736629*(jd-julianJ2000) +
		0.000387933*t*t - t*t*t/38710000
	return norm360(theta)
}

// horizontalFromEquatorial 将赤道坐标转换为地平坐标。
// 返回的方位角以正北为 0°，向东递增；高度为几何高度，不含大气折射。
func horizontalFromEquatorial(lat, lng, ra, dec, jd float64) (altitude, azimuth float64) {
	lst := norm360(greenwichMeanSiderealTime(jd) + lng)
	hourAngle := rad(signedAngle(lst - ra))
	phi := rad(lat)
	delta := rad(dec)

	sinAlt := math.Sin(phi)*math.Sin(delta) + math.Cos(phi)*math.Cos(delta)*math.Cos(hourAngle)
	altitude = deg(math.Asin(clampUnit(sinAlt)))
	azimuth = norm360(deg(math.Atan2(
		-math.Cos(delta)*math.Sin(hourAngle),
		math.Sin(delta)*math.Cos(phi)-math.Cos(delta)*math.Sin(phi)*math.Cos(hourAngle),
	)))
	return altitude, azimuth
}

// localMidnight 返回给定时刻在 tz 中所属本地日期的零点。
func localMidnight(t time.Time, tz *time.Location) time.Time {
	y, m, d := t.In(tz).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, tz)
}
