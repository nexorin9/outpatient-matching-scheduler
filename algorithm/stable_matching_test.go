package algorithm

import (
	"testing"
)

func TestDeferredAcceptance_Basic(t *testing.T) {
	// 测试基本场景：3个患者，2个科室
	patients := []Patient{
		{ID: 1, Preferences: []int64{1, 2}, PriorityScore: 100, Status: "waiting"},
		{ID: 2, Preferences: []int64{1, 2}, PriorityScore: 80, Status: "waiting"},
		{ID: 3, Preferences: []int64{1, 2}, PriorityScore: 60, Status: "waiting"},
	}

	departments := []Department{
		{ID: 1, Capacity: 2, CurrentAssigned: []int64{}},
		{ID: 2, Capacity: 2, CurrentAssigned: []int64{}},
	}

	assignments, err := DeferredAcceptance(patients, departments)
	if err != nil {
		t.Fatalf("DeferredAcceptance failed: %v", err)
	}

	// 检查分配结果
	if len(assignments) != 3 {
		t.Errorf("Expected 3 assignments, got %d", len(assignments))
	}

	// 患者1应该分配到科室1（最高优先级）
	if assignments[1] != 1 {
		t.Errorf("Patient 1 expected department 1, got %d", assignments[1])
	}

	// 患者2应该分配到科室1或科室2（第二优先级，但科室2也可能有空位）
	if _, ok := assignments[2]; !ok {
		t.Errorf("Patient 2 not assigned")
	}

	t.Logf("Assignments: %v", assignments)
}

func TestDeferredAcceptance_AllPatientsAssigned(t *testing.T) {
	// 5个患者，5个科室，每个科室容量1
	patients := []Patient{
		{ID: 1, Preferences: []int64{1, 2, 3, 4, 5}, PriorityScore: 100, Status: "waiting"},
		{ID: 2, Preferences: []int64{1, 2, 3, 4, 5}, PriorityScore: 90, Status: "waiting"},
		{ID: 3, Preferences: []int64{1, 2, 3, 4, 5}, PriorityScore: 80, Status: "waiting"},
		{ID: 4, Preferences: []int64{1, 2, 3, 4, 5}, PriorityScore: 70, Status: "waiting"},
		{ID: 5, Preferences: []int64{1, 2, 3, 4, 5}, PriorityScore: 60, Status: "waiting"},
	}

	departments := []Department{
		{ID: 1, Capacity: 1, CurrentAssigned: []int64{}},
		{ID: 2, Capacity: 1, CurrentAssigned: []int64{}},
		{ID: 3, Capacity: 1, CurrentAssigned: []int64{}},
		{ID: 4, Capacity: 1, CurrentAssigned: []int64{}},
		{ID: 5, Capacity: 1, CurrentAssigned: []int64{}},
	}

	assignments, err := DeferredAcceptance(patients, departments)
	if err != nil {
		t.Fatalf("DeferredAcceptance failed: %v", err)
	}

	// 所有5个患者都应该被分配
	if len(assignments) != 5 {
		t.Errorf("Expected 5 assignments, got %d", len(assignments))
	}

	// 每个患者应该分配到不同科室
	assignedDepts := make(map[int64]bool)
	for _, deptID := range assignments {
		if assignedDepts[deptID] {
			t.Errorf("Department %d assigned to multiple patients", deptID)
		}
		assignedDepts[deptID] = true
	}
}

func TestDeferredAcceptance_CapacityExceeded(t *testing.T) {
	// 10个患者，2个科室，每个容量3
	patients := []Patient{
		{ID: 1, Preferences: []int64{1, 2}, PriorityScore: 100, Status: "waiting"},
		{ID: 2, Preferences: []int64{1, 2}, PriorityScore: 95, Status: "waiting"},
		{ID: 3, Preferences: []int64{1, 2}, PriorityScore: 90, Status: "waiting"},
		{ID: 4, Preferences: []int64{1, 2}, PriorityScore: 85, Status: "waiting"},
		{ID: 5, Preferences: []int64{1, 2}, PriorityScore: 80, Status: "waiting"},
		{ID: 6, Preferences: []int64{1, 2}, PriorityScore: 75, Status: "waiting"},
		{ID: 7, Preferences: []int64{1, 2}, PriorityScore: 70, Status: "waiting"},
		{ID: 8, Preferences: []int64{1, 2}, PriorityScore: 65, Status: "waiting"},
		{ID: 9, Preferences: []int64{1, 2}, PriorityScore: 60, Status: "waiting"},
		{ID: 10, Preferences: []int64{1, 2}, PriorityScore: 55, Status: "waiting"},
	}

	departments := []Department{
		{ID: 1, Capacity: 3, CurrentAssigned: []int64{}},
		{ID: 2, Capacity: 3, CurrentAssigned: []int64{}},
	}

	assignments, err := DeferredAcceptance(patients, departments)
	if err != nil {
		t.Fatalf("DeferredAcceptance failed: %v", err)
	}

	// 最多6个患者能被分配
	if len(assignments) > 6 {
		t.Errorf("Expected at most 6 assignments, got %d", len(assignments))
	}

	t.Logf("Total assignments: %d out of 10 patients", len(assignments))
}

