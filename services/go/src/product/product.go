package product

import (
	"fmt"

	restate "github.com/restatedev/sdk-go"
)

type Product struct {
	ID     string   `json:"id,omitempty"`
	Name   string   `json:"name"`
	Desc   string   `json:"desc"`
	Images []string `json:"images"`
}

type BuildMarketEntityRequest struct {
	ID            string `json:"id"`
	IntegrationID string `json:"integrationId"`
}

type Service struct{}

func (Service) Create(ctx restate.Context, payload Product) (Product, error) {
	return payload, nil
}

func (Service) BuildMarketEntity(ctx restate.Context, payload BuildMarketEntityRequest) (Product, error) {
	ctx.Log().Info("Start building product detail for specify market.")

	// Retrieve products based on their IDs in the database.

	product := Product{
		ID:   payload.ID,
		Name: fmt.Sprintf("Product %d name", payload.ID),
		Desc: fmt.Sprintf("Product %d description", payload.ID),
	}

	return product, nil
}

func GetServiceName() string {
	return "product"
}

func BuildService() restate.ServiceDefinition {
	service := Service{}
	return restate.NewService("product").
		Handler("create", restate.NewServiceHandler(service.Create)).
		Handler("buildMarketEntity", restate.NewServiceHandler(service.BuildMarketEntity))
}
