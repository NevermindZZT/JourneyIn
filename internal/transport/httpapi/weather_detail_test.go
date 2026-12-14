package httpapi

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"context"
	"sync"

	journeyin "journeyin"
	"journeyin/internal/application"
	"journeyin/internal/store"
	"journeyin/internal/weather"
)

type weatherCacheAdapter struct{ store *store.Store }

func (a weatherCacheAdapter) GetMapCache(ctx context.Context, provider, category, key string) ([]byte, bool, error) {
	entry, ok, err := a.store.GetMapCache(ctx, provider, category, key)
	if err != nil || !ok {
		return nil, false, err
	}
	return entry.ResponseJSON, true, nil
}

func (a weatherCacheAdapter) PutMapCache(ctx context.Context, provider, category, key string, data []byte, expiresAt, now time.Time) error {
	return a.store.PutMapCache(ctx, provider, category, key, data, expiresAt, now)
}

// upstreamCounter 统计对假上游的实际调用次数，用于验证服务端缓存生效。
type upstreamCounter struct {
	mu     sync.Mutex
	hourly int
}

func (c *upstreamCounter) incHourly() {
	c.mu.Lock()
	c.hourly++
	c.mu.Unlock()
}

func (c *upstreamCounter) hourlyCalls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hourly
}

// testWeatherDetailServer 启动一个挂载了 Open-Meteo 假上游的测试服务器。
func testWeatherDetailServer(t *testing.T, upstreamStatus int) (*httptest.Server, string) {
	t.Helper()
	server, upstream, _ := testWeatherDetailServerCounted(t, upstreamStatus)
	return server, upstream
}

// testWeatherDetailServerCounted 额外返回上游调用计数器。
func testWeatherDetailServerCounted(t *testing.T, upstreamStatus int) (*httptest.Server, string, *upstreamCounter) {
	t.Helper()
	counter := &upstreamCounter{}

	payload, err := json.Marshal(map[string]any{
		"latitude": 30.25, "longitude": 120.25, "timezone": "Asia/Shanghai", "elevation": 120.0,
		"hourly": map[string]any{
			"time": immediateHours(), "temperature_2m": repeatFloat(24, 9.5),
			"apparent_temperature": repeatFloat(24, 7.0), "dew_point_2m": repeatFloat(24, 3.0),
			"relative_humidity_2m": repeatFloat(24, 70), "precipitation": repeatFloat(24, 0),
			"precipitation_probability": repeatFloat(24, 4), "weather_code": repeatInt(24, 1),
			"cloud_cover": repeatFloat(24, 35), "cloud_cover_low": repeatFloat(24, 8),
			"cloud_cover_mid": repeatFloat(24, 42), "cloud_cover_high": repeatFloat(24, 66),
			"cloud_cover_500hPa": repeatFloat(24, 4), "cloud_cover_700hPa": repeatFloat(24, 10),
			"cloud_cover_850hPa": repeatFloat(24, 62), "visibility": repeatFloat(24, 20000),
			"geopotential_height_850hPa": repeatFloat(24, 1450), "temperature_850hPa": repeatFloat(24, 4),
			"geopotential_height_700hPa": repeatFloat(24, 3000), "temperature_700hPa": repeatFloat(24, -3),
			"boundary_layer_height": repeatFloat(24, 420),
			"wind_speed_10m":        repeatFloat(24, 10), "wind_gusts_10m": repeatFloat(24, 18),
			"wind_direction_10m": repeatFloat(24, 185), "pressure_msl": repeatFloat(24, 1015),
			"uv_index": repeatFloat(24, 2.0), "is_day": repeatInt(24, 0),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "elevation") {
			_, _ = w.Write(terrainElevationPayload())
			return
		}
		if strings.Contains(r.URL.Path, "air-quality") {
			_, _ = w.Write([]byte(`{"hourly":{"time":["2026-01-01T00:00"],"aerosol_optical_depth":[0.2],"pm2_5":[15]}}`))
			return
		}
		counter.incHourly()
		if upstreamStatus != http.StatusOK {
			w.WriteHeader(upstreamStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	}))
	t.Cleanup(upstream.Close)

	migrations, err := fs.Sub(journeyin.MigrationFS, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "journeyin.db"), migrations)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	webFS, err := fs.Sub(journeyin.WebFS, "web/dist")
	if err != nil {
		t.Fatal(err)
	}
	schemaFS, err := fs.Sub(journeyin.SchemaFS, "schemas")
	if err != nil {
		t.Fatal(err)
	}

	openMeteo := weather.NewOpenMeteoProvider()
	openMeteo.SetBaseURL(upstream.URL)
	openMeteo.SetAirQualityBaseURL(upstream.URL + "/air-quality")
	openMeteo.SetElevationBaseURL(upstream.URL + "/elevation")
	registry := weather.NewRegistry()
	registry.Register(openMeteo)
	service := weather.NewService(registry, nil, nil, openMeteo, weatherCacheAdapter{store: db}, weather.ProviderAuto)

	trips := application.NewTripService(db)
	api := NewServer(trips, webFS, schemaFS, "test", nil)
	api.SetSettingsStore(db)
	api.SetWeatherService(service)

	return httptest.NewServer(api.Handler()), upstream.URL, counter
}

// terrainElevationPayload 返回地形采样接口的固定响应：
// 站点 120 m，三圈各 8 个方位都低于站点，落差 75 m。
func terrainElevationPayload() []byte {
	values := []int{120}
	for _, distance := range []int{2000, 6000, 15000} {
		for k := 0; k < 8; k++ {
			values = append(values, 120-distance/200)
		}
	}
	encoded, _ := json.Marshal(map[string]any{"elevation": values})
	return encoded
}

