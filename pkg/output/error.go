package output

import (
	"errors"
	"fmt"
)

func IsPrintable(err error) bool {
	var e *PrintableError
	return errors.As(err, &e)
}

type PrintableError struct {
	Err error
}

func (h *PrintableError) Error() string {
	return fmt.Sprintf("%v", h.Err)
}

func (h *PrintableError) Unwrap() error {
	return h.Err
}

func WrapPrintable(err error) error {
	if err == nil {
		return nil
	}
	return &PrintableError{Err: err}
}
