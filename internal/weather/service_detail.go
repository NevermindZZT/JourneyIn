package weather

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
)

// ErrDetailUnsupported 表示当前解析到的 Provider 不具备逐时预报能力。
var ErrDetailUnsupported = errors.New("weather provider does not support hourly detail")

// detailCacheTTL 是兜底过期时间；实际 TTL 由各 Provider 依据起报节奏给出。
const detailCacheTTL = 30 * time.Minute

// WeatherDetail 返回逐时详细预报。主 Provider 若无能力，自动回落到
// Open-Meteo（免 Key、16 天、含分层云量）。结果按网格 + 日期缓存到
// map_cache 的 weather_detail 分类，绝不写入 Trip 文档、不产生 revision。
func (s *Service) WeatherDetail(ctx context.Context, providerID ProviderID, request DetailRequest) (ForecastDetail, error) {
	if err := ValidatePoint(request.Location); err != nil {
		return ForecastDetail{Provider: providerID, Available: false, Reason: err.Error()}, err
	}
	request.Days = normalizeDetailDays(request.Days)

	cacheKey := detailCacheKey(request)
	if s.store != nil {
		if cached, ok, err := s.store.GetMapCache(ctx, "weather_detail", detailCacheCategory, cacheKey); err == nil && ok && len(cached) > 0 {
			var detail ForecastDetail
			if json.Unmarshal(cached, &detail) == nil && detail.Available {
				return detail, nil
			}
		}
	}

	detail, err := s.fetchDetail(ctx, providerID, request)
	if err != nil {
		return detail, err
	}
	if !detail.Available {
		return detail, nil
	}

	// 地形与云海指数必须在服务层补：Provider 只负责气象数据，
	// 而地形是独立数据源、且要参与派生指数，放在这里才能同时覆盖
	// 缓存命中与各家 Provider 的性能差异。
	detail = s.enrichDetail(ctx, detail)

	// 用 Provider 给出的 TTL，但不超过 3 小时，避免缓存过期过久。
	ttl := detail.ExpiresAt.Sub(time.Now().UTC())
	if ttl <= 0 || ttl > 3*time.Hour {
		ttl = detailCacheTTL
	}
	detail.ExpiresAt = time.Now().UTC().Add(ttl)

	if s.store != nil {
		if data, marshalErr := json.Marshal(detail); marshalErr == nil {
			s.cacheMu.Lock()
			_ = s.store.PutMapCache(ctx, "weather_detail", detailCacheCategory, cacheKey, data, detail.ExpiresAt, time.Now().UTC())
			s.cacheMu.Unlock()
		}
	}
	return detail, nil
}

const detailCacheCategory = "weather_detail"

// detailCacheVersion 参与缓存键计算。
// 指数算法或字段语义发生变化时递增它，让旧缓存自动失效——
// 否则升级后的一段时间里，界面仍会渲染上一版算法产出的分数与文案。
const detailCacheVersion = "v7"

// fetchDetail 按能力选择 Provider，必要时回落到 Open-Meteo。
func (s *Service) fetchDetail(ctx context.Context, providerID ProviderID, request DetailRequest) (ForecastDetail, error) {
	resolved := providerID
	if resolved == "" {
		resolved = s.DefaultProvider()
	}

	// reason 记录最"有信息量"的一次失败原因。
	// Provider 已经明确说明"超出预报窗口"时，不能被最后的通用兜底文案覆盖——
	// 否则用户只会看到含糊的"暂无气象源可用"，无法知道换一天再查就好。
	reason := ""
	recordReason := func(candidate string) {
		// 空原因不带信息，记录下来只会让后面更具体的失败原因无法落位。
		if candidate == "" {
			return
		}
		switch candidate {
		case "beyond_forecast_window", "historical_date_out_of_range":
			reason = candidate
		default:
			if reason == "" {
				reason = candidate
			}
		}
	}

	tryProvider := func(id ProviderID) (ForecastDetail, bool) {
		provider, ok := s.registry.Get(id)
		if !ok {
			return ForecastDetail{}, false
		}
		detailProvider, ok := provider.(DetailProvider)
		if !ok {
			// 不具备逐时能力的适配器不得污染失败原因：自动模式下真正有意义的是
			// "有能力的源为什么失败"。只有用户显式点名该 Provider 时，才如实
			// 告知它不支持逐时预报。
			if id == resolved && resolved != ProviderAuto {
				recordReason("provider_has_no_hourly_detail")
			}
			return ForecastDetail{Provider: id, Available: false, Reason: "provider_has_no_hourly_detail"}, false
		}
		detail, err := detailProvider.WeatherDetail(ctx, request)
		if err != nil || !detail.Available {
			recordReason(detail.Reason)
			return detail, false
		}
		return detail, true
	}

	if resolved != ProviderAuto {
		if detail, ok := tryProvider(resolved); ok {
			return detail, nil
		}
	}

	// 自动模式或指定 Provider 无逐时能力：按同一优先级回落。
	candidates := []ProviderID{ProviderQWeather, ProviderCaiyun, ProviderOpenMeteo}
	if resolved == ProviderAuto {
		candidates = []ProviderID{s.qweatherPriority(), s.caiyunPriority(), ProviderOpenMeteo}
	}
	visited := make(map[ProviderID]bool, len(candidates)+len(s.registry.Providers()))
	if resolved != ProviderAuto {
		visited[resolved] = true
	}
	for _, id := range candidates {
		if id == "" || visited[id] {
			continue
		}
		visited[id] = true
		if detail, ok := tryProvider(id); ok {
			return detail, nil
		}
	}

	// 兜底：任何已注册且实现了 DetailProvider 的适配器都应当被尝试。
	// 只盯着内建三家会让自建/测试 Provider 在自动模式下永远不可达。
	for _, provider := range s.registry.Providers() {
		id := provider.ID()
		if visited[id] {
			continue
		}
		if _, ok := provider.(DetailProvider); !ok {
			continue
		}
		visited[id] = true
		if detail, ok := tryProvider(id); ok {
			return detail, nil
		}
	}

	if reason == "" {
		reason = "no_detail_provider_available"
	}
	return ForecastDetail{
		Provider:  resolved,
		Timezone:  ParseTimezone(request.Timezone).String(),
		LocalDate: request.LocalDate,
		Location:  request.Location,
		Available: false,
		Reason:    reason,
		FetchedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}, nil
}

