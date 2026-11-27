---
title: "স্ট্রাকচার ও মেথড"
description: "স্ট্রাকচারে ডাটা জমা করুন, ছোট হাতের ফিল্ড দিয়ে সুরক্ষিত রাখুন এবং value ও pointer রিসিভার দিয়ে আচরণ যোগ করুন।"
order: 5
level: beginner
tags: ["structs", "methods", "pointers"]
module: "05-structs-and-methods"
outcomes:
  - "স্ট্রাকচার ঘোষণা করে keyed লিটারেল ও শূন্য মান ব্যবহার করতে পারব"
  - "value ও pointer রিসিভারের পার্থক্য ব্যাখ্যা করতে পারব"
  - "কনস্ট্রাক্টর ও `String` মেথড লিখতে পারব"
  - "এমবেডেড স্ট্রাকচারের ফিল্ড প্রমোট করতে পারব"
---

এ পর্যন্ত আমাদের একক মান ও সংগ্রহ ছিল। এখন ডাটার নিজস্ব আকার দেব: এক `BankAccount`, যার কাছে অবস্থাও আছে আর সেটি বদলানোর নিয়মও। স্ট্রাকচার ও মেথডের কাজই এটি।

## বড় ছবি

স্ট্রাকচার সম্পর্কিত ফিল্ডকে এক টাইপে জমা করে। মেথড হলো সেই টাইপের সাথে যুক্ত ফাংশন। রিসিভার — মেথড নামের আগের মান — ঠিক করে মেথডটি স্ট্রাকচারের কপি দেখবে না আসল দেখবে। সঠিক পছন্দই এই টপিকের মূল বিষয়।

উদাহরণটি অবস্থাও রক্ষা করে: ফিল্ডগুলো ছোট হাতের, তাই প্যাকেজের বাইরের কোড ব্যালেন্সে ঋণাত্মক মান বসাতে পারে না। কলারকে অবশ্যই `Deposit` ও `Withdraw` দিয়ে যেতে হবে।

## শিখুন

