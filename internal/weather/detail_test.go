package weather

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// detailFixture 构造一个 Open-Meteo 逐时详情的固定响应。
func detailFixture() map[string]any {
	return map[string]any{
		"latitude":  30.25,
		"longitude": 120.25,
		"timezone":  "Asia/Shanghai",
		"hourly": map[string]any{
			"time": []string{
				"2026-12-13T00:00", "2026-12-13T01:00", "2026-12-13T02:00",
				"2026-12-13T03:00", "2026-12-13T04:00", "2026-12-13T05:00",
				"2026-12-13T06:00", "2026-12-13T07:00", "2026-12-13T08:00",
				"2026-12-13T09:00", "2026-12-13T10:00", "2026-12-13T11:00",
				"2026-12-13T12:00", "2026-12-13T13:00", "2026-12-13T14:00",
				"2026-12-13T15:00", "2026-12-13T16:00", "2026-12-13T17:00",
				"2026-12-13T18:00", "2026-12-13T19:00", "2026-12-13T20:00",
				"2026-12-13T21:00", "2026-12-13T22:00", "2026-12-13T23:00",
			},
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
			"cloud_cover_500hPa":        repeatF(24, 70),
			"cloud_cover_700hPa":        repeatF(24, 50),
			"cloud_cover_850hPa":        repeatF(24, 18),
			"visibility":                repeatF(24, 18000),
			"wind_speed_10m":            repeatF(24, 12),
			"wind_gusts_10m":            repeatF(24, 22),
			"wind_direction_10m":        repeatF(24, 190),
			"pressure_msl":              repeatF(24, 1016),
			"uv_index":                  repeatF(24, 2.5),
			"is_day":                    repeatI(24, 0),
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
	if first.Cloud500hPa == nil || *first.Cloud500hPa != 70 {
		t.Errorf("500hPa cloud = %v, want 70", first.Cloud500hPa)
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
