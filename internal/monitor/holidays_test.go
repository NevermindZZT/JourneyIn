package monitor

import (
	"testing"
	"time"
)

func TestIsDayOff(t *testing.T) {
	// Normal weekend
	sat := time.Date(2026, 5, 16, 0, 0, 0, 0, time.UTC) // Saturday
	isOff, name := IsDayOff(sat, nil)
	if !isOff || name != "周末" {
		t.Fatalf("expected Saturday to be day off, got isOff=%v, name=%s", isOff, name)
	}

	// 端午节 (2026-06-19)
	duanwu := time.Date(2026, 6, 19, 0, 0, 0, 0, time.UTC)
	isOffDW, nameDW := IsDayOff(duanwu, nil)
	if !isOffDW || nameDW != "端午节" {
		t.Fatalf("expected 2026-06-19 to be 端午节, got isOff=%v, name=%s", isOffDW, nameDW)
	}

	// 调休补班 (2026-02-07 春节调休补班)
	workday := time.Date(2026, 2, 7, 0, 0, 0, 0, time.UTC)
	isOffWork, _ := IsDayOff(workday, nil)
	if isOffWork {
		t.Fatalf("expected 2026-02-07 compensation Saturday to be a workday")
	}
}

func TestFindCandidateWindows(t *testing.T) {
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)

	windows := FindCandidateWindows(start, end, 1, 2, 4, nil)
	if len(windows) == 0 {
		t.Fatalf("expected candidate travel windows in June, got none")
	}

	foundDuanwu := false
	for _, w := range windows {
		if w.HolidayName == "端午节" {
			foundDuanwu = true
			t.Logf("Found Duanwu window: %s ~ %s (%s, dur=%d, leave=%d)",
				w.StartDate.Format("2006-01-02"), w.EndDate.Format("2006-01-02"), w.Summary, w.DurationDays, w.LeaveDays)
			break
		}
	}
	if !foundDuanwu {
		t.Fatalf("expected to find 端午节 travel window in June 2026")
	}
}
func TestHolidayCalendarCovers2027(t *testing.T) {
	// 数据来源：国务院办公厅《关于 2027 年部分节假日安排的通知》。
	// 这些日期一旦写错，雷达会给出"免请假"的错误结论，因此逐条锁定。
	cases := []struct {
		date    string
		isOff   bool
		wantNam string
	}{
		{"2027-01-01", true, "元旦"},
		{"2027-01-03", true, "元旦"},
		{"2027-01-31", false, ""},  // 春节调休补班（周日）
		{"2027-02-05", true, "春节"}, // 除夕
		{"2027-02-13", true, "春节"},
		{"2027-02-14", false, ""}, // 春节调休补班（周日）
		{"2027-04-05", true, "清明节"},
		{"2027-05-05", true, "劳动节"},
		{"2027-05-08", false, ""}, // 劳动节调休补班（周六）
		{"2027-06-09", true, "端午节"},
		{"2027-09-15", true, "中秋节"},
		{"2027-09-26", false, ""}, // 国庆调休补班（周日）
		{"2027-10-07", true, "国庆节"},
		{"2027-10-09", false, ""}, // 国庆调休补班（周六）
	}
	for _, tc := range cases {
		day, err := time.Parse("2006-01-02", tc.date)
		if err != nil {
			t.Fatalf("parse %s: %v", tc.date, err)
		}
		isOff, name := IsDayOff(day, nil)
		if isOff != tc.isOff {
			t.Errorf("%s: isOff = %v, want %v", tc.date, isOff, tc.isOff)
		}
		if tc.isOff && name != tc.wantNam {
			t.Errorf("%s: name = %q, want %q", tc.date, name, tc.wantNam)
		}
	}
}

func TestHolidayYearsSpanHorizon(t *testing.T) {
	// 12 月中旬起算的 45 天视野会进入次年，必须把次年的日历一起读进来。
	if got := holidayYearsFor(time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC), 45); len(got) != 2 || got[0] != 2026 || got[1] != 2027 {
		t.Errorf("years = %v, want [2026 2027]", got)
	}
	if got := holidayYearsFor(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), 45); len(got) != 1 || got[0] != 2026 {
		t.Errorf("years = %v, want [2026]", got)
	}
	if got := holidayYearsFor(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), 0); len(got) != 1 {
		t.Errorf("years = %v, want single year", got)
	}
}

func TestHasBuiltinHolidays(t *testing.T) {
	if !HasBuiltinHolidays(2026) || !HasBuiltinHolidays(2027) {
		t.Errorf("expected 2026/2027 to be covered")
	}
	if HasBuiltinHolidays(2028) {
		t.Errorf("2028 must report as uncovered, otherwise the UI would overclaim")
	}
}

func TestFindCandidateWindowsAcrossYearBoundary(t *testing.T) {
	// 这正是用户看到的症状：45 天视野跨年后只剩周六日窗口。
	start := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
	windows := FindCandidateWindows(start, end, 0, 2, 3, nil)

	found := false
	for _, w := range windows {
		if w.StartDate.Format("2006-01-02") == "2027-01-01" && w.LeaveDays == 0 && w.HolidayName == "元旦" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected a zero-leave 元旦 window starting 2027-01-01, got %d windows", len(windows))
	}
}
