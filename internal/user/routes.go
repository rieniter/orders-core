package user

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func RegisterHandle(mux *http.ServeMux) {
	mux.HandleFunc("GET /users", getUsersHandle)
	mux.HandleFunc("GET /users/{id}", getUserByIDHanle)
}

func getUsersHandle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)

	user := User{
		ID:   123,
		Name: "aaabbbccc",
	}

	if err := json.NewEncoder(w).Encode(user); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}
}

func getUserByIDHanle(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	// Temp id as int
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid User ID", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)

	user := User{
		ID:   id,
		Name: "aaaa",
	}

	if err := json.NewEncoder(w).Encode(user); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}

}
