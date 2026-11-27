---
title: "sync প্যাকেজ"
description: "WaitGroup, Mutex, RWMutex ও Once — গরুটিন সমন্বয় ও data race ঠিক করা।"
order: 11
level: intermediate
tags: ["sync", "concurrency", "race"]
module: "11-sync-package"
outcomes:
  - "`sync.WaitGroup` দিয়ে গরুটিনের অপেক্ষা করব"
  - "`Mutex` ও `RWMutex` দিয়ে শেয়ার করা অবস্থা রক্ষা করব"
  - "`sync.Once` দিয়ে কাজ ঠিক একবার চালাব"
  - "`go test -race` দিয়ে data race খুঁজব"
---

টপিক 10-এ মানগুলো চ্যানেল দিয়ে গরুটিনের মধ্যে পাঠানো হয়, ফলে প্রতিটি মানের একটিমাত্র মালিক থাকে। কখনো কয়েকটি গরুটিন সত্যিই এক অবস্থা শেয়ার করে। `sync` সেই কাজের হাতিয়ার দেয়: অপেক্ষা, পারস্পরিক বাদ দেওয়া এবং একবারের জন্য সেটআপ।

## বড় ছবি

**Data race** তখন হয় যখন দুটি গরুটিন একই ভ্যারিয়েবল সমান্তরালে অ্যাক্সেস করে এবং অন্তত একজন লেখে। ফলাফল অনিশ্চিত। এই মডিউলে ১০০০ গরুটিন `UnsafeCounter` বাড়ায় আর প্রোগ্রাম ১০০০-এর বদলে `৯৭১` দেখায় — `value++` এক read-modify-write ক্রিয়া হওয়ায় তিনটি বৃদ্ধি হারিয়ে গেছে।

`sync.WaitGroup` গরুটিনের দলের অপেক্ষা করে। `sync.Mutex` একক অ্যাক্সেস দেয়। `sync.RWMutex` একাধিক পাঠক বা এক লেখককে অনুমতি দেয়। `sync.Once` নিশ্চিত করে একটি ফাংশন একবারই চলে।

## শিখুন

