package astronomy

import (
	"math"
	"time"
)

// lunarTerm 是 Meeus 第 47 章月球黄经/距离级数的一项。
// 各系数为 Σl（1e-6 度）与 Σr（1e-3 km）；M 出现时需乘偏心率因子 E。
type lunarTerm struct {
	d, m, mp, f float64
	l, r        float64
}

// lunarLatTerm 是月球黄纬级数的一项。
type lunarLatTerm struct {
	d, m, mp, f float64
	b           float64
}

// 表 47.A：月球黄经与地心距的主要周期项（60 项，精度约 10 角秒）。
var lunarLongitudeTerms = []lunarTerm{
	{0, 0, 1, 0, 6288774, -20905355},
	{2, 0, -1, 0, 1274027, -3699111},
	{2, 0, 0, 0, 658314, -2955968},
	{0, 0, 2, 0, 213618, -569925},
	{0, 1, 0, 0, -185116, 48888},
	{0, 0, 0, 2, -114332, -3149},
	{2, 0, -2, 0, 58793, 246158},
	{2, -1, -1, 0, 57066, -152138},
	{2, 0, 1, 0, 53322, -170733},
	{2, -1, 0, 0, 45758, -204586},
	{0, 1, -1, 0, -40923, -129620},
	{1, 0, 0, 0, -34720, 108743},
	{0, 1, 1, 0, -30383, 104755},
	{2, 0, 0, -2, 15327, 10321},
	{0, 0, 1, 2, -12528, 0},
	{0, 0, 1, -2, 10980, 79661},
	{4, 0, -1, 0, 10675, -34782},
	{0, 0, 3, 0, 10034, -23210},
	{4, 0, -2, 0, 8548, -21636},
	{2, 1, -1, 0, -7888, 24208},
	{2, 1, 0, 0, -6766, 30824},
	{1, 0, -1, 0, -5163, -8379},
	{1, 1, 0, 0, 4987, -16675},
	{2, -1, 1, 0, 4036, -12831},
	{2, 0, 2, 0, 3994, -10445},
	{4, 0, 0, 0, 3861, -11650},
	{2, 0, -3, 0, 3665, 14403},
	{0, 1, -2, 0, -2689, -7003},
	{2, 0, -1, 2, -2602, 0},
	{2, -1, -2, 0, 2390, 10056},
	{1, 0, 1, 0, -2348, 6322},
	{2, -2, 0, 0, 2236, -9884},
	{0, 1, 2, 0, -2120, 5751},
	{0, 2, 0, 0, -2069, 0},
	{2, -2, -1, 0, 2048, -4950},
	{2, 0, 1, -2, -1773, 4130},
	{2, 0, 0, 2, -1595, 0},
	{4, -1, -1, 0, 1215, -3958},
	{0, 0, 2, 2, -1110, 0},
	{3, 0, -1, 0, -892, 3258},
	{2, 1, 1, 0, -810, 2616},
	{4, -1, -2, 0, 759, -1897},
	{0, 2, -1, 0, -713, -2117},
	{2, 2, -1, 0, -700, 2354},
	{2, 1, -2, 0, 691, 0},
	{2, -1, 0, -2, 596, 0},
	{4, 0, 1, 0, 549, -1423},
	{0, 0, 4, 0, 537, -1117},
	{4, -1, 0, 0, 520, -1571},
	{1, 0, -2, 0, -487, -1739},
	{2, 1, 0, -2, -399, 0},
	{0, 0, 2, -2, -381, -4421},
	{1, 1, 1, 0, 351, 0},
	{3, 0, -2, 0, -340, 0},
	{4, 0, -3, 0, 330, 0},
	{2, -1, 2, 0, 327, 0},
	{0, 2, 1, 0, -323, 1165},
	{1, 1, -1, 0, 299, 0},
	{2, 0, 3, 0, 294, 0},
	{2, 0, -1, -2, 0, 8752},
}

