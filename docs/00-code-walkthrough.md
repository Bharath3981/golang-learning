# Line-by-line walkthrough of the Go code in this repo

Read one section when you start that exercise. There is no need to read it all
at once. Line numbers match the files as they are before you edit them.

The functions are **stubs**: they return a placeholder so the code compiles.
This guide explains them without giving away the solutions.

## Things that appear in every file

| Syntax | Meaning |
|--------|---------|
| `// text` | A comment. The compiler ignores it. A comment directly above a declaration is its documentation (`go doc` shows it). |
| `package x` | Every file starts by saying which package (group of code) it belongs to. |
| `import "x"` | Makes another package usable. An unused import is a compile error. |
| `func name(a int) string` | A function taking an `int` called `a` and returning a `string`. The type comes **after** the name. |
| `{ }` | Start and end of a block. The `{` must be on the same line as `func`, `if`, `for`. |
| `Name` vs `name` | Capital first letter = exported (usable from other packages). Lowercase = private to the package. |
| Zero value | What a variable holds before you set it: `0`, `""`, `false`, or `nil` ("nothing", for slices, maps, pointers, channels, functions, interfaces). |

---

## go.mod

- **Line 1** `module github.com/Bharath3981/golang-learning`: the name of this project. All import paths inside it start with this.
- **Line 3** `go 1.24`: the minimum Go version needed.

---

## exercises/01-basics/basics.go

- **Lines 1–4**: package documentation comment.
- **Line 5** `package basics`: the package name. The folder is `01-basics`, but code refers to it as `basics`.
- **Line 7** `import "errors"`: the standard library package for creating error values.
- **Line 10** `var ErrDivideByZero = errors.New("divide by zero")`: `var` declares a variable. It lives outside any function, so it is package-wide. `errors.New` creates an error with that message. A predefined error like this is called a *sentinel error*: callers can check for this exact value.
- **Line 13** `func Sum(nums ...int) int {`: `...int` means *variadic*: you may pass any number of ints (`Sum()`, `Sum(1,2,3)`). Inside the function, `nums` is a slice (a list) of ints. The final `int` is the return type.
- **Line 14** `// TODO`: your work goes here.
- **Line 15** `return 0`: placeholder result.
- **Line 16** `}`: end of the function.
- **Line 20** `func MinMax(nums []int) (min, max int, ok bool) {`: `[]int` is a slice of ints. The second parentheses list **three return values**, each with a name. `min, max int` means both are ints. Named results are ordinary variables that start at their zero value. `ok bool` is the Go convention for "did this work?". Note: inside this function the names `min` and `max` hide Go's built-in `min` and `max` functions.
- **Line 22** `return`: a *bare return*. It returns the current values of `min`, `max`, `ok` (now `0, 0, false`).
- **Line 27** `func Divide(a, b int) (quotient, remainder int, err error) {`: two int inputs; returns two ints and an `error`. `error` is a built-in type; `nil` means "no error". By convention it is the last result.
- **Line 29** `return`: returns `0, 0, nil` for now.
- **Line 35** `func FizzBuzz(n int) []string {`: returns a slice of strings.
- **Line 37** `return nil`: `nil` is an empty, not yet created slice.
- **Line 42** `func Grade(score int) string {`: takes a score, returns a letter.
- **Line 44** `return ""`: `""` is the empty string.
- **Line 51** `func DeferOrder(n int) (order []int) {`: one named result, a slice called `order`. `defer` (which you will write) schedules a call to run when the function is about to return. Deferred calls run in reverse order: last in, first out.
- **Line 53** `return`: returns `order`. Deferred functions run *after* this line starts and can still change `order`. That is why the result is named.

---

## exercises/02-structs-methods/structs.go

