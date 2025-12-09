#!/bin/bash

# Script de inicialização do projeto CharmAssist_RAG
# Este script configura o ambiente de desenvolvimento

set -e

echo "🚀 Inicializando projeto CharmAssist_RAG..."

# Verificar se Go está instalado
if ! command -v go &> /dev/null; then
    echo "❌ Go não está instalado. Por favor, instale Go 1.21+ primeiro."
    exit 1
fi

echo "✅ Go detectado: $(go version)"

# Inicializar módulo Go se não existir
if [ ! -f "go.mod" ]; then
    echo "📦 Inicializando módulo Go..."
    go mod init github.com/helton/charmassist_rag
else
    echo "📦 Módulo Go já existe"
fi

# Instalar dependências
echo "📥 Baixando dependências..."
go mod tidy
go mod download

# Verificar se as dependências foram instaladas
echo "🔍 Verificando dependências..."
go list -m all

# Criar diretório bin se não existir
mkdir -p bin

# Build inicial para verificar se tudo compila
echo "🔨 Fazendo build inicial..."
make build

echo "✅ Inicialização concluída com sucesso!"
echo ""
echo "📋 Comandos disponíveis:"
echo "  make build     - Construir o projeto"
echo "  make run       - Executar o projeto"
echo "  make test      - Executar testes"
echo "  make clean     - Limpar arquivos de build"
echo ""
echo "🎯 Para começar:"
echo "  ./bin/charmassist --help"