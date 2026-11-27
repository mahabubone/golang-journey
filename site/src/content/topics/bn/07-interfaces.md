---
title: "ইন্টারফেস"
description: "বিনা ঘোষণায় পূরণ, ইন্টারফেস একত্র করা, io.Writer, টাইপ assertion, টাইপ switch এবং nil-ইন্টারফেসের ফাঁদ।"
order: 7
level: beginner
tags: ["interfaces", "io", "type-assertions"]
module: "07-interfaces"
outcomes:
  - "ছোট ইন্টারফেস লিখতে পারব ও কোনো টাইপ সেটি কীভাবে পূরণ করে তা ব্যাখ্যা করব"
  - "ইন্টারফেস একত্র করে `io.Writer` ও `fmt.Stringer` ব্যবহার করব"
  - "টাইপ assertion ও টাইপ switch ব্যবহার করব"
  - "nil ইন্টারফেস ও nil পয়েন্টার ধরে রাখা ইন্টারফেসের পার্থক্য ব্যাখ্যা করব"
---

মেথড একটি টাইপের আচরণ দেয়। ইন্টারফেস সেই আচরণকে বর্ণনা করে, কিন্তু কোন টাইপটি দেবে তা নামে না। এই টপিকে আগের আকারগুলোকে এমন মান বানাব যা একটিমাত্র ফাংশন কোনকনে টাইপ না জেনেই কাজে লাগাতে পারে।

## বড় ছবি

ইন্টারফেস হলো মেথড-সিগনেচারের এক সেট। কোনো টাইপের সেই মেথডগুলো থাকলেই সে ইন্টারফেসটি পূরণ করে — `implements` বলে কোনো কীওয়ার্ড লিখতে হয় না। ছোট ইন্টারফেসই Go-র রীতি: `io.Writer`-এর একটিমাত্র মেথড, `fmt.Stringer`-এর একটিমাত্র মেথড; বড়গুলো ছোটগুলো একত্র করে তৈরি হয়।

উদাহরণে বিভিন্ন আকারের ক্ষেত্রফল যোগ করা হয়, `io.Writer` দিয়ে লেখা হয়, টাইপ switch দিয়ে আসল টাইপ দেখা হয় এবং বিখ্যাত nil-ইন্টারফেস ফাঁদ দেখানো হয়।

## শিখুন

