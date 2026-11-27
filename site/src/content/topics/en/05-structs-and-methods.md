---
title: "Structs & Methods"
description: "Group data into structs, protect it with unexported fields, and attach behavior with value and pointer receivers."
order: 5
level: beginner
tags: ["structs", "methods", "pointers"]
module: "05-structs-and-methods"
outcomes:
  - "Declare structs and use keyed literals and zero values"
  - "Explain the difference between value and pointer receivers"
  - "Write a constructor and a `String` method"
  - "Use embedding to promote fields from another struct"
---

We have used single values and collections. Now we give data a shape of our own:
a `BankAccount` that owns both state and the rules for changing it. That is what
structs and methods are for.

## The big picture

A struct groups related fields into one type. A method is a function attached
to that type. The receiver — the value before the method name — decides whether
the method sees a copy of the struct or the original. Choosing correctly is the
central decision in this topic.

The example also protects its state: fields are lowercase, so code outside the
package cannot set the balance to a negative number. Callers must go through
`Deposit` and `Withdraw`.

## Learn

1. [Structs](https://go.dev/tour/moretypes/2) — declare fields, create values
   with keyed or positional literals, and read the zero value of each field.
2. [Methods](https://go.dev/tour/methods/1) — `func (a BankAccount) Balance()`
   attaches `Balance` to `BankAccount`.
3. [Pointer receivers](https://go.dev/tour/methods/2) — `func (a *BankAccount)
   Deposit(...)` can change the original account.
4. [Methods and pointer indirection](https://go.dev/tour/methods/3) — Go
   inserts `&` and `*` for you when calling methods on addressable values.
5. [On Methods](https://go.dev/doc/effective_go#on-methods) — guidance on
   choosing value or pointer receivers.

## Understand

**Structs and zero values.**

```go
type Person struct {
	Name string
	Age  int
}

person := Person{Name: "Ada", Age: 31}
zero := Person{} // Name == "", Age == 0
```

Keyed literals survive reordering and skipped fields; positional ones do not.
Every field has a useful zero value even when you do not set it.

**Protecting state.** `BankAccount` uses lowercase fields:

```go
type BankAccount struct {
	owner   string
	balance int
}
```

Outside this package, a caller cannot write `account.balance = -100`. They can
only call methods, so the methods enforce the rules.

**Constructor.** `NewBankAccount` returns a pointer to a ready-to-use value:

```go
func NewBankAccount(owner string, opening int) *BankAccount {
	return &BankAccount{owner: owner, balance: opening}
}
```

The `New<Type>` name is a Go convention. It is a plain function, not special
syntax.

**Value vs pointer receivers.**

```go
func (a BankAccount) Balance() int { return a.balance }
func (a *BankAccount) Deposit(amount int) error {
	// ...
	a.balance += amount
	return nil
}
```

`Balance` gets a copy, so it cannot change the original — exactly what a read
should do. `Deposit` gets a pointer, so `a.balance += amount` changes the real
account. The tests isolate this with two tiny helpers: `resetCopy` changes a
copy and the balance stays; `resetPointer` changes the original and the balance
drops to zero.

Go automatically dereferences pointer receivers at the call site:
`account.Deposit(50)` works even though `Deposit` expects `*BankAccount`,
because `account` is an addressable variable. A value returned directly from a
function is not addressable, so calling a pointer-receiver method on it needs an
intermediate variable.

**`String`.** Implementing `String() string` makes a value print nicely:

```go
func (a BankAccount) String() string {
	return fmt.Sprintf("%s: %d", a.owner, a.balance)
}

fmt.Println(account) // Ada: 100
```

This is the `fmt.Stringer` convention. Any type with that method can be printed
with `%v`, `%s`, and `fmt.Println`.

**Embedding.** `Customer` embeds `Person` rather than naming a field:

```go
type Customer struct {
	Person
	account *BankAccount
}

customer.Name // promoted from Person
customer.Age  // promoted from Person
```

The embedded type's exported fields and methods are promoted, so `customer.Name`
works as if `Name` were declared directly on `Customer`. `account` stays a
named, unexported field.

Common confusions:

- **"Why `func (a *BankAccount)` and not `func (BankAccount *...)`?"** The
  receiver sits between `func` and the method name; its type comes last.
- **"Can I mix receiver types?"** Yes, but pick one style per type unless there
  is a reason. Mutating methods need a pointer receiver.
- **"Do unexported fields mean private to the file?"** No, private to the
  **package**. Tests in `package main` can still see them; other packages
  cannot.
- **"Does `fmt.Println(account)` call `String`?"** Yes, because `account` has
  a `String() string` method.

## Practice

Work in `05-structs-and-methods/`.

1. **Run it.** `go run .` prints the account, the zero value, and a customer.
2. **Add a read method.** Write `IsEmpty() bool` with a value receiver and test
   it on both a fresh and an emptied account.
3. **Add a transfer.** Write `(a *BankAccount) Transfer(to *BankAccount, amount
   int) error` that withdraws from `a` and deposits into `to`. Test the balances
   of both accounts.
4. **Add a constructor.** Write `NewPerson(name string, age int) Person` and use
   it when building the customer. Test the returned value.
5. **Promote a method.** Add `func (p Person) Greet() string`, then call
   `customer.Greet()` and test it.
6. **Break it safely.** Change `Deposit` to a value receiver, run the tests,
   read the failures, and restore it.
7. **Start from zero.** Use `var account BankAccount`, then call `Deposit` on it
   (it is addressable) and test that the zero value works as an empty account.

Hints: `go doc fmt.Stringer`; `go test -run TestValueReceiverCopies ./...`;
`go vet ./...` often catches receiver mistakes.

## Checkpoint

- [ ] I can create a struct with a keyed literal and explain its zero value.
- [ ] I can say why `Balance` uses a value receiver and `Deposit` a pointer one.
- [ ] I can write a `New<Type>` constructor and a `String` method.
- [ ] I can explain promoted fields from an embedded struct.
- [ ] I know unexported means package-private, not file-private.
- [ ] `go test ./...` passes in this folder.

## Go further

- [A Tour of Go — Structs](https://go.dev/tour/moretypes/2)
- [A Tour of Go — Methods](https://go.dev/tour/methods/1)
- [Effective Go — On Methods](https://go.dev/doc/effective_go#on-methods)
- Code for this topic: [05-structs-and-methods on GitHub](https://github.com/mahabubone/golang-journey/tree/main/05-structs-and-methods)
