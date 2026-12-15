package main

import (
	"strings"
	"testing"
)

func TestSituacaoLimites(t *testing.T) {
	casos := []struct {
		status string
		dias   int
		quer   string
	}{
		{"", -1, "vencido"}, {"", 0, "vence em breve"}, {"", 30, "vence em breve"},
		{"", 31, "vigente"}, {"encerrado", 200, "encerrado"}, {"rescindido", -5, "encerrado"},
	}
	for _, c := range casos {
		if got := Situacao(c.status, c.dias); got != c.quer {
			t.Errorf("Situacao(%q,%d)=%q; esperado %q", c.status, c.dias, got, c.quer)
		}
	}
}

func TestDataLimiteAviso(t *testing.T) {
	limite, err := DataLimiteAviso("2027-01-09", 30)
	if err != nil || limite != "2026-12-10" {
		t.Fatalf("DataLimiteAviso=%q,%v; esperado 2026-12-10", limite, err)
	}
	if _, err := DataLimiteAviso("09/01/2027", 30); err == nil {
		t.Fatal("data fora do formato deveria dar erro")
	}
}

func TestAnalisarDemo(t *testing.T) {
	r, err := Analisar(CarteiraDemo(), DataDemo)
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 5 || r.Vigentes != 2 || r.VencemEmBreve != 2 || r.Vencidos != 1 || r.Encerrados != 0 {
		t.Fatalf("contagens inesperadas: %+v", r)
	}
	if r.ValorMensalAtivo != 21040 || r.ValorAnualAtivo != 252480 {
		t.Fatalf("valores ativos: %v / %v; esperado 21040 / 252480", r.ValorMensalAtivo, r.ValorAnualAtivo)
	}
	if r.ClausulasRegistradas != 10 || r.SemClausulas != 0 {
		t.Fatalf("cláusulas: %d registradas, %d sem; esperado 10/0", r.ClausulasRegistradas, r.SemClausulas)
	}
	// ordenado por vencimento: o vencido de novembro vem primeiro
	if r.Contratos[0].Titulo != "Distribuição regional" || r.Contratos[0].DiasParaVencer != -15 {
		t.Fatalf("primeiro contrato: %+v", r.Contratos[0])
	}
	if r.ProximoVencimento == nil || r.ProximoVencimento.Titulo != "Suporte de TI" || r.ProximoVencimento.DiasParaVencer != 5 {
		t.Fatalf("próximo vencimento: %+v", r.ProximoVencimento)
	}
	// embalagens: renovação automática com aviso até 2026-12-10, já passado na referência
	var embalagens *ResumoContrato
	for i := range r.Contratos {
		if r.Contratos[i].ID == "CT-2026-014" {
			embalagens = &r.Contratos[i]
		}
	}
	if embalagens == nil || embalagens.DataLimiteAviso != "2026-12-10" ||
		!strings.HasPrefix(embalagens.Aviso, "prazo de aviso") {
		t.Fatalf("aviso das embalagens: %+v", embalagens)
	}
	if len(r.Alertas) != 5 { // 1 vencido + 2 em breve + 2 avisos passados
		t.Fatalf("alertas=%v; esperado 5", r.Alertas)
	}
}

func TestAnalisarValidacao(t *testing.T) {
	base := Contrato{Titulo: "X", Contraparte: "Y", Inicio: "2026-01-01", Vencimento: "2027-01-01"}
	ruins := []Carteira{
		{Contratos: []Contrato{{Contraparte: "Y", Inicio: "2026-01-01", Vencimento: "2027-01-01"}}},
		{Contratos: []Contrato{{Titulo: "X", Inicio: "2026-01-01", Vencimento: "2027-01-01"}}},
		{Contratos: []Contrato{{Titulo: "X", Contraparte: "Y", Inicio: "2027-01-01", Vencimento: "2026-01-01"}}},
		{Contratos: []Contrato{{Titulo: "X", Contraparte: "Y", Inicio: "2026-01-01", Vencimento: "2027-01-01", ValorMensal: -1}}},
		{Contratos: []Contrato{{Titulo: "X", Contraparte: "Y", Inicio: "2026-01-01", Vencimento: "2027-01-01", AvisoPrevioDias: -3}}},
		{Contratos: []Contrato{func() Contrato { c := base; c.ID = "A"; return c }(),
			func() Contrato { c := base; c.ID = "A"; return c }()}},
		{Contratos: []Contrato{func() Contrato { c := base; c.Clausulas = []Clausula{{Resumo: "sem título"}}; return c }()}},
	}
	for i, carteira := range ruins {
		if _, err := Analisar(carteira, DataDemo); err == nil {
			t.Errorf("caso %d deveria dar erro de validação", i)
		}
	}
	if _, err := Analisar(CarteiraDemo(), "15/12/2026"); err == nil {
		t.Fatal("referência inválida deveria dar erro")
	}
}

func TestEncerradoESemClausulas(t *testing.T) {
	carteira := Carteira{Contratos: []Contrato{
		{Titulo: "Antigo", Contraparte: "Z", Inicio: "2024-01-01", Vencimento: "2025-01-01",
			ValorMensal: 900, Status: "encerrado"},
		{Titulo: "Novo sem cláusula", Contraparte: "W", Inicio: "2026-01-01", Vencimento: "2027-06-01",
			ValorMensal: 100},
	}}
	r, err := Analisar(carteira, DataDemo)
	if err != nil {
		t.Fatal(err)
	}
	if r.Encerrados != 1 || r.ValorMensalAtivo != 100 || r.SemClausulas != 1 {
		t.Fatalf("resumo inesperado: %+v", r)
	}
	ultimo := r.Alertas[len(r.Alertas)-1]
	if !strings.Contains(ultimo, "sem nenhuma cláusula") {
		t.Fatalf("alerta de cláusula ausente: %v", r.Alertas)
	}
}

func TestFormatarReais(t *testing.T) {
	casos := map[float64]string{
		0: "R$ 0,00", 1800: "R$ 1.800,00", 21040: "R$ 21.040,00",
		1234567.89: "R$ 1.234.567,89", 99.9: "R$ 99,90",
	}
	for v, quer := range casos {
		if got := FormatarReais(v); got != quer {
			t.Errorf("FormatarReais(%v)=%q; esperado %q", v, got, quer)
		}
	}
}

func TestDemoDeterministicaERessalva(t *testing.T) {
	a, b := RodarDemo(), RodarDemo()
	if a != b {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"ARA 513", "R$ 21.040,00", "Suporte de TI",
		"não é assessoria jurídica nem gera minuta válida"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := GraficoSVG(), GraficoSVG()
	if a != b {
		t.Fatal("grafico não é determinístico")
	}
	for _, trecho := range []string{"<svg", "ARA 513", "Locação do galpão", "R$ 21.040,00", "Não é assessoria jurídica"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("grafico sem %q", trecho)
		}
	}
}
