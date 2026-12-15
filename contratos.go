package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Ressalva aparece na demo, na API e na página: o ARA 513 organiza
// prazos e registros de contratos; não presta assessoria jurídica.
const Ressalva = "não é assessoria jurídica nem gera minuta válida; apenas organiza prazos e registros dos contratos que você cadastra. Para redigir, revisar ou rescindir um contrato, procure um advogado."

// JanelaBreveDias é a janela (em dias) considerada "vence em breve".
const JanelaBreveDias = 30

type Clausula struct {
	Titulo string `json:"titulo"`
	Resumo string `json:"resumo"`
}

type Contrato struct {
	ID                  string     `json:"id"`
	Titulo              string     `json:"titulo"`
	Contraparte         string     `json:"contraparte"`
	Tipo                string     `json:"tipo"`
	Inicio              string     `json:"inicio"`
	Vencimento          string     `json:"vencimento"`
	ValorMensal         float64    `json:"valorMensal"`
	RenovacaoAutomatica bool       `json:"renovacaoAutomatica"`
	AvisoPrevioDias     int        `json:"avisoPrevioDias"`
	Status              string     `json:"status,omitempty"` // "encerrado" ou "rescindido" tiram do radar
	Clausulas           []Clausula `json:"clausulas"`
}

type Carteira struct {
	Empresa   string     `json:"empresa"`
	Contratos []Contrato `json:"contratos"`
}

type ResumoContrato struct {
	ID               string   `json:"id"`
	Titulo           string   `json:"titulo"`
	Contraparte      string   `json:"contraparte"`
	Tipo             string   `json:"tipo"`
	Vencimento       string   `json:"vencimento"`
	DiasParaVencer   int      `json:"diasParaVencer"`
	Situacao         string   `json:"situacao"` // vigente | vence em breve | vencido | encerrado
	ValorMensal      float64  `json:"valorMensal"`
	DataLimiteAviso  string   `json:"dataLimiteAviso,omitempty"`
	Aviso            string   `json:"aviso"`
	Clausulas        int      `json:"clausulas"`
	TitulosClausulas []string `json:"titulosClausulas"`
}

type Resumo struct {
	Empresa              string           `json:"empresa"`
	Referencia           string           `json:"referencia"`
	Contratos            []ResumoContrato `json:"contratos"`
	Total                int              `json:"total"`
	Vigentes             int              `json:"vigentes"`
	VencemEmBreve        int              `json:"vencemEmBreve"`
	Vencidos             int              `json:"vencidos"`
	Encerrados           int              `json:"encerrados"`
	ValorMensalAtivo     float64          `json:"valorMensalAtivo"`
	ValorAnualAtivo      float64          `json:"valorAnualAtivo"`
	ClausulasRegistradas int              `json:"clausulasRegistradas"`
	SemClausulas         int              `json:"semClausulas"`
	Alertas              []string         `json:"alertas"`
	ProximoVencimento    *ResumoContrato  `json:"proximoVencimento,omitempty"`
	Ressalva             string           `json:"ressalva"`
}

func LerCarteira(dados []byte) (Carteira, error) {
	var c Carteira
	if err := json.Unmarshal(dados, &c); err != nil {
		return c, fmt.Errorf("JSON inválido: %w", err)
	}
	return c, nil
}

