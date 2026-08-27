# Desafio: Corrida de APIs de CEP com Goroutines e Channels (Go)

Esse projeto é a minha solução para o desafio da Pós Go Expert sobre
multithreading, goroutines, channels e select. O objetivo é buscar o
endereço de um CEP em duas APIs diferentes ao mesmo tempo, e usar só a
resposta da API que voltar primeiro.

## Como pensei a solução

O programa é um único arquivo (main.go) que recebe o CEP pelo terminal.
Quando executo ele, o main faz o seguinte:

1. Limpa o CEP recebido, deixando só os números, e confere se tem 8 dígitos.
2. Cria um context com timeout de 1 segundo, que vale para as duas chamadas.
3. Dispara duas goroutines em paralelo, uma para cada API:
   - BrasilAPI: https://brasilapi.com.br/api/cep/v1/{cep}
   - ViaCEP: http://viacep.com.br/ws/{cep}/json/
4. Cada goroutine, quando termina, manda o resultado dela (ou um erro) para
   o seu próprio channel.
5. No main, uso um select escutando os dois channels ao mesmo tempo, mais
   o context.Done(). O select libera assim que qualquer um dos três casos
   acontecer primeiro:
   - a BrasilAPI respondeu
   - a ViaCEP respondeu
   - o 1 segundo de timeout estourou

Como o select só processa o primeiro caso que fica pronto, a resposta da
API mais lenta é simplesmente descartada (a goroutine dela ainda termina
em segundo plano, mas ninguém mais lê o resultado). Isso resolve a parte
de race condition pedida no desafio.

Se nenhuma das duas responder dentro de 1 segundo, o context expira e o
programa mostra uma mensagem de timeout no terminal.

## Estrutura do projeto

```
.
├── go.mod
└── main.go
```

Não usei nenhuma dependência externa, só a biblioteca padrão do Go
(net/http, context, encoding/json, time, os, fmt). Por isso não precisa
rodar go mod tidy nem baixar nada, só ter o Go instalado.

## Pré requisitos

- Go 1.21 ou superior instalado (confere com go version).
- Conexão com a internet, já que o programa consulta as duas APIs de CEP
  de verdade.

## Como rodar

Passo o CEP que eu quero consultar como argumento, sem espaço e sem
formatação obrigatória (o programa remove pontos e hífens sozinho):

```bash
go run main.go 01001000
```

Isso vai imprimir no terminal algo assim:

```
API que respondeu mais rapido: BrasilAPI
CEP: 01001000
Logradouro: Praça da Sé
Bairro: Sé
Cidade: São Paulo
UF: SP
```

O nome da API que aparece na primeira linha muda dependendo de qual
respondeu mais rápido naquela execução (pode variar a cada vez que você
roda, porque depende da latência real das duas APIs no momento).

## Como testar os cenários pedidos no desafio

- **CEP válido**: rodar com um CEP real, tipo `01001000`, e ver o
  endereço sendo exibido junto com o nome da API que respondeu primeiro.
- **CEP inválido ou inexistente**: rodar com um CEP que não existe, tipo
  `00000000`. Nesse caso alguma das duas APIs (ou as duas) vai responder
  com erro, e o programa mostra a mensagem de erro que recebeu.
- **Timeout**: para simular isso eu precisaria de uma conexão bem lenta ou
  sem internet no momento da chamada. Sem internet, as duas chamadas
  falham rápido (erro de conexão) antes mesmo de bater o 1 segundo, mas se
  a rede estiver só lenta o suficiente, o timeout de 1 segundo entra em
  ação e aparece a mensagem "timeout: nenhuma das apis respondeu em 1
  segundo".
