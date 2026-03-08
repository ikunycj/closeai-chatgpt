package cmd

import (
	"fmt"
	"github.com/dhbin/ai-connect/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"os"
	"runtime"
)

var (
	cfgFile string
	rootCmd = &cobra.Command{
		Use:   "closeai",
		Short: "closeai",
	}
)

func init() {
	cobra.OnInitialize(initialConfig)

	chatgptCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file (default is ./config.json)")
	chatgptCmd.PersistentFlags().BoolVarP(&mirror, "mirror", "", false, "启动chatgpt镜像")
	rootCmd.AddCommand(chatgptCmd)
	rootCmd.Version = fmt.Sprintf("%s %s %s %s %s", config.Version, runtime.GOOS, runtime.GOARCH, runtime.Version(), config.BuildTime)
}

func initialConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		viper.AddConfigPath(".")
		viper.AddConfigPath(home + "/.closeai")
		viper.SetConfigType("json")
		viper.SetConfigName("config")

		viper.AutomaticEnv()

		if err := viper.ReadInConfig(); err != nil {
			cobra.CheckErr(err.Error())
		}
		config.Init()
	}
}

func Execute() {
	err := rootCmd.Execute()
	cobra.CheckErr(err)
}
