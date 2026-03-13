package platform

import (
	restate "github.com/restatedev/sdk-go"
)

type Status string

const StatusActive Status = "active"
const StatusInactive Status = "inactive"

type Platform struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Icon     string `json:"icon"`
	Status   Status `json:"status"`
	Operator string `json:"operator"`
}

type Service struct {
}

func (Service) Create(ctx restate.Context, payload Platform) (Platform, error) {
	return Platform{}, nil
}

func (Service) Items(ctx restate.Context) ([]Platform, error) {
	return []Platform{}, nil
}

func (Service) Update(ctx restate.Context, payload Platform) (Platform, error) {
	return Platform{}, nil
}

func (Service) Delete(ctx restate.Context, payload Platform) error {
	return nil
}

func BuildService() restate.ServiceDefinition {
	service := Service{}
	return restate.NewService("platform", Opts...).Handler("create", restate.NewServiceHandler(service.Create))
}
