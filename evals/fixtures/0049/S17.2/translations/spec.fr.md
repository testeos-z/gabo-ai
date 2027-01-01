# Spec 0002 Horaires du week-end

| field | value |
|---|---|
| intent | [0002-weekend-hours](intent.md) |
| status | Draft |
| date | 2026-01-05 |

## 1. Exigences

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | Quand une personne lance `shop hours`, la boutique dit qu’elle ferme à 14:00 le samedi. | Given `shop hours` When it runs Then it prints "Saturday, 9 to 14". | lancer la commande |
| S3 | La boutique garde la clé `weekend_note` pour la note des deux jours. | Given the key `weekend_note` When it is empty Then no note is shown. | lancer la commande |

## 7. Acceptation

| accepted by | date | notes |
|---|---|---|
