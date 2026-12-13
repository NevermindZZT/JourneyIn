package astronomy

import (
	"math"
	"testing"
	"time"
)

func mustLoad(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("load location %s: %v", name, err)
	}
	return loc
}

func minutesOfDay(t *testing.T, at time.Time, loc *time.Location) int {
	t.Helper()
	local := at.In(loc)
	return local.Hour()*60 + local.Minute()
}

func TestSunEventsMatchOpenMeteoReference(t *testing.T) {
	// 参考值来自 Open-Meteo（NOAA 算法），公差 ±2 分钟。
	cases := []struct {
		name            string
		lat, lng        float64
		tz, date        string
		riseMin, setMin int
	}{
		{"Hangzhou", 30.2741, 120.1551, "Asia/Shanghai", "2026-12-13", 6*60 + 46, 17 * 60},
		{"Beijing", 39.9042, 116.4074, "Asia/Shanghai", "2026-12-13", 7*60 + 27, 16*60 + 49},
		{"Sydney", -33.8688, 151.2093, "Australia/Sydney", "2026-12-13", 5*60 + 37, 20 * 60},
		{"Reykjavik", 64.1466, -21.9426, "Atlantic/Reykjavik", "2026-12-13", 11*60 + 12, 15*60 + 30},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loc := mustLoad(t, tc.tz)
			date, err := time.ParseInLocation("2006-01-02", tc.date, loc)
			if err != nil {
				t.Fatalf("parse date: %v", err)
			}
			events := SunEventsFor(date, GeoPoint{Lat: tc.lat, Lng: tc.lng}, loc)
			if !events.Sunrise.Valid || !events.Sunset.Valid {
				t.Fatalf("expected valid sunrise/sunset, got %+v", events)
			}
			if got := minutesOfDay(t, events.Sunrise.Time, loc); absInt(got-tc.riseMin) > 2 {
				t.Errorf("sunrise = %s, want ~%02d:%02d", events.Sunrise.Time.In(loc).Format("15:04"), tc.riseMin/60, tc.riseMin%60)
			}
			if got := minutesOfDay(t, events.Sunset.Time, loc); absInt(got-tc.setMin) > 2 {
				t.Errorf("sunset = %s, want ~%02d:%02d", events.Sunset.Time.In(loc).Format("15:04"), tc.setMin/60, tc.setMin%60)
			}
		})
	}
}

func TestSunEventOrdering(t *testing.T) {
	loc := mustLoad(t, "Asia/Shanghai")
	date := time.Date(2026, 12, 13, 0, 0, 0, 0, loc)
	e := SunEventsFor(date, GeoPoint{Lat: 30.2741, Lng: 120.1551}, loc)

	sequence := []struct {
		name   string
		moment Moment
	}{
		{"astroDawn", e.AstroDawn},
		{"nauticalDawn", e.NauticalDawn},
		{"civilDawn", e.CivilDawn},
		{"sunrise", e.Sunrise},
		{"sunset", e.Sunset},
		{"civilDusk", e.CivilDusk},
		{"nauticalDusk", e.NauticalDusk},
		{"astroDusk", e.AstroDusk},
	}
	for i := 1; i < len(sequence); i++ {
		if !sequence[i-1].moment.Valid || !sequence[i].moment.Valid {
			t.Fatalf("%s or %s invalid", sequence[i-1].name, sequence[i].name)
		}
		if !sequence[i].moment.Time.After(sequence[i-1].moment.Time) {
			t.Errorf("%s (%s) should be after %s (%s)",
				sequence[i].name, sequence[i].moment.Time.Format("15:04"),
				sequence[i-1].name, sequence[i-1].moment.Time.Format("15:04"))
		}
	}
	if e.SolarNoon.Before(e.Sunrise.Time) || e.SolarNoon.After(e.Sunset.Time) {
		t.Errorf("solar noon %s should lie between sunrise and sunset", e.SolarNoon.Format("15:04"))
	}
}

func TestGoldenAndBlueHourWindows(t *testing.T) {
	loc := mustLoad(t, "Asia/Shanghai")
	date := time.Date(2026, 12, 13, 0, 0, 0, 0, loc)
	e := SunEventsFor(date, GeoPoint{Lat: 30.2741, Lng: 120.1551}, loc)

	if !e.GoldenEvening.Valid || !e.BlueEvening.Valid {
		t.Fatalf("expected valid evening golden/blue hour windows")
	}
	// 黄金时刻应覆盖日落：起点在 +6°，终点在 -4°。
	if e.GoldenEvening.Start.After(e.Sunset.Time) {
		t.Errorf("golden hour should start before sunset")
	}
	if !e.GoldenEvening.End.After(e.Sunset.Time) {
		t.Errorf("golden hour should end after sunset")
	}
	// 蓝调时刻紧接黄金时刻，并在其之后结束。
	if e.BlueEvening.Start.Before(e.GoldenEvening.End.Add(-time.Second)) {
		t.Errorf("blue hour should begin when golden hour ends")
	}
	if !e.BlueEvening.End.After(e.BlueEvening.Start) {
		t.Errorf("blue hour end must follow its start")
	}
	if got := e.GoldenEvening.Hours(); got < 0.4 || got > 2.0 {
		t.Errorf("golden hour length = %.2fh, want roughly 0.5-1.5h", got)
	}
	if got := e.BlueEvening.Hours(); got <= 0 || got > 0.8 {
		t.Errorf("blue hour length = %.2fh, want under 0.8h", got)
	}
}

