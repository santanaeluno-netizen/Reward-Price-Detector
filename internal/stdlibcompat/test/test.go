// Package test provides the assertion imported by the OCR dependency's tests.
package test

import "testing"

func FailOnError(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
