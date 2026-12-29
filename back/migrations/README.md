# Migrations

A primeira migration cria o núcleo persistente da plataforma financeira.

## O que o banco garante

- Uma carteira pertence a uma conta e usa `BRL-SIM`.
- Uma transferência tem valor positivo e não pode usar a mesma carteira na origem e no destino.
- A mesma chave de idempotência não pode ser repetida para a mesma carteira de origem.
- Um lançamento não pode ser zero.
- Um ledger precisa ter pelo menos dois lançamentos e a soma precisa ser zero.

## Ordem de execução

O arquivo `000001_financial_domain.up.sql` cria o schema. O arquivo `000001_financial_domain.down.sql` desfaz a migration em ordem reversa.

O trigger do ledger é adiado até o fim da transação. Isso permite inserir os lançamentos de débito e crédito juntos e validar o equilíbrio antes do commit.
