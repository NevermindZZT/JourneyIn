package weather

import (
	"strings"
	"testing"
)

func floatPtr(v float64) *float64 { return &v }

// testColumn 构造一个剖面列；covers 中用 -1 表示该层缺测。
func testColumn(stamp string, altitudes []float64, covers []int, top, base *float64) CloudColumn {
	column := CloudColumn{Time: stamp, CloudTopM: top, CloudBaseM: base}
	for i := range altitudes {
		altitude := altitudes[i]
		column.AltitudeM = append(column.AltitudeM, &altitude)
		if i < len(covers) && covers[i] >= 0 {
			cover := covers[i]
			column.CoverPct = append(column.CoverPct, &cover)
		} else {
			column.CoverPct = append(column.CoverPct, nil)
		}
	}
	return column
}

var standardAltitudes = []float64{161, 377, 597, 822, 1055, 1538, 2048, 3167, 4430, 5877}

func TestEstimateCloudLayerSingleBand(t *testing.T) {
	altitudes := []*float64{}
	for i := range standardAltitudes {
		altitudes = append(altitudes, &standardAltitudes[i])
	}
	cover := []*int{intPtr(0), intPtr(0), intPtr(0), intPtr(6), intPtr(0), intPtr(70), intPtr(55), intPtr(0), intPtr(0), intPtr(0)}
	base, top := estimateCloudLayer(altitudes, cover)
	if base == nil || top == nil {
		t.Fatalf("expected a cloud layer, got base=%v top=%v", base, top)
	}
	// 云底向下一层外扩半层间距：1538 - (1538-1055)/2 = 1296.5 -> 1297
	if *base != 1297 {
		t.Errorf("base = %.0f, want 1297", *base)
	}
	// 云顶向上外扩半层间距：2048 + (3167-2048)/2 = 2607.5 -> 2608
	if *top != 2608 {
		t.Errorf("top = %.0f, want 2608", *top)
	}
}

func TestEstimateCloudLayerWithoutCloud(t *testing.T) {
	altitudes := []*float64{}
	for i := range standardAltitudes {
		altitudes = append(altitudes, &standardAltitudes[i])
	}
	cover := make([]*int, len(altitudes))
	for i := range cover {
		cover[i] = intPtr(20)
	}
	base, top := estimateCloudLayer(altitudes, cover)
	if base != nil || top != nil {
		t.Errorf("20%% cover is below threshold, want nil/nil, got %v/%v", base, top)
	}
}

func TestEstimateCloudLayerIgnoresMissingLevels(t *testing.T) {
	altitudes := []*float64{floatPtr(500), nil, floatPtr(1500)}
	cover := []*int{intPtr(80), intPtr(0), intPtr(75)}
	base, top := estimateCloudLayer(altitudes, cover)
	if base == nil || top == nil {
		t.Fatalf("expected a layer, got %v/%v", base, top)
	}
	// 缺测的高度层不能被当成 0 m 的云底。
	if *base != 500 {
		t.Errorf("base = %.0f, want 500 (missing level must not shift it)", *base)
	}
	if *top != 1500 {
		t.Errorf("top = %.0f, want 1500 (last level has no upper neighbour)", *top)
	}
}

func TestEstimateInversionTop(t *testing.T) {
	altitudes := []*float64{floatPtr(100), floatPtr(300), floatPtr(600), floatPtr(1000)}
	rising := []*float64{floatPtr(8), floatPtr(9), floatPtr(10.5), floatPtr(9.8)}
	top := estimateInversionTop(altitudes, rising)
	// 回升发生在 100 m -> 300 m 这一对之间，逆温层顶就是较高那层的高度。
	if top == nil || *top != 300 {
		t.Errorf("inversion top = %v, want 300", top)
	}

	gentle := []*float64{floatPtr(8), floatPtr(8.4), floatPtr(8.6), floatPtr(8.5)}
	if top := estimateInversionTop(altitudes, gentle); top != nil {
		t.Errorf("sub-threshold warming should not count as inversion, got %v", *top)
	}
}

