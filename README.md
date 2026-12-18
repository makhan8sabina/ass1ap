# Assignment 1 – Go Basics

Advanced Programming 1, Attestation 1. A Go module with four small packages:
library, shapes, company and bank, plus a top-level menu in main.go.

## How to run

Requirements: Go installed (check with `go version`).

```
cd assignment1
go run .
```

Checks:

```
gofmt -l .
go vet ./...
```

Main menu: 1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit.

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

### Exercise 1 – Library

```
=== Library ===
1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: x
Author: y
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
```

### Exercise 2 – Shapes

```
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### Exercise 3 – Company

```
=== Company ===
Error: employee with ID 1 already exists
Full-time: ID 1, Aigerim, monthly salary 2500.00
Part-time: ID 2, Daniyar, rate 12.50 x 80.0 hours = 1000.00
```

The order of employees can differ between runs because Go maps are unordered.

### Exercise 4 – Bank

```
=== Bank ===
1. Deposit 2. Withdraw 3. Balance 4. History 0. Back
> 1
Amount: 0
Error: amount must be greater than 0
> 1
Amount: 100
Done.
> 2
Amount: 500
Error: insufficient funds
> 4
1. deposit 100.00
```

## Notes

- Only main.go contains `package main`.
- Failed operations (deposit of 0, withdrawal above the balance) are not added to the transaction history.