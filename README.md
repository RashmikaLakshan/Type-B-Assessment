# Hello World API - Go Assessment

This repository implements a simple GoLang HTTP API for the assessment, following clean architecture principles and using Go version 1.23.
The service exposes a single endpoint `/hello-world` which returns a greeting based on the first letter of the provided name.

---

## **Project Structure**

![project structure](assets/structure.png)

---

## **How to Run the Application**

1. Clone the repository:

```bash
git clone https://github.com/RashmikaLakshan/Type-B-Assessment.git
cd type-b-assessment
```

2. Install dependencies:
```bash
go mod tidy
```

3. Run the API server:
```bash
go run main.go
```

4. Open your browser or use curl to test:
```bash
curl 'http://localhost:8080/hello-world?name=Alice'
```

---

## **How to Run Tests**

Unit tests are provided for the **HelloWorldUseCase** (app/usecases/hello_world.go). where the business logic has been handled

1. Run all tests:
```bash
go test ./...
```

1. Run tests with coverage:
```bash
go test ./... -cover
```

---

## **Assumptions Made**

1. The **name** query parameter must be non-empty.
2. Only the first letter of the name determines response:
   1. A–M → 200 OK with greeting.
   2. N–Z → 400 Bad Request with "Invalid Input".
3. Input validation is case-insensitive.
4. The API uses standard net/http without any framework.
