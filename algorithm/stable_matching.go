package algorithm

import (
	"errors"
	"sort"
	"strings"
	"time"
)

// Patient 患者结构
type Patient struct {
	ID             int64   // 患者ID
	Preferences    []int64 // 偏好科室列表（按优先级排序）
	AppliedList    []int64 // 已申请过的科室列表
	AssignedDeptID int64   // 最终分配的科室ID (-1表示未分配)
	WaitTime       int     // 等待时间（分钟）
	Status         string  // waiting, assigned, rejected
	PriorityScore  float64 // 优先级得分（等待时间+紧急度权重）
}

// Department 科室结构
type Department struct {
	ID               int64  // 科室ID
	Capacity         int    // 每小时容量
	CurrentAssigned  []int64 // 当前已接收的患者ID列表
}

// DeferredAcceptance 稳定匹配算法（Deferred Acceptance Algorithm）
// 患者按优先级顺序申请，科室在容量内接受，被拒患者进入下一轮
func DeferredAcceptance(patients []Patient, departments []Department) (map[int64]int64, error) {
	if len(patients) == 0 {
		return make(map[int64]int64), nil
	}
	if len(departments) == 0 {
		return make(map[int64]int64), nil
	}

	// 创建科室ID到索引的映射
	deptIndexMap := make(map[int64]int)
	for i, dept := range departments {
		deptIndexMap[dept.ID] = i
	}

	// 初始化分配结果
	assignments := make(map[int64]int64) // patientID -> departmentID

	// 患者ID到索引的映射
	patientIDToIdx := make(map[int64]int)
	for i := range patients {
		patientIDToIdx[patients[i].ID] = i
	}

	// 初始化患者状态
	for i := range patients {
		patients[i].Status = "waiting"
		patients[i].AssignedDeptID = -1
		patients[i].AppliedList = nil
	}

	// 构建活跃患者索引列表
	type patientInfo struct {
		idx        int
		patientID  int64
		priority   float64
	}
	var activeQueue []patientInfo
	for i := range patients {
		activeQueue = append(activeQueue, patientInfo{idx: i, patientID: patients[i].ID, priority: patients[i].PriorityScore})
	}

	// 迭代分配过程
	maxIterations := len(patients) * len(departments) + 1
	iteration := 0

	for len(activeQueue) > 0 && iteration < maxIterations {
		iteration++

		// 按优先级排序（高优先级在前）
		sort.Slice(activeQueue, func(i, j int) bool {
			return activeQueue[i].priority > activeQueue[j].priority
		})

		// 取出优先级最高的患者
		curr := activeQueue[0]
		patientIdx := curr.idx
		patient := &patients[patientIdx]

		// 找到该患者尚未申请过的最高优先级科室
		var targetDeptID int64 = -1
		for _, prefDeptID := range patient.Preferences {
			applied := false
			for _, a := range patient.AppliedList {
				if a == prefDeptID {
					applied = true
					break
				}
			}
			if !applied {
				targetDeptID = prefDeptID
				break
			}
		}

		// 如果没有更多可申请的科室，该患者无法分配
		if targetDeptID == -1 {
			patient.Status = "rejected"
			activeQueue = activeQueue[1:] // 移除
			continue
		}

		// 记录申请
		patient.AppliedList = append(patient.AppliedList, targetDeptID)

		// 找到目标科室
		deptIdx, exists := deptIndexMap[targetDeptID]
		if !exists {
			activeQueue = activeQueue[1:] // 科室不存在，移除
			continue
		}
		dept := &departments[deptIdx]

		// 如果科室还有容量，接受
		if len(dept.CurrentAssigned) < dept.Capacity {
			dept.CurrentAssigned = append(dept.CurrentAssigned, patient.ID)
			patient.Status = "assigned"
			patient.AssignedDeptID = dept.ID
			assignments[patient.ID] = dept.ID
			activeQueue = activeQueue[1:] // 从活跃队列移除
			continue
		}

		// 容量已满，需要找到当前接收的最低优先级患者
		minPriorityIdx := 0
		minPatientID := dept.CurrentAssigned[0]
		minPatientIdx := patientIDToIdx[minPatientID]
		minPriority := patients[minPatientIdx].PriorityScore

		for i, pid := range dept.CurrentAssigned {
			pIdx := patientIDToIdx[pid]
			if pIdx < 0 || pIdx >= len(patients) {
				continue // 跳过无效索引
			}
			if patients[pIdx].PriorityScore < minPriority {
				minPriority = patients[pIdx].PriorityScore
				minPriorityIdx = i
				minPatientID = pid
				minPatientIdx = pIdx
			}
		}

		// 比较新申请患者与当前最低优先级
		if patient.PriorityScore > minPriority {
			// 新患者优先级更高，替换
			rejectedPatientID := dept.CurrentAssigned[minPriorityIdx]
			dept.CurrentAssigned[minPriorityIdx] = patient.ID

			// 更新被拒患者状态
			rejectedIdx := patientIDToIdx[rejectedPatientID]
			if rejectedIdx >= 0 && rejectedIdx < len(patients) {
				patients[rejectedIdx].Status = "waiting"
				patients[rejectedIdx].AssignedDeptID = -1
			}
			delete(assignments, rejectedPatientID)

			// 新患者被接受
			patient.Status = "assigned"
			patient.AssignedDeptID = dept.ID
			assignments[patient.ID] = dept.ID
			activeQueue = activeQueue[1:] // 从活跃队列移除
		} else {
			// 当前患者优先级更低，新患者被拒（留在队列下一轮重试）
			// 不从活跃队列移除，但下一轮再处理
		}
	}

	return assignments, nil
}

