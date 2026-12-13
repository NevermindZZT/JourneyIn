package weather

import (
	"fmt"
	"math"
	"strings"
)

// 霞光指数是**实验性**派生指标：它用数值模式的格点分层云量近似
// "日落/日出方位附近有没有合适的云当幕布"，而不是真实观测。
// 因此界面必须明确标注实验性质，并且概率与质量分开呈现——
// 只给一个混合分数会让用户无法判断"是根本没霞，还是霞很淡"。
const glowExperimentalNote = "实验性指标：基于格点分层云量估算，非官方霞光预报，仅供参考"

// clampFraction 把数值限制在 [0,1] 区间。
func clampFraction(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// glowBandScore 把某一层云量映射到 0~100 的"对该层最有利程度"。
// idealLow..idealHigh 是该层最利于出霞的区间；区间外线性衰减。
func glowBandScore(value int, idealLow, idealHigh int) float64 {
	switch {
	case value >= idealLow && value <= idealHigh:
		return 100
	case value < idealLow:
		// 云太少：比例越接近理想的低端越好。
		if idealLow == 0 {
			return 100
		}
		return clampFraction((float64(value)/float64(idealLow))*0.9) * 100
	default:
		// 云太多：越过理想高端后快速衰减，满云时接近 0。
		span := 100 - idealHigh
		if span <= 0 {
			return 0
		}
		over := float64(value - idealHigh)
		return clampFraction(1-over/float64(span)) * 100
	}
}

// glowWindowHours 返回时间上与该时段有重叠的逐时点。
// 霞光发生在日落/日出前后约 40 分钟，只取整点会漏掉真正的关键时段，
// 因此按"与窗口有交集"而不是"整点落在窗口内"来筛选。
func glowWindowHours(hours []HourPoint, window string) []HourPoint {
	start, end, ok := splitWindow(window)
	if !ok {
		return nil
	}
	picked := make([]HourPoint, 0, 4)
	for _, point := range hours {
		if len(point.Time) < 16 {
			continue
		}
		clock := point.Time[11:16]
		hourEnd, endOK := addOneHour(clock)
		if !endOK {
			continue
		}
		// 时段跨越零点时（极昼/极夜边缘），两侧都可能成立，做一次简单归一。
		if windowOverlaps(clock, hourEnd, start, end) {
			picked = append(picked, point)
		}
	}
	return picked
}

// splitWindow 解析 "HH:MM-HH:MM" 形式的时段。
func splitWindow(window string) (string, string, bool) {
	parts := strings.Split(strings.TrimSpace(window), "-")
	if len(parts) != 2 {
		return "", "", false
	}
	start, end := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	if !validClock(start) || !validClock(end) {
		return "", "", false
	}
	return start, end, true
}

func validClock(value string) bool {
	if len(value) != 5 || value[2] != ':' {
		return false
	}
	for i, ch := range value {
		if i == 2 {
			continue
		}
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

// addOneHour 返回 "HH:MM" 加一小时后的同格式字符串。
func addOneHour(clock string) (string, bool) {
	if !validClock(clock) {
		return "", false
	}
	hour := int(clock[0]-'0')*10 + int(clock[1]-'0')
	minute := (int(clock[3]-'0')*10 + int(clock[4]-'0')) % 60
	hour = (hour + 1) % 24
	return fmt.Sprintf("%02d:%02d", hour, minute), true
}

// windowOverlaps 判断 [hStart,hEnd) 与 [wStart,wEnd) 是否相交（按当日分钟数）。
func windowOverlaps(hStart, hEnd, wStart, wEnd string) bool {
	hs, he := clockMinutes(hStart), clockMinutes(hEnd)
	ws, we := clockMinutes(wStart), clockMinutes(wEnd)
	if hs < 0 || he < 0 || ws < 0 || we < 0 {
		return false
	}
	if he <= hs { // 跨零点的小时区间
		he += 24 * 60
	}
	if we <= ws { // 跨零点的窗口
		we += 24 * 60
	}
	// 把小时区间平移一个整日，覆盖"窗口跨零点而小时在上一天"的情况。
	return (hs < we && he > ws) || (hs+24*60 < we && he+24*60 > ws)
}

// clockMinutes 把 "HH:MM" 转为当日分钟数。
func clockMinutes(clock string) int {
	if !validClock(clock) {
		return -1
	}
	return (int(clock[0]-'0')*10+int(clock[1]-'0'))*60 + int(clock[3]-'0')*10 + int(clock[4]-'0')
}

// GlowIndex 计算朝霞或晚霞指数。
//
// 概率与质量分开输出：
//   - 概率回答"会不会红" —— 主要由中高云存在性、低云遮挡与降水决定；
//   - 质量回答"如果红了，够不够壮" —— 主要由幕布高度、AOD、能见度决定。
//
// 把两者合成一个分数会让用户无法区分"没霞"与"霞很淡"。
func GlowIndex(hours []HourPoint, day DayAstro, morning bool) IndexResult {
	kind := IndexGlowEvening
	label := "晚霞指数"
	window := day.GoldenEvening
	if morning {
		kind = IndexGlowMorning
		label = "朝霞指数"
		window = day.GoldenMorning
	}
	result := IndexResult{Kind: kind, Label: label, Date: day.Date, Factors: []IndexFactor{}, Note: glowExperimentalNote}

	if window == "" {
		result.Note = "该日期缺少" + map[bool]string{true: "黄金时刻（清晨）", false: "黄金时刻（傍晚）"}[morning] + "数据"
		return result
	}
	result.Window = window

	selected := glowWindowHours(hours, window)
	if len(selected) == 0 {
		result.Note = "该时段没有逐时云量数据"
		return result
	}

	lowValues := make([]*int, 0, len(selected))
	midValues := make([]*int, 0, len(selected))
	highValues := make([]*int, 0, len(selected))
	visValues := make([]*float64, 0, len(selected))
	aodValues := make([]*float64, 0, len(selected))
	precipValues := make([]*int, 0, len(selected))
	humidityValues := make([]*float64, 0, len(selected))
	for _, point := range selected {
		lowValues = append(lowValues, point.CloudCoverLow)
		midValues = append(midValues, point.CloudCoverMid)
		highValues = append(highValues, point.CloudCoverHigh)
		visValues = append(visValues, point.VisibilityKm)
		aodValues = append(aodValues, point.AOD)
		precipValues = append(precipValues, point.PrecipProbPct)
		humidityValues = append(humidityValues, point.HumidityPercent)
	}

	mid, midCount := meanInt(midValues)
	high, highCount := meanInt(highValues)
	low, lowCount := meanInt(lowValues)
	if midCount == 0 && highCount == 0 && lowCount == 0 {
		result.Note = "该时段没有分层云量数据"
		return result
	}

	// 幕布条件：中云 30~70% 最佳（提供被照亮的云层），高云 20~60% 增加质感。
	midScore := glowBandScore(int(roundTo(mid, 0)), 30, 70)
	highScore := glowBandScore(int(roundTo(high, 0)), 20, 60)
	// 低云是直接遮挡地平线的主角：超过 40% 基本报废。
	lowScore := 100.0
	switch {
	case low >= 60:
		lowScore = 5
	case low >= 40:
		lowScore = 35
	case low >= 25:
		lowScore = 70
	}

	probability := 0.45*midScore + 0.30*highScore + 0.25*lowScore

	// 低云同样硬性压制"能不能看见"：整层低云会把地平线完全挡住，
	// 此时无论中高云多理想，观察到霞光的概率都应接近 0。
	switch {
	case low >= 90:
		probability = math.Min(probability, 5)
	case low >= 70:
		probability = math.Min(probability, 20)
	case low >= 50:
		probability = math.Min(probability, 45)
	}

	result.Factors = append(result.Factors, IndexFactor{
		Key:    "cloud_mid",
		Label:  "中云幕布",
		Value:  fmt.Sprintf("%.0f%%", mid),
		Impact: bandImpact(midScore),
		Weight: 0.45,
	})
	result.Factors = append(result.Factors, IndexFactor{
		Key:    "cloud_high",
		Label:  "高云质感",
		Value:  fmt.Sprintf("%.0f%%", high),
		Impact: bandImpact(highScore),
		Weight: 0.30,
	})
	result.Factors = append(result.Factors, IndexFactor{
		Key:    "cloud_low",
		Label:  "低云遮挡",
		Value:  fmt.Sprintf("%.0f%%", low),
		Impact: bandImpact(lowScore),
		Weight: 0.25,
	})

	quality := 60.0
	if aod, count := meanFloat(aodValues); count > 0 {
		impact := 0
		switch {
		case aod >= 0.1 && aod <= 0.35:
			quality += 22 // 干净空气出高饱和的红橙
			impact = 2
		case aod < 0.1:
			quality += 10 // 极干净但偏冷，缺少暖色调
			impact = 1
		case aod <= 0.6:
			quality -= 5
			impact = -1
		default:
			quality -= 22 // 沙尘/霾会压成灰褐
			impact = -2
		}
		probability -= aodOverPenalty(aod)
		result.Factors = append(result.Factors, IndexFactor{
			Key:    "aod",
			Label:  "气溶胶 AOD",
			Value:  fmt.Sprintf("%.2f", aod),
			Impact: impact,
			Weight: 0.20,
		})
	}

	if vis, count := meanFloat(visValues); count > 0 {
		impact := 0
		switch {
		case vis >= 25:
			quality += 12
			impact = 2
		case vis >= 15:
			quality += 6
			impact = 1
		case vis < 5:
			quality -= 20
			probability -= 15
			impact = -2
		case vis < 10:
			quality -= 10
			probability -= 8
			impact = -1
		}
		result.Factors = append(result.Factors, IndexFactor{
			Key:    "visibility",
			Label:  "能见度",
			Value:  fmt.Sprintf("%.0f km", vis),
			Impact: impact,
			Weight: 0.12,
		})
	}

	if precip, count := meanInt(precipValues); count > 0 && precip >= 30 {
		probability -= precip * 0.4
		result.Factors = append(result.Factors, IndexFactor{
			Key:    "precipitation",
			Label:  "降水概率",
			Value:  fmt.Sprintf("%.0f%%", precip),
			Impact: -2,
			Weight: 0.20,
		})
	}

	if humidity, count := meanFloat(humidityValues); count > 0 && humidity >= 90 {
		quality -= 8
		result.Factors = append(result.Factors, IndexFactor{
			Key:    "humidity",
			Label:  "相对湿度",
			Value:  fmt.Sprintf("%.0f%%", humidity),
			Impact: -1,
			Weight: 0.08,
		})
	}

	quality += probability*0.25 - 15
	if day.MoonIllumination > 0.8 && !morning {
		// 满月对晚霞的色彩饱和度有轻微压制，但远不及云量重要。
		quality -= 4
	}

	// 低云是硬性遮挡项：它挡在观察者与地平线之间，再好的幕布也看不见。
	// 因此超过阈值时必须直接封顶，而不是只做线性扣分——否则"低云 85% +
	// 中云 50%"这类彻底遮挡的情形会被算成极佳。
	switch {
	case low >= 60:
		quality = math.Min(quality, 12)
	case low >= 40:
		quality = math.Min(quality, 38)
	case low >= 25:
		quality = math.Min(quality, 68)
	}

	probabilityScore := clampScore(probability)
	result.Probability = &probabilityScore
	result.Score = clampScore(quality)
	result.Level = indexLevel(result.Score)
	result.Available = true
	// 摘要只描述云形，概率由独立的 Probability 字段承载并由 UI 单独渲染，
	// 避免同一信息在摘要与界面里各说一遍。
	result.Summary = fmt.Sprintf("中云 %.0f%% · 高云 %.0f%% · 低云 %.0f%%", mid, high, low)
	return result
}

// aodOverPenalty 把过高 AOD 折算成对"会不会红"的概率折损。
func aodOverPenalty(aod float64) float64 {
	switch {
	case aod <= 0.35:
		return 0
	case aod <= 0.6:
		return 8
	default:
		return 22
	}
}

// bandImpact 把 0~100 的适宜度映射为 -2..+2 的影响等级。
func bandImpact(score float64) int {
	switch {
	case score >= 80:
		return 2
	case score >= 60:
		return 1
	case score >= 40:
		return 0
	case score >= 20:
		return -1
	default:
		return -2
	}
}
