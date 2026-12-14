package monitor

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"journeyin/internal/domain"
	"journeyin/internal/weather"
)

type Store interface {
	CreateMonitor(ctx context.Context, m Monitor) error
	GetMonitor(ctx context.Context, id string) (Monitor, error)
	ListMonitors(ctx context.Context, enabledOnly bool) ([]Monitor, error)
	UpdateMonitor(ctx context.Context, m Monitor) error
	DeleteMonitor(ctx context.Context, id string) error
	SaveMonitorEvaluations(ctx context.Context, monitorID string, evals []Evaluation) error
	GetMonitorEvaluations(ctx context.Context, monitorID string, limit int) ([]Evaluation, error)
	GetTopEvaluations(ctx context.Context, limit int) ([]Evaluation, error)
	GetHolidayCalendar(ctx context.Context, year int) (map[string]HolidayRecord, error)
}

type TripCreator interface {
	Create(ctx context.Context, document []byte, source string) (any, error)
}

const DefaultRadarRefreshInterval = 2 * time.Hour
const StaleRadarThreshold = 4 * time.Hour

type Service struct {
	store           Store
	weatherSvc      *weather.Service
	evaluator       *Evaluator
	logger          *slog.Logger
	mu              sync.RWMutex
	evalMu          sync.Mutex
	isEvaluating    bool
	lastEvaluatedAt time.Time
	stopScheduler   context.CancelFunc
}

func NewService(store Store, weatherSvc *weather.Service, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		store:      store,
		weatherSvc: weatherSvc,
		evaluator:  NewEvaluator(weatherSvc),
		logger:     logger,
	}
}

// StartScheduler starts background periodic radar opportunity evaluations.
func (s *Service) StartScheduler(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = DefaultRadarRefreshInterval
	}
	s.mu.Lock()
	if s.stopScheduler != nil {
		s.stopScheduler()
	}
	schedCtx, cancel := context.WithCancel(ctx)
	s.stopScheduler = cancel
	s.mu.Unlock()

	go func() {
		// Initial startup evaluation after brief delay
		time.Sleep(2 * time.Second)
		initCtx, initCancel := context.WithTimeout(schedCtx, 5*time.Minute)
		if err := s.EvaluateAll(initCtx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("initial radar evaluation failed", "error", err)
		}
		initCancel()

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-schedCtx.Done():
				return
			case <-ticker.C:
				runCtx, runCancel := context.WithTimeout(schedCtx, 10*time.Minute)
				if err := s.EvaluateAll(runCtx); err != nil && !errors.Is(err, context.Canceled) {
					s.logger.Error("periodic radar evaluation failed", "error", err)
				}
				runCancel()
			}
		}
	}()
}

// StopScheduler stops the background scheduler if running.
func (s *Service) StopScheduler() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopScheduler != nil {
		s.stopScheduler()
		s.stopScheduler = nil
	}
}

// IsEvaluating reports whether a batch radar evaluation is currently in progress.
func (s *Service) IsEvaluating() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.isEvaluating
}

// LastEvaluatedAt returns the completion time of the latest batch evaluation.
func (s *Service) LastEvaluatedAt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastEvaluatedAt
}

// TriggerBackgroundEvaluationIfStale silently refreshes radar evaluations if data is stale.
func (s *Service) TriggerBackgroundEvaluationIfStale(ctx context.Context) {
	s.mu.RLock()
	isEvaluating := s.isEvaluating
	lastEval := s.lastEvaluatedAt
	s.mu.RUnlock()

	if isEvaluating {
		return
	}
	if lastEval.IsZero() || time.Since(lastEval) > StaleRadarThreshold {
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			_ = s.EvaluateAll(bgCtx)
		}()
	}
}

func (s *Service) CreateMonitor(ctx context.Context, m Monitor) (Monitor, error) {
	if m.ID == "" {
		m.ID = newID("mon")
	}
	if m.Title == "" {
		m.Title = m.PlaceName
	}
	if m.CRS == "" {
		m.CRS = "gcj02"
	}
	now := time.Now().UTC()
	m.CreatedAt = now
	m.UpdatedAt = now

	if err := s.store.CreateMonitor(ctx, m); err != nil {
		return Monitor{}, err
	}

	// Trigger initial evaluation synchronously so the new monitor has its evaluation immediately
	if err := s.EvaluateOne(ctx, m.ID); err != nil {
		s.logger.Error("evaluate monitor after create failed", "id", m.ID, "error", err)
	}

	return s.store.GetMonitor(ctx, m.ID)
}

