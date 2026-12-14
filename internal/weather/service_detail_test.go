package weather

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// writeJSONBody 是测试用的小工具，避免每处都重复写编码样板。
func writeJSONBody(w http.ResponseWriter, payload any) error {
	return json.NewEncoder(w).Encode(payload)
}

// reasonlessProvider 声明自己支持逐时能力，但总是以给定原因拒绝。
type reasonlessProvider struct {
	reason string
}

func (p *reasonlessProvider) ID() ProviderID { return ProviderOpenMeteo }

func (p *reasonlessProvider) Weather(ctx context.Context, req WeatherRequest) (WeatherSnapshot, error) {
	return WeatherSnapshot{Provider: p.ID(), LocalDate: req.LocalDate, Available: true}, nil
}

func (p *reasonlessProvider) WeatherDetail(ctx context.Context, req DetailRequest) (ForecastDetail, error) {
	return ForecastDetail{Provider: p.ID(), Available: false, Reason: p.reason, FetchedAt: time.Now().UTC()}, nil
}

// nonDetailProvider 声明自己是普通 Provider，不具备逐时能力。
type nonDetailProvider struct{}

func (p *nonDetailProvider) ID() ProviderID { return ProviderQWeather }

func (p *nonDetailProvider) Weather(ctx context.Context, req WeatherRequest) (WeatherSnapshot, error) {
	return WeatherSnapshot{Provider: p.ID(), LocalDate: req.LocalDate, Available: true}, nil
}

func TestServiceDetailPreservesBeyondWindowReason(t *testing.T) {
	// 用户最需要知道的是"换一天再查就好"，而不是含糊的"暂无气象源可用"。
	registry := NewRegistry()
	registry.Register(&reasonlessProvider{reason: "beyond_forecast_window"})
	service := NewService(registry, nil, nil, nil, nil, ProviderOpenMeteo)

	detail, err := service.WeatherDetail(context.Background(), ProviderOpenMeteo, DetailRequest{
		Location:  GeoPoint{Lat: 30.27, Lng: 120.15, CRS: CRSWGS84},
		LocalDate: "2026-12-20",
		Timezone:  "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.Available {
		t.Fatalf("expected unavailable detail")
	}
	if detail.Reason != "beyond_forecast_window" {
		t.Errorf("reason = %q, want beyond_forecast_window", detail.Reason)
	}
}

func TestServiceDetailReportsMissingCapability(t *testing.T) {
	registry := NewRegistry()
	registry.Register(&nonDetailProvider{})
	service := NewService(registry, nil, nil, nil, nil, ProviderQWeather)

	detail, _ := service.WeatherDetail(context.Background(), ProviderQWeather, DetailRequest{
		Location:  GeoPoint{Lat: 30.27, Lng: 120.15, CRS: CRSWGS84},
		LocalDate: "2026-12-13",
		Timezone:  "Asia/Shanghai",
	})
	if detail.Available {
		t.Fatalf("expected unavailable detail")
	}
	if detail.Reason != "provider_has_no_hourly_detail" && detail.Reason != "no_detail_provider_available" {
		t.Errorf("reason = %q, want a capability explanation", detail.Reason)
	}
}

func TestServiceDetailFallsBackToOpenMeteo(t *testing.T) {
	// 主 Provider 无逐时能力时，必须回落到 Open-Meteo 而不是直接失败。
	today := time.Now().In(mustShanghai(t)).Format("2006-01-02")
	fixture := detailFixtureOn(today)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/air-quality":
			_, _ = w.Write([]byte(`{"hourly":{"time":[],"aerosol_optical_depth":[],"pm2_5":[]}}`))
			return
		case strings.HasPrefix(r.URL.Path, "/elevation"):
			w.Header().Set("Content-Type", "application/json")
			_ = writeJSONBody(w, map[string]any{"elevation": elevationFixture()})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = writeJSONBody(w, fixture)
	}))
	defer upstream.Close()

	openMeteo := NewOpenMeteoProvider()
	openMeteo.SetBaseURL(upstream.URL)
	openMeteo.SetAirQualityBaseURL(upstream.URL + "/air-quality")
	openMeteo.SetElevationBaseURL(upstream.URL + "/elevation")

	registry := NewRegistry()
	registry.Register(&nonDetailProvider{})
	registry.Register(openMeteo)
	service := NewService(registry, nil, nil, openMeteo, nil, ProviderQWeather)

	detail, err := service.WeatherDetail(context.Background(), ProviderQWeather, DetailRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: today,
		Timezone:  "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !detail.Available {
		t.Fatalf("expected fallback to Open-Meteo, reason=%q", detail.Reason)
	}
	if detail.Provider != ProviderOpenMeteo {
		t.Errorf("provider = %q, want openmeteo after fallback", detail.Provider)
	}

	// 服务层必须补上地形，并据此产出可解释的云海指数。
	if detail.Terrain == nil {
		t.Fatal("expected terrain profile to be attached by the service layer")
	}
	// 站点 120 m，最外圈 45 m：落差 75 m。
	if detail.Terrain.ReliefM != 75 {
		t.Errorf("relief = %.0f, want 75", detail.Terrain.ReliefM)
	}
	var cloudSea *IndexResult
	for i := range detail.Indices {
		if detail.Indices[i].Kind == IndexCloudSea && detail.Indices[i].Date == detail.Days[0].Date {
			cloudSea = &detail.Indices[i]
		}
	}
	if cloudSea == nil {
		t.Fatal("expected a cloud_sea index for the first day")
	}
	if len(cloudSea.Factors) == 0 {
		t.Error("cloud_sea index must expose factors")
	}
	// 观测点 120 m、云顶 2475 m：云层压在头顶，不该给出云海结论。
	if cloudSea.Score != 0 {
		t.Errorf("score = %d, want 0 when the deck is 2.3 km overhead", cloudSea.Score)
	}
}

