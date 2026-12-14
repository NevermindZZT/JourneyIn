package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// detailFixture 构造一个 Open-Meteo 逐时详情的固定响应。
func detailFixture() map[string]any {
	return detailFixtureOn("2026-12-13")
}

// detailFixtureOn 生成指定本地日期的 24 小时固定响应。
// 服务层测试必须把样本日期对齐请求日期，否则云海窗口永远匹配不到逐时点。
func detailFixtureOn(date string) map[string]any {
	stamps := make([]string, 24)
	for hour := 0; hour < 24; hour++ {
		stamps[hour] = fmt.Sprintf("%sT%02d:00", date, hour)
	}
	return map[string]any{
		"latitude":  30.25,
		"longitude": 120.25,
		"timezone":  "Asia/Shanghai",
		"elevation": 120.0,
		"hourly": map[string]any{
			"time":                      stamps,
			"temperature_2m":            repeatF(24, 8.5),
			"apparent_temperature":      repeatF(24, 6.2),
			"dew_point_2m":              repeatF(24, 2.1),
			"relative_humidity_2m":      repeatF(24, 72),
			"precipitation":             repeatF(24, 0),
			"precipitation_probability": repeatF(24, 5),
			"weather_code":              repeatI(24, 1),
			"cloud_cover":               repeatF(24, 40),
			"cloud_cover_low":           repeatF(24, 12),
			"cloud_cover_mid":           repeatF(24, 45),
			"cloud_cover_high":          repeatF(24, 68),
			"boundary_layer_height":     repeatF(24, 480),
			"visibility":                repeatF(24, 18000),
			// 分层场：云只出现在 850–800 hPa（约 1.2–2.5 km），其余层晴空，
			// 用于验证云底/云顶估计与"缺测不填 0"两条行为。
			"cloud_cover_1000hPa":         repeatF(24, 0),
			"cloud_cover_975hPa":          repeatF(24, 0),
			"cloud_cover_950hPa":          repeatF(24, 0),
			"cloud_cover_925hPa":          repeatF(24, 0),
			"cloud_cover_900hPa":          repeatF(24, 0),
			"cloud_cover_850hPa":          repeatF(24, 70),
			"cloud_cover_800hPa":          repeatF(24, 55),
			"cloud_cover_700hPa":          repeatF(24, 0),
			"cloud_cover_600hPa":          repeatF(24, 0),
			"cloud_cover_500hPa":          repeatF(24, 0),
			"geopotential_height_1000hPa": repeatF(24, 100),
			"geopotential_height_975hPa":  repeatF(24, 320),
			"geopotential_height_950hPa":  repeatF(24, 540),
			"geopotential_height_925hPa":  repeatF(24, 760),
			"geopotential_height_900hPa":  repeatF(24, 990),
			"geopotential_height_850hPa":  repeatF(24, 1450),
			"geopotential_height_800hPa":  repeatF(24, 1950),
			"geopotential_height_700hPa":  repeatF(24, 3000),
			"geopotential_height_600hPa":  repeatF(24, 4300),
			"geopotential_height_500hPa":  repeatF(24, 5700),
			"temperature_1000hPa":         repeatF(24, 8.5),
			"temperature_975hPa":          repeatF(24, 7),
			"temperature_950hPa":          repeatF(24, 5.5),
			"temperature_925hPa":          repeatF(24, 4),
			"temperature_900hPa":          repeatF(24, 2.5),
			"temperature_850hPa":          repeatF(24, 0),
			"temperature_800hPa":          repeatF(24, -1.5),
			"temperature_700hPa":          repeatF(24, -5),
			"temperature_600hPa":          repeatF(24, -12),
			"temperature_500hPa":          repeatF(24, -22),
			"wind_speed_10m":              repeatF(24, 12),
			"wind_gusts_10m":              repeatF(24, 22),
			"wind_direction_10m":          repeatF(24, 190),
			"pressure_msl":                repeatF(24, 1016),
			"uv_index":                    repeatF(24, 2.5),
			"is_day":                      repeatI(24, 0),
		},
	}
}

