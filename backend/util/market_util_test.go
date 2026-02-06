package util

import (
	"testing"
	"time"
)

func TestIsTradingDay(t *testing.T) {
	// Mock holiday data
	sampleHolidays := []HolidayInfo{
		{"2025-01-01", "元旦", "public_holiday"},
		{"2025-01-26", "春节补班", "transfer_workday"},
		{"2025-01-28", "春节", "public_holiday"},
		{"2025-05-01", "劳动节", "public_holiday"},
		{"2025-05-04", "劳动节", "public_holiday"},
		{"2025-06-01", "端午节", "public_holiday"},
	}
	SetHolidays(sampleHolidays)

	tests := []struct {
		date     string
		expected bool
		reason   string
	}{
		{"2025-01-01", false, "元旦休市"},
		{"2025-01-26", false, "周末休市"}, // 春节补班，但因为是周日，A股不开市
		{"2025-01-28", false, "春节休市"},
		{"2025-05-01", false, "劳动节休市"},
		{"2025-05-04", false, "劳动节休市"}, // 既是周日也是节假日，返回节假日名称
		{"2025-06-01", false, "端午节休市"}, // 既是周日也是节假日，返回节假日名称
		{"2025-01-05", false, "周末休市"},  // Sunday, not a holiday/workday
		{"2025-01-06", true, "交易日"},    // Monday, normal workday
	}

	for _, tc := range tests {
		date, _ := time.Parse("2006-01-02", tc.date)
		isTrading, reason := IsTradingDay(date)
		if isTrading != tc.expected {
			t.Errorf("Date %s: expected trading=%v, got %v", tc.date, tc.expected, isTrading)
		}
		if tc.reason != "" && reason != tc.reason {
			t.Errorf("Date %s: expected reason=%s, got %s", tc.date, tc.reason, reason)
		}
	}
}
