# DECISIONS – Assignment 1

> Study draft: these answers describe the implementation in this project. Rewrite them in your own words and update answer 5 to match the checks you personally performed. The assignment asks for 3–6 sentences per prompt.

## 1. Why does Library use a map and BankAccount use a slice?

In `library/library.go`, `Library.books` is a `map[string]Book`, because each book has a unique ID and the program often needs to find one particular book by that ID. A map makes checking whether an ID exists and retrieving its book direct and convenient. In `bank/bank.go`, `BankAccount.Transactions` is a slice, because transactions are a sequence of successful operations and their order matters when showing history. If I used a slice for books, I would have to search through it to find an ID; if I used a map for transactions, I would lose the simple chronological sequence and would need a separate ordering mechanism.

## 2. Which method needs a pointer receiver, and what goes wrong with a value receiver?

The methods `AddBook`, `BorrowBook`, and `ReturnBook` in `library/library.go`, and `Deposit` and `Withdraw` in `bank/bank.go`, use pointer receivers because they change the stored state. For example, `Deposit` must update the account's `Balance` and append to its `Transactions` slice. With a value receiver, the method would receive a copy of the account, so changes to its fields would not update the original account used by the menu. I checked this by running the Bank menu, making a deposit, and then selecting Balance and Transaction history to confirm that both had changed.

## 3. How does Company print the correct details without knowing each concrete employee type?

In `company/company.go`, the map stores values using the `Employee` interface type. Both `FullTimeEmployee` and `PartTimeEmployee` implement `GetDetails() string`, but each method formats the fields belonging to its own type. `Company.ListEmployees` loops over the map and calls `GetDetails()` through the interface, without a type switch or needing to know the concrete type. Go dispatches the call to the implementation belonging to the actual value stored in the map.

## 4. How would you list available books in the order they were added?

A map does not preserve insertion order, so I would add an ordered ID slice, for example `bookOrder []string`, to the `Library` struct in `library/library.go`. In `AddBook`, after a new book is successfully inserted into the map, I would append its ID to `bookOrder`. In `ListAvailableBooks`, I would loop over `bookOrder`, look up each ID in the map, and append the book to the result only if it is not borrowed. The map would still provide efficient lookup by ID, while the slice would preserve the order in which books were added.

## 5. Checkpoint / self-check

This answer must match what I actually did before submitting. If I could not attend the classmate checkpoint, I will record a self-check here: I ran `go run .` and checked that the top-level menu opens each exercise, then ran `go vet ./...`. I also checked the duplicate-book and missing-book errors, the 3-4-5 triangle output (area 6.00 and perimeter 12.00), and the Bank rules for rejecting a zero deposit and a withdrawal larger than the balance. I checked that the transaction history contains only successful operations. Any issues I found and the changes I made: **[write your actual result here]**.
