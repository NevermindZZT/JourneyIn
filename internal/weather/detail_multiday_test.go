package weather

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// TestDetailDefaultsToThreeDays 保证默认返回 3 天逐时：单日无法判断连续窗口，
// 这与主流天文/摄影 App 的逐时面板一致。
func TestDetailDefaultsToThreeDays(t *testing.T) {
	provider := detailTestProvider(t, http.StatusOK, detailFixture())
	detail, err := provider.WeatherDetail(context.Background(), DetailRequest{
		Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
		LocalDate: time.Now().UTC().Format("2006-01-02"),
		Timezone:  "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !detail.Available {
		t.Fatalf("expected available detail, reason=%q", detail.Reason)
	}
	if len(detail.Days) != defaultDetailDays {
		t.Fatalf("days = %d, want default %d", len(detail.Days), defaultDetailDays)
	}
	if defaultDetailDays < 3 {
		t.Errorf("defaultDetailDays = %d, want at least 3", defaultDetailDays)
	}
	// 每天都应独立产出三个指数，且带所属日期。
	wantIndices := defaultDetailDays * 3
	if len(detail.Indices) != wantIndices {
		t.Fatalf("indices = %d, want %d (3 per day)", len(detail.Indices), wantIndices)
	}
	perDate := make(map[string]int)
	for _, index := range detail.Indices {
		if index.Date == "" {
			t.Fatalf("index %q is missing its date; multi-day filtering depends on it", index.Kind)
		}
		perDate[index.Date]++
	}
	for _, day := range detail.Days {
		if perDate[day.Date] != 3 {
			t.Errorf("%s has %d indices, want 3", day.Date, perDate[day.Date])
		}
	}
	// 天数必须连续，否则日期切换会出现空洞。
	for i := 1; i < len(detail.Days); i++ {
		prev, err1 := time.Parse("2006-01-02", detail.Days[i-1].Date)
		cur, err2 := time.Parse("2006-01-02", detail.Days[i].Date)
		if err1 != nil || err2 != nil {
			t.Fatalf("unparseable day dates")
		}
		if cur.Sub(prev) != 24*time.Hour {
			t.Errorf("days are not contiguous: %s -> %s", detail.Days[i-1].Date, detail.Days[i].Date)
		}
	}
}

func TestDetailRespectsExplicitDays(t *testing.T) {
	provider := detailTestProvider(t, http.StatusOK, detailFixture())
	for _, days := range []int{1, 2, 5} {
		detail, err := provider.WeatherDetail(context.Background(), DetailRequest{
			Location:  GeoPoint{Lat: 30.2741, Lng: 120.1551, CRS: CRSWGS84},
			LocalDate: time.Now().UTC().Format("2006-01-02"),
			Timezone:  "Asia/Shanghai",
			Days:      days,
		})
		if err != nil {
			t.Fatalf("days=%d: unexpected error %v", days, err)
		}
		if len(detail.Days) != days {
			t.Errorf("days=%d: got %d day summaries", days, len(detail.Days))
		}
		if len(detail.Indices) != days*3 {
			t.Errorf("days=%d: got %d indices, want %d", days, len(detail.Indices), days*3)
		}
	}
}
