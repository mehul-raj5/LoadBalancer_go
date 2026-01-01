package main

import (
	"fmt"
	"math"
	"net/http"
	"sync/atomic"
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
	servers []*Server
}

func (lb *LoadBalancer) pickServer() *Server {
	var chosen *Server
	minLoad := int64(math.MaxInt64)

	for _, s := range lb.servers {
		load := atomic.LoadInt64(&s.inflight)
		if load < minLoad {
			minLoad = load
			chosen = s
		}
	}
	return chosen
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	server := lb.pickServer()

	atomic.AddInt64(&server.inflight, 1)
	defer atomic.AddInt64(&server.inflight, -1)

	server.handler.ServeHTTP(w, r)
}
