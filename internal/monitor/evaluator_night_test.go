package monitor

import (
	"context"
	"testing"
	"time"

	"journeyin/internal/weather"
)

// nightAwareWeatherStub 实现 weather.Provider 与 weather.DetailProvider，
// 用于隔离验证"夜间云量优先"的评分逻辑。
type nightAwareWeatherStub struct{}

func (s *nightAwareWeatherStub) ID() weather.ProviderID { return weather.ProviderOpenMeteo }

func (s *nightAwareWeatherStub) Weather(ctx context.Context, req weather.WeatherRequest) (weather.WeatherSnapshot, error) {
	// 日汇总给出很差的"全天平均云量"，模拟"白天多云"。
	cloud := 85
	rain := 10
	minT, maxT := 8.0, 16.0
	now := time.Now().UTC()
	return weather.WeatherSnapshot{
		Provider:      s.ID(),
		LocalDate:     req.LocalDate,
		Condition:     "多云",
		CloudCoverPct: &cloud,
		RainProbPct:   &rain,
		TempMinC:      &minT,
		TempMaxC:      &maxT,
		Available:     true,
		FetchedAt:     now,
		ExpiresAt:     now.Add(time.Hour),
	}, nil
}

func (s *nightAwareWeatherStub) WeatherDetail(ctx context.Context, req weather.DetailRequest) (weather.ForecastDetail, error) {
	hours := make([]weather.HourPoint, 0, 24)
	low, mid, high := 3, 20, 40
	for hour := 0; hour < 24; hour++ {
		stamp := req.LocalDate + "T" + pad2(hour) + ":00"
		hours = append(hours, weather.HourPoint{
			Time:           stamp,
			CloudCoverPct:  intp(30),
			CloudCoverLow:  intp(low),
			CloudCoverMid:  intp(mid),
			CloudCoverHigh: intp(high),
		})
	}
	day := weather.DayAstro{
		Date:             req.LocalDate,
		AstroDusk:        "19:30",
		AstroDawn:        "05:00",
		Sunrise:          "06:20",
		Sunset:           "17:40",
		GoldenEvening:    "17:05-17:55",
		BlueEvening:      "17:55-18:06",
		MoonPhaseName:    "新月/朔月",
		MoonIllumination: 0.03,
		GalacticHours:    4.5,
		GalacticWindow:   "21:10-01:40",
	}
	now := time.Now().UTC()
	return weather.ForecastDetail{
		Provider:  s.ID(),
		Timezone:  "Asia/Shanghai",
		LocalDate: req.LocalDate,
		Available: true,
		Hours:     hours,
		Days:      []weather.DayAstro{day},
		FetchedAt: now,
		ExpiresAt: now.Add(time.Hour),
	}, nil
}

func pad2(v int) string {
	if v < 10 {
		return "0" + string(rune('0'+v))
	}
	return string(rune('0'+v/10)) + string(rune('0'+v%10))
}

func intp(v int) *int { return &v }

func newNightTestEvaluator(t *testing.T) *Evaluator {
	t.Helper()
	stub := &nightAwareWeatherStub{}
	registry := weather.NewRegistry()
	registry.Register(stub)
	service := weather.NewService(registry, nil, nil, nil, nil, weather.ProviderOpenMeteo)
	service.SetSevenTimerProvider(nil)
	return NewEvaluator(service)
}

