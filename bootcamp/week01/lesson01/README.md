# PE-101 — Go fundamentals for platform engineers

Estimated time: 120 minutes, excluding tool installation. Beginner Go; assumes introductory Python/Java and intermediate platform engineering.

## Objective
Build the first component of ATLAS: a local application registration CLI. In later lessons it will become a reusable SDK and API. This version does not persist records, authenticate users, or provision infrastructure.

## 1. Environment (15 min)
Install a supported Go release from https://go.dev/dl/ (module minimum 1.22), Git and VS Code. In PowerShell, verify with `go version`, `git --version`, and optionally `code --version`. Open this directory in your editor.

## 2. Go execution and syntax (25 min)
Go compiles statically typed source into a native executable; the runtime handles garbage collection and goroutine scheduling. A package groups related declarations. The executable starts in package main, function main. Imports declare dependencies; unused imports and local variables normally cause compilation errors. The module in go.mod defines the import path.

```go
package main

import "fmt"

func main() {
    name := "orders-api"
    var replicas int = 2
    fmt.Printf("%s: %d replicas\n", name, replicas)
}
```

- `:=` declares and infers local variable types; `=` assigns to existing variables.
- `var` declares variables, with explicit or inferred types.
- `func` introduces a function; return types follow parameters.
- `struct` groups fields into a type; exported names begin with an uppercase letter.
- `if` uses braces and usually no parentheses. `for` is Go's looping construct.
- Errors are ordinary values; check `err != nil` rather than relying on exceptions.
- Zero values include 0, false, empty string and nil for applicable reference-like types.

Python comparison: `def validate(name: str) -> bool:` uses annotations that do not enforce types alone. Java comparison: `boolean validate(String name)` uses static typing and commonly exceptions. Go favors explicit error returns, packages and composition.

## 3. Guided lab (35 min)
Inspect cmd/platformctl/main.go and internal/registry/registry.go. Run these from this lesson directory:
```powershell
go fmt ./...
go vet ./...
go test ./...
go run ./cmd/platformctl -name orders-api -owner checkout -replicas 2
go run ./cmd/platformctl -name orders-api -owner checkout -replicas 0
```
The valid command emits a JSON application record. The invalid command reports a validation error and exits nonzero.

Trace the request: CLI flags -> Application struct -> Validate -> JSON output. The registry package owns validation rather than mixing business rules with terminal I/O. Explain why this makes a future HTTP API easier to implement.

## 4. Independent challenge (25 min)
Without AI generation, extend validation to require application names to contain only lowercase ASCII letters, digits and hyphens, begin with a letter and end with a letter or digit. Limit length to 63 characters. Add table-driven tests for valid, invalid, empty, boundary-length and whitespace inputs. Then add an environment field restricted to dev, staging or prod, and expose it as a CLI flag. Decide whether an omitted environment should default to dev or fail validation; document the choice.

Do not change the reference implementation until you have run it and explained it. Use a separate commit for your solution. No answer key is provided.

## 5. Debugging and interview (10 min)
Explain what happens if you remove the error check, introduce an unused import, or change replicas to a string. Predict compilation versus runtime behavior. Discuss how a real registry would prevent duplicate registrations under concurrent requests, and how to introduce storage without coupling validation to a database.

## 6. Assessment (10 min)
Answer independently:
1. What is the difference between := and =?
2. What does package main indicate?
3. Why does Go return errors explicitly?
4. How do exported identifiers work?
5. Why separate registry validation from CLI input/output?
6. What does go test ./... do?
7. How would you enforce uniqueness across multiple processes?
8. What are the time and space costs of validating a name of length n?

Rubric: reference lab 20, independent implementation 30, tests 20, explanation/debugging 20, documentation and Git hygiene 10. Target 85/100. Submit code, test output and answers for review. A passing score does not certify Staff-level readiness.

Next: PE-102, control planes, data planes and declarative platform APIs.
