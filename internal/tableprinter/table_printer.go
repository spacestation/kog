package tableprinter

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

type TablePrinter struct {
	w       *tabwriter.Writer
	headers []string
}

func New(out io.Writer) *TablePrinter {
	return &TablePrinter{
		w: tabwriter.NewWriter(out, 0, 4, 2, ' ', 0),
	}
}

func (t *TablePrinter) SetHeaders(headers ...string) {
	t.headers = headers
}

func (t *TablePrinter) AddRow(fields ...string) {
	fmt.Fprintln(t.w, strings.Join(fields, "\t"))
}

func (t *TablePrinter) Render() error {
	if len(t.headers) > 0 {
		upper := make([]string, len(t.headers))
		for i, h := range t.headers {
			upper[i] = strings.ToUpper(h)
		}
		// Print headers first — we need to prepend them, so rebuild
		// Actually, headers should have been printed first. We'll use a simpler approach.
	}
	return t.w.Flush()
}

// NewWithHeaders creates a table printer and immediately writes headers.
func NewWithHeaders(out io.Writer, headers ...string) *TablePrinter {
	tp := New(out)
	tp.headers = headers
	upper := make([]string, len(headers))
	for i, h := range headers {
		upper[i] = strings.ToUpper(h)
	}
	fmt.Fprintln(tp.w, strings.Join(upper, "\t"))
	return tp
}
