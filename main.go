package main

import (
	"log"
	"net/http"

	"github.com/redis/go-redis/v9"
)

type Item struct {
	NConn  int
	server http.Handler
	index  int
}

type Server struct {
	handler  http.Handler
	inflight int64
}

// var mutex sync.Mutex

// type ServerHeap []*Item

// func (h ServerHeap) Len() int { return len(h) }

// func (h ServerHeap) Less(i, j int) bool {
// 	return h[i].NConn < h[j].NConn
// }

// func (h ServerHeap) Swap(i, j int) {
// 	h[i], h[j] = h[j], h[i]
// 	h[i].index = i
// 	h[j].index = j
// }

// func (h *ServerHeap) Push(x any) {
// 	item := x.(*Item)
// 	item.index = len(*h)
// 	*h = append(*h, item)
// }

// func (h *ServerHeap) Pop() any {
// 	old := *h
// 	n := len(old)
// 	item := old[n-1]
// 	old[n-1] = nil
// 	item.index = -1
// 	*h = old[:n-1]
// 	return item
// }

//review atomic operations again
//add max concurrent request per server
//add health checks by pinging every server after a certain time period
//can also add pinging functionality

func main() {
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	log.Println("Connected to Redis successfully")
	defer rdb.Close()

	//connect to server
	// var server1 string
	// var server2 string

	// fmt.Println("enter the address for server1")
	// fmt.Scan(&server1)

	// conn1, err := net.Dial("tcp", server1)
	// if err != nil {
	// 	fmt.Println("SERVER 1 IS OFFLINE")
	// }

	// fmt.Println("enter the address for server2")
	// fmt.Scan(&server2)
	// conn2, err := net.Dial("tcp", server2)
	// if err != nil {
	// 	fmt.Println("SERVER 2 IS OFFLINE")
	// }

	//push both connection into the pq along with a 0 {0, conn} to sort the conns based on least connections
	// h := &ServerHeap{}
	// heap.Init(h)
	// heap.Push(h, &Item{
	// 	NConn:  0,
	// 	server: Server1Handler{},
	// })

	// heap.Push(h, &Item{
	// 	NConn:  0,
	// 	server: Server2Handler{},
	// })

	mux := http.NewServeMux()
	mux.Handle("/hello", RateLimiter{rdb: rdb, next: LoadBalancer{servers: []*Server{
		{handler: Server1Handler{}},
		{handler: Server2Handler{}},
	}}})
	http.ListenAndServe(":8080", mux)

}