// mustShanghai 取 Asia/Shanghai 时区，取不到时退回 UTC。
func mustShanghai(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.UTC
	}
	return loc
}

// elevationFixture 返回地形采样点的固定高程：站点 120 m，外圈依次降低。
func elevationFixture() []int {
	out := make([]int, 0, 1+len(terrainRingDistances)*terrainAzimuths)
	out = append(out, 120)
	for _, distance := range terrainRingDistances {
		value := 120 - distance/200
		for k := 0; k < terrainAzimuths; k++ {
			out = append(out, value)
		}
	}
	return out
}

func TestDetailCacheKeyVariesWithVersion(t *testing.T) {
	req := DetailRequest{
		Location:  GeoPoint{Lat: 30.27, Lng: 120.15, CRS: CRSWGS84},
		LocalDate: "2026-12-13",
		Timezone:  "Asia/Shanghai",
		Days:      1,
	}
	first := detailCacheKey(req)
	if first == "" {
		t.Fatalf("expected a non-empty cache key")
	}
	// 相同请求必须命中同一个键，否则缓存形同虚设。
	if second := detailCacheKey(req); second != first {
		t.Errorf("cache key is not deterministic: %q vs %q", first, second)
	}
	// 不同日期必须落到不同的键。
	other := req
	other.LocalDate = "2026-12-14"
	if detailCacheKey(other) == first {
		t.Errorf("cache key must vary with local date")
	}
}
func TestServiceDetailAutoModeKeepsCapableProviderReason(t *testing.T) {
	// 自动模式下和风无逐时能力、Open-Meteo 有但本次失败：
	// 用户应当看到"请求失败"这类可行动原因，而不是被"不支持逐时预报"顶掉。
	registry := NewRegistry()
	registry.Register(&nonDetailProvider{})
	registry.Register(&reasonlessProvider{reason: "request_failed"})
	// 只有配置了 Key 的和风才会被自动模式优先尝试，因此这里用一个带 Key 的实例。
	qweather := NewQWeatherProvider("test-key", "")
	service := NewService(registry, qweather, nil, nil, nil, ProviderAuto)

	detail, err := service.WeatherDetail(context.Background(), ProviderAuto, DetailRequest{
		Location:  GeoPoint{Lat: 30.27, Lng: 120.15, CRS: CRSWGS84},
		LocalDate: "2026-12-13",
		Timezone:  "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.Available {
		t.Fatalf("expected unavailable detail")
	}
	if detail.Reason != "request_failed" {
		t.Errorf("reason = %q, want request_failed", detail.Reason)
	}
}

func TestServiceDetailAutoModeReportsMissingCapabilityWhenNothingSupports(t *testing.T) {
	// 一个能提供逐时数据的适配器都没有时，如实回报"暂无可用的逐时源"。
	registry := NewRegistry()
	registry.Register(&nonDetailProvider{})
	service := NewService(registry, nil, nil, nil, nil, ProviderAuto)

	detail, _ := service.WeatherDetail(context.Background(), ProviderAuto, DetailRequest{
		Location:  GeoPoint{Lat: 30.27, Lng: 120.15, CRS: CRSWGS84},
		LocalDate: "2026-12-13",
		Timezone:  "Asia/Shanghai",
	})
	if detail.Available {
		t.Fatalf("expected unavailable detail")
	}
	if detail.Reason != "no_detail_provider_available" {
		t.Errorf("reason = %q, want no_detail_provider_available", detail.Reason)
	}
}
