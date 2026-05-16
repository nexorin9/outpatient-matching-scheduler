package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "matcher",
	Short: "门诊号源稳定匹配公平分配器",
	Long: `基于 Deferred Acceptance 稳定匹配算法的门诊号源分配工具
使「等待时间方差最小」而非「先到先得」
输出公平指数仪表盘 + CLI 查询工具，辅助门诊办决策`,
	Version: "1.0.0",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringP("db", "d", "./data/clinic.db", "数据库路径")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "详细输出")
}