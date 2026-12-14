# Lesson 1: Your first Go program

This folder is a step-by-step walk through the very first things in Go. Each
example is its own small runnable program, and this README explains every
line of them.

| Example | Folder | Topic |
|---|---|---|
| 1 | [`01-hello`](01-hello/main.go) | The smallest program |
| 2 | [`02-packages`](02-packages) | Packages, folders, exported vs unexported |
| 3 | [`03-imports`](03-imports/main.go) | Every way to write an import |
| 4 | [`04-syntax`](04-syntax/main.go) | Semicolons, braces, comments, strings, runes |
| 5 | [`05-printing`](05-printing/main.go) | `fmt.Println`, `Printf`, `Sprintf` and format verbs |

Run any example from the **repo root**:

```bash
go run ./basics/01-hello
go run ./basics/02-packages
go run ./basics/03-imports
go run ./basics/04-syntax
go run ./basics/05-printing
```

> **Why is every example in its own folder?** A folder is one package, and a
> package can only have one `func main()`. Two files with `func main()` in the
> same folder will not compile (`main redeclared in this block`). So each
> program gets its own folder.

---

## 0. The module (`go.mod`)

A Go project is called a **module**. You create one once, at the root:

```bash
go mod init github.com/Bharath3981/golang-learning
```

That writes [`go.mod`](../go.mod), the project's manifest:

```
module github.com/Bharath3981/golang-learning

go 1.24
```

- **`module ...`** is the import path of this project. Every package inside it
  is imported as `<module path>/<folder>`. It only has to be a real URL if you
  publish the code, but using your GitHub path is the convention.
- **`go 1.24`** is the minimum Go version the code needs.
- When you add a third-party dependency (`go get github.com/x/y`), it is
  recorded in `go.mod`, and exact checksums go into `go.sum`. Commit both.

In JavaScript terms, `go.mod` is roughly `package.json`, and `go.sum` is
roughly the lock file.

---

## 1. The smallest program ([`01-hello/main.go`](01-hello/main.go))

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, Go")
}
```

### `package main`

- **Every** `.go` file starts with a package clause: `package <name>`.
- All files in the same folder must use the same package name.
- `main` is a special name. It tells the compiler to build an **executable
  program**. Any other name (`package greet`, `package basics`) builds a
  **library** that other packages import.

### `import "fmt"`

- Brings in the standard library package `fmt` (short for "format"). It
  handles printing and formatting text.
- After importing, you use its exported names through the package name:
  `fmt.Println`, `fmt.Printf`, `fmt.Sprintf`.

### `func main() { ... }`

- `func` declares a function. `main` in `package main` is the **entry point**.
- It takes no arguments and returns nothing. (Command-line arguments are read
  from `os.Args`, and an exit code is set with `os.Exit(code)`.)
- When `main` returns, the whole program ends immediately.

### `fmt.Println("Hello, Go")`

- Prints its arguments separated by spaces, followed by a newline.
- `"Hello, Go"` is a string literal. Strings use double quotes.

### Only declarations at the top level

Outside of functions you may only write declarations: `package`, `import`,
`const`, `var`, `type` and `func`. A statement such as `fmt.Println("x")` at
the top level does not compile. Code runs only when a function is called,
starting from `main`.

---

## 2. Running, building and other `go` commands

| Command | What it does |
|---|---|
| `go run ./basics/01-hello` | Compiles to a temporary binary and runs it |
| `go build ./basics/01-hello` | Writes a binary (`01-hello`) in the current folder |
| `go build -o hello ./basics/01-hello` | Same, with the name you choose |
| `go build ./...` | Compiles everything in the module (checks it all builds) |
| `go fmt ./...` | Formats every file in the standard style |
| `go vet ./...` | Reports suspicious code, such as a wrong `Printf` verb |
| `go doc fmt.Println` | Shows documentation in the terminal |
| `go mod tidy` | Adds missing and removes unused dependencies in `go.mod` |

- `./...` means "this folder and every folder below it".
- Go compiles to a **single native binary**. Nothing has to be installed on
  the target machine to run it (no Node, no runtime). Build it for the right
  OS and CPU and copy it over.
- Everything is **compiled before it runs**, so type errors, unused variables
  and missing imports are caught before a single line executes.

---

## 3. Packages and folders ([`02-packages`](02-packages))

```
basics/02-packages/
  main.go          package main   (the program)
  greet/
    greet.go       package greet  (a library)
    shout.go       package greet  (same package, different file)
