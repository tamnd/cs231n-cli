package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) lecturesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lectures",
		Short: "List lectures from the course schedule",
		Long: `List lectures from the Stanford CS231n course schedule page.

Fetches https://cs231n.stanford.edu/schedule.html and returns one row
per lecture. Section dividers and discussion sessions are filtered out.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(0)
			a.progressf("fetching CS231n schedule...")
			lectures, err := a.client.Lectures(cmd.Context(), n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(lectures, len(lectures))
		},
	}
	return cmd
}
