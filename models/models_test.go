package models

import (
	"testing"
	"time"
)

func TestPatientModel(t *testing.T) {
	patient := Patient{
		PatientID:       1,
		Name:           "张三",
		Phone:          "13800138000",
		RegistrationTime: time.Now(),
		PriorityScore:  5.0,
		Status:         "waiting",
	}

	if patient.PatientID != 1 {
		t.Errorf("Expected PatientID 1, got %d", patient.PatientID)
	}
	if patient.Name != "张三" {
		t.Errorf("Expected Name '张三', got %s", patient.Name)
	}
	if patient.Status != "waiting" {
		t.Errorf("Expected Status 'waiting', got %s", patient.Status)
	}
}

func TestDepartmentModel(t *testing.T) {
	dept := Department{
		DepartmentID:   1,
		Name:           "内科",
		CapacityPerHour: 20,
		OpenHours:      `[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]`,
	}

	if dept.DepartmentID != 1 {
		t.Errorf("Expected DepartmentID 1, got %d", dept.DepartmentID)
	}
	if dept.Name != "内科" {
		t.Errorf("Expected Name '内科', got %s", dept.Name)
	}
	if dept.CapacityPerHour != 20 {
		t.Errorf("Expected CapacityPerHour 20, got %d", dept.CapacityPerHour)
	}
}

func TestAppointmentSlotModel(t *testing.T) {
	doctorID := int64(1)
	slot := AppointmentSlot{
		SlotID:            1,
		DepartmentID:      1,
		DoctorID:          &doctorID,
		Date:              "2026-05-20",
		Time:              "08:00",
		TotalCapacity:     10,
		RemainingCapacity: 8,
	}

	if slot.SlotID != 1 {
		t.Errorf("Expected SlotID 1, got %d", slot.SlotID)
	}
	if slot.Date != "2026-05-20" {
		t.Errorf("Expected Date '2026-05-20', got %s", slot.Date)
	}
	if slot.RemainingCapacity != 8 {
		t.Errorf("Expected RemainingCapacity 8, got %d", slot.RemainingCapacity)
	}
	if slot.DoctorID == nil || *slot.DoctorID != 1 {
		t.Errorf("Expected DoctorID 1, got %v", slot.DoctorID)
	}
}

func TestFairnessMetricsModel(t *testing.T) {
	metrics := FairnessMetrics{
		WaitTimeVariance: 125.5,
		MaxWaitTime:      45,
		AssignmentRate:   0.92,
		TotalPatients:    50,
		AssignedPatients: 46,
	}

	if metrics.WaitTimeVariance != 125.5 {
		t.Errorf("Expected WaitTimeVariance 125.5, got %f", metrics.WaitTimeVariance)
	}
	if metrics.MaxWaitTime != 45 {
		t.Errorf("Expected MaxWaitTime 45, got %d", metrics.MaxWaitTime)
	}
	if metrics.AssignmentRate != 0.92 {
		t.Errorf("Expected AssignmentRate 0.92, got %f", metrics.AssignmentRate)
	}
	if metrics.TotalPatients != 50 {
		t.Errorf("Expected TotalPatients 50, got %d", metrics.TotalPatients)
	}
	if metrics.AssignedPatients != 46 {
		t.Errorf("Expected AssignedPatients 46, got %d", metrics.AssignedPatients)
	}
}

func TestPatientPreferenceModel(t *testing.T) {
 pref := PatientPreference{
		PreferenceID:  1,
		PatientID:     1,
		DepartmentID:   2,
		PriorityOrder: 1,
	}

	if pref.PreferenceID != 1 {
		t.Errorf("Expected PreferenceID 1, got %d", pref.PreferenceID)
	}
	if pref.PriorityOrder != 1 {
		t.Errorf("Expected PriorityOrder 1, got %d", pref.PriorityOrder)
	}
}

func TestAppointmentRecordModel(t *testing.T) {
	record := AppointmentRecord{
		RecordID:     1,
		PatientID:    1,
		SlotID:       1,
		AssignedTime: time.Now(),
		WaitTime:     30,
		Status:       "assigned",
	}

	if record.RecordID != 1 {
		t.Errorf("Expected RecordID 1, got %d", record.RecordID)
	}
	if record.WaitTime != 30 {
		t.Errorf("Expected WaitTime 30, got %d", record.WaitTime)
	}
	if record.Status != "assigned" {
		t.Errorf("Expected Status 'assigned', got %s", record.Status)
	}
}