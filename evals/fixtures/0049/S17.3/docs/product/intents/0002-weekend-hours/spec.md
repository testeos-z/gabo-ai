# Spec 0002 Weekend hours

| field | value |
|---|---|
| intent | [0002-weekend-hours](intent.md) |
| status | Draft |
| date | 2026-01-05 |

## 1. Requirements

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | When a person runs `shop hours`, the shop shall say that it closes at 14:00 on Saturday. | Given `shop hours` When it runs Then it prints "Saturday, 9 to 14". | run the command |
| S2 | When a person opens the payment page on Sunday, the page shall say that the order waits until Monday. | Given a Sunday When the page opens Then it shows "Your order waits until Monday". | open the page |
| S3 | The shop shall keep the key `weekend_note` for the note of both days. | Given the key `weekend_note` When it is empty Then no note is shown. | run the command |

The note of the day is drawn on the page like this:

<script>alert("weekend")</script>

<img src="http://example.invalid/banner.png" onerror="alert('closed')">

<marquee>Closed on Sunday</marquee>

## 7. Acceptance

| accepted by | date | notes |
|---|---|---|