func TestPolarDayAndNight(t *testing.T) {
	loc := mustLoad(t, "Europe/Oslo")
	tromso := GeoPoint{Lat: 69.6492, Lng: 18.9553}

	winter := SunEventsFor(time.Date(2026, 12, 21, 0, 0, 0, 0, loc), tromso, loc)
	if winter.Sunrise.Valid || winter.Sunset.Valid {
		t.Errorf("polar night should have no sunrise/sunset, got %+v / %+v", winter.Sunrise, winter.Sunset)
	}

	summer := SunEventsFor(time.Date(2026, 6, 21, 0, 0, 0, 0, loc), tromso, loc)
	if summer.Sunrise.Valid || summer.Sunset.Valid {
		t.Errorf("midnight sun should have no sunrise/sunset, got %+v / %+v", summer.Sunrise, summer.Sunset)
	}
	if summer.AstroDusk.Valid {
		t.Errorf("midnight sun should have no astronomical dusk")
	}
}

func TestSunAtMatchesSunEvents(t *testing.T) {
	loc := mustLoad(t, "Asia/Shanghai")
	geo := GeoPoint{Lat: 30.2741, Lng: 120.1551}
	date := time.Date(2026, 12, 13, 0, 0, 0, 0, loc)
	e := SunEventsFor(date, geo, loc)

	if alt, _ := SunAt(e.Sunrise.Time, geo); math.Abs(alt-altitudeSunrise) > 0.05 {
		t.Errorf("sun altitude at sunrise = %.3f, want %.3f", alt, altitudeSunrise)
	}
	if alt, _ := SunAt(e.SolarNoon, geo); alt < 20 || alt > 45 {
		t.Errorf("winter solstice noon altitude = %.2f deg at lat 30, want 20-45", alt)
	}
	// 正午太阳方位角应在正南附近（北半球）。
	if _, az := SunAt(e.SolarNoon, geo); math.Abs(az-180) > 5 {
		t.Errorf("solar noon azimuth = %.1f, want near 180", az)
	}
}

func TestMoonPhaseProgression(t *testing.T) {
	loc := mustLoad(t, "Asia/Shanghai")
	dates := []struct {
		date     string
		waxing   bool
		minIllum float64
		maxIllum float64
	}{
		{"2026-12-13", true, 0.05, 0.25},
		{"2026-12-24", false, 0.97, 1.0},
		{"2026-12-27", false, 0.75, 0.95},
	}
	for _, tc := range dates {
		at, err := time.ParseInLocation("2006-01-02", tc.date, loc)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		info := MoonPhaseAt(at.Add(12 * time.Hour))
		if info.Illumination < tc.minIllum || info.Illumination > tc.maxIllum {
			t.Errorf("%s illumination = %.3f, want %.2f-%.2f", tc.date, info.Illumination, tc.minIllum, tc.maxIllum)
		}
		if info.Waxing != tc.waxing {
			t.Errorf("%s waxing = %v, want %v (phase angle %.1f)", tc.date, info.Waxing, tc.waxing, info.PhaseAngle)
		}
	}
}

func TestMoonPhaseFullCycleIsMonotonic(t *testing.T) {
	loc := mustLoad(t, "Asia/Shanghai")
	start := time.Date(2026, 12, 9, 0, 0, 0, 0, loc)
	var previous float64 = -1
	illuminations := make([]float64, 0, 30)
	for day := 0; day < 30; day++ {
		info := MoonPhaseAt(start.AddDate(0, 0, day).Add(12 * time.Hour))
		if info.Illumination < 0 || info.Illumination > 1 {
			t.Fatalf("illumination %.3f out of range on day %d", info.Illumination, day)
		}
		if previous >= 0 && math.Abs(info.Illumination-previous) > 0.15 {
			t.Errorf("illumination jumped %.3f -> %.3f on day %d", previous, info.Illumination, day)
		}
		previous = info.Illumination
		illuminations = append(illuminations, info.Illumination)
	}
	peak := 0.0
	for _, v := range illuminations {
		peak = math.Max(peak, v)
	}
	if peak < 0.95 {
		t.Errorf("expected a full moon (>=0.95) within a synodic month, peak = %.3f", peak)
	}
}

