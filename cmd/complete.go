package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

// completeCmd represents the complete command
var completeCmd = &cobra.Command{
	Use:   "complete [taskID]",
	Short: "Mark a task as completed",
	Long:  "Mark the task with the given ID as completed.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid task id:", args[0])
			return err
		}
		if err := svc.CompleteTask(id); err != nil {
			fmt.Fprintln(os.Stderr, "error completing task:", err)
			return err
		}

		task, err := svc.GetTaskByID(id)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error fetching updated task:", err)
			return err
		}

		fmt.Fprintf(os.Stdout, "Task %d completed\n", task.ID)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(completeCmd)
}
