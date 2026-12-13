package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"journeyin/internal/store"
	"journeyin/internal/weather"
)

// weatherDetailQuery 是逐时详情端点的查询参数。
// 使用 GET 而非 POST：这是纯读取、无副作用，可被浏览器与代理正常缓存。
type weatherDetailQuery struct {
	Lat      float64
	Lng      float64
	CRS      weather.CRS
	Date     string
	Timezone string
	Days     int
	Provider weather.ProviderID
}

// parseWeatherDetailQuery 解析并校验查询参数。
func parseWeatherDetailQuery(r *http.Request) (weatherDetailQuery, error) {
	query := r.URL.Query()
	parseFloat := func(name string) (float64, error) {
		raw := strings.TrimSpace(query.Get(name))
		if raw == "" {
			return 0, errors.New("missing_" + name)
		}
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return 0, errors.New("invalid_" + name)
		}
		return value, nil
	}

	lat, err := parseFloat("lat")
	if err != nil {
		return weatherDetailQuery{}, err
	}
	lng, err := parseFloat("lng")
	if err != nil {
		return weatherDetailQuery{}, err
	}

	crs := weather.CRS(strings.ToLower(strings.TrimSpace(query.Get("crs"))))
	switch crs {
	case weather.CRSWGS84, weather.CRSGCJ02, weather.CRSBD09LL:
	case "":
		// 未显式声明坐标系时拒绝猜测，与 Trip 文档的硬约束保持一致。
		return weatherDetailQuery{}, errors.New("missing_crs")
	default:
		return weatherDetailQuery{}, errors.New("invalid_crs")
	}

	days := 0
	if raw := strings.TrimSpace(query.Get("days")); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil || parsed < 0 {
			return weatherDetailQuery{}, errors.New("invalid_days")
		}
		days = parsed
	}

	return weatherDetailQuery{
		Lat:      lat,
		Lng:      lng,
		CRS:      crs,
		Date:     strings.TrimSpace(query.Get("date")),
		Timezone: strings.TrimSpace(query.Get("timezone")),
		Days:     days,
		Provider: weather.ParseProviderID(query.Get("provider")),
	}, nil
}

// weatherDetail 处理 GET /api/v1/weather/detail。
// 纯只读：不写 Trip 文档、不产生 revision、不消耗写权限。
func (s *Server) weatherDetail(w http.ResponseWriter, r *http.Request) {
	if s.weatherService == nil {
		writeError(w, http.StatusServiceUnavailable, "weather_unavailable", "weather service is not configured", nil)
		return
	}
	query, err := parseWeatherDetailQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_query", err.Error(), nil)
		return
	}

	detail, err := s.weatherService.WeatherDetail(r.Context(), query.Provider, weather.DetailRequest{
		Location:  weather.GeoPoint{Lat: query.Lat, Lng: query.Lng, CRS: query.CRS},
		LocalDate: query.Date,
		Timezone:  query.Timezone,
		Days:      query.Days,
	})
	if err != nil {
		// 逐时详情是增强能力，失败时降级为 available:false，不打断主流程。
		s.logger.Warn("weather detail failed", "error", err)
	}
	writeJSON(w, http.StatusOK, detail)
}

// monitorWeatherDetail 处理 GET /api/v1/monitors/{id}/weather-detail。
// 坐标由服务端从监控规则解析，前端不必回传，避免坐标被篡改。
func (s *Server) monitorWeatherDetail(w http.ResponseWriter, r *http.Request) {
	if s.weatherService == nil {
		writeError(w, http.StatusServiceUnavailable, "weather_unavailable", "weather service is not configured", nil)
		return
	}
	if s.monitorService == nil {
		writeError(w, http.StatusServiceUnavailable, "monitor_unavailable", "monitor service is not configured", nil)
		return
	}

	m, err := s.monitorService.GetMonitor(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, store.ErrMonitorNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "monitor not found", nil)
			return
		}
		writeError(w, http.StatusInternalServerError, "monitor_error", err.Error(), nil)
		return
	}

	days := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("days")); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil || parsed < 0 {
			writeError(w, http.StatusBadRequest, "invalid_query", "invalid_days", nil)
			return
		}
		days = parsed
	}

	crs := weather.CRS(strings.ToLower(strings.TrimSpace(m.CRS)))
	switch crs {
	case weather.CRSWGS84, weather.CRSGCJ02, weather.CRSBD09LL:
	default:
		crs = weather.CRSWGS84
	}

	detail, err := s.weatherService.WeatherDetail(r.Context(), weather.ParseProviderID(r.URL.Query().Get("provider")), weather.DetailRequest{
		Location:  weather.GeoPoint{Lat: m.Lat, Lng: m.Lng, CRS: crs},
		LocalDate: strings.TrimSpace(r.URL.Query().Get("date")),
		Timezone:  strings.TrimSpace(r.URL.Query().Get("timezone")),
		Days:      days,
	})
	if err != nil {
		s.logger.Warn("monitor weather detail failed", "monitor", m.ID, "error", err)
	}
	writeJSON(w, http.StatusOK, detail)
}
