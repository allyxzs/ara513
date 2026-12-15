package main

import "fmt"

// Dados fictícios e fixos da demo (offline, determinística).
const DataDemo = "2026-12-15"

func CarteiraDemo() Carteira {
	return Carteira{
		Empresa: "Oficina Aurora (empresa fictícia)",
		Contratos: []Contrato{
			{ID: "CT-2026-014", Titulo: "Fornecimento de embalagens", Contraparte: "Papelaria Horizonte Ltda",
				Tipo: "fornecimento", Inicio: "2026-01-10", Vencimento: "2027-01-09",
				ValorMensal: 4850, RenovacaoAutomatica: true, AvisoPrevioDias: 30,
				Clausulas: []Clausula{
					{Titulo: "Reajuste anual", Resumo: "IPCA acumulado no aniversário do contrato"},
					{Titulo: "Multa por atraso de entrega", Resumo: "2% do pedido por semana de atraso"},
					{Titulo: "Pedido mínimo", Resumo: "R$ 3.000 por mês para manter o preço da tabela"},
				}},
			{ID: "CT-2025-003", Titulo: "Locação do galpão", Contraparte: "Imobiliária Serra Azul",
				Tipo: "locação", Inicio: "2025-07-01", Vencimento: "2027-06-30",
				ValorMensal: 12000, RenovacaoAutomatica: false, AvisoPrevioDias: 90,
				Clausulas: []Clausula{
					{Titulo: "Reajuste anual", Resumo: "IGP-M no mês de aniversário"},
					{Titulo: "Multa rescisória", Resumo: "três aluguéis se sair antes do prazo"},
				}},
			{ID: "CT-2026-021", Titulo: "Suporte de TI", Contraparte: "Nuvem Clara Tecnologia",
				Tipo: "prestação de serviço", Inicio: "2026-06-21", Vencimento: "2026-12-20",
				ValorMensal: 2390, RenovacaoAutomatica: true, AvisoPrevioDias: 15,
				Clausulas: []Clausula{
					{Titulo: "SLA de atendimento", Resumo: "resposta em até 4 h úteis"},
					{Titulo: "Confidencialidade", Resumo: "dados da oficina não saem do suporte"},
				}},
			{ID: "CT-2025-040", Titulo: "Distribuição regional", Contraparte: "Vetor Logística",
				Tipo: "distribuição", Inicio: "2025-12-01", Vencimento: "2026-11-30",
				ValorMensal: 7300, RenovacaoAutomatica: false, AvisoPrevioDias: 60,
				Clausulas: []Clausula{
					{Titulo: "Exclusividade regional", Resumo: "vale só enquanto o contrato vigora"},
				}},
			{ID: "CT-2026-008", Titulo: "Consultoria contábil", Contraparte: "Prisma Contábil",
				Tipo: "prestação de serviço", Inicio: "2026-04-01", Vencimento: "2027-03-31",
				ValorMensal: 1800, RenovacaoAutomatica: true, AvisoPrevioDias: 60,
				Clausulas: []Clausula{
					{Titulo: "Entrega mensal", Resumo: "balancete até o dia 15 do mês seguinte"},
					{Titulo: "Reajuste anual", Resumo: "IPCA no aniversário"},
				}},
		},
	}
}

func RodarDemo() string {
	r, _ := Analisar(CarteiraDemo(), DataDemo)
	s := "ARA 513 — Contratos Comerciais (demo local, dados fictícios)\n"
	s += fmt.Sprintf("Carteira: %s · referência %s\n", r.Empresa, DataDemo)
	s += fmt.Sprintf("Contratos: %d · vigentes %d · vencem em breve %d · vencidos %d · encerrados %d\n",
		r.Total, r.Vigentes, r.VencemEmBreve, r.Vencidos, r.Encerrados)
	s += fmt.Sprintf("Valor mensal ativo: %s (%s por ano)\n",
		FormatarReais(r.ValorMensalAtivo), FormatarReais(r.ValorAnualAtivo))
	s += fmt.Sprintf("Cláusulas-chave registradas: %d\n", r.ClausulasRegistradas)
	s += "Por vencimento:\n"
	for _, c := range r.Contratos {
		s += fmt.Sprintf("  %s · %-26s %-28s vence %s (%+d dias) · %s · %s/mês\n",
			c.ID, c.Titulo, c.Contraparte, c.Vencimento, c.DiasParaVencer, c.Situacao, FormatarReais(c.ValorMensal))
		s += fmt.Sprintf("      aviso: %s · cláusulas: %v\n", c.Aviso, c.TitulosClausulas)
	}
	if r.ProximoVencimento != nil {
		s += fmt.Sprintf("Próximo vencimento: %s em %s (daqui a %d dias)\n",
			r.ProximoVencimento.Titulo, r.ProximoVencimento.Vencimento, r.ProximoVencimento.DiasParaVencer)
	}
	s += "Alertas:\n"
	for _, a := range r.Alertas {
		s += "  - " + a + "\n"
	}
	s += "Ressalva: " + Ressalva + "\n"
	return s
}
