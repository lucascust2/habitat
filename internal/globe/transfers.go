package globe

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

var rioAliases = map[string]string{
	"FREGUESIA ILHA":            "FREGUESIA ILHA DO GOVERNADOR",
	"IMPERIAL DE SAO CRISTOVAO": "SAO CRISTOVAO",
	"BRAZ DE PINA":              "BRAS DE PINA",
}

// The Rio workbooks keep OOXML _xHHHH_ escapes, even for digits.
var escape = regexp.MustCompile(`_x([0-9A-Fa-f]{4})_`)

func unescape(v any) string {
	return escape.ReplaceAllStringFunc(tabular.Text(v), func(code string) string {
		n, err := strconv.ParseInt(code[2:6], 16, 32)
		if err != nil {
			return code
		}
		return string(rune(n))
	})
}

// decimal accepts both "1.119,50" and "1119.50".
func decimal(text string) (float64, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, nil
	}
	if strings.Contains(text, ",") {
		text = strings.ReplaceAll(strings.ReplaceAll(text, ".", ""), ",", ".")
	}
	return stats.Float(text)
}

type columns map[string]int

func header(row []string) columns {
	c := columns{}
	for i, name := range row {
		c[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))] = i
	}
	return c
}

func (c columns) need(names ...string) error {
	for _, name := range names {
		if _, ok := c[name]; !ok {
			return errors.New("missing column " + name)
		}
	}
	return nil
}

func (c columns) get(row []string, name string) string {
	if i, ok := c[name]; ok && i < len(row) {
		return strings.TrimSpace(row[i])
	}
	return ""
}

func delimited(open func() (io.ReadCloser, error), latin1 bool, required []string,
	parse func(columns, []string) (Transfer, bool, error), yield func(Transfer, error) bool) bool {
	f, err := open()
	if err != nil {
		yield(Transfer{}, err)
		return false
	}
	defer f.Close()
	var reader io.Reader = f
	if latin1 {
		data, err := io.ReadAll(f)
		if err != nil {
			yield(Transfer{}, err)
			return false
		}
		reader = strings.NewReader(tabular.Latin1(data))
	}
	var c columns
	for row, err := range tabular.CSV(reader, ';') {
		if err != nil {
			yield(Transfer{}, err)
			return false
		}
		if c == nil {
			c = header(row)
			if err := c.need(required...); err != nil {
				yield(Transfer{}, err)
				return false
			}
			continue
		}
		t, ok, err := parse(c, row)
		if err != nil {
			yield(Transfer{}, err)
			return false
		}
		if ok && !yield(t, nil) {
			return false
		}
	}
	return true
}

func file(path string) func() (io.ReadCloser, error) {
	return func() (io.ReadCloser, error) { return os.Open(path) }
}

func isoMonth(date string) (int, int, error) {
	if len(date) < 7 {
		return 0, 0, errors.New("bad date " + date)
	}
	year, err := strconv.Atoi(date[:4])
	if err != nil {
		return 0, 0, err
	}
	month, err := strconv.Atoi(date[5:7])
	return year, month, err
}

func rioRow(c columns, row []string) (Transfer, bool, error) {
	var none Transfer
	value, name := "vl_declarado", "bairro"
	if _, ok := c["valor_transacoes"]; ok {
		value, name = "valor_transacoes", "nm_bairro_norm"
	}
	kind := c.get(row, "ds_imovel_tipologia")
	if kind != "APARTAMENTO" && kind != "PROLETARIO APARTAMENTO" || c.get(row, "descricao") != "RESIDENCIAL" {
		return none, false, nil
	}
	if share, err := decimal(c.get(row, "parte_transferida")); err != nil || share != 100 {
		return none, false, err
	}
	var n [4]float64
	for i, column := range []string{"ano", "mes", value, "area"} {
		var err error
		if n[i], err = decimal(c.get(row, column)); err != nil {
			return none, false, err
		}
	}
	return Transfer{c.get(row, name), int(n[0]), int(n[1]), n[2], n[3], 0, 0}, true, nil
}

func rioTransfers(directory string) iter.Seq2[Transfer, error] {
	return func(yield func(Transfer, error) bool) {
		for _, name := range []string{"rio2011.xlsx", "rio2019.xlsx", "rio2025.xlsx"} {
			book, err := tabular.Open(filepath.Join(directory, name))
			if err != nil {
				yield(Transfer{}, err)
				return
			}
			var c columns
			for r, err := range book.Sheets[0].Rows() {
				if err != nil {
					yield(Transfer{}, err)
					return
				}
				row := make([]string, len(r))
				for i, v := range r {
					row[i] = unescape(v)
				}
				if c == nil {
					c = header(row)
					if err := c.need("ano", "mes", "area", "ds_imovel_tipologia", "descricao", "parte_transferida"); err != nil {
						yield(Transfer{}, err)
						return
					}
					continue
				}
				t, ok, err := rioRow(c, row)
				if err != nil {
					yield(Transfer{}, fmt.Errorf("%s: %w", name, err))
					return
				}
				if ok && !yield(t, nil) {
					return
				}
			}
			book.Close()
		}
	}
}

// Belo Horizonte renames headers between files, so columns are positional.
func beloRow(_ columns, row []string) (Transfer, bool, error) {
	var none Transfer
	if len(row) != 14 {
		return none, false, fmt.Errorf("changed ITBI columns: %d", len(row))
	}
	if row[8] != "AP" || row[9] != "RESIDENCIAL" {
		return none, false, nil
	}
	var n [3]float64
	for i, column := range []int{4, 5, 10} {
		var err error
		if n[i], err = decimal(row[column]); err != nil {
			return none, false, err
		}
	}
	date := row[13]
	if len(date) != 10 {
		return none, false, errors.New("bad payment date " + date)
	}
	year, month, err := isoMonth(date[6:] + "-" + date[3:5])
	return Transfer{row[1], year, month, n[2], n[0], 0, 0}, n[0] == n[1], err
}

