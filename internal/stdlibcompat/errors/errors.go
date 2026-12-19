// Package errors implements the four calls used by the OCR adapter using
// only the Go standard library. No external error logger or stack tracking.
package errors

import (
	"errors"
	"fmt"
)

func Errorf(format string, args ...any) error { return fmt.Errorf(format, args...) }
func Wrap(err error) error                    { return err }
func Join(errs ...error) error                { return errors.Join(errs...) }
func New(msg string) error                    { return errors.New(msg) }
