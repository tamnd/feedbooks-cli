package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) topCmd() *cobra.Command {
	var lang string
	cmd := &cobra.Command{
		Use:   "top",
		Short: "Top public-domain books on Feedbooks",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching top books (lang=%s)...", lang)
			books, err := a.client.Top(cmd.Context(), lang)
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

func (a *App) recentCmd() *cobra.Command {
	var lang string
	cmd := &cobra.Command{
		Use:   "recent",
		Short: "Newest public-domain books on Feedbooks",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching recent books (lang=%s)...", lang)
			books, err := a.client.Recent(cmd.Context(), lang)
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

func (a *App) featuredCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "featured",
		Short: "Featured books on Feedbooks",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching featured books...")
			books, err := a.client.Featured(cmd.Context())
			if err != nil {
				return mapFetchErr(err)
			}
			if n > 0 && n < len(books) {
				books = books[:n]
			}
			return a.renderOrEmpty(books, len(books))
		},
	}
}
