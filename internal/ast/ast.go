// Package ast fornece funcionalidades de parsing e análise de código fonte Go
// usando Abstract Syntax Tree para extração de informações estruturais.
package ast

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// Parser representa um parser de código Go
type Parser struct {
	fset *token.FileSet
}

// ParsedFile contém informações de um arquivo Go parseado
type ParsedFile struct {
	FileName   string
	Package    string
	Imports    []ImportInfo
	Functions  []FunctionInfo
	Types      []TypeInfo
	Interfaces []InterfaceInfo
	Structs    []StructInfo
	Constants  []ConstantInfo
	Variables  []VariableInfo
	Comments   []string
}

// ImportInfo contém informações sobre uma importação
type ImportInfo struct {
	Name string // alias da importação
	Path string // caminho da importação
}

// FunctionInfo contém informações sobre uma função
type FunctionInfo struct {
	Name       string
	Receiver   string // receiver para métodos
	Parameters []ParameterInfo
	Returns    []ParameterInfo
	Body       string
	Comments   []string
	LineStart  int
	LineEnd    int
}

// ParameterInfo contém informações sobre um parâmetro
type ParameterInfo struct {
	Name string
	Type string
}

// TypeInfo contém informações sobre uma declaração de tipo
type TypeInfo struct {
	Name      string
	Type      string
	Comments  []string
	LineStart int
	LineEnd   int
}

// InterfaceInfo contém informações sobre uma interface
type InterfaceInfo struct {
	Name      string
	Methods   []MethodInfo
	Comments  []string
	LineStart int
	LineEnd   int
}

// MethodInfo contém informações sobre um método de interface
type MethodInfo struct {
	Name       string
	Parameters []ParameterInfo
	Returns    []ParameterInfo
}

// StructInfo contém informações sobre uma struct
type StructInfo struct {
	Name      string
	Fields    []FieldInfo
	Methods   []FunctionInfo
	Comments  []string
	LineStart int
	LineEnd   int
}

// FieldInfo contém informações sobre um campo de struct
type FieldInfo struct {
	Name     string
	Type     string
	Tag      string
	Comments []string
}

// ConstantInfo contém informações sobre uma constante
type ConstantInfo struct {
	Name      string
	Type      string
	Value     string
	Comments  []string
	LineStart int
	LineEnd   int
}

// VariableInfo contém informações sobre uma variável
type VariableInfo struct {
	Name      string
	Type      string
	Value     string
	Comments  []string
	LineStart int
	LineEnd   int
}

// Config contém configurações para o parser
type Config struct {
	IncludeComments bool     // incluir comentários na análise
	IncludeTests    bool     // incluir arquivos de teste
	ExcludePatterns []string // padrões de arquivos para excluir
	MaxFileSize     int64    // tamanho máximo de arquivo em bytes
}

// NewParser cria uma nova instância do parser
func NewParser() *Parser {
	return &Parser{
		fset: token.NewFileSet(),
	}
}

// ParseFile faz o parsing de um arquivo Go
func (p *Parser) ParseFile(ctx context.Context, filePath string, config Config) (*ParsedFile, error) {
	// Verificar tamanho do arquivo
	if config.MaxFileSize > 0 {
		if info, err := os.Stat(filePath); err != nil {
			return nil, err
		} else if info.Size() > config.MaxFileSize {
			return nil, fmt.Errorf("arquivo muito grande: %d bytes", info.Size())
		}
	}

	// Verificar se deve excluir o arquivo
	if p.shouldExclude(filePath, config.ExcludePatterns) {
		return nil, fmt.Errorf("arquivo excluído por padrão")
	}

	// Parse do arquivo
	src, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	file, err := parser.ParseFile(p.fset, filePath, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	parsed := &ParsedFile{
		FileName: filepath.Base(filePath),
		Package:  file.Name.Name,
	}

	// Extrair informações
	parsed.Imports = p.extractImports(file)
	parsed.Functions = p.extractFunctions(file, config)
	parsed.Types = p.extractTypes(file, config)
	parsed.Interfaces = p.extractInterfaces(file, config)
	parsed.Structs = p.extractStructs(file, config)
	parsed.Constants = p.extractConstants(file, config)
	parsed.Variables = p.extractVariables(file, config)

	if config.IncludeComments {
		parsed.Comments = p.extractComments(file)
	}

	return parsed, nil
}

// ParseDirectory faz o parsing de todos os arquivos Go em um diretório
func (p *Parser) ParseDirectory(ctx context.Context, dirPath string, config Config) ([]*ParsedFile, error) {
	var files []*ParsedFile

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Só processar arquivos .go
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		// Pular arquivos de teste se não configurado
		if !config.IncludeTests && strings.HasSuffix(path, "_test.go") {
			return nil
		}

		parsed, err := p.ParseFile(ctx, path, config)
		if err != nil {
			// Log do erro mas continua
			fmt.Printf("Erro ao parsear %s: %v\n", path, err)
			return nil
		}

		files = append(files, parsed)
		return nil
	})

	return files, err
}

// shouldExclude verifica se um arquivo deve ser excluído
func (p *Parser) shouldExclude(filePath string, patterns []string) bool {
	for _, pattern := range patterns {
		if matched, _ := filepath.Match(pattern, filepath.Base(filePath)); matched {
			return true
		}
	}
	return false
}

// extractImports extrai informações de importações
func (p *Parser) extractImports(file *ast.File) []ImportInfo {
	var imports []ImportInfo
	for _, imp := range file.Imports {
		info := ImportInfo{
			Path: strings.Trim(imp.Path.Value, `"`),
		}
		if imp.Name != nil {
			info.Name = imp.Name.Name
		}
		imports = append(imports, info)
	}
	return imports
}

// extractFunctions extrai informações de funções (TODO: implementar)
func (p *Parser) extractFunctions(file *ast.File, config Config) []FunctionInfo {
	// TODO: Implementar extração de funções
	return []FunctionInfo{}
}

// extractTypes extrai informações de tipos (TODO: implementar)
func (p *Parser) extractTypes(file *ast.File, config Config) []TypeInfo {
	// TODO: Implementar extração de tipos
	return []TypeInfo{}
}

// extractInterfaces extrai informações de interfaces (TODO: implementar)
func (p *Parser) extractInterfaces(file *ast.File, config Config) []InterfaceInfo {
	// TODO: Implementar extração de interfaces
	return []InterfaceInfo{}
}

// extractStructs extrai informações de structs (TODO: implementar)
func (p *Parser) extractStructs(file *ast.File, config Config) []StructInfo {
	// TODO: Implementar extração de structs
	return []StructInfo{}
}

// extractConstants extrai informações de constantes (TODO: implementar)
func (p *Parser) extractConstants(file *ast.File, config Config) []ConstantInfo {
	// TODO: Implementar extração de constantes
	return []ConstantInfo{}
}

// extractVariables extrai informações de variáveis (TODO: implementar)
func (p *Parser) extractVariables(file *ast.File, config Config) []VariableInfo {
	// TODO: Implementar extração de variáveis
	return []VariableInfo{}
}

// extractComments extrai comentários do arquivo
func (p *Parser) extractComments(file *ast.File) []string {
	var comments []string
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			comments = append(comments, c.Text)
		}
	}
	return comments
}
