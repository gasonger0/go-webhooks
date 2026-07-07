package endpoint

import (
	"context"

	"github.com/gasonger0/go-webhooks/internal/ingestor/service"
	"github.com/go-kit/kit/endpoint"
)

func MakeIngestEndpoint(svc service.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(service.IngestRequest)

		wh, err := svc.Ingest(ctx, req)

		if err != nil {
			return nil, err
		}

		return service.IngestResponse{
			ID:     wh.ID,
			Status: string(wh.Status),
			Err:    "",
		}, nil
	}
}
