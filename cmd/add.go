package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/martishin/golang-cli-todo-app/internal/todo"
	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add [description]",
	Short: "Add a new task",
	Long:  "Add a new task with the given description to the todo list.",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		desc := strings.Join(args, " ")
		task, err := svc.AddTask(desc)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error adding task:", err)
			return err
		}

		fmt.Fprintln(os.Stdout, "Task created:")
		todo.PrintTaskDetails(task)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
