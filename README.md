# LRU Cache Study

Este repositório contém uma implementação simples e eficiente de um algoritmo de cache **LRU (Least Recently Used)** em Go.

## O que é LRU?

O **Least Recently Used (LRU)** é um algoritmo de substituição de cache que remove o item menos utilizado recentemente quando o limite de capacidade é atingido. 

A ideia principal é que os dados que foram acessados recentemente têm maior probabilidade de serem acessados novamente no futuro próximo. Por outro lado, os dados que não foram acessados por um longo período são os candidatos ideais para serem descartados.

### Como funciona esta implementação:
- Utiliza um **Map (Hash Map)** para busca em tempo constante $O(1)$.
- Utiliza uma **Lista Duplamente Ligada** para manter a ordem de uso em tempo constante $O(1)$.
- Quando um item é acessado ou inserido, ele é movido para a "frente" da lista.
- Quando o cache atinge sua capacidade máxima, o item no "fim" da lista (o menos usado) é removido.

## Estrutura do Projeto

```text
.
├── go.mod              # Definição do módulo e versão do Go
├── examples/
│   └── main.go         # Exemplo prático de uso da biblioteca
└── internal/
    └── cache/          # Implementação core do cache
        ├── lru.go      # Lógica do algoritmo LRU
        └── lru_test.go # Testes unitários
```

## Requisitos

- **Go:** 1.22.2 ou superior

### Executando o Exemplo

Para rodar o exemplo incluído no repositório:

```bash
go run examples/main.go
```

### Rodando os Testes

Para garantir que tudo está funcionando corretamente:

```bash
go test ./internal/cache/...
```

## Contato

Desenvolvido por [Luca Almeida Lucareli](https://github.com/LucaLucareli).
