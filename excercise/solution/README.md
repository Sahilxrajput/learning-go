# Your submissions

Edit the numbered `main.go` files here. They start as copies of the question templates, not completed solutions. Keep the function names/signatures and complete the TODOs.

From the project root:

```powershell
cd excercise
go run ./solution/01-profile
go test ./solution/01-profile -v
```

For an input exercise:

```powershell
"8 12" | go run ./solution/11-input-sum
go test ./solution/11-input-sum -v
```

Check all submissions:

```powershell
go test ./solution/...
```

Tests fail until you complete each exercise. Focus on one folder at a time. Read the expected and actual output in failures; edit your submission, not the tests.

For automated tests, print only the requested results, without input prompts. Whitespace differences are ignored. For question 9, use Maya as the name and print the two names followed by the updated salary on separate lines. For question 6, keep the default call as add(60, 50); try the other example manually and restore the default before testing.

Questions 2–5 test your functions directly; also run main to check your printing. Output tests cannot prove that you used the requested struct or if-initializer, so review those requirements yourself. The testutil folder is test support code; you do not need to learn or edit it yet.

Format an answer after editing:

```powershell
gofmt -w ./solution/01-profile/main.go
```
