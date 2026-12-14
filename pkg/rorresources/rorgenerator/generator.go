// Package rorgenerator provides a generator for creating Go source files from templates.
// It is used to generate code framework, including resource definitions, patches, and other related files.
package rorgenerator

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path"
	"strings"
	"text/template"
)

type Generator struct {
}

func NewGenerator() *Generator {
	return &Generator{}
}

// TemplateFileOnce will only generate the file if it does not exist
// if the file exists it will print a message to the console
func (g Generator) TemplateFileOnce(filepath string, templatePath string, data any) {
	if g.FileExists(filepath) {
		fmt.Println("File exists: ", filepath)
		return
	}
	g.TemplateToFile(filepath, templatePath, data)
}

// FileExists checks if a path is a file and is not a directory.
func (g Generator) FileExists(filePath string) bool {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		slog.Error("Could not stat file", "path", filePath, "error", err)
		return false
	}
	return !fileInfo.IsDir()
}

// TemplateFile will generate the file regardless if it exists or not
func (g Generator) TemplateFile(filepath string, data any) {
	outfile := strings.TrimSuffix(filepath, path.Ext(filepath))
	g.TemplateToFile(outfile, filepath, data)
}

// TemplateToFile will generate a file from a template to a specific path
func (g Generator) TemplateToFile(filepath string, templatePath string, data any) {

	t, err := os.ReadFile(templatePath) // #nosec G304 - This is a generator and the files are under control

	if err != nil {
		slog.Error("Could not read template", "path", templatePath, "error", err)
		return
	}
	funcMap := template.FuncMap{
		"lower": strings.ToLower,
		"quote": func(s string) string { return fmt.Sprintf("\"%s\"", s) },
	}
	tmpl, err := template.New("Template").Funcs(funcMap).Parse(string(t))
	if err != nil {
		panic(err)
	}

	f, err := os.Create(filepath) // #nosec G304 - This is a generator and the files are under control

	if err != nil {
		panic(err)
	}
	defer func(f *os.File) {
		_ = f.Close()
	}(f)
	err = tmpl.Execute(f, data)
	if err != nil {
		fmt.Println(err)
	}

	fmtcmd := exec.Command("go", "fmt", filepath)
	_, err = fmtcmd.Output()
	if err != nil {
		_, _ = fmt.Println("go formater failed with err: ", err.Error())
		fmt.Println(err)
	}
	fmt.Println("Generated file: ", filepath)
}

// TouchFile will create a file if it does not exist
func (g Generator) TouchFile(filePath string) error {
	file, err := os.OpenFile(filePath, os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	return file.Close()
}

// WriteGoFile writes generated go source to a path and formats it.
func (g Generator) WriteGoFile(filePath string, source string) error {
	if err := os.WriteFile(filePath, []byte(source), 0600); err != nil { // #nosec G306 - generated source is not secret
		return fmt.Errorf("could not write %s: %w", filePath, err)
	}

	fmtcmd := exec.Command("go", "fmt", filePath)
	if out, err := fmtcmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go fmt failed on %s: %w: %s", filePath, err, out)
	}

	fmt.Println("Generated file: ", filePath)
	return nil
}
