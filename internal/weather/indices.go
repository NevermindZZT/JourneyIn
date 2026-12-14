package weather

import (
	"fmt"
	"math"

	"journeyin/internal/astronomy"
)

// IndexFactor 是指数中的一个可解释因子：用户必须能看到"为什么"。
type IndexFactor struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	Value  string  `json:"value"`
	Impact int     `json:"impact"` // -2 强负面 / -1 负面 / 0 中性 / +1 正面 / +2 强正面
	Weight float64 `json:"weight"`
}

// IndexKind 标识派生指数类型。
type IndexKind string

const (
	IndexStargazing  IndexKind = "stargazing"
	IndexGlowEvening IndexKind = "glow_evening"
	IndexGlowMorning IndexKind = "glow_morning"
	IndexCloudSea    IndexKind = "cloud_sea"
)

// IndexResult 是一个派生指数结果。
type IndexResult struct {
	Kind  IndexKind `json:"kind"`
	Label string    `json:"label"`
	// Date 是该指数所属的本地日期。
	// 多日预报下同一天会有多个同类指数，前端必须按日期筛选而不是按顺序。
	Date      string        `json:"date,omitempty"`
	Score     int           `json:"score"` // 0-100
	Level     string        `json:"level"`
	Window    string        `json:"window,omitempty"`
	Summary   string        `json:"summary,omitempty"`
	Factors   []IndexFactor `json:"factors"`
	Available bool          `json:"available"`
	Note      string        `json:"note,omitempty"`
	// Probability 仅霞光指数使用：回答"会不会出现霞"，
	// 与 Score（出现了能有多壮）分开呈现，避免用户误解。
	Probability *int `json:"probability,omitempty"`
}

// indexLevel 把 0-100 分数映射为中文等级。
func indexLevel(score int) string {
	switch {
	case score >= 80:
		return "极佳"
	case score >= 65:
		return "良好"
	case score >= 45:
		return "一般"
	case score >= 25:
		return "较差"
	default:
		return "不宜"
	}
}

func clampScore(v float64) int {
	return int(math.Round(math.Max(0, math.Min(100, v))))
}

// meanInt 计算指针切片中非 nil 值的均值。
func meanInt(values []*int) (float64, int) {
	sum, count := 0.0, 0
	for _, v := range values {
		if v != nil {
			sum += float64(*v)
			count++
		}
	}
	if count == 0 {
		return 0, 0
	}
	return sum / float64(count), count
}

// meanFloat 计算指针切片中非 nil 值的均值。
func meanFloat(values []*float64) (float64, int) {
	sum, count := 0.0, 0
	for _, v := range values {
		if v != nil {
			sum += *v
			count++
		}
	}
	if count == 0 {
		return 0, 0
	}
	return sum / float64(count), count
}

// nightHours 返回落在当夜天文暗黑时段内的逐时点。
// 时段跨越零点，故落在 [dusk, 24:00) 或 [00:00, dawn) 的整点均计入。
func nightHours(hours []HourPoint, day DayAstro) []HourPoint {
	if day.AstroDusk == "" || day.AstroDawn == "" {
		return nil
	}
	var picked []HourPoint
	for _, point := range hours {
		clock := point.Time
		if len(clock) < 16 {
			continue
		}
		// 夜间时段跨越零点：取 HH:MM，落在 [dusk, 24:00) 或 [00:00, dawn) 均算夜间。
		hm := clock[11:16]
		if hm >= day.AstroDusk || hm < day.AstroDawn {
			picked = append(picked, point)
		}
	}
	return picked
}