func TestBuildCloudProfileKeepsMissingLevels(t *testing.T) {
	times := []string{"2026-12-14T20:00"}
	series := map[string][]*float64{
		"cloud_cover_850hPa":         {floatPtr(72)},
		"geopotential_height_850hPa": {floatPtr(1538)},
		"temperature_850hPa":         {floatPtr(13)},
		"cloud_cover_700hPa":         {floatPtr(0)},
		"geopotential_height_700hPa": {floatPtr(3167)},
		"temperature_700hPa":         {floatPtr(10)},
	}
	profile := buildCloudProfile(times, series, []*float64{floatPtr(395)}, "open-meteo")
	if profile == nil || len(profile.Hours) != 1 {
		t.Fatalf("profile = %+v", profile)
	}
	if len(profile.LevelsHPa) != len(cloudProfileLevels) {
		t.Fatalf("levels = %d", len(profile.LevelsHPa))
	}
	column := profile.Hours[0]
	// 950 hPa 没有出现在 series 里：必须保持 nil，而不是 0。
	if column.CoverPct[2] != nil {
		t.Errorf("missing 950hPa cover = %v, want nil", *column.CoverPct[2])
	}
	if column.CoverPct[5] == nil || *column.CoverPct[5] != 72 {
		t.Errorf("850hPa cover = %v, want 72", column.CoverPct[5])
	}
	// 只有 850hPa 达标，云层就落在 1538 m 附近。
	// 800 hPa 缺测，没有可外扩的上邻层，云顶就停在 1538 m 本身。
	if column.CloudTopM == nil || *column.CloudTopM != 1538 {
		t.Errorf("cloud top = %v, want 1538", column.CloudTopM)
	}
	if column.BLHM == nil || *column.BLHM != 395 {
		t.Errorf("blh = %v, want 395", column.BLHM)
	}
}

func TestCloudSeaWindowBounds(t *testing.T) {
	day := DayAstro{Date: "2026-12-14", Sunset: "17:41", AstroDusk: "18:52", Sunrise: "06:55"}
	next := DayAstro{Date: "2026-12-15", Sunrise: "06:56"}
	start, end := cloudSeaWindowBounds(day, &next)
	if start != "18:52" || end != "08:56" {
		t.Errorf("window = %s-%s, want 18:52-08:56", start, end)
	}
	// 没有次日数据时退回当日的日出，仍然给出可用窗口。
	start, end = cloudSeaWindowBounds(day, nil)
	if start != "18:52" || end != "08:55" {
		t.Errorf("fallback window = %s-%s, want 18:52-08:55", start, end)
	}
}

func TestAddClockHoursClampsAtDayEnd(t *testing.T) {
	if got := addClockHours("22:30", 2); got != "23:59" {
		t.Errorf("addClockHours(22:30, 2) = %q, want 23:59", got)
	}
	if got := addClockHours("06:55", 2); got != "08:55" {
		t.Errorf("addClockHours(06:55, 2) = %q, want 08:55", got)
	}
	if got := addClockHours("23:30", 5); got != "23:59" {
		t.Errorf("addClockHours(23:30, 5) = %q, want 23:59", got)
	}
}

func TestCloudSeaColumnsSpansMidnight(t *testing.T) {
	day := DayAstro{Date: "2026-12-14", Sunset: "17:41", AstroDusk: "18:52", Sunrise: "06:55"}
	next := DayAstro{Date: "2026-12-15", Sunrise: "06:56"}
	stamps := []string{
		"2026-12-14T17:00", "2026-12-14T18:00", "2026-12-14T19:00", "2026-12-14T20:00",
		"2026-12-14T21:00", "2026-12-14T22:00", "2026-12-14T23:00",
		"2026-12-15T00:00", "2026-12-15T01:00", "2026-12-15T06:00",
		"2026-12-15T08:00", "2026-12-15T09:00",
	}
	columns := make([]CloudColumn, 0, len(stamps))
	for _, stamp := range stamps {
		columns = append(columns, CloudColumn{Time: stamp})
	}
	picked, window, partial := cloudSeaColumns(columns, day, &next)
	if window != "18:52-08:56" {
		t.Errorf("window = %q", window)
	}
	// 17:00 / 18:00 在日落前，09:00 在日出后 2 小时之外，都应被排除。
	if len(picked) != 9 {
		t.Fatalf("picked = %d, want 9 (%v)", len(picked), picked)
	}
	if picked[0].Time != "2026-12-14T19:00" || picked[len(picked)-1].Time != "2026-12-15T08:00" {
		t.Errorf("range = %s .. %s", picked[0].Time, picked[len(picked)-1].Time)
	}
	if partial {
		t.Errorf("morning columns exist, partial should be false")
	}
}

