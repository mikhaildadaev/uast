---
outline: deep
---

# API / Core / Методы

::: info **Информация**
Эта страница документирует методы, доступные для выражений: `As` для назначения псевдонимов и `Over` для добавления оконных спецификаций. Каждый метод показан с рабочим примером кода и ожидаемым выводом SQL.
:::

## exprColumn
### As
Назначает псевдоним выражению-колонке.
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
Назначает псевдоним выражению-функции.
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
Добавляет оконную спецификацию к функции, превращая её в оконную функцию.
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
Назначает псевдоним выражению-подзапросу.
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
