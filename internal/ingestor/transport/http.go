package transport

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gasonger0/go-webhooks/internal/domain"
	"github.com/gasonger0/go-webhooks/internal/ingestor/endpoint"
	"github.com/gasonger0/go-webhooks/internal/ingestor/service"
	httptransport "github.com/go-kit/kit/transport/http"
)

func decodeIngestRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	var body service.IngestRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	return body, err
}

func encodeResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(response)
}

func ingestErrorEncoder(ctx context.Context, err error, w http.ResponseWriter) {
	// status := http.StatusInternalServerError
	// switch {
	// case errors.Is(err, domain.ErrInvalidURL),
	//      errors.Is(err, domain.ErrEmptyPayload),
	//      errors.Is(err, domain.ErrEmptyEventID):
	//     status = http.StatusBadRequest
	// default:
	//     // можно логировать внутреннюю ошибку
	// }
	switch err.Error() {
	case domain.ErrInvalidUrl:
		w.WriteHeader(http.StatusBadRequest)
	case domain.ErrEmptyEventID:
	case domain.ErrEmptyUrl:
	case domain.ErrEmptyPayload:
		w.WriteHeader(http.StatusUnprocessableEntity)
	}

	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func NewHTTPHandler(svc service.Service) http.Handler {
	e := endpoint.MakeIngestEndpoint(svc)

	handler := httptransport.NewServer(e, decodeIngestRequest, encodeResponse, httptransport.ServerErrorEncoder(ingestErrorEncoder))

	mux := http.NewServeMux()
	mux.HandleFunc("POST /ingest", handler.ServeHTTP)

	return mux
}
