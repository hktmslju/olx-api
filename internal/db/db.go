package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // Import the pgx driver for PostgreSQL
)

func Connect(databaseUrl string) (*sql.DB, error) { // before doing anything, Go application needs to prepare its access to PostgreSQL. That's the job of Connect() function.

	db, err := sql.Open("pgx", databaseUrl)
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}

	db.SetMaxOpenConns(25) //if we dont add this then it will open unlimited connections i.e., whole new connection for every query done , which is not good for performance and can lead to resource exhaustion
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute) // 5 minutes

	//fail fast if the database is not reachable or not accepting connections
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel() //delay the execution of a function until the surrounding function is about to finish

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("db.ping: %w", err)
	}

	// I'm starting my OLX application. Before allowing it to use PostgreSQL, I'll check whether PostgreSQL is reachable. I'll give that check five seconds. If it succeeds, I'll return the database handle. If it fails or takes too long, I'll return an error. Once I'm finished, I'll clean up the timeout context.

	return db, nil
}

// sql.Open() creates a database handle that your Go application will use to interact with PostgreSQL.

// Think of it as creating an access point for database operations.
// -> What does it actually do?
// 1. Looks for the registered database driver named "pgx".
// 2. Creates a *sql.DB handle associated with that driver.
// 3. Prepares the database handle so your application can execute database operations.
// Important: sql.Open() does NOT necessarily establish an actual network connection to PostgreSQL immediately.

// That's why we have db.PingContext() later.

// -> But what resources are we releasing?
// When you create a timeout context, Go manages resources associated with its deadline and cancellation mechanism.

// Calling cancel() tells Go:

// "I'm finished with this context. Release the resources associated with it and cancel any work still using it."

// For example, it stops the context's timeout mechanism rather than leaving it active unnecessarily.

// Important: cancel() does NOT:
// - Shut down PostgreSQL.
// - Close your database connection pool.
// - Stop your Go HTTP server.
// - Delete your database.
