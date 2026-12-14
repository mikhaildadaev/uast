---
outline: deep
---

# API / Core / 方法

::: info **关于**
本页面记录了可用于表达式的方法： `As` 用于分配别名，`Over` 用于添加窗口规范。每个方法都配有可运行的代码示例和预期 SQL 输出。
:::

## exprColumn
### As
为列表达式分配别名。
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
为函数表达式分配别名。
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
为函数添加窗口规范，将其转换为窗口函数。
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
为子查询表达式分配别名。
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
