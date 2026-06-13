package cli

import (
	"errors"

	"github.com/tamnd/feedbooks-cli/feedbooks"
)

func isNotFound(err error) bool {
	return errors.Is(err, feedbooks.ErrNotFound)
}
