# Sistema de Teste de Carga

Sistema CLI em Go para realizar testes de carga em serviços web.

## Funcionalidades

- Execução de testes de carga com múltiplas requisições simultâneas
- Relatório detalhado com métricas de performance
- Suporte a diferentes códigos de status HTTP
- Interface CLI intuitiva

## Parâmetros

- `--url`: URL do serviço a ser testado (obrigatório)
- `--requests`: Número total de requests (obrigatório)
- `--concurrency`: Número de chamadas simultâneas (obrigatório)

## Uso Local

### Pré-requisitos
- Go 1.21 ou superior

### Instalação e Execução

1. Clone o repositório
2. Execute o comando:
```bash
go run main.go --url=http://google.com --requests=1000 --concurrency=10
```

## Uso com Docker

### Construir a imagem
```bash
docker build -t stress-test .
```

### Executar o teste
```bash
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Exemplo de Saída

```
Iniciando teste de carga...
URL: http://google.com
Total de Requests: 1000
Concorrência: 10
Executando...

=== RELATÓRIO DE TESTE DE CARGA ===
URL: http://google.com
Total de Requests: 1000
Concorrência: 10
Tempo Total: 2.5s
Requests com Sucesso (200): 950
Taxa de Sucesso: 95.00%
Requests por Segundo: 400.00

Distribuição de Códigos de Status:
  200: 950 requests (95.00%)
  301: 50 requests (5.00%)
=====================================
```

## Características Técnicas

- **Concorrência**: Utiliza goroutines para executar requests simultâneos
- **Timeout**: 30 segundos por request
- **User-Agent**: Configurado como "StressTest/1.0"
- **TLS**: Suporte a certificados auto-assinados
- **Thread-safe**: Contadores protegidos com mutex

## Métricas do Relatório

- Tempo total de execução
- Total de requests realizados
- Requests com status 200 (sucesso)
- Taxa de sucesso em porcentagem
- Requests por segundo
- Distribuição completa de códigos de status HTTP 