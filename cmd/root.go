package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/martishin/golang-cli-todo-app/internal/todo"
	"github.com/spf13/cobra"
)

var (
	dataFile string
	svc      *todo.Service
	store    todo.Store
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "golang-cli-todo-app",
	Short: "CLI todo application",
	Long:  "A simple CLI todo application that stores tasks in a CSV file.",
}

func defaultDataFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "tasks.csv"
	}
	return filepath.Join(home, "tasks.csv")
}

func initService() {
	cs, err := todo.NewCSVStore(dataFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to initialize store:", err)
		os.Exit(1)
	}
	store = cs
	svc = todo.NewService(store)
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
	if store != nil {
		_ = store.Close()
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(
		&dataFile,
		"file",
		"f",
		defaultDataFile(),
		"path to tasks CSV file",
	)

	cobra.OnInitialize(initService)
}
