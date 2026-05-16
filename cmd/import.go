package cmd

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"

	"outpatient-matching-scheduler/db"

	"github.com/spf13/cobra"
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "导入数据",
	Long:  `从 CSV 文件导入患者、科室或号源数据`,
	RunE:  runImport,
}

var (
	importType string
)

func init() {
	rootCmd.AddCommand(importCmd)
	importCmd.Flags().StringVar(&importType, "type", "", "数据类型: patients, departments, slots")
}

func runImport(cmd *cobra.Command, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("请指定 CSV 文件路径")
	}

	csvPath := args[0]

	importTypeVal, _ := cmd.Flags().GetString("type")
	if importTypeVal == "" {
		// 自动检测文件类型
		importTypeVal = detectCSVType(csvPath)
	}

	dbPath, _ := cmd.Flags().GetString("db")

	// 初始化数据库
	if err := db.InitDB(dbPath); err != nil {
		return fmt.Errorf("初始化数据库失败: %w", err)
	}
	defer db.Close()

	switch importTypeVal {
	case "patients":
		return importPatients(csvPath)
	case "departments":
		return importDepartments(csvPath)
	case "slots":
		return importSlots(csvPath)
	default:
		return fmt.Errorf("未知的数据类型: %s", importTypeVal)
	}
}

func detectCSVType(csvPath string) string {
	file, err := os.Open(csvPath)
	if err != nil {
		return ""
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil || len(records) < 2 {
		return ""
	}

	header := strings.ToLower(records[0][0])
	if strings.Contains(header, "patient") || strings.Contains(header, "name") && strings.Contains(header, "phone") {
		return "patients"
	} else if strings.Contains(header, "department") || strings.Contains(header, "capacity") {
		return "departments"
	} else if strings.Contains(header, "slot") || strings.Contains(header, "date") || strings.Contains(header, "time") {
		return "slots"
	}
	return ""
}

func importPatients(csvPath string) error {
	file, err := os.Open(csvPath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("读取 CSV 失败: %w", err)
	}

	dbConn := db.GetDB()
	successCount := 0
	failCount := 0

	for i, record := range records {
		if i == 0 {
			continue // 跳过表头
		}
		if len(record) < 4 {
			failCount++
			continue
		}

		name := record[0]
		phone := ""
		if len(record) > 1 {
			phone = record[1]
		}
		priorityScore := 0.0
		if len(record) > 2 {
			if v, err := strconv.ParseFloat(record[2], 64); err == nil {
				priorityScore = v
			}
		}

		_, err := dbConn.Exec(`
			INSERT INTO patient (name, phone, priority_score, status)
			VALUES (?, ?, ?, 'waiting')
		`, name, phone, priorityScore)
		if err != nil {
			failCount++
			continue
		}
		successCount++
	}

	fmt.Printf("\n=== 患者导入完成 ===\n")
	fmt.Printf("成功: %d\n", successCount)
	fmt.Printf("失败: %d\n", failCount)
	return nil
}

func importDepartments(csvPath string) error {
	file, err := os.Open(csvPath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("读取 CSV 失败: %w", err)
	}

	dbConn := db.GetDB()
	successCount := 0
	failCount := 0

	for i, record := range records {
		if i == 0 {
			continue // 跳过表头
		}
		if len(record) < 2 {
			failCount++
			continue
		}

		name := record[0]
		capacity := 10
		if len(record) > 1 {
			if v, err := strconv.Atoi(record[1]); err == nil {
				capacity = v
			}
		}
		openHours := ""
		if len(record) > 2 {
			openHours = record[2]
		}

		_, err := dbConn.Exec(`
			INSERT INTO department (name, capacity_per_hour, open_hours)
			VALUES (?, ?, ?)
		`, name, capacity, openHours)
		if err != nil {
			failCount++
			continue
		}
		successCount++
	}

	fmt.Printf("\n=== 科室导入完成 ===\n")
	fmt.Printf("成功: %d\n", successCount)
	fmt.Printf("失败: %d\n", failCount)
	return nil
}

func importSlots(csvPath string) error {
	file, err := os.Open(csvPath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("读取 CSV 失败: %w", err)
	}

	dbConn := db.GetDB()
	successCount := 0
	failCount := 0

	for i, record := range records {
		if i == 0 {
			continue // 跳过表头
		}
		if len(record) < 4 {
			failCount++
			continue
		}

		deptID, _ := strconv.ParseInt(record[0], 10, 64)
		date := record[1]
		time := record[2]
		capacity := 10
		if len(record) > 3 {
			if v, err := strconv.Atoi(record[3]); err == nil {
				capacity = v
			}
		}

		_, err := dbConn.Exec(`
			INSERT INTO appointment_slot (department_id, date, time, total_capacity, remaining_capacity)
			VALUES (?, ?, ?, ?, ?)
		`, deptID, date, time, capacity, capacity)
		if err != nil {
			failCount++
			continue
		}
		successCount++
	}

	fmt.Printf("\n=== 号源导入完成 ===\n")
	fmt.Printf("成功: %d\n", successCount)
	fmt.Printf("失败: %d\n", failCount)
	return nil
}