// immediateHours 生成"今天 + 明天"共 24 个整点时间戳，确保请求落在预报窗口内。
func immediateHours() []string {
	out := make([]string, 0, 24)
	start := time.Now().UTC().Truncate(time.Hour)
	for i := 0; i < 24; i++ {
		out = append(out, start.Add(time.Duration(i)*time.Hour).Format("2006-01-02T15:04"))
	}
	return out
}

func repeatFloat(n int, v float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func repeatInt(n int, v int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func TestWeatherDetailHTTPRequiresCRS(t *testing.T) {
	server, _ := testWeatherDetailServer(t, http.StatusOK)
	defer server.Close()

	response, err := http.Get(server.URL + "/api/v1/weather/detail?lat=30.27&lng=120.15")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 without crs", response.StatusCode)
	}
}

func TestWeatherDetailHTTPRejectsInvalidCoordinates(t *testing.T) {
	server, _ := testWeatherDetailServer(t, http.StatusOK)
	defer server.Close()

	for _, query := range []string{
		"/api/v1/weather/detail?lat=abc&lng=120.15&crs=wgs84",
		"/api/v1/weather/detail?lat=30.27&&crs=wgs84",
		"/api/v1/weather/detail?lat=30.27&lng=120.15&crs=unknown",
		"/api/v1/weather/detail?lat=30.27&lng=120.15&crs=wgs84&days=abc",
	} {
		response, err := http.Get(server.URL + query)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", query, response.StatusCode)
		}
	}
}

func TestWeatherDetailHTTPReturnsHourlyPayload(t *testing.T) {
	server, _ := testWeatherDetailServer(t, http.StatusOK)
	defer server.Close()

	response, err := http.Get(server.URL + "/api/v1/weather/detail?lat=30.2741&lng=120.1551&crs=wgs84&timezone=Asia/Shanghai&days=1")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}

	var detail weather.ForecastDetail
	if err := json.NewDecoder(response.Body).Decode(&detail); err != nil {
		t.Fatal(err)
	}
	if !detail.Available {
		t.Fatalf("expected available detail, reason=%q", detail.Reason)
	}
	if len(detail.Hours) == 0 {
		t.Fatalf("expected hourly points")
	}
	if len(detail.Days) == 0 {
		t.Fatalf("expected day astronomy")
	}
	if len(detail.Indices) == 0 {
		t.Fatalf("expected derived indices")
	}
	// 只读端点不得写入任何 Trip；同时必须带上许可要求的署名。
	if detail.Attribution == "" {
		t.Errorf("missing Open-Meteo attribution")
	}
	// 云层剖面与地形必须随响应下发给前端绘制。
	if detail.ElevationM == nil || *detail.ElevationM != 120 {
		t.Errorf("elevation = %v, want 120", detail.ElevationM)
	}
	if detail.CloudProfile == nil || len(detail.CloudProfile.Hours) == 0 {
		t.Fatalf("expected cloud profile columns")
	}
	if len(detail.CloudProfile.LevelsHPa) == 0 {
		t.Errorf("expected pressure levels")
	}
	if detail.Terrain == nil {
		t.Fatalf("expected terrain profile over HTTP")
	}
	if detail.Terrain.ReliefM != 75 {
		t.Errorf("relief = %.0f, want 75", detail.Terrain.ReliefM)
	}
	cloudSea := false
	for _, index := range detail.Indices {
		if index.Kind == weather.IndexCloudSea {
			cloudSea = true
			if len(index.Factors) == 0 {
				t.Errorf("cloud_sea index must expose factors")
			}
		}
	}
	if !cloudSea {
		t.Errorf("expected a cloud_sea index in the payload")
	}
}

func TestWeatherDetailHTTPDegradesOnUpstreamFailure(t *testing.T) {
	server, _ := testWeatherDetailServer(t, http.StatusBadGateway)
	defer server.Close()

	response, err := http.Get(server.URL + "/api/v1/weather/detail?lat=30.2741&lng=120.1551&crs=wgs84&timezone=Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	// 逐时详情是增强能力：上游失败也返回 200 + available:false，不打断调用方。
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 with degraded payload", response.StatusCode)
	}
	var detail weather.ForecastDetail
	if err := json.NewDecoder(response.Body).Decode(&detail); err != nil {
		t.Fatal(err)
	}
	if detail.Available {
		t.Errorf("degraded response must not be marked available")
	}
	if detail.Reason == "" {
		t.Errorf("degraded response must explain the reason")
	}
}

func TestWeatherDetailHTTPCachesRepeatRequests(t *testing.T) {
	server, _, counter := testWeatherDetailServerCounted(t, http.StatusOK)
	defer server.Close()

	url := server.URL + "/api/v1/weather/detail?lat=30.2741&lng=120.1551&crs=wgs84&timezone=Asia/Shanghai&days=1"
	for i := 0; i < 3; i++ {
		response, err := http.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("request %d status = %d", i, response.StatusCode)
		}
	}
	// MapCache 必须让重复请求复用同一份逐时数据，避免击穿第三方配额。
	if got := counter.hourlyCalls(); got > 1 {
		t.Errorf("upstream hourly calls = %d, want 1 after caching", got)
	}
}

func TestMonitorWeatherDetailHTTPNotFound(t *testing.T) {
	server, _ := testWeatherDetailServer(t, http.StatusOK)
	defer server.Close()

	response, err := http.Get(server.URL + "/api/v1/monitors/does-not-exist/weather-detail?date=2026-12-13")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusServiceUnavailable && response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 or 503", response.StatusCode)
	}
}
