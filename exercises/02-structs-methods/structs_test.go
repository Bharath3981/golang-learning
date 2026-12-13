package structs

import (
	"errors"
	"testing"
)

func TestRectangle(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	if got := r.Area(); got != 12 {
		t.Errorf("Area() = %v, want 12", got)
	}
	r.Scale(2)
	if r.Width != 6 || r.Height != 8 {
		t.Errorf("after Scale(2) = %+v, want {Width:6 Height:8}", r)
	}
}

func TestAccount(t *testing.T) {
	a := NewAccount("ana", 100)
	if a == nil {
		t.Fatal("NewAccount returned nil")
	}
	if a.Owner != "ana" || a.Balance() != 100 {
		t.Fatalf("NewAccount = %+v, balance %d", a, a.Balance())
	}
	a.Deposit(50)
	a.Deposit(-10)
	if a.Balance() != 150 {
		t.Errorf("Balance after deposits = %d, want 150", a.Balance())
	}
	if err := a.Withdraw(200); !errors.Is(err, ErrInsufficientFunds) {
		t.Errorf("Withdraw(200) err = %v, want ErrInsufficientFunds", err)
	}
	if a.Balance() != 150 {
		t.Errorf("failed withdraw changed balance to %d", a.Balance())
	}
	if err := a.Withdraw(30); err != nil || a.Balance() != 120 {
		t.Errorf("Withdraw(30) = %v, balance %d, want nil, 120", err, a.Balance())
	}
}

func TestEmbedding(t *testing.T) {
	d := Dog{Animal: Animal{Name: "Rex"}, Breed: "beagle"}
	if got, want := d.Describe(), "Rex is an animal"; got != want {
		t.Errorf("Describe() = %q, want %q", got, want)
	}
	if got, want := d.Bark(), "Rex the beagle says woof"; got != want {
		t.Errorf("Bark() = %q, want %q", got, want)
	}
}
