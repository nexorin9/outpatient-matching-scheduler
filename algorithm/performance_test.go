package algorithm

import (
	"fmt"
	"testing"
	"time"
)

// BenchmarkDeferredAcceptance tests performance with large scale data
func BenchmarkDeferredAcceptance(b *testing.B) {
	patientCount := 1000
	departmentCount := 50

	patients := generateLargeTestPatients(patientCount, departmentCount)
	departments := generateLargeTestDepartments(departmentCount)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := range patients {
			patients[j].AppliedList = nil
			patients[j].AssignedDeptID = 0
			patients[j].Status = "waiting"
		}
		for j := range departments {
			departments[j].CurrentAssigned = nil
		}

		_, err := DeferredAcceptance(patients, departments)
		if err != nil {
			b.Fatalf("Algorithm failed: %v", err)
		}
	}
}

// BenchmarkFairnessCalculation tests performance of fairness metrics calculation
func BenchmarkFairnessCalculation(b *testing.B) {
	patientCount := 1000
	departmentCount := 50

	assignments := make(map[int64]int64)
	patients := make([]Patient, patientCount)
	patientWaitTimes := make(map[int64]int)

	for i := 0; i < patientCount; i++ {
		patients[i] = Patient{
			ID:       int64(i),
			WaitTime: i % 120,
		}
		assignments[int64(i)] = int64(i % departmentCount)
		patientWaitTimes[int64(i)] = i % 120
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		metrics := CalculateFairnessIndex(assignments, patients, patientWaitTimes)
		if metrics.TotalPatients != patientCount {
			b.Fatalf("Unexpected patient count: got %d, want %d", metrics.TotalPatients, patientCount)
		}
	}
}

// generateLargeTestPatients generates a large number of test patients
func generateLargeTestPatients(count, deptCount int) []Patient {
	patients := make([]Patient, count)
	for i := 0; i < count; i++ {
		prefs := make([]int64, 3)
		prefs[0] = int64(i % deptCount)
		prefs[1] = int64((i + 1) % deptCount)
		prefs[2] = int64((i + 2) % deptCount)

		patients[i] = Patient{
			ID:             int64(i),
			Preferences:    prefs,
			AppliedList:    nil,
			AssignedDeptID: 0,
			WaitTime:       i % 120,
			Status:          "waiting",
			PriorityScore:  float64(i % 100),
		}
	}
	return patients
}

// generateLargeTestDepartments generates test departments
func generateLargeTestDepartments(count int) []Department {
	departments := make([]Department, count)
	for i := 0; i < count; i++ {
		departments[i] = Department{
			ID:              int64(i),
			Capacity:        20 + (i % 10),
			CurrentAssigned: nil,
		}
	}
	return departments
}

// TestAlgorithmPerformanceWithTimeout validates performance under 5 seconds
func TestAlgorithmPerformanceWithTimeout(t *testing.T) {
	patientCount := 1000
	departmentCount := 50

	patients := generateLargeTestPatients(patientCount, departmentCount)
	departments := generateLargeTestDepartments(departmentCount)

	start := time.Now()
	result, err := DeferredAcceptance(patients, departments)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Algorithm failed: %v", err)
	}

	t.Logf("Processed %d patients across %d departments in %v", patientCount, departmentCount, elapsed)
	t.Logf("Assignments made: %d", len(result))

	if elapsed > 5*time.Second {
		t.Errorf("Performance requirement not met: took %v, expected < 5s", elapsed)
	} else {
		t.Logf("✓ Performance requirement met: %v < 5s", elapsed)
	}

	if len(result) == 0 {
		t.Error("No assignments were made")
	}
}

// TestScalability validates algorithm scales appropriately
func TestScalability(t *testing.T) {
	testCases := []struct {
		patients    int
		departments int
		maxTime     time.Duration
	}{
		{100, 10, 500 * time.Millisecond},
		{500, 25, 2 * time.Second},
		{1000, 50, 5 * time.Second},
	}

	for _, tc := range testCases {
		patients := generateLargeTestPatients(tc.patients, tc.departments)
		departments := generateLargeTestDepartments(tc.departments)

		start := time.Now()
		_, err := DeferredAcceptance(patients, departments)
		elapsed := time.Since(start)

		if err != nil {
			t.Errorf("[%d patients, %d depts] Algorithm failed: %v", tc.patients, tc.departments, err)
			continue
		}

		if elapsed > tc.maxTime {
			t.Errorf("[%d patients, %d depts] Performance: %v > %v", tc.patients, tc.departments, elapsed, tc.maxTime)
		} else {
			t.Logf("[%d patients, %d depts] ✓ Performance: %v < %v", tc.patients, tc.departments, elapsed, tc.maxTime)
		}
	}
}

// TestLargeScaleDataProcessing tests with actual large scale data
func TestLargeScaleDataProcessing(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping large scale test in short mode")
	}

	patientCount := 1000
	departmentCount := 50
	slotCount := 5000

	patients := generateLargeTestPatients(patientCount, departmentCount)
	departments := generateLargeTestDepartments(departmentCount)

	// Simulate slot capacity
	totalCapacity := 0
	for i := range departments {
		departments[i].Capacity = slotCount / departmentCount / 10
		totalCapacity += departments[i].Capacity * 10
	}

	t.Logf("Testing with %d patients, %d departments, ~%d total slot capacity",
		patientCount, departmentCount, totalCapacity)

	start := time.Now()
	result, err := DeferredAcceptance(patients, departments)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Algorithm failed: %v", err)
	}

	t.Logf("Completed in %v", elapsed)
	t.Logf("Assignment rate: %d/%d (%.1f%%)", len(result), patientCount,
		float64(len(result))/float64(patientCount)*100)

	// Validate all assignments are to valid departments
	deptIDs := make(map[int64]bool)
	for _, dept := range departments {
		deptIDs[dept.ID] = true
	}
	for patientID, deptID := range result {
		if !deptIDs[deptID] {
			t.Errorf("Invalid department %d for patient %d", deptID, patientID)
		}
	}
}

// BenchmarkWithVaryingCapacity tests algorithm with different capacity scenarios
func BenchmarkWithVaryingCapacity(b *testing.B) {
	patientCount := 500
	departmentCount := 30

	for _, capacity := range []int{5, 10, 20, 50} {
		b.Run(fmt.Sprintf("capacity-%d", capacity), func(b *testing.B) {
			patients := generateLargeTestPatients(patientCount, departmentCount)
			departments := make([]Department, departmentCount)
			for i := range departments {
				departments[i] = Department{
					ID:              int64(i),
					Capacity:        capacity,
					CurrentAssigned: nil,
				}
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for j := range patients {
					patients[j].AppliedList = nil
					patients[j].Status = "waiting"
				}
				for j := range departments {
					departments[j].CurrentAssigned = nil
				}
				DeferredAcceptance(patients, departments)
			}
		})
	}
}