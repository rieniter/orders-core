package category

import "net/http"

func RegisterHandles(mux *http.ServeMux) {
	mux.HandleFunc("GET /categories", getCategoriesHandle)
	mux.HandleFunc("GET /categories/{id}", getCategoriesByIDHandle)
}

func getCategoriesHandle(w http.ResponseWriter, r *http.Request) {

}

func getCategoriesByIDHandle(w http.ResponseWriter, r *http.Request) {

}
