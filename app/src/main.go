package main

import (
	"database/sql"
	"fmt"
	"gin-app/internal/handlers"
	"log"
	"net/http"
	"os"

	_ "github.com/gin-gonic/gin"
	_ "github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
)

type User struct {
	Id   int    `json: "id"`
	Name string `json: "name"`
}

var db *sql.DB

func initDB() (*sql.DB, error) {
	conStr := os.Getenv("DATABASE_URL")
	if conStr == "" {
		log.Fatalf("DATABASE is empty")
	}
	db, err := sql.Open("postgres", conStr)
	if err != nil {
		log.Println("----------------- nil error ----------------")
		log.Fatalf("sql.Open : %v", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatalf("Db connection (Ping): %v", err)
	}
	return db, nil
}

func main() {
	db, err := initDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	addrs := []string{
		"redis-a:6379",
		"redis-b:6379",
	}
	cw := handlers.NewGateway(addrs, db)
	mux := http.NewServeMux()
	// "/" => route
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(w, "Hello world")
	})
	// [c] : -before Insert: db=0x0 => value : db pointer 0x0 (nil)
	fmt.Printf("--------------------------------before Insert: db=%p\n---------------------------------------", db)
	// "/insert" => route
	mux.HandleFunc("/insert", handlers.Insert(db))
	log.Println("server starting")
	// "/delte" => route
	mux.HandleFunc("/delete", handlers.Delete(db))
	// "/get" => route
	mux.HandleFunc("/get", cw.HandleGet)
	// "/put" => route
	mux.HandleFunc("/put", handlers.Put(db))

	log.Println("Server :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
