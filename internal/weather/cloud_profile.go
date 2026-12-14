package weather

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

// cloudProfileLevels 是垂直剖面采用的气压层（由低到高）。
// 选层依据：0–6 km 覆盖低云与中云，同时避免把响应体撑到不可控——
// 实测 10 层 × 72 小时约 14 KiB，配合既有逐时字段仍在 60 KiB 以内。
var cloudProfileLevels = []int{1000, 975, 950, 925, 900, 850, 800, 700, 600, 500}

// cloudLayerThresholdPct 是判定"该层有云"的云量阈值。
// 取 40% 而非 50%：模式的分层云量偏保守，40% 已经对应肉眼可见的云块。
const cloudLayerThresholdPct = 40

// CloudColumn 是某一小时的垂直云量剖面。
// AltitudeM 与 CoverPct 严格按 CloudProfile.LevelsHPa 的顺序对齐，
// 任一层缺测时对应位置为 nil，绝不填 0 冒充"晴空"。
type CloudColumn struct {
	Time       string     `json:"time"`
	AltitudeM  []*float64 `json:"altitude_m,omitempty"`
	CoverPct   []*int     `json:"cover_pct,omitempty"`
	CloudBaseM *float64   `json:"cloud_base_m,omitempty"`
	CloudTopM  *float64   `json:"cloud_top_m,omitempty"`
	BLHM       *float64   `json:"blh_m,omitempty"`
	InversionM *float64   `json:"inversion_m,omitempty"`
}

// CloudProfile 是逐小时云层高度剖面，供前端绘制"高度 × 时间"云图。
type CloudProfile struct {
	LevelsHPa []float64     `json:"levels_hpa"`
	Hours     []CloudColumn `json:"hours"`
	Source    string        `json:"source,omitempty"`
}

// levelSeriesKey 拼出 Open-Meteo 的分层字段名，例如 cloud_cover_850hPa。
func levelSeriesKey(family string, hPa int) string {
	return fmt.Sprintf("%s_%dhPa", family, hPa)
}

// buildCloudProfile 把 Open-Meteo 的分层序列组装成逐时剖面。
// series 以原始字段名为键，允许整层缺失（例如 ECMWF 不提供 950hPa）。
func buildCloudProfile(times []string, series map[string][]*float64, blh []*float64, source string) *CloudProfile {
	profile := &CloudProfile{Source: source, Hours: make([]CloudColumn, 0, len(times))}
	for _, hPa := range cloudProfileLevels {
		profile.LevelsHPa = append(profile.LevelsHPa, float64(hPa))
	}

	for i, stamp := range times {
		column := CloudColumn{
			Time:      stamp,
			AltitudeM: make([]*float64, len(cloudProfileLevels)),
			CoverPct:  make([]*int, len(cloudProfileLevels)),
		}
		temperatures := make([]*float64, len(cloudProfileLevels))
		for j, hPa := range cloudProfileLevels {
			column.AltitudeM[j] = roundedAltitude(seriesAt(series, levelSeriesKey("geopotential_height", hPa), i))
			if raw := seriesAt(series, levelSeriesKey("cloud_cover", hPa), i); raw != nil {
				column.CoverPct[j] = intPtr(int(math.Round(*raw)))
			}
			temperatures[j] = seriesAt(series, levelSeriesKey("temperature", hPa), i)
		}
		column.CloudBaseM, column.CloudTopM = estimateCloudLayer(column.AltitudeM, column.CoverPct)
		if i < len(blh) && blh[i] != nil {
			value := roundTo(*blh[i], 0)
			column.BLHM = &value
		}
		column.InversionM = estimateInversionTop(column.AltitudeM, temperatures)
		profile.Hours = append(profile.Hours, column)
	}
	return profile
}

// roundedAltitude 把位势高度取整到米。
// 原始值是 387.23 这类小数，取整既省响应体也符合"高度精确到米"的阅读习惯。
func roundedAltitude(value *float64) *float64 {
	if value == nil {
		return nil
	}
	rounded := roundTo(*value, 0)
	return &rounded
}

// seriesAt 安全取序列第 i 个值；缺测或越界返回 nil。
func seriesAt(series map[string][]*float64, key string, i int) *float64 {
	values, ok := series[key]
	if !ok || i < 0 || i >= len(values) {
		return nil
	}
	return values[i]
}

