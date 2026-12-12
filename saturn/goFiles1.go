package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type Store struct {
	mu     sync.Mutex
	todos  map[int]Todo
	nextID int
}

var store = &Store{todos: map[int]Todo{}, nextID: 1}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func getID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil
}

func listTodos(w http.ResponseWriter, r *http.Request) {
	store.mu.Lock()
	defer store.mu.Unlock()
	list := make([]Todo, 0, len(store.todos))
	for _, t := range store.todos {
		list = append(list, t)
	}
	writeJSON(w, http.StatusOK, list)
}

func getTodo(w http.ResponseWriter, r *http.Request) {
	id, ok := getID(r)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	t, found := store.todos[id]
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "todo not found"})
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func createTodo(w http.ResponseWriter, r *http.Request) {
	var in Todo
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	in.ID = store.nextID
	store.nextID++
	store.todos[in.ID] = in
	writeJSON(w, http.StatusCreated, in)
}

func updateTodo(w http.ResponseWriter, r *http.Request) {
	id, ok := getID(r)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	var in Todo
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	t, found := store.todos[id]
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "todo not found"})
		return
	}
	if in.Title != "" {
		t.Title = in.Title
	}
	t.Done = in.Done
	store.todos[id] = t
	writeJSON(w, http.StatusOK, t)
}

func deleteTodo(w http.ResponseWriter, r *http.Request) {
	id, ok := getID(r)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, found := store.todos[id]; !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "todo not found"})
		return
	}
	delete(store.todos, id)
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "message": "Go backend is running"})
	})
	mux.HandleFunc("GET /todos", listTodos)
	mux.HandleFunc("GET /todos/{id}", getTodo)
	mux.HandleFunc("POST /todos", createTodo)
	mux.HandleFunc("PUT /todos/{id}", updateTodo)
	mux.HandleFunc("DELETE /todos/{id}", deleteTodo)

	addr := ":8080"
	log.Println("Server running on http://localhost" + addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
