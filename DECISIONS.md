DECISIONS

1. Why a map in Library and a slice in BankAccount

Library keeps books in map[string]Book (library.go) because every method looks a book up by its ID: AddBook checks if the ID already exists, BorrowBook and ReturnBook find the book by ID. A map does this directly, and the order of books does not matter. BankAccount keeps transactions []string (bank.go) because the history must stay in the order the operations happened, and I only ever append to the end and loop over it. If I swapped them, finding a book would mean looping over a whole slice every time, and the history printed from a map would come out in random order.

2. A method that must have a pointer receiver

Deposit in bank.go has a pointer receiver (a *BankAccount), because it changes Balance and appends to transactions. With a value receiver the method gets a copy of the account, so the changes are made on the copy and are lost when the method ends. I checked it by removing the * for a moment, depositing 100 in the Bank menu and then asking for the balance. It stayed 0.00 and the history was empty. After that I put the * back.

3. Two kinds of employees in one map

Both FullTimeEmployee and PartTimeEmployee have a GetDetails() string method, so both satisfy the Employee interface, and that is why Company can keep them in one map[uint64]Employee. ListEmployees in company.go loops over the map and calls e.GetDetails(). Go looks at the real type stored inside the interface value and runs that type's own method, so full-time employees print their monthly salary and part-time employees print rate, hours and pay. ListEmployees itself never checks the type.

4. Change request: list available books in the order they were added

A map in Go gives no order, so ListAvailableBooks in library.go returns the books in random order. I would add a field order []string to the Library struct. NewLibrary would create it empty, and AddBook would append the new ID to order after it stores the book in the map. ListAvailableBooks would then loop over order, take each book from books[id] and keep it only if IsBorrowed is false. The map stays, so borrowing and returning by ID are still fast.

## Checkpoint – week 2 practice, 20.12.2026

Bekzat Kuatbekov, SE-2511. Reviewer: Bekzat M.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 4.
- Sabotage: found the bug in 7:31, 1 hint(s) – Zero sneaks in.
- Recall: 4 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: ListAvailableBooks – the name says exactly what the function returns: only the books that are not borrowed.
- The least clear name, and why: p in Triangle.Area – one letter does not show that it is the half-perimeter used in Heron's formula.

#### Requirements sweep

| ID  | Requirement                                                              | Result  | Note                     |
| --- | ------------------------------------------------------------------------ | ------- | ------------------------ |
| P1  | Four lowercase packages; only main.go has package main                   | OK      | –                        |
| P2  | go run . works and go vet ./... is clean                                 | OK      | –                        |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                   | OK      | –                        |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map     | OK      | –                        |
| L3  | AddBook refuses a duplicate ID                                           | OK      | –                        |
| L4  | BorrowBook refuses a missing or already borrowed book                    | OK      | –                        |
| L5  | ReturnBook refuses a missing or not borrowed book                        | OK      | –                        |
| L6  | ListAvailableBooks shows only books that are not borrowed                | OK      | –                        |
| L7  | Menu: Add, Borrow, Return, List available, Back                          | OK      | –                        |
| S1  | Shape interface with Area() and Perimeter() (float64)                    | OK      | –                        |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron | OK      | –                        |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals            | OK      | –                        |
| C1  | Employee interface with GetDetails() string                              | OK      | –                        |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee            | OK      | –                        |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                 | OK      | –                        |
| C4  | AddEmployee refuses a duplicate ID                                       | OK      | –                        |
| C5  | ListEmployees prints the details of every employee                       | OK      | –                        |
| B2  | Deposit refuses 0 and negative amounts                                   | Problem | can deposit +inf and nun |
| B3  | Withdraw refuses 0, negative and more than the balance                   | OK      | –                        |
| B4  | GetBalance() returns the balance                                         | OK      | –                        |
| B5  | Only successful operations go into the history                           | OK      | –                        |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back              | OK      | –                        |

Not tried in class: B1.

### Fix before Sunday 23:59

- [x] B2 – can deposit inf+ and nun  _(Official check by Bekzat M)_

### Ping-pong cards I answered

| Card                     | Req. | Topic                 | Result | My prediction                | Did what A1 asks |
| ------------------------ | ---- | --------------------- | ------ | ---------------------------- | ---------------- |
| One loop, four shapes    | S3   | Interfaces            | ✓      | –                            | –                |
| A book that is not there | L4   | Errors and edge cases | ✓      | Error: book was not borrowed | –                |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                                                                                              | Result |
| ------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | transactions []string                                                                                                                                                                  | ✓      |
| The exact error message when you borrow a book that does not exist.            | book B7 not found                                                                                                                                                                      | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | All three: Deposit, Withdraw and GetBalance                                                                                                                                            | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | With switch s.(type): each case (Rectangle, Circle, Square, Triangle) sets a name string, then fmt.Printf("%s area: %.2f perimeter: %.2f\n", name, s.Area(), s.Perimeter()) prints it. | ~      |
| Key type and value type of the map in Company.                                 | Key type uint64, value type Employee (an interface): map[uint64]Employee                                                                                                               | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

After the checkpoint I fixed B2: Deposit and Withdraw in bank.go now refuse NaN and Inf,
because strconv.ParseFloat accepts "inf" and "nan" and NaN passes the amount <= 0 check.