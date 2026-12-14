// Package structs covers Week 2: structs, methods, pointer vs value
// receivers, constructors, encapsulation, and embedding.
package structs

import "errors"

// ErrInsufficientFunds is returned by Withdraw when the balance is too low.
var ErrInsufficientFunds = errors.New("insufficient funds")

// Rectangle is a plain value type.
type Rectangle struct {
	Width, Height float64
}

// Area returns Width * Height. (Value receiver: it doesn't mutate.)
func (r Rectangle) Area() float64 {
	// TODO
	return 0
}

// Scale multiplies both sides by f IN PLACE.
// TODO: this needs to mutate the receiver. Change the receiver type so the
// change sticks, and make sure you understand why.
func (r Rectangle) Scale(f float64) {
	r.Width *= f
	r.Height *= f
}

// Account has an unexported balance, so other packages can only change it
// through methods.
type Account struct {
	Owner   string
	balance int
}

// NewAccount is the conventional "constructor". It returns a pointer.
func NewAccount(owner string, initial int) *Account {
	// TODO
	return nil
}

// Balance returns the current balance.
func (a *Account) Balance() int {
	// TODO
	return 0
}

// Deposit adds amount (ignore amount <= 0).
func (a *Account) Deposit(amount int) {
	// TODO
}

// Withdraw subtracts amount, or returns ErrInsufficientFunds and leaves
// the balance unchanged.
func (a *Account) Withdraw(amount int) error {
	// TODO
	return nil
}

// Animal is embedded in Dog below.
type Animal struct {
	Name string
}

// Describe returns "<Name> is an animal".
func (a Animal) Describe() string {
	// TODO (hint: fmt.Sprintf)
	return ""
}

// Dog embeds Animal, so Dog gets Name and Describe() "for free".
type Dog struct {
	Animal
	Breed string
}

// Bark returns "<Name> the <Breed> says woof".
// Note how d.Name works even though Name lives on the embedded Animal.
func (d Dog) Bark() string {
	// TODO
	return ""
}