// estimateCloudLayer 从分层云量估计云底与云顶高度（米）。
// 顶点取"最高一层达到阈值的层"再向外扩半层间距，避免 25hPa 粗分层
// 把云顶画成台阶；底点同理向下扩半层。没有任何一层达标时返回 nil。
func estimateCloudLayer(altitude []*float64, cover []*int) (*float64, *float64) {
	baseIndex, topIndex := -1, -1
	for i := range cover {
		if cover[i] == nil || altitude[i] == nil {
			continue
		}
		if *cover[i] < cloudLayerThresholdPct {
			continue
		}
		if baseIndex < 0 {
			baseIndex = i
		}
		topIndex = i
	}
	if baseIndex < 0 {
		return nil, nil
	}

	base := *altitude[baseIndex]
	if baseIndex > 0 && altitude[baseIndex-1] != nil {
		base -= (*altitude[baseIndex] - *altitude[baseIndex-1]) / 2
	}
	top := *altitude[topIndex]
	if topIndex+1 < len(altitude) && altitude[topIndex+1] != nil {
		top += (*altitude[topIndex+1] - *altitude[topIndex]) / 2
	}
	base = math.Max(0, roundTo(base, 0))
	top = roundTo(top, 0)
	return &base, &top
}

// estimateInversionTop 找到最低的一层逆温，返回其顶部高度（米）。
// 判据是相邻两层温度回升 ≥1.0℃：0.5℃ 级别的波动在插值分层里太常见，
// 拿来当逆温会让"被困在低层的云"这个结论变得不可信。
func estimateInversionTop(altitude, temperature []*float64) *float64 {
	for i := 0; i+1 < len(altitude) && i+1 < len(temperature); i++ {
		if altitude[i] == nil || altitude[i+1] == nil || temperature[i] == nil || temperature[i+1] == nil {
			continue
		}
		if *temperature[i+1]-*temperature[i] >= 1.0 {
			value := roundTo(*altitude[i+1], 0)
			return &value
		}
	}
	return nil
}

// cloudSeaNote 是云海指数在界面上的固定免责说明。
const cloudSeaNote = "实验性指标：依据数值预报的分层云量与地形高程推算，未做实拍回归标定，请作为出行参考而非承诺。"

// prefersCloudSeaHour 判断候选小时是否更适合代表整个窗口。
// 质量相同时优先选真正测到云层的时段：否则"窗口里最先出现的晴空小时"
// 会顶掉后面真正的云海窗口，摘要就会自相矛盾地写成"无明显云层"。
func prefersCloudSeaHour(candidate, current cloudSeaHour) bool {
	if current.quality < 0 {
		return true
	}
	if candidate.quality != current.quality {
		return candidate.quality > current.quality
	}
	return current.topM == nil && candidate.topM != nil
}

// cloudSeaHour 是单个小时的云海评估中间结果。
type cloudSeaHour struct {
	clock   string
	prob    int
	quality int
	topM    *float64
	baseM   *float64
	deckPct float64
	skyPct  float64
}

// cloudSeaColumns 挑出属于"当夜到次日清晨"的逐时剖面。
// 云海高发时段是日出前后，只取天文夜会漏掉最关键的清晨窗口。
func cloudSeaColumns(columns []CloudColumn, day DayAstro, next *DayAstro) ([]CloudColumn, string, bool) {
	start, end := cloudSeaWindowBounds(day, next)
	nextDate := nextDateString(day.Date)
	picked := make([]CloudColumn, 0, 16)
	hasMorning := false
	for _, column := range columns {
		if len(column.Time) < 16 {
			continue
		}
		date := column.Time[:10]
		clock := column.Time[11:16]
		switch {
		case date == day.Date && clock >= start:
			picked = append(picked, column)
		case nextDate != "" && date == nextDate && clock < end:
			picked = append(picked, column)
			hasMorning = true
		}
	}
	partial := nextDate != "" && !hasMorning
	return picked, start + "-" + end, partial
}

// cloudSeaWindowBounds 返回云海评估窗口的起止时钟（本地时间）。
func cloudSeaWindowBounds(day DayAstro, next *DayAstro) (string, string) {
	start := day.AstroDusk
	if start == "" {
		start = day.Sunset
	}
	if start == "" {
		start = "18:00"
	}
	dawn := ""
	if next != nil {
		dawn = next.Sunrise
	}
	if dawn == "" {
		dawn = day.Sunrise
	}
	end := "08:00"
	if dawn != "" {
		if extended := addClockHours(dawn, 2); extended != "" {
			end = extended
		}
	}
	return start, end
}

