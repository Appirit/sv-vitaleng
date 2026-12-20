//go:build !windows

package pinentry

import "context"

// Hors Windows : pas encore de fenêtre native
func (d *Dialog) AskPIN(ctx context.Context, req Request) ([]byte, error) {
	return nil, ErrUnsupported
}
