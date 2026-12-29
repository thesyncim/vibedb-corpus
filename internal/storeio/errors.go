package storeio

import "errors"

// ErrInvalidWrite reports invalid writer or lock arguments.
var ErrInvalidWrite = errors.New("storeio: invalid write")
