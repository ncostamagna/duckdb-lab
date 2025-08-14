package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "github.com/marcboeker/go-duckdb/v2"
)

func main() {
	// empty string means in-memory database
	// "test.db" means file-based database
	db, err := sql.Open("duckdb", "test.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	interact(db)

	
}

func firstSetup(db *sql.DB) {

	if _, err := db.Exec(`CREATE TABLE people (id INTEGER, name VARCHAR)`); err != nil {
		log.Fatal(err)
	}

	if _, err := db.Exec(`INSERT INTO people VALUES (42, 'John')`); err != nil {
		log.Fatal(err)
	}

}

func interact(db *sql.DB) {
	var (
		id   int
		name string
	)
	row := db.QueryRow(`SELECT id, name FROM people`)
	err := row.Scan(&id, &name)
	if errors.Is(err, sql.ErrNoRows) {
		log.Println("no rows")
	} else if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("id: %d, name: %s\n", id, name)

	var price int
	rows, err := db.Query(`SELECT * FROM myfile.csv`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		err = rows.Scan(&id, &name, &price)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("id: %d, name: %s, price: %d\n", id, name, price)
	}
}