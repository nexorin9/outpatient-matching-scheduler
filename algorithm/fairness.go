package algorithm

import (
	"math"
)

// FairnessMetrics 公平性指标结构
type FairnessMetrics struct {
	WaitTimeVariance float64 `json:"wait_time_variance"` // 等待时间方差
	MaxWaitTime      int     `json:"max_wait_time"`       // 最大等待时间
	AssignmentRate   float64 `json:"assignment_rate"`     // 分配率
	TotalPatients    int     `json:"total_patients"`      // 总患者数
	AssignedPatients int     `json:"assigned_patients"`   // 已分配患者数
}

// CalculateFairnessIndex 计算公平性指标
// assignments: 患者ID -> 分配的科室ID
// patients: 患者列表
// patientWaitTimes: 患者ID -> 等待时间（分钟）
func CalculateFairnessIndex(assignments map[int64]int64, patients []Patient, patientWaitTimes map[int64]int) FairnessMetrics {
	totalPatients := len(patients)
	if totalPatients == 0 {
		return FairnessMetrics{}
	}

	assignedPatients := len(assignments)
	assignmentRate := float64(assignedPatients) / float64(totalPatients)

	// 计算已分配患者的等待时间
	var totalWaitTime int
	var maxWaitTime int
	waitTimes := make([]float64, 0, assignedPatients)

	for patientID := range assignments {
		waitTime := patientWaitTimes[patientID]
		waitTimes = append(waitTimes, float64(waitTime))
		totalWaitTime += waitTime
		if waitTime > maxWaitTime {
			maxWaitTime = waitTime
		}
	}

	// 计算等待时间方差
	var waitTimeVariance float64
	if len(waitTimes) > 0 {
		meanWaitTime := float64(totalWaitTime) / float64(len(waitTimes))
		var sumSquaredDiff float64
		for _, wt := range waitTimes {
			diff := wt - meanWaitTime
			sumSquaredDiff += diff * diff
		}
		waitTimeVariance = sumSquaredDiff / float64(len(waitTimes))
	}

	return FairnessMetrics{
		WaitTimeVariance: math.Round(waitTimeVariance*100) / 100, // 保留两位小数
		MaxWaitTime:      maxWaitTime,
		AssignmentRate:  math.Round(assignmentRate*100) / 100,   // 保留两位小数
		TotalPatients:    totalPatients,
		AssignedPatients: assignedPatients,
	}
}

// CalculateGiniCoefficient 计算基尼系数（衡量分配公平性）
func CalculateGiniCoefficient(patients []Patient, patientWaitTimes map[int64]int) float64 {
	assigned := make([]float64, 0)
	for _, p := range patients {
		if wt, ok := patientWaitTimes[p.ID]; ok {
			assigned = append(assigned, float64(wt))
		}
	}

	if len(assigned) == 0 {
		return 0
	}

	// 计算基尼系数
	n := float64(len(assigned))
	var sum float64
	var sumSorted float64

	// 先排序
	for i := 0; i < len(assigned)-1; i++ {
		for j := i + 1; j < len(assigned); j++ {
			if assigned[j] < assigned[i] {
				assigned[i], assigned[j] = assigned[j], assigned[i]
			}
		}
	}

	for _, v := range assigned {
		sum += v
	}

	if sum == 0 {
		return 0
	}

	for i, v := range assigned {
		sumSorted += (float64(i) + 1) * v
	}

	gini := (2 * sumSorted) / (n * sum) - (n + 1) / n
	return math.Round(gini*100) / 100
}

// FairnessScore 综合公平性评分（0-100）
func (fm FairnessMetrics) FairnessScore() float64 {
	if fm.TotalPatients == 0 {
		return 0
	}

	// 分配率得分（40%）
	assignmentScore := fm.AssignmentRate * 40

	// 方差得分（30%）：方差越小得分越高，假设最大方差为10000分钟
	varianceScore := 30 * (1 - math.Min(fm.WaitTimeVariance, 10000)/10000)

	// 最大等待时间得分（30%）：最大等待时间越短得分越高，假设最大为480分钟（8小时）
	maxWaitScore := 30 * (1 - math.Min(float64(fm.MaxWaitTime), 480)/480)

	total := assignmentScore + varianceScore + maxWaitScore
	return math.Round(total*100) / 100
}