func (s *Service) GetMonitor(ctx context.Context, id string) (Monitor, error) {
	return s.store.GetMonitor(ctx, id)
}

func (s *Service) ListMonitors(ctx context.Context, enabledOnly bool) ([]Monitor, error) {
	s.TriggerBackgroundEvaluationIfStale(ctx)
	return s.store.ListMonitors(ctx, enabledOnly)
}

func (s *Service) UpdateMonitor(ctx context.Context, m Monitor) error {
	m.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateMonitor(ctx, m); err != nil {
		return err
	}
	// Re-evaluate synchronously so callers get fresh evaluation data immediately
	if err := s.EvaluateOne(ctx, m.ID); err != nil {
		s.logger.Error("evaluate monitor after update failed", "id", m.ID, "error", err)
	}
	return nil
}

func (s *Service) DeleteMonitor(ctx context.Context, id string) error {
	return s.store.DeleteMonitor(ctx, id)
}

func (s *Service) GetEvaluations(ctx context.Context, monitorID string, limit int) ([]Evaluation, error) {
	return s.store.GetMonitorEvaluations(ctx, monitorID, limit)
}

func (s *Service) GetRadarSummary(ctx context.Context) (RadarSummary, error) {
	s.TriggerBackgroundEvaluationIfStale(ctx)

	monitors, err := s.store.ListMonitors(ctx, false)
	if err != nil {
		return RadarSummary{}, err
	}

	topEvals, err := s.store.GetTopEvaluations(ctx, 1)
	if err != nil {
		return RadarSummary{}, err
	}

	recommendedCount := 0
	for _, m := range monitors {
		if m.LatestEvaluation != nil && m.LatestEvaluation.Level == LevelStronglyRecommended {
			recommendedCount++
		}
	}

	summary := RadarSummary{
		TotalMonitors:    len(monitors),
		RecommendedCount: recommendedCount,
		IsEvaluating:     s.IsEvaluating(),
	}

	lastEval := s.LastEvaluatedAt()
	if !lastEval.IsZero() {
		summary.LastEvaluatedAt = &lastEval
	}

	if len(topEvals) > 0 {
		top := topEvals[0]
		summary.TopOpportunity = &top
		if summary.LastEvaluatedAt == nil && !top.EvaluatedAt.IsZero() {
			summary.LastEvaluatedAt = &top.EvaluatedAt
		}
		for _, m := range monitors {
			if m.ID == top.MonitorID {
				summary.TopPlaceName = m.PlaceName
				break
			}
		}
	}
	return summary, nil
}

func (s *Service) EvaluateOne(ctx context.Context, monitorID string) error {
	m, err := s.store.GetMonitor(ctx, monitorID)
	if err != nil {
		return err
	}

	now := time.Now()
	holidays := s.holidayCalendarFor(ctx, now, radarHorizonDays)
	evals, err := s.evaluator.EvaluateMonitor(ctx, m, holidays, now, radarHorizonDays)
	if err != nil {
		return err
	}

	return s.store.SaveMonitorEvaluations(ctx, monitorID, evals)
}

// radarHorizonDays 是雷达向前评估的天数。
const radarHorizonDays = 45

// holidayCalendarFor 汇总评估视野覆盖的所有年份的节假日。
// 视野从 12 月中旬起算必然跨年，只读当年会让元旦、春节整段失效，
// 雷达就退化成"只认周末"——这正是候选窗口只剩周六日的原因。
func (s *Service) holidayCalendarFor(ctx context.Context, now time.Time, horizonDays int) map[string]HolidayRecord {
	merged := make(map[string]HolidayRecord)
	for _, year := range holidayYearsFor(now, horizonDays) {
		// 未覆盖的年份只能按周末计算，这会直接改变候选窗口，必须留下可诊断的痕迹。
		if !HasBuiltinHolidays(year) {
			s.logger.Warn("holiday calendar not covered, falling back to weekends only", "year", year)
		}
		records, err := s.store.GetHolidayCalendar(ctx, year)
		if err != nil || len(records) == 0 {
			continue
		}
		for date, record := range records {
			merged[date] = record
		}
	}
	return merged
}

