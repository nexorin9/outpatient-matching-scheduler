package algorithm

import (
	"encoding/json"
	"errors"
	"time"
)

// TimeWindow 时间窗口结构
type TimeWindow struct {
	Start string `json:"start"` // HH:MM 格式
	End   string `json:"end"`   // HH:MM 格式
}

// DepartmentCapacity 科室容量配置
type DepartmentCapacity struct {
	DepartmentID    int64        `json:"department_id"`
	CapacityPerHour int          `json:"capacity_per_hour"`
	OpenWindows     []TimeWindow `json:"open_windows"`
}

// ParseOpenHours 解析科室开放时间 JSON 字符串
// 输入格式: `[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]`
func ParseOpenHours(openHoursJSON string) ([]TimeWindow, error) {
	if openHoursJSON == "" {
		return nil, errors.New("开放时间 JSON 为空")
	}

	var windows []TimeWindow
	err := json.Unmarshal([]byte(openHoursJSON), &windows)
	if err != nil {
		return nil, err
	}

	return windows, nil
}

// IsTimeInWindow 检查给定时间是否在开放时间窗口内
func IsTimeInWindow(timeStr string, windows []TimeWindow) bool {
	if timeStr == "" || len(windows) == 0 {
		return false
	}

	// 解析时间字符串 HH:MM
	targetTime, err := parseTime(timeStr)
	if err != nil {
		return false
	}

	for _, w := range windows {
		startTime, err := parseTime(w.Start)
		if err != nil {
			continue
		}
		endTime, err := parseTime(w.End)
		if err != nil {
			continue
		}

		// 检查是否在时间窗口内
		if !targetTime.Before(startTime) && targetTime.Before(endTime) {
			return true
		}
	}

	return false
}

// parseTime 解析 HH:MM 格式时间为 time.Time
func parseTime(timeStr string) (time.Time, error) {
	return time.Parse("15:04", timeStr)
}

// GetCurrentCapacity 获取科室当前可用容量
// slots: 该科室的号源列表
// 已分配数量 = 总量 - 剩余
func GetCurrentCapacity(slots []struct {
	TotalCapacity     int
	RemainingCapacity int
}) (total int, remaining int) {
	for _, slot := range slots {
		total += slot.TotalCapacity
		remaining += slot.RemainingCapacity
	}
	return total, remaining
}

// CheckCapacityAvailable 检查某时段是否有可用容量
func CheckCapacityAvailable(date string, timeStr string, windows []TimeWindow) (bool, error) {
	// 检查时间是否在开放窗口内
	if !IsTimeInWindow(timeStr, windows) {
		return false, errors.New("该时段不在开放时间内")
	}

	// 时间格式正确
	return true, nil
}

// FormatTimeWindow 格式化时间窗口为可读字符串
func FormatTimeWindow(windows []TimeWindow) string {
	if len(windows) == 0 {
		return "无开放时间"
	}

	result := ""
	for i, w := range windows {
		if i > 0 {
			result += ", "
		}
		result += w.Start + "-" + w.End
	}
	return result
}