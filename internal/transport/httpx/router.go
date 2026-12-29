package httpx

import (
	"net/http"

	"github.com/rieniter/orders-core/internal/category"
	"github.com/rieniter/orders-core/internal/order"
	"github.com/rieniter/orders-core/internal/product"
	"github.com/rieniter/orders-core/internal/role"
	"github.com/rieniter/orders-core/internal/user"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	role.RegisterHandles(mux)
	user.RegisterHandles(mux)
	category.RegisterHandles(mux)
	product.RegisterHandles(mux)
	order.RegisterHandles(mux)

	return mux
}
