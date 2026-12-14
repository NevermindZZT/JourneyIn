package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// openMeteoDetailResponse 是逐时详情接口的响应结构。
type openMeteoDetailResponse struct {
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Timezone     string  `json:"timezone"`
	GenerationMS float64 `json:"generationtime_ms"`
	Hourly       *struct {
		Time             []string  `json:"time"`
		Temperature2M    []float64 `json:"temperature_2m"`
		ApparentTemp     []float64 `json:"apparent_temperature"`
		DewPoint2M       []float64 `json:"dew_point_2m"`
		Humidity2M       []float64 `json:"relative_humidity_2m"`
		Precipitation    []float64 `json:"precipitation"`
		PrecipProb       []float64 `json:"precipitation_probability"`
		WeatherCode      []int     `json:"weather_code"`
		CloudCover       []float64 `json:"cloud_cover"`
		CloudCoverLow    []float64 `json:"cloud_cover_low"`
		CloudCoverMid    []float64 `json:"cloud_cover_mid"`
		CloudCoverHigh   []float64 `json:"cloud_cover_high"`
		Cloud500         []float64 `json:"cloud_cover_500hPa"`
		Cloud700         []float64 `json:"cloud_cover_700hPa"`
		Cloud850         []float64 `json:"cloud_cover_850hPa"`
		Visibility       []float64 `json:"visibility"`
		WindSpeed10M     []float64 `json:"wind_speed_10m"`
		WindGusts10M     []float64 `json:"wind_gusts_10m"`
		WindDirection10M []float64 `json:"wind_direction_10m"`
		PressureMSL      []float64 `json:"pressure_msl"`
		UVIndex          []float64 `json:"uv_index"`
		IsDay            []int     `json:"is_day"`
	} `json:"hourly"`
}

// openMeteoDetailHourlyFields 是逐时详情请求的字段清单。
// 已实测全部字段在免费档可用（含 500/700/850 hPa 分层云量）。
const openMeteoDetailHourlyFields = "temperature_2m,apparent_temperature,dew_point_2m," +
	"relative_humidity_2m,precipitation,precipitation_probability,weather_code," +
	"cloud_cover,cloud_cover_low,cloud_cover_mid,cloud_cover_high," +
	"cloud_cover_500hPa,cloud_cover_700hPa,cloud_cover_850hPa," +
	"visibility,wind_speed_10m,wind_gusts_10m,wind_direction_10m," +
	"pressure_msl,uv_index,is_day"

