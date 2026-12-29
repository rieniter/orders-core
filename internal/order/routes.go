package order

import "net/http"

func RegisterHandles(mux *http.ServeMux) {
	mux.HandleFunc("GET /orders", getOrdersHandle)
	mux.HandleFunc("GET /orders/{id}", getOrdersByIDHandle)
}

func getOrdersHandle(w http.ResponseWriter, r *http.Request) {

}

func getOrdersByIDHandle(w http.ResponseWriter, r *http.Request) {

}
