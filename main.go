package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

var (
	mu     sync.Mutex
	queues = map[string]*queue{}
)

type waiter struct {
	ch chan string
}

type queue struct {
	messages []string
	waiters  []*waiter
}

func getQueue(name string) *queue {
	q, ok := queues[name]
	if !ok {
		q = &queue{}
		queues[name] = q
	}
	return q
}

func dequeueWait(ctx context.Context, name string) (string, bool) {
	mu.Lock()
	q := getQueue(name)

	if len(q.messages) > 0 {
		msg := q.messages[0]
		q.messages = q.messages[1:]
		mu.Unlock()
		return msg, true
	}

	qWaiter := &waiter{ch: make(chan string, 1)}
	q.waiters = append(q.waiters, qWaiter)
	mu.Unlock()

	select {
	case msg := <-qWaiter.ch:
		return msg, true
	case <-ctx.Done():
		mu.Lock()
		for i, qqWaiter := range q.waiters {
			if qqWaiter == qWaiter {
				q.waiters = append(q.waiters[:i], q.waiters[i+1:]...)
				break
			}
		}
		mu.Unlock()
		return "", false
	}
}

func enqueue(name, value string) {
	mu.Lock()
	q := getQueue(name)

	if len(q.waiters) > 0 {
		qWaiter := q.waiters[0]
		q.waiters = q.waiters[1:]
		mu.Unlock()

		qWaiter.ch <- value
		return
	}

	q.messages = append(q.messages, value)
	mu.Unlock()
}

func dequeue(name string) (string, bool) {
	mu.Lock()
	defer mu.Unlock()

	q := getQueue(name)

	if len(q.messages) == 0 {
		return "", false
	}

	msg := q.messages[0]
	q.messages = q.messages[1:]

	return msg, true
}

func put(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query().Get("v")
	if v == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	name := r.URL.Path[1:]
	enqueue(name, v)
}

func get(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[1:]
	timeoutStr := r.URL.Query().Get("timeout")

	if timeoutStr == "" {
		msg, ok := dequeue(name)
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write([]byte(msg))
		return
	}

	sec, err := strconv.Atoi(timeoutStr)
	if err != nil || sec <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(sec)*time.Second)
	defer cancel()

	msg, ok := dequeueWait(ctx, name)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.Write([]byte(msg))
}

func handler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPut:
		put(w, r)
	case http.MethodGet:
		get(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func main() {
	port := "8080"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)

	srv := &http.Server{
		Addr: ":" + port,
		//Handler: logger.LoggingMiddleware(mux),
		Handler: mux,
	}

	go func() {
		err := srv.ListenAndServe()
		if err != nil {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := srv.Shutdown(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
