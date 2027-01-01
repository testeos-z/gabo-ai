# Spec 0002 Horário de fim de semana

| field | value |
|---|---|
| intent | [0002-weekend-hours](intent.md) |
| status | Draft |
| date | 2026-01-05 |

## 1. Requisitos

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | Quando uma pessoa executar `shop hours`, a loja dirá que fecha às 14:00 no sábado. | Given `shop hours` When it runs Then it prints "Saturday, 9 to 14". | executar o comando |
| S2 | Quando uma pessoa abrir a página de pagamento no domingo, a página dirá que o pedido espera até segunda-feira. | Given a Sunday When the page opens Then it shows "O seu pedido espera até segunda-feira". | abrir a página |
| S3 | A loja guardará a chave `weekend_note` para a nota dos dois dias. | Given the key `weekend_note` When it is empty Then no note is shown. | executar o comando |

## 7. Aceitação

| accepted by | date | notes |
|---|---|---|
