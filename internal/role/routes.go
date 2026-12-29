package role

import "net/http"

func RegisterHandles(mux *http.ServeMux) {
	mux.HandleFunc("GET /roles", getRolesHandle)
	mux.HandleFunc("GET /roles/{id}", getRolesByIDHandle)
}

func getRolesHandle(w http.ResponseWriter, r *http.Request) {

}

func getRolesByIDHandle(w http.ResponseWriter, r *http.Request) {

}