func repeatF(n int, v float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func repeatI(n int, v int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func detailTestProvider(t *testing.T, status int, body any) *OpenMeteoProvider {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "air-quality") {
			_, _ = w.Write([]byte(`{"hourly":{"time":["2026-12-13T00:00"],"aerosol_optical_depth":[0.22],"pm2_5":[18.0]}}`))
			return
		}
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(server.Close)
	provider := NewOpenMeteoProvider()
	provider.SetBaseURL(server.URL)
	provider.SetAirQualityBaseURL(server.URL + "/air-quality")
	return provider
}

func TestOpenMeteoWeatherDetailParsesHourlyAndAstro(t *testing.T) {
	provider := detailTestProvider(t, http.StatusOK, detailFixture())
	loc, _ := time.LoadLocation("Asia/Shanghai")
	today := time.Now().In(loc)
	target := today.Format("2006-01-02")
	// 用相对今天的日期，避免固定日期超出预报窗口导致测试随时间流逝而失效。
	detail, err := provider.WeatherDetail(context.Background(), DetailRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: target,
		Timezone:  "Asia/Shanghai",
		Days:      1,
	})
	if err != nil {
		t.Fatalf("WeatherDetail error: %v", err)
	}
	if !detail.Available {
		t.Fatalf("expected available detail, got reason %q", detail.Reason)
	}
	if detail.Provider != ProviderOpenMeteo {
		t.Errorf("provider = %q, want openmeteo", detail.Provider)
	}
	if len(detail.Hours) != 24 {
		t.Fatalf("hours = %d, want 24", len(detail.Hours))
	}
	if len(detail.Days) != 1 {
		t.Fatalf("days = %d, want 1", len(detail.Days))
	}
	first := detail.Hours[0]
	if first.TempC == nil || *first.TempC != 8.5 {
		t.Errorf("first temp = %v, want 8.5", first.TempC)
	}
	if first.CloudCoverLow == nil || *first.CloudCoverLow != 12 {
		t.Errorf("low cloud = %v, want 12", first.CloudCoverLow)
	}
	if detail.ElevationM == nil || *detail.ElevationM != 120 {
		t.Errorf("elevation = %v, want 120", detail.ElevationM)
	}
	if detail.CloudProfile == nil {
		t.Fatal("expected cloud profile")
	}
	if len(detail.CloudProfile.LevelsHPa) != len(cloudProfileLevels) {
		t.Errorf("levels = %d, want %d", len(detail.CloudProfile.LevelsHPa), len(cloudProfileLevels))
	}
	if len(detail.CloudProfile.Hours) != 24 {
		t.Fatalf("cloud columns = %d, want 24", len(detail.CloudProfile.Hours))
	}
	column := detail.CloudProfile.Hours[0]
	if len(column.CoverPct) != len(cloudProfileLevels) || len(column.AltitudeM) != len(cloudProfileLevels) {
		t.Fatalf("column length mismatch: cover=%d alt=%d", len(column.CoverPct), len(column.AltitudeM))
	}
	if column.CoverPct[5] == nil || *column.CoverPct[5] != 70 {
		t.Errorf("850hPa cover = %v, want 70", column.CoverPct[5])
	}
	if column.AltitudeM[5] == nil || *column.AltitudeM[5] != 1450 {
		t.Errorf("850hPa altitude = %v, want 1450", column.AltitudeM[5])
	}
	// 云底向下一层外扩半层间距（1450 - 460/2），云顶向上外扩（1950 + 1050/2）。
	if column.CloudBaseM == nil || *column.CloudBaseM != 1220 {
		t.Errorf("cloud base = %v, want 1220", column.CloudBaseM)
	}
	if column.CloudTopM == nil || *column.CloudTopM != 2475 {
		t.Errorf("cloud top = %v, want 2475", column.CloudTopM)
	}
	if column.BLHM == nil || *column.BLHM != 480 {
		t.Errorf("boundary layer = %v, want 480", column.BLHM)
	}
	if column.InversionM != nil {
		t.Errorf("monotonic profile should have no inversion, got %v", *column.InversionM)
	}
	if first.VisibilityKm == nil || *first.VisibilityKm != 18 {
		t.Errorf("visibility = %v km, want 18", first.VisibilityKm)
	}
	if first.Condition != "晴间多云" {
		t.Errorf("condition = %q, want 晴间多云", first.Condition)
	}
	if first.AOD == nil || *first.AOD != 0.22 {
		t.Errorf("AOD = %v, want 0.22", first.AOD)
	}

	day := detail.Days[0]
	if day.Sunrise == "" || day.Sunset == "" {
		t.Errorf("expected sunrise/sunset for %s, got %+v", day.Date, day)
	}
	if day.MoonPhaseName == "" {
		t.Errorf("expected a moon phase name")
	}
	if day.GoldenEvening == "" {
		t.Errorf("expected a golden evening window")
	}
	if !strings.Contains(day.GoldenEvening, "-") {
		t.Errorf("golden evening = %q, want HH:MM-HH:MM", day.GoldenEvening)
	}

	// 每个预报日都应产出观星、晚霞、朝霞三个指数。
	if len(detail.Indices) != 3 {
		t.Fatalf("indices = %d, want 3 (stargazing + glow evening + glow morning)", len(detail.Indices))
	}
	kinds := map[IndexKind]bool{}
	for _, index := range detail.Indices {
		kinds[index.Kind] = true
	}
	for _, want := range []IndexKind{IndexStargazing, IndexGlowEvening, IndexGlowMorning} {
		if !kinds[want] {
			t.Errorf("missing index kind %q", want)
		}
	}
	if detail.Attribution == "" {
		t.Errorf("expected Open-Meteo attribution for license compliance")
	}
}

