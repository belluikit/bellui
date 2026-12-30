//go:build !notable

package main

import (
	"strconv"
	"time"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/x/tables"
)

var grid *tables.DataGrid

func newTable() core.CanvasObject {
	column := func(name string, width float32, value func(*quote) any, format func(any) string) *tables.ColumnDef {
		return &tables.ColumnDef{
			Field: name, HeaderName: name, Width: width,
			ValueGetter:    func(row any) any { return value(row.(*quote)) },
			ValueFormatter: format,
		}
	}
	price := func(v any) string { return strconv.FormatFloat(v.(float64), 'f', 2, 64) }
	clock := func(v any) string { return v.(time.Time).Format("15:04:05.0") }
	grid = tables.NewDataGrid([]*tables.ColumnDef{
		column("Symbol", 80, func(q *quote) any { return q.symbol }, nil),
		column("Bid", 75, func(q *quote) any { return q.bid }, price),
		column("Ask", 75, func(q *quote) any { return q.ask }, price),
		column("Last", 75, func(q *quote) any { return q.last }, price),
		column("Chg %", 75, func(q *quote) any { return q.percent }, price),
		column("Volume", 80, func(q *quote) any { return q.volume }, nil),
		column("Time", 90, func(q *quote) any { return q.at }, clock),
	}, func() int { return symbolCount }, func(i int) any { return quotes[i] })
	return grid
}

func refreshTable() { grid.RefreshData() }
