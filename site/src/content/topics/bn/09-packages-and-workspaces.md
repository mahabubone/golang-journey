---
title: "প্যাকেজ ও ওয়ার্কস্পেস"
description: "কোড প্যাকেজে ভাগ করুন, exported/unexported ও internal/ বুঝুন এবং go.work দিয়ে মডিউল জুড়ে কাজ করুন।"
order: 9
level: beginner
tags: ["packages", "modules", "workspace"]
module: "09-packages-and-workspaces"
outcomes:
  - "এক মডিউলকে একাধিক প্যাকেজে ভাগ করে পূর্ণ পথ দিয়ে ইম্পোর্ট করব"
  - "exported ও unexported নাম এবং `internal/`-এর সীমা ব্যাখ্যা করব"
  - "একই প্যাকেজের ভেতর ও বাইরের টেস্ট লিখব"
  - "মডিউলজুড়ে `go.work`, `go mod tidy` ও `go work sync` ব্যবহার করব"
---

এ পর্যন্ত প্রতিটি টপিক ছিল এক ফোল্ডার, এক `main` প্যাকেজ। এই টপিকে গঠন খুলে দেখব: এক মডিউলের ভেতরে একাধিক প্যাকেজ, সীমাবদ্ধ দৃশ্যমানতাসহ একটি `internal/` প্যাকেজ এবং সব নয়টি টপিক মডিউলকে জোড়া লাগানো ওয়ার্কস্পেস।

## বড় ছবি

**মডিউল** হলো `go.mod`-সহ এক ফোল্ডার — সংস্করণ ও নির্ভরতার একক। **প্যাকেজ** হলো `.go` ফাইলের এক ফোল্ডার যারা একসাথে কম্পাইল হয়। এক মডিউলে অনেক প্যাকেজ থাকতে পারে; প্রতিটি প্যাকেজ ঠিক এক মডিউলের অন্তর্গত।

এই রিপোজিটরি আলাদা মডিউলের এক ওয়ার্কস্পেস। তাই প্রতিটি টপিকের নিজস্ব `go.mod` আছে, আবার মূল `go.work` `make test`-কে সবগুলোতে পৌঁছে দেয়।

## শিখুন

