package product

import (
	"encoding/json"
	"net/http"
	"uuid"
)

func RegisterHandles(mux *http.ServeMux) {
	mux.HandleFunc("GET /products", getProductsHandle)
	mux.HandleFunc("GET /products/{id}", getProductsByIDHanle)
}

func getProductsHandle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)

	product := Product{
		ID:   uuid.NewV7(),
		Name: "aaabbbccc",
	}

	if err := json.NewEncoder(w).Encode(product); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}
}

func getProductsByIDHanle(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	// Temp id as int
	//id, err := strconv.Atoi(idStr)
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid User ID", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)

	product := Product{
		ID:   id,
		Name: "aaaa",
	}

	if err := json.NewEncoder(w).Encode(product); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}

}
