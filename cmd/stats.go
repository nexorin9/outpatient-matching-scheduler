package cmd

import (
	"fmt"

	"outpatient-matching-scheduler/algorithm"
	"outpatient-matching-scheduler/db"
	"outpatient-matching-scheduler/models"

	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "统计公平指数",
	Long:  `计算并显示公平性指标统计`,
	RunE:  runStats,
}

var (
	statsDate string
)

func init() {
	rootCmd.AddCommand(statsCmd)
	statsCmd.Flags().StringVar(&statsDate, "date", "", "统计日期 (YYYY-MM-DD)")
}

func runStats(cmd *cobra.Command, args []string) error {
	dbPath, _ := cmd.Flags().GetString("db")

	// 初始化数据库
	if err := db.InitDB(dbPath); err != nil {
		return fmt.Errorf("初始化数据库失败: %w", err)
	}
	defer db.Close()

	// 如果指定了日期，从公平性历史中读取
	if statsDate != "" {
		return showStatsByDate(statsDate)
	}

	// 否则计算当前数据
	return showCurrentStats()
}

func showStatsByDate(date string) error {
	dbConn := db.GetDB()

	row := dbConn.QueryRow(`
		SELECT wait_time_variance, max_wait_time, assignment_rate, total_patients, assigned_patients
		FROM fairness_history WHERE date = ?
	`, date)

	var metrics models.FairnessMetrics
	err := row.Scan(&metrics.WaitTimeVariance, &metrics.MaxWaitTime, &metrics.AssignmentRate, &metrics.TotalPatients, &metrics.AssignedPatients)
	if err != nil {
		return fmt.Errorf("未找到日期 %s 的统计数据", date)
	}

	printMetrics(date, metrics)
	return nil
}

func showCurrentStats() error {
	dbConn := db.GetDB()

	// 获取所有已分配的患者
	rows, err := dbConn.Query(`
		SELECT r.patient_id, r.wait_time
		FROM appointment_record r
		WHERE r.status = 'assigned'
	`)
	if err != nil {
		return fmt.Errorf("查询失败: %w", err)
	}
	defer rows.Close()

	var waitTimes []int
	var totalPatients int
	for rows.Next() {
		var patientID int64
		var waitTime int
		if err := rows.Scan(&patientID, &waitTime); err != nil {
			continue
		}
		waitTimes = append(waitTimes, waitTime)
		totalPatients++
	}

	if totalPatients == 0 {
		fmt.Println("暂无分配数据")
		return nil
	}

	// 计算方差和最大值
	var sum, sumSq int64
	maxWait := 0
	for _, wt := range waitTimes {
		sum += int64(wt)
		sumSq += int64(wt * wt)
		if wt > maxWait {
			maxWait = wt
		}
	}

	n := float64(len(waitTimes))
	mean := float64(sum) / n
	variance := float64(sumSq)/n - mean*mean

	metrics := models.FairnessMetrics{
		WaitTimeVariance: variance,
		MaxWaitTime:      maxWait,
		AssignmentRate:   1.0,
		TotalPatients:    totalPatients,
		AssignedPatients: totalPatients,
	}

	printMetrics("当前", metrics)
	return nil
}

func printMetrics(date string, metrics models.FairnessMetrics) {
	fmt.Printf("\n=== %s 公平性指标 ===\n", date)
	fmt.Printf("总患者数: %d\n", metrics.TotalPatients)
	fmt.Printf("已分配: %d\n", metrics.AssignedPatients)
	fmt.Printf("分配率: %.2f%%\n", metrics.AssignmentRate*100)
	fmt.Printf("等待时间方差: %.2f\n", metrics.WaitTimeVariance)
	fmt.Printf("最大等待时间: %d 分钟\n", metrics.MaxWaitTime)

	// 计算公平性评分
	fairnessScore := (1 - metrics.WaitTimeVariance/10000) * 0.4 +
		metrics.AssignmentRate*0.4 +
		(1 - float64(metrics.MaxWaitTime)/480)*0.2
	if fairnessScore < 0 {
		fairnessScore = 0
	}
	if fairnessScore > 1 {
		fairnessScore = 1
	}
	fmt.Printf("\n综合公平性评分: %.1f/100\n", fairnessScore*100)
}

// Ensure algorithm package is used
var _ = algorithm.CalculateFairnessIndex