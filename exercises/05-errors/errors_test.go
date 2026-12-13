package errs

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestGet(t *testing.T) {
	s := NewUserStore(map[int]string{1: "ana"})
	if name, err := s.Get(1); err != nil || name != "ana" {
		t.Errorf("Get(1) = %q, %v", name, err)
	}
	_, err := s.Get(42)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get(42) err = %v, want something wrapping ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), "42") {
		t.Errorf("error %q should mention the id", err)
	}
}

func TestParseAge(t *testing.T) {
	if age, err := ParseAge("30"); err != nil || age != 30 {
		t.Errorf("ParseAge(30) = %d, %v", age, err)
	}
	for in, msg := range map[string]string{"abc": "must be a number", "-1": "out of range", "200": "out of range"} {
		_, err := ParseAge(in)
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Errorf("ParseAge(%q) err = %v, want *ValidationError", in, err)
			continue
		}
		if ve.Field != "age" || ve.Msg != msg {
			t.Errorf("ParseAge(%q) = %+v, want Field age, Msg %q", in, ve, msg)
		}
		if ve.Error() != "age: "+msg {
			t.Errorf("Error() = %q", ve.Error())
		}
	}
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{nil, "ok"},
		{ErrNotFound, "missing"},
		{fmt.Errorf("loading profile: %w", fmt.Errorf("user 7: %w", ErrNotFound)), "missing"},
		{&ValidationError{Field: "email", Msg: "bad"}, "invalid email"},
		{fmt.Errorf("signup: %w", &ValidationError{Field: "age", Msg: "x"}), "invalid age"},
		{errors.New("disk on fire"), "internal error"},
	}
	for _, tt := range tests {
		if got := Describe(tt.err); got != tt.want {
			t.Errorf("Describe(%v) = %q, want %q", tt.err, got, tt.want)
		}
	}
}