// WeatherDetail 实现 DetailProvider，返回逐时预报 + 天文事件 + 派生指数。
func (p *OpenMeteoProvider) WeatherDetail(ctx context.Context, request DetailRequest) (ForecastDetail, error) {
	if err := ValidatePoint(request.Location); err != nil {
		return ForecastDetail{Provider: p.ID(), Available: false, Reason: err.Error()}, err
	}
	loc := ParseTimezone(request.Timezone)
	days := normalizeDetailDays(request.Days)

	targetDate, err := parseDetailDate(request.LocalDate, loc)
	if err != nil {
		return ForecastDetail{Provider: p.ID(), Available: false, Reason: err.Error()}, err
	}

	// 拒绝超出数据窗口的请求，绝不编造远期"预报"或伪造历史观测。
	// Open-Meteo 的 start_date 允许回溯约 92 天、前推 16 天，超出即如实降级。
	now := time.Now().UTC()
	today := midnightIn(loc, now)
	if targetDate.Before(today.AddDate(0, 0, -maxDetailPastDays)) {
		return ForecastDetail{
			Provider:  p.ID(),
			Timezone:  loc.String(),
			LocalDate: targetDate.Format("2006-01-02"),
			Available: false,
			Reason:    "historical_date_out_of_range",
			FetchedAt: now,
			ExpiresAt: now.Add(time.Hour),
		}, nil
	}
	// 起点必须在预报窗口内；但末尾超出时只收缩天数，不整体拒绝——
	// 否则用户查"窗口最后一天"时，明明有当天数据却拿到 3 天前才可用的结果。
	remaining := maxDetailDays - int(targetDate.Sub(today).Hours()/24)
	if remaining <= 0 {
		return ForecastDetail{
			Provider:  p.ID(),
			Timezone:  loc.String(),
			LocalDate: targetDate.Format("2006-01-02"),
			Available: false,
			Reason:    "beyond_forecast_window",
			FetchedAt: now,
			ExpiresAt: now.Add(time.Hour),
		}, nil
	}
	if days > remaining {
		days = remaining
	}

	wgsLat, wgsLng := NormalizeToWGS84(request.Location)
	tz := strings.TrimSpace(request.Timezone)
	if tz == "" {
		tz = "auto"
	}

	params := url.Values{
		"latitude":   {fmt.Sprintf("%.4f", wgsLat)},
		"longitude":  {fmt.Sprintf("%.4f", wgsLng)},
		"hourly":     {openMeteoDetailHourlyFields},
		"timezone":   {tz},
		"start_date": {targetDate.Format("2006-01-02")},
		"end_date":   {targetDate.AddDate(0, 0, days-1).Format("2006-01-02")},
	}

	p.mu.RLock()
	baseURL := p.baseURL
	p.mu.RUnlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"?"+params.Encode(), nil)
	if err != nil {
		return ForecastDetail{Provider: p.ID(), Available: false, Reason: err.Error()}, err
	}
	req.Header.Set("User-Agent", weatherUserAgent)

	resp, err := p.client.Do(req)
	if err != nil {
		return ForecastDetail{Provider: p.ID(), Available: false, Reason: "request_failed"}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ForecastDetail{Provider: p.ID(), Available: false, Reason: fmt.Sprintf("api_status_%d", resp.StatusCode)},
			fmt.Errorf("open-meteo detail api status %d", resp.StatusCode)
	}

	var payload openMeteoDetailResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return ForecastDetail{Provider: p.ID(), Available: false, Reason: "decode_failed"}, err
	}
	if payload.Hourly == nil || len(payload.Hourly.Time) == 0 {
		return ForecastDetail{
			Provider:  p.ID(),
			Timezone:  loc.String(),
			LocalDate: targetDate.Format("2006-01-02"),
			Available: false,
			Reason:    "no_hourly_data",
			FetchedAt: now,
			ExpiresAt: now.Add(time.Hour),
		}, nil
	}

	// 并行获取大气成分（AOD/PM2.5），失败不阻断主链路。
	airByTime := p.fetchDetailAirQuality(ctx, wgsLat, wgsLng, tz, targetDate, days)

	hours := make([]HourPoint, 0, len(payload.Hourly.Time))
	for i, stamp := range payload.Hourly.Time {
		point := HourPoint{Time: stamp}
		point.TempC = floatAt(payload.Hourly.Temperature2M, i)
		point.ApparentTempC = floatAt(payload.Hourly.ApparentTemp, i)
		point.DewPointC = floatAt(payload.Hourly.DewPoint2M, i)
		point.HumidityPercent = floatAt(payload.Hourly.Humidity2M, i)
		point.PrecipMM = floatAt(payload.Hourly.Precipitation, i)
		if v := floatAt(payload.Hourly.PrecipProb, i); v != nil {
			point.PrecipProbPct = intPtr(int(math.Round(*v)))
		}
		if i < len(payload.Hourly.WeatherCode) {
			code := payload.Hourly.WeatherCode[i]
			point.WeatherCode = &code
			point.Condition = FormatWMOCode(code)
		}
		point.CloudCoverPct = percentAt(payload.Hourly.CloudCover, i)
		point.CloudCoverLow = percentAt(payload.Hourly.CloudCoverLow, i)
		point.CloudCoverMid = percentAt(payload.Hourly.CloudCoverMid, i)
		point.CloudCoverHigh = percentAt(payload.Hourly.CloudCoverHigh, i)
		point.Cloud500hPa = percentAt(payload.Hourly.Cloud500, i)
		point.Cloud700hPa = percentAt(payload.Hourly.Cloud700, i)
		point.Cloud850hPa = percentAt(payload.Hourly.Cloud850, i)
		if v := floatAt(payload.Hourly.Visibility, i); v != nil {
			km := math.Round(*v/100) / 10
			point.VisibilityKm = &km
		}
		point.WindSpeedKmh = floatAt(payload.Hourly.WindSpeed10M, i)
		point.WindGustKmh = floatAt(payload.Hourly.WindGusts10M, i)
		point.WindDirectionDeg = floatAt(payload.Hourly.WindDirection10M, i)
		point.PressureHPa = floatAt(payload.Hourly.PressureMSL, i)
		point.UVIndex = floatAt(payload.Hourly.UVIndex, i)
		if i < len(payload.Hourly.IsDay) {
			isDay := payload.Hourly.IsDay[i] == 1
			point.IsDay = &isDay
		}
		if air, ok := airByTime[stamp]; ok {
			point.AOD = air.aod
			point.PM25 = air.pm25
		}
		hours = append(hours, point)
	}

	dayAstro := make([]DayAstro, 0, days)
	for offset := 0; offset < days; offset++ {
		dayDate := targetDate.AddDate(0, 0, offset)
		astro, err := BuildDayAstro(dayDate, request.Location, loc)
		if err != nil {
			return ForecastDetail{Provider: p.ID(), Available: false, Reason: err.Error()}, err
		}
		dayAstro = append(dayAstro, astro)
	}

	detail := ForecastDetail{
		Provider:    p.ID(),
		Timezone:    loc.String(),
		LocalDate:   targetDate.Format("2006-01-02"),
		Location:    request.Location,
		FetchedAt:   now,
		ExpiresAt:   now.Add(detailTTL(targetDate, loc, now)),
		ModelRun:    "",
		Available:   true,
		Hours:       hours,
		Days:        dayAstro,
		Attribution: "Open-Meteo (CC BY 4.0)",
	}

	for _, day := range dayAstro {
		dayHours := HoursForDate(hours, day.Date)
		detail.Indices = append(detail.Indices, StargazingIndex(dayHours, day))
		detail.Indices = append(detail.Indices, GlowIndex(dayHours, day, false))
		detail.Indices = append(detail.Indices, GlowIndex(dayHours, day, true))
	}
	return detail, nil
}

