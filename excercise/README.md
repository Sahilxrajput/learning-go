# Go practice: what you have learned so far

These questions are based on your numbered lesson folders:

| Your lesson | Topics to practise |
| --- | --- |
| `01.varibles` | Variables, functions, return values, concatenation, `if` / `else if` / `else`, structs |
| `02.strings` | `fmt.Print`, `fmt.Println`, `fmt.Printf`, `fmt.Sprintf`, formatting values |
| `04.structure` | Struct literals, nested structs, embedded structs, anonymous structs |
| `05.input` | `fmt.Scan`, checking errors, `make([]int, n)`, indexing, `for` loops |

Start with [the question templates](question/README.md) and work in order. Each numbered folder has a `main.go` containing the question, examples, and TODOs. The [practice questions](practice-questions.md) are also available as one reading guide.

Complete the matching `main.go` under [solution](solution/README.md). These are your submission files, not an answer key. Leave `question` as reusable templates for other learners. From the project root:

```powershell
cd excercise
go run ./solution/01-profile
go test ./solution/01-profile -v
```

Each program has its own folder so multiple `main` functions do not clash. You can use `fmt` for every question. For input questions, check the error from each `fmt.Scan`; print `Invalid input` and stop when scanning fails. Use single-word names and cities because `fmt.Scan` separates input at whitespace. For automated tests, omit input prompts and print only the requested results.

Run `go test ./solution/...` from `excercise` to check all submissions. Unfinished exercises are expected to fail. Tests check output and function results; you should also review whether your code uses the requested concepts. See the solution README for details.
