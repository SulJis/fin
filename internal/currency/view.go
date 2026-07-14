// Package currency contains stable currency display vocabulary shared across features.
package currency

// View identifies a currency for display and selection.
type View struct {
	Code   string
	Name   string
	Symbol string
}
