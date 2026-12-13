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

	// sql.Open => This is essential for the code : modernc.org/sqlite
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
	// defer db.Close()는 함수가 반환될때 실행된다.
	// initDb에서 호출하면 db 커넥션 풀이 닫힌 이후 db.Exec 연결이 끊기게 되니 보통 main함수안에서 호출해야한다.
	// main()안에 둘경우 서버 운영중에는 db연결이 유지되고 프로세스가 내려갈때 깔끔하게 닫힌다.
	defer db.Close()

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
	mux.HandleFunc("/get", handlers.Get(db))
	// "/put" => route
	mux.HandleFunc("/put", handlers.Put(db))

	log.Println("Server :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
