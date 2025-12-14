package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete [taskID]",
	Short: "Mark a task as deleted",
	Long:  "Mark the task with the given ID as deleted.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid task id:", args[0])
			return err
		}
		if err := svc.DeleteTask(id); err != nil {
			fmt.Fprintln(os.Stderr, "error deleting task:", err)
			return err
		}

		task, err := svc.GetTaskByID(id)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error fetching updated task:", err)
			return err
		}

		fmt.Fprintf(os.Stdout, "Task %d deleted\n", task.ID)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
