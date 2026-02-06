package util

import (
	"fmt"
	"sync"
	"time"

	"go-stock/backend/logger"
)

type HolidayInfo struct {
	Date string `json:"date"`
	Name string `json:"name"`
	Type string `json:"type"`
}

var (
	localHolidays = make(map[string]HolidayInfo)
	holidayMutex  sync.RWMutex
)

// SetHolidays updates the local holiday data from an external source (e.g., frontend).
func SetHolidays(holidays []HolidayInfo) {
	holidayMutex.Lock()
	defer holidayMutex.Unlock()

	for _, h := range holidays {
		localHolidays[h.Date] = h
	}
	logger.SugaredLogger.Infof("成功同步 %d 条节假日数据", len(holidays))
}

// IsTradingDay checks if a given date is a trading day in the Chinese stock market.
func IsTradingDay(t time.Time) (bool, string) {
	dateStr := t.Format("2006-01-02")

	// 1. 检查是否为法定节假日
	holidayMutex.RLock()
	h, ok := localHolidays[dateStr]
	holidayMutex.RUnlock()

	if ok && h.Type == "public_holiday" {
		return false, h.Name + "休市"
	}

	// 2. 检查是否为周末（A股周末从不开市，即使是调休补班日）
	weekday := t.Weekday()
	if weekday == time.Saturday || weekday == time.Sunday {
		return false, "周末休市"
	}

	return true, "交易日"
}

// GetDateAndTradingDayPrompt generates a prompt snippet with date and trading day info.
func GetDateAndTradingDayPrompt() string {
	now := time.Now()
	tomorrow := now.AddDate(0, 0, 1)

	isTodayTrading, todayReason := IsTradingDay(now)
	isTomorrowTrading, tomorrowReason := IsTradingDay(tomorrow)

	weekdays := []string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}

	prompt := fmt.Sprintf("\n今天是%s %s。", now.Format("2006年01月02日"), weekdays[now.Weekday()])

	if isTodayTrading {
		prompt += "今天是一个股票交易日。"
	} else {
		prompt += fmt.Sprintf("今天不是股票交易日（%s）。", todayReason)
	}

	if isTomorrowTrading {
		prompt += "明天是一个股票交易日。"
	} else {
		prompt += fmt.Sprintf("明天不是股票交易日（%s）。", tomorrowReason)
	}

	prompt += "在回答涉及时间的问题时，请务必根据上述信息确定当天是否为股票交易日。"

	return prompt
}