1. [প্যাকেজ](https://go.dev/tour/basics/1) — প্রতিটি ফাইল প্যাকেজ ক্লস দিয়ে শুরু হয়; `main` হলো সেই প্যাকেজ যা `executable` তৈরি করে।
2. [Export করা নাম](https://go.dev/tour/basics/3) — প্রথম অক্ষর বড় হাতের হলে নামটি প্যাকেজের বাইরে দেখা যায়।
3. [Import declarations](https://go.dev/ref/spec#Import_declarations) — ইম্পোর্টে মডিউলের পূর্ণ পথ ও প্যাকেজ ফোল্ডার লিখতে হয়।
4. [নির্ভরতা পরিচালনা](https://go.dev/doc/modules/managing-dependencies) ও [মডিউল লেআউট](https://go.dev/doc/modules/layout) — `go.mod`, `go.sum`, `go mod tidy`।
5. [ওয়ার্কস্পেস](https://go.dev/ref/mod#workspaces) — `go.work` কয়েকটি মডিউলকে প্রকাশ না করেই একসাথে ব্যবহার করতে দেয়।

## বুঝুন

**তিন প্যাকেজের এক মডিউল।** `go list ./...` তিনটি পথ দেখায়:

```
github.com/mahabubone/golang-journey/09-packages-and-workspaces
github.com/mahabubone/golang-journey/09-packages-and-workspaces/internal/textutil
github.com/mahabubone/golang-journey/09-packages-and-workspaces/report
```

ইম্পোর্ট পথ হলো `go.mod`-এর মডিউল পথের সাথে ফোল্ডার নাম যোগ করে। `report` বা `internal/textutil`-এ আলাদা `go.mod` নেই — সাবপ্যাকেজ মূল মডিউলেই থাকে।

**প্যাকেজ ব্যবহার।** `main.go` দুটোই ইম্পোর্ট করে, ভেতরে কী আছে তা জানে না:

```go
import (
	"github.com/mahabubone/golang-journey/09-packages-and-workspaces/internal/textutil"
	"github.com/mahabubone/golang-journey/09-packages-and-workspaces/report"
)

b.WriteString(report.Line(textutil.Title(item), "done"))
```

`report.Line` লেবেলে ফাঁকা জায়গা দেয়; `textutil.Title` শব্দের প্রথম অক্ষর বড় করে। কোনোটিই অন্যটির কথা জানে না, `main` দুটোকে জোড়া লাগায়।

**Export বনাম unexported।** `textutil`-এ `Title` ও `Normalize` বড় হাতের, তাই কলার দেখতে পায়। `clean` ছোট হাতের, তাই ব্যক্তিগত:

```go
func Title(s string) string  { /* exported */ }
func clean(s string) string  { /* শুধু প্যাকেজের ভেতরে */ }
```

একই ফোল্ডারের দুটি টেস্ট ফাইল পার্থক্য দেখায়। `textutil_test.go` `package textutil` ব্যবহার করে ও `clean` ডাকতে পারে; `external_test.go` `package textutil_test` ব্যবহার করে ও শুধু export করা নাম পায়। দুটো এক টেস্ট বাইনারিতে কম্পাইল হয়, তাই এক ফোল্ডার থেকে ভেতরের ও বাইরের — দুধরনের টেস্ট পাওয়া যায়।

**`internal/`** Go শুধু `internal/`-এর মূল ফোল্ডারের ভেতরের কোডকেই তার নিচের প্যাকেজ ইম্পোর্ট করতে দেয়। অর্থাৎ এই মডিউল `internal/textutil` ব্যবহার করতে পারে, কিন্তু অন্য টপিক মডিউল পারে না — ওয়ার্কস্পেসে সব মডিউল থাকলেও। এটি এমন অভ্যন্তরীণ বিশদের জন্য সীমা যা আপনি নিজে বদলাতে পারেন।

**ওয়ার্কস্পেস।** মূল `go.work` সব টপিক মডিউল তালিকাভুক্ত করে:

```
go 1.22

use (
	./01-hello-world
	...
	./09-packages-and-workspaces
)
```

`make test` মডিউল ধরে ধরে `go test ./...` চালায়, ফলে এখানের তিন প্যাকেজেই পৌঁছে যায়। `make tidy` প্রতি মডিউলে `go mod tidy` চালায়; `make sync` মূলে `go work sync` চালায়। নির্ভরতা ওয়ার্কস্পেসে নয়, মডিউলেই রাখাই প্রতিটি টপিককে আলাদাভাবে চালনাযোগ্য করে।

সাধারণ বিভ্রান্তি:

- **"প্যাকেজ নাম কি ফোল্ডারের সমান হতে হবে?"** রীতিগতভাবে হ্যাঁ, কিন্তু ইম্পোর্ট পথ ফোল্ডার থেকে আর চিহ্ন `package` ক্লস থেকে আসে। দুটো এক রাখলে বিভ্রান্তি কমে।
- **"`internal` মানে এক ফাইলের জন্য ব্যক্তিগত?"** না। এটি ফোল্ডার-স্তরের ইম্পোর্ট নিয়ম: শুধু মূল গাছের কোডই ইম্পোর্ট করতে পারে।
- **"এক মডিউল কি অন্য মডিউল ইম্পোর্ট করতে পারে?"** হ্যাঁ, `go.work` স্থানীয়ভাবে দেখা যোগ্য করে। ওয়ার্কস্পেসের বাইরে `require` ও প্রকাশিত সংস্করণ (বা `replace`) লাগবে।
- **"সাবপ্যাকেজের নিজস্ব `go.mod` লাগবে?"** না। আলাদা সংস্করণ নিয়ন্ত্রণ চাইলেই ফোল্ডারে `go.mod` দিন — যা ঠিক প্রতিটি নম্বরযুক্ত টপিক করা।

## অনুশীলন

`09-packages-and-workspaces/`-এ কাজ করুন।

1. **চালান।** `go run .` তিনটি ফাঁকা-বসানো রিপোর্ট লাইন প্রিন্ট করে।
2. **প্যাকেজ তালিকা করুন।** `go list ./...` চালান ও তিন পথের নাম বলুন।
3. **প্যাকেজ যোগ করুন।** `summary/summary.go`-তে `Count(items []string) int` লিখুন, `main.go`-তে ইম্পোর্ট করুন ও `summary/summary_test.go` যোগ করুন।
4. **exported কনস্ট্যান্ট যোগ করুন।** `report`-এ `const Version = "1.0"` রাখুন এবং `report_test.go` থেকে পড়ুন।
5. **সীমা যাচাই করুন।** অন্য টপিক মডিউল থেকে `09-packages-and-workspaces/internal/textutil` ইম্পোর্ট করলে কী হবে আগে বলুন। কম্পাইলার কেন নিষেধ করে ব্যাখ্যা করুন।
6. **ফোল্ডার বদলান।** `report/` কে `format/` নাম দিন, দুটি ইম্পোর্ট পথ বদলান এবং মূল থেকে `make test` চালান।
7. **ওয়ার্কস্পেস কমান্ড।** মূল থেকে `make tidy`, `make sync`, `make test` চালান। কোন কমান্ড কোন ফাইল বদলে তা বলুন।
8. **নিরাপদে ভেঙে দেখুন।** `Title` কে ছোট হাতের `title` করুন, টেস্ট চালান ও `main.go` এবং `external_test.go`-র কম্পাইল ত্রুটি পড়ুন। আবার ঠিক করুন।

ইঙ্গিত: `go doc ./...` লোকাল প্যাকেজ দেখায়; `go list -deps .` ইম্পোর্ট গ্রাফ দেখায়; `grep -R "internal/textutil" --include=*.go .` ব্যবহারকারী খুঁজে দেয়।

## চেকপয়েন্ট

- [ ] প্যাকেজে কোড ভাগ করে পূর্ণ পথ দিয়ে ইম্পোর্ট করতে পারি।
- [ ] কোন নাম export হয় ও কোনটি ব্যক্তিগত থাকে তা জানি।
- [ ] `internal/` কী নিষেধ করে তা ব্যাখ্যা করতে পারি।
- [ ] `package x` ও `package x_test` — দুধরনের টেস্ট লিখতে পারি।
- [ ] `go.work`, `go mod tidy` ও `go work sync`-এর কাজ আলাদা করতে পারি।
- [ ] এই ফোল্ডারে `go test ./...` ও মূলে `make test` পাস করে।

## আরও জানুন

- [A Tour of Go — Packages](https://go.dev/tour/basics/1)
- [Module layout](https://go.dev/doc/modules/layout)
- [Workspaces](https://go.dev/ref/mod#workspaces)
- এই টপিকের কোড: [GitHub-এ 09-packages-and-workspaces](https://github.com/mahabubone/golang-journey/tree/main/09-packages-and-workspaces)
