package domain

import (
	"errors"
	"fmt"
)

var ErrBatchNotFound = errors.New("batch not found")

type ValidationError struct {
	Field string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("invalid field: %s", e.Field)
}