// 表 47.B：月球黄纬的主要周期项。
var lunarLatitudeTerms = []lunarLatTerm{
	{0, 0, 0, 1, 5128122},
	{0, 0, 1, 1, 280602},
	{0, 0, 1, -1, 277693},
	{2, 0, 0, -1, 173237},
	{2, 0, -1, 1, 55413},
	{2, 0, -1, -1, 46271},
	{2, 0, 0, 1, 32573},
	{0, 0, 2, 1, 17198},
	{2, 0, 1, -1, 9266},
	{0, 0, 2, -1, 8822},
	{2, -1, 0, -1, 8216},
	{2, 0, -2, -1, 4324},
	{2, 0, 1, 1, 4200},
	{2, 1, 0, -1, -3359},
	{2, -1, -1, 1, 2463},
	{2, -1, 0, 1, 2211},
	{2, -1, -1, -1, 2065},
	{0, 1, -1, -1, -1870},
	{4, 0, -1, -1, 1828},
	{0, 1, 0, 1, -1794},
	{0, 0, 0, 3, -1749},
	{0, 1, -1, 1, -1565},
	{1, 0, 0, 1, -1491},
	{0, 1, 1, 1, -1475},
	{0, 1, 1, -1, -1410},
	{0, 1, 0, -1, -1344},
	{1, 0, 0, -1, -1335},
	{0, 0, 3, 1, 1107},
	{4, 0, 0, -1, 1021},
	{4, 0, -1, 1, 833},
	{0, 0, 1, -3, 777},
	{4, 0, -2, 1, 671},
	{2, 0, 0, -3, 607},
	{2, 0, 2, -1, 596},
	{2, -1, 1, -1, 491},
	{2, 0, -2, 1, -451},
	{0, 0, 3, -1, 439},
	{2, 0, 2, 1, 422},
	{2, 0, -3, -1, 421},
	{2, 1, -1, 1, -366},
	{2, 1, 0, 1, -351},
	{4, 0, 0, 1, 331},
	{2, -1, 1, 1, 315},
	{2, -2, 0, -1, 302},
	{0, 0, 1, 3, -283},
	{2, 1, 1, -1, -229},
	{1, 1, 0, -1, 223},
	{1, 1, 0, 1, 223},
	{0, 1, -2, -1, -220},
	{2, 1, -1, -1, -220},
	{1, 0, 1, 1, -185},
	{2, -1, -2, -1, 181},
	{0, 1, 2, 1, -177},
	{4, 0, -2, -1, 176},
	{4, -1, -1, -1, 166},
	{1, 0, 1, -1, -164},
	{4, 0, 1, -1, 132},
	{1, 0, -1, -1, -119},
	{4, -1, 0, -1, 115},
	{2, -2, 0, 1, 107},
}

// SynodicMonth 是平均朔望月长度（天）。
const SynodicMonth = 29.530588853

// eccentricityFactor 返回 Meeus 的偏心率修正因子 E 的幂。
func eccentricityFactor(e, power float64) float64 {
	switch int(power) {
	case 0:
		return 1
	case 1:
		return e
	case 2:
		return e * e
	default:
		return math.Pow(e, power)
	}
}

type lunarPosition struct {
	rightAscension float64
	declination    float64
	eclipticLon    float64
	eclipticLat    float64
	distanceKm     float64
}