func TestCloudSeaIndexMountainAboveDeck(t *testing.T) {
	day := DayAstro{Date: "2026-12-14", Sunset: "17:41", AstroDusk: "17:45", Sunrise: "06:55"}
	altitudes := []float64{500, 700, 900, 1200, 1500, 1800, 2050, 2900, 4000, 5600}
	covers := []int{10, 30, 80, 90, 70, 20, 0, 0, 0, 0}
	top, base := 1900.0, 850.0
	columns := []CloudColumn{
		testColumn("2026-12-14T20:00", altitudes, covers, &top, &base),
		testColumn("2026-12-14T21:00", altitudes, covers, &top, &base),
	}
	terrain := &TerrainProfile{SiteElevationM: 2200, LowestM: 1300, ReliefM: 900, OpennessRatio: 0.75}
	site := 2200.0
	result := CloudSeaIndex(day, nil, columns, &site, terrain)
	if !result.Available {
		t.Fatalf("expected available, note=%q", result.Note)
	}
	if result.Score < 80 {
		t.Errorf("score = %d, want >= 80 for a 900 m drop below the observer", result.Score)
	}
	if result.Probability == nil || *result.Probability < 60 {
		t.Errorf("probability = %v, want >= 60", result.Probability)
	}
	if len(result.Factors) < 5 {
		t.Errorf("factors = %d, want >= 5 (must be explainable)", len(result.Factors))
	}
	keys := map[string]bool{}
	for _, factor := range result.Factors {
		keys[factor.Key] = true
		if factor.Weight <= 0 {
			t.Errorf("factor %s has non-positive weight", factor.Key)
		}
	}
	for _, want := range []string{"cloud_top", "deck", "sky_above", "terrain", "openness"} {
		if !keys[want] {
			t.Errorf("missing factor %q", want)
		}
	}
}

func TestCloudSeaIndexFlatlandUnderDeck(t *testing.T) {
	day := DayAstro{Date: "2026-12-14", Sunset: "17:41", AstroDusk: "18:52"}
	covers := []int{0, 0, 0, 6, 0, 22, 6, 0, 0, 0}
	top, base := 1548.0, 606.0
	columns := []CloudColumn{testColumn("2026-12-14T20:00", standardAltitudes, covers, &top, &base)}
	terrain := &TerrainProfile{SiteElevationM: 42, LowestM: 0, ReliefM: 42, OpennessRatio: 1}
	site := 42.0
	result := CloudSeaIndex(day, nil, columns, &site, terrain)
	if !result.Available {
		t.Fatalf("expected available, note=%q", result.Note)
	}
	if result.Score != 0 {
		t.Errorf("score = %d, want 0 when the cloud deck sits 1.5 km overhead", result.Score)
	}
	if result.Probability == nil || *result.Probability > 15 {
		t.Errorf("probability = %v, want <= 15", result.Probability)
	}
	if !strings.Contains(result.Summary, "高于观测点") {
		t.Errorf("summary = %q, want it to say the deck is above the observer", result.Summary)
	}
}

func TestCloudSeaIndexWithoutElevation(t *testing.T) {
	day := DayAstro{Date: "2026-12-14"}
	columns := []CloudColumn{testColumn("2026-12-14T20:00", standardAltitudes, []int{0, 0, 0, 0, 0, 70, 0, 0, 0, 0}, floatPtr(1600), floatPtr(1200))}
	result := CloudSeaIndex(day, nil, columns, nil, nil)
	if result.Available {
		t.Errorf("without site elevation the index must stay unavailable")
	}
	if !strings.Contains(result.Note, "海拔") {
		t.Errorf("note = %q, want it to explain the missing elevation", result.Note)
	}
}

func TestCloudSeaIndexWithoutCloud(t *testing.T) {
	day := DayAstro{Date: "2026-12-14", AstroDusk: "18:52"}
	columns := []CloudColumn{testColumn("2026-12-14T20:00", standardAltitudes, make([]int, len(standardAltitudes)), nil, nil)}
	site := 42.0
	result := CloudSeaIndex(day, nil, columns, &site, nil)
	if !result.Available {
		t.Fatalf("expected available, note=%q", result.Note)
	}
	if result.Score != 0 || result.Probability == nil || *result.Probability != 0 {
		t.Errorf("score=%d probability=%v, want 0/0", result.Score, result.Probability)
	}
}
