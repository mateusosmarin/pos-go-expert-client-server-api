# Desafio Pós Go Expert - Client-Server-API

Neste desafio foram aplicados conhecimentos sobre HTTP, contextos, banco de dados e manipulação de arquivos em Go.

O desafio consiste na criação de dois sistemas interligados, em arquitetura de cliente e servidor.

O servidor disponibiliza uma rota para cotação de dólar em real, chamando uma API externa (https://economia.awesomeapi.com.br), armazenando a cotação no banco de dados (SQLite), e retornando os dados em formato JSON para o cliente. A chamada para a API externa não deve exceder 200ms, enquanto a persistência no banco de dados não deve exceder 100ms.

O cliente se comunica com o servidor para consulta da cotação mais recente, registrando o valor no arquivo cotacao.txt. A consulta ao servidor não deve exceder 300ms.

Caso os tempos limites sejam excedidos, o erro deve ser logado de acordo.

# Execução do sistema

Para executar o sistema, pode-se utilizar o Makefile disponibilizado para conveniência:

```bash
# É possível compilar ambos para executar os binários diretamente
make build
./server
./client

# Também é possível executar diretamente o servidor e cliente
make server
make client
```

Devido ao fato de o driver SQLite utilizado fazer uso do CGO, é importante destacar que a primeira vez rodando ou compilando o servidor tende a demorar um tempo a mais para compilação do código C presente no driver.
