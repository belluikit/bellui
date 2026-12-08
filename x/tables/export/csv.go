// Package export provides data export functionality for the data grid.
package export

import (
	"encoding/csv"
	"fmt"
	"io"
	"reflect"
)

// Column describes a column to export.
type Column struct {
	Header      string
	Field       string
	ValueGetter func(rowData any) any
	Formatter   func(value any) string

	// Type declares the column's field type for typed exports.
	// Required by PXF for every column without a Formatter; the
	// untyped exporters (CSV, TSV, Excel, PDF) ignore it.
	Type FieldType
}

// DataAccess provides the data to export.
type DataAccess interface {
	RowCount() int
	RowData(displayRow int) any
}

// DelimitedOptions configures [CSVWithOptions] and [TSVWithOptions]. The
// zero value is what [CSV] and [TSV] use.
type DelimitedOptions struct {
	// KeepFormulas writes text cells exactly as they are. By default a text
	// cell starting with =, +, -, @, a tab or a carriage return gets a
	// leading ', so a spreadsheet app opening the file shows it as text
	// instead of running it as a formula (CSV injection). Set it only when
	// the file is read as data and never opened in a spreadsheet app.
	KeepFormulas bool
}

// CSV writes the grid data as CSV to the given writer. Text cells that a
// spreadsheet app would run as a formula are escaped; see
// [DelimitedOptions.KeepFormulas].
func CSV(w io.Writer, columns []Column, data DataAccess) error {
	return CSVWithOptions(w, columns, data, DelimitedOptions{})
}

// CSVWithOptions is [CSV] with options.
func CSVWithOptions(w io.Writer, columns []Column, data DataAccess, opts DelimitedOptions) error {
	return writeDelimited(w, ',', columns, data, opts)
}

// TSV writes tab-separated values, escaping text cells as [CSV] does.
func TSV(w io.Writer, columns []Column, data DataAccess) error {
	return TSVWithOptions(w, columns, data, DelimitedOptions{})
}

// TSVWithOptions is [TSV] with options.
func TSVWithOptions(w io.Writer, columns []Column, data DataAccess, opts DelimitedOptions) error {
	return writeDelimited(w, '\t', columns, data, opts)
}

func writeDelimited(w io.Writer, comma rune, columns []Column, data DataAccess, opts DelimitedOptions) error {
	cw := csv.NewWriter(w)
	cw.Comma = comma

	headers := make([]string, len(columns))
	for i, col := range columns {
		headers[i] = col.Header
	}
	if err := cw.Write(headers); err != nil {
		return err
	}

	row := make([]string, len(columns))
	for r := 0; r < data.RowCount(); r++ {
		rowData := data.RowData(r)
		if rowData == nil {
			continue
		}
		for c, col := range columns {
			value := cellValue(col, rowData)
			row[c] = formatCell(col, value)
			if !opts.KeepFormulas && isText(value) {
				row[c] = escapeFormula(row[c])
			}
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

// isText reports whether a raw cell value is text: a string, or a type
// whose underlying type is string. Numbers are never text, so a negative
// number still exports as -5.
func isText(v any) bool {
	return v != nil && reflect.TypeOf(v).Kind() == reflect.String
}

// escapeFormula prefixes s with ' when a spreadsheet app would read it as a
// formula, as OWASP's CSV injection guidance recommends.
func escapeFormula(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

func formatAny(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// cellValue extracts the raw cell value for a column from a row.
func cellValue(col Column, rowData any) any {
	if col.ValueGetter != nil {
		return col.ValueGetter(rowData)
	}
	if m, ok := rowData.(map[string]any); ok {
		return m[col.Field]
	}
	return nil
}

// cellString extracts and formats the cell value for a column.
func cellString(col Column, rowData any) string {
	return formatCell(col, cellValue(col, rowData))
}

// formatCell formats a raw cell value with the column's Formatter, if any.
func formatCell(col Column, value any) string {
	if col.Formatter != nil {
		return col.Formatter(value)
	}
	return formatAny(value)
}
