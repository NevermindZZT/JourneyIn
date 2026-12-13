package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	journeyin "journeyin"
	"journeyin/internal/application"
	"journeyin/internal/monitor"
	"journeyin/internal/store"
	"journeyin/internal/weather"
)

// upcomingWindowMonths 返回评估窗口（未来 45 天）实际覆盖的月份。
//
// 时机雷达只在"明天起 horizonDays 天内"搜索候选窗口，并按 criteria.months 过滤。
// 测试若把月份写死，就会随真实日期漂移而变成零候选窗口 —— 这里改为按窗口推导，
// 让测试与运行日期解耦，同时仍然真实覆盖月份过滤这条逻辑。
func upcomingWindowMonths(horizonDays int) []int {
	start := time.Now().AddDate(0, 0, 1)
	seen := make(map[int]bool)
	months := make([]int, 0, 4)
	for offset := 0; offset <= horizonDays; offset++ {
		month := int(start.AddDate(0, 0, offset).Month())
		if !seen[month] {
			seen[month] = true
			months = append(months, month)
		}
	}
	return months
}

func testMonitorHTTPServer(t *testing.T) (*httptest.Server, *store.Store, *monitor.Service) {
	t.Helper()
	migrations, err := fs.Sub(journeyin.MigrationFS, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	database, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "journeyin.db"), migrations)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })

	webFS, _ := fs.Sub(journeyin.WebFS, "web/dist")
	schemaFS, _ := fs.Sub(journeyin.SchemaFS, "schemas")

	app := application.NewTripService(database)
	api := NewServer(app, webFS, schemaFS, "test", nil)
	api.SetSettingsStore(database)

	weatherReg := weather.NewRegistry()
	weatherSvc := weather.NewService(weatherReg, nil, nil, nil, nil, weather.ProviderAuto)
	app.SetWeatherService(weatherSvc)
	api.SetWeatherService(weatherSvc)

	monSvc := monitor.NewService(database, weatherSvc, nil)
	api.SetMonitorService(monSvc)

	ts := httptest.NewServer(api.Handler())
	t.Cleanup(ts.Close)
	return ts, database, monSvc
}

