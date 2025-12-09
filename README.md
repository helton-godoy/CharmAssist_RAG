# CharmAssist_RAG

Sistema de Recuperação Aumentada por Geração (RAG) desenvolvido em Go, focado no ecossistema Charmbracelet para criação de aplicações TUI (Terminal User Interface) de alta qualidade.

## 🚀 Visão Geral

O CharmAssist_RAG foi projetado para alimentar agentes de IA com poucos recursos, permitindo que eles escrevam código TUI perfeito usando as bibliotecas do ecossistema Charmbracelet, como Bubble Tea e Lip Gloss.

## 📋 Características

- **Otimizado para TUI**: Especializado no ecossistema Charmbracelet
- **RAG Eficiente**: Sistema de recuperação aumentada por geração
- **Leve e Performático**: Ideal para agentes com recursos limitados
- **Arquitetura Moderna**: Construído com as melhores práticas de Go

## 🏗️ Estrutura do Projeto

```
CharmAssist_RAG/
├── cmd/                    # Aplicações principais
│   └── charmassist/        # Ponto de entrada da aplicação
├── internal/               # Código privado da aplicação
│   ├── ast/               # Processamento de AST
│   ├── qdrant/            # Integração com Qdrant
│   ├── search/            # Funcionalidades de busca
│   └── telemetry/         # Sistema de telemetria
├── configs/               # Arquivos de configuração
├── docs/                  # Documentação
├── examples/              # Exemplos de uso
├── scripts/               # Scripts utilitários
├── go.mod                 # Módulo Go
├── Makefile              # Build e tarefas
└── README.md             # Este arquivo
```

## 🛠️ Instalação

### Pré-requisitos

- Go 1.21 ou superior
- Make (opcional, para usar os comandos predefinidos)

### Compilação

```bash
# Clone o repositório
git clone https://github.com/seu-usuario/CharmAssist_RAG.git
cd CharmAssist_RAG

# Compile o projeto
make build

# Ou manualmente
go build -o charmassist ./cmd/charmassist
```

## 📖 Documentação

- [Documentação de Desenvolvimento](docs/development.md)
- [Guia de Contribuição](docs/contributing.md)
- [Instruções do Agente](docs/AGENT.md)
- [Exemplos](examples/)

## 🚦 Como Usar

```bash
# Execute a aplicação
./charmassist

# Ou use o Make
make run
```

## 🤝 Contribuição

Para contribuir com o projeto, consulte nossa [Guia de Contribuição](docs/contributing.md).

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo LICENSE para mais detalhes.

## 🔗 Links Úteis

- [Ecossistema Charmbracelet](https://charm.sh/)
- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss)

## 📞 Suporte

Para suporte e perguntas, abra uma issue no repositório GitHub.