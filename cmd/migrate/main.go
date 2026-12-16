package main

import (
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/hktmslju/olx-api/internal/config"
)

func main() {
	fmt.Println(os.Args)
	if len(os.Args) < 2 {
		log.Fatal("usage: migrate <up | down>")
	}

	cfg := config.MustLoad()

	m, err := migrate.New(
		"file://migrations",
		cfg.DatabaseURL,
	)

	if err != nil {
		log.Fatalf("migration.new: %v", err)
	}

	switch os.Args[1] {
	case "up":
		// Apply migrations
		if err := m.Up(); err != nil {
			log.Fatal(err)
		}
		// Add your migration logic here
	case "down":
		// Rollback migrations
		if err := m.Down(); err != nil {
			log.Fatal(err)
		}
		// Add your rollback logic here
	default:
		log.Fatalf("unknown command: %s", os.Args[1])
	}
}

// We use command-line arguments (`os.Args`) to pass instructions from the Makefile or terminal to a Go program, so that the same Go program can identify which operation we want to perform—for example, when we run `make migrate-up`, the Makefile executes `go run ./cmd/migrate up`, Go reads `up` from `os.Args[1]` and applies migrations, whereas `make migrate-down` passes `down` so Go reads `os.Args[1]` and rolls back migrations, allowing one program to handle multiple operations instead of creating separate programs for each task.

// Makefile decides which command to execute. Go needs to know which migration operation it should perform.

// Go program receives up/down instruction through os.Args

// If we don't mention up or down in the Makefile command (for example, go run ./cmd/migrate), the Go program receives no migration instruction, so os.Args contains only the executable path (os.Args[0]), len(os.Args) becomes 1, and the program cannot determine whether to apply or roll back migrations, which is why we use len(os.Args) < 2 to detect the missing argument and display a usage message instead of performing the wrong operation.

// - os.Args[0] identifies which program is running.(Executable path)
// - os.Args[1] onwards contains the arguments you passed to that program.(up/down)

// go run ./cmd/migrate -> gives len(os.Args)=1 because we haven't passed any argument i.e up/down because of which it has onlhy executable file.

// what does log.Fatal() does?
//-> log.Fatal() prints the error message to the standard error output and then calls os.Exit(1) to terminate the program with a non-zero exit code, indicating that an error occurred. It is used to handle critical errors that prevent the program from continuing execution.

// 2026/12/16 usage: migrate <up | down> ; exit status 1 -> The message means, Hey! You must provide either up or down when running this migration program.

// When we run make migrate-up or make migrate-down, cmd/migrate starts up, creates a new migrate client (m) pointed at our OLX PostgreSQL database and our migrations, executes the migration, and finishes.
