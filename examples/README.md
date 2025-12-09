# Exemplos de Uso - CharmAssist_RAG

Esta pasta contém exemplos práticos de como usar o CharmAssist_RAG para diferentes cenários de desenvolvimento TUI.

## 📁 Estrutura dos Exemplos

### Exemplo Básico
```go
// Demonstra o uso básico dos módulos principais
// - Inicialização do AST processor
// - Configuração do sistema de busca
// - Integração com Qdrant
```

### Exemplo Avançado com Telemetria
```go
// Mostra como usar o sistema de telemetria
// - Coleta de métricas personalizadas
// - Logging estruturado
// - Monitoring em tempo real
```

### Exemplo de Integração Bubble Tea
```go
// Demonstra integração com Bubble Tea
// - Criação de TUI interativa
// - Processamento de entrada do usuário
// - Visualização de resultados RAG
```

### Exemplo de Configuração
```yaml
# quickstart-config.yaml - Configuração rápida
qdrant:
  host: "localhost"
  port: 6333
  collection: "charm_docs"

search:
  top_k: 10
  threshold: 0.8

telemetry:
  enabled: true
  endpoint: "http://localhost:8080"
```

## 🚀 Como Usar os Exemplos

1. **Exemplo Básico**
   ```bash
   cd examples/basic
   go run main.go
   ```

2. **Exemplo com Telemetria**
   ```bash
   cd examples/advanced
   TELEMETRY_ENABLED=true go run main.go
   ```

3. **Exemplo TUI**
   ```bash
   cd examples/tui
   go run main.go
   ```

## ⚙️ Configuração

Copie o arquivo `quickstart-config.yaml` para o diretório principal e ajuste as configurações conforme necessário:

```bash
cp examples/quickstart-config.yaml configs/
```

## 📚 Recursos

- [Documentação de Desenvolvimento](../docs/development.md)
- [README Principal](../README.md)
- [Instruções do Agente](../docs/AGENT.md)

## 🔧 Personalização

Cada exemplo pode ser personalizado modificando:

- Parâmetros de busca
- Configurações do Qdrant
- Formatação de saída
- Integração com outros módulos

## 📝 Próximos Passos

Para criar seus próprios exemplos:

1. Clone a estrutura de um exemplo existente
2. Modifique a lógica de negócio conforme necessário
3. Adicione testes unitários
4. Atualize esta documentação