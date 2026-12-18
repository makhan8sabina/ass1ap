# Decisions

## 1. Map vs slice
In library/library.go the books are in a map[string]Book keyed by ID, so AddBook,
BorrowBook and ReturnBook find a book directly with l.books[id] and AddBook can
check duplicates with `_, exists := l.books[b.ID]`. In bank/bank.go the
transactions are a []string because they only get added at the end with append and
must stay in order. If I swapped them, the library would need a loop over a slice
for every borrow, and the bank history would lose its order, because a map
does not keep the order of insertion.

## 2. Pointer receiver
Deposit in bank/bank.go must have a pointer receiver (a *BankAccount), because it
changes Balance and the transactions slice. With a value receiver the method
changes only a copy, so the real account stays the same. 

## 3. Two kinds of employees in one map
Company in company/company.go has a map[uint64]Employee, and Employee is an
interface with the method GetDetails(). ListEmployees loops over the map and calls
e.GetDetails(). Go calls the method of the real type stored inside the interface,
so FullTimeEmployee prints the monthly salary and PartTimeEmployee prints rate x
hours, and the loop does not need to know the concrete type.

## 4. Change request: list in the order of adding
A map does not keep order, so ListAvailableBooks gives a random order. I would add
a field `order []string` to the Library struct, append the book ID to it in
AddBook, and change ListAvailableBooks to loop over l.order, take each book from
l.books[id] and skip the borrowed ones. NewLibrary would not change, because a
nil slice works with append.



 ## Checkpoint – week 2 practice, 18.12.2026

Sabina, SE-2509. Reviewer: Zhursin.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 4.
- Sabotage: found the bug in 1:16, 1 hint(s) – Deposit loses its star.
- Change race: Hexagon – 3/3 tests in 1:47.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: Perimeter says exactly what the method returns
- The least clear name, and why: Triangle.Area actually the semi-perimeter, but a single letter doesn't say that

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

| Card            | Req. | Topic              | Result | My prediction | Did what A1 asks |
| --------------- | ---- | ------------------ | ------ | ------------- | ---------------- |
| Remove one star | B2   | Pointer receivers  | ✓      | –             | –                |
| Lowercase it    | P1   | Packages and names | ✓      | –             | –                |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                                                                                                                                 | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | transactions []string, a slice of strings (unexported field).                                                                                                                                                             | ✓      |
| The exact error message when you borrow a book that does not exist.            | book <id> not found, from fmt.Errorf("book %s not found", id). The menu prints it as Error: book 42 not found.                                                                                                            | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | All of them: Deposit, Withdraw, GetBalance, PrintHistory, each with (a *BankAccount).                                                                                                                                     | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | It calls the helper typeName(s), which uses a type switch switch s.(type) and returns a hard-coded string ("Rectangle", "Circle", "Square", "Triangle", otherwise "Unknown"). That string goes into the %s of fmt.Printf. | ✓      |
| Key type and value type of the map in Company.                                 | employees map[uint64]Employee: the key is uint64 (the employee ID), and the value is Employee, an interface, so it can store both FullTimeEmployee and PartTimeEmployee                                                   | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint
My reviewer ran go run ., go vet and the library, shapes and
bank checks, and all of them passed. The only comment was about naming: the least
clear name was the variable `s` in Triangle.Area, because a single letter does
not say that it is the semi-perimeter. I renamed it to semiPerimeter in shapes/shapes.go