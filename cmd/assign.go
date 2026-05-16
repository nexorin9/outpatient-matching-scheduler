package cmd

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"

	"outpatient-matching-scheduler/algorithm"
	"outpatient-matching-scheduler/db"
	"outpatient-matching-scheduler/models"

	"github.com/spf13/cobra"
)

var assignCmd = &cobra.Command{
	Use:   "assign",
	Short: "执行门诊号源分配",
	Long:  `基于 Deferred Acceptance 稳定匹配算法执行门诊号源分配`,
	RunE:  runAssign,
}

var (
	assignDate       string
	assignDepartment string
)

func init() {
	rootCmd.AddCommand(assignCmd)
	assignCmd.Flags().StringVar(&assignDate, "date", "", "分配日期 (YYYY-MM-DD)")
	assignCmd.Flags().StringVar(&assignDepartment, "department", "", "指定科室名称（可选）")
}

func runAssign(cmd *cobra.Command, args []string) error {
	dbPath, _ := cmd.Flags().GetString("db")

	if assignDate == "" {
		return fmt.Errorf("必须指定日期: --date")
	}

	// 初始化数据库
	if err := db.InitDB(dbPath); err != nil {
		return fmt.Errorf("初始化数据库失败: %w", err)
	}
	defer db.Close()

	// 读取患者数据
	patients, err := loadPatients()
	if err != nil {
		return fmt.Errorf("读取患者数据失败: %w", err)
	}

	// 读取科室数据
	departments, err := loadDepartments()
	if err != nil {
		return fmt.Errorf("读取科室数据失败: %w", err)
	}

	// 读取患者偏好
	preferences, err := loadPreferences()
	if err != nil {
		return fmt.Errorf("读取患者偏好失败: %w", err)
	}

	// 转换为算法所需格式
	algoPatients := convertToAlgoPatients(patients, preferences)
	algoDepts := convertToAlgoDepartments(departments)

	// 执行稳定匹配算法
	assignments, err := algorithm.DeferredAcceptance(algoPatients, algoDepts)
	if err != nil {
		return fmt.Errorf("执行分配算法失败: %w", err)
	}

	// 保存分配结果
	assignedCount, err := saveAssignments(assignments, departments)
	if err != nil {
		return fmt.Errorf("保存分配结果失败: %w", err)
	}

	// 计算并保存公平指数
	patientWaitTimes := make(map[int64]int)
	for patientID := range assignments {
		patientWaitTimes[patientID] = 0 // 默认等待时间
	}
	metrics := algorithm.CalculateFairnessIndex(assignments, algoPatients, patientWaitTimes)
	saveFairnessMetrics(assignDate, metrics)

	// 输出结果
	fmt.Println("\n=== 分配完成 ===")
	fmt.Printf("总患者数: %d\n", len(patients))
	fmt.Printf("已分配: %d\n", assignedCount)
	fmt.Printf("未分配: %d\n", len(patients)-assignedCount)
	fmt.Printf("\n=== 公平性指标 ===\n")
	fmt.Printf("等待时间方差: %.2f\n", metrics.WaitTimeVariance)
	fmt.Printf("最大等待时间: %d 分钟\n", metrics.MaxWaitTime)
	fmt.Printf("分配率: %.2f%%\n", metrics.AssignmentRate*100)

	return nil
}

