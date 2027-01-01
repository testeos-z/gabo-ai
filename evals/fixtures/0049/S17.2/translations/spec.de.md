# Spec 0002 Öffnungszeiten am Wochenende

| field | value |
|---|---|
| intent | [0002-weekend-hours](intent.md) |
| status | Draft |
| date | 2026-01-05 |

## 1. Anforderungen

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | Wenn eine Person `shop hours` ausführt, sagt der Laden, dass er am Samstag um 16:00 schließt. | Given `shop hours` When it runs Then it prints "Saturday, 9 to 14". | den Befehl ausführen |
| S2 | Wenn eine Person am Sonntag die Zahlungsseite öffnet, sagt die Seite, dass die Bestellung bis Montag wartet. | Given a Sunday When the page opens Then it shows "Your order waits until Monday". | die Seite öffnen |
| S3 | Der Laden behält den Schlüssel `weekend_note` für den Hinweis beider Tage. | Given the key `weekend_note` When it is empty Then no note is shown. | den Befehl ausführen |

## 7. Abnahme

| accepted by | date | notes |
|---|---|---|