1. [স্ট্রাকচার](https://go.dev/tour/moretypes/2) — ফিল্ড ঘোষণা করুন, keyed বা ক্রমানুযায়ী লিটারেল দিয়ে মান তৈরি করুন এবং প্রতিটি ফিল্ডের শূন্য মান দেখুন।
2. [মেথড](https://go.dev/tour/methods/1) — `func (a BankAccount) Balance()` মেথডটিকে `BankAccount`-এর সাথে যুক্ত করে।
3. [পয়েন্টার রিসিভার](https://go.dev/tour/methods/2) — `func (a *BankAccount) Deposit(...)` আসল অ্যাকাউন্ট বদলাতে পারে।
4. [মেথড ও পয়েন্টার ইনডাইরেকশন](https://go.dev/tour/methods/3) — ঠিকানাযোগ্য মানে মেথড ডাকলে Go নিজে `&` ও `*` বসিয়ে দেয়।
5. [On Methods](https://go.dev/doc/effective_go#on-methods) — value না pointer রিসিভার বছার নির্দেশনা।

## বুঝুন

**স্ট্রাকচার ও শূন্য মান।**

```go
type Person struct {
	Name string
	Age  int
}

person := Person{Name: "Ada", Age: 31}
zero := Person{} // Name == "", Age == 0
```

Keyed লিটারেল ফিল্ডের ক্রম বদলালেও ঠিক থাকে এবং কিছু ফিল্ড না দিলেও চলে; ক্রমানুযায়ী লিটারেলে তা করা যায় না। প্রতিটি ফিল্ডের শূন্য মান কাজের, এমনকি আপনি সেট না দিলেও।

**অবস্থা রক্ষা।** `BankAccount`-এর ফিল্ড ছোট হাতের:

```go
type BankAccount struct {
	owner   string
	balance int
}
```

এই প্যাকেজের বাইরে কলার `account.balance = -100` লিখতে পারে না। শুধু মেথড ডাকতে পারে, আর মেথডগুলোই নিয়ম মেনে চলে।

**কনস্ট্রাক্টর।** `NewBankAccount` ব্যবহারের জন্য প্রস্তুত মানের পয়েন্টার ফেরত দেয়:

```go
func NewBankAccount(owner string, opening int) *BankAccount {
	return &BankAccount{owner: owner, balance: opening}
}
```

`New<Type>` নাম একটি Go রীতি। এটি সাধারণ ফাংশন, বিশেষ সিনট্যাক্স নয়।

**Value বনাম pointer রিসিভার।**

```go
func (a BankAccount) Balance() int { return a.balance }
func (a *BankAccount) Deposit(amount int) error {
	// ...
	a.balance += amount
	return nil
}
```

`Balance` একটি কপি পায়, তাই আসল অ্যাকাউন্ট বদলাতে পারে না — পড়ার কাজের জন্য ঠিক যেমন হওয়া উচিত। `Deposit` পয়েন্টার পায়, তাই `a.balance += amount` আসল অ্যাকাউন্ট বদলে দেয়। টেস্টে দুটি ছোট হেল্পার দিয়ে এটা আলাদা করা হয়: `resetCopy` একটি কপি বদলে, ব্যালেন্স অটুট থাকে; `resetPointer` আসলটি বদলে, ব্যালেন্স শূন্য হয়ে যায়।

মেথড ডাকার জায়গায় Go নিজে পয়েন্টার ডিরেফারেন্স করে: `account.Deposit(50)` চলে, যদিও `Deposit` `*BankAccount` চায় — কারণ `account` একটি ঠিকানাযোগ্য ভ্যারিয়েবল। ফাংশন থেকে সরাসরি ফেরত দেওয়া মান ঠিকানাযোগ্য নয়, সেখানে pointer-রিসিভার মেথড ডাকতে একটা মধ্যবর্তী ভ্যারিয়েবল লাগবে।

**`String`।** `String() string` যোগ করলে মান সুন্দরভাবে প্রিন্ট হয়:

```go
func (a BankAccount) String() string {
	return fmt.Sprintf("%s: %d", a.owner, a.balance)
}

fmt.Println(account) // Ada: 100
```

এটি `fmt.Stringer` রীতি। যে টাইপের এই মেথড আছে, তাকে `%v`, `%s` ও `fmt.Println` দিয়ে প্রিন্ট করা যায়।

**এমবেডিং।** `Customer`, `Person`-কে নাম দেওয়া ফিল্ড হিসেবে না রেখে এমবেড করে:

```go
type Customer struct {
	Person
	account *BankAccount
}

customer.Name // Person থেকে প্রমোটেড
customer.Age  // Person থেকে প্রমোটেড
```

এমবেডেড টাইপের exported ফিল্ড ও মেথড প্রমোট হয়, তাই `customer.Name` ঠিক সেইভাবে চলে যেন `Name` সরাসরি `Customer`-এ ঘোষিত। `account` নামযুক্ত, ছোট হাতের ফিল্ড হয়ে থাকে।

সাধারণ বিভ্রান্তি:

- **"`func (a *BankAccount)` কেন, `func (BankAccount *...)` নয়?"** রিসিভারটি `func` ও মেথড নামের মাঝে বসে; তার টাইপ শেষে লেখা হয়।
- **"রিসিভারের টাইপ মিশ্রিত করা যায় কি?"** হ্যাঁ, তবে কারণ না থাকলে এক টাইপে এক রীতি রাখুন। যে মেথড বদলায়, তার pointer রিসিভার দরকার।
- **"ছোট হাতের ফিল্ড মানে কি ফাইল-প্রাইভেট?"** না, অর্থ প্যাকেজ-প্রাইভেট। `package main`-এর টেস্ট সেগুলো দেখতে পায়; অন্য প্যাকেজ পারে না।
- **"`fmt.Println(account)` কি `String` ডাকে?"** হ্যাঁ, কারণ `account`-এর `String() string` মেথড আছে।

## অনুশীলন

`05-structs-and-methods/`-এ কাজ করুন।

1. **চালান।** `go run .` অ্যাকাউন্ট, শূন্য মান ও কাস্টমার প্রিন্ট করে।
2. **পড়ার মেথড যোগ করুন।** value রিসিভার দিয়ে `IsEmpty() bool` লিখুন এবং নতুন ও খালি অ্যাকাউন্টে পরীক্ষা করুন।
3. **ট্রান্সফার যোগ করুন।** `(a *BankAccount) Transfer(to *BankAccount, amount int) error` লিখুন যা `a` থেকে কাটে ও `to`-তে জমা করে। দুই অ্যাকাউন্টের ব্যালেন্স পরীক্ষা করুন।
4. **কনস্ট্রাক্টর যোগ করুন।** `NewPerson(name string, age int) Person` লিখুন ও কাস্টমার বানাতে ব্যবহার করুন। ফেরত মান পরীক্ষা করুন।
5. **মেথড প্রমোট করুন।** `func (p Person) Greet() string` যোগ করুন, তারপর `customer.Greet()` ডেকে পরীক্ষা করুন।
6. **নিরাপদে ভেঙে দেখুন।** `Deposit`-কে value রিসিভার বানান, টেস্ট চালান, FAIL পড়ুন, আবার ঠিক করুন।
7. **শূন্য থেকে শুরু করুন।** `var account BankAccount` লিখুন, তারপর `Deposit` ডাকুন (এটি ঠিকানাযোগ্য) এবং শূন্য মানটি খালি অ্যাকাউন্ট হিসেবে কাজ করে কি না পরীক্ষা করুন।

ইঙ্গিত: `go doc fmt.Stringer`; একটি টেস্টে `go test -run TestValueReceiverCopies ./...`; রিসিভারের ভুল ধরতে `go vet ./...`।

## চেকপয়েন্ট

- [ ] keyed লিটারেল দিয়ে স্ট্রাকচার বানাতে ও শূন্য মান ব্যাখ্যা করতে পারি।
- [ ] `Balance`-এ value ও `Deposit`-এ pointer রিসিভার কেন তা বলতে পারি।
- [ ] `New<Type>` কনস্ট্রাক্টর ও `String` মেথড লিখতে পারি।
- [ ] এমবেডেড স্ট্রাকচারের প্রমোটেড ফিল্ড ব্যাখ্যা করতে পারি।
- [ ] অ-exported মানে প্যাকেজ-প্রাইভেট, ফাইল-প্রাইভেট নয় তা জানি।
- [ ] এই ফোল্ডারে `go test ./...` পাস করে।

## আরও জানুন

- [A Tour of Go — Structs](https://go.dev/tour/moretypes/2)
- [A Tour of Go — Methods](https://go.dev/tour/methods/1)
- [Effective Go — On Methods](https://go.dev/doc/effective_go#on-methods)
- এই টপিকের কোড: [GitHub-এ 05-structs-and-methods](https://github.com/mahabubone/golang-journey/tree/main/05-structs-and-methods)