func TestDeferredAcceptance_PriorityOverride(t *testing.T) {
	// 高优先级患者应该能挤掉低优先级患者
	patients := []Patient{
		{ID: 1, Preferences: []int64{1}, PriorityScore: 50, Status: "waiting"},
		{ID: 2, Preferences: []int64{1}, PriorityScore: 100, Status: "waiting"},
	}

	departments := []Department{
		{ID: 1, Capacity: 1, CurrentAssigned: []int64{}},
	}

	assignments, err := DeferredAcceptance(patients, departments)
	if err != nil {
		t.Fatalf("DeferredAcceptance failed: %v", err)
	}

	// 患者2（高优先级）应该被分配，患者1应该被拒
	if assignments[2] != 1 {
		t.Errorf("Patient 2 (high priority) should be assigned to department 1")
	}

	// 患者1未被分配（因为只分配了1个患者）
	if _, assigned := assignments[1]; assigned {
		t.Errorf("Patient 1 (low priority) should not be assigned when capacity is 1")
	}
}

func TestDeferredAcceptance_EmptyInput(t *testing.T) {
	// 空患者列表
	patients := []Patient{}
	departments := []Department{
		{ID: 1, Capacity: 10, CurrentAssigned: []int64{}},
	}

	assignments, err := DeferredAcceptance(patients, departments)
	if err != nil {
		t.Fatalf("DeferredAcceptance failed: %v", err)
	}

	if len(assignments) != 0 {
		t.Errorf("Expected 0 assignments, got %d", len(assignments))
	}
}

func TestDeferredAcceptance_NoPreferences(t *testing.T) {
	// 患者没有偏好科室
	patients := []Patient{
		{ID: 1, Preferences: []int64{}, PriorityScore: 100, Status: "waiting"},
	}

	departments := []Department{
		{ID: 1, Capacity: 10, CurrentAssigned: []int64{}},
	}

	assignments, err := DeferredAcceptance(patients, departments)
	if err != nil {
		t.Fatalf("DeferredAcceptance failed: %v", err)
	}

	// 患者1无法分配（无偏好）
	if len(assignments) != 0 {
		t.Errorf("Patient with no preferences should not be assigned")
	}
}

func TestSortPatientsByPriority(t *testing.T) {
	patients := []Patient{
		{ID: 3, PriorityScore: 60},
		{ID: 1, PriorityScore: 100},
		{ID: 2, PriorityScore: 80},
	}

	sorted := SortPatientsByPriority(patients)

	if sorted[0].ID != 1 {
		t.Errorf("First patient should have ID 1 (highest priority)")
	}
	if sorted[1].ID != 2 {
		t.Errorf("Second patient should have ID 2")
	}
	if sorted[2].ID != 3 {
		t.Errorf("Third patient should have ID 3")
	}
}

func TestValidateAllocation(t *testing.T) {
	patients := []Patient{
		{ID: 1, PriorityScore: 100},
		{ID: 2, PriorityScore: 80},
	}

	departments := []Department{
		{ID: 1, Capacity: 2},
	}

	// 有效分配
	assignments := map[int64]int64{1: 1}
	err := ValidateAllocation(assignments, patients, departments)
	if err != nil {
		t.Errorf("Valid allocation should not return error: %v", err)
	}

	// 无效分配（科室不存在）
	assignments = map[int64]int64{1: 999}
	err = ValidateAllocation(assignments, patients, departments)
	if err == nil {
		t.Errorf("Invalid department should return error")
	}
}