func beloTransfers(directory string) iter.Seq2[Transfer, error] {
	return func(yield func(Transfer, error) bool) {
		for i := 3; i <= 33; i++ {
			path := filepath.Join(directory, fmt.Sprintf("bh%d.csv", i))
			if !delimited(file(path), false, nil, beloRow, yield) {
				return
			}
		}
	}
}

func recifeRow(c columns, row []string) (Transfer, bool, error) {
	var none Transfer
	if c.get(row, "tipo_imovel") != "Apartamento" || c.get(row, "tipo_ocupacao") != "RESIDENCIAL" {
		return none, false, nil
	}
	date := c.get(row, "data_transacao")
	if date == "" {
		date = c.get(row, "data_avaliacao")
	}
	year, month, err := isoMonth(date)
	if err != nil {
		return none, false, err
	}
	price, err := decimal(c.get(row, "valor_avaliacao"))
	if err != nil {
		return none, false, err
	}
	area, err := decimal(c.get(row, "area_construida"))
	return Transfer{c.get(row, "bairro"), year, month, price, area, 0, 0}, true, err
}

func recifeTransfers(directory string) iter.Seq2[Transfer, error] {
	return func(yield func(Transfer, error) bool) {
		for year := 2015; year <= lastYear; year++ {
			path := filepath.Join(directory, fmt.Sprintf("recife%d.csv", year))
			required := []string{"tipo_imovel", "tipo_ocupacao", "valor_avaliacao", "area_construida", "bairro"}
			if !delimited(file(path), false, required, recifeRow, yield) {
				return
			}
		}
	}
}

func portoRow(c columns, row []string) (Transfer, bool, error) {
	var none Transfer
	if c.get(row, "finalidade_construcao") != "APARTAMENTO" {
		return none, false, nil
	}
	if share, err := decimal(c.get(row, "perc_transmitido")); err != nil || share != 100 {
		return none, false, err
	}
	date := c.get(row, "data_pagamento")
	if date == "" {
		date = c.get(row, "data_estimativa")
	}
	year, month, err := isoMonth(date)
	if err != nil {
		return none, false, err
	}
	price, err := decimal(c.get(row, "base_de_calculo"))
	if err != nil {
		return none, false, err
	}
	area, err := decimal(c.get(row, "area_constr_total"))
	return Transfer{c.get(row, "bairro"), year, month, price, area, 0, 0}, true, err
}

func portoTransfers(directory string) iter.Seq2[Transfer, error] {
	return func(yield func(Transfer, error) bool) {
		for year := 20; year <= lastYear%100; year++ {
			path := filepath.Join(directory, fmt.Sprintf("poa%d", year))
			data, err := os.ReadFile(path)
			if err != nil {
				yield(Transfer{}, err)
				return
			}
			open := func() (io.ReadCloser, error) { return zipFirst(data) }
			required := []string{"finalidade_construcao", "base_de_calculo", "area_constr_total", "bairro", "data_estimativa"}
			if !delimited(open, false, required, portoRow, yield) {
				return
			}
		}
	}
}

type valuation struct {
	version  int
	transfer Transfer
}

// The publisher has no dwelling type: a residential share of a lot in a building
// of four or more floors stands for an apartment.
func fortalezaRow(c columns, row []string) (Transfer, bool, error) {
	var none Transfer
	if c.get(row, "tipo_uso_imovel") != "Residencial" {
		return none, false, nil
	}
	var n [5]float64
	for i, column := range []string{"fracao_ideal", "numero_pavimentos", "vl_base_calculo", "area_edificada", "exercicio"} {
		var err error
		if n[i], err = decimal(c.get(row, column)); err != nil {
			return none, false, err
		}
	}
	// Registration date, "dd/mm/yyyy hh:mm:ss"; the transaction date is mostly blank.
	date := c.get(row, "data_cadastramento_gi_imovel")
	if len(date) < 10 || n[0] <= 0 || n[0] >= 1 || n[1] < 4 {
		return none, false, nil
	}
	year, month, err := isoMonth(date[6:10] + "-" + date[3:5])
	return Transfer{c.get(row, "bairro"), year, month, n[2], n[3], 0, 0}, year == int(n[4]), err
}

func fortalezaTransfers(directory string) iter.Seq2[Transfer, error] {
	return func(yield func(Transfer, error) bool) {
		latest := map[string]valuation{}
		var order []string
		required := []string{"versao", "id_avaliacao", "inscricao_imovel", "tipo_uso_imovel", "vl_base_calculo"}
		ok := delimited(file(filepath.Join(directory, "fortaleza.csv")), true, required,
			func(c columns, row []string) (Transfer, bool, error) {
				t, keep, err := fortalezaRow(c, row)
				if err != nil || !keep {
					return t, false, err
				}
				version, err := strconv.Atoi(c.get(row, "versao"))
				key := c.get(row, "id_avaliacao") + "/" + c.get(row, "inscricao_imovel")
				old, seen := latest[key]
				if !seen {
					order = append(order, key)
				}
				if !seen || version > old.version {
					latest[key] = valuation{version, t}
				}
				return t, false, err
			}, yield)
		if !ok {
			return
		}
		for _, key := range order {
			if !yield(latest[key].transfer, nil) {
				return
			}
		}
	}
}
