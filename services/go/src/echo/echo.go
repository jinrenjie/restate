package echo

import (
	"errors"
	"fmt"
	"math/rand"
	"net/http"

	"github.com/betterde/go/src/platform"
	restate "github.com/restatedev/sdk-go"
)

type RandomFailRequest struct {
	Ratio float64 `json:"ratio"`
}

type Service struct {
}

func (Service) Random(ctx restate.Context, payload restate.Void) (string, error) {
	random := restate.UUID(ctx).String()

	ctx.Log().Info("echo:random", random)

	return random, nil
}

func (Service) Hi(ctx restate.Context, payload restate.Void) (string, error) {
	return "Hi", nil
}

func (Service) RandomFail(ctx restate.Context, payload RandomFailRequest) (float64, error) {
	num := rand.Float64()
	ctx.Log().Info("echo:randomFail", num)
	if num < payload.Ratio {
		return 0, errors.New("random fail")
	}

	return num, nil
}

func (Service) Parallelizing(ctx restate.Context, payload struct {
	Content string `json:"content"`
}) (restate.Void, error) {
	funcA := restate.RunAsync(ctx, func(ctx restate.RunContext) (string, error) {
		ctx.Log().Info("echo:parallelizing:A started!")
		res, err := http.Get("http://localhost:3000/api/sleep")
		if err != nil {
			return "", err
		}

		defer res.Body.Close()

		resBytes := make([]byte, 0)

		_, err = res.Body.Read(resBytes)
		if err != nil {
			return "", err
		}

		ctx.Log().Info("echo:parallelizing:A", res.StatusCode)
		return string(resBytes), nil
	}, restate.WithName("parallelizing:A"))

	funcB := restate.RunAsync(ctx, func(ctx restate.RunContext) (string, error) {
		ctx.Log().Info("echo:parallelizing:B started!")
		res, err := http.Get("http://localhost:3000/api/sleep")
		if err != nil {
			return "", err
		}

		defer res.Body.Close()

		resBytes := make([]byte, 0)

		_, err = res.Body.Read(resBytes)
		if err != nil {
			return "", err
		}

		ctx.Log().Info("echo:parallelizing:B", res.StatusCode)
		return string(resBytes), nil
	}, restate.WithName("parallelizing:B"))

	for future, err := range restate.Wait(ctx, funcA, funcB) {
		if err != nil {
			return restate.Void{}, err
		}

		res, err := future.(restate.RunAsyncFuture[string]).Result()
		if err != nil {
			return restate.Void{}, err
		}
		ctx.Log().Info(fmt.Sprintf("finished with %s", res))
	}

	return restate.Void{}, nil
}

func BuildService() restate.ServiceDefinition {
	service := Service{}
	return restate.NewService("echo", platform.Opts...).
		Handler("random", restate.NewServiceHandler(service.Random)).
		Handler("randomFail", restate.NewServiceHandler(service.RandomFail)).
		Handler("Parallelizing", restate.NewServiceHandler(service.Parallelizing))
}
