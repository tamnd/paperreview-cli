package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// ReviewRow is the flat record used for rendering a review.
type ReviewRow struct {
	Token   string `json:"token"`
	Status  string `json:"status"`
	Title   string `json:"title"`
	Score   string `json:"score"`
	Summary string `json:"summary"`
	Review  string `json:"review"`
}

func (a *App) reviewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "review <token>",
		Short: "Fetch a paper review by token",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			token := args[0]
			a.progressf("fetching review %s...", token)
			r, err := a.client.Review(cmd.Context(), token)
			if err != nil {
				return codeError(exitError, err)
			}
			row := ReviewRow{
				Token:   r.Token,
				Status:  r.Status,
				Title:   r.Title,
				Score:   fmt.Sprintf("%v", r.Score),
				Summary: trunc(r.Summary, 300),
				Review:  trunc(r.Review, 500),
			}
			return a.render([]ReviewRow{row})
		},
	}
}

// trunc truncates s to at most n runes, appending "..." if truncated.
func trunc(s string, n int) string {
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n-3]) + "..."
}