- **Lines 1–5**: documentation, package name, import of `errors`.
- **Line 8** `var ErrInsufficientFunds = ...`: another sentinel error.
- **Line 11** `type Rectangle struct {`: `type` defines a new type. A `struct` is a group of named fields, like a record.
- **Line 12** `Width, Height float64`: two decimal-number fields.
- **Line 16** `func (r Rectangle) Area() float64 {`: a **method**. `(r Rectangle)` is the *receiver*: the function belongs to `Rectangle`, you call it as `rect.Area()`, and `r` is the rectangle inside.
- **Line 18** `return 0`: placeholder.
- **Line 24** `func (r Rectangle) Scale(f float64) {`: no return type, so it returns nothing. `r` is a **copy** of your rectangle.
- **Line 25** `r.Width *= f`: short for `r.Width = r.Width * f`. The dot reads a field.
- **Line 26** `r.Height *= f`: same for height. Both lines change the copy, so the caller sees no change. This bug is deliberate. A *pointer receiver* (`*Rectangle`, meaning "the address of a Rectangle") lets a method change the original.
- **Line 31** `type Account struct {`: a new struct type.
- **Line 32** `Owner string`: capital `O`, visible to other packages.
- **Line 33** `balance int`: lowercase, so only this package can touch it.
- **Line 37** `func NewAccount(owner string, initial int) *Account {`: a plain function, not a method. Go has no constructors; `NewX` is the naming habit. `*Account` means "pointer to an Account".
- **Line 39** `return nil`: a pointer that points to nothing. Using `.Balance()` on it once you write that method would crash (panic), so implement this first.
- **Line 43** `func (a *Account) Balance() int {`: method with a pointer receiver.
- **Line 45** `return 0`: placeholder.
- **Line 49** `func (a *Account) Deposit(amount int) {`: changes the account, so it needs the pointer.
- **Line 55** `func (a *Account) Withdraw(amount int) error {`: returns only an error: `nil` on success.
- **Line 57** `return nil`: placeholder.
- **Lines 61–63** `type Animal struct { Name string }`: a struct with one field.
- **Line 66** `func (a Animal) Describe() string {`: method on `Animal`, value receiver because it only reads.
- **Line 68** `return ""`: placeholder.
- **Line 72** `type Dog struct {`: a new struct.
- **Line 73** `Animal`: a field with a type but no name. This is **embedding**: `Dog` gets `Animal`'s fields and methods, so `dog.Name` and `dog.Describe()` work.
- **Line 74** `Breed string`: an ordinary field.
- **Line 79** `func (d Dog) Bark() string {`: method on `Dog`.
- **Line 81** `return ""`: placeholder.

---

## exercises/03-slices-maps-strings/collections.go

- **Lines 1–2**: documentation and package name. There are no imports yet; add the ones you use.
- **Line 7** `func WordCount(s string) map[string]int {`: `map[string]int` is a lookup table from a string (key) to an int (value).
- **Line 9** `return nil`: a nil map. You can read from it, but writing to it panics. Create one with `make` before adding entries.
- **Line 14** `func Dedupe(in []int) []int {`: takes a slice, returns a slice.
- **Line 16** `return nil`: placeholder.
- **Line 21** `func Chunk(in []int, size int) [][]int {`: `[][]int` is a slice of slices.
- **Line 23** `return nil`: placeholder, and also the correct answer when `size <= 0`.
- **Line 30** `func AppendSafe(base []int, v int) []int {`: a slice is a small header (pointer to an array, length, capacity). `append` may write into the array the caller also uses. Your job is to prevent that.
- **Line 32** `return nil`: placeholder.
- **Line 36** `func Reverse(s string) string {`: a string is stored as bytes. A *rune* is one Unicode character and may use several bytes.
- **Line 38** `return ""`: placeholder.
- **Line 43** `func RuneCount(s string) int {`: counts characters, not bytes.
- **Line 45** `return 0`: placeholder.

---

## exercises/04-interfaces/interfaces.go

