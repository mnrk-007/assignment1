# Assignment 1 – Go Basics

A single Go module containing four packages: `library`, `shapes`, `company`, and `bank`.

## Requirements

- Go 1.22 or newer
- No third-party dependencies

## Run

From this directory:

```bash
go run .
```

Run the static checks:

```bash
gofmt -w .
go vet ./...
go test ./...
```

The top-level menu opens each exercise. The Library and Bank exercises have their own menu loops. Shapes prints one example of each shape. Company prints one full-time and one part-time employee.

## Package overview

- `library/library.go`: `Book`, `Library`, map-based storage, validation methods and menu.
- `shapes/shapes.go`: `Shape` interface and four implementations. Triangle area uses Heron's formula.
- `company/company.go`: `Employee` interface, two employee types and a map-based `Company`.
- `bank/bank.go`: `BankAccount`, validated deposit/withdrawal methods and transaction history.
- `main.go`: top-level menu; it shares one scanner with the interactive packages.

## Sample sessions

The exact prompts can vary slightly. Lines beginning with `>` are user input.

### Exercise 1 – Library

```text
=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
Choose: > 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
Choose: > 1
ID: B1
Title: Duplicate
Author: Someone
Error: book with ID B1 already exists
Choose: > 2
ID: B7
Error: book B7 not found
Choose: > 4
B1 | The Go Programming Language | Donovan
Choose: > 0
```

### Exercise 2 – Shapes

```text
=== Shapes ===
shapes.Rectangle area:  12.00   perimeter:  14.00
shapes.Circle    area:   3.14   perimeter:   6.28
shapes.Square    area:   4.00   perimeter:   8.00
shapes.Triangle  area:   6.00   perimeter:  12.00
```

### Exercise 3 – Company

```text
=== Company employees ===
Full-time | ID: 1 | Name: Aruzhan | Monthly salary: 350000.00
Part-time | ID: 2 | Name: Dias | Hourly rate: 2500.00 | Hours worked: 40.00 | Pay: 100000.00
```

### Exercise 4 – Bank

```text
=== Bank ===
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
Choose: > 1
Amount: 500
Deposit successful.
Choose: > 2
Amount: 0
Error: withdrawal amount must be greater than 0
Choose: > 3
Account: KZ001 | Holder: Student | Balance: 1500.00
Choose: > 4
1. Deposit: 500.00
Choose: > 0
```

## Before submission

1. Replace the sample module path `module github.com/mnrk-007/assignment1` in `go.mod` and imports if your instructor expects your own GitHub username.
2. Read and understand every method. Be ready to explain the code in the paper-based Defence Quiz.
3. Update `DECISIONS.md` so the checkpoint answer accurately describes what you actually tested or what your reviewer reported.
4. Keep your real `.git` history. Make at least five meaningful commits on at least two different calendar days. Do not create backdated or invented commits.
5. Zip the whole `assignment1` directory, including `.git`, as `Assignment1_NameSurname.zip` and upload it to Moodle before the deadline.
