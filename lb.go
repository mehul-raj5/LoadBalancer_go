package main

import (
	"container/heap"
	"fmt"
	"net/http"
	"time"
)

type Server1Handler struct{}

func (h Server1Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "request has reached server 1")
	time.Sleep(1 * time.Second)
	fmt.Fprintln(w, "Hello from server 1")
}

type Server2Handler struct{}

func (h Server2Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "request has reached server 2")
	time.Sleep(1 * time.Second)	
	fmt.Fprintln(w, "Hello from server 2")
}

type LoadBalancer struct {
	// pq of connections to server
	ListServer *ServerHeap
}

func (lb LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Your request has reached the LoadBalancer")

	mutex.Lock()

	item := (*lb.ListServer)[0]
	item.NConn++
	heap.Fix(lb.ListServer, item.index)

	mutex.Unlock()

	defer func(it *Item) {
		mutex.Lock()
		it.NConn--
		heap.Fix(lb.ListServer, it.index)
		mutex.Unlock()
	}(item)

	item.server.ServeHTTP(w, r)

}
