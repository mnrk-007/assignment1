# Checkpoint – Week 2 Practice, 19.12.2026

**Student:** Nurken Mamay, SE-2536  
**Reviewer:** Sherkhan

## 1. Summary

- **Ping-pong:** Answered 2 cards (✓ 1, ~ 1, ✗ 0), asked or judged 4.
- **Sabotage:** Found the bug in 0:30, with 0 hints – Borrowed but not saved.
- **Change race:** Withdrawal limit – 3/3 tests in 10:27.
- **Recall:** 5 out of 5 answers about my code were marked correct by the reviewer.

## 2. Official Check (A1 Handout)

| # | Check | Result | Note |
|---|---|---|---|
| 1 | go run, menu, go vet | Passed | Everything passed with no errors, and the code looks clean and works as expected. |
| 2 | Library errors | Passed | Everything passed with no errors, and the code looks clean and works as expected. |
| 3 | Shapes 3-4-5 | Passed | Everything passed with no errors, and the code looks clean and works as expected. |
| 4 | Bank edge cases | Passed | Everything passed with no errors, and the code looks clean and works as expected. |

**The clearest name, and why:**

`ListAvailableBooks` – clearly states what books the function returns.

## 3. Requirements Sweep

| ID | Requirement | Result |
|---|---|---|
| P1 | Four lowercase packages; only main.go has package main | OK |
| P2 | go run . works and go vet ./... is clean | OK |
| L1 | Book has ID (string), Title, Author, IsBorrowed (bool) | OK |
| L2 | Library keeps a map[string]Book; NewLibrary() *Library makes the map | OK |
| L3 | AddBook refuses a duplicate ID | OK |
| L4 | BorrowBook refuses a missing or already borrowed book | OK |
| L5 | ReturnBook refuses a missing or not borrowed book | OK |
| L6 | ListAvailableBooks shows only books that are not borrowed | OK |
| L7 | Menu: Add, Borrow, Return, List available, Back | OK |
| S1 | Shape interface with Area() and Perimeter() (float64) | OK |
| S2 | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron's formula | OK |
| S3 | One []Shape loop prints type, area, and perimeter with 2 decimals | OK |
| C1 | Employee interface with GetDetails() string | OK |
| C2 | FullTimeEmployee and PartTimeEmployee both implement Employee | OK |
| C3 | Company keeps map[uint64]Employee; NewCompany() *Company | OK |
| C4 | AddEmployee refuses a duplicate ID | OK |
| C5 | ListEmployees prints the details of every employee | OK |
| B1 | BankAccount has AccountNumber, HolderName, Balance (float64), and a transaction slice | OK |
| B2 | Deposit refuses 0 and negative amounts | OK |
| B3 | Withdraw refuses 0, negative amounts, and amounts greater than the balance | OK |
| B4 | GetBalance() returns the balance | OK |
| B5 | Only successful operations go into the transaction history | OK |
| B6 | Menu: Deposit, Withdraw, Balance, Transaction history, Back | OK |

## 4. Fix Before Sunday 23:59

Nothing was found that required fixing during the official class checkpoint.

## 5. Ping-Pong Cards I Answered

### Card 1: Same List Twice?

- **Requirement:** L6
- **Topic:** Maps
- **Result:** Correct (✓)

My prediction:

No, the order will not necessarily be the same every time. In Go, iterating over a map using a for range loop does not guarantee a fixed order. Each time the program lists available books (B1, B2, B3, B4), they may appear in a different order. For example, one run may display B3, B1, B4, B2, while another may display B2, B4, B1, B3.

A slice, on the other hand, preserves insertion order. If we print the same slice three times without changing it, the books will appear in the same order each time.

### Card 2: go vet

- **Requirement:** P2
- **Topic:** Packages and names
- **Result:** Partially correct (~)

My prediction:

First, running `go vet ./...` will produce no output if there are no issues in the code. After adding `fmt.Printf("%d\n", "x")`, go vet should report a warning because `%d` expects an integer, but `"x"` is a string.

## 6. Recall – My Code from Memory

The reviewer marked all five answers as correct during the checkpoint.

| Question | My answer during checkpoint | Result |
|---|---|---|
| The exact name and type of the field where BankAccount keeps its transactions. | transactions []Transaction | ✓ |
| The exact error message when borrowing a book that does not exist. | book not found | ✓ |
| Which BankAccount methods have pointer receivers? | Deposit and Withdraw | ✓ |
| How does the Shapes loop print the type name (Rectangle, Circle…)? | Type switch | ✓ |
| Key type and value type of the map in Company. | map[uint64]Employee | ✓ |

### Final Submission Code Details

For reference, the exact names in my final submitted ZIP are:

- Bank transaction field: `Transactions []Transaction`.
- Missing book error: `book B7 not found` (for book ID B7).
- Bank pointer receiver methods: `Deposit` and `Withdraw`.
- Shapes type formatting: `%T`.
- Company map: `map[uint64]Employee`.

## 7. To Revise Before the Defence Quiz

I will review the following topics before the Defence Quiz:

- Maps and slices, especially their differences and iteration order.
- Pointer receivers and how they modify struct fields.
- Interfaces and how different struct types implement the same interface.
- Error handling and validation in the Library and Bank packages.
- The exact field names, methods, and error messages in my submitted code.

## 8. What I Changed After the Checkpoint

I removed the duplicate name note and aligned the Company map type with the required `map[uint64]Employee`.

I also reviewed the final implementation to ensure that the checkpoint documentation matches the submitted project.