package models

import "time"

// Patient 患者模型
type Patient struct {
	PatientID       int64     `json:"patient_id"`
	Name           string    `json:"name"`
	Phone          string    `json:"phone"`
	RegistrationTime time.Time `json:"registration_time"`
	PriorityScore  float64   `json:"priority_score"`
	Status         string    `json:"status"` // waiting, assigned, cancelled
}

// PatientPreference 患者偏好模型
type PatientPreference struct {
	PreferenceID   int64  `json:"preference_id"`
	PatientID      int64  `json:"patient_id"`
	DepartmentID   int64  `json:"department_id"`
	PriorityOrder  int     `json:"priority_order"` // 1 = 首选, 2 = 次选, etc.
}

// Department 科室模型
type Department struct {
	DepartmentID   int64  `json:"department_id"`
	Name           string `json:"name"`
	CapacityPerHour int    `json:"capacity_per_hour"`
	OpenHours      string `json:"open_hours"` // JSON: [{"start": "08:00", "end": "12:00"}, ...]
}

// Doctor 医生模型
type Doctor struct {
	DoctorID       int64  `json:"doctor_id"`
	Name           string `json:"name"`
	DepartmentID   int64  `json:"department_id"`
	WeeklySchedule string `json:"weekly_schedule"` // JSON schedule
}

// AppointmentSlot 号源模型
type AppointmentSlot struct {
	SlotID            int64  `json:"slot_id"`
	DepartmentID      int64  `json:"department_id"`
	DoctorID          *int64 `json:"doctor_id"`
	Date              string `json:"date"` // YYYY-MM-DD
	Time              string `json:"time"` // HH:MM
	TotalCapacity     int    `json:"total_capacity"`
	RemainingCapacity int    `json:"remaining_capacity"`
}

// AppointmentRecord 预约记录模型
type AppointmentRecord struct {
	RecordID      int64      `json:"record_id"`
	PatientID     int64      `json:"patient_id"`
	SlotID        int64      `json:"slot_id"`
	AssignedTime  time.Time  `json:"assigned_time"`
	WaitTime      int        `json:"wait_time"` // 分钟
	Status        string     `json:"status"` // assigned, completed, cancelled
	FairnessScore *float64   `json:"fairness_score"`
}

// FairnessMetrics 公平性指标模型
type FairnessMetrics struct {
	WaitTimeVariance float64 `json:"wait_time_variance"`
	MaxWaitTime      int     `json:"max_wait_time"`
	AssignmentRate   float64 `json:"assignment_rate"`
	TotalPatients    int     `json:"total_patients"`
	AssignedPatients int     `json:"assigned_patients"`
}

// FairnessHistory 公平性历史记录
type FairnessHistory struct {
	HistoryID         int64   `json:"history_id"`
	Date             string  `json:"date"`
	WaitTimeVariance float64 `json:"wait_time_variance"`
	MaxWaitTime      int     `json:"max_wait_time"`
	AssignmentRate   float64 `json:"assignment_rate"`
	TotalPatients    int     `json:"total_patients"`
	AssignedPatients int     `json:"assigned_patients"`
}

// AllocationLog 分配日志
type AllocationLog struct {
	LogID        int64     `json:"log_id"`
	Date         string    `json:"date"`
	Round        int       `json:"round"`
	PatientID    *int64    `json:"patient_id"`
	DepartmentID *int64    `json:"department_id"`
	Action       string    `json:"action"` // apply, accept, reject
	Message      string    `json:"message"`
	CreatedAt    time.Time `json:"created_at"`
}