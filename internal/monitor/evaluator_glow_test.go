package monitor

import (
	"context"
	"testing"
	"time"

	"journeyin/internal/weather"
)

// glowWeatherStub 构造一个"云形合适、但空气很脏"的霞光场景，
// 用于验证概率与质量确实被分开处理，且 glow_mode 会改变评分依据。
type glowWeatherStub struct{}

func (s *glowWeatherStub) ID() weather.ProviderID { return weather.ProviderOpenMeteo }

func (s *glowWeatherStub) Weather(ctx context.Context, req weather.WeatherRequest) (weather.WeatherSnapshot, error) {
	cloud := 30
	rain := 5
	minT, maxT := 12.0, 22.0
	now := time.Now().UTC()
	return weather.WeatherSnapshot{
		Provider: s.ID(), LocalDate: req.LocalDate, Condition: "晴间多云",
		CloudCoverPct: &cloud, RainProbPct: &rain, TempMinC: &minT, TempMaxC: &maxT,
		Available: true, FetchedAt: now, ExpiresAt: now.Add(time.Hour),
	}, nil
}

func (s *glowWeatherStub) WeatherDetail(ctx context.Context, req weather.DetailRequest) (weather.ForecastDetail, error) {
	hours := make([]weather.HourPoint, 0, 24)
	for hour := 0; hour < 24; hour++ {
		mid, high, low := 20, 20, 10
		aod := 0.2
		if hour == 17 || hour == 18 {
			// 黄金时段：中云 50%、高云 40% 构成良好幕布，但气溶胶严重超标。
			mid, high, low = 50, 40, 5
			aod = 0.95
		}
		vis := 25.0
		m := mid
		h := high
		l := low
		a := aod
		v := vis
		hours = append(hours, weather.HourPoint{
			Time:           req.LocalDate + "T" + pad2(hour) + ":00",
			CloudCoverMid:  &m,
			CloudCoverHigh: &h,
			CloudCoverLow:  &l,
			CloudCoverPct:  &m,
			AOD:            &a,
			VisibilityKm:   &v,
		})
	}
	now := time.Now().UTC()
	return weather.ForecastDetail{
		Provider: s.ID(), Timezone: "Asia/Shanghai", LocalDate: req.LocalDate,
		Available: true, Hours: hours,
		Days: []weather.DayAstro{{
			Date: req.LocalDate, Sunrise: "06:00", Sunset: "18:20",
			GoldenEvening: "17:35-18:25", BlueEvening: "18:25-18:35",
			GoldenMorning: "05:55-06:45", BlueMorning: "05:45-05:55",
			AstroDusk: "19:40", AstroDawn: "04:20",
			MoonPhaseName: "峨眉月", MoonIllumination: 0.1,
		}},
		FetchedAt: now, ExpiresAt: now.Add(time.Hour),
	}, nil
}

func newGlowTestEvaluator(t *testing.T) *Evaluator {
	t.Helper()
	stub := &glowWeatherStub{}
	registry := weather.NewRegistry()
	registry.Register(stub)
	service := weather.NewService(registry, nil, nil, nil, nil, weather.ProviderOpenMeteo)
	service.SetSevenTimerProvider(nil)
	return NewEvaluator(service)
}

func TestGlowModeRecordsProbabilityAndQualitySeparately(t *testing.T) {
	evaluator := newGlowTestEvaluator(t)
	m := Monitor{
		ID: "mon-glow", PlaceName: "霞光点", Lat: 30.27, Lng: 120.15, CRS: "wgs84",
		Criteria: MonitorCriteria{
			GlowMode:        true,
			MaxCloudCover:   90,
			MaxRainProb:     90,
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

	var found bool
	for _, evaluation := range evals {
		if evaluation.Details.GlowEveningScore == nil {
			continue
		}
		found = true
		if evaluation.Details.GlowEveningProbability == nil {
			t.Fatalf("glow_mode must record probability alongside quality")
		}
		// 幕布好但空气脏：概率应明显高于质量，这正是必须分开呈现的理由。
		if *evaluation.Details.GlowEveningProbability <= *evaluation.Details.GlowEveningScore {
			t.Errorf("probability (%d) should exceed quality (%d) for good cloud shape with dusty air",
				*evaluation.Details.GlowEveningProbability, *evaluation.Details.GlowEveningScore)
		}
	}
	if !found {
		t.Fatalf("expected at least one evaluation carrying glow evening score")
	}
}

func TestGlowModeOffSkipsGlowEvaluation(t *testing.T) {
	evaluator := newGlowTestEvaluator(t)
	m := Monitor{
		ID: "mon-noglow", PlaceName: "普通点", Lat: 30.27, Lng: 120.15, CRS: "wgs84",
		Criteria: MonitorCriteria{
			MaxCloudCover:   90,
			MaxRainProb:     90,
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
	for _, evaluation := range evals {
		if evaluation.Details.GlowEveningScore != nil {
			t.Errorf("glow fields must stay empty when glow_mode is off")
		}
	}
}
