package weather

import "math"

// NightCloudProfile 是某一夜分层云量的聚合结果，供雷达评分与详情面板共用。
// 只统计天文暗黑时段内的整点，避免白天云量污染星空判断。
type NightCloudProfile struct {
	NightHours   int      `json:"night_hours"` // 参与统计的夜间整点数
	Low          float64  `json:"low"`
	Mid          float64  `json:"mid"`
	High         float64  `json:"high"`
	Total        float64  `json:"total"`
	VisibilityKm *float64 `json:"visibility_km,omitempty"`
	AOD          *float64 `json:"aod,omitempty"`
	PrecipProb   *float64 `json:"precip_prob,omitempty"`
	HasData      bool     `json:"has_data"`
}

// BuildNightCloudProfile 从逐时点与天文事件中提取天文暗黑时段的分层云量均值。
//
// 关键点：观星与霞光判断只能用夜间整点云量。若直接使用全天平均云量，
// 一个"白天多云、夜里万里无云"的夜晚会被错误否决。
func BuildNightCloudProfile(hours []HourPoint, day DayAstro) NightCloudProfile {
	night := nightHours(hours, day)
	profile := NightCloudProfile{NightHours: len(night)}
	if len(night) == 0 {
		return profile
	}

	lowValues := make([]*int, 0, len(night))
	midValues := make([]*int, 0, len(night))
	highValues := make([]*int, 0, len(night))
	totalValues := make([]*int, 0, len(night))
	visValues := make([]*float64, 0, len(night))
	aodValues := make([]*float64, 0, len(night))
	precipValues := make([]*int, 0, len(night))
	for _, point := range night {
		lowValues = append(lowValues, point.CloudCoverLow)
		midValues = append(midValues, point.CloudCoverMid)
		highValues = append(highValues, point.CloudCoverHigh)
		totalValues = append(totalValues, point.CloudCoverPct)
		visValues = append(visValues, point.VisibilityKm)
		aodValues = append(aodValues, point.AOD)
		precipValues = append(precipValues, point.PrecipProbPct)
	}

	low, lowCount := meanInt(lowValues)
	mid, midCount := meanInt(midValues)
	high, highCount := meanInt(highValues)
	total, totalCount := meanInt(totalValues)
	if lowCount == 0 && midCount == 0 && highCount == 0 && totalCount == 0 {
		return profile
	}

	profile.Low = roundTo(low, 1)
	profile.Mid = roundTo(mid, 1)
	profile.High = roundTo(high, 1)
	profile.Total = roundTo(total, 1)
	profile.HasData = true

	if visibility, count := meanFloat(visValues); count > 0 {
		v := roundTo(visibility, 1)
		profile.VisibilityKm = &v
	}
	if aod, count := meanFloat(aodValues); count > 0 {
		v := roundTo(aod, 2)
		profile.AOD = &v
	}
	if precip, count := meanInt(precipValues); count > 0 {
		v := roundTo(precip, 0)
		profile.PrecipProb = &v
	}
	return profile
}

// roundTo 四舍五入到指定小数位。
func roundTo(v float64, places int) float64 {
	factor := math.Pow(10, float64(places))
	return math.Round(v*factor) / factor
}
