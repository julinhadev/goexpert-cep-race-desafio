package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type Endereco struct {
	Cep        string
	Logradouro string
	Bairro     string
	Cidade     string
	UF         string
	Origem     string
}

type Resultado struct {
	Endereco Endereco
	Err      error
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("uso: go run main.go {cep}")
		os.Exit(1)
	}

	cep := sanitizarCep(os.Args[1])
	if len(cep) != 8 {
		fmt.Println("cep inválido, informe 8 dígitos, ex: 01001000")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	chBrasilAPI := make(chan Resultado, 1)
	chViaCEP := make(chan Resultado, 1)

	go buscarBrasilAPI(ctx, cep, chBrasilAPI)
	go buscarViaCEP(ctx, cep, chViaCEP)

	select {
	case res := <-chBrasilAPI:
		exibirResultado(res)
	case res := <-chViaCEP:
		exibirResultado(res)
	case <-ctx.Done():
		fmt.Println("timeout: nenhuma das apis respondeu em 1 segundo")
	}
}

func buscarBrasilAPI(ctx context.Context, cep string, ch chan<- Resultado) {
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		ch <- Resultado{Err: err}
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		ch <- Resultado{Err: err}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		ch <- Resultado{Err: fmt.Errorf("brasilapi retornou status %d", resp.StatusCode)}
		return
	}

	var dados struct {
		Cep          string `json:"cep"`
		State        string `json:"state"`
		City         string `json:"city"`
		Neighborhood string `json:"neighborhood"`
		Street       string `json:"street"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&dados); err != nil {
		ch <- Resultado{Err: err}
		return
	}

	ch <- Resultado{Endereco: Endereco{
		Cep:        dados.Cep,
		Logradouro: dados.Street,
		Bairro:     dados.Neighborhood,
		Cidade:     dados.City,
		UF:         dados.State,
		Origem:     "BrasilAPI",
	}}
}

func buscarViaCEP(ctx context.Context, cep string, ch chan<- Resultado) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		ch <- Resultado{Err: err}
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		ch <- Resultado{Err: err}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		ch <- Resultado{Err: fmt.Errorf("viacep retornou status %d", resp.StatusCode)}
		return
	}

	var dados struct {
		Cep        string `json:"cep"`
		Logradouro string `json:"logradouro"`
		Bairro     string `json:"bairro"`
		Localidade string `json:"localidade"`
		Uf         string `json:"uf"`
		Erro       bool   `json:"erro"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&dados); err != nil {
		ch <- Resultado{Err: err}
		return
	}

	if dados.Erro {
		ch <- Resultado{Err: fmt.Errorf("cep não encontrado no viacep")}
		return
	}

	ch <- Resultado{Endereco: Endereco{
		Cep:        dados.Cep,
		Logradouro: dados.Logradouro,
		Bairro:     dados.Bairro,
		Cidade:     dados.Localidade,
		UF:         dados.Uf,
		Origem:     "ViaCEP",
	}}
}

func exibirResultado(res Resultado) {
	if res.Err != nil {
		fmt.Println("erro ao buscar endereço:", res.Err)
		return
	}

	fmt.Println("API que respondeu mais rápido:", res.Endereco.Origem)
	fmt.Println("CEP:", res.Endereco.Cep)
	fmt.Println("Logradouro:", res.Endereco.Logradouro)
	fmt.Println("Bairro:", res.Endereco.Bairro)
	fmt.Println("Cidade:", res.Endereco.Cidade)
	fmt.Println("UF:", res.Endereco.UF)
}

func sanitizarCep(cep string) string {
	var digitos []rune
	for _, r := range cep {
		if r >= '0' && r <= '9' {
			digitos = append(digitos, r)
		}
	}
	return string(digitos)
}
