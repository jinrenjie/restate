package integration

import (
	"github.com/betterde/go/src/platform"
	"github.com/betterde/go/src/product"
	restate "github.com/restatedev/sdk-go"
)

type Status string

const StatusActive Status = "active"
const StatusInactive Status = "inactive"

type Integration struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Status   Status `json:"status"`
	Country  string `json:"country"`
	Currency string `json:"currency"`
	Language string `json:"language"`
}

type syncProductPayload struct {
	ProductID     string `json:"productID"`
	IntegrationID string `json:"integrationID"`
}

type Service struct{}

func (Service) Create(ctx restate.Context, payload Integration) (Integration, error) {
	return Integration{}, nil
}

func (Service) Items(ctx restate.Context) ([]Integration, error) {
	return []Integration{}, nil
}

func (Service) Update(ctx restate.Context, payload Integration) (Integration, error) {
	return Integration{}, nil
}

func (Service) Delete(ctx restate.Context) error {
	return nil
}

func (Service) SyncProduct(ctx restate.Context, payload syncProductPayload) (restate.Void, error) {
	buildReq := product.BuildMarketEntityRequest{
		ID:            payload.ProductID,
		IntegrationID: payload.IntegrationID,
	}

	res, err := restate.Service[product.Product](ctx, product.GetServiceName(), "buildMarketEntity").
		Request(buildReq)
	if err != nil {
		return restate.Void{}, err
	}

	ctx.Log().Info("ProductService:BuildMarketEntity response:", res)
	return restate.Void{}, nil
}

func BuildService() restate.ServiceDefinition {
	service := Service{}
	return restate.NewService("integration", platform.Opts...).
		Handler("create", restate.NewServiceHandler(service.Create)).
		Handler("syncProduct", restate.NewServiceHandler(service.SyncProduct))
}
