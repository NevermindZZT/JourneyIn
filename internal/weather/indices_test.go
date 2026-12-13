package weather

import (
	"strings"
	"testing"
)

func f(v float64) *float64 { return &v }
func i(v int) *int         { return &v }

func buildNightHours(low, mid, high, vis, aod, precip int) []HourPoint {
	hours := make([]HourPoint, 0, 8)
	for hour := 20; hour < 24; hour++ {
		hours = append(hours, HourPoint{
			Time:           "2026-06-15T" + twoDigit(hour) + ":00",
			CloudCoverLow:  i(low),
			CloudCoverMid:  i(mid),
			CloudCoverHigh: i(high),
			VisibilityKm:   f(float64(vis)),
			AOD:            f(float64(aod) / 100),
			PrecipProbPct:  i(precip),
		})
	}
	for hour := 0; hour < 4; hour++ {
		hours = append(hours, HourPoint{
			Time:           "2026-06-16T" + twoDigit(hour) + ":00",
			CloudCoverLow:  i(low),
			CloudCoverMid:  i(mid),
			CloudCoverHigh: i(high),
			VisibilityKm:   f(float64(vis)),
			AOD:            f(float64(aod) / 100),
			PrecipProbPct:  i(precip),
		})
	}
	return hours
}

func twoDigit(v int) string {
	if v < 10 {
		return "0" + string(rune('0'+v))
	}
	return string(rune('0'+v/10)) + string(rune('0'+v%10))
}

func clearNightDay() DayAstro {
	return DayAstro{
		Date:             "2026-06-15",
		AstroDusk:        "20:30",
		AstroDawn:        "03:40",
		MoonPhaseName:    "新月/朔月",
		MoonIllumination: 0.02,
		GalacticHours:    5.2,
	}
}

func TestStargazingIndexPerfectNight(t *testing.T) {
	day := clearNightDay()
	result := StargazingIndex(buildNightHours(0, 0, 0, 30, 10, 0), day)
	if !result.Available {
		t.Fatalf("expected available index, got note %q", result.Note)
	}
	if result.Score < 95 {
		t.Errorf("perfect night score = %d, want >= 95", result.Score)
	}
	if result.Level != "极佳" {
		t.Errorf("level = %q, want 极佳", result.Level)
	}
	if len(result.Factors) == 0 {
		t.Fatalf("index must expose explainable factors")
	}
	if result.Window != "20:30-03:40" {
		t.Errorf("window = %q, want 20:30-03:40", result.Window)
	}
}

func TestStargazingIndexOvercastNight(t *testing.T) {
	day := clearNightDay()
	result := StargazingIndex(buildNightHours(100, 100, 100, 3, 90, 80), day)
	if !result.Available {
		t.Fatalf("expected available index")
	}
	if result.Score > 15 {
		t.Errorf("overcast night score = %d, want <= 15", result.Score)
	}
	if result.Level == "极佳" || result.Level == "良好" {
		t.Errorf("overcast night must not be rated %q", result.Level)
	}
}

func TestStargazingIndexMonotonicInCloudCover(t *testing.T) {
	day := clearNightDay()
	previous := 101
	for _, low := range []int{0, 20, 40, 60, 80, 100} {
		result := StargazingIndex(buildNightHours(low, 30, 40, 20, 20, 0), day)
		if result.Score > previous {
			t.Errorf("score increased with higher low cloud: %d > %d (low=%d)", result.Score, previous, low)
		}
		previous = result.Score
	}
}

func TestStargazingIndexPenalizesFullMoon(t *testing.T) {
	clear := clearNightDay()
	hours := buildNightHours(0, 0, 0, 30, 10, 0)
	clearScore := StargazingIndex(hours, clear).Score

	full := clearNightDay()
	full.MoonPhaseName = "满月/望月"
	full.MoonIllumination = 1.0
	fullScore := StargazingIndex(hours, full).Score

	if fullScore >= clearScore {
		t.Errorf("full moon score %d should be below new moon score %d", fullScore, clearScore)
	}
}

func TestStargazingIndexWithoutDataIsUnavailable(t *testing.T) {
	result := StargazingIndex(nil, clearNightDay())
	if result.Available {
		t.Fatalf("index must be unavailable without hourly data")
	}
	if result.Note == "" {
		t.Errorf("unavailable index must explain why")
	}
}

func TestStargazingIndexFactorsExplainScore(t *testing.T) {
	result := StargazingIndex(buildNightHours(10, 55, 70, 18, 30, 10), clearNightDay())
	if len(result.Factors) < 3 {
		t.Fatalf("expected at least 3 factors, got %d", len(result.Factors))
	}
	keys := map[string]bool{}
	for _, factor := range result.Factors {
		if factor.Key == "" || factor.Label == "" || factor.Value == "" {
			t.Errorf("factor missing descriptive fields: %+v", factor)
		}
		keys[factor.Key] = true
	}
	for _, want := range []string{"cloud_low", "cloud_mid", "cloud_high", "moon"} {
		if !keys[want] {
			t.Errorf("missing factor %q", want)
		}
	}
	if result.Summary == "" {
		t.Errorf("expected a human-readable summary")
	}
}

func TestNightHoursSplitsAtMidnight(t *testing.T) {
	day := clearNightDay()
	hours := []HourPoint{
		{Time: "2026-06-15T12:00"},
		{Time: "2026-06-15T20:30"},
		{Time: "2026-06-15T23:00"},
		{Time: "2026-06-16T03:00"},
		{Time: "2026-06-16T04:00"},
	}
	got := nightHours(hours, day)
	if len(got) != 3 {
		t.Fatalf("night hours = %d, want 3 (%v)", len(got), got)
	}
	for _, point := range got {
		if strings.HasSuffix(point.Time, "T12:00") || strings.HasSuffix(point.Time, "T04:00") {
			t.Errorf("daylight hour %q leaked into the night set", point.Time)
		}
	}
}

func TestSkySummaryDescribesLayers(t *testing.T) {
	point := HourPoint{CloudCoverLow: i(5), CloudCoverMid: i(50), CloudCoverHigh: i(60)}
	summary := SkySummary(point)
	if !strings.Contains(summary, "低云通透") || !strings.Contains(summary, "中云层次") || !strings.Contains(summary, "高云质感") {
		t.Errorf("summary = %q, want all three layer hints", summary)
	}
}

func TestIndexLevelThresholds(t *testing.T) {
	cases := map[int]string{
		95: "极佳", 80: "极佳", 70: "良好", 50: "一般", 30: "较差", 10: "不宜",
	}
	for score, want := range cases {
		if got := indexLevel(score); got != want {
			t.Errorf("indexLevel(%d) = %q, want %q", score, got, want)
		}
	}
}
