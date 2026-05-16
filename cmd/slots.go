package cmd

import (
	"database/sql"
	"fmt"

	"outpatient-matching-scheduler/db"

	"github.com/spf13/cobra"
)

var slotsCmd = &cobra.Command{
	Use:   "slots",
	Short: "查询号源剩余情况",
	Long:  `查询指定日期和科室的号源剩余情况`,
	RunE:  runSlots,
}

var (
	slotsDate       string
	slotsDepartment string
)

func init() {
	rootCmd.AddCommand(slotsCmd)
	slotsCmd.Flags().StringVar(&slotsDate, "date", "", "号源日期 (YYYY-MM-DD)")
	slotsCmd.Flags().StringVar(&slotsDepartment, "department", "", "科室名称（可选）")
}

func runSlots(cmd *cobra.Command, args []string) error {
	if slotsDate == "" {
		return fmt.Errorf("请指定日期: --date YYYY-MM-DD")
	}

	dbPath, _ := cmd.Flags().GetString("db")
	if err := db.InitDB(dbPath); err != nil {
		return fmt.Errorf("初始化数据库失败: %w", err)
	}
	defer db.Close()

	return querySlots(slotsDate, slotsDepartment)
}

func querySlots(date, department string) error {
	dbConn := db.GetDB()

	var rows *sql.Rows
	var err error

	if department != "" {
		rows, err = dbConn.Query(`
			SELECT s.slot_id, d.name, s.time, s.total_capacity, s.remaining_capacity,
				   (s.total_capacity - s.remaining_capacity) as used_capacity,
				   ROUND(CAST(s.total_capacity - s.remaining_capacity AS FLOAT) / s.total_capacity * 100, 1) as utilization_rate
			FROM appointment_slot s
			JOIN department d ON s.department_id = d.department_id
			WHERE s.date = ? AND d.name = ?
			ORDER BY s.time
		`, date, department)
	} else {
		rows, err = dbConn.Query(`
			SELECT s.slot_id, d.name, s.time, s.total_capacity, s.remaining_capacity,
				   (s.total_capacity - s.remaining_capacity) as used_capacity,
				   ROUND(CAST(s.total_capacity - s.remaining_capacity AS FLOAT) / s.total_capacity * 100, 1) as utilization_rate
			FROM appointment_slot s
			JOIN department d ON s.department_id = d.department_id
			WHERE s.date = ?
			ORDER BY d.name, s.time
		`, date)
	}

	if err != nil {
		return fmt.Errorf("查询号源失败: %w", err)
	}
	defer rows.Close()

	fmt.Printf("\n=== %s 号源情况 ===\n", date)
	if department != "" {
		fmt.Printf("科室: %s\n", department)
	}
	fmt.Println("号源ID | 科室 | 时段 | 总量 | 剩余 | 已用 | 使用率")
	fmt.Println("--------|------|------|------|------|------|------")

	totalRemaining := 0
	totalCapacity := 0

	for rows.Next() {
		var slotID int64
		var deptName, time string
		var totalCap, remainingCap, usedCap int
		var utilizationRate float64

		if err := rows.Scan(&slotID, &deptName, &time, &totalCap, &remainingCap, &usedCap, &utilizationRate); err != nil {
			continue
		}

		// 计算使用率颜色（简单用文字表示）
		rateInfo := ""
		if utilizationRate >= 90 {
			rateInfo = "紧张"
		} else if utilizationRate >= 70 {
			rateInfo = "一般"
		} else {
			rateInfo = "充足"
		}

		fmt.Printf("%d | %s | %s | %d | %d | %d | %.1f%% [%s]\n",
			slotID, deptName, time, totalCap, remainingCap, usedCap, utilizationRate, rateInfo)

		totalRemaining += remainingCap
		totalCapacity += totalCap
	}

	fmt.Println("--------|------|------|------|------|------|------")
	fmt.Printf("总计: 剩余 %d / 总量 %d\n", totalRemaining, totalCapacity)
	if totalCapacity > 0 {
		overallRate := float64(totalCapacity-totalRemaining) / float64(totalCapacity) * 100
		fmt.Printf("整体使用率: %.1f%%\n", overallRate)
	}

	return nil
}