package globe

import (
	"io"
	"strings"
	"testing"
)

func parse(t *testing.T, text string, row func(columns, []string) (Transfer, bool, error)) []Transfer {
	t.Helper()
	var found []Transfer
	open := func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader(text)), nil }
	delimited(open, false, nil, row, func(transfer Transfer, err error) bool {
		if err != nil {
			t.Fatal(err)
		}
		found = append(found, transfer)
		return true
	})
	return found
}

func one(t *testing.T, found []Transfer, want Transfer) {
	t.Helper()
	if len(found) != 1 || found[0] != want {
		t.Fatalf("got %+v, want %+v", found, want)
	}
}

func TestRioRows(t *testing.T) {
	const tail = ";ano;mes;ds_imovel_tipologia;parte_transferida;area\n"
	recent := "bairro;descricao;vl_declarado" + tail +
		"ICARAI;RESIDENCIAL;300000;2025;3;APARTAMENTO;100;60\n" +
		"ICARAI;RESIDENCIAL;300000;2025;3;APARTAMENTO;50;60\n" +
		"ICARAI;NAO RESIDENCIAL;300000;2025;3;SALA;100;60\n"
	one(t, parse(t, recent, rioRow), Transfer{"ICARAI", 2025, 3, 300000, 60, 0, 0})
	older := "nm_bairro_norm;DESCRICAO;valor_transacoes" + tail + "LAPA;RESIDENCIAL;150337.5;2011;1;APARTAMENTO;100;41\n"
	one(t, parse(t, older, rioRow), Transfer{"LAPA", 2011, 1, 150337.5, 41, 0, 0})
	if got := unescape("_x0032_025"); got != "2025" {
		t.Fatal(got)
	}
}

func TestBeloHorizonteRows(t *testing.T) {
	const row = "Endereco;Bairro;a;b;c;d;e;f;g;h;i;j;k;l\n" +
		"x;CENTRO;1960;1.030,00;126,99;126,99;P2;0,007;AP;RESIDENCIAL;85.000,00;90.000,00;ZA;02/03/2008\n" +
		"x;CENTRO;1960;1.030,00;20,00;126,99;P2;0,007;AP;RESIDENCIAL;85.000,00;90.000,00;ZA;02/03/2008\n"
	one(t, parse(t, row, beloRow), Transfer{"CENTRO", 2008, 3, 85000, 126.99, 0, 0})
}

func TestRecifeUsesAppraisalInEveryLayout(t *testing.T) {
	old := "tipo_imovel;tipo_ocupacao;valor_avaliacao;area_construida;bairro;data_transacao\n" +
		"Apartamento;RESIDENCIAL;460000.00;118,55;Encruzilhada;2015-01-22\n"
	one(t, parse(t, old, recifeRow), Transfer{"Encruzilhada", 2015, 1, 460000, 118.55, 0, 0})
	current := "tipo_imovel;tipo_ocupacao;valor_avaliacao;area_construida;bairro;data_avaliacao;Valor_declarado\n" +
		"Apartamento;RESIDENCIAL;444316,40;118,64;Encruzilhada;2026-08-11;100000.00\n"
	one(t, parse(t, current, recifeRow), Transfer{"Encruzilhada", 2026, 8, 444316.4, 118.64, 0, 0})
}

func TestPortoAlegreRows(t *testing.T) {
	text := "finalidade_construcao;perc_transmitido;data_pagamento;data_estimativa;base_de_calculo;area_constr_total;bairro\n" +
		"APARTAMENTO;100.0000;;2020-05-04;621000.00;106.91;RIO BRANCO\n" +
		"APARTAMENTO;33.3333;;2020-05-04;621000.00;106.91;RIO BRANCO\n"
	one(t, parse(t, text, portoRow), Transfer{"RIO BRANCO", 2020, 5, 621000, 106.91, 0, 0})
}

func TestFortalezaApartmentProxy(t *testing.T) {
	text := "tipo_uso_imovel;fracao_ideal;numero_pavimentos;vl_base_calculo;area_edificada;exercicio;data_cadastramento_gi_imovel;bairro\n" +
		"Residencial;0,0151;24;781970,69;215,55;2016;26/04/2016 16:03:16;ALDEOTA\n" +
		"Residencial;1;2;781970,69;215,55;2016;26/04/2016 16:03:16;ALDEOTA\n"
	one(t, parse(t, text, fortalezaRow), Transfer{"ALDEOTA", 2016, 4, 781970.69, 215.55, 0, 0})
}

func TestEligibilityAndPlaceNames(t *testing.T) {
	if !Eligible([]int{2016, 2026}) || Eligible([]int{2020, 2026}) || Eligible([]int{2016}) {
		t.Fatal("ten-year rule")
	}
	if PlaceKey("Freguesia (Jacarepaguá)") != PlaceKey("FREGUESIA JACAREPAGUA") {
		t.Fatal("names differ")
	}
	if _, ok := (Transfer{"x", 2020, 9, 300000, 60, 0, 0}).rate(); ok {
		t.Fatal("September is outside the window")
	}
}
