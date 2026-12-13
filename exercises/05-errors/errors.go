// Package errs covers Week 4: errors as values, wrapping with %w,
// sentinel errors, custom error types, errors.Is and errors.As.
package errs

import "errors"

// ErrNotFound is a sentinel error. Callers check it with errors.Is.
var ErrNotFound = errors.New("not found")

// ValidationError is a custom error type carrying structured details.
// Callers extract it with errors.As.
type ValidationError struct {
	Field string
	Msg   string
}

// Error makes *ValidationError satisfy the error interface.
// Format: "<Field>: <Msg>"
func (e *ValidationError) Error() string {
	// TODO
	return ""
}

// UserStore is a tiny in-memory store.
type UserStore struct {
	users map[int]string
}

// NewUserStore returns a store pre-filled with users.
func NewUserStore(users map[int]string) *UserStore {
	return &UserStore{users: users}
}

// Get returns the user's name. For a missing id it must return an error
// that wraps ErrNotFound AND mentions the id, e.g. "user 42: not found".
// Hint: fmt.Errorf("user %d: %w", id, ErrNotFound)
func (s *UserStore) Get(id int) (string, error) {
	// TODO
	return "", nil
}

// ParseAge converts s to an age. Return a *ValidationError with
// Field "age" when s is not an integer (Msg "must be a number") or is
// outside 0..150 (Msg "out of range").
func ParseAge(s string) (int, error) {
	// TODO (hint: strconv.Atoi)
	return 0, nil
}

// Describe turns any error from the functions above into a user-facing
// message, by inspecting it (NOT by comparing err.Error() strings):
//   - nil                        -> "ok"
//   - wraps ErrNotFound          -> "missing"
//   - is/wraps *ValidationError  -> "invalid <Field>"
//   - anything else              -> "internal error"
func Describe(err error) string {
	// TODO
	return ""
}