- **Lines 1–5**: documentation, package name, import of `io` (input/output interfaces).
- **Line 8** `type Shape interface {`: an **interface** is a list of methods. Any type that has all of them *is* a `Shape`, automatically.
- **Line 9** `Area() float64`: required method.
- **Line 10** `Perimeter() float64`: required method.
- **Line 14** `type Circle struct{ Radius float64 }`: a struct written on one line.
- **Line 15** `type Square struct{ Side float64 }`: same.
- **Lines 17–21**: instructions. `var _ Shape = Circle{}` creates a `Circle`, checks it fits `Shape`, then throws it away (`_` is the "ignore this" name). It fails to compile until both methods exist.
- **Line 24** `func TotalArea(shapes []Shape) float64 {`: a slice that can mix circles and squares.
- **Line 26** `return 0`: placeholder.
- **Line 31** `func LargestFirst(shapes []Shape) []Shape {`: returns a sorted copy.
- **Line 33** `return nil`: placeholder.
- **Line 37** `type Celsius float64`: a new type built on `float64`. It can have its own methods.
- **Line 39**: the TODO to add `String()`, which `fmt` calls when printing the value.
- **Line 43** `type CountingWriter struct {`: wraps another writer.
- **Line 44** `W io.Writer`: the writer being wrapped. `io.Writer` is an interface with one `Write` method (files, network connections, buffers).
- **Line 45** `Count int64`: a 64-bit integer running total.
- **Line 49** `func (c *CountingWriter) Write(p []byte) (int, error) {`: takes bytes, returns how many were written and any error. Having this method makes `*CountingWriter` an `io.Writer`.
- **Line 51** `return 0, nil`: placeholder: "wrote nothing, no error".

---

## exercises/05-errors/errors.go

- **Lines 1–5**: documentation, package `errs` (a different name so it does not clash with the standard `errors`), import.
- **Line 8** `var ErrNotFound = errors.New("not found")`: sentinel error.
- **Lines 12–15** `type ValidationError struct { Field string; Msg string }`: your own error type that carries details.
- **Line 19** `func (e *ValidationError) Error() string {`: any type with `Error() string` counts as an `error`.
- **Line 21** `return ""`: placeholder.
- **Lines 25–27** `type UserStore struct { users map[int]string }`: a private map from user id to name.
- **Line 30** `func NewUserStore(users map[int]string) *UserStore {`: constructor function.
- **Line 31** `return &UserStore{users: users}`: already complete. `UserStore{users: users}` builds the struct (field name: value); `&` takes its address, giving a pointer.
- **Line 37** `func (s *UserStore) Get(id int) (string, error) {`: returns a name or an error.
- **Line 39** `return "", nil`: placeholder.
- **Line 45** `func ParseAge(s string) (int, error) {`: turns text into a number, with validation.
- **Line 47** `return 0, nil`: placeholder.
- **Line 56** `func Describe(err error) string {`: takes any error and returns a message.
- **Line 58** `return ""`: placeholder.

---

## exercises/06-generics/generics.go

**Generics** let one function work with many types. `[T any]` declares a *type
parameter*: a stand-in named `T`, filled in when you call the function.

- **Lines 1–4**: documentation, package name, import of `cmp` (comparison helpers).
- **Line 7** `func Map[T, U any](in []T, f func(T) U) []U {`: two type parameters. Takes a slice of `T` and a function `f` turning a `T` into a `U`; returns a slice of `U`. `any` means "no restrictions".
- **Line 9** `return nil`: placeholder.
- **Line 13** `func Filter[T any](in []T, keep func(T) bool) []T {`: `keep` answers yes or no for each element.
- **Line 15** `return nil`: placeholder.
- **Line 19** `func Reduce[T, A any](in []T, init A, f func(A, T) A) A {`: combines all elements into one value of type `A`, starting at `init`.
- **Line 21** `return init`: placeholder.
- **Line 26** `func Max[T cmp.Ordered](in []T) (max T, ok bool) {`: `cmp.Ordered` is a *constraint*: `T` must support `<` and `>`.
- **Line 28** `return`: returns the zero value of `T` and `false`.
- **Lines 32–34** `type Stack[T any] struct { items []T }`: a stack (last in, first out) of any one type, stored in a slice.
- **Line 37** `func (s *Stack[T]) Push(v T) {`: add an item. Pointer receiver, since it changes the stack.
- **Line 42** `func (s *Stack[T]) Pop() (v T, ok bool) {`: remove the top item.
- **Line 44** `return`: zero value and `false`.
- **Line 48** `func (s *Stack[T]) Len() int {`: number of items.
- **Line 50** `return 0`: placeholder.
- **Line 54** `type Set[T comparable] map[T]struct{}`: a set is a map where only the keys matter. `struct{}` is an empty value that uses no memory. `comparable` means `T` supports `==`.
- **Line 57** `func NewSet[T comparable](items ...T) Set[T] {`: builds a set from any number of items.
- **Line 59** `return nil`: placeholder.
- **Line 63** `func (s Set[T]) Has(v T) bool {`: is `v` in the set? A map is already a reference, so no pointer is needed.
- **Line 65** `return false`: placeholder.
- **Line 69** `func (s Set[T]) Intersect(other Set[T]) Set[T] {`: items in both sets.
- **Line 71** `return nil`: placeholder.

