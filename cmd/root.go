package cmd

import (
	"log"
	"os"
	"path/filepath"

	"git.elitepro.ltd/micro-services/template/internal/bootstrap"
	"git.elitepro.ltd/micro-services/template/internal/flags"
	"github.com/spf13/cobra"
)

var (
	baseName = filepath.Base(os.Args[0])
	rootCmd  = &cobra.Command{
		Use: baseName,
		Run: func(cmd *cobra.Command, args []string) {
			bootstrap.Run()
		},
	}
)

func init() {
	rootCmd.PersistentFlags().BoolVar(&flags.AutoCreateDefaultData, "default", false, "是否自動建立預設資料")
	rootCmd.PersistentFlags().BoolVar(&flags.AutoMigrate, "am", false, "是否啟用自動遷移")
	rootCmd.PersistentFlags().StringVarP(&flags.Env, "env", "e", ".env", "env 文件名稱")

	rootCmd.AddCommand(configCmd)
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		log.Fatal(err)
	}
}