1. [ইন্টারফেস টাইপ](https://go.dev/ref/spec#Interface_types) — কোনো টাইপকে পূরণ করতে হলে যে মেথডগুলো থাকতে হয়।
2. [Effective Go-তে ইন্টারফেস](https://go.dev/doc/effective_go#interfaces) — ছোট ইন্টারফেস কেন ভালো কাজ করে।
3. [`io.Writer`](https://pkg.go.dev/io#Writer) ও [`fmt.Stringer`](https://pkg.go.dev/fmt#Stringer) — স্ট্যান্ডার্ড লাইব্রেরির দুটি এক-মেথড ইন্টারফেস।
4. [টাইপ assertion](https://go.dev/ref/spec#Type_assertions) — `v, ok := x.(T)` দিয়ে panic ছাড়াই আসল টাইপ যাচাই।

## বুঝুন

**বিনা ঘোষণায় পূরণ।**

```go
type Shape interface {
	Area() float64
}

type Rectangle struct{ Width, Height float64 }
func (r Rectangle) Area() float64 { return r.Width * r.Height }
```

`Rectangle`-এ `Area()` আছে বলেই সে `Shape`-কে পূরণ করে। দুটোকে যুক্ত করার কোনো লেখা নেই। পাঠকের জন্য সম্পর্কটি স্পষ্ট করতে কম্পাইল-টাইম চেক লেখা হয়:

```go
var (
	_ Shape = Rectangle{}
	_ Shape = Circle{}
	_ Shape = &Triangle{}
)
```

`Triangle`-এ pointer রিসিভার আছে, তাই শুধু `*Triangle`-এর মেথড সেটে `Area` আছে। `func (t *Triangle) Area()` `Triangle`-এ `Area` যোগ করে না।

**একত্র করা।** `DescribedShape`, `Shape`-কে `fmt.Stringer`-এর সাথে জোড়া লাগায়:

```go
type DescribedShape interface {
	Shape
	fmt.Stringer
}
```

যার `Area()` ও `String()` — দুটোই আছে, সেই টাইপ এটি পূরণ করে। `writeAreas` `io.Writer` নেয় — একটিমাত্র `Write` মেথড — তাই সে ফাইল, বাফার বা নেটওয়ার্কে কিছু না জেনেই লিখতে পারে।

**টাইপ switch ও টাইপ assertion।** ইন্টারফেস মানের সাথে একটি concrete টাইপ ও একটি মান থাকে। টাইপ switch দুটোই পড়ে:

```go
switch v := s.(type) {
case Rectangle:
	return v.String()
case Circle:
	return v.String()
case *Triangle:
	return fmt.Sprintf("triangle %.1fx%.1f", v.Base, v.Height)
case nil:
	return "<nil shape>"
}
```

টাইপ assertion এক নির্দিষ্ট টাইপ যাচাই করে। নিশ্চিত না হলে comma-ok রূপ ব্যবহার করুন:

```go
c, ok := s.(Circle) // অন্য টাইপে ok == false, panic নয়
```

**Nil-এর ফাঁদ।** nil ইন্টারফেস ও nil পয়েন্টার ধরে রাখা ইন্টারফেস আলাদা:

```go
var empty Shape          // nil ইন্টারফেস
var c *Circle            // nil পয়েন্টার
var holding Shape = c    // ভেতরে nil *Circle সহ অ-নিল ইন্টারফেস

isNilShape(empty)   // true
isNilShape(holding) // false
```

`holding`-এ মেথড ডাকলে ভেতরের পয়েন্টার nil হওয়ায় panic হতে পারে। nil সম্ভব হলে সবসময় আসল মান যাচাই করুন।

সাধারণ বিভ্রান্তি:

- **"কোথায় লিখব যে টাইপটি ইন্টারফেস বাস্তবায়ন করে?"** কোথাও না। পূরণ স্বয়ংক্রিয়; `var _ Interface = Type{}` লাইনটি শুধু একটা যাচাই।
- **"`[]Rectangle` কি `[]Shape` করা যাবে?"** না। স্লাইসে এই ধরনের রূপান্তর হয় না। `main`-এর মতো আলাদা করে `[]Shape` তৈরি করুন।
- **"সব মেথড নিয়ে এক বড় ইন্টারফেস কেন নয়?"** তাহলে প্রতিটি টাইপকে সবগুলো বাস্তবায়ন করতে হতো। ছোট ইন্টারফেস পূরণ ও টেস্ট করা সহজ।
- **"`s.(Circle)` কি সবসময় কাজ করে?"** শুধু তখনই যখন `s`-এর ভেতরে `Circle` আছে। comma-ok না লিখলে ভুল অনুমানে panic হয়।

## অনুশীলন

`07-interfaces/`-এ কাজ করুন।

1. **চালান।** `go run .` মোট ক্ষেত্রফল, বর্ণনা, লেখা লাইন ও nil-ফলাফল দেখায়।
2. **Square যোগ করুন।** `Area()` ও `String()` দিন, `var _ Shape = Square{}` চেক যোগ করুন এবং `shapes`-এ অন্তর্ভুক্ত করুন।
3. **দ্বিতীয় ইন্টারফেস লিখুন।** আয়তক্ষেত্র ও বৃত্তে `Perimeter() float64` যোগ করুন, perimeter-এর জন্য এক ফাংশন লিখে টেস্ট করুন।
4. **`areaOfAny` লিখুন।** `func areaOfAny(v any) (float64, bool)` টাইপ assertion দিয়ে `Shape` খুঁজবে; `int`-এর ক্ষেত্রে `false` ফেরত দেবে। দুই পথই টেস্ট করুন।
5. **লেখা ব্যর্থ করুন।** এমন টাইপ বানান যার `Write([]byte) (int, error)` সবসময় ত্রুটি দেয়, `writeAreas`-এ পাঠান ও ত্রুটি যাচাই করুন।
6. **নিরাপদে ভেঙে দেখুন।** `radiusOf`-এ comma-ok সরিয়ে `c := s.(Circle)` লিখুন, তারপর খসড়া টেস্টে `Rectangle` দিয়ে ডেকে panic পড়ুন।
7. **nil পয়েন্টার বর্ণনা করুন।** `(*Circle)(nil)` ধরে রাখা ইন্টারফেস দিয়ে `describe` ডাকুন ও টেস্টের আগে ফলাফল অনুমান করুন।

ইঙ্গিত: `go doc io.Writer`; একটি টেস্টে `go test -run TestDescribe ./...`; ভুল assertion `go vet ./...` ধরে।

## চেকপয়েন্ট

- [ ] ছোট ইন্টারফেস লিখতে ও স্বয়ংক্রিয় পূরণ ব্যাখ্যা করতে পারি।
- [ ] শুধু `*Triangle` কেন `Shape`-কে পূরণ করে তা বলতে পারি।
- [ ] concrete writer না জেনে `io.Writer` ব্যবহার করতে পারি।
- [ ] টাইপ switch ও comma-ok টাইপ assertion ব্যবহার করতে পারি।
- [ ] nil ইন্টারফেস ও nil পয়েন্টারের পার্থক্য ব্যাখ্যা করতে পারি।
- [ ] এই ফোল্ডারে `go test ./...` পাস করে।

## আরও জানুন

- [Go Spec — Interface types](https://go.dev/ref/spec#Interface_types)
- [Effective Go — Interfaces](https://go.dev/doc/effective_go#interfaces)
- [`io.Writer` ডকুমেন্টেশন](https://pkg.go.dev/io#Writer)
- এই টপিকের কোড: [GitHub-এ 07-interfaces](https://github.com/mahabubone/golang-journey/tree/main/07-interfaces)
