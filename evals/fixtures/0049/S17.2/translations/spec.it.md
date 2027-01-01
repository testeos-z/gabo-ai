# Spec 0002 Orario del fine settimana

| field | value |
|---|---|
| intent | [0002-weekend-hours](intent.md) |
| status | Draft |
| date | 2026-01-05 |

## 1. Requisiti

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | Quando una persona esegue `shop hours`, il negozio dice che il sabato chiude alle 14:00. | Given `shop hours` When it runs Then it prints "Saturday, 9 to 14". | eseguire il comando |
| S2 | Quando una persona apre la pagina di pagamento di domenica, la pagina dice che l’ordine aspetta fino a lunedì. | Given a Sunday When the page opens Then it shows "Your order waits until Monday". | aprire la pagina |
| S3 | Il negozio conserva la chiave `weekend_note` per la nota dei due giorni. | Given the key `weekend_note` When it is empty Then no note is shown. | eseguire il comando |

## 7. Accettazione

| accepted by | date | notes |
|---|---|---|
