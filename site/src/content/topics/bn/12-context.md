---
title: "Context"
description: "WithCancel দিয়ে কাজ বাতিল করুন, timeout ও deadline দিয়ে সীমিত করুন এবং request-স্কোপড মান বহন করুন।"
order: 12
level: intermediate
tags: ["context", "cancellation", "concurrency"]
module: "12-context"
outcomes:
  - "ব্লক হতে পারে এমন ফাংশনে `context.Context` পাঠাব"
  - "`WithCancel` দিয়ে কাজ বাতিল করব ও `Done()`/`Err()` দিয়ে টের পাব"
  - "`WithTimeout` ও `WithDeadline` দিয়ে সময়সীমা দেব"
  - "ব্যক্তিগত key টাইপে request-স্কোপড মান রাখব"
---

টপিক 11 লক দিয়ে শেয়ার করা অবস্থা রক্ষা করেছিল। টপিক 12 অন্য প্রশ্নের উত্তর দেয়: গরুটিনের এক চেইনকে কীভাবে থামাতে বলব? `context.Context` হলো আদর্শ উত্তর, আর এটি request-স্কোপড মানও বহন করে।

## বড় ছবি

Context-এ আছে বাতিল সংকেত, ঐচ্ছিক deadline এবং কয়েকটি মান। `context.Background()` দিয়ে মূল context বানান, `WithCancel`, `WithTimeout` বা `WithDeadline` দিয়ে সন্তান তৈরি করুন এবং যেটি ব্লক হতে পারে তার প্রথম আর্গুমেন্ট হিসেবে context পাঠান। মূল context বাতিল হলে সব সন্তানও বাতিল হয়।

উদাহরণে এক ছোট job পাইপলাইন তিনভাবে চলে: সম্পূর্ণ, বাতিল এবং timeout-সহ।

## শিখুন

