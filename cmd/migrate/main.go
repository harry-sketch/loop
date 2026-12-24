package main

import (
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/harry-sketch/loop/internals/config"
)

func main() {

	if len(os.Args) < 2 {
		log.Fatal("Bad Command")
	}

	config := config.MustLoad()

	m, err := migrate.New("file://migrations", config.DATABASE_URL)

	if err != nil {
		log.Fatalf("migration.new: %v", err)

	}

	switch os.Args[1] {
	case "up":
		if err := m.Up(); err != nil {
			log.Fatalf("Error in up command, %v", err)
		}
	case "down":
		if err := m.Steps(-1); err != nil {
			log.Fatalf("Error in down command %v", err)
		}
	default:
		log.Fatalf("unknown command, %v", os.Args[1])
	}

	fmt.Println("Migration running")
}
