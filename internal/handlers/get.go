package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	_ "encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"

	"github.com/redis/go-redis/v9"
)

type UserGetRequest struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type Gateway struct {
	addrs     []string
	keyvalues map[string]*redis.Client
	db        *sql.DB
}

func NewGateway(addrs []string, db *sql.DB) *Gateway {
	keyvalues := make(map[string]*redis.Client, len(addrs))
	for _, addr := range addrs {
		// reids-a,redis-b
		keyvalues[addr] = redis.NewClient(&redis.Options{Addr: addr})
	}
	return &Gateway{
		addrs:     addrs,
		keyvalues: keyvalues,
		db:        db,
	}
}

func (c *Gateway) shardClient(key string) *redis.Client {
	h := fnv.New32()
	_, _ = h.Write([]byte(key))
	addr := c.addrs[int(h.Sum32())%len(c.addrs)]
	return c.keyvalues[addr]
}

func (c *Gateway) HandleGet(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "key error", http.StatusBadRequest)
	}
	rdb := c.shardClient(key)
	// 1. Redis 조회
	val, err := rdb.Get(r.Context(), key).Result()
	if err == nil {
		_, _ = w.Write([]byte(val))
		return
	}
	if err != redis.Nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// 2. fetch User 조회 (기존 DB)
	users, err := c.fetchUser(r.Context())
	if err != nil {
		http.Error(w, "Failed to get users", http.StatusInternalServerError)
		return
	}
	raw, err := json.Marshal(users)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// 3. Redis에 캐싱 (TTL 1분)
	// => 코드 수정해야함
	// if err := rdb.Set(r.Context(), key, string(raw), 1*time.Minute).Err(); err != nil {
	// 	log.Printf("cache set failed addr=%s key=%s: %v", rdb.Options().Addr, key, err)
	// }

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

// db
func (c *Gateway) fetchUser(ctx context.Context) ([]UserGetRequest, error) {
	if c.db == nil {
		return nil, fmt.Errorf("db is nil")
	}
	query := `SELECT id,name FROM users`
	resp, err := c.db.QueryContext(ctx, query)
	if err != nil {
		panic(err)
	}
	defer resp.Close()

	var users []UserGetRequest
	for resp.Next() {
		var u UserGetRequest
		if err = resp.Scan(&u.Id, &u.Name); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	for index, user := range users {
		fmt.Printf("Index: %d , Id: %d , Name: %s\n", index, user.Id, user.Name)
	}

	return users, nil
}

// func (c *Gateway) (db *sql.DB) http.HandlerFunc {
// 	getUser := func() ([]UserGetRequest, error) {
// 		if db == nil {
// 			return nil, fmt.Errorf("db is nil")
// 		}
// 		query := `SELECT id,name FROM users`
// 		resp, err := db.Query(query) // get => db.Query
// 		if err != nil {
// 			panic(err)
// 		}
// 		defer resp.Close() // end db memeory close

// 		var users []UserGetRequest
// 		for resp.Next() {
// 			var u UserGetRequest
// 			if err = resp.Scan(&u.Id, &u.Name); err != nil {
// 				return nil, err
// 			}
// 			// users append (var users []Person) = (var users []Person,new user)
// 			users = append(users, u)
// 		}
// 		// not error => nil
// 		/* res
// 		   why it is nil?
// 		   0 value => not int,float,string

// 		*/
// 		return users, nil
// 	}
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		if r.Method != http.MethodGet {
// 			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 			return
// 		}
// 		users, err := getUser()
// 		if err != nil {
// 			http.Error(w, "Failed to get users", http.StatusInternalServerError)
// 			return
// 		}
// 		for index, user := range users {
// 			fmt.Printf("Index: %d , Id: %d , Name: %s\n", index, user.Id, user.Name)
// 		}

// 		w.WriteHeader(http.StatusOK)
// 		w.Write([]byte("Users get successfuly"))
// 	}
// }
