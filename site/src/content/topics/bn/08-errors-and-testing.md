---
title: "ত্রুটি ও টেস্টিং"
description: "সেন্টিনেল ত্রুটি, কাস্টম টাইপ, %w দিয়ে মোড়ানো, errors.Is/As এবং testify দিয়ে ব্যর্থতার টেস্ট।"
order: 8
level: beginner
tags: ["errors", "testing", "wrapping"]
module: "08-errors-and-testing"
outcomes:
  - "সাধারণ ব্যর্থতায় `panic` না করে `error` ফেরত দেব"
  - "`%w` দিয়ে ত্রুটি মোড়ানো ও মূল কারণ অটুট রাখব"
  - "ত্রুটি চেইন যাচাই করতে `errors.Is` ও `errors.As` ব্যবহার করব"
  - "`assert.ErrorIs`, `ErrorAs`, `ErrorContains` দিয়ে ব্যর্থতা পরীক্ষা করব"
---

এ পর্যন্ত আমরা `bool` বা `error` প্রায় গৌণভাবে ফেরত দিয়েছি। এই টপিকে ত্রুটিকে গুরুত্ব দেব: কীভাবে নাম দেব, মূল কারণ না হারিয়ে কীভাবে প্রসঙ্গ যোগ করব, কীভাবে সেটি যাচাই করব এবং ব্যর্থতা যে *সঠিক কারণে* ব্যর্থ হয়েছে তা কীভাবে টেস্ট করব।

## বড় ছবি

ত্রুটি হলো এমন মান যার `Error() string` মেথড আছে। অপ্রত্যাশিত ব্যর্থতা — খারাপ ইনপুট, অনুপস্থিত ফাইল, পার্সিং ব্যর্থতা — Go ব্যতিক্রম না ছুঁড়ে `error` ফেরত দেয়। `%w` দিয়ে মোড়ানোর ফলে একটা চেইন তৈরি হয়: বাইরে উচ্চ-স্তরের বার্তা, ভেতরে আসল কারণ। `errors.Is` ও `errors.As` দিয়ে কলার সেই চেইন খুঁজে দেখতে পারে।

উদাহরণে `name=port` লাইন পার্স করা হয়। খালি ইনপুট, ভুল গঠন, সংখ্যা না হওয়া এবং সীমার বাইরের পোর্ট — চারটি আলাদা, পরীক্ষাযোগ্য ব্যর্থতা।

## শিখুন

