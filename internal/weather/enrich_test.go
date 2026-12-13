package weather

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// stubProvider 是一个只返回固定日汇总快照的 Provider，用于隔离天文注入逻辑。
type stubProvider struct {
	snapshot WeatherSnapshot
}

func (p *stubProvider) ID() ProviderID { return ProviderOpenMeteo }

func (p *stubProvider) Weather(ctx context.Context, req WeatherRequest) (WeatherSnapshot, error) {
	snap := p.snapshot
	snap.LocalDate = req.LocalDate
	snap.Provider = p.ID()
	return snap, nil
}

func TestServiceInjectsAstronomyScalars(t *testing.T) {
	snapshot := WeatherSnapshot{Available: true, Condition: "晴", FetchedAt: time.Now().UTC(), ExpiresAt: time.Now().UTC().Add(time.Hour)}
	provider := &stubProvider{snapshot: snapshot}
	registry := NewRegistry()
	registry.Register(provider)
	service := NewService(registry, nil, nil, nil, nil, ProviderOpenMeteo)
	// 关闭补充源，避免测试依赖 7Timer 网络。
	service.SetSevenTimerProvider(nil)

	got, err := service.Weather(context.Background(), ProviderOpenMeteo, WeatherRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: "2026-12-13",
		Timezone:  "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("Weather error: %v", err)
	}

	if got.Sunrise != "06:46" {
		t.Errorf("sunrise = %q, want 06:46", got.Sunrise)
	}
	if got.Sunset != "16:59" {
		t.Errorf("sunset = %q, want 16:59", got.Sunset)
	}
	if got.SolarNoon == "" {
		t.Errorf("expected solar noon")
	}
	if got.GoldenEvening == "" || !strings.Contains(got.GoldenEvening, "-") {
		t.Errorf("golden evening = %q, want HH:MM-HH:MM", got.GoldenEvening)
	}
	if got.BlueEvening == "" {
		t.Errorf("expected blue evening window")
	}
	if got.AstroDusk == "" || got.AstroDawn == "" {
		t.Errorf("expected astronomical dusk/dawn, got %q/%q", got.AstroDusk, got.AstroDawn)
	}
	if got.MoonPhaseName == "" {
		t.Errorf("expected moon phase name")
	}
	if got.MoonIllumination == nil || *got.MoonIllumination < 0 || *got.MoonIllumination > 1 {
		t.Errorf("moon illumination = %v, want 0..1", got.MoonIllumination)
	}
	if got.MoonRise == "" || got.MoonSet == "" {
		t.Errorf("expected moonrise/moonset, got %q/%q", got.MoonRise, got.MoonSet)
	}
	if got.GalacticHours == nil {
		t.Fatalf("expected galactic hours to be set")
	}
	// 冬至前后杭州看不到银心，必须如实返回 0 而不是编造可见性。
	if *got.GalacticHours != 0 {
		t.Errorf("galactic hours in December = %.2f, want 0", *got.GalacticHours)
	}
}

func TestServiceAstronomyHandlesInvalidInput(t *testing.T) {
	provider := &stubProvider{snapshot: WeatherSnapshot{Available: true}}
	registry := NewRegistry()
	registry.Register(provider)
	service := NewService(registry, nil, nil, nil, nil, ProviderOpenMeteo)
	service.SetSevenTimerProvider(nil)

	// 空日期与非法日期都不应返回错误，只是不注入天文字段。
	for _, date := range []string{"", "not-a-date", "2026/12/13"} {
		got, err := service.Weather(context.Background(), ProviderOpenMeteo, WeatherRequest{
			Location:  GeoPoint{Lat: 30.27, Lng: 120.15, CRS: CRSWGS84},
			LocalDate: date,
			Timezone:  "Asia/Shanghai",
		})
		if err != nil {
			t.Fatalf("%q: unexpected error %v", date, err)
		}
		if got.Sunrise != "" {
			t.Errorf("%q: astronomy should not be injected, got sunrise %q", date, got.Sunrise)
		}
	}
}

func TestSnapshotSizeStaysCompact(t *testing.T) {
	// 天文标量必须保持轻量：每个规划点的天气 blob 不应超过 1 KiB。
	snapshot := WeatherSnapshot{
		Provider: ProviderOpenMeteo, LocalDate: "2026-12-13", Condition: "晴",
		Sunrise: "06:46", Sunset: "16:59", SolarNoon: "11:53",
		GoldenEvening: "16:23-17:16", BlueEvening: "17:16-17:26",
		GoldenMorning: "06:29-07:22", BlueMorning: "06:18-06:29",
		AstroDusk: "18:26", AstroDawn: "05:23",
		MoonPhaseName: "峨眉月", MoonRise: "09:53", MoonSet: "20:35",
		GalacticWindow: "", MoonIllumination: f(0.15), GalacticHours: f(0),
		FetchedAt: time.Now().UTC(), ExpiresAt: time.Now().UTC().Add(time.Hour),
		Available: true,
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > 1024 {
		t.Errorf("weather snapshot size = %d bytes, want <= 1024", len(data))
	}
}
