package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	var lang string
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search Feedbooks for ebooks",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(20)
			a.progressf("searching for %q...", args[0])
			books, err := a.client.Search(cmd.Context(), args[0], lang)
			if err != nil {
				return mapFetchErr(err)
			}
			if n > 0 && n < len(books) {
				books = books[:n]
			}
			return a.renderOrEmpty(books, len(books))
		},
	}
	cmd.Flags().StringVar(&lang, "lang", "en", "language filter (ISO 639-1)")
	return cmd
}
