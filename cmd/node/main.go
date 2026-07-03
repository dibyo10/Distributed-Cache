package main

import(
	"log"
	"net/http"
	"distributed-cache/internal/cache"
	"distributed-cache/internal/node"
)

func main(){
	c:=cache.NewSafeCache[string](1000)
	srv:= node.NewServer(c)
	log.Println("cache node listening on :8080")
	if err := http.ListenAndServe(":8080", srv.Handler()); err != nil {
		log.Fatal(err)
	}
}