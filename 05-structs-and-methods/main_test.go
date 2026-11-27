package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBankAccount(t *testing.T) {
	account := NewBankAccount("Ada", 100)
	require.NotNil(t, account)

	assert.Equal(t, "Ada", account.Owner())
	assert.Equal(t, 100, account.Balance())
}

func TestDepositAndWithdraw(t *testing.T) {
	account := NewBankAccount("Ada", 100)

	require.NoError(t, account.Deposit(50))
	assert.Equal(t, 150, account.Balance())

	require.NoError(t, account.Withdraw(30))
	assert.Equal(t, 120, account.Balance())
}

func TestDepositRejectsNonPositive(t *testing.T) {
	for _, amount := range []int{0, -1} {
		account := NewBankAccount("Ada", 100)

		require.Error(t, account.Deposit(amount))
		assert.Equal(t, 100, account.Balance(), "rejected deposit must not change the balance")
	}
}

func TestWithdrawRejectsInvalidAmounts(t *testing.T) {
	account := NewBankAccount("Ada", 100)

	require.Error(t, account.Withdraw(0))
	require.Error(t, account.Withdraw(-5))
	require.Error(t, account.Withdraw(101))
	assert.Equal(t, 100, account.Balance(), "rejected withdrawals must not change the balance")
}

func TestStringAndZeroValue(t *testing.T) {
	assert.Equal(t, "Ada: 100", NewBankAccount("Ada", 100).String())

	zero := BankAccount{}
	assert.Empty(t, zero.Owner())
	assert.Equal(t, 0, zero.Balance())
	assert.Equal(t, ": 0", zero.String())
}

// These two helpers isolate the receiver difference: a value receiver gets a
// copy, while a pointer receiver reaches the original value.
func resetCopy(a BankAccount) {
	a.balance = 0
}

func resetPointer(a *BankAccount) {
	a.balance = 0
}

func TestValueReceiverCopies(t *testing.T) {
	account := NewBankAccount("Ada", 100)

	resetCopy(*account)
	assert.Equal(t, 100, account.Balance(), "value receiver worked on a copy")

	resetPointer(account)
	assert.Equal(t, 0, account.Balance(), "pointer receiver changed the original")
}

func TestCustomerEmbedding(t *testing.T) {
	account := NewBankAccount("Ada", 100)
	customer := Customer{
		Person:  Person{Name: "Ada", Age: 31},
		account: account,
	}

	assert.Equal(t, "Ada", customer.Name, "Person.Name is promoted")
	assert.Equal(t, 31, customer.Age, "Person.Age is promoted")
	assert.Equal(t, "Ada (31), Ada: 100", customer.Describe())
}
