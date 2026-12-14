package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func uniformRing(distance int, elevation float64) TerrainRing {
	elevations := make([]float64, terrainAzimuths)
	for i := range elevations {
		elevations[i] = elevation
	}
	return TerrainRing{DistanceM: distance, ElevationM: elevations}
}

func TestTerrainSamplePointsLayout(t *testing.T) {
	lats, lngs := terrainSamplePoints(22.59, 113.99)
	want := 1 + len(terrainRingDistances)*terrainAzimuths
	if len(lats) != want || len(lngs) != want {
		t.Fatalf("points = %d/%d, want %d", len(lats), len(lngs), want)
	}
	if lats[0] != "22.59000" || lngs[0] != "113.99000" {
		t.Errorf("site point = %s,%s", lats[0], lngs[0])
	}
	// 第 2 个点是正北：纬度更大、经度不变。
	if north, err := strconv.ParseFloat(lats[1], 64); err != nil || north <= 22.59 {
		t.Errorf("north point lat = %s, want > 22.59", lats[1])
	}
	if lngs[1] != "113.99000" {
		t.Errorf("north point lng = %s, want unchanged", lngs[1])
	}
	// 第 4 个点（k=2）是正东：经度更大、纬度基本不变。
	if east, err := strconv.ParseFloat(lngs[3], 64); err != nil || east <= 113.99 {
		t.Errorf("east point lng = %s, want > 113.99", lngs[3])
	}
	if lat, _ := strconv.ParseFloat(lats[3], 64); lat < 22.589 || lat > 22.591 {
		t.Errorf("east point lat = %s, want ~22.59", lats[3])
	}
}

func TestSummarizeTerrainMountain(t *testing.T) {
	rings := []TerrainRing{
		uniformRing(2000, 600),
		uniformRing(6000, 500),
		uniformRing(15000, 300),
	}
	profile := SummarizeTerrain(1200, rings)
	if profile == nil {
		t.Fatal("expected profile")
	}
	if profile.ReliefM != 900 {
		t.Errorf("relief = %.0f, want 900", profile.ReliefM)
	}
	if profile.PeakReliefM != 0 {
		t.Errorf("peak relief = %.0f, want 0 (nothing rises above the site)", profile.PeakReliefM)
	}
	if profile.BestAzimuthDeg == nil || *profile.BestAzimuthDeg != 0 {
		t.Errorf("best azimuth = %v, want 0", profile.BestAzimuthDeg)
	}
	if profile.BestDropM != 900 {
		t.Errorf("best drop = %.0f, want 900", profile.BestDropM)
	}
	if profile.OpennessRatio != 1 {
		t.Errorf("openness = %.2f, want 1", profile.OpennessRatio)
	}
	if len(profile.DropAzimuthsDeg) != terrainAzimuths {
		t.Errorf("drop azimuths = %v, want all %d", profile.DropAzimuthsDeg, terrainAzimuths)
	}
}

func TestSummarizeTerrainFlatland(t *testing.T) {
	profile := SummarizeTerrain(100, []TerrainRing{uniformRing(2000, 100), uniformRing(6000, 100)})
	if profile == nil {
		t.Fatal("expected profile")
	}
	if profile.ReliefM != 0 || profile.BestDropM != 0 {
		t.Errorf("relief = %.0f, best drop = %.0f, want 0/0", profile.ReliefM, profile.BestDropM)
	}
	if profile.BestAzimuthDeg != nil {
		t.Errorf("flat terrain must not nominate a best azimuth, got %v", *profile.BestAzimuthDeg)
	}
}

func TestSummarizeTerrainRidgeBlocksOneAzimuth(t *testing.T) {
	inner := uniformRing(2000, 600)
	inner.ElevationM[0] = 1500 // 正北有 300 m 高的山脊
	profile := SummarizeTerrain(1200, []TerrainRing{inner})
	if profile == nil {
		t.Fatal("expected profile")
	}
	// 正北仰角 atan2(300, 2000) ≈ 8.5°，超过 3° 阈值，不算开阔。
	if profile.OpennessRatio != 0.88 {
		t.Errorf("openness = %.2f, want 0.88 (7/8)", profile.OpennessRatio)
	}
	if profile.PeakReliefM != 300 {
		t.Errorf("peak relief = %.0f, want 300", profile.PeakReliefM)
	}
	for _, azimuth := range profile.DropAzimuthsDeg {
		if azimuth == 0 {
			t.Errorf("north has a ridge, must not be listed as a drop azimuth")
		}
	}
}

func TestSummarizeTerrainWithoutRings(t *testing.T) {
	if profile := SummarizeTerrain(100, nil); profile != nil {
		t.Errorf("empty rings must yield nil, got %+v", profile)
	}
}

func TestSampleTerrainParsesRings(t *testing.T) {
	values := make([]string, 0, 1+len(terrainRingDistances)*terrainAzimuths)
	values = append(values, "120")
	for _, distance := range terrainRingDistances {
		for k := 0; k < terrainAzimuths; k++ {
			values = append(values, strconv.Itoa(distance/10))
		}
	}
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path != "/elevation" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := len(strings.Split(r.URL.Query().Get("latitude"), ",")); got != 25 {
			t.Errorf("latitude points = %d, want 25", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"elevation": jsonNumbers(values)})
	}))
	defer server.Close()

	provider := NewOpenMeteoProvider()
	provider.SetElevationBaseURL(server.URL + "/elevation")
	profile, err := provider.SampleTerrain(context.Background(), 22.59, 113.99)
	if err != nil {
		t.Fatalf("SampleTerrain error: %v", err)
	}
	if hits != 1 {
		t.Errorf("requests = %d, want exactly 1 (all points batched)", hits)
	}
	if profile == nil || len(profile.Rings) != len(terrainRingDistances) {
		t.Fatalf("profile = %+v", profile)
	}
	if profile.SiteElevationM != 120 {
		t.Errorf("site elevation = %.0f, want 120", profile.SiteElevationM)
	}
	// 内圈 200 m、外圈 1500 m，落差 1300 m。
	if profile.Rings[0].DistanceM != terrainRingDistances[0] || profile.Rings[0].ElevationM[0] != float64(terrainRingDistances[0]/10) {
		t.Errorf("inner ring = %+v", profile.Rings[0])
	}
}

func TestSampleTerrainRejectsShortPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"elevation":[42]}`))
	}))
	defer server.Close()

	provider := NewOpenMeteoProvider()
	provider.SetElevationBaseURL(server.URL)
	if _, err := provider.SampleTerrain(context.Background(), 22.59, 113.99); err == nil {
		t.Fatal("short payload must be rejected rather than guessed")
	}
}

// jsonNumbers 把字符串数字转成 JSON 数字，方便拼装响应。
func jsonNumbers(values []string) []int {
	out := make([]int, 0, len(values))
	for _, value := range values {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			panic(fmt.Sprintf("bad fixture number %q", value))
		}
		out = append(out, parsed)
	}
	return out
}
