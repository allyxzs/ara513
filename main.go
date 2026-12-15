// ARA 513 — Contratos Comerciais: minutas, cláusulas e prazos de
// contratos de negócio, organizados localmente (família ARA 5xx).
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const Versao = "1.0.0"

func uso() {
	fmt.Print(`ARA 513 — Contratos Comerciais (local e privado)
Uso:
  ara513 demo                     demonstração determinística offline
  ara513 analisar arquivo.json [AAAA-MM-DD]
                                  resume uma carteira de contratos JSON (exemplo/contratos.json)
  ara513 grafico [arquivo.svg]    gera o gráfico SVG (padrão: stdout)
  ara513 serve                    interface web em http://127.0.0.1:5130
  ara513 --version | --help
Ressalva: não é assessoria jurídica nem gera minuta válida; apenas
organiza prazos e registros. Para redigir ou revisar contrato, procure
um advogado.
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara513", Versao)
	case "--help", "-h", "help":
		uso()
	case "demo":
		fmt.Print(RodarDemo())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				falhar(err)
			}
			fmt.Println("gráfico escrito em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "analisar":
		if len(args) < 2 {
			falhar(fmt.Errorf("uso: ara513 analisar arquivo.json [AAAA-MM-DD]"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		carteira, err := LerCarteira(dados)
		if err != nil {
			falhar(err)
		}
		ref := DataDemo
		if len(args) > 2 {
			ref = args[2]
		}
		resumo, err := Analisar(carteira, ref)
		if err != nil {
			falhar(err)
		}
		saida, _ := json.MarshalIndent(resumo, "", "  ")
		fmt.Println(string(saida))
	case "serve":
		endereco := fmt.Sprintf("127.0.0.1:%d", Porta)
		fmt.Println("ARA 513 em http://" + endereco + " (só localhost; Ctrl+C para parar)")
		if err := http.ListenAndServe(endereco, NovoServidor()); err != nil {
			falhar(err)
		}
	default:
		uso()
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