// addClockHours 把 "HH:MM" 平移若干小时，结果夹在 00:00–23:59。
func addClockHours(clock string, hours int) string {
	minutes, ok := parseClock(clock)
	if !ok {
		return ""
	}
	minutes += hours * 60
	if minutes < 0 {
		minutes = 0
	}
	if minutes > 23*60+59 {
		minutes = 23*60 + 59
	}
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// parseClock 解析 "HH:MM" 为当日分钟数。
func parseClock(clock string) (int, bool) {
	if len(clock) < 5 {
		return 0, false
	}
	hour, errHour := strconv.Atoi(clock[0:2])
	minute, errMinute := strconv.Atoi(clock[3:5])
	if errHour != nil || errMinute != nil {
		return 0, false
	}
	return hour*60 + minute, true
}

// nextDateString 返回 date 的次日（YYYY-MM-DD）；解析失败返回空串。
func nextDateString(date string) string {
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return ""
	}
	return parsed.AddDate(0, 0, 1).Format("2006-01-02")
}

// CloudSeaIndex 评估"能不能看到云海"。
//
// 口径分两层，避免把两件不同的事混成一个分数：
//   - Probability 回答"气象上会不会出现云层低于观测点且成片"，与地形无关；
//   - Score 回答"你所在的位置是否真能俯瞰到、天空是否干净"，此时地形落差与视野开阔度参与打分。
//
// 强制约束：窗口取日落到次日日出后 2 小时，全部因子以下发到界面的清单呈现，
// 不接受黑盒分数（见 AGENTS.md §6「派生指数必须可解释」）。
func CloudSeaIndex(day DayAstro, next *DayAstro, columns []CloudColumn, siteElevation *float64, terrain *TerrainProfile) IndexResult {
	result := IndexResult{Kind: IndexCloudSea, Label: "云海条件", Date: day.Date, Factors: []IndexFactor{}, Note: cloudSeaNote}
	if siteElevation == nil {
		result.Note = "缺少观测点海拔，无法判断是否处在云层之上"
		return result
	}
	picked, window, partial := cloudSeaColumns(columns, day, next)
	if len(picked) == 0 {
		result.Note = "云海窗口内没有逐时分层云量，暂不判断"
		return result
	}
	result.Window = window

	site := *siteElevation
	relief, openness := 0.0, 0.5
	hasTerrain := terrain != nil
	if hasTerrain {
		relief = terrain.ReliefM
		openness = terrain.OpennessRatio
	}

	best := cloudSeaHour{quality: -1}
	peakProbability := 0
	measured := 0
	for _, column := range picked {
		hour := evaluateCloudSeaHour(column, site, relief, openness)
		if hour.prob > peakProbability {
			peakProbability = hour.prob
		}
		if prefersCloudSeaHour(hour, best) {
			best = hour
		}
		if hour.topM != nil {
			measured++
		}
	}
	if measured == 0 {
		result.Note = "云海窗口内各高度均无成片云，无云海条件"
		result.Available = true
		result.Score = 0
		result.Level = indexLevel(0)
		result.Probability = intPtr(0)
		result.Summary = "各高度均无成片云"
		result.Factors = append(result.Factors, IndexFactor{
			Key: "cloud_top", Label: "分层云顶", Value: "无成片云", Impact: -2, Weight: 0.35,
		})
		return result
	}

	// 所有云层因子都取自同一个代表小时，避免"高度来自 A 小时、成片度取全天均值"
	// 这类自相矛盾的呈现；出现概率仍取窗口内峰值。
	deckMean := best.deckPct
	skyMean := best.skyPct

	// 云层高度因子：观测点在云顶之上多少。
	cloudTopImpact := 0
	cloudTopValue := "无成片云"
	if best.topM != nil {
		drop := site - *best.topM
		cloudTopValue = fmt.Sprintf("云顶 %.0f m · 观测点 %.0f m", *best.topM, site)
		switch {
		case drop >= 1200:
			cloudTopImpact = 2
		case drop >= 200:
			cloudTopImpact = 1
		case drop >= -30:
			cloudTopImpact = 0
		default:
			cloudTopImpact = -2
		}
	}
	result.Factors = append(result.Factors, IndexFactor{
		Key: "cloud_top", Label: "分层云顶", Value: cloudTopValue, Impact: cloudTopImpact, Weight: 0.32,
	})

	deckImpact := 0
	switch {
	case deckMean >= 75:
		deckImpact = 2
	case deckMean >= 55:
		deckImpact = 1
	case deckMean >= 35:
		deckImpact = 0
	default:
		deckImpact = -1
	}
	result.Factors = append(result.Factors, IndexFactor{
		Key: "deck", Label: "分层云量", Value: fmt.Sprintf("%.0f%%", deckMean), Impact: deckImpact, Weight: 0.20,
	})

	skyImpact := 0
	switch {
	case skyMean <= 15:
		skyImpact = 2
	case skyMean <= 40:
		skyImpact = 1
	case skyMean <= 65:
		skyImpact = -1
	default:
		skyImpact = -2
	}
	result.Factors = append(result.Factors, IndexFactor{
		Key: "sky_above", Label: "云上天空", Value: fmt.Sprintf("中高云 %.0f%%", skyMean), Impact: skyImpact, Weight: 0.18,
	})

	terrainImpact := 0
	terrainValue := "地形数据不可用"
	if hasTerrain {
		terrainValue = fmt.Sprintf("谷底 %.0f m · 落差 %.0f m", terrain.LowestM, relief)
		switch {
		case relief >= 800:
			terrainImpact = 2
		case relief >= 300:
			terrainImpact = 1
		case relief >= 100:
			terrainImpact = 0
		default:
			terrainImpact = -2
		}
	}
	result.Factors = append(result.Factors, IndexFactor{
		Key: "terrain", Label: "地形落差", Value: terrainValue, Impact: terrainImpact, Weight: 0.22,
	})

	if hasTerrain {
		openImpact := 0
		switch {
		case openness >= 0.75:
			openImpact = 1
		case openness >= 0.5:
			openImpact = 0
		default:
			openImpact = -1
		}
		result.Factors = append(result.Factors, IndexFactor{
			Key: "openness", Label: "视野开阔度", Value: fmt.Sprintf("%.0f%%", openness*100), Impact: openImpact, Weight: 0.08,
		})
	}

	result.Probability = intPtr(clampScore(float64(peakProbability)))
	result.Score = clampScore(float64(best.quality))
	result.Level = indexLevel(result.Score)
	result.Available = true

	switch {
	case best.topM == nil:
		result.Summary = "无明显云层"
	case result.Score >= 65:
		result.Summary = fmt.Sprintf("云顶 %.0f m 低于观测点，具备俯瞰条件", *best.topM)
	case best.topM != nil && *best.topM >= site-30:
		result.Summary = fmt.Sprintf("云顶 %.0f m 高于观测点，处在云中或云下", *best.topM)
	case !hasTerrain:
		result.Summary = "云层条件具备，但地形数据缺失"
	default:
		result.Summary = fmt.Sprintf("云顶 %.0f m，落差不足以形成云海视野", *best.topM)
	}
	if partial {
		result.Note = cloudSeaNote + " 次日清晨数据超出当前预报范围，仅评估当夜部分。"
	}
	return result
}

