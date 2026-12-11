package products

import (
	"log"
	"net/http"

	"github.com/Hustler004/ecom/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	// calls the service -> ListProduct
	// Return JSON in an HTTP response

	// products := []string{"hello", "world"}

	err := h.service.ListProducts(r.Context())

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}


	products := struct {
		Products []string `json:"products"`
	}{}

	json.Write(w, 200, products)

}
