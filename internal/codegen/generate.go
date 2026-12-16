package codegen

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/ahfuzhang/BaoHuLu/internal/protofile"
)

type Result struct {
	*WriteResult
	Warnings []string
}

func Generate(options Options, resources fs.FS) (*Result, error) {
	if options.Version == "" {
		options.Version = "dev"
	}
	if options.Source == "" || options.TemplateDir == "" || options.OutputDir == "" {
		return nil, fmt.Errorf("-src, -template.dir and -out are required")
	}
	input, err := os.Open(options.Source)
	if err != nil {
		return nil, fmt.Errorf("open source: %w", err)
	}
	document, parseErr := protofile.Parse(input, options.Source)
	closeErr := input.Close()
	if parseErr != nil {
		return nil, parseErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if resources == nil {
		return nil, fmt.Errorf("template resources are required")
	}
	bundle, err := LoadBundle(resources, options.TemplateDir)
	if err != nil {
		return nil, err
	}
	outputs, err := bundle.Plan(document, options)
	if err != nil {
		return nil, err
	}
	outputs, err = bundle.Render(outputs)
	if err != nil {
		return nil, err
	}
	written, err := Write(options.OutputDir, outputs)
	if err != nil {
		return nil, err
	}
	result := &Result{WriteResult: written, Warnings: append([]string(nil), document.Warnings...)}
	for _, name := range written.Preserved {
		result.Warnings = append(result.Warnings, fmt.Sprintf("preserved create-only file %s; update project dependencies manually when enabling features", name))
	}
	return result, nil
}