// evaluateCloudSeaHour 评估单个小时的云海概率与观赏质量。
func evaluateCloudSeaHour(column CloudColumn, site, relief, openness float64) cloudSeaHour {
	out := cloudSeaHour{clock: columnClock(column), topM: column.CloudTopM, baseM: column.CloudBaseM}
	top := column.CloudTopM
	if top == nil {
		out.prob = 4
		return out
	}
	for j := range column.CoverPct {
		if column.CoverPct[j] == nil || column.AltitudeM[j] == nil {
			continue
		}
		altitude := *column.AltitudeM[j]
		cover := float64(*column.CoverPct[j])
		if altitude <= *top+1 && cover > out.deckPct {
			out.deckPct = cover
		}
		if altitude > *top+150 && cover > out.skyPct {
			out.skyPct = cover
		}
	}

	// 云顶高于（或贴近）观测点：人处在云里或云下，看到的是阴天而不是云海。
	if *top >= site-30 {
		out.prob = 6
		out.quality = 0
		return out
	}

	probability := 55.0 + (out.deckPct-60)*0.45 - out.skyPct*0.20
	out.prob = clampScore(probability)

	drop := site - *top
	quality := 0.0
	switch {
	case drop < 150:
		quality = 30
	case drop <= 1200:
		quality = 55
	case drop <= 2500:
		quality = 45
	default:
		quality = 25
	}
	if out.deckPct >= 70 {
		quality += 8
	} else if out.deckPct < 35 {
		quality -= 15
	}
	switch {
	case out.skyPct <= 15:
		quality += 18
	case out.skyPct <= 40:
		quality += 5
	case out.skyPct > 65:
		quality -= 20
	}
	switch {
	case relief >= 800:
		quality += 12
	case relief >= 300:
		quality += 8
	case relief >= 100:
		quality += 2
	default:
		quality -= 22
	}
	quality += (openness - 0.5) * 16
	out.quality = clampScore(quality)
	return out
}

// columnClock 取剖面的本地时钟（HH:MM）。
func columnClock(column CloudColumn) string {
	if len(column.Time) < 16 {
		return ""
	}
	return column.Time[11:16]
}
