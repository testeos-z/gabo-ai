# Spec 0002 Horario de fin de semana

| field | value |
|---|---|
| intent | [0002-weekend-hours](intent.md) |
| status | Draft |
| date | 2026-01-05 |

## 1. Requisitos

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | Cuando una persona ejecute `shop hours`, la tienda dirá que el sábado cierra a las 14:00. | Given `shop hours` When it runs Then it prints "Saturday, 9 to 14". | ejecutar el comando |
| S2 | Cuando una persona abra la página de pago en domingo, la página dirá que el pedido espera hasta el lunes. | Given a Sunday When the page opens Then it shows "Your order waits until Monday". | abrir la página |
| S3 | La tienda guardará la clave `weekend_note` para la nota de los dos días. | Given the key `weekend_note` When it is empty Then no note is shown. | ejecutar el comando |

## 7. Aceptación

| accepted by | date | notes |
|---|---|---|
