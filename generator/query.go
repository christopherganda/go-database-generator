package generator

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/christopherganda/go-database-generator/config"
	"github.com/fatih/color"
)

type QueryGenerator struct {
	OutputPath   string
	Schema       string
	TableQueries map[string][]string // list of queries name per table
	QueryList    map[string]string   // list of all queries on all tables
}

func NewQueryGenerator(path string, schema string) *QueryGenerator {
	return &QueryGenerator{
		OutputPath:   path,
		Schema:       schema,
		TableQueries: make(map[string][]string),
		QueryList:    make(map[string]string),
	}
}

func (gen *QueryGenerator) Generate(functions []*config.Function) error {
	if err := os.MkdirAll(gen.OutputPath, 0755); err != nil {
		return err
	}
	return gen.updateQueriesFromFunction(functions)
}

func (gen *QueryGenerator) updateQueriesFromFunction(functions []*config.Function) error {
	currentTable := ""
	for _, f := range functions {
		tableName := strings.TrimPrefix(f.TableName, gen.Schema+".")
		queryName := fmt.Sprintf("-- name: %s %s", f.Name, f.SqlcType)
		queryExp := f.Query + ";"

		// check if it's a new table
		if currentTable != tableName {
			// check if previous table need to be saved
			if currentTable != "" {
				if err := gen.saveQueriesToFile(currentTable); err != nil {
					return err
				}
			}
			fmt.Printf("\n🚀 Generating file for table: %s\n", f.TableName)
			currentTable = tableName
			if err := gen.loadQueriesFromFile(filepath.Join(gen.OutputPath, tableName+".sql")); err != nil {
				return err
			}
		}

		// check if it's a new query
		if gen.QueryList[queryName] == "" {
			gen.TableQueries[tableName] = append(gen.TableQueries[tableName], queryName)
		}
		gen.QueryList[queryName] = queryExp
	}

	if currentTable != "" {
		return gen.saveQueriesToFile(currentTable)
	}
	return nil
}

func (gen *QueryGenerator) saveQueriesToFile(tableName string) error {
	fileName := filepath.Join(gen.OutputPath, tableName+".sql")
	output := bytes.Buffer{}
	first := true

	for _, t := range gen.TableQueries[tableName] {
		if gen.QueryList[t] == "" {
			continue
		}
		if first {
			first = false
		} else {
			output.WriteRune('\n')
		}

		output.WriteString(t)
		output.WriteRune('\n')
		output.WriteString(strings.Trim(gen.QueryList[t], "\n"))
		output.WriteRune('\n')
	}
	if err := os.WriteFile(fileName, output.Bytes(), 0644); err != nil {
		return err
	}
	fmt.Printf(color.GreenString("Succeed generate query, target file: %s\n"), color.HiBlueString(fileName))
	return nil
}

func (gen *QueryGenerator) loadQueriesFromFile(filePath string) error {
	input, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	fmt.Printf("🚀 File already exists, loading queries from file\n")
	tableName := strings.TrimSuffix(filepath.Base(filePath), ".sql")

	scanner := bufio.NewScanner(bytes.NewReader(input))
	var line []byte
	var currentQuery string
	commentPrefix := []byte("--")

	for scanner.Scan() {
		line = scanner.Bytes()
		if bytes.HasPrefix(line, commentPrefix) {
			if currentQuery != "" {
				gen.TableQueries[tableName] = append(gen.TableQueries[tableName], currentQuery)
			}
			currentQuery = string(line)
		} else if len(line) > 0 {
			gen.QueryList[currentQuery] += string(line) + "\n"
		}
	}

	if currentQuery != "" {
		gen.TableQueries[tableName] = append(gen.TableQueries[tableName], currentQuery)
	}

	return nil
}
