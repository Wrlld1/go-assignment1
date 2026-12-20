# Assignment 1 – Go Basics

Advanced Programming 1. One Go module with four small packages and a top-level menu in `main.go`.

| Package | What it does |
|---|---|
| `library` | books in a `map[string]Book`: add, borrow, return, list available |
| `shapes` | `Shape` interface with Rectangle, Circle, Square, Triangle |
| `company` | `Employee` interface with full-time and part-time employees in a `map[uint64]Employee` |
| `bank` | one `BankAccount` with deposit, withdraw, balance and transaction history |

## How to run

Go 1.21 or newer is needed. From the `assignment1` folder:

```bash
go run .
```

Checks before submitting:

```bash
gofmt -w .
go vet ./...
```

## Project structure

```
assignment1/
├── go.mod
├── main.go          
├── library/library.go
├── shapes/shapes.go
├── company/company.go
├── bank/bank.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Sample sessions

### Library

```
=== Main menu ===
> 1
=== Library ===
1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
=== Library ===
> 1
ID: B1
Title: Other
Author: Someone
Error: book with ID B1 already exists
=== Library ===
> 2
ID: B7
Error: book B7 not found
=== Library ===
> 2
ID: B1
Book borrowed.
=== Library ===
> 4
No available books
=== Library ===
> 0
```

### Shapes

```
=== Main menu ===
> 2
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### Company

The demo adds two employees, tries to add a third with a used ID (error), then lists everyone.
The order of the list can change between runs because it comes from a map.

```
=== Main menu ===
> 3
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Aidar | Monthly salary: 2000.00
Part-time | ID: 2 | Name: Dana | Rate: 10.00 | Hours: 80.0 | Pay: 800.00
```

### Bank

```
=== Main menu ===
> 4
=== Bank ===
1. Deposit 2. Withdraw 3. Balance 4. History 0. Back
> 1
Amount: 100
Deposit done.
=== Bank ===
> 1
Amount: 0
Error: deposit amount must be greater than 0
=== Bank ===
> 2
Amount: 500
Error: not enough money on the account
=== Bank ===
> 3
Balance: 100.00
=== Bank ===
> 4
1. Deposit: 100.00
=== Bank ===
> 0
```

Only successful operations appear in the history.