func TestOpenMeteoWeatherDetailRejectsBeyondWindow(t *testing.T) {
	provider := detailTestProvider(t, http.StatusOK, detailFixture())
	far := time.Now().UTC().AddDate(0, 0, 40)
	detail, err := provider.WeatherDetail(context.Background(), DetailRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: far.Format("2006-01-02"),
		Timezone:  "Asia/Shanghai",
		Days:      1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.Available {
		t.Fatalf("expected unavailable beyond forecast window")
	}
	if detail.Reason != "beyond_forecast_window" {
		t.Errorf("reason = %q", detail.Reason)
	}
	if len(detail.Hours) != 0 {
		t.Errorf("must not fabricate hourly data, got %d points", len(detail.Hours))
	}
}

func TestOpenMeteoWeatherDetailRejectsHistoricalDate(t *testing.T) {
	provider := detailTestProvider(t, http.StatusOK, detailFixture())
	// 超出可回溯窗口（92 天）后必须如实降级，不能伪造历史逐时数据。
	past := time.Now().UTC().AddDate(0, 0, -(maxDetailPastDays + 10))
	detail, _ := provider.WeatherDetail(context.Background(), DetailRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: past.Format("2006-01-02"),
		Timezone:  "Asia/Shanghai",
	})
	if detail.Available {
		t.Fatalf("expected unavailable beyond the %d-day history window", maxDetailPastDays)
	}
	if detail.Reason != "historical_date_out_of_range" {
		t.Errorf("reason = %q", detail.Reason)
	}
}

func TestOpenMeteoWeatherDetailAcceptsRecentPastDate(t *testing.T) {
	// 行程结束后用户仍应能回看当天的逐时气象，只要落在可回溯窗口内。
	provider := detailTestProvider(t, http.StatusOK, detailFixture())
	recent := time.Now().UTC().AddDate(0, 0, -30)
	detail, err := provider.WeatherDetail(context.Background(), DetailRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: recent.Format("2006-01-02"),
		Timezone:  "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !detail.Available {
		t.Fatalf("expected a recent past date to be available, reason=%q", detail.Reason)
	}
	// 历史数据已固定，应给出更长的缓存 TTL。
	if ttl := detail.ExpiresAt.Sub(detail.FetchedAt); ttl < 12*time.Hour {
		t.Errorf("historical detail TTL = %v, want >= 12h", ttl)
	}
}

func TestOpenMeteoWeatherDetailHandlesUpstreamError(t *testing.T) {
	provider := detailTestProvider(t, http.StatusInternalServerError, nil)
	detail, err := provider.WeatherDetail(context.Background(), DetailRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: time.Now().In(time.UTC).Format("2006-01-02"),
		Timezone:  "Asia/Shanghai",
	})
	if err == nil {
		t.Fatalf("expected an error for HTTP 500")
	}
	if detail.Available {
		t.Errorf("failed response must not be marked available")
	}
}

func TestOpenMeteoWeatherDetailCapsDays(t *testing.T) {
	provider := detailTestProvider(t, http.StatusOK, detailFixture())
	detail, _ := provider.WeatherDetail(context.Background(), DetailRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: time.Now().UTC().Format("2006-01-02"),
		Timezone:  "Asia/Shanghai",
		Days:      99,
	})
	if detail.Days == nil {
		t.Fatalf("expected days slice")
	}
	if len(detail.Days) != maxDetailDays {
		t.Errorf("days = %d, want capped at %d", len(detail.Days), maxDetailDays)
	}
}

func TestVersionMatchesVersionFile(t *testing.T) {
	raw, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
	}
	want := strings.TrimSpace(string(raw))
	if Version != want {
		t.Fatalf("weather.Version = %q, VERSION file = %q; keep them in sync", Version, want)
	}
	if weatherUserAgent != "JourneyIn-Weather/"+want {
		t.Fatalf("user agent = %q out of sync", weatherUserAgent)
	}
}
