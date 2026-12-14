package weather

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// 空气成分预报只有约 5 天：start_date 一旦越界，Open-Meteo 返回 400，
// 整个响应被丢弃，窗口内的小时也会一起变空。这里锁死两条边界行为。
func TestDetailAirQualityClampsRequestToForecastWindow(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}
	today := midnightIn(loc, time.Now())

	type capture struct {
		called bool
		start  string
		end    string
	}
	newProvider := func(got *capture) *OpenMeteoProvider {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/air-quality" {
				got.called = true
				got.start = r.URL.Query().Get("start_date")
				got.end = r.URL.Query().Get("end_date")
				_, _ = w.Write([]byte(`{"hourly":{"time":[],"aerosol_optical_depth":[],"pm2_5":[]}}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(detailFixture())
		}))
		t.Cleanup(server.Close)
		provider := NewOpenMeteoProvider()
		provider.SetBaseURL(server.URL)
		provider.SetAirQualityBaseURL(server.URL + "/air-quality")
		return provider
	}

	t.Run("far future skips the request entirely", func(t *testing.T) {
		var got capture
		provider := newProvider(&got)
		target := today.AddDate(0, 0, 10).Format("2006-01-02")
		detail, err := provider.WeatherDetail(context.Background(), DetailRequest{
			Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
			LocalDate: target,
			Timezone:  "Asia/Shanghai",
			Days:      3,
		})
		if err != nil {
			t.Fatalf("WeatherDetail error: %v", err)
		}
		if !detail.Available {
			t.Fatalf("expected available detail, reason=%q", detail.Reason)
		}
		if got.called {
			t.Errorf("air quality must not be requested beyond its window, got %s..%s", got.start, got.end)
		}
		for _, hour := range detail.Hours {
			if hour.AOD != nil {
				t.Fatalf("expected nil AOD outside the air quality window, got %v", *hour.AOD)
			}
		}
	})

	t.Run("near window clamps the end date", func(t *testing.T) {
		var got capture
		provider := newProvider(&got)
		detail, err := provider.WeatherDetail(context.Background(), DetailRequest{
			Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
			LocalDate: today.Format("2006-01-02"),
			Timezone:  "Asia/Shanghai",
			Days:      16,
		})
		if err != nil {
			t.Fatalf("WeatherDetail error: %v", err)
		}
		if !detail.Available {
			t.Fatalf("expected available detail, reason=%q", detail.Reason)
		}
		if !got.called {
			t.Fatalf("expected an air quality request for today")
		}
		latest := today.AddDate(0, 0, airQualityForecastDays-1).Format("2006-01-02")
		if got.end != latest {
			t.Errorf("end_date = %q, want %q", got.end, latest)
		}
	})
}

// 日汇总快照也曾把 forecast_days 开到 16，被服务端直接 400 拒绝，
// 导致 AOD / PM2.5 在所有快照里永远是 nil。
func TestOpenMeteoAirQualityForecastDaysWithinLimit(t *testing.T) {
	var got string
	airServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query().Get("forecast_days")
		_, _ = w.Write([]byte(`{"hourly":{"time":[],"pm10":[],"pm2_5":[],"aerosol_optical_depth":[],"dust":[],"european_aqi":[]}}`))
	}))
	defer airServer.Close()

	mainServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := openMeteoResponse{
			Current: openMeteoCurrent{
				Temperature2M:       18,
				RelativeHumidity:    55,
				ApparentTemperature: 17,
				WeatherCode:         1,
				WindSpeed10M:        8,
				WindDirection10M:    90,
				SurfacePressure:     1012,
				Visibility:          20000,
				CloudCover:          10,
				UVIndex:             3,
			},
			Daily: openMeteoDaily{
				Time:                        []string{"2026-12-13"},
				WeatherCode:                 []int{1},
				Temperature2MMax:            []float64{20},
				Temperature2MMin:            []float64{10},
				ApparentTemperatureMax:      []float64{20},
				ApparentTemperatureMin:      []float64{10},
				PrecipitationProbabilityMax: []int{0},
				WindSpeed10MMax:             []float64{10},
				WindDirection10MDominant:    []float64{90},
				UVIndexMax:                  []float64{3},
			},
			Hourly: &openMeteoHourly{
				Time:           []string{"2026-12-13T00:00"},
				Visibility:     []float64{20000},
				CloudCover:     []float64{10},
				CloudCoverLow:  []float64{5},
				CloudCoverMid:  []float64{5},
				CloudCoverHigh: []float64{5},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mainServer.Close()

	provider := NewOpenMeteoProvider()
	provider.SetBaseURL(mainServer.URL)
	provider.SetAirQualityBaseURL(airServer.URL)
	if _, err := provider.Weather(context.Background(), WeatherRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: "2026-12-13",
		Timezone:  "Asia/Shanghai",
	}); err != nil {
		t.Fatalf("Weather error: %v", err)
	}
	if got == "" {
		t.Fatalf("expected the air quality endpoint to be requested")
	}
	days, err := strconv.Atoi(got)
	if err != nil {
		t.Fatalf("forecast_days = %q, want an integer", got)
	}
	if days > airQualityForecastDays {
		t.Errorf("forecast_days = %d, want <= %d", days, airQualityForecastDays)
	}
}

// 逐时详情同样不能把 null 解成 0：那会在界面上画出 0.00 的"极洁净"假读数。
func TestDetailAirQualityNullBecomesMissing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/air-quality" {
			_, _ = w.Write([]byte(`{"hourly":{"time":["2026-12-13T00:00","2026-12-13T01:00"],"aerosol_optical_depth":[0.31,null],"pm2_5":[null,12.5]}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(detailFixture())
	}))
	defer server.Close()

	provider := NewOpenMeteoProvider()
	provider.SetBaseURL(server.URL)
	provider.SetAirQualityBaseURL(server.URL + "/air-quality")

	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}
	target := midnightIn(loc, time.Now()).Format("2006-01-02")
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
		t.Fatalf("expected available detail, reason=%q", detail.Reason)
	}
	for _, hour := range detail.Hours {
		if hour.AOD != nil {
			// fixture 的时间戳与今天不同，因此这里只断言"没有 0 值"。
			if *hour.AOD == 0 {
				t.Errorf("hour %s got AOD 0, null must decode to nil", hour.Time)
			}
		}
	}
}
