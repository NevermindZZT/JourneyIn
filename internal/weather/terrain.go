package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
)

const (
	// terrainAzimuths 是每个采样圆环的方位数（正北起，每 45° 一个）。
	terrainAzimuths = 8
	// metersPerDegreeLat 是 1° 纬度对应的米数（WGS-84 平均值）。
	metersPerDegreeLat = 111320.0
	// terrainOpenHorizonDeg 是判定"视野开阔"的地平高度角阈值（度）。
	terrainOpenHorizonDeg = 3.0
	// terrainDropThresholdM 是判定"该方位存在落差"的相对高差阈值（米）。
	terrainDropThresholdM = 150.0
)

// terrainRingDistances 是地形采样半径（米）。
// 内圈刻画近处山脊与谷口，中圈覆盖可达视野，外圈捕捉大尺度盆地——
// 云海需要的是"脚下有谷"，只采一个圈容易把台地误判成山顶。
var terrainRingDistances = [3]int{2000, 6000, 15000}

// TerrainRing 是某一半径上按方位（正北起顺时针每 45°）采样的地形高程。
type TerrainRing struct {
	DistanceM  int       `json:"distance_m"`
	ElevationM []float64 `json:"elevation_m"`
}

// TerrainProfile 描述观测点周边地形落差，用于判断"能不能俯瞰云海"。
// 全部数值来自实际高程采样，不做任何插值臆测；采样失败时整个结构为 nil。
type TerrainProfile struct {
	SiteElevationM float64 `json:"site_elevation_m"`
	LowestM        float64 `json:"lowest_m"`
	HighestM       float64 `json:"highest_m"`
	// ReliefM 是观测点与周边最低点的高差，也就是"脚下能有多深的谷"。
	ReliefM float64 `json:"relief_m"`
	// PeakReliefM 是周边最高点相对观测点的高差，用于描述被山挡住的可能。
	PeakReliefM float64 `json:"peak_relief_m"`
	// BestDropM 是落差最大方位上的高差。
	BestDropM       float64       `json:"best_drop_m"`
	BestAzimuthDeg  *int          `json:"best_azimuth_deg,omitempty"`
	DropAzimuthsDeg []int         `json:"drop_azimuths_deg,omitempty"`
	OpennessRatio   float64       `json:"openness_ratio"`
	RadiusM         int           `json:"radius_m"`
	Rings           []TerrainRing `json:"rings,omitempty"`
	Source          string        `json:"source,omitempty"`
}

