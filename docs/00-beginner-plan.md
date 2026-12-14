# Beginner plan: Go from zero

[PLAN.md](../PLAN.md) assumes you already program. This plan starts earlier and
then feeds into it. Pace: about 1 hour a day, 5 days a week. Go slower if you
need to; finishing a step matters more than the date.

Companion: [00-code-walkthrough.md](00-code-walkthrough.md) explains every line
of the Go code in this repo.

## Step 0: run your first program (day 1)

The exercises are *libraries*: they have no `main` function, so they cannot be
run on their own. Make a playground to run things from.

Create `playground/main.go`:

```go
package main // "main" means: this is a program you can run

import "fmt" // fmt = formatted printing

func main() { // execution starts here
	fmt.Println("Hello, Go")
}
```

From the repo root:

```bash
go run ./playground
```

## Phase 1: language basics (weeks 1 to 3)

Type every example into the playground yourself. Do not copy and paste.

| Week | Learn | Practise in the playground | Read |
|------|-------|----------------------------|------|
| 1 | Variables, types (`int`, `float64`, `string`, `bool`), constants, `:=` and `var`, printing | Temperature converter; area of a circle | Tour of Go: Basics, first half. Go by Example: Values, Variables, Constants |
| 2 | `if`, `for`, `switch`, functions, multiple return values | Even/odd; multiplication table; sum of 1 to 100 | Go by Example: For, If/Else, Switch, Functions |
| 3 | Arrays, slices, maps, `range`, `defer` | Largest number in a list; count letters in a word | Go by Example: Arrays, Slices, Maps, Range, Defer |

Links: <https://go.dev/tour/> and <https://gobyexample.com/>

**Checkpoint:** without looking anything up, write a program that loops over a
slice of numbers and prints the total and the average.

## Phase 2: the repo exercises (weeks 4 to 10)

| Week | Folder | Goal |
|------|--------|------|
| 4 | `exercises/01-basics` | All six functions |
| 5 | `exercises/02-structs-methods` | Structs, methods, pointers |
| 6 | `exercises/03-slices-maps-strings` | How slices share memory |
| 7 | `exercises/04-interfaces`, `05-errors` | Interfaces and error handling |
| 8 | `exercises/06-generics`, then `projects/01-cli-tool` | First real program |
| 9 | `exercises/08-concurrency` | Goroutines and channels |
| 10 | `exercises/09-context`, `10-http` | Cancellation and web servers |

After that, continue with projects 02 and 03 from [PLAN.md](../PLAN.md).
Pointers are new if you have not used C: read Tour of Go, "More types:
Pointers" before week 5.

## How to do one exercise

1. Read the folder's `README.md` and the comment above the function.
2. Replace the `// TODO` and the placeholder `return` with your code.
3. Check that it compiles and has no obvious mistakes:

```bash
go build ./...
```

```bash
go vet ./...
```

4. Call it from the playground and compare the output with what the comment
   promises. A successful build does **not** mean the answer is right.

```go
package main

import (
	"fmt"

	// the import path is the module path (go.mod) plus the folder
	"github.com/Bharath3981/golang-learning/exercises/01-basics"
)

func main() {
	// the name before the dot is the package name, not the folder name
	fmt.Println(basics.Sum(1, 2, 3)) // prints 0 until you implement Sum; then 6
}
```

## Daily habit

- 20 minutes reading, 40 minutes typing code.
- When stuck for more than 30 minutes, ask for a hint, not the solution.
- End each session by noting one thing you learned in the PLAN.md progress log.
