// Package main explores structs and methods with a small bank account.
package main

import (
	"errors"
	"fmt"
)

// Person is an ordinary struct with exported fields.
type Person struct {
	Name string
	Age  int
}

// BankAccount keeps its fields unexported so callers cannot set a negative
// balance directly. Methods are the only way to change it.
type BankAccount struct {
	owner   string
	balance int
}

// NewBankAccount is a constructor: it returns a ready-to-use pointer.
func NewBankAccount(owner string, opening int) *BankAccount {
	return &BankAccount{owner: owner, balance: opening}
}

// Value receivers are for reading: they get a copy of the account.
func (a BankAccount) Owner() string {
	return a.owner
}

func (a BankAccount) Balance() int {
	return a.balance
}

// Pointer receivers are for mutation: they act on the original account.
func (a *BankAccount) Deposit(amount int) error {
	if amount <= 0 {
		return errors.New("deposit must be positive")
	}

	a.balance += amount

	return nil
}

func (a *BankAccount) Withdraw(amount int) error {
	if amount <= 0 {
		return errors.New("withdrawal must be positive")
	}

	if amount > a.balance {
		return errors.New("insufficient funds")
	}

	a.balance -= amount

	return nil
}

// String makes the account printable with fmt and %s/%v.
func (a BankAccount) String() string {
	return fmt.Sprintf("%s: %d", a.owner, a.balance)
}

// Customer embeds Person, so Name and Age are promoted onto Customer.
type Customer struct {
	Person
	account *BankAccount
}

func (c Customer) Describe() string {
	return fmt.Sprintf("%s (%d), %s", c.Name, c.Age, c.account)
}

func main() {
	account := NewBankAccount("Ada", 100)
	fmt.Println("start:", account)

	_ = account.Deposit(50)
	_ = account.Withdraw(30)
	fmt.Println("after transactions:", account)
	fmt.Println("balance:", account.Balance())

	zero := BankAccount{}
	fmt.Println("zero:", zero)

	customer := Customer{
		Person:  Person{Name: "Ada", Age: 31},
		account: account,
	}
	fmt.Println(customer.Describe())
	fmt.Println("promoted field:", customer.Name)
}
