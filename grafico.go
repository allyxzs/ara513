package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha, de forma determinística, o valor mensal de cada
// contrato da demo (ordenados por vencimento), colorido pela situação,
// com o prazo até vencer ao lado.
func GraficoSVG() string {
	r, _ := Analisar(CarteiraDemo(), DataDemo)
	maior := 0.0
	for _, c := range r.Contratos {
		if c.ValorMensal > maior {
			maior = c.ValorMensal
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Contratos da demo do ARA 513 por valor mensal e vencimento">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#5a3a22"/>` + "\n")
	b.WriteString(`<rect x="34" y="26" width="752" height="408" rx="4" fill="#fdf8ec"/>` + "\n")
	b.WriteString(`<text x="64" y="70" font-family="Georgia,serif" font-size="26" fill="#2b2118">ARA 513 — Contratos Comerciais</text>` + "\n")
	b.WriteString(`<text x="64" y="96" font-family="Georgia,serif" font-size="14" fill="#7a6a55">Valor mensal por contrato, em ordem de vencimento · referência 2026-12-15 · dados fictícios</text>` + "\n")
	cores := map[string]string{"vigente": "#2e6b46", "vence em breve": "#b07d2b", "vencido": "#9e2b25", "encerrado": "#8a7a5c"}
	y := 138
	for _, c := range r.Contratos {
		largura := 0
		if maior > 0 {
			largura = int(c.ValorMensal / maior * 330)
		}
		fmt.Fprintf(&b, `<text x="64" y="%d" font-family="Georgia,serif" font-size="15" fill="#2b2118">%s</text>`+"\n", y+5, html.EscapeString(c.Titulo))
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="330" height="16" rx="3" fill="#eadfc6"/>`+"\n", y-8)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="%d" height="16" rx="3" fill="%s"/>`+"\n", y-8, largura, cores[c.Situacao])
		fmt.Fprintf(&b, `<text x="642" y="%d" font-family="Georgia,serif" font-size="13" fill="%s">%s · %s (%+d d)</text>`+"\n",
			y+5, cores[c.Situacao], FormatarReais(c.ValorMensal), c.Situacao, c.DiasParaVencer)
		y += 46
	}
	fmt.Fprintf(&b, `<text x="64" y="%d" font-family="Georgia,serif" font-size="15" fill="#2b2118">Valor mensal ativo: %s · %d cláusulas-chave registradas</text>`+"\n",
		y+16, FormatarReais(r.ValorMensalAtivo), r.ClausulasRegistradas)
	// lacre de cera
	b.WriteString(`<circle cx="712" cy="386" r="34" fill="#9e2b25"/>` + "\n")
	b.WriteString(`<circle cx="712" cy="386" r="26" fill="none" stroke="#c65a4e" stroke-width="2"/>` + "\n")
	b.WriteString(`<text x="712" y="394" text-anchor="middle" font-family="Georgia,serif" font-size="17" fill="#fdf8ec">513</text>` + "\n")
	b.WriteString(`<text x="64" y="420" font-family="Georgia,serif" font-size="12" fill="#8a7a5c">Não é assessoria jurídica. Gráfico gerado pelo próprio ARA 513 (comando grafico).</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
