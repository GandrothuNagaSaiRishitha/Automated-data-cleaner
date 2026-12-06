package main

type DatasetReport struct {
	FileName string         `json:"file_name"`
	Format   string         `json:"format"`
	RowCount int            `json:"row_count"`
	Columns  []ColumnReport `json:"columns"`
	Error    string         `json:"error,omitempty"`
}

type ColumnReport struct {
	Name         string   `json:"name"`
	InferredType string   `json:"inferred_type"` // "int", "float", "bool", "string", "mixed"
	MissingCount int      `json:"missing_count"`
	MissingPct   float64  `json:"missing_pct"`
	Samples      []string `json:"samples"` // Up to 3 non-empty sample values
}
