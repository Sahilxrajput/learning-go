# Practice questions

Work through these using your current lessons. Start from the `.go` templates in `question` and complete the matching files in `solution`. Example outputs show the required result; omit extra input prompts when using the supplied tests. For questions with several examples, run the program separately for each example.

## 1. Print a profile

Create variables for a name, an age, a balance, and a boolean called `isStudent`. Use `fmt.Printf` to print them. Show the balance with exactly two decimal places.

For `Maya`, `16`, `1250.5`, and `true`, print:

```text
Name: Maya
Age: 16
Balance: 1250.50
Student: true
```

Practise: variables, `%s`, `%d`, `%.2f`, `%t`, and newlines.

## 2. Build a message

Write `welcome(name, city string) string`. It must return a message using string concatenation. Print the returned value from `main`.

Example: `welcome("Maya", "Pune")` returns `Hello Maya from Pune!`.

Then write `receipt(item string, price float64) string` using `fmt.Sprintf`. Calling `receipt("Notebook", 49.5)` must return `Notebook costs 49.50`.

Practise: parameters, return values, and creating a string without printing inside the function.

## 3. Rectangle calculator

Write two functions: `area(length, width int) int` and `perimeter(length, width int) int`. Call both from `main` with length `7` and width `4`.

```text
Area: 28
Perimeter: 22
```

Also try a `5` by `5` square. Assume dimensions are positive.

## 4. Classify a number

Write `classify(n int) string`. Return `positive`, `negative`, or `zero` using `if`, `else if`, and `else`.

Check all three cases: `12` -> `positive`, `-4` -> `negative`, `0` -> `zero`.

## 5. Grade a score

Write `grade(score int) string` using these rules:

| Score | Return value |
| --- | --- |
| Below 0 or above 100 | `Invalid score` |
| 90 through 100 | `A` |
| 75 through 89 | `B` |
| 50 through 74 | `C` |
| 0 through 49 | `Try again` |

You can check the two invalid ranges with separate `if` statements. Try `-1`, `0`, `49`, `50`, `74`, `75`, `89`, `90`, `100`, and `101` to check the boundaries.

## 6. A condition with a local variable

Write `add(x, y int) int`. Inside `main`, call it in an `if` initializer, following the pattern from `01.varibles`.

If the total is greater than `100`, print `Over budget: <total>`; otherwise print `Within budget: <total>`. Use the initialized variable in both branches.

Examples: `60` and `50` -> `Over budget: 110`; `40` and `60` -> `Within budget: 100`.

Think about it: can you use that variable after the whole `if` / `else` statement ends?

## 7. Create and update a struct

Define a `Book` struct with `Title string`, `Pages int`, `Price float64`, and `Finished bool`.

Create a book using a named-field struct literal. Print its fields in a readable sentence, then change `Finished` from `false` to `true` and print again.

For title `Go Basics`, pages `120`, and price `199.5`, the first line should be:

```text
Go Basics: 120 pages, price 199.50, finished false
```

## 8. Nested structs

Define `Address` with `City` and `Country` string fields. Define `Student` with `Name string`, `Age int`, and `Address Address`.

Create a student with a nested struct literal. Access the individual fields to print:

```text
Maya is 16 and lives in Pune, India.
```

Change the student's city to `Jaipur` and print the updated sentence.

## 9. Embedded structs

Define `Person` with `Name string` and `Age int`. Define `Employee` that embeds `Person` and adds `Salary float64`.

Create an employee and print the name through `employee.Name`. Print the same name through `employee.Person.Name`. Increase the salary by `2500` and print it with two decimal places.

Example: starting salary `30000` becomes `32500.00`.

Think about it: how does accessing the embedded name differ from accessing the nested city in question 8?

## 10. Anonymous struct

Inside `main`, create an anonymous struct with `Item string`, `Quantity int`, and `InStock bool`. Do not declare a named type for it.

Use `Pen`, `3`, and `true` to print:

```text
Item: Pen, quantity: 3, in stock: true
```

## 11. Read and add two integers

Read two integers with `fmt.Scan`, checking for input errors. Pass them to an `add` function and print the result.

| Input | Output |
| --- | --- |
| `8 12` | `Sum: 20` |
| `-5 2` | `Sum: -3` |
| `8 hello` | `Invalid input` |

On an input error, stop without printing a sum.

## 12. Read a slice safely

Read an integer `n`, then read `n` integers into a slice created with `make([]int, n)`. Print the slice.

Before creating the slice, reject a negative `n` with `Count cannot be negative` and stop. Allow `n == 0`. Check each scan for errors.

| Input | Output |
| --- | --- |
| `4 10 20 30 40` | `[10 20 30 40]` |
| `0` | `[]` |
| `-2` | `Count cannot be negative` |
| `3 10 hello 30` | `Invalid input` |

Think about it: why must the negative-count check happen before `make`?

## 13. Sum and count

Use the input rules from question 12. Loop over the completed slice to calculate its sum and count how many values are positive, negative, and zero. Zero belongs only in the zero count.

Input:

```text
6 3 -2 0 7 -1 0
```

Output:

```text
Sum: 7
Positive: 2
Negative: 2
Zero: 2
```

For `n == 0`, all four results should be `0`. Use an indexed `for` loop like the one in your input lesson.

## 14. Find the largest and smallest

Read a count and a slice of integers. Reject negative counts as before. If the count is zero, print `No numbers` and stop.

For a non-empty slice, find its smallest and largest values using a loop and conditions.

| Input | Expected results |
| --- | --- |
| `5 8 2 10 -3 4` | `Smallest: -3`, `Largest: 10` |
| `3 -8 -2 -10` | `Smallest: -10`, `Largest: -2` |
| `1 7` | `Smallest: 7`, `Largest: 7` |

Hint: start both results from the first element. Starting the largest at zero would give a wrong answer when every number is negative.

## 15. Mini project: student result card

Combine input, structs, functions, formatting, slices, and loops.

1. Define a `Student` struct with `Name string` and `Marks []int`.
2. Read a single-word name and an integer subject count.
3. If the count is zero or negative, print `Subject count must be positive` and stop.
4. Create the marks slice and read each mark. If scanning fails, print `Invalid input` and stop. If a mark is below `0` or above `100`, print `Invalid mark` and stop.
5. Write `totalMarks(marks []int) int` to calculate the total using a loop. You can use `len(marks)` as the loop's upper bound.
6. Print the name, subject count, total, highest mark, and lowest mark. Print `Pass` if every mark is at least `50`; otherwise print `Needs practice`.

Input:

```text
Maya 3 80 65 90
```

Output:

```text
Name: Maya
Subjects: 3
Total: 235
Highest: 90
Lowest: 65
Result: Pass
```

Also check `Maya 3 80 45 90` (`Needs practice`), `Maya 1 50` (`Pass`), `Maya 0` (invalid count), and `Maya 1 101` (invalid mark).

Passing a slice into a function combines two things you have already used separately. No files, timers, maps, or extra packages are needed.

## Before moving on

- Run each answer and compare it with the examples.
- Try the boundary cases, not only the first example.
- Check that invalid input stops the program before it prints a result.
- Explain your own code aloud, especially the conditions and loop limits.
- Format each completed file with `gofmt -w <path-to-main.go>`.