```

Rules:

1. **One folder = one package.** `greet.go` and `shout.go` are both
   `package greet` because they share the `greet/` folder.
2. **Files in the same package see each other without importing.**
   `shout.go` calls `Hello` and `punctuation`, which are defined in
   `greet.go`, with no import. Splitting a package into files is purely for
   your own organisation.
3. **A subfolder is a different package.** To use `greet` from `main.go`,
   import it by **module path + folder path**:

   ```go
   import "github.com/Bharath3981/golang-learning/basics/02-packages/greet"
   ```

4. **The package name is what you type before the dot.** By convention the
   package name equals the folder name, so you write `greet.Hello(...)`.
5. Import cycles are not allowed: if `a` imports `b`, then `b` cannot import
   `a`, directly or indirectly.

---

## 4. Exported vs unexported names

Go has no `public`, `private` or `export` keywords. **The first letter decides:**

| Name | Starts with | Visible from |
|---|---|---|
| `Hello`, `Shout`, `Prefix` | Uppercase | Any package that imports `greet` |
| `punctuation` | lowercase | Only inside package `greet` |

```go
fmt.Println(greet.Hello("Bharath")) // ok
fmt.Println(greet.punctuation())    // compile error: cannot refer to unexported name
```

This rule applies to **everything**: functions, constants, variables, types,
struct fields and methods. It is also why the functions in
[`exercises/01-basics`](../exercises/01-basics) are named `Sum`, `MinMax`,
`Divide` and so on.

---

## 5. Imports in depth ([`03-imports/main.go`](03-imports/main.go))

```go
import (
	"fmt"         // standard library
	"strings"     // standard library

	"math/rand"   // package name is the last element: rand

	str "strconv" // alias: call it as str.Itoa(...)

	_ "image/png" // blank import: only runs the package's init()
)
```

- **One import:** `import "fmt"`. **Several:** group them in `import ( ... )`.
  The grouped form is the norm.
- **Standard library** paths are short (`"fmt"`, `"os"`, `"net/http"`).
  **Your own and third-party** packages use full paths
  (`"github.com/user/repo/pkg"`).
- **Package name = last path element** by convention. `"math/rand"` is used as
  `rand`, `"net/http"` as `http`.
- **Alias:** `str "strconv"` gives the package a different local name. Use it
  to avoid a clash between two packages with the same name.
- **Blank import** `_ "image/png"` imports a package only for its side
  effects (its `init()` function registers something). You cannot refer to it.
- **Dot import** `. "fmt"` lets you call `Println` with no prefix. It is
  legal but discouraged, because readers can't tell where names come from.
- You always call through the package name. There is nothing like
  `import { ToUpper } from "strings"`.
- **An unused import is a compile error.** Most editors run `goimports` on
  save, which adds and removes imports for you.
- `gofmt` sorts imports within each group. Convention: standard library
  first, then a blank line, then everything else.

---

## 6. Syntax rules ([`04-syntax/main.go`](04-syntax/main.go))

### Semicolons and braces

The grammar uses semicolons, but the compiler **inserts them automatically**
at the end of a line that ends in an identifier, literal, `)`, `]`, `}` or a
keyword like `return`. Because of that, an opening brace **must** be on the
same line:

```go
func main() {   // ok

func main()     // a semicolon is inserted here...
{               // ...so this is a compile error
```

The same goes for `if`, `for`, `switch` and `else`:

```go
if x > 0 {
	...
} else {        // else must be on the same line as the closing }
	...
}
```

### Unused variables

A local variable that is declared but never used is a **compile error**:
`declared and not used: x`. While sketching, write `_ = x`. The `_` is the
**blank identifier**: a write-only placeholder that discards a value.
(Unused package-level variables and unused function parameters are allowed.)

### Comments

```go
// A line comment.

/*
A block comment.
*/
```

A comment placed directly above an exported name is its **documentation**.
It should be a full sentence that starts with the name:

```go
// Hello returns a greeting for name.
func Hello(name string) string { ... }
```

`go doc` and pkg.go.dev display these comments.

### Strings and runes

| Literal | Kind | Notes |
|---|---|---|
| `"Hi\n"` | interpreted string | Escapes work: `\n`, `\t`, `\"`, `\\`, `\u00e9` |
| `` `C:\path` `` | raw string | No escapes, can span lines. Good for regex, JSON, paths |
| `'G'` | rune | One Unicode character. Its value is a number (71) |

Single quotes are **not** strings. `'hello'` is a compile error. A rune
printed with `Println` shows its number; convert with `string(r)` or print it
with `%c` to see the character.

### Formatting is not a choice

`gofmt` decides indentation (tabs), spacing and alignment. Every Go codebase
looks the same, so there are no style debates. Turn on format-on-save in your
editor.

### Identifiers

- Letters, digits and `_`, not starting with a digit. Unicode letters are allowed.
- Go style is **camelCase** (`maxSize`) or **PascalCase** (`MaxSize`) for
  exported names. Not `snake_case`.
- Acronyms keep one case: `userID`, `HTTPServer`, `parseURL`.
- Short names are normal for short scopes: `i`, `n`, `err`, `ctx`.

---

## 7. Printing ([`05-printing/main.go`](05-printing/main.go))

| Function | Output |
|---|---|
| `fmt.Println(a, b)` | Values separated by spaces, newline at the end |
| `fmt.Print(a, b)` | No newline; adds spaces only between non-string values |
| `fmt.Printf(format, args...)` | Formatted with verbs, no automatic newline |
| `fmt.Sprintf(format, args...)` | Like `Printf`, but **returns** the string |
| `fmt.Sprint`, `fmt.Sprintln` | Like `Print`, `Println`, but return the string |
| `fmt.Fprintf(w, ...)` | Writes to any writer, such as `os.Stderr` or a file |
| `fmt.Errorf(format, args...)` | Builds an `error` value (covered in the errors lesson) |

### Format verbs

| Verb | Meaning | Example | Output |
|---|---|---|---|
| `%v` | Default format of any value | `{Bharath 30}` | `{Bharath 30}` |
| `%+v` | Struct with field names | | `{Name:Bharath Age:30}` |
| `%#v` | Go syntax for the value | | `main.user{Name:"Bharath", Age:30}` |
| `%T` | The value's type | | `main.user` |
| `%d` | Integer in base 10 | `42` | `42` |
| `%b`, `%o`, `%x` | Binary, octal, hex | `255` | `11111111`, `377`, `ff` |
| `%f`, `%.2f` | Float, with precision | `3.14159` | `3.141590`, `3.14` |
| `%e`, `%g` | Scientific, compact float | | `3.141590e+00`, `3.14159` |
| `%s` | String | `"go"` | `go` |
| `%q` | Quoted string | `"go"` | `"go"` |
| `%t` | Boolean | `true` | `true` |
| `%c` | Rune as a character | `'G'` | `G` |
| `%p` | Pointer address | `&u` | `0xc000010000` |
| `%%` | A literal percent sign | | `%` |

Width and padding go between `%` and the verb: `%5d` (pad to 5), `%05d` (pad
with zeros), `%-6s` (left align in 6), `%8.2f` (width 8, 2 decimals).

`go vet` checks that each verb matches its argument's type, so
`fmt.Printf("%d", "hi")` is reported before you run anything.

---

## 8. All 25 keywords

```
break     default      func    interface  select
case      defer        go      map        struct
chan      else         goto    package    switch
const     fallthrough  if      range      type
continue  for          import  return     var
```

That is the whole list. Every one of them is covered in the lessons that
follow.

---

## 9. Try it yourself

1. Run all five examples.
2. In `01-hello`, move the `{` of `func main()` onto its own line and run it.
   Read the error.
3. In `03-imports`, add `"os"` to the imports without using it. Read the error.
4. In `02-packages/main.go`, uncomment the `greet.punctuation()` line. Read the
   error.
5. In `05-printing`, change one `%d` to `%s` and run `go vet ./basics/...`.

**Next:** Lesson 2, variables, constants, basic types and zero values.
