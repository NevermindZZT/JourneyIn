package weather

import (
	"strconv"
	"strings"
	"testing"
)

func glowHours(mid, high, low, precip, humidity int, vis, aod float64) []HourPoint {
	hours := make([]HourPoint, 0, 4)
	for _, clock := range []string{"16:00", "17:00"} {
		hours = append(hours, HourPoint{
			Time:            "2026-06-15T" + clock + ":00",
			CloudCoverMid:   i(mid),
			CloudCoverHigh:  i(high),
			CloudCoverLow:   i(low),
			PrecipProbPct:   i(precip),
			HumidityPercent: f(float64(humidity)),
			VisibilityKm:    f(vis),
			AOD:             f(aod),
		})
	}
	return hours
}

func glowDay() DayAstro {
	return DayAstro{
		Date:             "2026-06-15",
		Sunrise:          "05:00",
		Sunset:           "19:00",
		GoldenEvening:    "17:14-18:04",
		BlueEvening:      "18:04-18:14",
		GoldenMorning:    "04:56-05:46",
		BlueMorning:      "04:46-04:56",
		MoonIllumination: 0.1,
		MoonPhaseName:    "峨眉月",
	}
}

func TestGlowIndexIdealCondition(t *testing.T) {
	hours := glowHours(50, 40, 8, 5, 60, 25, 0.22)
	result := GlowIndex(hours, glowDay(), false)
	if !result.Available {
		t.Fatalf("expected available glow index, note=%q", result.Note)
	}
	if result.Kind != IndexGlowEvening {
		t.Errorf("kind = %q, want %q", result.Kind, IndexGlowEvening)
	}
	if result.Window != "17:14-18:04" {
		t.Errorf("window = %q", result.Window)
	}
	if result.Probability == nil {
		t.Fatalf("glow index must expose a separate probability")
	}
	if *result.Probability < 80 {
		t.Errorf("ideal condition probability = %d, want >= 80", *result.Probability)
	}
	if result.Score < 70 {
		t.Errorf("ideal condition quality = %d, want >= 70", result.Score)
	}
	if result.Note != glowExperimentalNote {
		t.Errorf("note = %q, want the experimental disclaimer", result.Note)
	}
	if len(result.Factors) == 0 {
		t.Errorf("glow index must expose explainable factors")
	}
}

func TestGlowIndexBlockedByLowCloud(t *testing.T) {
	blocked := GlowIndex(glowHours(50, 40, 85, 5, 60, 25, 0.22), glowDay(), false)
	clear := GlowIndex(glowHours(50, 40, 5, 5, 60, 25, 0.22), glowDay(), false)
	if blocked.Probability == nil || clear.Probability == nil {
		t.Fatalf("expected probabilities")
	}
	if *blocked.Probability >= *clear.Probability {
		t.Errorf("low cloud should cut probability: blocked=%d clear=%d", *blocked.Probability, *clear.Probability)
	}
	if blocked.Level == "极佳" {
		t.Errorf("heavy low cloud must not be rated 极佳")
	}
}

func TestGlowIndexProbabilityCollapsesUnderFullLowCloudDeck(t *testing.T) {
	// 整层低云 100% 会完全遮住地平线：中云再理想，看见霞光的概率也应接近 0。
	result := GlowIndex(glowHours(50, 40, 100, 0, 60, 20, 0.2), glowDay(), false)
	if result.Probability == nil {
		t.Fatalf("expected probability")
	}
	if *result.Probability > 10 {
		t.Errorf("probability under 100%% low cloud = %d, want <= 10", *result.Probability)
	}
}

func TestGlowIndexProbabilityOrderingByLowCloud(t *testing.T) {
	previous := 101
	for _, low := range []int{5, 30, 55, 75, 100} {
		result := GlowIndex(glowHours(50, 40, low, 0, 60, 25, 0.2), glowDay(), false)
		if result.Probability == nil {
			t.Fatalf("expected probability for low=%d", low)
		}
		if *result.Probability > previous {
			t.Errorf("probability should not rise with more low cloud: low=%d prob=%d prev=%d", low, *result.Probability, previous)
		}
		previous = *result.Probability
	}
}

func TestGlowIndexPenalizesDustyAir(t *testing.T) {
	clean := GlowIndex(glowHours(50, 40, 5, 5, 60, 30, 0.15), glowDay(), false)
	dusty := GlowIndex(glowHours(50, 40, 5, 5, 60, 30, 0.9), glowDay(), false)
	if dusty.Score >= clean.Score {
		t.Errorf("high AOD should reduce quality: dusty=%d clean=%d", dusty.Score, clean.Score)
	}
}