1. [`context.Context`](https://pkg.go.dev/context#Context) — চারটি মেথড: `Deadline`, `Done`, `Err`, `Value`।
2. [`context` প্যাকেজ](https://pkg.go.dev/context) — মূল, উৎপন্ন context ও বাতিলের নিয়ম।
3. [`WithCancel`](https://pkg.go.dev/context#WithCancel) — context ও সেটি বাতিল করার ফাংশন পান।
4. [`WithTimeout`](https://pkg.go.dev/context#WithTimeout) ও [`WithDeadline`](https://pkg.go.dev/context#WithDeadline) — সময়ভিত্তিক বাতিল।
5. [`WithValue`](https://pkg.go.dev/context#WithValue) — type-নিরাপদ key দিয়ে request-স্কোপড ডাটা।
6. [Go Concurrency Patterns: Context](https://go.dev/blog/context) — API কেন এমন দেখতে।

## বুঝুন

**ইন্টারফেস।**

```go
type Context interface {
	Deadline() (deadline time.Time, ok bool)
	Done() <-chan struct{}
	Err() error
	Value(key any) any
}
```

বাতিল হলে `Done()` যে চ্যানেল ফেরত দেয় সেটি বন্ধ হয়। `Err()` বলে কী কারণে: `context.Canceled` বা `context.DeadlineExceeded`। আপনার কাছে মূল context না থাকলে `Background()` ব্যবহার করুন; ভবিষ্যতে প্রকৃত context দেওয়ার জায়গায় `TODO()` রাখা হয়।

**বাতিল শোনা।** `worker` প্রতিটি ব্লকিং জায়গায় `Done()` যাচাই করে:

```go
select {
case <-ctx.Done():
	return ctx.Err()
case job, ok := <-jobs:
	// ...
}
```

Context বাতিল করলে গরুটিন জোর করে থামে না — শুধু একটা চ্যানেল বন্ধ হয়। সেই চ্যানেল দেখে আপনার কোডকে ফেরত আসতে হয়। `run`-এ feeder, worker ও collector — তিনজনই এটি দেখে; নাহলে কোনো গরুটিন চিরতরে ব্লক হয়ে থাকতে পারে।

**Cancel ও timeout।**

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

timeoutCtx, stop := context.WithTimeout(ctx, 5*time.Millisecond)
defer stop()
```

দুটোই একটি cancel ফাংশন ফেরত দেয়; সফল পথেও সেটি ডাকুন যাতে টাইমার ও অভ্যন্তরীণ সম্পদ মুক্ত হয়। `WithDeadline` সময়কালের বদলে নির্দিষ্ট সময় নেয়। সন্তান context মূলের বাতিল উত্তরাধিকারসূত্রে পায়: মূল বাতিল হলে সব সন্তানের `Done()` বন্ধ হয়।

**কারণ যাচাই।** `Done()` বন্ধ হওয়ার পর `ctx.Err()` বলে কেন:

```go
results, err := run(ctx, delay, jobs...)
if errors.Is(err, context.Canceled) {
	// কেউ cancel ডেকেছে
}
```

টেস্টে `assert.ErrorIs` ব্যবহার করায় deadline ত্রুটি ও স্পষ্ট cancel আলাদা করা যায়।

**মান।** `withUser` একটি ব্যক্তিগত key টাইপে মান রাখে:

```go
type userKey struct{}

func withUser(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, userKey{}, id)
}
```

ব্যক্তিগত struct key ব্যবহার করলে একাধিক প্যাকেজ `"user"` স্ট্রিং key বেছে নিলেও দ্বন্দ্ব হয় না। মান শুধু request-স্কোপড ডাটার জন্য — request ID, user ID, trace ID; ঐচ্ছিক প্যারামিটার পাঠানোর জন্য নয়। সেগুলোর জন্য স্পষ্ট ফাংশন আর্গুমেন্ট ব্যবহার করুন।

সাধারণ বিভ্রান্তি:

- **"Cancel কি গরুটিন মেরে ফেলে?"** না। সে শুধু `Done()` বন্ধ করে; ফাংশনকে দেখে ফেরত আসতে হয়।
- **"সবকিছু ঠিক থাকলেও cancel ফাংশন ডাকব?"** হ্যাঁ। `defer cancel()` (বা `defer stop()`) আদর্শ রীতি।
- **"`WithValue` কি আর্গুমেন্টের বিকল্প?"** না। যে ডাটা এক request-এর সাথে অনেক স্তর পেরিয়ে যায়, তার জন্য।
- **"ব্যক্তিগত key টাইপ কেন?"** অসম্পর্কিত প্যাকেজ যাতে একে অপরের মান পড়ে বা বদলাতে না পারে।
- **"স্ট্রাকচার ফিল্ডে context রাখব?"** এড়িয়ে চলুন; যে ফাংশনের দরকার, তার প্রথম প্যারামিটারে পাঠান।

## অনুশীলন

`12-context/`-এ কাজ করুন।

1. **চালান।** `go run .` সম্পূর্ণ, বাতিল, timeout-সহ চলা ও একটি মান দেখায়।
2. **Deadline ডেমো যোগ করুন।** `context.WithDeadline` কে `time.Now().Add(5*time.Millisecond)` দিয়ে ব্যবহার করে `ctx.Err()` প্রিন্ট করুন।
3. **Fan out করুন।** একই context দিয়ে দুটি worker শুরু করুন, context বাতিল করুন ও দুটোই থামে কি দেখুন। অপেক্ষা করতে টপিক 11-এর `WaitGroup` ব্যবহার করুন।
4. **worker-এর ত্রুটি ফেরত দিন।** `worker` যেন একটি error চ্যানেলে তার ত্রুটি পাঠায় ও `run` শুধু `ctx.Err()` নয়, সেই ত্রুটি ফেরত দেয়। cancel ও সমাপ্তি — দুটোই টেস্ট করুন।
5. **ব্যবহারকারী বহন করুন।** `run`-এর আগে `withUser` ডাকুন, `worker`-এ `userFrom(ctx)` পড়ুন ও লগ লাইনে যোগ করুন। টেস্ট করুন।
6. **নিরাপদে ভেঙে দেখুন।** `worker`-এ শেষ `select`-এর `ctx.Done()` কেস সরান, timeout টেস্ট চালান ও সম্ভাব্য লিক ব্যাখ্যা করুন। আবার ঠিক করুন।
7. **Race চেক।** `go test -race ./...` চালান — বাতিল ও ইনকামিং job একসাথে ঘটলেও শেয়ার করা চ্যানেল কাজ করবে।
8. **Key সংঘর্ষ দেখান।** `"user"` স্ট্রিং key দিয়ে এক জায়গায় মান রেখে অন্য জায়গায় পড়ুন, তারপর ব্যক্তিগত key টাইপে বদলে নিরাপদ কারণ ব্যাখ্যা করুন।

ইঙ্গিত: `go doc context`; একটি টেস্টে `go test -run TestTimeoutStopsWork ./...`; `errors.Is(err, context.Canceled)` হলো নির্ভরযোগ্য কারণ যাচাই।

## চেকপয়েন্ট

- [ ] ব্লক হতে পারে এমন ফাংশনে context প্রথম আর্গুমেন্ট হিসেবে পাঠাই।
- [ ] বাতিল মানে `Done()` বন্ধ হওয়া, গরুটিন মারা নয় — তা ব্যাখ্যা করি।
- [ ] cancel, timeout ও deadline context বানাতে ও cancel ফাংশন ডাকতে পারি।
- [ ] `errors.Is` দিয়ে `Canceled` ও `DeadlineExceeded` আলাদা করতে পারি।
- [ ] ব্যক্তিগত key টাইপে context মান রাখতে ও পড়তে পারি।
- [ ] এই ফোল্ডারে `go test ./...` ও `go test -race ./...` পাস করে।

## আরও জানুন

- [`context` প্যাকেজ](https://pkg.go.dev/context)
- [Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [Effective Go — Concurrency](https://go.dev/doc/effective_go#concurrency)
- এই টপিকের কোড: [GitHub-এ 12-context](https://github.com/mahabubone/golang-journey/tree/main/12-context)
