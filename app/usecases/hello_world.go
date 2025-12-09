package usecases

import (
	"fmt"
	e "git.mytaxi.lk/type-b-assessment/domain/errors"
	m "git.mytaxi.lk/type-b-assessment/domain/http"
	du "git.mytaxi.lk/type-b-assessment/domain/usecases"
	"strings"
)

type helloWorldUseCase struct{}

func NewHelloWorldUseCase() du.HelloWorldInterface {
	return helloWorldUseCase{}
}

func (helloWorldUseCase) Do(r interface{}) (interface{}, error) {
	req, ok := r.(m.HelloWorldRequest)
	if !ok {
		return nil, e.NewDomainError(e.SomethingWentWrongErrorMessage)
	}

	if req.Name == "" {
		return nil, e.NewDomainError(e.InvalidInputErrorMessage)
	}

	first := strings.ToLower(string(req.Name[0]))
	if first >= "a" && first <= "m" {
		res := m.HelloWorldResponse{}
		res.Message = fmt.Sprintf("Hello %s", req.Name)
		return res, nil
	}

	return nil, e.NewDomainError(e.InvalidInputErrorMessage)
}