1. [Error handling and Go](https://go.dev/blog/error-handling-and-go) — ত্রুটি কেন মান এবং সেগুলো কীভাবে সামলাই।
2. [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors) — `%w`, `errors.Is`, `errors.As`।
3. [`errors` প্যাকেজ](https://pkg.go.dev/errors) — `New`, `Is`, `As`, `Unwrap`।
4. [Effective Go — Errors](https://go.dev/doc/effective_go#errors) — ত্রুটি তৈরি ও ফেরত দেওয়ার রীতি।
5. [Add a test](https://go.dev/doc/tutorial/add-a-test) ও [`testing` প্যাকেজ](https://pkg.go.dev/testing) — টেবিল-চালিত টেস্ট ও subtest।

## বুঝুন

**ত্রুটি হলো মান।**

```go
type error interface {
	Error() string
}
```

যার এই মেথড আছে, সেই টাইপই ত্রুটি। `errors.New("empty input")` এক সরল ত্রুটি তৈরি করে। আমরা তিনটিকে **সেন্টিনেল ত্রুটি** হিসেবে রাখি:

```go
var (
	ErrEmptyInput    = errors.New("empty input")
	ErrInvalidFormat = errors.New("invalid format")
	ErrInvalidNumber = errors.New("invalid number")
)
```

মোড়ানোর পরেও কলার `errors.Is` দিয়ে এগুলোর সাথে তুলনা করতে পারে। এক্সপোর্ট করা সেন্টিনেল এক ধরনের চুক্তি: "এই নির্দিষ্ট বিষয়টি ভুল হতে পারে"।

**কাস্টম ত্রুটি ডাটা বহন করে।** `ParseError` কোন ইনপুট ব্যর্থ হয়েছে তা রাখে:

```go
type ParseError struct {
	Input  string
	Reason string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("cannot parse %q: %s", e.Input, e.Reason)
}

func (e *ParseError) Unwrap() error { return ErrInvalidFormat }
```

`Unwrap` কাস্টম টাইপটিকে একটি সেন্টিনেলের সাথে যুক্ত করে, ফলে সেও ত্রুটি চেইনের অংশ হয়।

**মোড়ানোর মাধ্যমে প্রসঙ্গ যোগ।** `parseAll` জানে কোন লাইন ব্যর্থ হয়েছে, কিন্তু কেন নয়:

```go
return nil, fmt.Errorf("line %d: %w", i+1, err)
```

`%w` মোড়ায়; `%v` শুধু বার্তা বানায় আর চেইন ভেঙে দেয়। ফলাফল পড়া হয় `line 2: cannot parse "web=abc": port is not an integer`, তবুও `errors.Is(err, ErrInvalidFormat)` সত্য ফেরত দেয়।

**ত্রুটি চেইন যাচাই।**

```go
errors.Is(err, ErrInvalidFormat) // সমতা দিয়ে চেইন খোঁজে
errors.As(err, &pe)              // চেইনে প্রথম *ParseError খুঁজে বের করে

var pe *ParseError
if errors.As(err, &pe) {
	fmt.Println(pe.Input)
}
```

`Is` বার্তা নয়, পরিচয় মেলায়। `As`-এ পয়েন্টারের ঠিকানা লাগে কারণ সে পাওয়া মান সেই পয়েন্টারে লেখে। `classify` `Is` ব্যবহার করে, আর `badInput` কাস্টম ফিল্ড আনতে `As` ব্যবহার করে।

**`panic` নয়, ত্রুটি।** `parsePort` খারাপ ইনপুটে ত্রুটি ফেরত দেয়। `panic` হলো প্রোগ্রামারের ভুল বা অসম্ভব অবস্থার জন্য; সাধারণ খারাপ ডাটা থেকে কলারকে বেঁচে থাকতে হয় না। তাই `parseAll` সহজেই `err` যাচাই করে বেশি তথ্যসহ ফেরত দিতে পারে।

**ত্রুটি টেস্ট করা।** শুধু ব্যর্থতা নয়, *কারণ*ও যাচাই করুন:

```go
assert.ErrorIs(t, err, ErrInvalidFormat)
require.ErrorAs(t, err, &pe)
assert.ErrorContains(t, err, "line 2")
```

ত্রুটি না থাকলে `require` টেস্ট থামায়, তাই পরের লাইন nil পয়েন্টার ব্যবহার করে না। টেবিল-চালিত কেস চারটি ব্যর্থতা সৎ রাখে। `go test -cover ./...` বর্তমানে প্রায় ৭২% কভারেজ দেখায় — কোন পথ অপরীক্ষিত তা ভাবার সুবিধা।

সাধারণ বিভ্রান্তি:

- **`%w` নাকি `%v`?** কলার যদি `errors.Is`/`As` ব্যবহার করবে, `%w` লিখুন। শুধু সাধারণ স্ট্রিং চাইলে `%v`।
- **"`errors.Is` কি বার্তা তুলনা করে?"** না। সে পরিচয় মেলায়, অথবা প্রতিটি মোড়ককে `Unwrap` বলে আবার চেষ্টা করে।
- **"পয়েন্টার আগে `&pe` কেন, `pe` তো নিজে পয়েন্টার?"** `errors.As` পাওয়া পয়েন্টারটি `pe`-তে লেখে, তাই সেই ভ্যারিয়েবলের ঠিকানা দরকার।
- **"খারাপ ইনপুটে `panic` দেব?"** না। ত্রুটি ফেরত দিন; করণীয় কলার ঠিক করুক।

## অনুশীলন

`08-errors-and-testing/`-এ কাজ করুন।

1. **চালান।** `go run .` ছয়টি লাইন পার্স করে শেষে এক মোড়া ত্রুটি দেখায়।
2. **ডুপ্লিকেট ধরুন।** `ErrDuplicate` যোগ করুন, একই নাম দুবার এলে `parseAll` সেটি ফেরত দেবে; `assert.ErrorIs` দিয়ে টেস্ট করুন।
3. **CSV পার্সার লিখুন।** `parsePortsCSV(s string)` কমা দিয়ে ভাগ করে প্রতিটি অংশে `parsePort` চালায় ও আইটেম ইনডেক্সসহ ত্রুটি মোড়ায়।
4. **চেইন ভেঙে দেখুন।** একটি `%w`-কে `%v` করুন, `go test -run TestParseAllWrapsLineNumber` চালান ও `ErrorIs` ব্যর্থ দেখুন। আবার ফেরত আনুন।
5. **কাস্টম ত্রুটি লিখুন।** `RangeError` তৈরি করুন যার `Value`, `Min`, `Max` ফিল্ড ও `Error()`, `Unwrap()` মেথড আছে। সীমার বাইরের পোর্টে এটি ব্যবহার করে `ErrorAs` দিয়ে টেস্ট করুন।
6. **কভারেজ বাড়ান।** নতুন কেস যোগ করে `go test -cover ./...` ৯০%-এর ওপর নিন। কোন শাখা ঢেকেছেন তা বলুন।
7. **`t.Helper()` ব্যবহার করুন।** `parse` ফলাফল যাচাই করে এমন একটি হেল্পার লিখুন যা আগে `t.Helper()` ডাকে, দুটি টেস্টে ব্যবহার করুন যাতে ব্যর্থতা কলারকে নির্দেশ করে।
8. **নিরাপদে ভেঙে দেখুন।** খারাপ পোর্টে `parsePort` কে `nil` ফেরত দিন ও ত্রুটি-টেস্ট চালান। কোন যাচাই ব্যর্থ হয় পড়ুন, আবার ঠিক করুন।

ইঙ্গিত: `go doc errors.Is`; প্রতিটি subtest দেখতে `go test -v ./...`; ফাংশন-ভিত্তিক কভারেজে `go test -coverprofile=cover.out ./...` ও `go tool cover -func=cover.out`।

## চেকপয়েন্ট

- [ ] খারাপ ইনপুটে `panic` না করে ত্রুটি ফেরত দিতে পারি।
- [ ] `%w` কেন মূল কারণ রাখে ও `%v` কেন নয় তা জানি।
- [ ] মোড়া ত্রুটিতে `errors.Is` ও `errors.As` ব্যবহার করতে পারি।
- [ ] `Error()` ও `Unwrap()` সহ কাস্টম ত্রুটি টাইপ লিখতে পারি।
- [ ] শুধু ব্যর্থতা নয়, প্রত্যাশিত কারণও টেস্ট করতে পারি।
- [ ] এই ফোল্ডারে `go test ./...` পাস করে।

## আরও জানুন

- [Error handling and Go](https://go.dev/blog/error-handling-and-go)
- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [`errors` প্যাকেজ](https://pkg.go.dev/errors)
- এই টপিকের কোড: [GitHub-এ 08-errors-and-testing](https://github.com/mahabubone/golang-journey/tree/main/08-errors-and-testing)
