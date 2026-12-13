package weather

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// TestDetailClampsDaysAtWindowEdge 保证在预报窗口末尾查询时收缩天数而不是整体拒绝。
// 否则用户查"窗口最后一天"明明有数据，却拿到"超出预报窗口"。
func TestDetailClampsDaysAtWindowEdge(t *testing.T) {
	provider := detailTestProvider(t, http.StatusOK, detailFixture())
	loc, _ := time.LoadLocation("Asia/Shanghai")
	// 取窗口最后一天（默认 3 天时窗口末端为 today+15，这里取 today+15 验证至少 1 天可用）。
	edge := time.Now().In(loc).AddDate(0, 0, maxDetailDays-1)
	detail, err := provider.WeatherDetail(context.Background(), DetailRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: edge.Format("2006-01-02"),
		Timezone:  "Asia/Shanghai",
		Days:      defaultDetailDays,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !detail.Available {
		t.Fatalf("edge date should still be available, reason=%q", detail.Reason)
	}
	if len(detail.Days) != 1 {
		t.Errorf("days at window edge = %d, want 1 (clamped)", len(detail.Days))
	}
	if len(detail.Indices) != 3 {
		t.Errorf("indices at window edge = %d, want 3", len(detail.Indices))
	}
}
