package service

import (
	"fmt"
	"os"

	"text-processor/internal/formatter"
	"text-processor/internal/parser"
	"text-processor/internal/transformer"
)

type Processor struct{}

func New() *Processor {
	return &Processor{}
}

func (p *Processor) Process(inputPath, outputPath string) error {
	raw, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("reading input file %q: %w", inputPath, err)
	}

	tokens := parser.Parse(string(raw))

	tokens = transformer.Apply(tokens)

	output := formatter.Format(tokens)

	if err := os.WriteFile(outputPath, []byte(output+"\n"), 0644); err != nil {
		return fmt.Errorf("writing output file %q: %w", outputPath, err)
	}

	return nil
}