// StargazingIndex 基于夜间分层云量、大气通透度与月光干扰给出观星指数。
//
// 权重依据：低云是最强的星星遮挡物，权重最高；中云次之；高云（卷云）
// 对观星影响最小但对霞光影响最大，故此处权重较低。
func StargazingIndex(hours []HourPoint, day DayAstro) IndexResult {
	result := IndexResult{
		Kind:    IndexStargazing,
		Label:   "观星指数",
		Date:    day.Date,
		Factors: []IndexFactor{},
	}

	night := nightHours(hours, day)
	if len(night) == 0 {
		result.Note = "夜间逐时数据不足"
		return result
	}

	lowValues := make([]*int, 0, len(night))
	midValues := make([]*int, 0, len(night))
	highValues := make([]*int, 0, len(night))
	visValues := make([]*float64, 0, len(night))
	aodValues := make([]*float64, 0, len(night))
	precipValues := make([]*int, 0, len(night))
	for _, point := range night {
		lowValues = append(lowValues, point.CloudCoverLow)
		midValues = append(midValues, point.CloudCoverMid)
		highValues = append(highValues, point.CloudCoverHigh)
		visValues = append(visValues, point.VisibilityKm)
		aodValues = append(aodValues, point.AOD)
		precipValues = append(precipValues, point.PrecipProbPct)
	}

	low, lowCount := meanInt(lowValues)
	mid, midCount := meanInt(midValues)
	high, highCount := meanInt(highValues)
	visibility, visCount := meanFloat(visValues)
	aod, aodCount := meanFloat(aodValues)
	precip, precipCount := meanInt(precipValues)

	if lowCount == 0 && midCount == 0 && highCount == 0 {
		result.Note = "夜间云量数据缺失"
		return result
	}

	// 云量扣分：低云 0.55、中云 0.28、高云 0.12。
	cloudPenalty := low*0.55 + mid*0.28 + high*0.12
	score := 100.0 - cloudPenalty

	result.Factors = append(result.Factors, IndexFactor{
		Key:    "cloud_low",
		Label:  "夜间低云",
		Value:  fmt.Sprintf("%.0f%%", low),
		Impact: cloudImpact(low),
		Weight: 0.55,
	})
	result.Factors = append(result.Factors, IndexFactor{
		Key:    "cloud_mid",
		Label:  "夜间中云",
		Value:  fmt.Sprintf("%.0f%%", mid),
		Impact: cloudImpact(mid),
		Weight: 0.28,
	})
	result.Factors = append(result.Factors, IndexFactor{
		Key:    "cloud_high",
		Label:  "夜间高云",
		Value:  fmt.Sprintf("%.0f%%", high),
		Impact: cloudImpact(high) / 2,
		Weight: 0.12,
	})

	if visCount > 0 {
		impact := 0
		switch {
		case visibility >= 25:
			score += 4
			impact = 2
		case visibility >= 15:
			score += 2
			impact = 1
		case visibility < 5:
			score -= 15
			impact = -2
		case visibility < 10:
			score -= 7
			impact = -1
		}
		result.Factors = append(result.Factors, IndexFactor{
			Key:    "visibility",
			Label:  "能见度",
			Value:  fmt.Sprintf("%.0f km", visibility),
			Impact: impact,
			Weight: 0.10,
		})
	}

	if aodCount > 0 {
		impact := 0
		switch {
		case aod <= 0.15:
			score += 4
			impact = 2
		case aod <= 0.35:
			score += 2
			impact = 1
		case aod > 0.7:
			score -= 18
			impact = -2
		case aod > 0.5:
			score -= 9
			impact = -1
		}
		result.Factors = append(result.Factors, IndexFactor{
			Key:    "aod",
			Label:  "气溶胶 AOD",
			Value:  fmt.Sprintf("%.2f", aod),
			Impact: impact,
			Weight: 0.15,
		})
	}

	// 月光干扰：照亮比例高且月亮在夜空中悬着时影响显著。
	moonPenalty := day.MoonIllumination * 35
	if day.MoonIllumination < 0.15 {
		moonPenalty = day.MoonIllumination * 10 // 新月期几乎无干扰
	}
	score -= moonPenalty
	moonImpact := 0
	switch {
	case day.MoonIllumination < 0.15:
		moonImpact = 2
	case day.MoonIllumination < 0.4:
		moonImpact = 1
	case day.MoonIllumination < 0.75:
		moonImpact = 0
	default:
		moonImpact = -2
	}
	result.Factors = append(result.Factors, IndexFactor{
		Key:    "moon",
		Label:  "月相干扰",
		Value:  fmt.Sprintf("%s %.0f%%", day.MoonPhaseName, day.MoonIllumination*100),
		Impact: moonImpact,
		Weight: 0.20,
	})

	if precipCount > 0 && precip >= 40 {
		score -= precip * 0.35
		result.Factors = append(result.Factors, IndexFactor{
			Key:    "precip",
			Label:  "夜间降水概率",
			Value:  fmt.Sprintf("%.0f%%", precip),
			Impact: -2,
			Weight: 0.20,
		})
	}

	if day.GalacticHours > 0 {
		impact := 0
		if day.GalacticHours >= 3 {
			impact = 2
			score += 3
		} else if day.GalacticHours >= 1.5 {
			impact = 1
			score += 1
		}
		result.Factors = append(result.Factors, IndexFactor{
			Key:    "galactic",
			Label:  "银河核心可见",
			Value:  fmt.Sprintf("%.1f 小时", day.GalacticHours),
			Impact: impact,
			Weight: 0.10,
		})
	}

	result.Score = clampScore(score)
	result.Level = indexLevel(result.Score)
	result.Available = true
	result.Summary = fmt.Sprintf("夜间低云 %.0f%% · 中云 %.0f%% · 月相 %s", low, mid, day.MoonPhaseName)
	if day.AstroDusk != "" && day.AstroDawn != "" {
		result.Window = day.AstroDusk + "-" + day.AstroDawn
	}
	return result
}

// cloudImpact 把云量百分比映射为影响等级。
func cloudImpact(percent float64) int {
	switch {
	case percent <= 10:
		return 2
	case percent <= 30:
		return 1
	case percent <= 55:
		return 0
	case percent <= 80:
		return -1
	default:
		return -2
	}
}

// SkySummary 返回逐时云量剖面的中性文字描述。
func SkySummary(point HourPoint) string {
	low, mid, high := 0, 0, 0
	if point.CloudCoverLow != nil {
		low = *point.CloudCoverLow
	}
	if point.CloudCoverMid != nil {
		mid = *point.CloudCoverMid
	}
	if point.CloudCoverHigh != nil {
		high = *point.CloudCoverHigh
	}
	var parts []string
	if low <= 20 {
		parts = append(parts, "低云通透")
	} else if low >= 60 {
		parts = append(parts, "低云遮挡")
	}
	if mid >= 30 && mid <= 70 {
		parts = append(parts, "中云层次")
	}
	if high >= 20 {
		parts = append(parts, "高云质感")
	}
	if len(parts) == 0 {
		return "云层平稳"
	}
	return joinParts(parts)
}

func joinParts(parts []string) string {
	out := ""
	for i, part := range parts {
		if i > 0 {
			out += " · "
		}
		out += part
	}
	return out
}

// toAstronomyGeo 在 weather 与 astronomy 两个包之间转换坐标类型。
func toAstronomyGeo(point GeoPoint) (astronomy.GeoPoint, error) {
	if err := ValidatePoint(point); err != nil {
		return astronomy.GeoPoint{}, err
	}
	lat, lng := NormalizeToWGS84(point)
	return astronomy.GeoPoint{Lat: lat, Lng: lng}, nil
}
