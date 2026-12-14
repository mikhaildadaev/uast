---
outline: deep
---

# API / Core / Methods

::: info **Info**
This page documents methods available on expressions: `As` for assigning aliases and `Over` for adding window specifications. Each method is shown with a working code example and expected SQL output.
:::

## exprColumn
### As
Assigns an alias to a column expression.
```go
column := uast.Field[string]("u", "string").As("alias")
```
**Result for MariaDB:**
```sql
`u`.`string` AS `alias`
```
**Result for MsSQL:**
```sql
[u].[string] AS [alias]
```
**Result for MySQL:**
```sql
`u`.`string` AS `alias`
```
**Result for PostgreSQL:**
```sql
"u"."string" AS "alias"
```
**Result for SQLite:**
```sql
"u"."string" AS "alias"
```

## exprFunction
### As
Assigns an alias to a function expression.
```go
function := uast.Avg(uast.Field[int]("u", "number"), false).As("alias")
```
**Result for MariaDB:**
```sql
AVG(`u`.`number`) AS `alias`
```
**Result for MsSQL:**
```sql
AVG([u].[number]) AS [alias]
```
**Result for MySQL:**
```sql
AVG(`u`.`number`) AS `alias`
```
**Result for PostgreSQL:**
```sql
AVG("u"."number") AS "alias"
```
**Result for SQLite:**
```sql
AVG("u"."number") AS "alias"
```

### Over
Adds a window specification to a function, transforming it into a window function.
```go
function := uast.Avg(uast.Field[int]("u", "number"), false).Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Desc(uast.Field[int]("u", "number"))),
)
```
**Result for MariaDB:**
```sql
AVG(`u`.`number`) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for MsSQL:**
```sql
AVG([u].[number]) OVER (PARTITION BY [u].[id] ORDER BY [u].[number] DESC)
```
**Result for MySQL:**
```sql
AVG(`u`.`number`) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for PostgreSQL:**
```sql
AVG("u"."number") OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```
**Result for SQLite:**
```sql
AVG("u"."number") OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```

## exprSubquery
### As
Assigns an alias to a subquery expression.
```go
subquery := uast.Subquery[int64](uast.NewSelect(uast.Field[int64]("u", "id")).From(uast.NewTable("users", "u"))).As("alias")
```
**Result for MariaDB:**
```sql
(SELECT `u`.`id` FROM `users` AS `u`) AS `alias`
```
**Result for MsSQL:**
```sql
(SELECT [u].[id] FROM [users] AS [u]) AS [alias]
```
**Result for MySQL:**
```sql
(SELECT `u`.`id` FROM `users` AS `u`) AS `alias`
```
**Result for PostgreSQL:**
```sql
(SELECT "u"."id" FROM "users" AS "u") AS "alias"
```
**Result for SQLite:**
```sql
(SELECT "u"."id" FROM "users" AS "u") AS "alias"
```