1. [`sync` প্যাকেজ](https://pkg.go.dev/sync) — `WaitGroup`, `Mutex`, `RWMutex`, `Once` ও আরও।
2. [`WaitGroup`](https://pkg.go.dev/sync#WaitGroup) — `Add`, `Done`, `Wait`।
3. [`RWMutex`](https://pkg.go.dev/sync#RWMutex) — পাঠকের জন্য `RLock`, লেখকের জন্য `Lock`।
4. [`Once`](https://pkg.go.dev/sync#Once) — `Do` তার ফাংশন একবার চালায়।
5. [Race detector](https://go.dev/blog/race-detector) — `-race` কীভাবে অসমন্বিত অ্যাক্সেস ধরে।
6. [Effective Go — Concurrency](https://go.dev/doc/effective_go#concurrency) — চ্যানেল না লক বছানো।

## বুঝুন

**অপেক্ষা করা।** `parallel`, `n`টি গরুটিন শুরু করে ও সব শেষ না হওয়া পর্যন্ত থামে:

```go
var wg sync.WaitGroup
wg.Add(n)

for i := 0; i < n; i++ {
	go func(i int) {
		defer wg.Done()
		work(i)
	}(i)
}

wg.Wait()
```

গরুটিন শুরু হওয়ার আগে `Add` হয়, `Done` defer করা হয় যাতে `work` panic করলেও চলে, এবং লুপ ভ্যারিয়েবলটিকে আর্গুমেন্ট হিসেবে পাঠানো হয় — নাহলে সব closure শেষ `i` দেখতে পারতো।

**পারস্পরিক বাদ।** `Counter` প্রতিটি অ্যাক্সেস ধারাবাহিক করে:

```go
func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}
```

`value++` পড়ে, যোগ করে, লেখে। দুটি গরুটিন একসাথে করলে দুজনেই `৫` পড়ে দুজনেই `৬` লিখতে পারে — এক বৃদ্ধি হারিয়ে যায়। Mutex পুরো ক্রমটিকে অন্য লক করা অ্যাক্সেসের জন্য পরমাণু করে। `Value()`-ও লক করে: লেখকের সাথে এক unlocked পাঠকও data race।

**পাঠক ও লেখক।** `Registry`, `RWMutex` ব্যবহার করে:

```go
func (r *Registry) Get(key string) (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.items[key]
	return value, ok
}
```

অনেক `Get` একসাথে চলে; `Set`, `Lock` নিয়ে একক অ্যাক্সেস পায়। `Snapshot`, `RLock` ধরে ম্যাপটি কপি করে, তারপর এক সাধারণ ম্যাপ ফেরত দেয় যা কলার লক ছাড়াই ব্যবহার করতে পারে। এটি `Mutex`-এর চেয়ে সবসময় ভালো নয় — পড়া বেশি হলেই লাভ।

**একবারের সেটআপ।** `InitOnce.Get` প্রতিবার `once.Do` ডাকে, কিন্তু ভেতরের ফাংশন একবারই চলে:

```go
func (i *InitOnce) Get() string {
	i.once.Do(func() {
		i.value = "ready"
		i.calls++
	})
	return i.value
}
```

৫০টি সমান্তরাল কলারও `calls == 1` দেখে। `Reset` নেই; নতুন চক্র চাইলে নতুন `Once` বানান।

**Race detector।** `go test -race ./...` মেমরি অ্যাক্সেসে যাচাই যোগ করে race রিপোর্ট দেয়। আমাদের নিরাপদ টেস্ট পাস করে। ডিটেক্টর কাজে দেখতে এমন টেস্ট যোগ করুন যা `UnsafeCounter.Inc` কয়েকটি গরুটিন থেকে ডাকে — `c.value++`-এ race দেখা যাবে। পরে সেই পরীক্ষা মুছে দিন।

**চ্যানেল না লক?** কোনো মান যখন এক গরুটিনের মালিকানায় যায়, চ্যানেল দিয়ে পাঠান। কয়েকটি গরুটিন যখন এক অবস্থা পড়ে বা বদলায়, mutex ব্যবহার করুন। `sync.Mutex`-ধারী স্ট্রাকচার ব্যবহারের পর কপি করবেন না — কপির আলাদা লক থাকবে, আসলের সুরক্ষা নষ্ট হবে।

সাধারণ বিভ্রান্তি:

- **"পড়াও লক করতে হবে?"** হ্যাঁ, যদি লেখক একসাথে চলতে পারে।
- **"কেন `defer mu.Unlock()`?"** যেকোনো ফেরত পথে আনলক হয়, ক্রিটিকাল সেকশনে panic হলেও।
- **"`RWMutex` কি সবসময় দ্রুত?"** না। শুধু পাঠক বেশি হলে কাজে দেয়।
- **"`Once` আবার ব্যবহার করা যাবে?"** না। এটি একবারের জন্য; নতুন বানান।

## অনুশীলন

`11-sync-package/`-এ কাজ করুন।

1. **চালান।** `go run .` race-প্রবণ কাউন্টার (প্রায়ই ১০০০-এর কম), নিরাপদ কাউন্টার, রেজিস্ট্রি ও once-এর ফল দেখায়।
2. **Race detector-এর সাথে দেখা।** একটি খসড়া টেস্ট লিখুন যা `UnsafeCounter` সমান্তরালে বাড়ায় ও `go test -race -run TestUnsafe ./...` চালান। রিপোর্ট পড়ে টেস্ট মুছুন।
3. **নিরাপদ কাউন্টার ভেঙে দেখুন।** `Counter.Value()` থেকে লক সরান, `go test -race ./...` চালান ও ব্যর্থতা পড়ুন। আবার ঠিক করুন।
4. **`Delete` যোগ করুন।** `Registry`-তে `Lock` ব্যবহার করে `Delete(key string)` যোগ করুন ও key চলে গেছে কি না টেস্ট করুন।
5. **`Len` যোগ করুন।** রিড-লক করা `Len() int` যোগ করে সমান্তরাল লেখার পর টেস্ট করুন।
6. **`Once` `Reset` করার চেষ্টা।** ডকুমেন্টে `Reset` খুঁজুন, না থাকা নিশ্চিত করুন ও নতুন `InitOnce` কেন সমাধান তা ব্যাখ্যা করুন।
7. **চ্যানেল দিয়ে করুন।** `Counter`-কে এমন গরুটিন হিসেবে লিখুন যা চ্যানেলে বৃদ্ধির অনুরোধ পায়, আর `Value` বর্তমান সংখ্যা চায়। টেস্ট করে দুই পদ্ধতি তুলনা করুন।
8. **বেঞ্চমার্ক করুন।** `testing.B` ব্যবহার করে `BenchmarkCounter` যোগ করুন যা N বার বৃদ্ধি করে ও `go test -bench . ./...` চালান।

ইঙ্গিত: `go doc sync.WaitGroup`; `concurrency` কাজে `go test -race ./...` সবচেয়ে কার্যকর কমান্ড।

## চেকপয়েন্ট

- [ ] কেন অনিরাপদ কাউন্টার বৃদ্ধি হারায় তা ব্যাখ্যা করতে পারি।
- [ ] `WaitGroup` দিয়ে গরুটিনের অপেক্ষা করতে পারি।
- [ ] শেয়ার করা অবস্থার পড়া ও লেখা দুটোই লক করি।
- [ ] `RWMutex` কবে উপযোগী ও `Snapshot` কীভাবে লক এড়ায় তা জানি।
- [ ] `sync.Once`-এর গ্যারান্টি ব্যাখ্যা করতে পারি।
- [ ] এই ফোল্ডারে `go test ./...` ও `go test -race ./...` পাস করে।

## আরও জানুন

- [`sync` প্যাকেজ](https://pkg.go.dev/sync)
- [Race detector](https://go.dev/blog/race-detector)
- [Effective Go — Concurrency](https://go.dev/doc/effective_go#concurrency)
- এই টপিকের কোড: [GitHub-এ 11-sync-package](https://github.com/mahabubone/golang-journey/tree/main/11-sync-package)
