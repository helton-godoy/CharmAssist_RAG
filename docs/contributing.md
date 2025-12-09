# Guia de Contribuição - CharmAssist_RAG

Agradecemos seu interesse em contribuir para o CharmAssist_RAG! Este guia fornece todas as informações necessárias para participar do desenvolvimento do projeto.

## 🚀 Como Contribuir

### Reportando Bugs

Se você encontrar um bug, por favor:

1. Verifique se já existe um issue similar
2. Abra um novo issue com:
   - Descrição clara do problema
   - Passos para reproduzir
   - Comportamento esperado vs atual
   - Screenshots se aplicável
   - Ambiente (OS, Go version, etc.)

### Sugerindo Melhorias

Para sugerir novas funcionalidades:

1. Abra um issue com o rótulo "enhancement"
2. Descreva a motivação e benefícios
3. Proponha uma implementação inicial se possível

## 🛠️ Configuração do Ambiente de Desenvolvimento

### Pré-requisitos

- Go 1.21+
- Make
- Git

### Setup Inicial

```bash
# Clone o repositório
git clone https://github.com/seu-usuario/CharmAssist_RAG.git
cd CharmAssist_RAG

# Configure o ambiente
make init

# Instale ferramentas de desenvolvimento
make install-tools
```

## 🔄 Fluxo de Desenvolvimento

### 1. Criar uma Branch

```bash
# Para bugs
git checkout -b fix/descricao-curta-bug

# Para funcionalidades
git checkout -b feature/descricao-curta-funcionalidade

# Para documentação
git checkout -b docs/melhoria-documentacao
```

### 2. Desenvolvimento

- Siga os padrões de código do projeto
- Adicione testes para novas funcionalidades
- Mantenha commits atômicos e descritivos
- Teste suas mudanças localmente

### 3. Comandos Úteis

```bash
# Formatação
make fmt

# Linting
make lint

# Testes
make test

# Coverage
make test-coverage

# Build
make build
```

## 📝 Padrões de Código

### Convenções de Nomenclatura

```go
// Variáveis e funções: camelCase
var userInput string
func processData() {}

// Constantes: UPPER_SNAKE_CASE
const MAX_BUFFER_SIZE = 1024

// Tipos: PascalCase
type SearchEngine struct{}

// Pacotes: lowercase
package search
```

### Error Handling

```go
if err != nil {
    return fmt.Errorf("operação falhou: %w", err)
}
```

### Logging

```go
logger.Info("operação concluída",
    "duration", time.Since(start),
    "status", "success",
    "user_id", userID)
```

### Comentários

```go
// ProcessDocument analisa um documento e extrai metadados relevantes.
// Retorna os metadados processados ou um erro se a análise falhar.
func ProcessDocument(doc *Document) (*Metadata, error) {
    // implementação...
}
```

## 🧪 Testes

### Estrutura de Testes

- Testes unitários: `*_test.go`
- Testes de integração: `integration/` ou `*_integration_test.go`
- Benchmarks: `*_bench_test.go`

### Executando Testes

```bash
# Todos os testes
go test ./...

# Com coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Testes específicos
go test ./internal/search
```

### Escrevendo Testes

```go
func TestProcessDocument(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
    }{
        {"empty input", "", ""},
        {"simple text", "hello", "hello"},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := ProcessDocument(tt.input)
            if result != tt.expected {
                t.Errorf("esperado %q, получил %q", tt.expected, result)
            }
        })
    }
}
```

## 📋 Commits

Seguimos o padrão [Conventional Commits](https://conventionalcommits.org/):

```bash
# Funcionalidades
feat: adiciona suporte a busca semântica

# Correções
fix: corrige vazamento de memória no AST processor

# Documentação
docs: atualiza guia de instalação

# Estilo
style: formatação de código conforme gofmt

# Refatoração
refactor: extrai interface common para search modules

# Testes
test: adiciona testes para módulo telemetry

# Chore
chore: atualiza dependências
```

## 🔍 Code Review

### Para Autores

- Mantenha PRs focados e pequenos
- Adicione descrição clara das mudanças
- Inclua screenshots para mudanças visuais
- Responda a feedback construtivamente

### Para Revisores

- Seja respeitoso e construtivo
- Foque em código, não no programador
- Sugira melhorias específicas
- Approve quando estiver satisfeito

## 🚀 Deploy

### Build e Release

```bash
# Build para produção
make build

# Build para múltiplas plataformas
make build-all

# Docker
make docker-build
make docker-run
```

### Versionamento

- Use [Semantic Versioning](https://semver.org/)
- Mantenha CHANGELOG.md atualizado
- Crie tags Git para releases

## 📚 Recursos Adicionais

- [Documentação de Desenvolvimento](development.md)
- [Padrões de Código Go](https://golang.org/doc/effective_go.html)
- [Testes em Go](https://golang.org/doc/tutorial/add-a-test)
- [Git Flow](https://danielkummer.github.io/git-flow-cheatsheet/)

## ❓ Dúvidas?

- Abra um issue com a tag "question"
- Consulte a [documentação](../README.md)
- Entre em contato com a equipe de desenvolvimento

## 📜 Código de Conduta

Este projeto adere ao [Contributor Covenant](https://www.contributor-covenant.org/). Esperamos que todos os participantes sigam estas diretrizes.

---

Obrigado por contribuir para o CharmAssist_RAG! 🎉