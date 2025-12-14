package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/martishin/golang-cli-todo-app/internal/todo"
	"github.com/spf13/cobra"
)

// getCmd represents the get command
var getCmd = &cobra.Command{
	Use:   "get [taskID]",
	Short: "Show a single task",
	Long:  "Show all fields of a single task identified by its ID.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid task id:", args[0])
			return err
		}

		task, err := svc.GetTaskByID(id)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error getting task:", err)
			return err
		}

		todo.PrintTaskDetails(task)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
}
