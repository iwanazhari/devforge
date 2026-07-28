package parser

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/devforge/devforge/internal/ir"
)

type Language string

const (
	LanguageGo       Language = "go"
	LanguageTypeScript Language = "typescript"
	LanguageJava      Language = "java"
)

type Parser interface {
	Language() Language
	CanParse(filePath string) bool
	Parse(ctx context.Context, filePath string) (*ir.IR, error)
}

type Registry struct {
	mu      sync.RWMutex
	parsers map[Language]Parser
}

func NewRegistry() *Registry {
	return &Registry{
		parsers: make(map[Language]Parser),
	}
}

func (r *Registry) Register(parser Parser) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.parsers[parser.Language()] = parser
}

func (r *Registry) GetParser(filePath string) (Parser, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ext := filepath.Ext(filePath)
	lang := r.detectLanguage(ext)
	if lang == "" {
		return nil, fmt.Errorf("no parser for extension %s", ext)
	}

	parser, exists := r.parsers[lang]
	if !exists {
		return nil, fmt.Errorf("no parser registered for language %s", lang)
	}
	return parser, nil
}

func (r *Registry) detectLanguage(ext string) Language {
	switch ext {
	case ".go":
		return LanguageGo
	case ".ts", ".tsx", ".js", ".jsx":
		return LanguageTypeScript
	case ".java":
		return LanguageJava
	default:
		return ""
	}
}

type GoParser struct{}

func NewGoParser() *GoParser {
	return &GoParser{}
}

func (p *GoParser) Language() Language {
	return LanguageGo
}

func (p *GoParser) CanParse(filePath string) bool {
	return strings.HasSuffix(filePath, ".go")
}

func (p *GoParser) Parse(ctx context.Context, filePath string) (*ir.IR, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	irGraph := ir.NewIR()

	node := ir.Node{
		ID:       ir.NodeID(filePath),
		Type:     ir.NodeTypeFile,
		Name:     filepath.Base(filePath),
		FilePath: filePath,
		Metadata: map[string]interface{}{
			"content": string(content),
		},
	}
	irGraph.AddNode(node)

	return irGraph, nil
}
