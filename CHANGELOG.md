# Changelog

Todas as mudanças notáveis neste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.0.0/),
e este projeto adere ao [Versionamento Semântico](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-12-09

### Adicionado
- Sistema RAG completo para o ecossistema Charmbracelet
- Módulo AST para processamento de árvores sintáticas
- Módulo de busca e recuperação de informações
- Integração com banco de vetores Qdrant
- Sistema de telemetria e monitoramento
- Estrutura modular bem organizada
- Documentação completa para desenvolvedores
- Exemplos de uso práticos
- Makefile com comandos de desenvolvimento
- Arquivos de configuração (.gitignore, .dockerignore)
- README.md principal com informações essenciais

### Arquitetura
- **cmd/charmassist/**: Ponto de entrada principal
- **internal/ast/**: Processamento de AST
- **internal/search/**: Funcionalidades de busca
- **internal/qdrant/**: Integração com Qdrant
- **internal/telemetry/**: Sistema de telemetria
- **docs/**: Documentação completa
- **examples/**: Exemplos de uso
- **configs/**: Arquivos de configuração

### Comandos de Desenvolvimento
- `make build`: Compilar o projeto
- `make test`: Executar testes
- `make lint`: Verificação de código
- `make dev`: Modo desenvolvimento
- `make docker-build`: Build Docker
- E muitos outros...

## [0.1.0] - 2025-12-08

### Adicionado
- Estrutura inicial do projeto
- Configuração básica do módulo Go
- Scripts de inicialização