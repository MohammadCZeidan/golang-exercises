<img src="./readme-assets/card-titles/title1.svg"/>
<br>

## License

Add a `LICENSE` file before distributing or reusing this project outside its intended scope.

<br><br>
<!-- project overview -->
<img src="./readme-assets/card-titles/title2.svg"/>

> Golang Exercises is a focused Go learning repository with fundamentals, algorithms, concurrency examples, CLI tools, REST API practice, and a layered pantry API project.<br>
> The repo is structured as a hands-on progression from syntax and small programs into cleaner backend organization with controllers, services, repositories, routes, clients, and models.

<br>
<!-- System Design -->
<img src="./readme-assets/card-titles/title3.svg"/>

### Learning Tracks

| Track | Focus |
|------|-------|
| **Basics** | Go syntax, package structure, functions, variables, and foundational examples |
| **Algorithms** | Small algorithm/data-structure style exercises |
| **Concurrency** | Goroutines and concurrent execution practice |
| **CLI** | Command-line argument parsing and arithmetic-style CLI usage |
| **API** | REST API folder structure with controllers, routes, and models |
| **Pantry** | Layered MVC-style API with services, repositories, clients, routes, and models |

<br>

### Repository Map

| Path | Description |
|------|-------------|
| `basis/` | Go fundamentals and starter examples |
| `Algorithms/` | Algorithm practice entrypoint |
| `concurrency/` | Goroutine/concurrency examples |
| `CLI/` | CLI argument example |
| `Api/` | REST API practice with controllers, models, and routes |
| `Pantry/` | Cleaner layered pantry API structure |
| `go.mod` | Go module definition |
| `readme` | Original notes file kept for reference |

<br><br>
<!-- Project Highlights -->
<img src="./readme-assets/card-titles/title4.svg"/>

### Core Features

- **Go fundamentals**: Practice core syntax, project structure, and simple program execution.<br>
- **Algorithms practice**: Keep small algorithm exercises isolated and easy to run.<br>
- **Concurrency examples**: Explore goroutines and concurrent behavior in focused examples.<br>
- **CLI tooling**: Run argument-based command-line examples such as arithmetic operations.<br>
- **REST API practice**: Build API routes and handlers with clear folder separation.<br>
- **Layered API design**: Use pantry examples to practice controllers, services, repositories, clients, models, and routes.<br>

<br>

### Pantry Architecture

| Layer | Purpose |
|------|---------|
| `controllers/` | HTTP request handling |
| `services/` | Business logic |
| `repositories/` | Data access |
| `clients/` | External API/client calls |
| `models/` | Shared entities |
| `routes/` | Endpoint registration |

<br>
<!-- Demo -->
<img src="./readme-assets/card-titles/title5.svg"/>

### Quick Start

Run any exercise by entering its folder and using `go run`:

```bash
cd basis
go run main.go
```

Run the algorithms example:

```bash
go run Algorithms/main.go
```

Run the concurrency example:

```bash
go run concurrency/main.go
```

Run the CLI example with arguments:

```bash
cd CLI
go run main.go 10 + 5
```

Run the pantry API:

```bash
go run Pantry/main.go
```

The pantry example starts on:

```text
http://localhost:8081
```

<br><br>
<!-- Development & Testing -->
<img src="./readme-assets/card-titles/title6.svg"/>

### Development Commands

| Command | Purpose |
|---------|---------|
| `go run <folder>/main.go` | Run a specific exercise entrypoint |
| `go test ./...` | Run all Go tests when test files are added |
| `go fmt ./...` | Format all Go packages |
| `go mod tidy` | Clean and sync module dependencies |

<br>

### Module Notes

The repository uses a Go module declared in `go.mod`:

```text
module hi
```

The current module includes `rsc.io/sampler` and `golang.org/x/text` dependencies for learning/package usage examples.

<br>

### Git Hygiene

The `.gitignore` keeps generated binaries, compiled test files, coverage output, IDE folders, OS files, logs, and temporary files out of source control.

<br><br>
<!-- Extras -->
<img src="./readme-assets/card-titles/title7.svg"/>

### Additional Tools & Concepts

| Tool / Concept | Purpose |
|------|---------|
| **Go** | Primary language for all exercises |
| **Go Modules** | Dependency and module management |
| **Goroutines** | Concurrency practice |
| **REST APIs** | Backend routing and HTTP handling practice |
| **MVC-style layering** | Separating controllers, services, repositories, and models |
| **CLI arguments** | Command-line program behavior |
| **go fmt** | Code formatting |
| **go test** | Test runner for future test coverage |

<br>

---

**Golang Exercises** - Go fundamentals, algorithms, concurrency, CLI tools, and API practice.

*Learning Go by building small, clear, runnable systems.*