func loadPatients() ([]models.Patient, error) {
	dbConn := db.GetDB()
	rows, err := dbConn.Query(`
		SELECT patient_id, name, phone, registration_time, priority_score, status
		FROM patient WHERE status = 'waiting'
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patients []models.Patient
	for rows.Next() {
		var p models.Patient
		if err := rows.Scan(&p.PatientID, &p.Name, &p.Phone, &p.RegistrationTime, &p.PriorityScore, &p.Status); err != nil {
			return nil, err
		}
		patients = append(patients, p)
	}
	return patients, nil
}

func loadDepartments() ([]models.Department, error) {
	dbConn := db.GetDB()
	rows, err := dbConn.Query(`
		SELECT department_id, name, capacity_per_hour, open_hours
		FROM department
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var departments []models.Department
	for rows.Next() {
		var d models.Department
		if err := rows.Scan(&d.DepartmentID, &d.Name, &d.CapacityPerHour, &d.OpenHours); err != nil {
			return nil, err
		}
		departments = append(departments, d)
	}
	return departments, nil
}

// patientPreference maps patientID -> slice of department IDs in priority order
func loadPreferences() (map[int64][]int64, error) {
	dbConn := db.GetDB()
	rows, err := dbConn.Query(`
		SELECT patient_id, department_id, priority_order
		FROM patient_preference
		ORDER BY patient_id, priority_order
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	preferences := make(map[int64][]int64)
	for rows.Next() {
		var patientID, departmentID int64
		var priorityOrder int
		if err := rows.Scan(&patientID, &departmentID, &priorityOrder); err != nil {
			return nil, err
		}
		preferences[patientID] = append(preferences[patientID], departmentID)
	}

	return preferences, nil
}

func convertToAlgoPatients(patients []models.Patient, preferences map[int64][]int64) []algorithm.Patient {
	result := make([]algorithm.Patient, len(patients))
	for i, p := range patients {
		prefs := preferences[p.PatientID]
		if prefs == nil {
			prefs = []int64{}
		}
		result[i] = algorithm.Patient{
			ID:            p.PatientID,
			Preferences:   prefs,
			WaitTime:      0,
			PriorityScore: p.PriorityScore,
		}
	}
	return result
}

func convertToAlgoDepartments(departments []models.Department) []algorithm.Department {
	result := make([]algorithm.Department, len(departments))
	for i, d := range departments {
		result[i] = algorithm.Department{
			ID:       d.DepartmentID,
			Capacity: d.CapacityPerHour,
		}
	}
	return result
}

func saveAssignments(assignments map[int64]int64, departments []models.Department) (int, error) {
	dbConn := db.GetDB()

	assignedCount := 0
	for patientID, deptID := range assignments {
		// 查找可用号源
		var slotID int64
		row := dbConn.QueryRow(`
			SELECT slot_id FROM appointment_slot
			WHERE department_id = ? AND remaining_capacity > 0
			LIMIT 1
		`, deptID)
		if err := row.Scan(&slotID); err != nil {
			log.Printf("警告: 患者 %d 分配到科室 %d 但找不到可用号源", patientID, deptID)
			continue
		}

		// 更新号源剩余容量
		_, err := dbConn.Exec(`
			UPDATE appointment_slot SET remaining_capacity = remaining_capacity - 1
			WHERE slot_id = ?
		`, slotID)
		if err != nil {
			log.Printf("更新号源失败: %v", err)
		}

		// 插入预约记录
		_, err = dbConn.Exec(`
			INSERT INTO appointment_record (patient_id, slot_id, wait_time, status)
			VALUES (?, ?, ?, 'assigned')
		`, patientID, slotID, 0)
		if err != nil {
			log.Printf("插入预约记录失败: %v", err)
			continue
		}

		// 更新患者状态
		_, err = dbConn.Exec(`
			UPDATE patient SET status = 'assigned' WHERE patient_id = ?
		`, patientID)
		if err != nil {
			log.Printf("更新患者状态失败: %v", err)
		}

		assignedCount++
	}

	return assignedCount, nil
}

func saveFairnessMetrics(date string, metrics algorithm.FairnessMetrics) {
	dbConn := db.GetDB()
	_, err := dbConn.Exec(`
		INSERT INTO fairness_history (date, wait_time_variance, max_wait_time, assignment_rate, total_patients, assigned_patients)
		VALUES (?, ?, ?, ?, ?, ?)
	`, date, metrics.WaitTimeVariance, metrics.MaxWaitTime, metrics.AssignmentRate, metrics.TotalPatients, metrics.AssignedPatients)
	if err != nil {
		log.Printf("保存公平性指标失败: %v", err)
	}
}

// suppress unused import error
var _ = sql.ErrNoRows

// suppress unused function warning
var _ = strconv.FormatInt