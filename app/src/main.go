package main

import (
	"context"
	"database/sql"
	"fmt"
	"gin-app/app/src/myredis"
	"gin-app/internal/handlers"
	"log"
	"net/http"

	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/gin-gonic/gin"
	_ "github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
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

func newRedisClinet(addrs []string) redis.UniversalClient {
	if len(addrs) > 1 {
		return redis.NewClusterClient(&redis.ClusterOptions{
			Addrs: addrs,
		})
	}
	return redis.NewClient(&redis.Options{
		Addr: addrs[0],
	})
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

	addrs := []string{
		"redis-a:6379",
		"redis-b:6379",
	}

	rdb := newRedisClinet(addrs)
	defer rdb.Close()

	// 좀비 고루틴 redis 부하
	// => ScanKeySafely가 session:*키를 스캔하는 도중에 서버 종료 요쳥 (SIGINT,SIGTERM)
	// ctx가 자동으로 취소되지 않으면 Redis에 계속 SCAN명령을 날림
	// 계속 스캔해서 cpu 잡아먹기전에 취소
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cw := handlers.NewGateway(addrs, db)

	// 서버 구동과 함께 백그라운드에서 1회 스캔 실행
	// 1. main 고루틴 (HTTP서버를 띄우기 전에) -> 백그라운드에서 스캔 고루틴을 통해서 분기시켜서 실행
	// 2. 이후 들어오는 http 요청마다 요청별 고루틴을 추가해서 GMP 스케줄러 위에서 동시에 동작
	go func() {
		cfg := myredis.ScanConfig{
			Pattern:       "session:*",
			Count:         500,
			CallPerSec:    20,
			Burst:         5,
			StepTimeout:   2 * time.Second,
			MaxEmptySteps: 1000,
		}
		err := myredis.ScanKeysSafely(ctx, rdb, cfg, func(ctx context.Context, key string) error {
			log.Printf("scanned key: %s", key)
			return nil
		})
		if err != nil && ctx.Err() == nil {
			log.Printf("background scan error: %v", err)
		}
	}()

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