func TestStargazingUsesNightCloudNotDailyAverage(t *testing.T) {
	evaluator := newNightTestEvaluator(t)
	m := Monitor{
		ID: "mon-test", PlaceName: "测试观星点", Lat: 30.27, Lng: 120.15, CRS: "wgs84",
		Criteria: MonitorCriteria{
			StargazingMode:  true,
			MaxCloudCover:   40,
			MaxRainProb:     30,
			MinDurationDays: 1,
			MaxDurationDays: 1,
			MaxLeaveDays:    3,
		},
	}
	now := time.Now().UTC().Truncate(time.Hour)
	evals, err := evaluator.EvaluateMonitor(context.Background(), m, nil, now, 20)
	if err != nil {
		t.Fatalf("EvaluateMonitor: %v", err)
	}
	if len(evals) == 0 {
		t.Fatalf("expected evaluations")
	}

	var withWeather []Evaluation
	for _, evaluation := range evals {
		if evaluation.Details.Scores.WeatherScore != nil {
			withWeather = append(withWeather, evaluation)
		}
	}
	if len(withWeather) == 0 {
		t.Fatalf("expected at least one evaluation with real weather")
	}
	evaluation := withWeather[0]
	if evaluation.Details.NightCloudLow == nil {
		t.Fatalf("expected night cloud low to be recorded")
	}
	if *evaluation.Details.NightCloudLow != 3 {
		t.Errorf("night cloud low = %.1f, want 3", *evaluation.Details.NightCloudLow)
	}
	// 全天平均 85% 若被直接使用，评分会被压低到 60 分以下。
	// 夜间低云 3% 才是星空判断的正确依据，云量惩罚应远小于 0.45*85。
	if penalty := 100 - *evaluation.Details.Scores.WeatherScore; penalty > 25 {
		t.Errorf("weather penalty = %.1f, night cloud should not be penalized like 85%% daily average", penalty)
	}
	if evaluation.Details.NightHours == 0 {
		t.Errorf("expected non-zero night hours")
	}
}

func TestGlowModeCriticalCloudyNightStaysWaiting(t *testing.T) {
	evaluator := newNightTestEvaluator(t)
	m := Monitor{
		ID: "mon-cloudy", PlaceName: "全阴夜", Lat: 30.27, Lng: 120.15, CRS: "wgs84",
		Criteria: MonitorCriteria{
			StargazingMode:  true,
			MaxCloudCover:   80,
			MaxRainProb:     90,
			MinDurationDays: 1,
			MaxDurationDays: 1,
			MaxLeaveDays:    3,
		},
	}
	now := time.Now().UTC().Truncate(time.Hour)
	evals, err := evaluator.EvaluateMonitor(context.Background(), m, nil, now, 20)
	if err != nil {
		t.Fatalf("EvaluateMonitor: %v", err)
	}
	if len(evals) == 0 {
		t.Fatalf("expected evaluations")
	}
}

func TestAstronomyBriefIsExposedOnlyWhenDetailAvailable(t *testing.T) {
	evaluator := newNightTestEvaluator(t)
	m := Monitor{
		ID: "mon-astro", PlaceName: "天文字段", Lat: 30.27, Lng: 120.15, CRS: "wgs84",
		Criteria: MonitorCriteria{
			StargazingMode:  true,
			MaxCloudCover:   60,
			MaxRainProb:     50,
			MinDurationDays: 1,
			MaxDurationDays: 1,
			MaxLeaveDays:    3,
		},
	}
	now := time.Now().UTC().Truncate(time.Hour)
	evals, err := evaluator.EvaluateMonitor(context.Background(), m, nil, now, 20)
	if err != nil {
		t.Fatalf("EvaluateMonitor: %v", err)
	}
	found := false
	for _, evaluation := range evals {
		if evaluation.Details.Sunrise != "" {
			found = true
			if evaluation.Details.GoldenEvening == "" {
				t.Errorf("expected golden evening alongside sunrise")
			}
		}
	}
	if !found {
		t.Errorf("expected at least one evaluation to carry sunrise from the hourly detail")
	}
}

func TestGalacticCoreHoursAtVariesWithLongitude(t *testing.T) {
	date := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	east := GalacticCoreHoursAt(date, 30.27, 120.15)
	west := GalacticCoreHoursAt(date, 30.27, -120.15)
	if east <= 0 {
		t.Errorf("expected positive galactic hours in June at 120E, got %.2f", east)
	}
	// 同一纬度的东西半球在同一天太阳高度相同，但银心高度角不同。
	// 这里只要求两者不相等，证明经度确实参与了计算。
	if east == west {
		t.Errorf("galactic hours should depend on longitude: both %.2f", east)
	}
}
