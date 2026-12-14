package weather

import (
	"context"
	"math"
	"strings"
	"time"

	"journeyin/internal/astronomy"
)

// HourPoint 是某一地点的单个逐小时预报点。
// 所有指针字段在数据源未提供对应量时为 nil，绝不填 0 冒充真实观测。
type HourPoint struct {
	Time             string   `json:"time"` // 本地 ISO8601，精确到小时
	TempC            *float64 `json:"temp_c,omitempty"`
	ApparentTempC    *float64 `json:"apparent_temp_c,omitempty"`
	DewPointC        *float64 `json:"dew_point_c,omitempty"`
	HumidityPercent  *float64 `json:"humidity_percent,omitempty"`
	PrecipMM         *float64 `json:"precip_mm,omitempty"`
	PrecipProbPct    *int     `json:"precip_prob_pct,omitempty"`
	WeatherCode      *int     `json:"weather_code,omitempty"`
	Condition        string   `json:"condition,omitempty"`
	CloudCoverPct    *int     `json:"cloud_cover_pct,omitempty"`
	CloudCoverLow    *int     `json:"cloud_cover_low,omitempty"`
	CloudCoverMid    *int     `json:"cloud_cover_mid,omitempty"`
	CloudCoverHigh   *int     `json:"cloud_cover_high,omitempty"`
	VisibilityKm     *float64 `json:"visibility_km,omitempty"`
	WindSpeedKmh     *float64 `json:"wind_speed_kmh,omitempty"`
	WindGustKmh      *float64 `json:"wind_gust_kmh,omitempty"`
	WindDirectionDeg *float64 `json:"wind_direction_deg,omitempty"`
	PressureHPa      *float64 `json:"pressure_hpa,omitempty"`
	UVIndex          *float64 `json:"uv_index,omitempty"`
	IsDay            *bool    `json:"is_day,omitempty"`
	AOD              *float64 `json:"aod,omitempty"`
	PM25             *float64 `json:"pm25,omitempty"`
}

// DayAstro 汇总某一本地日期的天文事件，供详情面板与雷达共用。
type DayAstro struct {
	Date             string  `json:"date"`
	Sunrise          string  `json:"sunrise,omitempty"`
	Sunset           string  `json:"sunset,omitempty"`
	SolarNoon        string  `json:"solar_noon,omitempty"`
	CivilDawn        string  `json:"civil_dawn,omitempty"`
	CivilDusk        string  `json:"civil_dusk,omitempty"`
	AstroDawn        string  `json:"astro_dawn,omitempty"`
	AstroDusk        string  `json:"astro_dusk,omitempty"`
	GoldenEvening    string  `json:"golden_evening,omitempty"` // "18:12-18:47"
	BlueEvening      string  `json:"blue_evening,omitempty"`
	GoldenMorning    string  `json:"golden_morning,omitempty"`
	BlueMorning      string  `json:"blue_morning,omitempty"`
	DaylightMinutes  int     `json:"daylight_minutes,omitempty"`
	MoonPhaseName    string  `json:"moon_phase_name,omitempty"`
	MoonIllumination float64 `json:"moon_illumination"`
	MoonRise         string  `json:"moon_rise,omitempty"`
	MoonSet          string  `json:"moon_set,omitempty"`
	MoonTransit      string  `json:"moon_transit,omitempty"`
	GalacticHours    float64 `json:"galactic_hours"`
	GalacticWindow   string  `json:"galactic_window,omitempty"`
	PolarDay         bool    `json:"polar_day,omitempty"`
	PolarNight       bool    `json:"polar_night,omitempty"`
}

// ForecastDetail 是逐时详细预报：只读、按需拉取、不写入 Trip 文档。
type ForecastDetail struct {
	Provider    ProviderID    `json:"provider"`
	Timezone    string        `json:"timezone"`
	LocalDate   string        `json:"local_date"`
	Location    GeoPoint      `json:"location"`
	FetchedAt   time.Time     `json:"fetched_at"`
	ExpiresAt   time.Time     `json:"expires_at"`
	ModelRun    string        `json:"model_run,omitempty"`
	Available   bool          `json:"available"`
	Reason      string        `json:"reason,omitempty"`
	Hours       []HourPoint   `json:"hours"`
	Days        []DayAstro    `json:"days"`
	Indices     []IndexResult `json:"indices"`
	Attribution string        `json:"attribution,omitempty"`

	// ElevationM 是观测点所在地形高程（米），由数据源或地形采样给出。
	// 云海判定必须知道"你站在多高"，否则无法比较云顶与观测点的相对位置。
	ElevationM *float64 `json:"elevation_m,omitempty"`
	// CloudProfile 是逐小时的分层云量剖面，驱动"高度 × 时间"云图。
	// 它比逐时点里的低/中/高云更细，但属于只读派生数据，绝不写入 Trip 文档。
	CloudProfile *CloudProfile `json:"cloud_profile,omitempty"`
	// Terrain 是观测点周边地形落差，用于判断能否俯瞰云海。
	Terrain *TerrainProfile `json:"terrain,omitempty"`
}