func TestMonitorCRUDAndEvaluate(t *testing.T) {
	ts, _, _ := testMonitorHTTPServer(t)

	// 1. Create a monitor for Lenggacuo (冷嘎措)
	body := map[string]any{
		"title":      "冷嘎措 · 贡嘎倒影与银河",
		"place_name": "冷嘎措",
		"lat":        29.58,
		"lng":        101.78,
		"crs":        "gcj02",
		"criteria": map[string]any{
			"months":            []int{6, 7, 8, 9, 10},
			"stargazing_mode":   true,
			"max_leave_days":    1,
			"min_duration_days": 2,
			"max_duration_days": 3,
		},
		"origin_city": "成都",
		"max_budget":  1200,
	}
	bodyBytes, _ := json.Marshal(body)

	resp, err := http.Post(ts.URL+"/api/v1/monitors", "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("post monitor: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create monitor failed, code=%d", resp.StatusCode)
	}

	var created monitor.Monitor
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode created monitor: %v", err)
	}
	if created.ID == "" || created.PlaceName != "冷嘎措" {
		t.Fatalf("unexpected created monitor: %+v", created)
	}

	// 2. List monitors
	listResp, err := http.Get(ts.URL + "/api/v1/monitors")
	if err != nil {
		t.Fatalf("get monitors: %v", err)
	}
	defer listResp.Body.Close()

	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("list monitors failed, code=%d", listResp.StatusCode)
	}
	var list []monitor.Monitor
	_ = json.NewDecoder(listResp.Body).Decode(&list)
	if len(list) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(list))
	}

	// 3. Trigger manual evaluate
	evalResp, err := http.Post(ts.URL+"/api/v1/monitors/"+created.ID+"/evaluate", "application/json", nil)
	if err != nil {
		t.Fatalf("post evaluate: %v", err)
	}
	defer evalResp.Body.Close()

	if evalResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(evalResp.Body)
		t.Fatalf("evaluate monitor failed, code=%d, body=%s", evalResp.StatusCode, string(body))
	}

	// 4. Query radar summary
	sumResp, err := http.Get(ts.URL + "/api/v1/monitors/radar-summary")
	if err != nil {
		t.Fatalf("get radar summary: %v", err)
	}
	defer sumResp.Body.Close()

	if sumResp.StatusCode != http.StatusOK {
		t.Fatalf("radar summary failed, code=%d", sumResp.StatusCode)
	}
	var sum monitor.RadarSummary
	_ = json.NewDecoder(sumResp.Body).Decode(&sum)
	if sum.TotalMonitors != 1 {
		t.Fatalf("expected 1 monitor in summary, got %d", sum.TotalMonitors)
	}

	// 5. Convert opportunity window to trip draft
	convBody := map[string]string{
		"window_start": "2026-06-19",
		"window_end":   "2026-06-21",
	}
	convBytes, _ := json.Marshal(convBody)
	convResp, err := http.Post(ts.URL+"/api/v1/monitors/"+created.ID+"/convert-trip", "application/json", bytes.NewReader(convBytes))
	if err != nil {
		t.Fatalf("post convert trip: %v", err)
	}
	defer convResp.Body.Close()

	if convResp.StatusCode != http.StatusOK {
		t.Fatalf("convert trip failed, code=%d", convResp.StatusCode)
	}

	var convData map[string]string
	_ = json.NewDecoder(convResp.Body).Decode(&convData)
	tripID := convData["trip_id"]
	if tripID == "" {
		t.Fatalf("expected non-empty trip_id from convert")
	}

	// 6. Verify converted trip in TripService
	getTripResp, err := http.Get(fmt.Sprintf("%s/api/v1/trips/%s", ts.URL, tripID))
	if err != nil {
		t.Fatalf("get converted trip: %v", err)
	}
	defer getTripResp.Body.Close()

	if getTripResp.StatusCode != http.StatusOK {
		t.Fatalf("get converted trip failed, code=%d", getTripResp.StatusCode)
	}
	t.Logf("Successfully created monitor, evaluated, and converted to Trip %s", tripID)
}
func TestMonitorUpdate_ZeroLeaveDaysAndSynchronousRefresh(t *testing.T) {
	ts, _, _ := testMonitorHTTPServer(t)

	// 1. Create a monitor with max_leave_days: 1
	createBody := map[string]any{
		"title":      "元阳梯田",
		"place_name": "元阳梯田",
		"lat":        23.11891,
		"lng":        102.78035,
		"crs":        "gcj02",
		"criteria": map[string]any{
			"months":            upcomingWindowMonths(45),
			"max_leave_days":    1,
			"min_duration_days": 2,
			"max_duration_days": 2,
		},
	}
	createBytes, _ := json.Marshal(createBody)
	createResp, err := http.Post(ts.URL+"/api/v1/monitors", "application/json", bytes.NewReader(createBytes))
	if err != nil {
		t.Fatalf("post monitor: %v", err)
	}
	defer createResp.Body.Close()
	var created monitor.Monitor
	_ = json.NewDecoder(createResp.Body).Decode(&created)

	// 2. PATCH update with max_leave_days = 0
	patchBody := map[string]any{
		"criteria": map[string]any{
			"months":            upcomingWindowMonths(45),
			"max_leave_days":    0,
			"min_duration_days": 2,
			"max_duration_days": 2,
		},
	}
	patchBytes, _ := json.Marshal(patchBody)
	patchReq, _ := http.NewRequest(http.MethodPatch, ts.URL+"/api/v1/monitors/"+created.ID, bytes.NewReader(patchBytes))
	patchReq.Header.Set("Content-Type", "application/json")
	patchResp, err := http.DefaultClient.Do(patchReq)
	if err != nil {
		t.Fatalf("patch monitor: %v", err)
	}
	defer patchResp.Body.Close()

	if patchResp.StatusCode != http.StatusOK {
		t.Fatalf("patch failed with code: %d", patchResp.StatusCode)
	}
patchRawBytes, _ := io.ReadAll(patchResp.Body)
	if !bytes.Contains(patchRawBytes, []byte(`"max_leave_days":0`)) {
		t.Errorf("expected PATCH response JSON to explicitly contain max_leave_days:0, got: %s", string(patchRawBytes))
	}

	// 3. GET /api/v1/monitors to verify listed criteria serializes max_leave_days: 0
	getResp, err := http.Get(ts.URL + "/api/v1/monitors")
	if err != nil {
		t.Fatalf("get monitors: %v", err)
	}
	defer getResp.Body.Close()
	getRawBytes, _ := io.ReadAll(getResp.Body)
	if !bytes.Contains(getRawBytes, []byte(`"max_leave_days":0`)) {
		t.Errorf("expected list monitors JSON to explicitly contain max_leave_days:0, got: %s", string(getRawBytes))
	}

	// 4. Verify evaluations were synchronously updated to leave_days_required == 0
	evalsResp, err := http.Get(ts.URL + "/api/v1/monitors/" + created.ID + "/evaluations")
	if err != nil {
		t.Fatalf("get evaluations: %v", err)
	}
	defer evalsResp.Body.Close()
	var evals []monitor.Evaluation
	_ = json.NewDecoder(evalsResp.Body).Decode(&evals)
	if len(evals) == 0 {
		t.Fatalf("expected evaluations to be computed, got 0")
	}
	for _, ev := range evals {
		if ev.Details.LeaveDaysRequired != 0 {
			t.Errorf("expected evaluation leave_days_required to be 0 after update, got %d", ev.Details.LeaveDaysRequired)
		}
	}
}
