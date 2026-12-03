---
type: flashcard
title: Postgres timeouts
description: Eight cards on the timeouts that keep a busy database healthy.
shuffle: off
pomodoro: 25/5
---

# Postgres timeouts

Eight cards on the limits Northwind's checkout database runs with. Turn a
card, then say how well you knew it: the ones you missed come back first.

## What does `statement_timeout` cancel?
?
Any single statement that runs longer than the limit. The server
==cancels the statement and hands its resources back==; the session stays open.

## Which timeout catches a transaction left open and idle? · tag=Sessions
?
`idle_in_transaction_session_timeout`: it ends the session, so the locks the
transaction held are ==released==.

## Give the reporting role a 30-second limit · look=tile · tag=Command
?
```sql
ALTER ROLE reporting SET statement_timeout = '30s';
```

## Fill the gaps
Set {{timeouts}} per {{role}}, not per cluster.

## What does `lock_timeout` limit?
?
How long a statement ==waits for a lock== before it gives up. The work it
would have done never starts.

## Which limit ends the part in red? · tag=Picture
<!-- svg: waits.svg +lock -->
?
`lock_timeout`. The statement stops waiting for the lock; time spent
==running== is `statement_timeout`'s.

## Where should checkout's limit be shorter than reporting's?
?
In the role that serves people waiting on a page: checkout fails in
==two seconds== and retries; a report can wait thirty.

## Fill the gaps · tag=Rule
A timeout on the {{server}} protects the database; a timeout in the
{{client}} protects the person waiting.
