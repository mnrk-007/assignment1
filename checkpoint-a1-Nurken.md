## Checkpoint – week 2 practice, 19.12.2026

Nurken, SE-2536. Reviewer: Sherkhan.

### Summary

- Ping-pong: answered 2 card(s) (✓ 1, ~ 1, ✗ 0), asked or judged 4.
- Sabotage: found the bug in 0:30, 0 hint(s) – Borrowed but not saved.
- Change race: Withdrawal limit – 3/3 tests in 10:27.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                              |
| --- | -------------------- | ------ | --------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | Everything passed with no errors, and the code looks clean and works as expected. |
| 2   | Library errors       | Passed | Everything passed with no errors, and the code looks clean and works as expected. |
| 3   | Shapes 3-4-5         | Passed | Everything passed with no errors, and the code looks clean and works as expected. |
| 4   | Bank edge cases      | Passed | Everything passed with no errors, and the code looks clean and works as expected. |

- The clearest name, and why: ListAvailableBooks - clearly states what books the function returns.
- The least clear name, and why: ListAvailableBooks - clearly states what books the function returns.

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card             | Req. | Topic              | Result | My prediction                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Did what A1 asks |
| ---------------- | ---- | ------------------ | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Same list twice? | L6   | Maps               | ✓      | No, the order will not be the same every time. In Go, iterating over a map with for range happens in a randomized order by design. Each time you run the program and list the available books (B1, B2, B3, B4), they can appear in a different order (for example: Run 1: B3, B1, B4, B2; Run 2: B2, B4, B1, B3; Run 3: B1, B3, B2, B4). Yes, the order will be the same every time: B1, B2, B3, B4. A slice preserves insertion order, so printing it three times will always output the books in the exact order they were added. | –                |
| go vet           | P2   | Packages and names | ~      | First go vet ./... will print nothing if there are no issues in your code. After adding fmt.Printf("%d\n", "x"), go vet ./... will print a warning that %d expects an integer, not a string ("x").                                                                                                                                                                                                                                                                                                                                  | –                |

### Recall – my code from memory

| Question                                                                       | My answer                  | Result |
| ------------------------------------------------------------------------------ | -------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | transactions []Transaction | ✓      |
| The exact error message when you borrow a book that does not exist.            | book not found             | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit and Withdraw       | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Type switch                | ✓      |
| Key type and value type of the map in Company.                                 | map[string]Employee        | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)
