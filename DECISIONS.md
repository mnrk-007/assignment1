# DECISIONS – Assignment 1

## 1. Why does Library use a map and BankAccount use a slice?

In `library/library.go`, the `Library` struct uses a `map[string]Book` because every book has a unique ID. This makes it easy to find a book, check whether it exists, and prevent duplicate IDs. In `bank/bank.go`, the `BankAccount` struct uses a slice of `Transaction` because transactions must be stored in chronological order. If I used a slice for books, I would need to search through all books to find a specific ID. If I used a map for transactions, keeping their chronological order would require additional logic.

## 2. Which method needs a pointer receiver, and what goes wrong with a value receiver?

The `Deposit` and `Withdraw` methods in `bank/bank.go` need pointer receivers because they modify the original bank account. For example, `Deposit` changes the `Balance` field and appends a new transaction to the `Transactions` slice. With a value receiver, the method would work with a copy of the account, so changes to the balance and slice header would not be saved in the original account. I checked this by making a deposit and withdrawal through the Bank menu and then checking the balance and transaction history. The updated values were displayed correctly.

## 3. How does Company print the correct details without knowing each concrete employee type?

In `company/company.go`, the `Company` struct stores employees in a `map[uint64]Employee`. Both `FullTimeEmployee` and `PartTimeEmployee` implement the `Employee` interface by providing the `GetDetails() string` method. The `ListEmployees` method loops through the map and calls `GetDetails()` for each employee. Go automatically calls the correct implementation depending on the actual employee type. This allows the company to display different employee details without using a type switch.

## 4. How would you list available books in the order they were added?

A map does not preserve insertion order, so I would add a `bookOrder []string` field to the `Library` struct in `library/library.go`. In the `AddBook` method, I would append the book ID to this slice after successfully adding a new book to the map. In the `ListAvailableBooks` method, I would loop through `bookOrder`, find each book in the map, and add only books that are not borrowed to the result. The map would still provide fast access by ID, while the slice would preserve the insertion order.

## 5. Checkpoint: What did your reviewer find, and what did you change?

During the week 2 checkpoint, my reviewer checked the project structure, menu, library operations, shapes, and bank operations. The main checks passed, including the duplicate book ID check, the missing book error, the 3-4-5 triangle calculation, and the bank validation rules. During the sabotage exercise, I identified the problem where a borrowed book's updated status was not saved back into the map. I fixed this by assigning the updated book back to `l.books[id]` in the `BorrowBook` method. I also reviewed the Company map type and updated the checkpoint documentation to match my final code.