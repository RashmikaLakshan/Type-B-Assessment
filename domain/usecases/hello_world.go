package usecases

type HelloWorldInterface interface {
	Do(r interface{}) (interface{}, error)
}
