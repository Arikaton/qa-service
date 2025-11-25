gen-mocks:
	go install go.uber.org/mock/mockgen@v0.5.1
	mockgen -source=./internal/handler/handler.go -destination=./internal/handler/mock.go -package=handler