// DetailRequest 是逐时详情的查询参数。
type DetailRequest struct {
	Location  GeoPoint
	LocalDate string
	Timezone  string
	Days      int // 期望返回天数，默认 1，上限 16
}

// DetailProvider 是可选能力接口：只有能提供逐时数据的 Provider 才实现它。
// 主 Provider 接口保持不变，避免破坏现有适配器与测试。
type DetailProvider interface {
	Provider
	WeatherDetail(ctx context.Context, request DetailRequest) (ForecastDetail, error)
}

const (
	// maxDetailDays 受 Open-Meteo 16 天预报窗口限制。
	maxDetailDays = 16
	// maxDetailPastDays 是逐时数据可回溯的天数上限（Open-Meteo 约为 92 天）。
	maxDetailPastDays = 92
	// defaultDetailDays 是未显式指定时的返回天数。
	// 取 3 天与主流天文/摄影 App 的逐时面板对齐：只看一天无法判断连续窗口。
	defaultDetailDays = 3
	// galacticMinAltitude 是判定银心"可拍摄"的最低高度角（度）。
	galacticMinAltitude = 15.0
)

func normalizeDetailDays(days int) int {
	if days <= 0 {
		return defaultDetailDays
	}
	if days > maxDetailDays {
		return maxDetailDays
	}
	return days
}

// formatClock 将时刻格式化为本地 HH:MM；无效时刻返回空串。
func formatClock(m astronomy.Moment, loc *time.Location) string {
	if !m.Valid {
		return ""
	}
	return m.Time.In(loc).Format("15:04")
}

// formatWindow 将时段格式化为 "HH:MM-HH:MM"；无效时段返回空串。
func formatWindow(w astronomy.Window, loc *time.Location) string {
	if !w.Valid {
		return ""
	}
	return w.Start.In(loc).Format("15:04") + "-" + w.End.In(loc).Format("15:04")
}

// BuildDayAstro 汇总某一本地日期的天文事件。date 的日期部分按 loc 解释。
// 坐标会先归一到 WGS-84，天文学计算不做任何坐标系假设。
func BuildDayAstro(date time.Time, point GeoPoint, loc *time.Location) (DayAstro, error) {
	geo, err := toAstronomyGeo(point)
	if err != nil {
		return DayAstro{}, err
	}
	if loc == nil {
		loc = time.UTC
	}

	events := astronomy.SunEventsFor(date, geo, loc)
	moon := astronomy.MoonEventsFor(date, geo, loc)
	// 月相取当日正午，保证同一天内稳定可比。
	phase := astronomy.MoonPhaseAt(events.SolarNoon)
	galactic := astronomy.GalacticCoreWindow(date, geo, loc, galacticMinAltitude)

	day := DayAstro{
		Date:             events.Date,
		Sunrise:          formatClock(events.Sunrise, loc),
		Sunset:           formatClock(events.Sunset, loc),
		SolarNoon:        events.SolarNoon.In(loc).Format("15:04"),
		CivilDawn:        formatClock(events.CivilDawn, loc),
		CivilDusk:        formatClock(events.CivilDusk, loc),
		AstroDawn:        formatClock(events.AstroDawn, loc),
		AstroDusk:        formatClock(events.AstroDusk, loc),
		GoldenEvening:    formatWindow(events.GoldenEvening, loc),
		BlueEvening:      formatWindow(events.BlueEvening, loc),
		GoldenMorning:    formatWindow(events.GoldenMorning, loc),
		BlueMorning:      formatWindow(events.BlueMorning, loc),
		DaylightMinutes:  int(events.Daylight.Minutes()),
		MoonPhaseName:    astronomy.MoonPhaseName(phase),
		MoonIllumination: math.Round(phase.Illumination*100) / 100,
		MoonRise:         formatClock(moon.Rise, loc),
		MoonSet:          formatClock(moon.Set, loc),
		MoonTransit:      formatClock(moon.Transit, loc),
		GalacticHours:    math.Round(galactic.Hours()*10) / 10,
		GalacticWindow:   formatWindow(galactic, loc),
	}

	// 极昼/极夜：无日出日落时，以正午太阳高度区分。
	if !events.Sunrise.Valid || !events.Sunset.Valid {
		if alt, _ := astronomy.SunAt(events.SolarNoon, geo); alt > 0 {
			day.PolarDay = true
		} else {
			day.PolarNight = true
		}
	}
	return day, nil
}

// ParseTimezone 解析 IANA 时区名，空串或非法值回落 UTC。
func ParseTimezone(name string) *time.Location {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(trimmed)
	if err != nil {
		return time.UTC
	}
	return loc
}
