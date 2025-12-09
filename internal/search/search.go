// Package search fornece interfaces e tipos para operações de busca semântica
// no sistema CharmAssist RAG.
package search

import (
	"context"
	"time"
)

// Query representa uma consulta de busca semântica
type Query struct {
	Text        string            `json:"text"`         // Texto da consulta
	Limit       int               `json:"limit"`        // Número máximo de resultados
	Threshold   float32           `json:"threshold"`    // Limiar de similaridade (0.0-1.0)
	Filters     map[string]string `json:"filters"`      // Filtros adicionais
	Language    string            `json:"language"`     // Linguagem de programação
	ContextSize int               `json:"context_size"` // Tamanho do contexto a retornar
}

// Result representa um resultado de busca
type Result struct {
	ID         string   `json:"id"`          // ID único do documento
	Content    string   `json:"content"`     // Conteúdo do documento
	Score      float32  `json:"score"`       // Pontuação de similaridade
	Metadata   Metadata `json:"metadata"`    // Metadados do documento
	Context    string   `json:"context"`     // Contexto adicional
	SourceFile string   `json:"source_file"` // Arquivo de origem
	LineNumber int      `json:"line_number"` // Número da linha
}

// Metadata contém metadados de um documento indexado
type Metadata struct {
	Language     string            `json:"language"`      // Linguagem de programação
	Library      string            `json:"library"`       // Biblioteca/framework
	Function     string            `json:"function"`      // Nome da função (se aplicável)
	Class        string            `json:"class"`         // Nome da classe (se aplicável)
	Type         string            `json:"type"`          // Tipo do elemento (function, class, interface, etc.)
	Tags         []string          `json:"tags"`          // Tags de categorização
	Dependencies []string          `json:"dependencies"`  // Dependências identificadas
	Complexity   int               `json:"complexity"`    // Complexidade ciclomática
	IndexedAt    time.Time         `json:"indexed_at"`    // Quando foi indexado
	CustomFields map[string]string `json:"custom_fields"` // Campos customizados
}

// SearchResponse representa a resposta completa de uma busca
type SearchResponse struct {
	Query    Query         `json:"query"`    // Consulta original
	Results  []Result      `json:"results"`  // Resultados encontrados
	Total    int           `json:"total"`    // Total de resultados
	Duration time.Duration `json:"duration"` // Tempo de execução
	Took     time.Duration `json:"took"`     // Tempo total
}

// Searcher define a interface para motores de busca
type Searcher interface {
	// Search realiza uma busca semântica
	Search(ctx context.Context, query Query) (*SearchResponse, error)

	// SearchByID busca um documento específico por ID
	SearchByID(ctx context.Context, id string) (*Result, error)

	// SearchSimilar encontra documentos similares a um dado documento
	SearchSimilar(ctx context.Context, id string, limit int) ([]Result, error)

	// Health verifica se o serviço de busca está saudável
	Health(ctx context.Context) error
}

// Indexer define a interface para indexação de documentos
type Indexer interface {
	// IndexDocument indexa um novo documento
	IndexDocument(ctx context.Context, doc *Document) error

	// UpdateDocument atualiza um documento existente
	UpdateDocument(ctx context.Context, id string, doc *Document) error

	// DeleteDocument remove um documento do índice
	DeleteDocument(ctx context.Context, id string) error

	// BatchIndex indexa múltiplos documentos em lote
	BatchIndex(ctx context.Context, docs []*Document) error

	// Flush força a sincronização dos índices
	Flush(ctx context.Context) error
}

// Document representa um documento a ser indexado
type Document struct {
	ID       string    `json:"id"`       // ID único
	Content  string    `json:"content"`  // Conteúdo do documento
	Metadata Metadata  `json:"metadata"` // Metadados
	Vector   []float32 `json:"vector"`   // Vetor de embedding (opcional)
}

// Config contém configurações para o serviço de busca
type Config struct {
	// Configurações de conexão
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`

	// Configurações de busca
	DefaultLimit     int     `json:"default_limit"`
	DefaultThreshold float32 `json:"default_threshold"`
	MaxLimit         int     `json:"max_limit"`

	// Configurações de indexação
	BatchSize        int           `json:"batch_size"`
	FlushInterval    time.Duration `json:"flush_interval"`
	ReindexOnStartup bool          `json:"reindex_on_startup"`
}

// Service combina as interfaces de busca e indexação
type Service interface {
	Searcher
	Indexer

	// Close fecha conexões e libera recursos
	Close() error
}

// ValidationError representa erros de validação
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// ValidateQuery valida uma consulta de busca
func ValidateQuery(query Query) error {
	if query.Text == "" {
		return ValidationError{Field: "text", Message: "texto da consulta não pode ser vazio"}
	}
	if query.Limit < 0 {
		return ValidationError{Field: "limit", Message: "limite deve ser não-negativo"}
	}
	if query.Threshold < 0.0 || query.Threshold > 1.0 {
		return ValidationError{Field: "threshold", Message: "limiar deve estar entre 0.0 e 1.0"}
	}
	return nil
}

// ValidateDocument valida um documento antes da indexação
func ValidateDocument(doc *Document) error {
	if doc.ID == "" {
		return ValidationError{Field: "id", Message: "ID do documento não pode ser vazio"}
	}
	if doc.Content == "" {
		return ValidationError{Field: "content", Message: "conteúdo do documento não pode ser vazio"}
	}
	return nil
}
