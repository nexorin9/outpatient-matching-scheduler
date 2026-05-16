package algorithm

import (
	"testing"
)

func TestParseOpenHours(t *testing.T) {
	tests := []struct {
		name       string
		openHours  string
		wantErr    bool
		wantCount  int
	}{
		{
			name:       "正常格式",
			openHours:  `[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]`,
			wantErr:    false,
			wantCount:  2,
		},
		{
			name:       "单一时段",
			openHours:  `[{"start": "08:00", "end": "12:00"}]`,
			wantErr:    false,
			wantCount:  1,
		},
		{
			name:       "空字符串",
			openHours:  "",
			wantErr:    true,
			wantCount:  0,
		},
		{
			name:       "无效JSON",
			openHours:  `{invalid}`,
			wantErr:    true,
			wantCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			windows, err := ParseOpenHours(tt.openHours)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseOpenHours() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(windows) != tt.wantCount {
				t.Errorf("ParseOpenHours() got %d windows, want %d", len(windows), tt.wantCount)
			}
		})
	}
}

func TestIsTimeInWindow(t *testing.T) {
	windows := []TimeWindow{
		{Start: "08:00", End: "12:00"},
		{Start: "14:00", End: "17:00"},
	}

	tests := []struct {
		name     string
		time     string
		expected bool
	}{
		{"在上午时段内", "09:30", true},
		{"在下午时段内", "15:00", true},
		{"在午休时间", "12:30", false},
		{"在开放前", "07:30", false},
		{"在开放后", "17:30", false},
		{"边界 - 开始", "08:00", true},
		{"边界 - 结束", "12:00", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsTimeInWindow(tt.time, windows)
			if result != tt.expected {
				t.Errorf("IsTimeInWindow(%s) = %v, want %v", tt.time, result, tt.expected)
			}
		})
	}
}

func TestGetCurrentCapacity(t *testing.T) {
	slots := []struct {
		TotalCapacity     int
		RemainingCapacity int
	}{
		{TotalCapacity: 10, RemainingCapacity: 7},
		{TotalCapacity: 10, RemainingCapacity: 5},
		{TotalCapacity: 8, RemainingCapacity: 3},
	}

	total, remaining := GetCurrentCapacity(slots)

	if total != 28 {
		t.Errorf("GetCurrentCapacity() total = %d, want 28", total)
	}
	if remaining != 15 {
		t.Errorf("GetCurrentCapacity() remaining = %d, want 15", remaining)
	}
}

func TestFormatTimeWindow(t *testing.T) {
	tests := []struct {
		name     string
		windows  []TimeWindow
		expected string
	}{
		{
			name:     "多个时段",
			windows:  []TimeWindow{{Start: "08:00", End: "12:00"}, {Start: "14:00", End: "17:00"}},
			expected: "08:00-12:00, 14:00-17:00",
		},
		{
			name:     "单一时段",
			windows:  []TimeWindow{{Start: "08:00", End: "12:00"}},
			expected: "08:00-12:00",
		},
		{
			name:     "无时段",
			windows:  []TimeWindow{},
			expected: "无开放时间",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatTimeWindow(tt.windows)
			if result != tt.expected {
				t.Errorf("FormatTimeWindow() = %v, want %v", result, tt.expected)
			}
		})
	}
}