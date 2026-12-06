package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	filePath := flag.String("file", "", "Path to the dataset file (.csv, .json, .sqlite, .db)") //returns the pointer to the address of path
	tableName := flag.String("table", "", "Table name (optional, for SQLite files)")
	flag.Parse()

	if *filePath == "" {
		outputAndExit(DatasetReport{Error: "missing required --file flag"}, 1)
	}

	ext := strings.ToLower(filepath.Ext(*filePath))
	report := DatasetReport{
		FileName: filepath.Base(*filePath),
		Format:   strings.TrimPrefix(ext, "."),
	}

	var err error
	switch ext {
	case ".csv":
		report.RowCount, report.Columns, err = profileCSV(*filePath)
	case ".json":
		report.RowCount, report.Columns, err = profileJSON(*filePath)
	case ".sqlite", ".db":
		report.RowCount, report.Columns, err = profileSQLite(*filePath, *tableName)
	default:
		err = fmt.Errorf("unsupported file extension: %s", ext)
	}

	if err != nil {
		report.Error = err.Error()
		outputAndExit(report, 1)
	}

	outputAndExit(report, 0)
}

// outputs file's meta data for the agent to call it and decipher.
func outputAndExit(report DatasetReport, code int) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(report)
	os.Exit(code)
}
