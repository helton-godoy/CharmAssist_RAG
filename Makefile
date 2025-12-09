.PHONY: build run test clean init fmt lint dev docker-build docker-run help

# Variáveis
BINARY_NAME=charmassist
MAIN_PATH=cmd/charmassist/main.go
BUILD_DIR=bin
DOCKER_IMAGE=charmassist-rag
DOCKER_TAG=latest

# Build do projeto
build:
	@echo "Construindo $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

# Executar o projeto
run: build
	@echo "Executando $(BINARY_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME)

# Executar testes
test:
	@echo "Executando testes..."
	go test ./...

# Executar testes com coverage
test-coverage:
	@echo "Executando testes com coverage..."
	go test -coverprofile=coverage.out ./...
	@echo "Coverage report:"
	go tool cover -func=coverage.out

# Formatação de código
fmt:
	@echo "Formatando código..."
	go fmt ./...

# Lint (se golangci-lint estiver instalado)
lint:
	@echo "Executando linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint não encontrado. Instale com: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

# Desenvolvimento com reload automático
dev:
	@echo "Iniciando modo desenvolvimento..."
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "Air não encontrado. Instale com: go install github.com/cosmtrek/air@latest"; \
		echo "Ou execute: go run $(MAIN_PATH)"; \
	fi

# Limpar arquivos de build
clean:
	@echo "Limpando arquivos de build..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out

# Inicializar dependências
init:
	@echo "Inicializando dependências..."
	go mod tidy
	go mod download

# Verificar dependências
deps-check:
	@echo "Verificando dependências..."
	go mod verify

# Build para múltiplas plataformas
build-all: clean
	@echo "Construindo para múltiplas plataformas..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_PATH)
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN_PATH)
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN_PATH)

# Docker build
docker-build:
	@echo "Construindo imagem Docker..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

# Docker run
docker-run:
	@echo "Executando container Docker..."
	docker run --rm -it $(DOCKER_IMAGE):$(DOCKER_TAG)

# Instalação local
install: build
	@echo "Instalando $(BINARY_NAME) localmente..."
	go install $(MAIN_PATH)

# Verificar vulnerabilidades
security:
	@echo "Verificando vulnerabilidades..."
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "gosec não encontrado. Instale com: go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest"; \
	fi

# Benchmarks
bench:
	@echo "Executando benchmarks..."
	go test -bench=. -benchmem ./...

# Ajuda
help:
	@echo "Comandos disponíveis:"
	@echo "  build         - Construir o projeto"
	@echo "  run           - Construir e executar o projeto"
	@echo "  test          - Executar testes"
	@echo "  test-coverage - Executar testes com coverage"
	@echo "  fmt           - Formatar código"
	@echo "  lint          - Executar linter"
	@echo "  dev           - Modo desenvolvimento (requer air)"
	@echo "  clean         - Limpar arquivos de build"
	@echo "  init          - Inicializar dependências"
	@echo "  deps-check    - Verificar dependências"
	@echo "  build-all     - Construir para múltiplas plataformas"
	@echo "  docker-build  - Construir imagem Docker"
	@echo "  docker-run    - Executar container Docker"
	@echo "  install       - Instalar localmente"
	@echo "  security      - Verificar vulnerabilidades"
	@echo "  bench         - Executar benchmarks"
	@echo "  help          - Mostrar esta ajuda"

# Instalação de ferramentas de desenvolvimento
install-tools:
	@echo "Instalando ferramentas de desenvolvimento..."
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