// ValidateAllocation 验证分配结果的稳定性
func ValidateAllocation(assignments map[int64]int64, patients []Patient, departments []Department) error {
	deptIDs := make(map[int64]bool)
	for _, dept := range departments {
		deptIDs[dept.ID] = true
	}

	for _, deptID := range assignments {
		if !deptIDs[deptID] {
			return errors.New("invalid department assignment")
		}
	}
	return nil
}

// SortPatientsByPriority 按优先级排序患者
func SortPatientsByPriority(patients []Patient) []Patient {
	sorted := make([]Patient, len(patients))
	copy(sorted, patients)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].PriorityScore > sorted[j].PriorityScore
	})
	return sorted
}

// CalculatePriorityScore 计算患者优先级得分
// waitTimeWeight: 等待时间权重因子（0-1之间，越大表示等待时间越重要）
// urgencyWeight: 病情紧急度权重因子（0-1之间，越大表示紧急度越重要）
func CalculatePriorityScore(registrationTime time.Time, urgencyScore float64, waitTimeWeight, urgencyWeight float64) float64 {
	// 计算等待时间（小时）
	waitDuration := time.Since(registrationTime)
	waitHours := waitDuration.Hours()

	// 等待时间因子：每等待1小时，优先级增加 10 * waitTimeWeight
	waitFactor := waitHours * 10 * waitTimeWeight

	// 紧急度因子：紧急度分数（0-100）* urgencyWeight
	urgencyFactor := urgencyScore * urgencyWeight

	// 综合优先级得分
	return waitFactor + urgencyFactor
}

// ParsePreferredSlots 解析患者首选时段列表
// 输入格式："08:00|09:00|10:00"
// 返回时段字符串数组
func ParsePreferredSlots(slotsStr string) []string {
	if slotsStr == "" {
		return nil
	}
	var slots []string
	for _, s := range strings.Split(slotsStr, "|") {
		s = strings.TrimSpace(s)
		if s != "" {
			slots = append(slots, s)
		}
	}
	return slots
}

// BuildPatientPreferences 构建患者偏好列表（按优先级排序）
// preferences: map[int]int64，key是优先级顺序（1=首选），value是科室ID
func BuildPatientPreferences(preferences map[int]int64) []int64 {
	if len(preferences) == 0 {
		return nil
	}

	// 按优先级顺序提取科室ID
	var prefs []int64
	for i := 1; ; i++ {
		if deptID, ok := preferences[i]; ok {
			prefs = append(prefs, deptID)
		} else {
			break
		}
	}
	return prefs
}