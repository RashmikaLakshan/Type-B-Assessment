package usecases

import (
	"git.mytaxi.lk/type-b-assessment/domain/errors"
	"git.mytaxi.lk/type-b-assessment/domain/http"
	"testing"
)

func TestHelloWorldUseCase_ValidNameFirstCapital(t *testing.T) {
	uc := NewHelloWorldUseCase()

	req := http.HelloWorldRequest{Name: "Alice"}

	resp, err := uc.Do(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	result, ok := resp.(http.HelloWorldResponse)
	if !ok {
		t.Fatalf("expected HelloWorldResponse, got %T", resp)
	}

	expected := "Hello Alice"
	if result.Message != expected {
		t.Errorf("expected %q, got %q", expected, result.Message)
	}
}

func TestHelloWorldUseCase_ValidNameFirstSimple(t *testing.T) {
	uc := NewHelloWorldUseCase()

	req := http.HelloWorldRequest{Name: "alice"}

	resp, err := uc.Do(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	result, ok := resp.(http.HelloWorldResponse)
	if !ok {
		t.Fatalf("expected HelloWorldResponse, got %T", resp)
	}

	expected := "Hello alice"
	if result.Message != expected {
		t.Errorf("expected %q, got %q", expected, result.Message)
	}
}

func TestHelloWorldUseCase_InvalidName(t *testing.T) {
	uc := NewHelloWorldUseCase()

	req := http.HelloWorldRequest{Name: "Zane"}

	_, err := uc.Do(req)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	domainErr, ok := err.(errors.GeneralError)
	if !ok {
		t.Fatalf("expected GeneralError, got %T", err)
	}

	if domainErr.Message != errors.InvalidInputErrorMessage {
		t.Errorf("expected %q, got %q", errors.InvalidInputErrorMessage, domainErr.Message)
	}
}

func TestHelloWorldUseCase_EmptyName(t *testing.T) {
	uc := NewHelloWorldUseCase()

	req := http.HelloWorldRequest{Name: ""}

	_, err := uc.Do(req)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	domainErr, ok := err.(errors.GeneralError)
	if !ok {
		t.Fatalf("expected GeneralError, got %T", err)
	}

	if domainErr.Message != errors.InvalidInputErrorMessage {
		t.Errorf("unexpected error message: %s", domainErr.Message)
	}
}

func TestHelloWorldUseCase_WrongType(t *testing.T) {
	uc := NewHelloWorldUseCase()

	_, err := uc.Do(123) // passing int instead of HelloWorldRequest

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	domainErr, ok := err.(errors.GeneralError)
	if !ok {
		t.Fatalf("expected GeneralError, got %T", err)
	}

	if domainErr.Message != errors.SomethingWentWrongErrorMessage {
		t.Errorf("expected %q, got %q", errors.SomethingWentWrongErrorMessage, domainErr.Message)
	}
}

func TestHelloWorldUseCase_LowerBound(t *testing.T) {
	uc := NewHelloWorldUseCase()

	req := http.HelloWorldRequest{Name: "Mary"} // 'M' is last valid

	resp, err := uc.Do(req)
	if err != nil {
		t.Fatalf("expected no error for 'M', got %v", err)
	}

	out, ok := resp.(http.HelloWorldResponse)
	if !ok {
		t.Fatalf("expected HelloWorldResponse, got %T", resp)
	}

	expected := "Hello Mary"
	if out.Message != expected {
		t.Errorf("expected %q, got %q", expected, out.Message)
	}
}