func parseData(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

// Situacao classifica um contrato a partir dos dias até o vencimento.
func Situacao(status string, diasParaVencer int) string {
	if status == "encerrado" || status == "rescindido" {
		return "encerrado"
	}
	switch {
	case diasParaVencer < 0:
		return "vencido"
	case diasParaVencer <= JanelaBreveDias:
		return "vence em breve"
	default:
		return "vigente"
	}
}

// DataLimiteAviso é o último dia para avisar que não quer renovar:
// vencimento menos os dias de aviso prévio registrados.
func DataLimiteAviso(vencimento string, avisoPrevioDias int) (string, error) {
	v, err := parseData(vencimento)
	if err != nil {
		return "", fmt.Errorf("vencimento %q inválido (use AAAA-MM-DD)", vencimento)
	}
	return v.AddDate(0, 0, -avisoPrevioDias).Format("2006-01-02"), nil
}

func validarContrato(c Contrato, vistos map[string]bool) error {
	if strings.TrimSpace(c.Titulo) == "" {
		return fmt.Errorf("contrato sem título")
	}
	if strings.TrimSpace(c.Contraparte) == "" {
		return fmt.Errorf("contrato %q sem contraparte", c.Titulo)
	}
	if c.ID != "" {
		if vistos[c.ID] {
			return fmt.Errorf("id de contrato duplicado: %q", c.ID)
		}
		vistos[c.ID] = true
	}
	inicio, err := parseData(c.Inicio)
	if err != nil {
		return fmt.Errorf("contrato %q: início %q inválido (use AAAA-MM-DD)", c.Titulo, c.Inicio)
	}
	venc, err := parseData(c.Vencimento)
	if err != nil {
		return fmt.Errorf("contrato %q: vencimento %q inválido (use AAAA-MM-DD)", c.Titulo, c.Vencimento)
	}
	if venc.Before(inicio) {
		return fmt.Errorf("contrato %q: vencimento antes do início", c.Titulo)
	}
	if c.ValorMensal < 0 {
		return fmt.Errorf("contrato %q: valor mensal negativo", c.Titulo)
	}
	if c.AvisoPrevioDias < 0 {
		return fmt.Errorf("contrato %q: aviso prévio negativo", c.Titulo)
	}
	for _, cl := range c.Clausulas {
		if strings.TrimSpace(cl.Titulo) == "" {
			return fmt.Errorf("contrato %q: cláusula sem título", c.Titulo)
		}
	}
	return nil
}

// Analisar resume a carteira na data de referência: ordena por
// vencimento, classifica cada contrato, calcula o limite do aviso
// prévio de não renovação e soma o valor mensal ainda ativo
// (vigentes + os que vencem em breve; vencidos e encerrados fora).
func Analisar(carteira Carteira, referencia string) (Resumo, error) {
	ref, err := parseData(referencia)
	if err != nil {
		return Resumo{}, fmt.Errorf("data de referência %q inválida (use AAAA-MM-DD)", referencia)
	}
	r := Resumo{Empresa: carteira.Empresa, Referencia: referencia, Ressalva: Ressalva,
		Contratos: []ResumoContrato{}, Alertas: []string{}}
	vistos := map[string]bool{}
	for _, c := range carteira.Contratos {
		if err := validarContrato(c, vistos); err != nil {
			return Resumo{}, err
		}
		venc, _ := parseData(c.Vencimento)
		dias := int(venc.Sub(ref).Hours() / 24)
		rc := ResumoContrato{
			ID: c.ID, Titulo: c.Titulo, Contraparte: c.Contraparte, Tipo: c.Tipo,
			Vencimento: c.Vencimento, DiasParaVencer: dias,
			Situacao: Situacao(c.Status, dias), ValorMensal: c.ValorMensal,
			Clausulas: len(c.Clausulas), TitulosClausulas: []string{},
		}
		for _, cl := range c.Clausulas {
			rc.TitulosClausulas = append(rc.TitulosClausulas, cl.Titulo)
		}
		switch {
		case rc.Situacao == "encerrado":
			rc.Aviso = "encerrado — fora do radar de prazos"
		case !c.RenovacaoAutomatica:
			rc.Aviso = "sem renovação automática registrada"
		default:
			limite, _ := DataLimiteAviso(c.Vencimento, c.AvisoPrevioDias)
			rc.DataLimiteAviso = limite
			lim, _ := parseData(limite)
			switch {
			case ref.After(lim):
				rc.Aviso = fmt.Sprintf("prazo de aviso de não renovação já passou (era %s)", limite)
			case int(lim.Sub(ref).Hours()/24) <= JanelaBreveDias:
				rc.Aviso = fmt.Sprintf("avisar até %s se não quiser renovar", limite)
			default:
				rc.Aviso = fmt.Sprintf("aviso de não renovação até %s", limite)
			}
		}
		r.Contratos = append(r.Contratos, rc)
		r.ClausulasRegistradas += len(c.Clausulas)
		if len(c.Clausulas) == 0 && rc.Situacao != "encerrado" {
			r.SemClausulas++
		}
		switch rc.Situacao {
		case "vigente":
			r.Vigentes++
			r.ValorMensalAtivo += c.ValorMensal
		case "vence em breve":
			r.VencemEmBreve++
			r.ValorMensalAtivo += c.ValorMensal
		case "vencido":
			r.Vencidos++
		case "encerrado":
			r.Encerrados++
		}
	}
	sort.SliceStable(r.Contratos, func(i, j int) bool {
		if r.Contratos[i].Vencimento != r.Contratos[j].Vencimento {
			return r.Contratos[i].Vencimento < r.Contratos[j].Vencimento
		}
		return r.Contratos[i].Titulo < r.Contratos[j].Titulo
	})
	r.Total = len(r.Contratos)
	r.ValorMensalAtivo = math.Round(r.ValorMensalAtivo*100) / 100
	r.ValorAnualAtivo = math.Round(r.ValorMensalAtivo*12*100) / 100
	for i := range r.Contratos {
		rc := &r.Contratos[i]
		if r.ProximoVencimento == nil && (rc.Situacao == "vigente" || rc.Situacao == "vence em breve") {
			copia := *rc
			r.ProximoVencimento = &copia
		}
		switch {
		case rc.Situacao == "vencido":
			r.Alertas = append(r.Alertas, fmt.Sprintf("%s (%s) venceu há %d dias, em %s",
				rc.Titulo, rc.Contraparte, -rc.DiasParaVencer, rc.Vencimento))
		case rc.Situacao == "vence em breve":
			r.Alertas = append(r.Alertas, fmt.Sprintf("%s (%s) vence em %d dias, em %s",
				rc.Titulo, rc.Contraparte, rc.DiasParaVencer, rc.Vencimento))
		}
		if strings.HasPrefix(rc.Aviso, "prazo de aviso") {
			r.Alertas = append(r.Alertas, fmt.Sprintf("%s: %s", rc.Titulo, rc.Aviso))
		}
	}
	if r.SemClausulas > 0 {
		r.Alertas = append(r.Alertas, fmt.Sprintf("%d contrato(s) ativo(s) sem nenhuma cláusula-chave registrada", r.SemClausulas))
	}
	return r, nil
}

// FormatarReais escreve um valor no formato brasileiro: R$ 21.040,00.
func FormatarReais(v float64) string {
	sinal := ""
	if v < 0 {
		sinal, v = "-", -v
	}
	centavos := int64(math.Round(v * 100))
	inteiro, resto := centavos/100, centavos%100
	digitos := fmt.Sprintf("%d", inteiro)
	var grupos []string
	for len(digitos) > 3 {
		grupos = append([]string{digitos[len(digitos)-3:]}, grupos...)
		digitos = digitos[:len(digitos)-3]
	}
	grupos = append([]string{digitos}, grupos...)
	return fmt.Sprintf("%sR$ %s,%02d", sinal, strings.Join(grupos, "."), resto)
}
