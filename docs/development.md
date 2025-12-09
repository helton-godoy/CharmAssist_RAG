# Documentação de Desenvolvimento - CharmAssist_RAG

## 🎯 Visão Geral da Arquitetura

O CharmAssist_RAG é construído com uma arquitetura modular que separa claramente as responsabilidades entre diferentes componentes:

- **AST Module**: Processamento e análise de árvores sintáticas
- **Search Module**: Funcionalidades de busca e recuperação
- **Qdrant Module**: Integração com o banco de vetores Qdrant
- **Telemetry Module**: Sistema de telemetria e monitoramento

## 🚀 Iniciando o Desenvolvimento

### Pré-requisitos

- Go 1.21+
- Acesso ao Qdrant (local ou cloud)
- Make (recomendado)

### Setup do Ambiente

```bash
# Clone o repositório
git clone https://github.com/seu-usuario/CharmAssist_RAG.git
cd CharmAssist_RAG

# Execute o script de inicialização
./scripts/init.sh

# Ou configure manualmente
go mod tidy
```

## 🏗️ Estrutura dos Módulos

### cmd/charmassist/
Ponto de entrada principal da aplicação. Contém a lógica de inicialização e coordenação dos módulos.

### internal/ast/
Responsável pelo processamento de árvores sintáticas para análise de código Go.

**Principais Funcionalidades:**
- Parsing de código Go
- Extração de metadados
- Análise de dependências

### internal/search/
Implementa as funcionalidades de busca e recuperação de informações.

**Principais Funcionalidades:**
- Indexação de documentos
- Busca semântica
- Ranking de resultados

### internal/qdrant/
Integração com o banco de vetores Qdrant para armazenamento e recuperação eficiente.

**Principais Funcionalidades:**
- Conexão com Qdrant
- Operações de CRUD em vetores
- Gerenciamento de coleções

### internal/telemetry/
Sistema de telemetria para monitoramento e observabilidade.

**Principais Funcionalidades:**
- Coleta de métricas
- Logging estruturado
- Tracing distribuído

## 🔧 Comandos de Desenvolvimento

```bash
# Build
make build

# Teste
make test

# Lint
make lint

# Formatação
make fmt

# Limpeza
make clean

# Desenvolvimento com reload automático
make dev
```

## 🧪 Testes

O projeto utiliza a biblioteca de testes padrão do Go:

```bash
# Executar todos os testes
go test ./...

# Executar testes com coverage
go test -cover ./...

# Executar testes específicos
go test ./internal/ast
```

## 📊 Telemetria

O sistema de telemetria coleta automaticamente:
- Latência de operações
- Taxa de sucesso/erro
- Uso de recursos
- Métricas de performance

Configure as variáveis de ambiente para ativar a telemetria:

```bash
export TELEMETRY_ENABLED=true
export TELEMETRY_ENDPOINT=http://localhost:8080
```

## 🔄 Fluxo de Desenvolvimento

1. **Criação de Feature**
   ```bash
   git checkout -b feature/nova-funcionalidade
   ```

2. **Desenvolvimento**
   - Implemente o código nos módulos apropriados
   - Adicione testes unitários
   - Atualize a documentação se necessário

3. **Teste**
   ```bash
   make test
   make lint
   ```

4. **Commit**
   ```bash
   git add .
   git commit -m "feat: adiciona nova funcionalidade"
   ```

5. **Push e PR**
   ```bash
   git push origin feature/nova-funcionalidade
   ```

## 🎨 Padrões de Código

### Estrutura de Pacotes
- Use nomes descritivos e em singular
- Mantenha coesão alta entre funcionalidades relacionadas
- Evite dependências cíclicas

### Nomenclatura
- **Variáveis e Funções**: camelCase
- **Constantes**: UPPER_SNAKE_CASE
- **Tipos**: PascalCase
- **Pacotes**: lowercase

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
    "status", "success")
```

## 📝 Convenções de Commit

Seguimos o padrão Conventional Commits:

- `feat:` nova funcionalidade
- `fix:` correção de bug
- `docs:` alterações na documentação
- `style:` formatação de código
- `refactor:` refatoração
- `test:` adição/alteração de testes
- `chore:` tarefas de manutenção

## 🚨 Debugging

### Logs
Os logs são estruturados e podem ser configurados via variáveis de ambiente:

```bash
export LOG_LEVEL=debug
export LOG_FORMAT=json
```

### Profiling
```bash
# CPU profiling
go tool pprof http://localhost:6060/debug/pprof/profile

# Memory profiling
go tool pprof http://localhost:6060/debug/pprof/heap
```

## 📚 Recursos Adicionais

- [Documentação da API](api.md)
- [Guia de Deployment](deployment.md)
- [Exemplos de Uso](../examples/)
- [Troubleshooting](troubleshooting.md)