package tabular

import (
	"archive/zip"
	"bytes"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCSVKeepsQuotedLineEndings(t *testing.T) {
	var rows [][]string
	for row, err := range CSV(strings.NewReader("a,\"b\r\nc\",\"d\"\"e\"\r\n\r\nf,g h\"i,"), ',') {
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
	}
	want := [][]string{{"a", "b\r\nc", `d"e`}, nil, {"f", `g h"i`, ""}}
	if !slices.EqualFunc(rows, want, slices.Equal[[]string]) {
		t.Fatalf("got %q", rows)
	}
}

func TestWorkbookValueTypesAndGaps(t *testing.T) {
	var file bytes.Buffer
	archive := zip.NewWriter(&file)
	for name, text := range map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="r"><sheets><sheet name="JAN" r:id="a"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="a" Target="worksheets/s.xml"/></Relationships>`,
		"xl/sharedStrings.xml":       `<sst><si><r><t>Apar</t></r><r><t>tamento</t></r></si></sst>`,
		"xl/styles.xml":              `<styleSheet><cellXfs><xf numFmtId="0"/><xf numFmtId="14"/></cellXfs></styleSheet>`,
		"xl/worksheets/s.xml": `<worksheet><dimension ref="A1:E3"/><sheetData>
			<row r="1"><c r="A1" t="s"><v>0</v></c><c r="C1"><v>100</v></c><c r="D1"><v>2.5</v></c></row>
			<row r="3"><c r="B3" s="1"><v>45658</v></c></row></sheetData></worksheet>`,
	} {
		w, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(text))
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	book, err := Parse(bytes.NewReader(file.Bytes()), int64(file.Len()))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := book.Sheets[0].All()
	if err != nil {
		t.Fatal(err)
	}
	want := []Row{
		{"Apartamento", nil, int64(100), 2.5, nil},
		{nil, nil, nil, nil, nil},
		{nil, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), nil, nil, nil},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("got %#v", rows)
	}
}