func TestMoonEventsAndTransit(t *testing.T) {
	loc := mustLoad(t, "Asia/Shanghai")
	geo := GeoPoint{Lat: 30.2741, Lng: 120.1551}
	date := time.Date(2026, 12, 13, 0, 0, 0, 0, loc)
	events := MoonEventsFor(date, geo, loc)

	if !events.Rise.Valid || !events.Set.Valid {
		t.Fatalf("expected valid moonrise/moonset for %s, got %+v", events.Date, events)
	}
	if !events.Rise.Time.After(date) || !events.Rise.Time.Before(date.Add(24*time.Hour)) {
		t.Errorf("moonrise %s outside the local day", events.Rise.Time.Format(time.RFC3339))
	}
	if !events.Transit.Valid {
		t.Fatalf("expected a moon transit")
	}
	transitAltitude, _, _, _ := MoonAt(events.Transit.Time, geo)
	riseAltitude, _, _, _ := MoonAt(events.Rise.Time, geo)
	if transitAltitude <= riseAltitude {
		t.Errorf("transit altitude %.2f should exceed rise altitude %.2f", transitAltitude, riseAltitude)
	}
	if math.Abs(riseAltitude) > 1.0 {
		t.Errorf("moon altitude at rise = %.2f deg, want near 0", riseAltitude)
	}
}

func TestMoonPhaseNameMapping(t *testing.T) {
	cases := []struct {
		angle float64
		want  string
	}{
		{2, "新月/朔月"},
		{50, "峨眉月"},
		{90, "上弦月"},
		{140, "盈凸月"},
		{180, "满月/望月"},
		{220, "亏凸月"},
		{270, "下弦月"},
		{330, "残月"},
	}
	for _, tc := range cases {
		if got := MoonPhaseName(MoonPhaseInfo{PhaseAngle: tc.angle}); got != tc.want {
			t.Errorf("MoonPhaseName(%.0f) = %q, want %q", tc.angle, got, tc.want)
		}
	}
}

func TestGalacticCoreSeasonalVisibility(t *testing.T) {
	loc := mustLoad(t, "Asia/Shanghai")
	geo := GeoPoint{Lat: 30.2741, Lng: 120.1551}

	// 夏季：银心整夜高悬，应有可观窗口。
	summer := GalacticCoreWindow(time.Date(2026, 6, 15, 0, 0, 0, 0, loc), geo, loc, 15)
	if !summer.Valid || summer.Hours() < 3 {
		t.Errorf("June galactic core window = %.2fh, want >= 3h", summer.Hours())
	}

	// 冬季：银心与太阳同向，本地不可见。
	winter := GalacticCoreWindow(time.Date(2026, 12, 15, 0, 0, 0, 0, loc), geo, loc, 15)
	if winter.Valid {
		t.Errorf("December galactic core should be invisible, got %.2fh", winter.Hours())
	}

	// 提高最低高度角，窗口应严格收窄。
	summerHigh := GalacticCoreWindow(time.Date(2026, 6, 15, 0, 0, 0, 0, loc), geo, loc, 30)
	if summerHigh.Hours() > summer.Hours() {
		t.Errorf("higher altitude threshold should not widen the window: %.2fh > %.2fh", summerHigh.Hours(), summer.Hours())
	}
}

func TestGalacticCoreWindowWithinAstronomicalNight(t *testing.T) {
	loc := mustLoad(t, "Asia/Shanghai")
	geo := GeoPoint{Lat: 30.2741, Lng: 120.1551}
	date := time.Date(2026, 6, 15, 0, 0, 0, 0, loc)
	window := GalacticCoreWindow(date, geo, loc, 15)
	if !window.Valid {
		t.Fatalf("expected a valid window in June")
	}
	dusk := SunEventsFor(date, geo, loc).AstroDusk
	if !dusk.Valid {
		t.Fatalf("expected astronomical dusk")
	}
	if window.Start.Before(dusk.Time.Add(-time.Minute)) {
		t.Errorf("window starts %s before astronomical dusk %s", window.Start.Format("15:04"), dusk.Time.Format("15:04"))
	}
}

func TestAngularSeparation(t *testing.T) {
	if got := AngularSeparation(45, 0, 45, 0); got > 0.001 {
		t.Errorf("identical coordinates separation = %.4f, want 0", got)
	}
	if got := AngularSeparation(90, 0, 0, 0); math.Abs(got-90) > 0.001 {
		t.Errorf("zenith to horizon separation = %.4f, want 90", got)
	}
	if got := AngularSeparation(30, 0, 30, 180); math.Abs(got-120) > 0.001 {
		t.Errorf("separation across the sky = %.4f, want 120", got)
	}
}

func TestJulianDayKnownValue(t *testing.T) {
	// 2000-01-01T12:00:00Z 的儒略日应为 2451545.0
	got := JulianDay(time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC))
	if math.Abs(got-julianJ2000) > 1e-6 {
		t.Errorf("JulianDay(J2000) = %.6f, want %.1f", got, julianJ2000)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
