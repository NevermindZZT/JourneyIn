package monitor

import (
	"encoding/json"
	"time"
)

type EvaluationLevel string

const (
	LevelStronglyRecommended EvaluationLevel = "strongly_recommended"
	LevelAcceptable          EvaluationLevel = "acceptable"
	LevelWaiting             EvaluationLevel = "waiting"
)

type MonitorCriteria struct {
	Months          []int `json:"months,omitempty"`  // 适游月份 1-12
	StargazingMode  bool  `json:"stargazing_mode"`   // 是否开启星空/银河摄影模式
	GlowMode        bool  `json:"glow_mode"`         // 是否开启霞光摄影模式（朝霞/晚霞）
	MaxLeaveDays    int   `json:"max_leave_days"`    // 可接受请假天数 (0=纯周末/节假日)
	MaxCloudCover   int   `json:"max_cloud_cover"`   // 最高允许云量百分比 (0-100, 默认30)
	MaxRainProb     int   `json:"max_rain_prob"`     // 最高允许降水概率百分比 (0-100, 默认20)
	MinDurationDays int   `json:"min_duration_days"` // 期望最短行程天数 (默认2)
	MaxDurationDays int   `json:"max_duration_days"` // 期望最长行程天数 (默认4)
}

type FactorScores struct {
	AstroScore    float64  `json:"astro_score"`
	WeatherScore  *float64 `json:"weather_score,omitempty"`
	CalendarScore float64  `json:"calendar_score"`
	BudgetScore   float64  `json:"budget_score"`
}

type EvaluationDetails struct {
	Summary           string       `json:"summary"`
	MoonPhaseName     string       `json:"moon_phase_name"`
	MoonIllumination  float64      `json:"moon_illumination"` // 0.0 - 1.0 (照亮比例)
	GalacticHours     float64      `json:"galactic_hours"`    // 银河核心纯黑夜可见时长(小时)
	HolidayName       string       `json:"holiday_name,omitempty"`
	LeaveDaysRequired int          `json:"leave_days_required"`
	WeatherCondition  string       `json:"weather_condition,omitempty"`
	TempMinC          *float64     `json:"temp_min_c,omitempty"`
	TempMaxC          *float64     `json:"temp_max_c,omitempty"`
	CloudCoverAvg     *float64     `json:"cloud_cover_avg,omitempty"`
	RainProbAvg       *float64     `json:"rain_prob_avg,omitempty"`
	VisibilityKm      *float64     `json:"visibility_km,omitempty"`
	AOD               *float64     `json:"aod,omitempty"`
	Seeing            *float64     `json:"seeing,omitempty"`
	Transparency      *float64     `json:"transparency,omitempty"`
	Scores            FactorScores `json:"scores"`

	// 夜间分层云量：观星与霞光判断的唯一可信依据。为 nil 表示确实没有夜间数据，
	// 而不是"夜间无云"——UI 必须区分这两种状态。
	NightCloudLow  *float64 `json:"night_cloud_low,omitempty"`
	NightCloudMid  *float64 `json:"night_cloud_mid,omitempty"`
	NightCloudHigh *float64 `json:"night_cloud_high,omitempty"`
	NightHours     int      `json:"night_hours,omitempty"`

	// 天文标量，便于 UI 直接展示而无需再次请求。
	Sunrise        string `json:"sunrise,omitempty"`
	Sunset         string `json:"sunset,omitempty"`
	GoldenEvening  string `json:"golden_evening,omitempty"`
	BlueEvening    string `json:"blue_evening,omitempty"`
	MoonRise       string `json:"moon_rise,omitempty"`
	MoonSet        string `json:"moon_set,omitempty"`
	GalacticWindow string `json:"galactic_window,omitempty"`

	// 霞光指数（实验性）：概率与质量分开记录，glow_mode 下参与评分。
	GlowEveningScore       *int `json:"glow_evening_score,omitempty"`
	GlowEveningProbability *int `json:"glow_evening_probability,omitempty"`
	GlowMorningScore       *int `json:"glow_morning_score,omitempty"`
	GlowMorningProbability *int `json:"glow_morning_probability,omitempty"`
}
type Monitor struct {
	ID         string          `json:"id"`
	Title      string          `json:"title"`
	PlaceName  string          `json:"place_name"`
	Lat        float64         `json:"lat"`
	Lng        float64         `json:"lng"`
	CRS        string          `json:"crs"`
	Criteria   MonitorCriteria `json:"criteria"`
	OriginCity string          `json:"origin_city,omitempty"`
	MaxBudget  float64         `json:"max_budget,omitempty"`
	Enabled    bool            `json:"enabled"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	LatestEvaluation *Evaluation `json:"latest_evaluation,omitempty"`
}

type Evaluation struct {
	ID          string            `json:"id"`
	MonitorID   string            `json:"monitor_id"`
	WindowStart string            `json:"window_start"` // YYYY-MM-DD
	WindowEnd   string            `json:"window_end"`   // YYYY-MM-DD
	Score       float64           `json:"score"`        // 0 - 100
	Level       EvaluationLevel   `json:"level"`
	Details     EvaluationDetails `json:"details"`
	EvaluatedAt time.Time         `json:"evaluated_at"`
}

type RadarSummary struct {
	TotalMonitors    int         `json:"total_monitors"`
	RecommendedCount int         `json:"recommended_count"`
	TopOpportunity   *Evaluation `json:"top_opportunity,omitempty"`
	TopPlaceName     string      `json:"top_place_name,omitempty"`
	LastEvaluatedAt  *time.Time  `json:"last_evaluated_at,omitempty"`
	IsEvaluating     bool        `json:"is_evaluating,omitempty"`
}

type HolidayRecord struct {
	CalendarDate string `json:"calendar_date"` // YYYY-MM-DD
	HolidayName  string `json:"holiday_name"`
	IsHoliday    bool   `json:"is_holiday"`
	IsWorkday    bool   `json:"is_workday"` // 调休补班
	Year         int    `json:"year"`
}

func (c MonitorCriteria) ToJSON() (string, error) {
	bytes, err := json.Marshal(c)
	return string(bytes), err
}

func CriteriaFromJSON(raw string) (MonitorCriteria, error) {
	var c MonitorCriteria
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return c, err
	}
	if c.MaxCloudCover <= 0 {
		c.MaxCloudCover = 35
	}
	if c.MaxRainProb <= 0 {
		c.MaxRainProb = 25
	}
	if c.MinDurationDays <= 0 {
		c.MinDurationDays = 2
	}
	if c.MaxDurationDays <= 0 {
		c.MaxDurationDays = 4
	}
	return c, nil
}
