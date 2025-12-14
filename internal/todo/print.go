package todo

import (
	"fmt"
	"os"
	"time"

	"github.com/mergestat/timediff"
)

func formatCreated(t time.Time) string {
	abs := t.Format(time.RFC3339)
	rel := timediff.TimeDiff(t)
	return fmt.Sprintf("%s (%s)", abs, rel)
}

func PrintTaskDetails(t Task) {
	fmt.Fprintf(os.Stdout, "ID:          %d\n", t.ID)
	fmt.Fprintf(os.Stdout, "Description: %s\n", t.Description)
	fmt.Fprintf(os.Stdout, "Created:     %s\n", formatCreated(t.CreatedAt))
	fmt.Fprintf(os.Stdout, "Completed:   %t\n", t.IsCompleted)
	fmt.Fprintf(os.Stdout, "Deleted:     %t\n", t.IsDeleted)
}
