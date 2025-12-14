package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mergestat/timediff"
	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Long:  "List all tasks in the todo list, including their status fields.",
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks, err := svc.GetAllTasks() // or svc.ListAll() if that's your name
		if err != nil {
			fmt.Fprintln(os.Stderr, "error listing tasks:", err)
			return err
		}

		if len(tasks) == 0 {
			fmt.Fprintln(os.Stdout, "No tasks.")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		// Header
		fmt.Fprintln(w, "ID\tDescription\tCreated\tCompleted\tDeleted")

		for _, t := range tasks {
			createdRel := timediff.TimeDiff(t.CreatedAt)
			fmt.Fprintf(
				w,
				"%d\t%s\t%s\t%t\t%t\n",
				t.ID,
				t.Description,
				createdRel,
				t.IsCompleted,
				t.IsDeleted,
			)
		}

		w.Flush()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