---

## exercises/08-concurrency/concurrency.go

A **goroutine** is a function running at the same time as others (`go f()`). A
**channel** is a pipe that goroutines use to send values to each other.

- **Lines 1–7**: documentation, including how to run with the race detector.
- **Line 9** `import "sync"`: locks and other coordination tools.
- **Line 14** `func ParallelSum(nums []int, parts int) int {`: split the work into `parts`.
- **Line 16** `return 0`: placeholder.
- **Line 21** `func Generate(nums ...int) <-chan int {`: `<-chan int` is a channel you can only **receive** from.
- **Line 23** `return nil`: a nil channel. Receiving from it blocks forever.
- **Line 28** `func Square(in <-chan int) <-chan int {`: reads one channel, produces another.
- **Line 30** `return nil`: placeholder.
- **Line 36** `func Merge(chans ...<-chan int) <-chan int {`: any number of input channels, one output.
- **Line 38** `return nil`: placeholder.
- **Lines 42–46** `type Result struct {...}`: one job's input text, numeric output, and error.
- **Line 51** `func WorkerPool(jobs []string, workers int, process func(string) (int, error)) []Result {`: `process` is a function you pass in. A fixed number of goroutines call it.
- **Line 53** `return nil`: placeholder.
- **Lines 57–60** `type SafeCounter struct {...}`: `mu sync.Mutex` is a lock; `counts map[string]int` holds the totals. The lock stops two goroutines changing the map at once.
- **Line 64** `func (c *SafeCounter) Inc(key string) {`: add one for `key`. It must be a pointer receiver: copying a mutex breaks it.
- **Line 69** `func (c *SafeCounter) Value(key string) int {`: read the total.
- **Line 71** `return 0`: placeholder.

---

## exercises/09-context/ctx.go

A **context** carries a "please stop now" signal and deadlines through your code.

- **Lines 1–2**: documentation and package name.
- **Lines 4–7** `import ( "context" "time" )`: parentheses import several packages at once.
- **Line 11** `func SleepContext(ctx context.Context, d time.Duration) error {`: `ctx` comes first by convention; `time.Duration` is a length of time such as `2 * time.Second`.
- **Line 13** `return nil`: placeholder.
- **Line 19** `func WithTimeout(ctx context.Context, d time.Duration, fn func(context.Context) error) error {`: runs `fn` with a time limit.
- **Line 21** `return nil`: placeholder.
- **Line 27** `func Retry(ctx context.Context, attempts int, delay time.Duration, fn func() error) error {`: call `fn` again if it fails.
- **Line 29** `return nil`: placeholder.
- **Line 35** `func FirstOf(ctx context.Context, fns ...func(context.Context) (string, error)) (string, error) {`: any number of functions; the first success wins.
- **Line 37** `return "", nil`: placeholder.

---

## exercises/10-http/server.go

- **Lines 1–3**: documentation and package `server`.
- **Line 5** `import "net/http"`: the standard web server and client.
- **Lines 7–20**: the specification. `GET` and `POST` are HTTP methods; `200`, `400`, `405` are status codes (OK, bad request, method not allowed); JSON is the text data format.
- **Line 21** `func NewServer() http.Handler {`: returns something that can answer web requests.
- **Line 22** `mux := http.NewServeMux()`: `:=` declares a variable and infers its type. A *mux* is a router: it sends each URL to the matching function.
- **Line 23**: the TODO to register your routes.
- **Line 24** `return mux`: the router is itself an `http.Handler`.
- **Line 25** `}`: end of the function. This only builds the server. To listen on a port you need a `main` program that calls `http.ListenAndServe`, as the folder's README describes.