// SampleTerrain 通过 Open-Meteo Elevation API 采样观测点周边的真实地形高程。
// 一次请求带上全部采样点（1 个站点 + 3 圈 × 8 方位 = 25 点），不额外增加往返。
func (p *OpenMeteoProvider) SampleTerrain(ctx context.Context, lat, lng float64) (*TerrainProfile, error) {
	if math.IsNaN(lat) || math.IsNaN(lng) || math.IsInf(lat, 0) || math.IsInf(lng, 0) {
		return nil, fmt.Errorf("invalid coordinate")
	}

	lats, lngs := terrainSamplePoints(lat, lng)
	params := url.Values{
		"latitude":  {strings.Join(lats, ",")},
		"longitude": {strings.Join(lngs, ",")},
	}

	baseURL := p.ElevationBaseURL()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", weatherUserAgent)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("terrain request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("terrain api status %d", resp.StatusCode)
	}

	var payload struct {
		Elevation []float64 `json:"elevation"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("terrain decode failed: %w", err)
	}
	if len(payload.Elevation) < 1+terrainAzimuths {
		return nil, fmt.Errorf("terrain payload too short: %d", len(payload.Elevation))
	}

	site := payload.Elevation[0]
	rings := make([]TerrainRing, 0, len(terrainRingDistances))
	cursor := 1
	for _, distance := range terrainRingDistances {
		if cursor+terrainAzimuths > len(payload.Elevation) {
			break
		}
		ring := TerrainRing{DistanceM: distance, ElevationM: append([]float64(nil), payload.Elevation[cursor:cursor+terrainAzimuths]...)}
		rings = append(rings, ring)
		cursor += terrainAzimuths
	}
	if len(rings) == 0 {
		return nil, fmt.Errorf("terrain payload has no complete ring")
	}
	return SummarizeTerrain(site, rings), nil
}

// terrainSamplePoints 生成 1 个站点 + 每圈 8 方位的经纬度序列。
func terrainSamplePoints(lat, lng float64) ([]string, []string) {
	total := 1 + len(terrainRingDistances)*terrainAzimuths
	lats := make([]string, 0, total)
	lngs := make([]string, 0, total)
	lats = append(lats, fmt.Sprintf("%.5f", lat))
	lngs = append(lngs, fmt.Sprintf("%.5f", lng))

	cosLat := math.Cos(lat * math.Pi / 180)
	for _, distance := range terrainRingDistances {
		for k := 0; k < terrainAzimuths; k++ {
			azimuth := float64(k) * 2 * math.Pi / float64(terrainAzimuths)
			dLat := (float64(distance) / metersPerDegreeLat) * math.Cos(azimuth)
			denominator := metersPerDegreeLat * cosLat
			if math.Abs(denominator) < 1 {
				denominator = 1
			}
			dLng := (float64(distance) / denominator) * math.Sin(azimuth)
			lats = append(lats, fmt.Sprintf("%.5f", lat+dLat))
			lngs = append(lngs, fmt.Sprintf("%.5f", lng+dLng))
		}
	}
	return lats, lngs
}

// SummarizeTerrain 从站点海拔与采样圆环推导落差、开阔度与最优观景方位。
// 纯函数：不读网络、不依赖时钟，便于用固定 fixture 覆盖山地/平地/海岸三类地形。
func SummarizeTerrain(site float64, rings []TerrainRing) *TerrainProfile {
	if len(rings) == 0 {
		return nil
	}
	profile := &TerrainProfile{
		SiteElevationM: roundTo(site, 0),
		RadiusM:        rings[len(rings)-1].DistanceM,
		Rings:          rings,
		Source:         "open-meteo-elevation",
	}

	lowest := math.Inf(1)
	highest := math.Inf(-1)
	for _, ring := range rings {
		for _, elevation := range ring.ElevationM {
			lowest = math.Min(lowest, elevation)
			highest = math.Max(highest, elevation)
		}
	}
	if math.IsInf(lowest, 1) || math.IsInf(highest, -1) {
		return nil
	}
	profile.LowestM = roundTo(lowest, 0)
	profile.HighestM = roundTo(highest, 0)
	profile.ReliefM = roundTo(math.Max(0, site-lowest), 0)
	profile.PeakReliefM = roundTo(math.Max(0, highest-site), 0)

	// 逐方位求"最陡的地平线"与"最大的俯角"：
	// 同一个方位在不同半径上可能一升一降，取最不利的阻挡角与最有利的落差各一个。
	type azimuthState struct {
		horizonDeg float64
		dropM      float64
	}
	states := make([]azimuthState, terrainAzimuths)
	for k := 0; k < terrainAzimuths; k++ {
		states[k].horizonDeg = math.Inf(-1)
		for _, ring := range rings {
			if k >= len(ring.ElevationM) || ring.DistanceM <= 0 {
				continue
			}
			elevation := ring.ElevationM[k]
			angle := math.Atan2(elevation-site, float64(ring.DistanceM)) * 180 / math.Pi
			if angle > states[k].horizonDeg {
				states[k].horizonDeg = angle
			}
			if site-elevation > states[k].dropM {
				states[k].dropM = site - elevation
			}
		}
		if math.IsInf(states[k].horizonDeg, -1) {
			states[k].horizonDeg = 0
		}
	}

	open := 0
	bestDrop := math.Inf(-1)
	bestAzimuth := -1
	for k := 0; k < terrainAzimuths; k++ {
		if states[k].horizonDeg <= terrainOpenHorizonDeg {
			open++
		}
		if states[k].dropM >= terrainDropThresholdM {
			profile.DropAzimuthsDeg = append(profile.DropAzimuthsDeg, k*360/terrainAzimuths)
		}
		if states[k].dropM > bestDrop {
			bestDrop = states[k].dropM
			bestAzimuth = k * 360 / terrainAzimuths
		}
	}
	profile.OpennessRatio = roundTo(float64(open)/float64(terrainAzimuths), 2)
	if bestAzimuth >= 0 && bestDrop > 0 {
		profile.BestDropM = roundTo(bestDrop, 0)
		profile.BestAzimuthDeg = intPtr(bestAzimuth)
	}
	return profile
}