func (s *Service) EvaluateAll(ctx context.Context) error {
	if !s.evalMu.TryLock() {
		s.logger.Info("radar evaluation already running, skipping overlapping run")
		return nil
	}
	defer s.evalMu.Unlock()

	s.mu.Lock()
	s.isEvaluating = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.isEvaluating = false
		s.lastEvaluatedAt = time.Now().UTC()
		s.mu.Unlock()
	}()

	monitors, err := s.store.ListMonitors(ctx, true)
	if err != nil {
		return err
	}
	if len(monitors) == 0 {
		return nil
	}

	now := time.Now()
	holidays := s.holidayCalendarFor(ctx, now, radarHorizonDays)

	for _, m := range monitors {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		evals, err := s.evaluator.EvaluateMonitor(ctx, m, holidays, now, radarHorizonDays)
		if err != nil {
			s.logger.Error("evaluate monitor failed", "id", m.ID, "error", err)
			continue
		}
		if err := s.store.SaveMonitorEvaluations(ctx, m.ID, evals); err != nil {
			s.logger.Error("save evaluations failed", "id", m.ID, "error", err)
		}
	}
	return nil
}

// ConvertToTrip builds a canonical JourneyIn Trip draft document from an evaluation window.
func (s *Service) ConvertToTrip(
	ctx context.Context,
	monitorID string,
	windowStart string,
	windowEnd string,
	creator func(ctx context.Context, document []byte, source string) (string, error),
) (string, error) {
	m, err := s.store.GetMonitor(ctx, monitorID)
	if err != nil {
		return "", err
	}

	startT, err := time.Parse("2006-01-02", windowStart)
	if err != nil {
		return "", errors.New("invalid window_start format")
	}
	endT, err := time.Parse("2006-01-02", windowEnd)
	if err != nil {
		return "", errors.New("invalid window_end format")
	}
	if endT.Before(startT) {
		return "", errors.New("window_end must not be before window_start")
	}

	daysCount := int(endT.Sub(startT).Hours()/24) + 1
	if daysCount > 30 {
		return "", errors.New("opportunity window cannot exceed 30 days")
	}

	// Build Day list
	days := make([]domain.Day, 0, daysCount)
	for i := 0; i < daysCount; i++ {
		curDate := startT.AddDate(0, 0, i).Format("2006-01-02")
		dayID := newID("day")
		d := domain.Day{
			ID:    dayID,
			Date:  curDate,
			Title: fmt.Sprintf("Day %d", i+1),
		}

		// Add monitored POI as the main stop of Day 1
		if i == 0 {
			stopID := newID("stop")
			locJSON, _ := json.Marshal(map[string]any{
				"preferred": m.CRS,
				"coordinates": map[string]any{
					m.CRS: map[string]any{
						"lat": m.Lat,
						"lng": m.Lng,
						"crs": m.CRS,
					},
				},
				"source": "journeyin:monitor",
			})

			d.Stops = []domain.Stop{
				{
					ID:       stopID,
					Sequence: 1,
					Kind:     "poi",
					Title:    m.PlaceName,
					Location: locJSON,
				},
			}
		}
		days = append(days, d)
	}

	tripID := newID("trip")
	tripTitle := fmt.Sprintf("%s · 推荐时机游玩", m.PlaceName)
	tripDoc := domain.Trip{
		SchemaVersion: 1,
		ID:            tripID,
		Title:         tripTitle,
		Status:        "draft",
		Timezone:      "Asia/Shanghai",
		DateRange: domain.DateRange{
			Start: windowStart,
			End:   windowEnd,
		},
		DescriptionMarkdown: fmt.Sprintf("本行程由【旅行雷达】智能推荐生成：\n- 目标景点：%s\n- 推荐出行窗口：%s 至 %s", m.PlaceName, windowStart, windowEnd),
		Map: domain.MapConfig{
			PreferredProvider: "amap",
			DefaultMode:       "driving",
		},
		Days: days,
	}

	encoded, err := json.Marshal(tripDoc)
	if err != nil {
		return "", fmt.Errorf("encode trip: %w", err)
	}

	createdTripID, err := creator(ctx, encoded, "monitor:convert")
	if err != nil {
		return "", fmt.Errorf("create trip from monitor: %w", err)
	}

	return createdTripID, nil
}

func newID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b))
}
