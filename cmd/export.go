package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"

	"outpatient-matching-scheduler/db"
	"outpatient-matching-scheduler/models"

	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "导出数据",
	Long:  `导出分配结果为 JSON 或 CSV 格式`,
	RunE:  runExport,
}

var (
	exportType string
)

func init() {
	rootCmd.AddCommand(exportCmd)
	exportCmd.Flags().StringVar(&exportType, "type", "json", "导出类型: json, csv")
}

func runExport(cmd *cobra.Command, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("请指定输出文件路径")
	}

	outputPath := args[0]
	exportTypeVal, _ := cmd.Flags().GetString("type")

	dbPath, _ := cmd.Flags().GetString("db")

	// 初始化数据库
	if err := db.InitDB(dbPath); err != nil {
		return fmt.Errorf("初始化数据库失败: %w", err)
	}
	defer db.Close()

	switch exportTypeVal {
	case "json":
		return exportToJSON(outputPath)
	case "csv":
		return exportToCSV(outputPath)
	default:
		return fmt.Errorf("未知导出类型: %s", exportTypeVal)
	}
}

type exportRecord struct {
	RecordID     int64  `json:"record_id"`
	PatientID    int64  `json:"patient_id"`
	PatientName  string `json:"patient_name"`
	DepartmentID int64  `json:"department_id"`
	Department   string `json:"department"`
	SlotID       int64  `json:"slot_id"`
	Date         string `json:"date"`
	Time         string `json:"time"`
	AssignedTime string `json:"assigned_time"`
	WaitTime     int    `json:"wait_time"`
	Status       string `json:"status"`
}

func exportToJSON(outputPath string) error {
	dbConn := db.GetDB()

	rows, err := dbConn.Query(`
		SELECT r.record_id, r.patient_id, p.name, s.department_id, d.name,
		       r.slot_id, s.date, s.time, r.assigned_time, r.wait_time, r.status
		FROM appointment_record r
		JOIN patient p ON r.patient_id = p.patient_id
		JOIN appointment_slot s ON r.slot_id = s.slot_id
		JOIN department d ON s.department_id = d.department_id
		ORDER BY r.assigned_time DESC
	`)
	if err != nil {
		return fmt.Errorf("查询失败: %w", err)
	}
	defer rows.Close()

	var records []exportRecord
	for rows.Next() {
		var rec exportRecord
		if err := rows.Scan(&rec.RecordID, &rec.PatientID, &rec.PatientName, &rec.DepartmentID,
			&rec.Department, &rec.SlotID, &rec.Date, &rec.Time, &rec.AssignedTime, &rec.WaitTime, &rec.Status); err != nil {
			continue
		}
		records = append(records, rec)
	}

	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("JSON 序列化失败: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	fmt.Printf("\n=== 导出完成 ===\n")
	fmt.Printf("文件: %s\n", outputPath)
	fmt.Printf("记录数: %d\n", len(records))
	return nil
}

func exportToCSV(outputPath string) error {
	dbConn := db.GetDB()

	rows, err := dbConn.Query(`
		SELECT r.record_id, r.patient_id, p.name, s.department_id, d.name,
		       r.slot_id, s.date, s.time, r.assigned_time, r.wait_time, r.status
		FROM appointment_record r
		JOIN patient p ON r.patient_id = p.patient_id
		JOIN appointment_slot s ON r.slot_id = s.slot_id
		JOIN department d ON s.department_id = d.department_id
		ORDER BY r.assigned_time DESC
	`)
	if err != nil {
		return fmt.Errorf("查询失败: %w", err)
	}
	defer rows.Close()

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入表头
	writer.Write([]string{"record_id", "patient_id", "patient_name", "department_id", "department",
		"slot_id", "date", "time", "assigned_time", "wait_time", "status"})

	count := 0
	for rows.Next() {
		var rec struct {
			RecordID     int64
			PatientID    int64
			PatientName  string
			DepartmentID int64
			Department   string
			SlotID       int64
			Date         string
			Time         string
			AssignedTime string
			WaitTime     int
			Status       string
		}
		if err := rows.Scan(&rec.RecordID, &rec.PatientID, &rec.PatientName, &rec.DepartmentID,
			&rec.Department, &rec.SlotID, &rec.Date, &rec.Time, &rec.AssignedTime, &rec.WaitTime, &rec.Status); err != nil {
			continue
		}
		writer.Write([]string{
			fmt.Sprintf("%d", rec.RecordID),
			fmt.Sprintf("%d", rec.PatientID),
			rec.PatientName,
			fmt.Sprintf("%d", rec.DepartmentID),
			rec.Department,
			fmt.Sprintf("%d", rec.SlotID),
			rec.Date,
			rec.Time,
			rec.AssignedTime,
			fmt.Sprintf("%d", rec.WaitTime),
			rec.Status,
		})
		count++
	}

	fmt.Printf("\n=== 导出完成 ===\n")
	fmt.Printf("文件: %s\n", outputPath)
	fmt.Printf("记录数: %d\n", count)
	return nil
}

func init() {
	// Prevent unused import error
	var _ models.FairnessMetrics
}