func TestGlowIndexMorningUsesGoldenMorning(t *testing.T) {
	hours := make([]HourPoint, 0, 2)
	for _, clock := range []string{"05:00", "06:00"} {
		hours = append(hours, HourPoint{
			Time: "2026-06-15T" + clock + ":00", CloudCoverMid: i(50),
			CloudCoverHigh: i(40), CloudCoverLow: i(5), AOD: f(0.2), VisibilityKm: f(25),
		})
	}
	result := GlowIndex(hours, glowDay(), true)
	if result.Kind != IndexGlowMorning {
		t.Errorf("kind = %q, want %q", result.Kind, IndexGlowMorning)
	}
	if result.Window != "04:56-05:46" {
		t.Errorf("window = %q, want the morning golden hour", result.Window)
	}
	if !result.Available {
		t.Errorf("expected available morning glow, note=%q", result.Note)
	}
}

func TestGlowIndexWithoutGoldenHourIsUnavailable(t *testing.T) {
	day := glowDay()
	day.GoldenEvening = ""
	result := GlowIndex(glowHours(50, 40, 5, 5, 60, 25, 0.2), day, false)
	if result.Available {
		t.Fatalf("expected unavailable without golden hour window")
	}
	if result.Note == "" {
		t.Errorf("unavailable glow index must explain why")
	}
	if result.Probability != nil {
		t.Errorf("unavailable glow index must not report a probability")
	}
}

func TestGlowIndexWithoutHourlyDataIsUnavailable(t *testing.T) {
	result := GlowIndex(nil, glowDay(), false)
	if result.Available {
		t.Fatalf("expected unavailable without hourly data")
	}
}

func TestGlowWindowHoursMatchesOverlap(t *testing.T) {
	hours := []HourPoint{
		{Time: "2026-06-15T12:00"},
		{Time: "2026-06-15T16:00"},
		{Time: "2026-06-15T17:00"},
		{Time: "2026-06-15T18:00"},
		{Time: "2026-06-15T19:00"},
	}
	picked := glowWindowHours(hours, "17:14-18:04")
	// 17:00-18:00 与 18:00-19:00 都与窗口有交集；16:00-17:00 不相交。
	if len(picked) != 2 {
		t.Fatalf("picked = %d, want 2 (%v)", len(picked), picked)
	}
	for _, point := range picked {
		if strings.HasSuffix(point.Time, "T16:00") || strings.HasSuffix(point.Time, "T19:00") || strings.HasSuffix(point.Time, "T12:00") {
			t.Errorf("unexpected hour %q selected", point.Time)
		}
	}
}

func TestSplitWindowValidation(t *testing.T) {
	cases := []struct {
		window string
		ok     bool
	}{
		{"17:14-18:04", true},
		{"06:00-07:00", true},
		{"", false},
		{"17:14", false},
		{"aa:bb-cc:dd", false},
		{"17-14-18:04", false},
	}
	for _, tc := range cases {
		_, _, ok := splitWindow(tc.window)
		if ok != tc.ok {
			t.Errorf("splitWindow(%q) ok = %v, want %v", tc.window, ok, tc.ok)
		}
	}
}

func TestGlowIndexSummaryHasNoPointerArtifacts(t *testing.T) {
	// 曾把 *int 直接交给 %d，导致摘要打印出指针地址（如 "云量 68545716397568%"）。
	result := GlowIndex(glowHours(50, 40, 5, 0, 60, 25, 0.2), glowDay(), false)
	if strings.Contains(result.Summary, "0x") {
		t.Errorf("summary leaked a pointer address: %q", result.Summary)
	}
	// 摘要中的每个百分比都必须是 0~100 之间的普通数字。
	for _, token := range strings.FieldsFunc(result.Summary, func(r rune) bool { return r == ' ' || r == '·' }) {
		if !strings.HasSuffix(token, "%") {
			continue
		}
		value, err := strconv.Atoi(strings.TrimSuffix(token, "%"))
		if err != nil {
			t.Errorf("summary token %q is not a plain percentage: %q", token, result.Summary)
			continue
		}
		if value < 0 || value > 100 {
			t.Errorf("summary percentage %q out of range in %q", token, result.Summary)
		}
	}
	// 概率必须由独立字段承载，摘要不得重复陈述，否则界面会出现两次"概率"。
	if strings.Contains(result.Summary, "概率") {
		t.Errorf("summary should not restate the probability, got %q", result.Summary)
	}
	if result.Probability == nil {
		t.Errorf("probability must be carried by the dedicated field")
	}
}

func TestGlowIndexProbabilityAndQualityAreSeparate(t *testing.T) {
	// 幕布很好但空气很脏：概率高、质量低，二者必须分开体现。
	result := GlowIndex(glowHours(50, 40, 5, 5, 60, 30, 1.2), glowDay(), false)
	if result.Probability == nil {
		t.Fatalf("expected probability")
	}
	if *result.Probability <= result.Score {
		t.Errorf("expected probability %d > quality %d for a good cloud set with dusty air",
			*result.Probability, result.Score)
	}
}
