---
title: {{title}}
author:
date: {{date}}
theme: studio
---

# {{title}}

Lesson 1 · 45 minutes

Notes: Welcome back. Today is about one skill you will use every week from now on.

Points:
- Check the room can see the screen
- Mention where the exercise files are

---

## By the end of this lesson you can

<!-- steps -->

- Explain what an index is and when it helps
- Read a query plan and spot a full scan
- Add the one index that fixes it

Notes: By the end of this lesson you will be able to do three things. [CLICK] Explain what an index is and when it helps. [CLICK] Read a query plan and spot a full scan. [CLICK] And add the single index that fixes it.

Points:
- Come back to this list at the end

---

## The idea

An index is a sorted copy of one column with a pointer back to each row, so
the database can jump to a value instead of reading every row.

```sql
CREATE INDEX orders_by_customer ON orders (customer_id);
```

Notes: An index is a sorted copy of one column, with a pointer back to each row. The database jumps straight to the value instead of reading every row. This one line creates one for the customer column.

Points:
- Analogy if they look lost: the index at the back of a book

---

## Reading the plan

<!-- layout: two-col -->

### Without the index

```text
Seq Scan on orders  (rows=2000000)
```

### With it

```text
Index Scan using orders_by_customer  (rows=40)
```

Notes: On the left, the database reads two million rows to find forty. On the right, it uses the index and reads only the forty it needs.

Points:
- Ask: which word in the plan tells you it read everything?

---

## Your turn

1. Run the slow query and save its plan
2. Add one index
3. Run it again and compare the plans

Notes: (10 min) Now it is your turn. You have ten minutes. Run the slow query, add one index, and run it again.

Points:
- Walk the room; most people forget step 3
- Common mistake: an index on the wrong column

---

## What you can do now

<!-- steps -->

- Explain an index in one sentence
- Spot a full scan in a plan
- Fix it with one line

Notes: Let us check the list from the start. [CLICK] You can explain an index in one sentence. [CLICK] You can spot a full scan. [CLICK] And you can fix it with one line. Next lesson, we look at when an index makes things slower.