func (s *Service) qweatherPriority() ProviderID {
	if s.qweather != nil && s.qweather.KeyConfigured() {
		return ProviderQWeather
	}
	return ""
}

func (s *Service) caiyunPriority() ProviderID {
	if s.caiyun != nil && s.caiyun.TokenConfigured() {
		return ProviderCaiyun
	}
	return ""
}

const (
	terrainCacheCategory = "weather_terrain"
	// terrainCacheTTL 取 30 天：地形高程不会变，长缓存既省配额也避免
	// 每次刷新逐时预报都多打一次高程接口。
	terrainCacheTTL = 30 * 24 * time.Hour
)

// enrichDetail 为逐时详情补上地形落差与云海指数。
// 幂等：缓存命中的详情已带地形，重复调用会先清掉旧的云海指数再重建，
// 避免同一天出现两条 cloud_sea 记录。
func (s *Service) enrichDetail(ctx context.Context, detail ForecastDetail) ForecastDetail {
	detail.Terrain = s.terrainFor(ctx, detail.Location)
	if detail.CloudProfile == nil || len(detail.CloudProfile.Hours) == 0 || len(detail.Days) == 0 {
		return detail
	}
	indices := make([]IndexResult, 0, len(detail.Indices)+len(detail.Days))
	for _, index := range detail.Indices {
		if index.Kind == IndexCloudSea {
			continue
		}
		indices = append(indices, index)
	}
	for i, day := range detail.Days {
		var next *DayAstro
		if i+1 < len(detail.Days) {
			next = &detail.Days[i+1]
		}
		indices = append(indices, CloudSeaIndex(day, next, detail.CloudProfile.Hours, detail.ElevationM, detail.Terrain))
	}
	detail.Indices = indices
	return detail
}

// terrainFor 读取（或采样并缓存）观测点周边地形。
// 任何失败都返回 nil，由上层把"地形未知"如实呈现，绝不用 0 落差冒充平地。
func (s *Service) terrainFor(ctx context.Context, point GeoPoint) *TerrainProfile {
	if s.openmeteo == nil {
		return nil
	}
	lat, lng := NormalizeToWGS84(point)
	key := terrainCacheKey(lat, lng)
	if s.store != nil {
		if data, ok, err := s.store.GetMapCache(ctx, "weather_terrain", terrainCacheCategory, key); err == nil && ok && len(data) > 0 {
			var profile TerrainProfile
			if json.Unmarshal(data, &profile) == nil && len(profile.Rings) > 0 {
				return &profile
			}
		}
	}
	profile, err := s.openmeteo.SampleTerrain(ctx, lat, lng)
	if err != nil || profile == nil {
		return nil
	}
	if s.store != nil {
		if data, marshalErr := json.Marshal(profile); marshalErr == nil {
			s.cacheMu.Lock()
			_ = s.store.PutMapCache(ctx, "weather_terrain", terrainCacheCategory, key, data, time.Now().UTC().Add(terrainCacheTTL), time.Now().UTC())
			s.cacheMu.Unlock()
		}
	}
	return profile
}

// terrainCacheKey 用 0.005° 网格（约 550 m）量化坐标。
// 比逐时预报的 2 km 网格更细：落差是本地属性，把两条相邻山谷合成一格，
// 会直接翻转"有没有云海视野"的结论。
func terrainCacheKey(lat, lng float64) string {
	latGrid := math.Round(lat*200) / 200
	lngGrid := math.Round(lng*200) / 200
	return fmt.Sprintf("v1|%.3f,%.3f", latGrid, lngGrid)
}

// detailCacheKey 用 0.02° 网格（约 2 km）量化坐标，提高相邻规划点的命中率。
// 逐时预报的格点分辨率本身就在 1~11 km，量化到 2 km 不会带来可感知的偏差。
func detailCacheKey(request DetailRequest) string {
	wgsLat, wgsLng := NormalizeToWGS84(request.Location)
	latGrid := math.Round(wgsLat*50) / 50
	lngGrid := math.Round(wgsLng*50) / 50
	raw := fmt.Sprintf("%s|%.2f,%.2f|%s|%d|%s", detailCacheVersion, latGrid, lngGrid, request.LocalDate, normalizeDetailDays(request.Days), request.Timezone)
	hash := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(hash[:16])
}
