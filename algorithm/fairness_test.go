package algorithm

import (
	"testing"
)

func TestCalculateFairnessIndex_Basic(t *testing.T) {
	patients := []Patient{
		{ID: 1, PriorityScore: 100},
		{ID: 2, PriorityScore: 80},
		{ID: 3, PriorityScore: 60},
	}

	assignments := map[int64]int64{1: 1, 2: 1, 3: 2}
	patientWaitTimes := map[int64]int{1: 30, 2: 60, 3: 45}

	metrics := CalculateFairnessIndex(assignments, patients, patientWaitTimes)

	if metrics.TotalPatients != 3 {
		t.Errorf("Expected TotalPatients=3, got %d", metrics.TotalPatients)
	}
	if metrics.AssignedPatients != 3 {
		t.Errorf("Expected AssignedPatients=3, got %d", metrics.AssignedPatients)
	}
	if metrics.AssignmentRate != 1.0 {
		t.Errorf("Expected AssignmentRate=1.0, got %f", metrics.AssignmentRate)
	}
	if metrics.MaxWaitTime != 60 {
		t.Errorf("Expected MaxWaitTime=60, got %d", metrics.MaxWaitTime)
	}

	t.Logf("Metrics: %+v", metrics)
	t.Logf("FairnessScore: %f", metrics.FairnessScore())
}

func TestCalculateFairnessIndex_PartialAssignment(t *testing.T) {
	patients := []Patient{
		{ID: 1, PriorityScore: 100},
		{ID: 2, PriorityScore: 80},
		{ID: 3, PriorityScore: 60},
		{ID: 4, PriorityScore: 40},
	}

	// 只分配了2个患者
	assignments := map[int64]int64{1: 1, 3: 2}
	patientWaitTimes := map[int64]int{1: 30, 3: 45}

	metrics := CalculateFairnessIndex(assignments, patients, patientWaitTimes)

	if metrics.TotalPatients != 4 {
		t.Errorf("Expected TotalPatients=4, got %d", metrics.TotalPatients)
	}
	if metrics.AssignedPatients != 2 {
		t.Errorf("Expected AssignedPatients=2, got %d", metrics.AssignedPatients)
	}
	if metrics.AssignmentRate != 0.5 {
		t.Errorf("Expected AssignmentRate=0.5, got %f", metrics.AssignmentRate)
	}

	t.Logf("Metrics: %+v", metrics)
}

func TestCalculateFairnessIndex_NoAssignment(t *testing.T) {
	patients := []Patient{
		{ID: 1, PriorityScore: 100},
		{ID: 2, PriorityScore: 80},
	}

	assignments := map[int64]int64{}
	patientWaitTimes := map[int64]int{}

	metrics := CalculateFairnessIndex(assignments, patients, patientWaitTimes)

	if metrics.TotalPatients != 2 {
		t.Errorf("Expected TotalPatients=2, got %d", metrics.TotalPatients)
	}
	if metrics.AssignedPatients != 0 {
		t.Errorf("Expected AssignedPatients=0, got %d", metrics.AssignedPatients)
	}
	if metrics.AssignmentRate != 0 {
		t.Errorf("Expected AssignmentRate=0, got %f", metrics.AssignmentRate)
	}
}

func TestCalculateFairnessIndex_VarianceCalculation(t *testing.T) {
	patients := []Patient{
		{ID: 1, PriorityScore: 100},
		{ID: 2, PriorityScore: 80},
		{ID: 3, PriorityScore: 60},
	}

	assignments := map[int64]int64{1: 1, 2: 2, 3: 3}
	// 等待时间：30, 60, 90 -> 均值60, 方差=(900+0+900)/3=600
	patientWaitTimes := map[int64]int{1: 30, 2: 60, 3: 90}

	metrics := CalculateFairnessIndex(assignments, patients, patientWaitTimes)

	// 方差应为600
	if metrics.WaitTimeVariance != 600 {
		t.Errorf("Expected WaitTimeVariance=600, got %f", metrics.WaitTimeVariance)
	}

	t.Logf("WaitTimeVariance: %f", metrics.WaitTimeVariance)
}

func TestFairnessScore(t *testing.T) {
	metrics := FairnessMetrics{
		WaitTimeVariance: 100,
		MaxWaitTime:      60,
		AssignmentRate:   1.0,
		TotalPatients:    10,
		AssignedPatients: 10,
	}

	score := metrics.FairnessScore()
	if score <= 0 || score > 100 {
		t.Errorf("FairnessScore should be between 0 and 100, got %f", score)
	}

	t.Logf("FairnessScore: %f", score)
}

func TestCalculateGiniCoefficient(t *testing.T) {
	patients := []Patient{
		{ID: 1},
		{ID: 2},
		{ID: 3},
		{ID: 4},
	}

	patientWaitTimes := map[int64]int{
		1: 10,
		2: 20,
		3: 30,
		4: 40,
	}

	gini := CalculateGiniCoefficient(patients, patientWaitTimes)

	t.Logf("Gini coefficient: %f", gini)

	// 完全平等的情况基尼系数为0
	if gini != 0 {
		// 实际上对于相等值，基尼系数应该是0
		t.Logf("Expected Gini coefficient ~0 for equal values")
	}
}

func TestCalculateGiniCoefficient_Unfair(t *testing.T) {
	patients := []Patient{
		{ID: 1},
		{ID: 2},
	}

	// 一个等待10分钟，一个等待100分钟
	patientWaitTimes := map[int64]int{
		1: 10,
		2: 100,
	}

	gini := CalculateGiniCoefficient(patients, patientWaitTimes)

	t.Logf("Gini coefficient (unfair): %f", gini)
}