type detailAirPoint struct {
	aod  *float64
	pm25 *float64
}

const (
	// airQualityForecastDays 是空气成分预报的硬上限。
	// Open-Meteo 只接受 forecast_days 0~7 与 start_date <= 今天+6：
	// 给 8 或更远会直接 400，把整段 AOD / PM2.5 静默丢掉。
	airQualityForecastDays = 7
	// maxAirQualityPastDays 是空气质量接口允许回溯的天数。
	maxAirQualityPastDays = 92
)

// fetchDetailAirQuality 拉取逐时大气成分，按时间戳索引。失败返回空 map。
func (p *OpenMeteoProvider) fetchDetailAirQuality(ctx context.Context, lat, lng float64, tz string, start time.Time, days int) map[string]detailAirPoint {
	out := make(map[string]detailAirPoint)

	// 先把请求区间裁进气溶胶窗口：越界的 start_date 不会返回空数组，
	// 而是让整个响应变成 400，连窗口内的那些小时也一起丢掉。
	loc := ParseTimezone(tz)
	today := midnightIn(loc, time.Now())
	earliest := today.AddDate(0, 0, -maxAirQualityPastDays)
	latest := today.AddDate(0, 0, airQualityForecastDays-1)
	startDate := start
	endDate := start.AddDate(0, 0, days-1)
	if endDate.Before(earliest) || startDate.After(latest) {
		// 完全落在窗口外：不发请求，让上层如实返回"缺测"。
		return out
	}
	if startDate.Before(earliest) {
		startDate = earliest
	}
	if endDate.After(latest) {
		endDate = latest
	}

	baseURL := p.AirQualityBaseURL()
	params := url.Values{
		"latitude":   {fmt.Sprintf("%.4f", lat)},
		"longitude":  {fmt.Sprintf("%.4f", lng)},
		"hourly":     {"aerosol_optical_depth,pm2_5"},
		"timezone":   {tz},
		"start_date": {startDate.Format("2006-01-02")},
		"end_date":   {endDate.Format("2006-01-02")},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"?"+params.Encode(), nil)
	if err != nil {
		return out
	}
	req.Header.Set("User-Agent", weatherUserAgent)
	resp, err := p.client.Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out
	}
	var payload struct {
		Hourly *struct {
			Time []string `json:"time"`
			// 用指针接收：CAMS 在窗口末段返回 null，解成 float64 会变成 0，
			// 界面就会把"没有数据"显示成 0.00 这种"极洁净"的假读数。
			AOD  []*float64 `json:"aerosol_optical_depth"`
			PM25 []*float64 `json:"pm2_5"`
		} `json:"hourly"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil || payload.Hourly == nil {
		return out
	}
	for i, stamp := range payload.Hourly.Time {
		entry := detailAirPoint{}
		if i < len(payload.Hourly.AOD) {
			if raw := payload.Hourly.AOD[i]; raw != nil {
				v := math.Round(*raw*100) / 100
				entry.aod = &v
			}
		}
		if i < len(payload.Hourly.PM25) {
			if raw := payload.Hourly.PM25[i]; raw != nil {
				v := math.Round(*raw*10) / 10
				entry.pm25 = &v
			}
		}
		out[stamp] = entry
	}
	return out
}

// detailTTL 让缓存对齐模式起报节奏。
// 历史日期的数据已经固定，可以安全地缓存更久；未来日期则随起报更新。
func detailTTL(targetDate time.Time, loc *time.Location, now time.Time) time.Duration {
	delta := targetDate.Sub(midnightIn(loc, now))
	switch {
	case delta < 0:
		return 24 * time.Hour
	case delta <= 72*time.Hour:
		return 30 * time.Minute
	default:
		return 3 * time.Hour
	}
}

func midnightIn(loc *time.Location, at time.Time) time.Time {
	local := at.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}

// parseDetailDate 解析本地日期；空串取本地今天。
func parseDetailDate(raw string, loc *time.Location) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return midnightIn(loc, time.Now().UTC()), nil
	}
	parsed, err := time.ParseInLocation("2006-01-02", trimmed[:min(10, len(trimmed))], loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid local_date %q: %w", raw, err)
	}
	return parsed, nil
}

// HoursForDate 过滤出属于某本地日期的逐时点。
func HoursForDate(hours []HourPoint, date string) []HourPoint {
	out := make([]HourPoint, 0, 24)
	for _, point := range hours {
		if strings.HasPrefix(point.Time, date) {
			out = append(out, point)
		}
	}
	return out
}

// floatAt 安全取值，缺失返回 nil（不填 0）。
func floatAt(values []float64, i int) *float64 {
	if i < 0 || i >= len(values) {
		return nil
	}
	v := values[i]
	return &v
}

// percentAt 把浮点百分比转为整数指针。
func percentAt(values []float64, i int) *int {
	if i < 0 || i >= len(values) {
		return nil
	}
	return intPtr(int(math.Round(values[i])))
}

func intPtr(v int) *int { return &v }

// FormatDetailWindow 生成人类可读的预报窗口描述，供错误信息使用。
func FormatDetailWindow(days int) string {
	return strconv.Itoa(days) + " 天"
}
