// Command cleanup removes expired scan and session data. Schedule at least once
// per minute; it must also run when no users access the application.
package main

import (
	"context"
	"cyberguard/internal/config"
	"cyberguard/internal/database"
	"cyberguard/internal/scans"
	"log"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.Open(ctx, cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	n, err := scans.CleanupExpired(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	result, err := db.ExecContext(ctx, "DELETE FROM sessions WHERE expiry <= UTC_TIMESTAMP(6)")
	if err != nil {
		log.Fatal(err)
	}
	sessions, err := result.RowsAffected()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("cleanup complete: %d scans, %d sessions", n, sessions)
}