// moonPositionAt 计算给定儒略日的月球地心视位置。
func moonPositionAt(jd float64) lunarPosition {
	t := julianCenturies(jd)

	lPrime := 218.3164477 + 481267.88123421*t - 0.0015786*t*t +
		t*t*t/538841 - t*t*t*t/65194000
	d := 297.8501921 + 445267.1114034*t - 0.0018819*t*t +
		t*t*t/545868 - t*t*t*t/113065000
	m := 357.5291092 + 35999.0502909*t - 0.0001536*t*t + t*t*t/24490000
	mPrime := 134.9633964 + 477198.8675055*t + 0.0087414*t*t +
		t*t*t/69699 - t*t*t*t/14712000
	f := 93.2720950 + 483202.0175233*t - 0.0036539*t*t -
		t*t*t/3526000 + t*t*t*t/863310000

	a1 := 119.75 + 131.849*t
	a2 := 53.09 + 479264.290*t
	a3 := 313.45 + 481266.484*t
	e := 1 - 0.002516*t - 0.0000074*t*t

	dRad, mRad, mpRad, fRad := rad(d), rad(m), rad(mPrime), rad(f)
	var sumL, sumR, sumB float64
	for _, term := range lunarLongitudeTerms {
		arg := term.d*dRad + term.m*mRad + term.mp*mpRad + term.f*fRad
		factor := eccentricityFactor(e, math.Abs(term.m))
		sumL += term.l * factor * math.Sin(arg)
		sumR += term.r * factor * math.Cos(arg)
	}
	for _, term := range lunarLatitudeTerms {
		arg := term.d*dRad + term.m*mRad + term.mp*mpRad + term.f*fRad
		factor := eccentricityFactor(e, math.Abs(term.m))
		sumB += term.b * factor * math.Sin(arg)
	}

	lPrimeRad, fRad2 := rad(lPrime), rad(f)
	sumL += 3958*math.Sin(rad(a1)) +
		1962*math.Sin(lPrimeRad-fRad2) +
		318*math.Sin(rad(a2))
	sumB += -2235*math.Sin(lPrimeRad) +
		382*math.Sin(rad(a3)) +
		175*math.Sin(rad(a1)-fRad2) +
		175*math.Sin(rad(a1)+fRad2) +
		127*math.Sin(lPrimeRad-mpRad) -
		115*math.Sin(lPrimeRad+mpRad)

	eclipticLon := norm360(lPrime + sumL/1e6 + nutationLongitude(t))
	eclipticLat := sumB / 1e6
	distance := 385000.56 + sumR/1000

	obliquity := meanObliquity(t) + 0.00256*math.Cos(rad(125.04-1934.136*t))
	lonRad, latRad, oblRad := rad(eclipticLon), rad(eclipticLat), rad(obliquity)
	rightAscension := norm360(deg(math.Atan2(
		math.Sin(lonRad)*math.Cos(oblRad)-math.Tan(latRad)*math.Sin(oblRad),
		math.Cos(lonRad),
	)))
	declination := deg(math.Asin(
		math.Sin(latRad)*math.Cos(oblRad) +
			math.Cos(latRad)*math.Sin(oblRad)*math.Sin(lonRad),
	))

	return lunarPosition{
		rightAscension: rightAscension,
		declination:    declination,
		eclipticLon:    eclipticLon,
		eclipticLat:    eclipticLat,
		distanceKm:     distance,
	}
}

// MoonAt 返回给定时刻月球的地平坐标、地心距与地平视差（度）。
func MoonAt(t time.Time, geo GeoPoint) (altitude, azimuth, distanceKm, parallaxDeg float64) {
	jd := JulianDay(t)
	pos := moonPositionAt(jd)
	altitude, azimuth = horizontalFromEquatorial(geo.Lat, geo.Lng, pos.rightAscension, pos.declination, jd)
	parallax := deg(math.Asin(6378.14 / pos.distanceKm))
	return altitude, azimuth, pos.distanceKm, parallax
}

// moonRiseAltitude 返回包含视差与折射修正后的月出/月落判定高度（度）。
// Meeus 建议取 h0 = 0.7275π − 34'，其中 π 为地平视差。
func moonRiseAltitude(distanceKm float64) float64 {
	parallax := deg(math.Asin(6378.14 / distanceKm))
	return 0.7275*parallax - 34.0/60.0
}

// MoonPhaseInfo 描述某时刻的月相。
type MoonPhaseInfo struct {
	AgeDays      float64 // 距上次朔的天数
	Illumination float64 // 月面照亮比例 0~1
	PhaseAngle   float64 // 日月角距 0~360，0 为朔、180 为望
	Waxing       bool    // 是否为盈（渐圆）
	DistanceKm   float64
}

