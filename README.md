# Racy Counter

[![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)](https://go.dev/) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

This repository contains a small [Go](https://go.dev/) program that demonstrates how concurrent operations can produce an unexpected result due to non-determinism.

## 📊 About

`LimitedCounter` stores a current value (`n`) and a maximum value (`max`). Its value is an atomic integer, so individual reads and updates are safe to perform from multiple goroutines without a mutex.

The `Increment()` method is intended to keep the counter at or below `max`. It first reads the value with `Load()` and, if the value is below `max`, increments it with `Add()`, thereby featuring a *check-then-act* sequence:

```go
if c.n.Load() < c.max {    // Step 1: Check (atomic)
    c.n.Add(1)             // Step 2: Act (atomic)
}
```

Each operation is atomic on its own, but the pair is not atomic as a unit, so another goroutine can run after the check and before the increment. For example, if two goroutines both read `0` while `max` is 1, each passes the check and increments the counter. The final value becomes 2, exceeding `max`.

`main()` waits for both goroutines to finish, then checks whether the counter exceeded its maximum. One possible sequence is:

1. Goroutine A loads `0` and sees that it is below `1`.
2. Goroutine B also loads `0` and sees that it is below `1`.
3. Goroutine A adds 1, so the counter becomes `1`.
4. Goroutine B adds 1, so the counter becomes `2` and exceeds the maximum.

## 📂 Repository structure

```plain
test-counter/
├── LICENSE
├── README.md
├── counter.go
└── run.sh
```

## 🚀 Getting started

### ✅ Prerequisites

Install Go 1.19 or later by following the instructions on the official [downloads page](https://go.dev/dl/). The program uses only the Go standard library.

### ▶️ Running

From the repository root, run:

```bash
go run counter.go
```

If the invariant is violated, the program outputs:

```plain
FAIL: counter=2 exceeds max=1 (race condition detected)
```

The result depends on how the goroutines are scheduled, so a single run may print `OK` even though the implementation does not guarantee the limit. The [run script](run.sh) provided in this repository runs the program 5,000 times by default and reports how many runs passed and failed. A different number of runs can be provided as an argument to the script:

```bash
bash run.sh
bash run.sh 10000
```

An example of output from running the script is:

```plain
passed 4999 of 5000 runs, failed 1
```
