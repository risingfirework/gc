package postgres

import (
	"bytes"
	"testing"
)

func TestNonNullBytesConvertsNilToEmptyBytea(t *testing.T) {
	got := nonNullBytes(nil)
	if got == nil {
		t.Fatal("nil ciphertext must become a non-nil empty slice so pgx writes an empty bytea instead of NULL")
	}
	if !bytes.Equal(got, []byte{}) {
		t.Fatalf("unexpected value: %v", got)
	}
}

func TestNonNullBytesKeepsValue(t *testing.T) {
	value := []byte{1, 2, 3}
	if got := nonNullBytes(value); !bytes.Equal(got, value) {
		t.Fatalf("value changed: got %v want %v", got, value)
	}
}