// MoonPhaseAt 计算给定时刻的月相。
func MoonPhaseAt(t time.Time) MoonPhaseInfo {
	jd := JulianDay(t)
	moon := moonPositionAt(jd)
	sun := sunPositionAt(jd)

	// 以黄经差表述日月角距（0=朔，180=望），完整保留 0~360 的盈缺方向。
	elongation := norm360(moon.eclipticLon - sun.apparentLongitude)

	// 照亮比例 k = (1 − cos ψ) / 2。计入月球黄纬可修正 ±1% 量级的偏差。
	cosPsi := clampUnit(math.Cos(rad(moon.eclipticLat)) * math.Cos(rad(elongation)))
	psi := deg(math.Acos(cosPsi))
	illumination := (1 - math.Cos(rad(psi))) / 2

	return MoonPhaseInfo{
		AgeDays:      elongation / 360 * SynodicMonth,
		Illumination: illumination,
		PhaseAngle:   elongation,
		Waxing:       elongation < 180,
		DistanceKm:   moon.distanceKm,
	}
}

// MoonEvents 描述某本地日期的月升月落。
type MoonEvents struct {
	Date    string
	Rise    Moment
	Set     Moment
	Transit Moment
}

// MoonEventsFor 计算某本地日期的月升、月落与中天时刻。
func MoonEventsFor(date time.Time, geo GeoPoint, tz *time.Location) MoonEvents {
	if tz == nil {
		tz = time.UTC
	}
	midnight := localMidnight(date, tz)
	end := midnight.Add(24 * time.Hour)
	events := MoonEvents{Date: midnight.Format("2006-01-02")}

	altitudeAt := func(t time.Time) float64 {
		jd := JulianDay(t)
		pos := moonPositionAt(jd)
		alt, _ := horizontalFromEquatorial(geo.Lat, geo.Lng, pos.rightAscension, pos.declination, jd)
		return alt - moonRiseAltitude(pos.distanceKm)
	}

	const step = 10 * time.Minute
	prevTime := midnight
	prev := altitudeAt(prevTime)
	bestAltitude := prev
	bestTime := prevTime
	for cursor := midnight.Add(step); !cursor.After(end); cursor = cursor.Add(step) {
		value := altitudeAt(cursor)
		if value > bestAltitude {
			bestAltitude = value
			bestTime = cursor
		}
		if prev < 0 && value >= 0 && !events.Rise.Valid {
			events.Rise = Moment{Time: bisectCrossing(prevTime, cursor, altitudeAt, true), Valid: true}
		}
		if prev >= 0 && value < 0 && !events.Set.Valid {
			events.Set = Moment{Time: bisectCrossing(prevTime, cursor, altitudeAt, false), Valid: true}
		}
		prevTime, prev = cursor, value
	}
	// 中天：以 10 分钟为粒度找到最高点后再局部细化。
	lo, hi := bestTime.Add(-step), bestTime.Add(step)
	for i := 0; i < 40 && hi.Sub(lo) > time.Second; i++ {
		m1 := lo.Add(hi.Sub(lo) / 3)
		m2 := hi.Add(-hi.Sub(lo) / 3)
		if altitudeAt(m1) < altitudeAt(m2) {
			lo = m1
		} else {
			hi = m2
		}
	}
	events.Transit = Moment{Time: lo.Add(hi.Sub(lo) / 2), Valid: true}
	return events
}

// bisectCrossing 在 [lo, hi] 内二分求高度零交叉点。
func bisectCrossing(lo, hi time.Time, f func(time.Time) float64, rising bool) time.Time {
	for hi.Sub(lo) > time.Second {
		mid := lo.Add(hi.Sub(lo) / 2)
		above := f(mid) >= 0
		if above == rising {
			hi = mid
		} else {
			lo = mid
		}
	}
	return lo.Add(hi.Sub(lo) / 2)
}

// MoonPhaseName 返回中文月相名称。
func MoonPhaseName(info MoonPhaseInfo) string {
	switch {
	case info.PhaseAngle < 12 || info.PhaseAngle > 348:
		return "新月/朔月"
	case info.PhaseAngle < 78:
		return "峨眉月"
	case info.PhaseAngle < 102:
		return "上弦月"
	case info.PhaseAngle < 168:
		return "盈凸月"
	case info.PhaseAngle <= 192:
		return "满月/望月"
	case info.PhaseAngle < 258:
		return "亏凸月"
	case info.PhaseAngle < 282:
		return "下弦月"
	default:
		return "残月"
	}
}
