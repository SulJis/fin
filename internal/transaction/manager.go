package transaction

import "context"

// Manager runs an application workflow atomically and passes the transaction through context.
type Manager interface {
	WithinTransaction(context.Context, func(context.Context) error) error
}
