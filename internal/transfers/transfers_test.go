package transfers

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// workbook writes rows below a header preceded by blank metadata rows.
func workbook(t *testing.T, headerRow int, rows [][]any) string {
	t.Helper()
	var sheet strings.Builder
	sheet.WriteString("<worksheet><sheetData>")
	for i, row := range rows {
		fmt.Fprintf(&sheet, `<row r="%d">`, headerRow+i)
		for _, v := range row {
			switch x := v.(type) {
			case string:
				fmt.Fprintf(&sheet, `<c t="inlineStr"><is><t>%s</t></is></c>`, x)
			case time.Time:
				fmt.Fprintf(&sheet, `<c s="1"><v>%d</v></c>`, int(x.Sub(date(1899, 12, 30)).Hours()/24))
			default:
				fmt.Fprintf(&sheet, `<c><v>%v</v></c>`, x)
			}
		}
		sheet.WriteString("</row>")
	}
	sheet.WriteString("</sheetData></worksheet>")
	var file bytes.Buffer
	archive := zip.NewWriter(&file)
	for name, text := range map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="r"><sheets><sheet name="a" r:id="a"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="a" Target="worksheets/s.xml"/></Relationships>`,
		"xl/styles.xml":              `<styleSheet><cellXfs><xf numFmtId="0"/><xf numFmtId="14"/></cellXfs></styleSheet>`,
		"xl/worksheets/s.xml":        sheet.String(),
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
	path := filepath.Join(t.TempDir(), "sample.xlsx")
	if err := os.WriteFile(path, file.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

var header = []any{"BOROUGH", "BLOCK", "LOT", "BUILDING CLASS CATEGORY", "RESIDENTIAL\nUNITS",
	"COMMERCIAL\nUNITS", "SALE PRICE", "SALE DATE", "ADDRESS", "Conditionoftransfer_1"}

func TestRollingFileOverlapAndMissingMonth(t *testing.T) {
	rows := [][]any{header}
	days := []time.Time{date(2025, 12, 1)}
	for m := time.January; m <= time.October; m++ {
		days = append(days, date(2026, m, 1))
	}
	for _, day := range days {
		rows = append(rows, []any{3, 1, 2, "01 TEST", 1, 0, 200000, day, "", "A"})
	}
	got, _, err := rolling(workbook(t, 5, rows))
	if err != nil {
		t.Fatal(err)
	}
	var found []time.Time
	for _, e := range got {
		found = append(found, e.day)
	}
	if !slices.Equal(found, days[1:10]) {
		t.Fatal(found)
	}
	if _, _, err := rolling(workbook(t, 5, slices.Delete(rows, 2, 3))); err == nil {
		t.Fatal("accepted a file without January")
	}
}

func TestPriorWindowBoundariesAndDuplicateDates(t *testing.T) {
	day := date(2024, 1, 1)
	var events []event
	for _, gap := range []int{30, 31, 180, 181, 365, 366} {
		key := [3]int{gap}
		events = append(events, event{key, day, "new"}, event{key, day, "new"}, event{key, day.AddDate(0, 0, -gap), "old"})
	}
	quarters, changed := summarize(events)
	if quarters["2024 Q1"] != (Quarter{Total: 6, Short: 2, Year: 4}) || changed[2024] != 4 {
		t.Fatal(quarters["2024 Q1"], changed)
	}
}

func TestOnlyImmediatelyPreviousRecordCounts(t *testing.T) {
	var events []event
	for _, d := range []int{31, 1, 2} {
		events = append(events, event{[3]int{1}, date(2025, 1, d), ""})
	}
	quarters, _ := summarize(events)
	if quarters["2025 Q1"] != (Quarter{Total: 3}) {
		t.Fatal(quarters["2025 Q1"])
	}
}

func TestSkipBundledPartialUnpaidAndMissingRegistry(t *testing.T) {
	text := "\ufeffnumero_guia;data_pagamento;finalidade_construcao;perc_transmitido;" +
		"n_zona_reg_imoveis;n_matricula_reg_imoveis;logradouro;n_endereco;n_unidade\n"
	for _, r := range [][4]any{{1, "2025-01-01", 100, 1}, {1, "2025-01-01", 100, 2}, {2, "", 100, 3},
		{3, "2025-01-01", 50, 4}, {4, "2025-01-01", 100, ""}, {5, "2025-01-01", 100, 5}} {
		text += fmt.Sprintf("%v;%v;APARTAMENTO;%v;1;%v;;;\n", r[0], r[1], r[2], r[3])
	}
	got, err := portoAlegreEvents(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].key != [3]int{1, 5} {
		t.Fatalf("got %+v", got)
	}
}

func TestBrooklynStringBoroughAndNonmarketFilter(t *testing.T) {
	rows := [][]any{header}
	for i, amount := range []int{0, 9999, 10000} {
		rows = append(rows, []any{"3", 1, i + 1, "01 TEST", 1, 0, amount, date(2025, 1, 1), "", ""})
	}
	got, _, err := brooklyn(workbook(t, 7, rows), 7, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].key != [3]int{3, 1, 3} {
		t.Fatalf("got %+v", got)
	}
}
