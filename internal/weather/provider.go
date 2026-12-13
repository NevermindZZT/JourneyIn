package weather

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

type ProviderID string

const (
	ProviderAuto      ProviderID = "auto"
	ProviderOpenMeteo ProviderID = "openmeteo"
	ProviderQWeather  ProviderID = "qweather"
	ProviderCaiyun    ProviderID = "caiyun"
	ProviderAMap      ProviderID = "amap"
	ProviderBaidu     ProviderID = "baidu"
	Provider7Timer    ProviderID = "7timer"
)

const weatherSnapshotTTL = 24 * time.Hour

type CRS string

const (
	CRSWGS84  CRS = "wgs84"
	CRSGCJ02  CRS = "gcj02"
	CRSBD09LL CRS = "bd09ll"
)

type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
	CRS CRS     `json:"crs"`
}

type WeatherRequest struct {
	Location  GeoPoint `json:"location"`
	LocalDate string   `json:"local_date"`
	Timezone  string   `json:"timezone"`
	CityCode  string   `json:"citycode,omitempty"`
	AdCode    string   `json:"adcode,omitempty"`
}

type WeatherSnapshot struct {
	Provider         ProviderID `json:"provider"`
	LocalDate        string     `json:"local_date"`
	Condition        string     `json:"condition,omitempty"`
	TemperatureC     *float64   `json:"temperature_c,omitempty"`
	TempMinC         *float64   `json:"temp_min_c,omitempty"`
	TempMaxC         *float64   `json:"temp_max_c,omitempty"`
	CurrentCondition string     `json:"current_condition,omitempty"`
	CurrentTempC     *float64   `json:"current_temp_c,omitempty"`
	HumidityPercent  *float64   `json:"humidity_percent,omitempty"`
	WindDirection    string     `json:"wind_direction,omitempty"`
	WindPower        string     `json:"wind_power,omitempty"`
	PressureHPa      *float64   `json:"pressure_hpa,omitempty"`
	VisibilityKm     *float64   `json:"visibility_km,omitempty"`
	CloudCoverPct    *int       `json:"cloud_cover_pct,omitempty"`
	CloudCoverLow    *int       `json:"cloud_cover_low,omitempty"`
	CloudCoverMid    *int       `json:"cloud_cover_mid,omitempty"`
	CloudCoverHigh   *int       `json:"cloud_cover_high,omitempty"`
	RainProbPct      *int       `json:"rain_prob_pct,omitempty"`
	UVIndex          *float64   `json:"uv_index,omitempty"`
	ApparentTempC    *float64   `json:"apparent_temp_c,omitempty"`
	AQI              *int       `json:"aqi,omitempty"`
	PM25             *float64   `json:"pm25,omitempty"`
	PM10             *float64   `json:"pm10,omitempty"`
	AOD              *float64   `json:"aod,omitempty"`
	Seeing           *float64   `json:"seeing,omitempty"`
	Transparency     *float64   `json:"transparency,omitempty"`

	// 天文标量：由 weather.Service 在返回前统一注入，与具体 Provider 无关。
	// 这些字段体积很小（每点约 200 字节），可安全持久化进 Trip 文档，
	// 让列表、地图气泡与海报无需额外请求即可展示日出日落与月相。
	Sunrise          string   `json:"sunrise,omitempty"`
	Sunset           string   `json:"sunset,omitempty"`
	SolarNoon        string   `json:"solar_noon,omitempty"`
	GoldenEvening    string   `json:"golden_evening,omitempty"`
	BlueEvening      string   `json:"blue_evening,omitempty"`
	GoldenMorning    string   `json:"golden_morning,omitempty"`
	BlueMorning      string   `json:"blue_morning,omitempty"`
	AstroDusk        string   `json:"astro_dusk,omitempty"`
	AstroDawn        string   `json:"astro_dawn,omitempty"`
	MoonPhaseName    string   `json:"moon_phase_name,omitempty"`
	MoonIllumination *float64 `json:"moon_illumination,omitempty"`
	MoonRise         string   `json:"moon_rise,omitempty"`
	MoonSet          string   `json:"moon_set,omitempty"`
	GalacticHours    *float64 `json:"galactic_hours,omitempty"`
	GalacticWindow   string   `json:"galactic_window,omitempty"`

	// StarRating 是 0-100 的观星参考分，含义见 indices.go。
	// 仅在提供逐时数据的场景下计算；日汇总快照可以为空。
	StarRating *int `json:"star_rating,omitempty"`

	FetchedAt time.Time `json:"fetched_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Available bool      `json:"available"`
}

type Provider interface {
	ID() ProviderID
	Weather(ctx context.Context, request WeatherRequest) (WeatherSnapshot, error)
}

type Registry struct {
	mu        sync.RWMutex
	providers map[ProviderID]Provider
}

func NewRegistry() *Registry {
	return &Registry{
		providers: make(map[ProviderID]Provider),
	}
}

func (r *Registry) Register(p Provider) {
	if p == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[p.ID()] = p
}

func (r *Registry) Get(id ProviderID) (Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.providers[id]
	return p, ok
}

func (r *Registry) Providers() []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]Provider, 0, len(r.providers))
	for _, p := range r.providers {
		list = append(list, p)
	}
	return list
}

func ValidatePoint(point GeoPoint) error {
	if point.Lat < -90 || point.Lat > 90 || point.Lng < -180 || point.Lng > 180 {
		return errors.New("location coordinates out of range")
	}
	if point.Lat == 0 && point.Lng == 0 {
		return errors.New("location coordinates cannot be 0,0")
	}
	return nil
}

func Unavailable(provider ProviderID) error {
	return errors.New(string(provider) + "_unavailable")
}

func ParseProviderID(raw string) ProviderID {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	switch ProviderID(trimmed) {
	case ProviderOpenMeteo:
		return ProviderOpenMeteo
	case ProviderQWeather:
		return ProviderQWeather
	case ProviderCaiyun:
		return ProviderCaiyun
	case ProviderAMap:
		return ProviderAMap
	case ProviderBaidu:
		return ProviderBaidu
	case ProviderAuto:
		return ProviderAuto
	default:
		return ProviderAuto
	}
}
