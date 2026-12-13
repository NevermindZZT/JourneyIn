package monitor

import (
	"context"
	"testing"
	"time"

	"journeyin/internal/weather"
)

// mismatchedSourceStub 模拟常见的真实情形：日汇总来自一家数据源，报告"全天小雨"；
// 逐时详情来自另一家，显示夜间万里无云。二者不一致时，星空判断必须以夜间为准。
type mismatchedSourceStub struct{}

func (s *mismatchedSourceStub) ID() weather.ProviderID { return weather.ProviderQWeather }

func (s *mismatchedSourceStub) Weather(ctx context.Context, req weather.WeatherRequest) (weather.WeatherSnapshot, error) {
	cloud := 80
	rain := 85
	minT, maxT := 6.0, 14.0
	now := time.Now().UTC()
	return weather.WeatherSnapshot{
		Provider: s.ID(), LocalDate: req.LocalDate,
		Condition:     "小雨",
		CloudCoverPct: &cloud,
		RainProbPct:   &rain,
		TempMinC:      &minT,
		TempMaxC:      &maxT,
		Available:     true,
		FetchedAt:     now,
		ExpiresAt:     now.Add(time.Hour),
	}, nil
}

func (s *mismatchedSourceStub) WeatherDetail(ctx context.Context, req weather.DetailRequest) (weather.ForecastDetail, error) {
	hours := make([]weather.HourPoint, 0, 24)
	for hour := 0; hour < 24; hour++ {
		night := hour >= 20 || hour < 4
		low, mid, high, precip := 80, 70, 60, 85
		if night {
			low, mid, high, precip = 3, 8, 5, 5
		}
		l, m, h, p := low, mid, high, precip
		hours = append(hours, weather.HourPoint{
			Time:           req.LocalDate + "T" + pad2(hour) + ":00",
			CloudCoverLow:  &l,
			CloudCoverMid:  &m,
			CloudCoverHigh: &h,
			CloudCoverPct:  &m,
			PrecipProbPct:  &p,
		})
	}
	now := time.Now().UTC()
	return weather.ForecastDetail{
		Provider: s.ID(), Timezone: "Asia/Shanghai", LocalDate: req.LocalDate,
		Available: true, Hours: hours,
		Days: []weather.DayAstro{{
			Date: req.LocalDate, Sunrise: "06:30", Sunset: "18:20",
			AstroDusk: "19:30", AstroDawn: "05:00",
			MoonPhaseName: "新月/朔月", MoonIllumination: 0.02,
		}},
		FetchedAt: now, ExpiresAt: now.Add(time.Hour),
	}, nil
}

func TestStargazingUsesNightPrecipNotDailyCondition(t *testing.T) {
	stub := &mismatchedSourceStub{}
	registry := weather.NewRegistry()
	registry.Register(stub)
	service := weather.NewService(registry, nil, nil, nil, nil, weather.ProviderQWeather)
	service.SetSevenTimerProvider(nil)
	evaluator := NewEvaluator(service)

	m := Monitor{
		ID: "mon-mismatch", PlaceName: "跨源不一致", Lat: 23.11891, Lng: 102.78035, CRS: "gcj02",
		Criteria: MonitorCriteria{
			StargazingMode:  true,
			MaxCloudCover:   90,
			MaxRainProb:     95,
			MinDurationDays: 1,
			MaxDurationDays: 1,
			MaxLeaveDays:    3,
		},
	}
	now := time.Now().UTC().Truncate(time.Hour)
	evals, err := evaluator.EvaluateMonitor(context.Background(), m, nil, now, 15)
	if err != nil {
		t.Fatalf("EvaluateMonitor: %v", err)
	}

	var checked bool
	for _, evaluation := range evals {
		if evaluation.Details.NightCloudLow == nil {
			continue
		}
		checked = true
		if evaluation.Details.Scores.WeatherScore == nil {
			t.Fatalf("expected a weather score")
		}
		// 夜间晴空时，即使日汇总报告"小雨"，也不应被压到 25 分档。
		if *evaluation.Details.Scores.WeatherScore <= 30 {
			t.Errorf("weather score = %.1f; daily 小雨 must not override a clear night",
				*evaluation.Details.Scores.WeatherScore)
		}
		if evaluation.Details.RainProbAvg != nil && *evaluation.Details.RainProbAvg > 45 {
			t.Errorf("rain prob = %.1f, want the night-time value (about 5)", *evaluation.Details.RainProbAvg)
		}
	}
	if !checked {
		for _, evaluation := range evals {
			t.Logf("window=%s..%s hasWeather=%v nightLow=%v hours=%d cond=%q",
				evaluation.WindowStart, evaluation.WindowEnd,
				evaluation.Details.Scores.WeatherScore != nil,
				evaluation.Details.NightCloudLow, evaluation.Details.NightHours,
				evaluation.Details.WeatherCondition)
		}
		t.Fatalf("no evaluation carried night cloud data (%d evaluations)", len(evals))
	}
}
