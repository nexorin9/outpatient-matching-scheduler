package cmd

import (
	"fmt"

	"outpatient-matching-scheduler/db"
	"outpatient-matching-scheduler/models"

	"github.com/spf13/cobra"
)

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "查询分配结果",
	Long:  `根据患者ID、日期或科室查询分配结果`,
	RunE:  runQuery,
}

var (
	queryPatientID  int64
	queryDate       string
	queryDepartment string
)

func init() {
	rootCmd.AddCommand(queryCmd)
	queryCmd.Flags().Int64Var(&queryPatientID, "patient-id", 0, "患者ID")
	queryCmd.Flags().StringVar(&queryDate, "date", "", "分配日期 (YYYY-MM-DD)")
	queryCmd.Flags().StringVar(&queryDepartment, "department", "", "科室名称")
}

func runQuery(cmd *cobra.Command, args []string) error {
	dbPath, _ := cmd.Flags().GetString("db")

	// 初始化数据库
	if err := db.InitDB(dbPath); err != nil {
		return fmt.Errorf("初始化数据库失败: %w", err)
	}
	defer db.Close()

	if queryPatientID > 0 {
		return queryByPatientID(queryPatientID)
	} else if queryDate != "" {
		return queryByDate(queryDate)
	} else if queryDepartment != "" {
		return queryByDepartment(queryDepartment)
	}

	return fmt.Errorf("请指定查询条件: --patient-id, --date 或 --department")
}

func queryByPatientID(patientID int64) error {
	dbConn := db.GetDB()

	row := dbConn.QueryRow(`
		SELECT r.record_id, r.patient_id, p.name, r.slot_id, r.assigned_time, r.wait_time, r.status
		FROM appointment_record r
		JOIN patient p ON r.patient_id = p.patient_id
		WHERE r.patient_id = ?
	`, patientID)

	var record models.AppointmentRecord
	var patientName string
	err := row.Scan(&record.RecordID, &record.PatientID, &patientName, &record.SlotID, &record.AssignedTime, &record.WaitTime, &record.Status)
	if err != nil {
		return fmt.Errorf("未找到患者 %d 的分配记录", patientID)
	}

	fmt.Println("\n=== 分配结果 ===")
	fmt.Printf("记录ID: %d\n", record.RecordID)
	fmt.Printf("患者ID: %d\n", record.PatientID)
	fmt.Printf("患者姓名: %s\n", patientName)
	fmt.Printf("号源ID: %d\n", record.SlotID)
	fmt.Printf("分配时间: %s\n", record.AssignedTime)
	fmt.Printf("等待时间: %d 分钟\n", record.WaitTime)
	fmt.Printf("状态: %s\n", record.Status)

	return nil
}

func queryByDate(date string) error {
	dbConn := db.GetDB()

	rows, err := dbConn.Query(`
		SELECT r.record_id, r.patient_id, p.name, r.slot_id, s.department_id, d.name, r.assigned_time, r.wait_time, r.status
		FROM appointment_record r
		JOIN patient p ON r.patient_id = p.patient_id
		JOIN appointment_slot s ON r.slot_id = s.slot_id
		JOIN department d ON s.department_id = d.department_id
		WHERE DATE(r.assigned_time) = ?
		ORDER BY r.assigned_time
	`, date)
	if err != nil {
		return fmt.Errorf("查询失败: %w", err)
	}
	defer rows.Close()

	fmt.Printf("\n=== %s 分配结果 ===\n", date)
	fmt.Println("记录ID | 患者ID | 患者姓名 | 科室 | 分配时间 | 等待时间 | 状态")
	fmt.Println("--------|--------|----------|------|----------|----------|------")

	count := 0
	for rows.Next() {
		var recordID, patientID, slotID, deptID int64
		var patientName, deptName, assignedTime, status string
		var waitTime int
		if err := rows.Scan(&recordID, &patientID, &patientName, &slotID, &deptID, &deptName, &assignedTime, &waitTime, &status); err != nil {
			continue
		}
		fmt.Printf("%d | %d | %s | %s | %s | %d分钟 | %s\n", recordID, patientID, patientName, deptName, assignedTime, waitTime, status)
		count++
	}

	fmt.Printf("\n总计: %d 条记录\n", count)
	return nil
}

func queryByDepartment(deptName string) error {
	dbConn := db.GetDB()

	rows, err := dbConn.Query(`
		SELECT r.record_id, r.patient_id, p.name, r.slot_id, d.name, r.assigned_time, r.wait_time, r.status
		FROM appointment_record r
		JOIN patient p ON r.patient_id = p.patient_id
		JOIN appointment_slot s ON r.slot_id = s.slot_id
		JOIN department d ON s.department_id = d.department_id
		WHERE d.name = ?
		ORDER BY r.assigned_time DESC
	`, deptName)
	if err != nil {
		return fmt.Errorf("查询失败: %w", err)
	}
	defer rows.Close()

	fmt.Printf("\n=== 科室: %s 分配结果 ===\n", deptName)
	fmt.Println("记录ID | 患者ID | 患者姓名 | 号源ID | 分配时间 | 等待时间 | 状态")
	fmt.Println("--------|--------|----------|--------|----------|----------|------")

	count := 0
	for rows.Next() {
		var recordID, patientID, slotID int64
		var patientName, assignedTime, status string
		var waitTime int
		if err := rows.Scan(&recordID, &patientID, &patientName, &slotID, &assignedTime, &waitTime, &status); err != nil {
			continue
		}
		fmt.Printf("%d | %d | %s | %d | %s | %d分钟 | %s\n", recordID, patientID, patientName, slotID, assignedTime, waitTime, status)
		count++
	}

	fmt.Printf("\n总计: %d 条记录\n", count)
	return nil
}