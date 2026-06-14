package cli

import (
	"github.com/spf13/cobra"
)

// SubmitRow is the flat record used for rendering a submit response.
type SubmitRow struct {
	Token   string `json:"token"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

func (a *App) submitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "submit <url>",
		Short: "Submit a paper URL for AI review",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			paperURL := args[0]
			a.progressf("submitting %s...", paperURL)
			r, err := a.client.Submit(cmd.Context(), paperURL)
			if err != nil {
				return codeError(exitError, err)
			}
			row := SubmitRow{
				Token:   r.Token,
				Status:  r.Status,
				Message: r.Message,
			}
			return a.render([]SubmitRow{row})
		},
	}
}
