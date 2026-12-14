---
outline: deep
---

# API / Core / 选项

::: info **关于**
本页面涵盖了所有配置选项：`clauseGroupBy`、`clauseHaving`、`clauseJoin`、`clauseOrderBy`、`clausePagination`、`clauseReturning`、`clauseSet`、`clauseUnions`、`clauseValues`、`clauseWhere`、`clauseWith`、`exprArray`、`exprBinary`、`exprComparison`、`exprConstant`、`exprField`、`exprFunction`、`exprLiteral`、`exprLogical`、`exprSubquery`、`exprValue`。每个选项都配有可运行的代码示例和预期输出。
:::

## clauseGroupBy
添加 GROUP BY 子句，按指定列或表达式对行进行分组。
```go
groupBy := GroupBy(
	uast.Field[string]("u", "string"),
)
```
**Result for MariaDB:**
```sql
GROUP BY `u`.`string`
```
**Result for MsSQL:**
```sql
GROUP BY [u].[string]
```
**Result for MySQL:**
```sql
GROUP BY `u`.`string`
```
**Result for PostgreSQL:**
```sql
GROUP BY "u"."string"
```
**Result for SQLite:**
```sql
GROUP BY "u"."string"
```

## clauseHaving
添加 HAVING 子句以过滤分组。与 GROUP BY 一起使用以过滤聚合结果。
```go
having := Having(
	uast.Greater(uast.Count(uast.Field[int64]("u", "id"), false), uast.Value[int64](2)),
)
```
**Result for MariaDB:**
```sql
HAVING COUNT(`u`.`id`) > ?
```
**Result for MsSQL:**
```sql
HAVING COUNT([u].[id]) > @p1
```
**Result for MySQL:**
```sql
HAVING COUNT(`u`.`id`) > ?
```
**Result for PostgreSQL:**
```sql
HAVING COUNT("u"."id") > $1
```
**Result for SQLite:**
```sql
HAVING COUNT("u"."id") > ?
```

## clauseJoin
### Cross
向语句添加 CROSS JOIN。返回两个表的笛卡尔积。
```go
join := uast.Cross(uast.NewTable("users").As("u"))
```
**Result for MariaDB:**
```sql
CROSS JOIN `users` AS `u`
```
**Result for MsSQL:**
```sql
CROSS JOIN [users] AS [u]
```
**Result for MySQL:**
```sql
CROSS JOIN `users` AS `u`
```
**Result for PostgreSQL:**
```sql
CROSS JOIN "users" AS "u"
```
**Result for SQLite:**
```sql
CROSS JOIN "users" AS "u"
```

### Full
向语句添加 FULL JOIN。返回两个表中的所有行，不匹配处为 NULL。
```go
join := uast.Full(uast.NewTable("users").As("u"), uast.Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("t1", "id")))
```
**Result for MariaDB:**
```sql
FULL JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for MsSQL:**
```sql
FULL JOIN [users] AS [u] ON [u].[id] = [t1].[id]
```
**Result for MySQL:**
```sql
FULL JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for PostgreSQL:**
```sql
FULL JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```
**Result for SQLite:**
```sql
FULL JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```

### FullOuter
向语句添加 FULL OUTER JOIN。返回两个表中的所有行，不匹配处为 NULL。
```go
join := uast.FullOuter(uast.NewTable("users").As("u"), uast.Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("t1", "id")))
```
**Result for MariaDB:**
```sql
FULL OUTER JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for MsSQL:**
```sql
FULL OUTER JOIN [users] AS [u] ON [u].[id] = [t1].[id]
```
**Result for MySQL:**
```sql
FULL OUTER JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for PostgreSQL:**
```sql
FULL OUTER JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```
**Result for SQLite:**
```sql
FULL OUTER JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```

### Inner
向语句添加 INNER JOIN。返回两个表中具有匹配值的行。
```go
join := uast.Inner(uast.NewTable("users").As("u"), uast.Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("t1", "id")))
```
**Result for MariaDB:**
```sql
INNER JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for MsSQL:**
```sql
INNER JOIN [users] AS [u] ON [u].[id] = [t1].[id]
```
**Result for MySQL:**
```sql
INNER JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for PostgreSQL:**
```sql
INNER JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```
**Result for SQLite:**
```sql
INNER JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```

### Left
向语句添加 LEFT JOIN。返回左表中的所有行以及右表中的匹配行。
```go
join := uast.Left(uast.NewTable("users").As("u"), uast.Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("t1", "id")))
```
**Result for MariaDB:**
```sql
LEFT JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for MsSQL:**
```sql
LEFT JOIN [users] AS [u] ON [u].[id] = [t1].[id]
```
**Result for MySQL:**
```sql
LEFT JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for PostgreSQL:**
```sql
LEFT JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```
**Result for SQLite:**
```sql
LEFT JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```

### LeftOuter
向语句添加 LEFT OUTER JOIN。返回左表中的所有行以及右表中的匹配行。
```go
join := uast.LeftOuter(uast.NewTable("users").As("u"), uast.Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("t1", "id")))
```
**Result for MariaDB:**
```sql
LEFT OUTER JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for MsSQL:**
```sql
LEFT OUTER JOIN [users] AS [u] ON [u].[id] = [t1].[id]
```
**Result for MySQL:**
```sql
LEFT OUTER JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for PostgreSQL:**
```sql
LEFT OUTER JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```
**Result for SQLite:**
```sql
LEFT OUTER JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```

### Right
向语句添加 RIGHT JOIN。返回右表中的所有行以及左表中的匹配行。SQLite 不支持。
```go
join := uast.Right(uast.NewTable("users").As("u"), uast.Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("t1", "id")))
```
**Result for MariaDB:**
```sql
RIGHT JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for MsSQL:**
```sql
RIGHT JOIN [users] AS [u] ON [u].[id] = [t1].[id]
```
**Result for MySQL:**
```sql
RIGHT JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for PostgreSQL:**
```sql
RIGHT JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```
**Result for SQLite:**
```text
Not supported
```

### RightOuter
向语句添加 RIGHT OUTER JOIN。返回右表中的所有行以及左表中的匹配行。SQLite 不支持。
```go
join := uast.RightOuter(uast.NewTable("users").As("u"), uast.Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("t1", "id")))
```
**Result for MariaDB:**
```sql
RIGHT OUTER JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for MsSQL:**
```sql
RIGHT OUTER JOIN [users] AS [u] ON [u].[id] = [t1].[id]
```
**Result for MySQL:**
```sql
RIGHT OUTER JOIN `users` AS `u` ON `u`.`id` = `t1`.`id`
```
**Result for PostgreSQL:**
```sql
RIGHT OUTER JOIN "users" AS "u" ON "u"."id" = "t1"."id"
```
**Result for SQLite:**
```text
Not supported
```

## clauseOrderBy
### Asc
指定升序排序（最小的在前，A 到 Z）。用于对查询中的行或窗口函数内的行进行排序。
```go
orderBy := uast.Asc(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
`u`.`string` ASC
```
**Result for MsSQL:**
```sql
[u].[string] ASC
```
**Result for MySQL:**
```sql
`u`.`string` ASC
```
**Result for PostgreSQL:**
```sql
"u"."string" ASC
```
**Result for SQLite:**
```sql
"u"."string" ASC
```

### Desc
指定降序排序（最大的在前，Z 到 A）。用于对查询中的行或窗口函数内的行进行排序。
```go
orderBy := uast.Desc(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
`u`.`string` DESC
```
**Result for MsSQL:**
```sql
[u].[string] DESC
```
**Result for MySQL:**
```sql
`u`.`string` DESC
```
**Result for PostgreSQL:**
```sql
"u"."string" DESC
```
**Result for SQLite:**
```sql
"u"."string" DESC
```

## clausePagination
使用 `Pagination(limit, offset)` 为 SELECT `limit` `offset` 指定在返回结果之前要跳过的行数。渲染顺序和语法会自动适应每种方言。
```go
pagination := Pagination(10,0)
```
**Result for MariaDB:**
```sql
LIMIT ? OFFSET ?
```
**Result for MsSQL:**
```sql
OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY
```
**Result for MySQL:**
```sql
LIMIT ? OFFSET ?
```
**Result for PostgreSQL:**
```sql
LIMIT $1 OFFSET $2
```
**Result for SQLite:**
```sql
LIMIT ? OFFSET ?
```

## clauseReturning
添加 RETURNING 子句以返回修改后的行。MariaDB、PostgreSQL 和 SQLite 支持。MySQL 原生不支持此子句。
```go
returning = Returning(
	uast.Field[int64]("u", "id"),
    uast.Field[string]("u", "string"),
)
```
**Result for MariaDB:**
```sql
RETURNING `u`.`id`, `u`.`string`
```
**Result for MsSQL:**
```sql
**Result for [u].[id], [u].[string]
```
**Result for MySQL:**
```text
Not support
```
**Result for PostgreSQL:**
```sql
RETURNING "u"."id", "u"."string"
```
**Result for SQLite:**
```sql
RETURNING "u"."id", "u"."string"
```

## clauseSet
### Assign
使用 `Assign` 指定列及其新值，将列与值关联。支持多个对以更新多个列。
```go
set := Set(
	uast.Assign(uast.Field[string]("u", "string"), uast.Value("active")),
)
```
**Result for MariaDB:**
```sql
UPDATE `users` AS `u` SET `u`.`string` = ?
```
**Result for MsSQL:**
```sql
UPDATE [users] AS [u] SET [u].[string] = @p1
```
**Result for MySQL:**
```sql
UPDATE `users` AS `u` SET `u`.`string` = ?
```
**Result for PostgreSQL:**
```sql
UPDATE "users" AS "u" SET "u"."string" = $1
```
**Result for SQLite:**
```sql
UPDATE "users" AS "u" SET "u"."string" = ?
```

## clauseUnions
### Union
合并多个 SELECT 语句的结果。UNION 返回不重复的行。
```go
unions := uast.Union(uast.NewSelect(uast.NewTable("users").As("u")).
    Field(
        uast.Field[string]("u", "string"),
    ),
)
```
**Result for MariaDB:**
```sql
UNION SELECT `u`.`string` FROM `users` AS `u` 
```
**Result for MsSQL:**
```sql
UNION SELECT [u].[string] FROM [users] AS [u]
```
**Result for MySQL:**
```sql
UNION SELECT `u`.`string` FROM `users` AS `u`
```
**Result for PostgreSQL:**
```sql
UNION SELECT "u"."string" FROM "users" AS "u"
```
**Result for SQLite:**
```sql
UNION SELECT "u"."string" FROM "users" AS "u"
```

### UnionAll
合并多个 SELECT 语句的结果。UNION ALL 返回所有行，包括重复行。
```go
unions := uast.UnionAll(uast.NewSelect(uast.NewTable("users").As("u")).
    Field(
        uast.Field[string]("u", "string"),
    ),
)
```
**Result for MariaDB:**
```sql
UNION ALL SELECT `u`.`string` FROM `users` AS `u`
```
**Result for MsSQL:**
```sql
UNION ALL SELECT [u].[string] FROM [users] AS [u]
```
**Result for MySQL:**
```sql
UNION ALL SELECT `u`.`string` FROM `users` AS `u`
```
**Result for PostgreSQL:**
```sql
UNION ALL SELECT "u"."string" FROM "users" AS "u"
```
**Result for SQLite:**
```sql
UNION ALL SELECT "u"."string" FROM "users" AS "u"
```

### UnionExcept
合并多个 SELECT 语句的结果。EXCEPT 返回第一个查询中存在但第二个查询中不存在的不同行。
```go
unions := uast.UnionExcept(uast.NewSelect(uast.NewTable("users").As("u")).
    Field(
        uast.Field[string]("u", "string"),
    ),
)
```
**Result for MariaDB:**
```sql
EXCEPT SELECT `u`.`string` FROM `users` AS `u`
```
**Result for MsSQL:**
```sql
EXCEPT SELECT [u].[string] FROM [users] AS [u]
```
**Result for MySQL:**
```sql
EXCEPT SELECT `u`.`string` FROM `users` AS `u`
```
**Result for PostgreSQL:**
```sql
EXCEPT SELECT "u"."string" FROM "users" AS "u"
```
**Result for SQLite:**
```sql
EXCEPT SELECT "u"."string" FROM "users" AS "u"
```

### UnionIntersect
合并多个 SELECT 语句的结果。INTERSECT 返回两个查询共有的不同行。
```go
unions := uast.UnionIntersect(uast.NewSelect(uast.NewTable("users").As("u")).
	Field(
		uast.Field[string]("u", "string"),
	),
)
```
**Result for MariaDB:**
```sql
INTERSECT SELECT `u`.`string` FROM `users` AS `u`
```
**Result for MsSQL:**
```sql
INTERSECT SELECT [u].[string] FROM [users] AS [u]
```
**Result for MySQL:**
```sql
INTERSECT SELECT `u`.`string` FROM `users` AS `u`
```
**Result for PostgreSQL:**
```sql
INTERSECT SELECT "u"."string" FROM "users" AS "u"
```
**Result for SQLite:**
```sql
INTERSECT SELECT "u"."string" FROM "users" AS "u"
```

## clauseValues
### Pair
使用 `Pair` 指定插入的值，将列与值关联。列会自动从对中推断。
```go
values := Values(
    uast.Pair(uast.Field[string]("u", "string"), uast.Value("ivan")),
	uast.Pair(uast.Field[int]("u", "number"), uast.Value(2)),
)
```
**Result for MariaDB:**
```sql
VALUES (?, ?)
```
**Result for MsSQL:**
```sql
VALUES (@p1, @p2)
```
**Result for MySQL:**
```sql
VALUES (?, ?)
```
**Result for PostgreSQL:**
```sql
VALUES ($1, $2)
```
**Result for SQLite:**
```sql
VALUES (?, ?)
```

### Upsert
使用 `Upsert` 向 INSERT ... VALUES 添加 upsert 子句。将列与值关联。
```go
values := Values(
    uast.Pair(uast.Field[string]("u", "string"), uast.Value("ivan")),
	uast.Pair(uast.Field[int]("u", "number"), uast.Value(2)),
).
Upsert(
    uast.Pair(uast.Field[string]("u", "string"), uast.Value("updated")),
)
```
**Result for MariaDB:**
```sql
VALUES (?, ?) ON DUPLICATE KEY UPDATE `string` = ?
```
**Result for MsSQL:**
```text
Not supported
```
**Result for MySQL:**
```sql
VALUES (?, ?) ON DUPLICATE KEY UPDATE `string` = ?
```
**Result for PostgreSQL:**
```sql
VALUES ($1, $2) ON CONFLICT DO UPDATE SET "string" = $3
```
**Result for SQLite:**
```sql
VALUES (?, ?) ON CONFLICT DO UPDATE SET "string" = ?
```

## clauseWhere
添加 WHERE 子句以在分组或聚合之前过滤行。接受比较表达式、逻辑运算符和子查询。
```go
where = Where(
	uast.Equal(uast.Field[string]("u", "string"), uast.Value("active")),
)
```
**Result for MariaDB:**
```sql
WHERE `u`.`string` = ?
```
**Result for MsSQL:**
```sql
WHERE [u].[string] = @p1
```
**Result for MySQL:**
```sql
WHERE `u`.`string` = ?
```
**Result for PostgreSQL:**
```sql
WHERE "u"."string" = $1
```
**Result for SQLite:**
```sql
WHERE "u"."string" = ?
```

## clauseWith
### Norecursive
使用 `WithN` 向语句添加非递归公共表表达式（CTE）。列通过可变字符串参数别名化。
```go
with := WithN("cte_norecursive", NewSelect(uast.NewTable("users").As("u")).
    Field(
        uast.Field[int64]("u", "id"),
        uast.Field[string]("u", "string"),
    ).
    Where(
        uast.Equal(uast.Field[string]("u", "string"), uast.Value("active")),
    ),
    "id", "string",
)
```
**Result for MariaDB:**
```sql
WITH `cte_norecursive` (`id`, `string`) AS (SELECT `u`.`id`, `u`.`string` FROM `users` AS `u` WHERE `u`.`string` = ?)
```
**Result for MsSQL:**
```sql
WITH [cte_norecursive] ([id], [string]) AS (SELECT [u].[id], [u].[string] FROM [users] AS [u] WHERE [u].[string] = @p1)
```
**Result for MySQL:**
```sql
WITH `cte_norecursive` (`id`, `string`) AS (SELECT `u`.`id`, `u`.`string` FROM `users` AS `u` WHERE `u`.`string` = ?)
```
**Result for PostgreSQL:**
```sql
WITH "cte_norecursive" ("id", "string") AS (SELECT "u"."id", "u"."string" FROM "users" AS "u" WHERE "u"."string" = $1)
```
**Result for SQLite:**
```sql
WITH "cte_norecursive" ("id", "string") AS (SELECT "u"."id", "u"."string" FROM "users" AS "u" WHERE "u"."string" = ?)
```

### Recursive
使用 `WithR` 向语句添加递归公共表表达式（CTE）。需要带有 `UnionAll` 的 `Unions` 子句来定义递归步骤。
```go
with := WithR("cte_recursive", NewSelect(uast.NewTable("users").As("u")).
    Field(
        uast.Field[int64]("u", "id"),
        uast.Field[string]("u", "string"),
    ).
    Where(
        uast.Equal(uast.Field[string]("u", "string"), uast.Value("active")),
    ).
    Unions(
        uast.UnionAll(uast.NewSelect(uast.NewTable("users").As("u")).
            Field(
                uast.Field[int64]("u", "id"),
                uast.Field[string]("u", "string"),
            ).
            Join(
                uast.Inner(uast.NewCTE("cte_recursive", "rec"), uast.Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("rec", "id"))),
            ),
        ),
    ),
    "id", "string",
)
```
**Result for MariaDB:**
```sql
WITH RECURSIVE `cte_recursive` (`id`, `string`) AS (SELECT `u`.`id`, `u`.`string` FROM `users` AS `u` WHERE `u`.`string` = ? UNION ALL SELECT `u`.`id`, `u`.`string` FROM `users` AS `u` INNER JOIN `cte_recursive` AS `rec` ON `u`.`id` = `rec`.`id`)
```
**Result for MsSQL:**
```sql
WITH RECURSIVE [cte_recursive] ([id], [string]) AS (SELECT [u].[id], [u].[string] FROM [users] AS [u] WHERE [u].[string] = @p1 UNION ALL SELECT [u].[id], [u].[string] FROM [users] AS [u] INNER JOIN [cte_recursive] AS [rec] ON [u].[id] = [rec].[id])
```
**Result for MySQL:**
```sql
WITH RECURSIVE `cte_recursive` (`id`, `string`) AS (SELECT `u`.`id`, `u`.`string` FROM `users` AS `u` WHERE `u`.`string` = ? UNION ALL SELECT `u`.`id`, `u`.`string` FROM `users` AS `u` INNER JOIN `cte_recursive` AS `rec` ON `u`.`id` = `rec`.`id`)
```
**Result for PostgreSQL:**
```sql
WITH RECURSIVE "cte_recursive" ("id", "string") AS (SELECT "u"."id", "u"."string" FROM "users" AS "u" WHERE "u"."string" = $1 UNION ALL SELECT "u"."id", "u"."string" FROM "users" AS "u" INNER JOIN "cte_recursive" AS "rec" ON "u"."id" = "rec"."id")
```
**Result for SQLite:**
```sql
WITH RECURSIVE "cte_recursive" ("id", "string") AS (SELECT "u"."id", "u"."string" FROM "users" AS "u" WHERE "u"."string" = ? UNION ALL SELECT "u"."id", "u"."string" FROM "users" AS "u" INNER JOIN "cte_recursive" AS "rec" ON "u"."id" = "rec"."id")
```

## exprArray
### Array
构造用于 SQL 查询的数组表达式。
```go
array := uast.Array(0, 1, 2)
```
**Result for MariaDB:**
```sql
ARRAY[?, ?, ?]
```
**Result for MsSQL:**
```sql
ARRAY[@p1, @p2, @p3]
```
**Result for MySQL:**
```sql
ARRAY[?, ?, ?]
```
**Result for PostgreSQL:**
```sql
ARRAY[$1, $2, $3]
```
**Result for SQLite:**
```sql
ARRAY[?, ?, ?]
```

## exprBinary
### BitwiseAnd
对两个表达式执行按位与运算。
```go
binary := uast.BitwiseAnd(uast.Field[int]("u", "number"), uast.Value(0b0010))
```
**Result for MariaDB:**
```sql
`u`.`number` & ?
```
**Result for MsSQL:**
```sql
[u].[number] & @p1
```
**Result for MySQL:**
```sql
`u`.`number` & ?
```
**Result for PostgreSQL:**
```sql
"u"."number" & $1
```
**Result for SQLite:**
```sql
"u"."number" & ?
```

### BitwiseOr
对两个表达式执行按位或运算。
```go
binary := uast.BitwiseOr(uast.Field[int]("u", "number"), uast.Value(0b0010))
```
**Result for MariaDB:**
```sql
`u`.`number` | ?
```
**Result for MsSQL:**
```sql
[u].[number] | @p1
```
**Result for MySQL:**
```sql
`u`.`number` | ?
```
**Result for PostgreSQL:**
```sql
"u"."number" | $1
```
**Result for SQLite:**
```sql
"u"."number" | ?
```

### BitwiseXor
对两个表达式执行按位异或运算。
```go
binary := uast.BitwiseXor(uast.Field[int]("u", "number"), uast.Value(0b0010))
```
**Result for MariaDB:**
```sql
`u`.`number` ^ ?
```
**Result for MsSQL:**
```sql
[u].[number] ^ @p1
```
**Result for MySQL:**
```sql
`u`.`number` ^ ?
```
**Result for PostgreSQL:**
```sql
"u"."number" ^ $1
```
**Result for SQLite:**
```sql
"u"."number" ^ ?
```

### Divide
左表达式除以右表达式。
```go
binary := uast.Divide(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` / ?
```
**Result for MsSQL:**
```sql
[u].[number] / @p1
```
**Result for MySQL:**
```sql
`u`.`number` / ?
```
**Result for PostgreSQL:**
```sql
"u"."number" / $1
```
**Result for SQLite:**
```sql
"u"."number" / ?
```

### Minus
左表达式减去右表达式。
```go
binary := uast.Minus(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` - ?
```
**Result for MsSQL:**
```sql
[u].[number] - @p1
```
**Result for MySQL:**
```sql
`u`.`number` - ?
```
**Result for PostgreSQL:**
```sql
"u"."number" - $1
```
**Result for SQLite:**
```sql
"u"."number" - ?
```

### Modulo
返回左表达式除以右表达式的余数。
```go
binary := uast.Modulo(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` % ?
```
**Result for MsSQL:**
```sql
[u].[number] % @p1
```
**Result for MySQL:**
```sql
`u`.`number` % ?
```
**Result for PostgreSQL:**
```sql
"u"."number" % $1
```
**Result for SQLite:**
```sql
"u"."number" % ?
```

### Multiply
左表达式乘以右表达式。
```go
binary := uast.Multiply(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` * ?
```
**Result for MsSQL:**
```sql
[u].[number] * @p1
```
**Result for MySQL:**
```sql
`u`.`number` * ?
```
**Result for PostgreSQL:**
```sql
"u"."number" * $1
```
**Result for SQLite:**
```sql
"u"."number" * ?
```

### Plus
左表达式加上右表达式。
```go
binary := uast.Plus(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` + ?
```
**Result for MsSQL:**
```sql
[u].[number] + @p1
```
**Result for MySQL:**
```sql
`u`.`number` + ?
```
**Result for PostgreSQL:**
```sql
"u"."number" + $1
```
**Result for SQLite:**
```sql
"u"."number" + ?
```

### ShiftLeft
对左表达式执行按位左移，移动位数由右表达式指定。
```go
binary := uast.ShiftLeft(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` << ?
```
**Result for MsSQL:**
```sql
[u].[number] << @p1
```
**Result for MySQL:**
```sql
`u`.`number` << ?
```
**Result for PostgreSQL:**
```sql
"u"."number" << $1
```
**Result for SQLite:**
```sql
"u"."number" << ?
```

### ShiftRight
对左表达式执行按位右移，移动位数由右表达式指定。
```go
binary := uast.ShiftRight(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` >> ?
```
**Result for MsSQL:**
```sql
[u].[number] >> @p1
```
**Result for MySQL:**
```sql
`u`.`number` >> ?
```
**Result for PostgreSQL:**
```sql
"u"."number" >> $1
```
**Result for SQLite:**
```sql
"u"."number" >> ?
```

## exprComparison
### Between
检查左表达式是否落在 `valueStart` 和 `valueEnd` 定义的范围内（含）。
```go
comparison := uast.Between(uast.Field[int]("u", "number"), uast.Value(0), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` BETWEEN ? AND ?
```
**Result for MsSQL:**
```sql
[u].[number] BETWEEN @p1 AND @p2
```
**Result for MySQL:**
```sql
`u`.`number` BETWEEN ? AND ?
```
**Result for PostgreSQL:**
```sql
"u"."number" BETWEEN $1 AND $2
```
**Result for SQLite:**
```sql
"u"."number" BETWEEN ? AND ?
```

### Equal
比较两个表达式是否相等（`=`）。
```go
comparison := uast.Equal(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` = ?
```
**Result for MsSQL:**
```sql
[u].[number] = @p1
```
**Result for MySQL:**
```sql
`u`.`number` = ?
```
**Result for PostgreSQL:**
```sql
"u"."number" = $1
```
**Result for SQLite:**
```sql
"u"."number" = ?
```

### Exists
检查子查询是否返回任何行。如果至少存在一行则返回 `true`。
```go
comparison := uast.Exists(uast.Subquery[int](uast.NewSelect(uast.ConstIntOne()).From(uast.NewTable("users").As("u"))))
```
**Result for MariaDB:**
```sql
EXISTS (SELECT 1 FROM `users` AS `u`)
```
**Result for MsSQL:**
```sql
EXISTS (SELECT 1 FROM [users] AS [u])
```
**Result for MySQL:**
```sql
EXISTS (SELECT 1 FROM `users` AS `u`)
```
**Result for PostgreSQL:**
```sql
EXISTS (SELECT 1 FROM "users" AS "u")
```
**Result for SQLite:**
```sql
EXISTS (SELECT 1 FROM "users" AS "u")
```

### Greater
比较左表达式是否大于右表达式（`>`）。
```go
comparison := uast.Greater(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` > ?
```
**Result for MsSQL:**
```sql
[u].[number] > @p1
```
**Result for MySQL:**
```sql
`u`.`number` > ?
```
**Result for PostgreSQL:**
```sql
"u"."number" > $1
```
**Result for SQLite:**
```sql
"u"."number" > ?
```

### GreaterEqual
比较左表达式是否大于或等于右表达式（`>=`）。
```go
comparison := uast.GreaterEqual(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` >= ?
```
**Result for MsSQL:**
```sql
[u].[number] >= @p1
```
**Result for MySQL:**
```sql
`u`.`number` >= ?
```
**Result for PostgreSQL:**
```sql
"u"."number" >= $1
```
**Result for SQLite:**
```sql
"u"."number" >= ?
```

### ILike
执行不区分大小写的模式匹配比较。右表达式应包含带有 `%`（任意序列）和 `_`（单个字符）通配符的模式。
```go
comparison := uast.ILike(uast.Field[string]("u", "string"), uast.Value("%ivan%"))
```
**Result for MariaDB:**
```sql
LOWER(`u`.`string`) LIKE LOWER(?)
```
**Result for MsSQL:**
```sql
LOWER([u].[string]) LIKE LOWER(@p1)
```
**Result for MySQL:**
```sql
LOWER(`u`.`string`) LIKE LOWER(?)
```
**Result for PostgreSQL:**
```sql
"u"."string" ILIKE $1
```
**Result for SQLite:**
```sql
LOWER("u"."string") LIKE LOWER(?)
```

### In
检查左表达式是否匹配右表达式中包含的任何值（通常是子查询或数组）。
```go
comparison := uast.In(uast.Field[string]("u", "string"), uast.Array("active", "pending"))
```
**Result for MariaDB:**
```sql
`u`.`string` IN (?, ?)
```
**Result for MsSQL:**
```sql
[u].[string] IN (@p1, @p2)
```
**Result for MySQL:**
```sql
`u`.`string` IN (?, ?)
```
**Result for PostgreSQL:**
```sql
"u"."string" IN ($1, $2)
```
**Result for SQLite:**
```sql
"u"."string" IN (?, ?)
```

### IsNotNull
检查表达式是否不为 `NULL`。
```go
comparison := uast.IsNotNull(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
`u`.`string` IS NOT NULL
```
**Result for MsSQL:**
```sql
[u].[string] IS NOT NULL
```
**Result for MySQL:**
```sql
`u`.`string` IS NOT NULL
```
**Result for PostgreSQL:**
```sql
"u"."string" IS NOT NULL
```
**Result for SQLite:**
```sql
"u"."string" IS NOT NULL
```

### IsNull
检查表达式是否为 `NULL`。
```go
comparison := uast.IsNull(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
`u`.`string` IS NULL
```
**Result for MsSQL:**
```sql
[u].[string] IS NULL
```
**Result for MySQL:**
```sql
`u`.`string` IS NULL
```
**Result for PostgreSQL:**
```sql
"u"."string" IS NULL
```
**Result for SQLite:**
```sql
"u"."string" IS NULL
```

### Less
比较左表达式是否小于右表达式（`<`）。
```go
comparison := uast.Less(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` < ?
```
**Result for MsSQL:**
```sql
[u].[number] < @p1
```
**Result for MySQL:**
```sql
`u`.`number` < ?
```
**Result for PostgreSQL:**
```sql
"u"."number" < $1
```
**Result for SQLite:**
```sql
"u"."number" < ?
```

### LessEqual
比较左表达式是否小于或等于右表达式（`<=`）。
```go
comparison := uast.LessEqual(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` <= ?
```
**Result for MsSQL:**
```sql
[u].[number] <= @p1
```
**Result for MySQL:**
```sql
`u`.`number` <= ?
```
**Result for PostgreSQL:**
```sql
"u"."number" <= $1
```
**Result for SQLite:**
```sql
"u"."number" <= ?
```

### Like
执行区分大小写的模式匹配比较。右表达式应包含带有 `%` 和 `_` 通配符的模式。
```go
comparison := uast.Like(uast.Field[string]("u", "string"), uast.Value("%ivan%"))
```
**Result for MariaDB:**
```sql
`u`.`string` LIKE ?
```
**Result for MsSQL:**
```sql
[u].[number] LIKE @p1
```
**Result for MySQL:**
```sql
`u`.`string` LIKE ?
```
**Result for PostgreSQL:**
```sql
"u"."string" LIKE $1
```
**Result for SQLite:**
```sql
"u"."string" LIKE ?
```

### NotBetween
检查左表达式是否落在 `valueStart` 和 `valueEnd` 定义的范围之外。
```go
comparison := uast.NotBetween(uast.Field[int]("u", "number"), uast.Value(0), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` NOT BETWEEN ? AND ?
```
**Result for MsSQL:**
```sql
[u].[number] NOT BETWEEN @p1 AND @p2
```
**Result for MySQL:**
```sql
`u`.`number` NOT BETWEEN ? AND ?
```
**Result for PostgreSQL:**
```sql
"u"."number" NOT BETWEEN $1 AND $2
```
**Result for SQLite:**
```sql
"u"."number" NOT BETWEEN ? AND ?
```

### NotEqual
比较两个表达式是否不相等（`!=` 或 `<>`）。
```go
comparison := uast.NotEqual(uast.Field[int]("u", "number"), uast.Value(2))
```
**Result for MariaDB:**
```sql
`u`.`number` != ?
```
**Result for MsSQL:**
```sql
[u].[number] != @p1
```
**Result for MySQL:**
```sql
`u`.`number` != ?
```
**Result for PostgreSQL:**
```sql
"u"."number" != $1
```
**Result for SQLite:**
```sql
"u"."number" != ?
```

### NotExists
检查子查询是否不返回任何行。如果子查询结果为空则返回 `true`。
```go
comparison := uast.NotExists(uast.Subquery[int](uast.NewSelect(uast.ConstIntOne()).From(uast.NewTable("users").As("u"))))
```
**Result for MariaDB:**
```sql
NOT EXISTS (SELECT 1 FROM `users` AS `u`)
```
**Result for MsSQL:**
```sql
NOT EXISTS (SELECT 1 FROM [users] AS [u])
```
**Result for MySQL:**
```sql
NOT EXISTS (SELECT 1 FROM `users` AS `u`)
```
**Result for PostgreSQL:**
```sql
NOT EXISTS (SELECT 1 FROM "users" AS "u")
```
**Result for SQLite:**
```sql
NOT EXISTS (SELECT 1 FROM "users" AS "u")
```

### NotILike
执行否定的不区分大小写的模式匹配比较。
```go
comparison := uast.NotILike(uast.Field[string]("u", "string"), uast.Value("%ivan%"))
```
**Result for MariaDB:**
```sql
LOWER(`u`.`string`) NOT LIKE LOWER(?)
```
**Result for MsSQL:**
```sql
LOWER([u].[string]) NOT LIKE LOWER(@p1)
```
**Result for MySQL:**
```sql
LOWER(`u`.`string`) NOT LIKE LOWER(?)
```
**Result for PostgreSQL:**
```sql
"u"."string" NOT ILIKE $1
```
**Result for SQLite:**
```sql
LOWER("u"."string") NOT LIKE LOWER(?)
```

### NotIn
检查左表达式是否不匹配右表达式中包含的任何值。
```go
comparison := uast.NotIn(uast.Field[string]("u", "string"), uast.Array("active", "pending"))
```
**Result for MariaDB:**
```sql
`u`.`string` NOT IN (?, ?)
```
**Result for MsSQL:**
```sql
[u].[string] NOT IN (@p1, @p2)
```
**Result for MySQL:**
```sql
`u`.`string` NOT IN (?, ?)
```
**Result for PostgreSQL:**
```sql
"u"."string" NOT IN ($1, $2)
```
**Result for SQLite:**
```sql
"u"."string" NOT IN (?, ?)
```

### NotLike
执行否定的区分大小写的模式匹配比较。
```go
comparison := uast.NotLike(uast.Field[string]("u", "string"), uast.Value("%ivan%"))
```
**Result for MariaDB:**
```sql
`u`.`string` NOT LIKE ?
```
**Result for MsSQL:**
```sql
[u].[string] NOT LIKE @p1
```
**Result for MySQL:**
```sql
`u`.`string` NOT LIKE ?
```
**Result for PostgreSQL:**
```sql
"u"."string" NOT LIKE $1
```
**Result for SQLite:**
```sql
"u"."string" NOT LIKE ?
```

## exprConstant
### ConstBoolFalse
返回常量布尔 `FALSE` 表达式。
```go
constant := uast.ConstBoolFalse()
```
**Result for SQL:**
```sql
FALSE
```

### ConstBoolTrue
返回常量布尔 `TRUE` 表达式。
```go
constant := uast.ConstBoolTrue()
```
**Result for SQL:**
```sql
TRUE
```

### ConstFloat32One
返回值为 `1.0` 的 `float32` 常量。
```go
constant := uast.ConstFloat32One()
```
**Result for SQL:**
```sql
1.0
```

### ConstFloat64One
返回值为 `1.000000` 的 `float64` 常量。
```go
constant := uast.ConstFloat64One()
```
**Result for SQL:**
```sql
1.000000
```

### ConstIntOne
返回值为 `1` 的 `int` 常量。
```go
constant := uast.ConstIntOne()
```
**Result for SQL:**
```sql
1
```

### ConstInt8One
返回值为 `1` 的 `int8` 常量。
```go
constant := uast.ConstInt8One()
```
**Result for SQL:**
```sql
1
```

### ConstInt16One
返回值为 `1` 的 `int16` 常量。
```go
constant := uast.ConstInt16One()
```
**Result for SQL:**
```sql
1
```

### ConstInt32One
返回值为 `1` 的 `int32` 常量。
```go
constant := uast.ConstInt32One()
```
**Result for SQL:**
```sql
1
```

### ConstInt64One
返回值为 `1` 的 `int64` 常量。
```go
constant := uast.ConstInt64One()
```
**Result for SQL:**
```sql
1
```

### ConstStringDefault
返回值为 `DEFAULT` 的 `string` 常量。
```go
constant := uast.ConstStringDefault()
```
**Result for SQL:**
```sql
DEFAULT
```

### ConstStringNull
返回值为 `NULL` 的 `string` 常量。
```go
constant := uast.ConstStringNull()
```
**Result for SQL:**
```sql
NULL
```

### ConstUintOne
返回值为 `1` 的 `uint` 常量。
```go
constant := uast.ConstUintOne()
```
**Result for SQL:**
```sql
1
```

### ConstUint8One
返回值为 `1` 的 `uint8` 常量。
```go
constant := uast.ConstUint8One()
```
**Result for SQL:**
```sql
1
```

### ConstUint16One
返回值为 `1` 的 `uint16` 常量。
```go
constant := uast.ConstUint16One()
```
**Result for SQL:**
```sql
1
```

### ConstUint32One
返回值为 `1` 的 `uint32` 常量。
```go
constant := uast.ConstUint32One()
```
**Result for SQL:**
```sql
1
```

### ConstUint64One
返回值为 `1` 的 `uint64` 常量。
```go
constant := uast.ConstUint64One()
```
**Result for SQL:**
```sql
1
```

## exprField
### Field
创建对表列的引用，可选择用表别名限定。这是在表达式中引用数据库列的主要方式。
```go
field := uast.Field[string]("u", "string")
```
**Result for MariaDB:**
```sql
`u`.`string`
```
**Result for MsSQL:**
```sql
[u].[string]
```
**Result for MySQL:**
```sql
`u`.`string`
```
**Result for PostgreSQL:**
```sql
"u"."string"
```
**Result for SQLite:**
```sql
"u"."string"
```

## exprFunction
### Aggregate
#### Avg
返回表达式中所有非 NULL 值的平均值（算术平均）。如果 `distinct` 为 `true`，则仅对不重复的值计算平均值。
```go
function := uast.Avg(uast.Field[int]("u", "number"), false)
functionWithDistinct := uast.Avg(uast.Field[int]("u", "number"), true)
```
**Result for MariaDB:**
```sql
AVG(`u`.`number`)
AVG(DISTINCT `u`.`number`)
```
**Result for MsSQL:**
```sql
AVG([u].[number])
AVG(DISTINCT [u].[number])
```
**Result for MySQL:**
```sql
AVG(`u`.`number`)
AVG(DISTINCT `u`.`number`)
```
**Result for PostgreSQL:**
```sql
AVG("u"."number")
AVG(DISTINCT "u"."number")
```
**Result for SQLite:**
```sql
AVG("u"."number")
AVG(DISTINCT "u"."number")
```

#### BitAnd
返回表达式中所有位的按位与。仅对整数类型有意义。
```go
function := uast.BitAnd(uast.Field[int]("u", "number"), false)
functionWithDistinct := uast.BitAnd(uast.Field[int]("u", "number"), true)
```
**Result for MariaDB:**
```sql
BIT_AND(`u`.`number`)
BIT_AND(DISTINCT `u`.`number`)
```
**Result for MsSQL:**
```sql
BIT_AND([u].[number])
BIT_AND(DISTINCT [u].[number])
```
**Result for MySQL:**
```sql
BIT_AND(`u`.`number`)
BIT_AND(DISTINCT `u`.`number`)
```
**Result for PostgreSQL:**
```sql
BIT_AND("u"."number")
BIT_AND(DISTINCT "u"."number")
```
**Result for SQLite:**
```sql
BIT_AND("u"."number")
BIT_AND(DISTINCT "u"."number")
```

#### BitOr
返回表达式中所有位的按位或。仅对整数类型有意义。
```go
function := uast.BitOr(uast.Field[int]("u", "number"), false)
functionWithDistinct := uast.BitOr(uast.Field[int]("u", "number"), true)
```
**Result for MariaDB:**
```sql
BIT_OR(`u`.`number`)
BIT_OR(DISTINCT `u`.`number`)
```
**Result for MsSQL:**
```sql
BIT_OR([u].[number])
BIT_OR(DISTINCT [u].[number])
```
**Result for MySQL:**
```sql
BIT_OR(`u`.`number`)
BIT_OR(DISTINCT `u`.`number`)
```
**Result for PostgreSQL:**
```sql
BIT_OR("u"."number")
BIT_OR(DISTINCT "u"."number")
```
**Result for SQLite:**
```sql
BIT_OR("u"."number")
BIT_OR(DISTINCT "u"."number")
```

#### BitXor
返回表达式中所有位的按位异或。仅对整数类型有意义。
```go
function := uast.BitXor(uast.Field[int]("u", "number"), false)
functionWithDistinct := uast.BitXor(uast.Field[int]("u", "number"), true)
```
**Result for MariaDB:**
```sql
BIT_XOR(`u`.`number`)
BIT_XOR(DISTINCT `u`.`number`)
```
**Result for MsSQL:**
```sql
BIT_XOR([u].[number])
BIT_XOR(DISTINCT [u].[number])
```
**Result for MySQL:**
```sql
BIT_XOR(`u`.`number`)
BIT_XOR(DISTINCT `u`.`number`)
```
**Result for PostgreSQL:**
```sql
BIT_XOR("u"."number")
BIT_XOR(DISTINCT "u"."number")
```
**Result for SQLite:**
```sql
BIT_XOR("u"."number")
BIT_XOR(DISTINCT "u"."number")
```

#### Count
返回匹配查询的行数，如果提供了表达式，则返回非 NULL 值的数量。当 `distinct` 为 `true` 时，仅计数不重复的值。
```go
function := uast.Count(uast.Field[string]("u", "string"), false)
functionWithDistinct := uast.Count(uast.Field[string]("u", "string"), true)
```
**Result for MariaDB:**
```sql
COUNT(`u`.`string`)
COUNT(DISTINCT `u`.`string`)
```
**Result for MsSQL:**
```sql
COUNT([u].[string])
COUNT(DISTINCT [u].[string])
```
**Result for MySQL:**
```sql
COUNT(`u`.`string`)
COUNT(DISTINCT `u`.`string`)
```
**Result for PostgreSQL:**
```sql
COUNT("u"."string")
COUNT(DISTINCT "u"."string")
```
**Result for SQLite:**
```sql
COUNT("u"."string")
COUNT(DISTINCT "u"."string")
```

#### GroupConcat
将组中的值连接成一个字符串，用默认分隔符（通常是逗号）分隔。`distinct` 标志在连接前删除重复项。
```go
function := uast.GroupConcat(uast.Field[string]("u", "string"), false)
functionWithDistinct := uast.GroupConcat(uast.Field[string]("u", "string"), true)
```
**Result for MariaDB:**
```sql
GROUP_CONCAT(`u`.`string` SEPARATOR ',')
GROUP_CONCAT(DISTINCT `u`.`string` SEPARATOR ',')
```
**Result for MsSQL:**
```sql
GROUP_CONCAT([u].[string], ',')
GROUP_CONCAT(DISTINCT [u].[string], ',')
```
**Result for MySQL:**
```sql
GROUP_CONCAT(`u`.`string` SEPARATOR ',')
GROUP_CONCAT(DISTINCT `u`.`string` SEPARATOR ',')
```
**Result for PostgreSQL:**
```sql
STRING_AGG("u"."string", ',')
STRING_AGG(DISTINCT "u"."string", ',')
```
**Result for SQLite:**
```sql
GROUP_CONCAT("u"."string" SEPARATOR ',')
GROUP_CONCAT(DISTINCT "u"."string" SEPARATOR ',')
```

#### Max
返回组中所有行的表达式的最大值。
```go
function := uast.Max(uast.Field[int]("u", "number"), false)
functionWithDistinct := uast.Max(uast.Field[int]("u", "number"), true)
```
**Result for MariaDB:**
```sql
MAX(`u`.`number`)
MAX(DISTINCT `u`.`number`)
```
**Result for MsSQL:**
```sql
MAX([u].[number])
MAX(DISTINCT [u].[number])
```
**Result for MySQL:**
```sql
MAX(`u`.`number`)
MAX(DISTINCT `u`.`number`)
```
**Result for PostgreSQL:**
```sql
MAX("u"."number")
MAX(DISTINCT "u"."number")
```
**Result for SQLite:**
```sql
MAX("u"."number")
MAX(DISTINCT "u"."number")
```

#### Min
返回组中所有行的表达式的最小值。
```go
function := uast.Min(uast.Field[int]("u", "number"), false)
functionWithDistinct := uast.Min(uast.Field[int]("u", "number"), true)
```
**Result for MariaDB:**
```sql
MIN(`u`.`number`)
MIN(DISTINCT `u`.`number`)
```
**Result for MsSQL:**
```sql
MIN([u].[number])
MIN(DISTINCT [u].[number])
```
**Result for MySQL:**
```sql
MIN(`u`.`number`)
MIN(DISTINCT `u`.`number`)
```
**Result for PostgreSQL:**
```sql
MIN("u"."number")
MIN(DISTINCT "u"."number")
```
**Result for SQLite:**
```sql
MIN("u"."number")
MIN(DISTINCT "u"."number")
```

#### StdDev
返回表达式的总体标准差。
```go
function := uast.StdDev(uast.Field[int]("u", "number"), false)
functionWithDistinct := uast.StdDev(uast.Field[int]("u", "number"), true)
```
**Result for MariaDB:**
```sql
STDDEV(`u`.`number`)
STDDEV(DISTINCT `u`.`number`)
```
**Result for MsSQL:**
```sql
STDEV([u].[number])
STDEV(DISTINCT [u].[number])
```
**Result for MySQL:**
```sql
STDDEV(`u`.`number`)
STDDEV(DISTINCT `u`.`number`)
```
**Result for PostgreSQL:**
```sql
STDDEV_SAMP("u"."number")
STDDEV_SAMP(DISTINCT "u"."number")
```
**Result for SQLite:**
```sql
STDEV("u"."number")
STDEV(DISTINCT "u"."number")
```

#### Sum
返回表达式中所有值的总和。如果 `distinct` 为 `true`，则仅对不重复的值求和。
```go
function := uast.Sum(uast.Field[int]("u", "number"), false)
functionWithDistinct := uast.Sum(uast.Field[int]("u", "number"), true)
```
**Result for MariaDB:**
```sql
SUM(`u`.`number`)
SUM(DISTINCT `u`.`number`)
```
**Result for MsSQL:**
```sql
SUM([u].[number])
SUM(DISTINCT [u].[number])
```
**Result for MySQL:**
```sql
SUM(`u`.`number`)
SUM(DISTINCT `u`.`number`)
```
**Result for PostgreSQL:**
```sql
SUM("u"."number")
SUM(DISTINCT "u"."number")
```
**Result for SQLite:**
```sql
SUM("u"."number")
SUM(DISTINCT "u"."number")
```

#### Variance
返回表达式的总体方差。
```go
function := uast.Variance(uast.Field[int]("u", "number"), false)
functionWithDistinct := uast.Variance(uast.Field[int]("u", "number"), true)
```
**Result for MariaDB:**
```sql
VARIANCE(`u`.`number`)
VARIANCE(DISTINCT `u`.`number`)
```
**Result for MsSQL:**
```sql
VAR([u].[number])
VAR(DISTINCT [u].[number])
```
**Result for MySQL:**
```sql
VARIANCE(`u`.`number`)
VARIANCE(DISTINCT "u"."number")
```
**Result for PostgreSQL:**
```sql
VAR_SAMP("u"."number")
VAR_SAMP(DISTINCT "u"."number")
```
**Result for SQLite:**
```sql
VARIANCE("u"."number")
VARIANCE(DISTINCT "u"."number")
```

### Analytical
#### FirstValue
返回窗口框架第一行的表达式值。需要带有窗口规范的 `OVER` 子句。
```go
function := uast.FirstValue(uast.Field[string]("u", "string")).Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Desc(uast.Field[int]("u", "number"))),
)
```
**Result for MariaDB:**
```sql
FIRST_VALUE(`u`.`string`) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for MsSQL:**
```sql
FIRST_VALUE([u].[string]) OVER (PARTITION BY [u].[id] ORDER BY [u].[number] DESC)
```
**Result for MySQL:**
```sql
FIRST_VALUE(`u`.`string`) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for PostgreSQL:**
```sql
FIRST_VALUE("u"."string") OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```
**Result for SQLite:**
```sql
FIRST_VALUE("u"."string") OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```

#### Lag
返回分区内当前行之前偏移 `offset` 行的表达式值。
```go
function := uast.Lag(uast.Field[int]("u", "number"), 2).Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Asc(uast.Field[time.Time]("u", "date"))),
)
```
**Result for MariaDB:**
```sql
LAG(`u`.`number`, 2) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`date` ASC)
```
**Result for MsSQL:**
```sql
LAG([u].[number], 2) OVER (PARTITION BY [u].[id] ORDER BY [u].[date] ASC)
```
**Result for MySQL:**
```sql
LAG(`u`.`number`, 2) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`date` ASC)
```
**Result for PostgreSQL:**
```sql
LAG("u"."number", 2) OVER (PARTITION BY "u"."id" ORDER BY "u"."date" ASC)
```
**Result for SQLite:**
```sql
LAG("u"."number", 2) OVER (PARTITION BY "u"."id" ORDER BY "u"."date" ASC)
```

#### LastValue
返回窗口框架最后一行的表达式值。
```go
function := uast.LastValue(uast.Field[string]("u", "string")).Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Asc(uast.Field[int]("u", "number"))),
    uast.RowsBetween("CURRENT ROW", "UNBOUNDED FOLLOWING"),
)
```
**Result for MariaDB:**
```sql
LAST_VALUE(`u`.`string`) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` ASC ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING)
```
**Result for MsSQL:**
```sql
LAST_VALUE([u].[string]) OVER (PARTITION BY [u].[id] ORDER BY [u].[number] ASC ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING)
```
**Result for MySQL:**
```sql
LAST_VALUE(`u`.`string`) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` ASC ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING)
```
**Result for PostgreSQL:**
```sql
LAST_VALUE("u"."string") OVER (PARTITION BY "u"."id" ORDER BY "u"."number" ASC ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING)
```
**Result for SQLite:**
```sql
LAST_VALUE("u"."string") OVER (PARTITION BY "u"."id" ORDER BY "u"."number" ASC ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING)
```

#### Lead
返回分区内当前行之后偏移 `offset` 行的表达式值。
```go
function := uast.Lead(uast.Field[int]("u", "number"), 2).Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Asc(uast.Field[time.Time]("u", "date"))),
)
```
**Result for MariaDB:**
```sql
LEAD(`u`.`number`, 2) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`date` ASC)
```
**Result for MsSQL:**
```sql
LEAD([u].[number], 2) OVER (PARTITION BY [u].[id] ORDER BY [u].[date] ASC)
```
**Result for MySQL:**
```sql
LEAD(`u`.`number`, 2) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`date` ASC)
```
**Result for PostgreSQL:**
```sql
LEAD("u"."number", 2) OVER (PARTITION BY "u"."id" ORDER BY "u"."date" ASC)
```
**Result for SQLite:**
```sql
LEAD("u"."number", 2) OVER (PARTITION BY "u"."id" ORDER BY "u"."date" ASC)
```

#### NthValue
返回窗口框架第 `n` 行的表达式值。
```go
function := uast.NthValue(uast.Field[string]("u", "string"), 2).Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Desc(uast.Field[int]("u", "number"))),
    uast.RowsBetween("UNBOUNDED PRECEDING", "CURRENT ROW"),
)
```
**Result for MariaDB:**
```sql
NTH_VALUE(`u`.`string`, 2) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW)
```
**Result for MsSQL:**
```sql
NTH_VALUE([u].[string], 2) OVER (PARTITION BY [u].[id] ORDER BY [u].[number] DESC ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW)
```
**Result for MySQL:**
```sql
NTH_VALUE(`u`.`string`, 2) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW)
```
**Result for PostgreSQL:**
```sql
NTH_VALUE("u"."string", 2) OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW)
```
**Result for SQLite:**
```sql
NTH_VALUE("u"."string", 2) OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW)
```

### Condition
#### Case
计算 `WHEN`-`THEN` 对列表，并为第一个为真的 `WHEN` 返回 `THEN` 表达式。如果没有条件为真，则返回 `ELSE` 表达式（如果提供），否则返回 `NULL`。
```go
pairs := uast.CaseIf(
    uast.CasePair(
        uast.Less(uast.Field[int]("u", "number"), uast.Value(2)),
        uast.Value("old"),
    ),
)
elseExpr := uast.CaseElse(uast.Value("new"))
function := uast.Case(pairs, elseExpr)
```
**Result for MariaDB:**
```sql
CASE WHEN `u`.`number` < ? THEN ? ELSE ? END
```
**Result for MsSQL:**
```sql
CASE WHEN [u].[number] < @p1 THEN @p2 ELSE @p3 END
```
**Result for MySQL:**
```sql
CASE WHEN `u`.`number` < ? THEN ? ELSE ? END
```
**Result for PostgreSQL:**
```sql
CASE WHEN "u"."number" < $1 THEN $2 ELSE $3 END
```
**Result for SQLite:**
```sql
CASE WHEN "u"."number" < ? THEN ? ELSE ? END
```

#### Coalesce
返回提供列表中的第一个非 NULL 表达式。用于提供回退值。
```go
function := uast.Coalesce(uast.Field[time.Time]("u", "createat"), uast.Field[time.Time]("u", "updateat"))
```
**Result for MariaDB:**
```sql
COALESCE(`u`.`createat`, `u`.`updateat`)
```
**Result for MsSQL:**
```sql
COALESCE([u].[createat], [u].[updateat])
```
**Result for MySQL:**
```sql
COALESCE(`u`.`createat`, `u`.`updateat`)
```
**Result for PostgreSQL:**
```sql
COALESCE("u"."createat", "u"."updateat")
```
**Result for SQLite:**
```sql
COALESCE("u"."createat", "u"."updateat")
```

#### Greatest
返回提供表达式列表中的最大值。
```go
function := uast.Greatest(uast.Field[time.Time]("u", "createat"), uast.Field[time.Time]("u", "updateat"))
```
**Result for MariaDB:**
```sql
GREATEST(`u`.`createat`, `u`.`updateat`)
```
**Result for MsSQL:**
```sql
GREATEST([u].[createat], [u].[updateat])
```
**Result for MySQL:**
```sql
GREATEST(`u`.`createat`, `u`.`updateat`)
```
**Result for PostgreSQL:**
```sql
GREATEST("u"."createat", "u"."updateat")
```
**Result for SQLite:**
```sql
GREATEST("u"."createat", "u"."updateat")
```

#### Least
返回提供表达式列表中的最小值。
```go
function := uast.Least(uast.Field[time.Time]("u", "createat"), uast.Field[time.Time]("u", "updateat"))
```
**Result for MariaDB:**
```sql
LEAST(`u`.`createat`, `u`.`updateat`)
```
**Result for MsSQL:**
```sql
LEAST([u].[createat], [u].[updateat])
```
**Result for MySQL:**
```sql
LEAST(`u`.`createat`, `u`.`updateat`)
```
**Result for PostgreSQL:**
```sql
LEAST("u"."createat", "u"."updateat")
```
**Result for SQLite:**
```sql
LEAST("u"."createat", "u"."updateat")
```

#### NullIf
如果两个表达式相等，则返回 `NULL`；否则返回第一个表达式。
```go
function := uast.NullIf(uast.Field[time.Time]("u", "createat"), uast.Field[time.Time]("u", "updateat"))
```
**Result for MariaDB:**
```sql
NULLIF(`u`.`createat`, `u`.`updateat`)
```
**Result for MsSQL:**
```sql
NULLIF([u].[createat], [u].[updateat])
```
**Result for MySQL:**
```sql
NULLIF(`u`.`createat`, `u`.`updateat`)
```
**Result for PostgreSQL:**
```sql
NULLIF("u"."createat", "u"."updateat")
```
**Result for SQLite:**
```sql
NULLIF("u"."createat", "u"."updateat")
```

### Convert
#### Cast
将表达式转换为指定的数据类型。
```go
function := uast.Cast(uast.Field[int]("u", "number"), uast.TypeString)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS CHAR)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS NVARCHAR)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS CHAR)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS VARCHAR)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

#### CharLength
返回字符串表达式中的字符数。
```go
function := uast.CharLength(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
CHAR_LENGTH(`u`.`string`)
```
**Result for MsSQL:**
```sql
CHAR_LENGTH([u].[string])
```
**Result for MySQL:**
```sql
CHAR_LENGTH(`u`.`string`)
```
**Result for PostgreSQL:**
```sql
CHAR_LENGTH("u"."string")
```
**Result for SQLite:**
```sql
CHAR_LENGTH("u"."string")
```

#### DateFormat
根据指定的格式掩码格式化日期时间表达式。
```go
function := uast.DateFormat(uast.Field[time.Time]("u", "createat"), uast.Value("%Y-%m-%d"))
```
**Result for MariaDB:**
```sql
DATE_FORMAT(`u`.`createat`, '%Y-%m-%d')
```
**Result for MsSQL:**
```sql
FORMAT([u].[createat], '%Y-%m-%d')
```
**Result for MySQL:**
```sql
DATE_FORMAT(`u`.`createat`, '%Y-%m-%d')
```
**Result for PostgreSQL:**
```sql
TO_CHAR("u"."createat", '%Y-%m-%d')
```
**Result for SQLite:**
```sql
STRFTIME("u"."createat", '%Y-%m-%d')
```

#### Degrees
将角度从弧度转换为度数。
```go
function := uast.Degrees(uast.Field[int]("u", "number"))
```
**Result for MariaDB:**
```sql
DEGREES(`u`.`number`)
```
**Result for MsSQL:**
```sql
DEGREES([u].[number])
```
**Result for MySQL:**
```sql
DEGREES(`u`.`number`)
```
**Result for PostgreSQL:**
```sql
DEGREES("u"."number")
```
**Result for SQLite:**
```sql
DEGREES("u"."number")
```

#### Length
返回字符串表达式的字节长度。
```go
function := uast.Length(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
LENGTH(`u`.`string`)
```
**Result for MsSQL:**
```sql
LEN([u].[string])
```
**Result for MySQL:**
```sql
LENGTH(`u`.`string`)
```
**Result for PostgreSQL:**
```sql
LENGTH("u"."string")
```
**Result for SQLite:**
```sql
LENGTH("u"."string")
```

#### Position
返回子字符串在字符串中首次出现的起始位置。
```go
function := uast.Position(uast.Field[string]("u", "string"), uast.Value("old"))
```
**Result for MariaDB:**
```sql
POSITION(? IN `u`.`string`)
```
**Result for MsSQL:**
```sql
CHARINDEX(@p1, [u].[string])
```
**Result for MySQL:**
```sql
POSITION(? IN `u`.`string`)
```
**Result for PostgreSQL:**
```sql
POSITION($1 IN "u"."string")
```
**Result for SQLite:**
```sql
POSITION(? IN "u"."string")
```

#### Radians
将角度从度数转换为弧度。
```go
function := uast.Radians(uast.Field[int]("u", "number"))
```
**Result for MariaDB:**
```sql
RADIANS(`u`.`number`)
```
**Result for MsSQL:**
```sql
RADIANS([u].[number])
```
**Result for MySQL:**
```sql
RADIANS(`u`.`number`)
```
**Result for PostgreSQL:**
```sql
RADIANS("u"."number")
```
**Result for SQLite:**
```sql
RADIANS("u"."number")
```

### Date and time
#### CurDate
返回当前日期（不含时间）。
```go
function := uast.CurDate()
```
**Result for MariaDB:**
```sql
CURDATE()
```
**Result for MsSQL:**
```sql
CAST(GETDATE() AS DATE)
```
**Result for MySQL:**
```sql
CURDATE()
```
**Result for PostgreSQL:**
```sql
CURRENT_DATE
```
**Result for SQLite:**
```sql
DATE('now')
```

#### CurTime
返回当前时间（不含日期）。
```go
function := uast.CurTime()
```
**Result for MariaDB:**
```sql
CURTIME()
```
**Result for MsSQL:**
```sql
CAST(GETDATE() AS TIME)
```
**Result for MySQL:**
```sql
CURTIME()
```
**Result for PostgreSQL:**
```sql
CURRENT_TIME
```
**Result for SQLite:**
```sql
TIME('now')
```

#### DateAdd
将时间/日期间隔添加到日期时间表达式，并返回结果日期时间。
```go
function := uast.DateAdd(uast.Field[time.Time]("u", "createat"), uast.Value("2 DAY"))
```
**Result for MariaDB:**
```sql
DATE_ADD(`u`.`createat`, INTERVAL 2 DAY)
```
**Result for MsSQL:**
```sql
DATEADD(DAY, 2, [u].[createat])
```
**Result for MySQL:**
```sql
DATE_ADD(`u`.`createat`, INTERVAL 2 DAY)
```
**Result for PostgreSQL:**
```sql
("u"."createat" + INTERVAL '2 DAY')
```
**Result for SQLite:**
```sql
DATETIME("u"."createat", '+2 DAY')
```

#### DateDiff
返回两个日期时间表达式之间的天数差（`datetimeEnd` - `datetimeStart`）。
```go
function := uast.DateDiff(uast.Field[time.Time]("u", "updateat"), uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
DATEDIFF(`u`.`updateat`, `u`.`createat`)
```
**Result for MsSQL:**
```sql
DATEDIFF([u].[updateat], [u].[createat])
```
**Result for MySQL:**
```sql
DATEDIFF(`u`.`updateat`, `u`.`createat`)
```
**Result for PostgreSQL:**
```sql
DATE_PART('day', "u"."updateat" - "u"."createat")
```
**Result for SQLite:**
```sql
DATEDIFF("u"."updateat", "u"."createat")
```

#### DateSub
从日期时间表达式中减去时间/日期间隔，并返回结果日期时间。
```go
function := uast.DateSub(uast.Field[time.Time]("u", "createat"), uast.Value("2 DAY"))
```
**Result for MariaDB:**
```sql
DATE_SUB(`u`.`createat`, INTERVAL 2 DAY)
```
**Result for MsSQL:**
```sql
DATEADD(DAY, -2, [u].[createat])
```
**Result for MySQL:**
```sql
DATE_SUB(`u`.`createat`, INTERVAL 2 DAY)
```
**Result for PostgreSQL:**
```sql
("u"."createat" - INTERVAL '2 DAY')
```
**Result for SQLite:**
```sql
DATETIME("u"."createat", '-2 DAY')
```

#### Day
从日期时间表达式中提取月份中的日期（1–31）。
```go
function := uast.Day(uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
DAY(`u`.`createat`)
```
**Result for MsSQL:**
```sql
DAY([u].[createat])
```
**Result for MySQL:**
```sql
DAY(`u`.`createat`)
```
**Result for PostgreSQL:**
```sql
EXTRACT(DAY FROM "u"."createat")
```
**Result for SQLite:**
```sql
DAY("u"."createat")
```

#### DayName
返回给定日期时间表达式的星期名称（例如 'Monday', 'Tuesday'）。
```go
function := uast.DayName(uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
DAYNAME(`u`.`createat`)
```
**Result for MsSQL:**
```sql
DATENAME(WEEKDAY, [u].[createat])
```
**Result for MySQL:**
```sql
DAYNAME(`u`.`createat`)
```
**Result for PostgreSQL:**
```sql
TO_CHAR("u"."createat", 'Day')
```
**Result for SQLite:**
```sql
STRFTIME('%w', "u"."createat")
```

#### Hour
从日期时间表达式中提取小时（0–23）。
```go
function := uast.Hour(uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
HOUR(`u`.`createat`)
```
**Result for MsSQL:**
```sql
DATEPART(HOUR, [u].[createat])
```
**Result for MySQL:**
```sql
HOUR(`u`.`createat`)
```
**Result for PostgreSQL:**
```sql
EXTRACT(HOUR FROM "u"."createat")
```
**Result for SQLite:**
```sql
HOUR("u"."createat")
```

#### Minute
从日期时间表达式中提取分钟（0–59）。
```go
function := uast.Minute(uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
MINUTE(`u`.`createat`)
```
**Result for MsSQL:**
```sql
DATEPART(MINUTE, [u].[createat])
```
**Result for MySQL:**
```sql
MINUTE(`u`.`createat`)
```
**Result for PostgreSQL:**
```sql
EXTRACT(MINUTE FROM "u"."createat")
```
**Result for SQLite:**
```sql
MINUTE("u"."createat")
```

#### Month
从日期时间表达式中提取月份（1–12）。
```go
function := uast.Month(uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
MONTH(`u`.`createat`)
```
**Result for MsSQL:**
```sql
MONTH([u].[createat])
```
**Result for MySQL:**
```sql
MONTH(`u`.`createat`)
```
**Result for PostgreSQL:**
```sql
EXTRACT(MONTH FROM "u"."createat")
```
**Result for SQLite:**
```sql
MONTH("u"."createat")
```

#### MonthName
返回给定日期时间表达式的月份名称（例如 'January', 'February'）。
```go
function := uast.MonthName(uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
MONTHNAME(`u`.`createat`)
```
**Result for MsSQL:**
```sql
DATENAME(MONTH, [u].[createat])
```
**Result for MySQL:**
```sql
MONTHNAME(`u`.`createat`)
```
**Result for PostgreSQL:**
```sql
TO_CHAR("u"."createat", 'Month')
```
**Result for SQLite:**
```sql
STRFTIME('%m', "u"."createat")
```

#### Now
返回当前日期和时间。
```go
function := uast.Now()
```
**Result for MariaDB:**
```sql
NOW()
```
**Result for MsSQL:**
```sql
GETDATE()
```
**Result for MySQL:**
```sql
NOW()
```
**Result for PostgreSQL:**
```sql
CURRENT_TIMESTAMP
```
**Result for SQLite:**
```sql
DATETIME('now')
```

#### Quarter
从日期时间表达式中提取季度（1–4）。
```go
function := uast.Quarter(uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
QUARTER(`u`.`createat`)
```
**Result for MsSQL:**
```sql
DATEPART(QUARTER, [u].[createat])
```
**Result for MySQL:**
```sql
QUARTER(`u`.`createat`)
```
**Result for PostgreSQL:**
```sql
EXTRACT(QUARTER FROM "u"."createat")
```
**Result for SQLite:**
```sql
QUARTER("u"."createat")
```

#### Second
从日期时间表达式中提取秒数（0–59）。
```go
function := uast.Second(uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
SECOND(`u`.`createat`)
```
**Result for MsSQL:**
```sql
DATEPART(SECOND, [u].[createat])
```
**Result for MySQL:**
```sql
SECOND(`u`.`createat`)
```
**Result for PostgreSQL:**
```sql
EXTRACT(SECOND FROM "u"."createat")
```
**Result for SQLite:**
```sql
SECOND("u"."createat")
```

#### TimeAdd
将时间间隔添加到时间/日期时间表达式，并返回结果时间。
```go
function := uast.TimeAdd(uast.Field[time.Time]("u", "createat"), uast.Value("2 HOUR"))
```
**Result for MariaDB:**
```sql
TIME_ADD(`u`.`createat`, '2 HOUR')
```
**Result for MsSQL:**
```sql
DATEADD(HOUR, 2, [u].[createat])
```
**Result for MySQL:**
```sql
TIME_ADD(`u`.`createat`, '2 HOUR')
```
**Result for PostgreSQL:**
```sql
("u"."createat" + INTERVAL '2 HOUR')
```
**Result for SQLite:**
```sql
TIME("u"."createat", '+2 HOUR')
```

#### TimeDiff
返回两个时间/日期时间表达式之间的差值（`timeEnd` - `timeStart`）。
```go
function := uast.TimeDiff(uast.Field[time.Time]("u", "updateat"), uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
TIMEDIFF(`u`.`updateat`, `u`.`createat`)
```
**Result for MsSQL:**
```sql
TIMEDIFF([u].[updateat], [u].[createat])
```
**Result for MySQL:**
```sql
TIMEDIFF(`u`.`updateat`, `u`.`createat`)
```
**Result for PostgreSQL:**
```sql
DATE_PART('time', "u"."updateat" - "u"."createat")
```
**Result for SQLite:**
```sql
TIMEDIFF("u"."updateat", "u"."createat")
```

#### TimeSub
从时间/日期时间表达式中减去时间间隔，并返回结果时间。
```go
function := uast.TimeSub(uast.Field[time.Time]("u", "createat"), uast.Value("2 HOUR"))
```
**Result for MariaDB:**
```sql
TIME_SUB(`u`.`createat`, '2 HOUR')
```
**Result for MsSQL:**
```sql
DATEADD(HOUR, -2, [u].[createat])
```
**Result for MySQL:**
```sql
TIME_SUB(`u`.`createat`, '2 HOUR')
```
**Result for PostgreSQL:**
```sql
("u"."createat" - INTERVAL '2 HOUR')
```
**Result for SQLite:**
```sql
TIME("u"."createat", '-2 HOUR')
```

#### Week
从日期时间表达式中提取周数（1–53）。
```go
function := uast.Week(uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
WEEK(`u`.`createat`)
```
**Result for MsSQL:**
```sql
DATEPART(WEEK, [u].[createat])
```
**Result for MySQL:**
```sql
WEEK(`u`.`createat`)
```
**Result for PostgreSQL:**
```sql
EXTRACT(WEEK FROM "u"."createat")
```
**Result for SQLite:**
```sql
WEEK("u"."createat")
```

#### Year
从日期时间表达式中提取年份。
```go
function := uast.Year(uast.Field[time.Time]("u", "createat"))
```
**Result for MariaDB:**
```sql
YEAR(`u`.`createat`)
```
**Result for MsSQL:**
```sql
YEAR([u].[createat])
```
**Result for MySQL:**
```sql
YEAR(`u`.`createat`)
```
**Result for PostgreSQL:**
```sql
EXTRACT(YEAR FROM "u"."createat")
```
**Result for SQLite:**
```sql
YEAR("u"."createat")
```

### Json
#### JsonArray
从给定表达式和可选附加值创建 JSON 数组。
```go
function := uast.JsonArray(
    uast.Field[string]("u", "json"), 
    uast.Value("val1"), 
    uast.Value("val2"),
)
```
**Result for MariaDB:**
```sql
JSON_ARRAY(`u`.`json`, ?, ?)
```
**Result for MsSQL:**
```sql
JSON_ARRAY([u].[json], @p1, @p2)
```
**Result for MySQL:**
```sql
JSON_ARRAY(`u`.`json`, ?, ?)
```
**Result for PostgreSQL:**
```sql
JSON_ARRAY("u"."json", $1, $2)
```
**Result for SQLite:**
```sql
JSON_ARRAY("u"."json", ?, ?)
```

#### JsonArrayAgg
将组中的值聚合到 JSON 数组中。
```go
function := uast.JsonArrayAgg(
    uast.Field[string]("u", "json"),
)
```
**Result for MariaDB:**
```sql
JSON_ARRAYAGG(`u`.`json`)
```
**Result for MsSQL:**
```sql
JSON_ARRAYAGG([u].[json])
```
**Result for MySQL:**
```sql
JSON_ARRAYAGG(`u`.`json`)
```
**Result for PostgreSQL:**
```sql
JSON_AGG("u"."json")
```
**Result for SQLite:**
```sql
JSON_GROUP_ARRAY("u"."json")
```

#### JsonContains
检查 JSON 文档是否包含指定值。
```go
function := uast.JsonContains(
    uast.Field[string]("u", "json"),
    uast.Value(`{"key":"val"}`),
)
```
**Result for MariaDB:**
```sql
JSON_CONTAINS(`u`.`json`, '{"key":"val"}')
```
**Result for MsSQL:**
```text
Not supported
```
**Result for MySQL:**
```sql
JSON_CONTAINS(`u`.`json`, '{"key":"val"}')
```
**Result for PostgreSQL:**
```sql
("u"."json" @> '{"key":"val"}')
```
**Result for SQLite:**
```sql
JSON_CONTAINS("u"."json", '{"key":"val"}')
```

#### JsonExtract
在指定路径从 JSON 文档中提取值。`json` 参数使用 `JsonPath` 和可选的 `JsonKey`/`JsonIndex` 构建。
```go
function := JsonExtract(
    uast.Field[string]("u", "json"), 
    uast.JsonGroup(
        uast.JsonPath(
            uast.JsonKey("parent"), 
            uast.JsonIndex(0), 
            uast.JsonKey("child"),
        ),
    ),
    uast.TypeString,
)
```
**Result for MariaDB:**
```sql
(`u`.`json` ->> '$.parent[0].child')
```
**Result for MsSQL:**
```sql
JSON_VALUE([u].[json], '$.parent[0].child')
```
**Result for MySQL:**
```sql
(`u`.`json` ->> '$.parent[0].child')
```
**Result for PostgreSQL:**
```sql
("u"."json" #>> '{parent,0,child}')
```
**Result for SQLite:**
```sql
("u"."json" ->> '$.parent[0].child')
```

#### JsonObject
从键值对构建 JSON 对象。
```go
function := uast.JsonObject(
    uast.JsonPair(
        uast.JsonKey("key"), 
        uast.Count(uast.Field[string]("u", "json"), false),
    ),
)
```
**Result for MariaDB:**
```sql
JSON_OBJECT('key', COUNT(`u`.`json`))
```
**Result for MsSQL:**
```sql
JSON_OBJECT('key', COUNT([u].[json]))
```
**Result for MySQL:**
```sql
JSON_OBJECT('key', COUNT(`u`.`json`))
```
**Result for PostgreSQL:**
```sql
JSON_BUILD_OBJECT('key', COUNT("u"."json"))
```
**Result for SQLite:**
```sql
JSON_OBJECT('key', COUNT("u"."json"))
```

#### JsonObjectAgg
将组中的键值对聚合到单个 JSON 对象中。
```go
function := uast.JsonObjectAgg(
    uast.Field[string]("u", "json"),
    uast.Field[int]("u", "number"),
)
```
**Result for MariaDB:**
```sql
JSON_OBJECTAGG(`u`.`json`, `u`.`number`)
```
**Result for MsSQL:**
```sql
JSON_OBJECTAGG([u].[json], [u].[number])
```
**Result for MySQL:**
```sql
JSON_OBJECTAGG(`u`.`json`, `u`.`number`)
```
**Result for PostgreSQL:**
```sql
JSON_OBJECT_AGG("u"."json", "u"."number")
```
**Result for SQLite:**
```sql
JSON_GROUP_OBJECT("u"."json", "u"."number")
```

#### JsonRemove
在指定路径从 JSON 文档中删除值。
```go
function := uast.JsonRemove(
    uast.Field[string]("u", "json"),
    uast.JsonGroup(
        uast.JsonPath(
            uast.JsonKey("key1"),
        ),
    ), 
    uast.JsonGroup(
        uast.JsonPath(
            uast.JsonKey("key2"),
        ),
    ),
)
```
**Result for MariaDB:**
```sql
JSON_REMOVE(`u`.`json`, '$.key1', '$.key2')
```
**Result for MsSQL:**
```sql
JSON_MODIFY(JSON_MODIFY([u].[json], '$.key1', NULL), '$.key2', NULL)
```
**Result for MySQL:**
```sql
JSON_REMOVE(`u`.`json`, '$.key1', '$.key2')
```
**Result for PostgreSQL:**
```sql
("u"."json" - '{key1}' - '{key2}')
```
**Result for SQLite:**
```sql
JSON_REMOVE("u"."json", '$.key1', '$.key2')
```

#### JsonSet
在指定路径设置 JSON 文档中的值。如果路径不存在则创建。
```go
function := uast.JsonSet(
    uast.Field[string]("u", "json"),
    uast.JsonGroup(
        uast.JsonPath(
            uast.JsonKey("key1"),
        ), 
        uast.Value("val1"),
    ),
    uast.JsonGroup(
        uast.JsonPath(
            uast.JsonKey("key2"),
        ),
        uast.Value("val2"),
    ),
)
```
**Result for MariaDB:**
```sql
JSON_SET(`u`.`json`, '$.key1', ?, '$.key2', ?)
```
**Result for MsSQL:**
```sql
JSON_MODIFY(JSON_MODIFY([u].[json], '$.key1', @p1), '$.key2', @p2)
```
**Result for MySQL:**
```sql
JSON_SET(`u`.`json`, '$.key1', ?, '$.key2', ?)
```
**Result for PostgreSQL:**
```sql
jsonb_set(jsonb_set("u"."json", '{key1}', $1), '{key2}', $2)
```
**Result for SQLite:**
```sql
JSON_SET("u"."json", '$.key1', ?, '$.key2', ?)
```

#### JsonType
返回 JSON 值的类型（例如 'OBJECT', 'ARRAY', 'STRING', 'INTEGER', 'NULL'）。
```go
function := uast.JsonType(uast.Field[string]("u", "json"))
```
**Result for MariaDB:**
```sql
JSON_TYPE(`u`.`json`)
```
**Result for MsSQL:**
```text
Not supported
```
**Result for MySQL:**
```sql
JSON_TYPE(`u`.`json`)
```
**Result for PostgreSQL:**
```sql
jsonb_typeof("u"."json")
```
**Result for SQLite:**
```sql
JSON_TYPE("u"."json")
```

### Math
#### Abs
返回数值表达式的绝对值（非负值）。
```go
function := uast.Abs(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
ABS(`u`.`x`)
```
**Result for MsSQL:**
```sql
ABS([u].[x])
```
**Result for MySQL:**
```sql
ABS(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
ABS("u"."x")
```
**Result for SQLite:**
```sql
ABS("u"."x")
```

#### ACos
返回表达式的反余弦（逆余弦），以弧度为单位。
```go
function := uast.ACos(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
ACOS(`u`.`x`)
```
**Result for MsSQL:**
```sql
ACOS([u].[x])
```
**Result for MySQL:**
```sql
ACOS(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
ACOS("u"."x")
```
**Result for SQLite:**
```sql
ACOS("u"."x")
```

#### ASin
返回表达式的反正弦（逆正弦），以弧度为单位。
```go
function := uast.ASin(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
ASIN(`u`.`x`)
```
**Result for MsSQL:**
```sql
ASIN([u].[x])
```
**Result for MySQL:**
```sql
ASIN(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
ASIN("u"."x")
```
**Result for SQLite:**
```sql
ASIN("u"."x")
```

#### ATan
返回表达式的反正切（逆正切），以弧度为单位。
```go
function := uast.ATan(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
ATAN(`u`.`x`)
```
**Result for MsSQL:**
```sql
ATAN([u].[x])
```
**Result for MySQL:**
```sql
ATAN(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
ATAN("u"."x")
```
**Result for SQLite:**
```sql
ATAN("u"."x")
```

#### ATan2
返回两个参数（`y`/`x`）商的反正切，使用它们的符号确定象限。
```go
function := uast.ATan2(uast.Field[int]("u", "y"), uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
ATAN2(`u`.`y`, `u`.`x`)
```
**Result for MsSQL:**
```sql
ATAN2([u].[y], [u].[x])
```
**Result for MySQL:**
```sql
ATAN2(`u`.`y`, `u`.`x`)
```
**Result for PostgreSQL:**
```sql
ATAN2("u"."y", "u"."x")
```
**Result for SQLite:**
```sql
ATAN2("u"."y", "u"."x")
```

#### Cbrt
返回数值表达式的立方根。
```go
function := uast.Cbrt(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
CBRT(`u`.`x`)
```
**Result for MsSQL:**
```sql
CBRT([u].[x])
```
**Result for MySQL:**
```sql
CBRT(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
CBRT("u"."x")
```
**Result for SQLite:**
```sql
CBRT("u"."x")
```

#### Ceil
返回不小于参数的最小整数值（向上取整）。
```go
function := uast.Ceil(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
CEILING(`u`.`x`)
```
**Result for MsSQL:**
```sql
CEILING([u].[x])
```
**Result for MySQL:**
```sql
CEILING(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
CEIL("u"."x")
```
**Result for SQLite:**
```sql
CEIL("u"."x")
```

#### Cos
返回表达式的余弦，以弧度为单位。
```go
function := uast.Cos(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
COS(`u`.`x`)
```
**Result for MsSQL:**
```sql
COS([u].[x])
```
**Result for MySQL:**
```sql
COS(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
COS("u"."x")
```
**Result for SQLite:**
```sql
COS("u"."x")
```

#### Exp
返回 `e`（欧拉数，~2.71828）的表达式次幂。
```go
function := uast.Exp(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
EXP(`u`.`x`)
```
**Result for MsSQL:**
```sql
EXP([u].[x])
```
**Result for MySQL:**
```sql
EXP(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
EXP("u"."x")
```
**Result for SQLite:**
```sql
EXP("u"."x")
```

#### Floor
返回不大于参数的最大整数值（向下取整）。
```go
function := uast.Floor(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
FLOOR(`u`.`x`)
```
**Result for MsSQL:**
```sql
FLOOR([u].[x])
```
**Result for MySQL:**
```sql
FLOOR(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
FLOOR("u"."x")
```
**Result for SQLite:**
```sql
FLOOR("u"."x")
```

#### Ln
返回表达式的自然对数（以 `e` 为底）。
```go
function := uast.Ln(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
LN(`u`.`x`)
```
**Result for MsSQL:**
```sql
LN([u].[x])
```
**Result for MySQL:**
```sql
LN(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
LN("u"."x")
```
**Result for SQLite:**
```sql
LN("u"."x")
```

#### Log
返回表达式对指定底数的对数。
```go
function := uast.Log(uast.Field[int]("u", "x"), uast.Value(2))
```
**Result for MariaDB:**
```sql
LOG(`u`.`x`, ?)
```
**Result for MsSQL:**
```sql
LOG([u].[x], @p1)
```
**Result for MySQL:**
```sql
LOG(`u`.`x`, ?)
```
**Result for PostgreSQL:**
```sql
LOG("u"."x", $1)
```
**Result for SQLite:**
```sql
LOG("u"."x", ?)
```

#### Mod
返回第一个表达式除以第二个表达式的余数（模）。
```go
function := uast.Mod(uast.Field[int]("u", "x"), uast.Value(2))
```
**Result for MariaDB:**
```sql
MOD(`u`.`x`, ?)
```
**Result for MsSQL:**
```sql
MOD([u].[x], @p1)
```
**Result for MySQL:**
```sql
MOD(`u`.`x`, ?)
```
**Result for PostgreSQL:**
```sql
MOD("u"."x", $1)
```
**Result for SQLite:**
```sql
MOD("u"."x", ?)
```

#### Pi
返回数学常数 `π`（~3.14159）。
```go
function := uast.Pi()
```
**Result for MariaDB:**
```sql
PI()
```
**Result for MsSQL:**
```sql
PI()
```
**Result for MySQL:**
```sql
PI()
```
**Result for PostgreSQL:**
```sql
PI()
```
**Result for SQLite:**
```sql
PI()
```

#### Power
返回表达式对 exponent 次幂的值。
```go
function := uast.Power(uast.Field[int]("u", "x"), uast.Value(2))
```
**Result for MariaDB:**
```sql
POWER(`u`.`x`, ?)
```
**Result for MsSQL:**
```sql
POWER([u].[x], @p1)
```
**Result for MySQL:**
```sql
POWER(`u`.`x`, ?)
```
**Result for PostgreSQL:**
```sql
POWER("u"."x", $1)
```
**Result for SQLite:**
```sql
POWER("u"."x", ?)
```

#### Rand
返回范围 [0, 1] 内的随机浮点值。
```go
function := uast.Rand()
```
**Result for MariaDB:**
```sql
RAND()
```
**Result for MsSQL:**
```sql
RAND()
```
**Result for MySQL:**
```sql
RAND()
```
**Result for PostgreSQL:**
```sql
RANDOM()
```
**Result for SQLite:**
```sql
RANDOM()
```

#### Round
将表达式四舍五入到指定的小数位数。
```go
function := uast.Round(uast.Field[int]("u", "x"), uast.Value(2))
```
**Result for MariaDB:**
```sql
ROUND(`u`.`x`, ?)
```
**Result for MsSQL:**
```sql
ROUND([u].[x], @p1)
```
**Result for MySQL:**
```sql
ROUND(`u`.`x`, ?)
```
**Result for PostgreSQL:**
```sql
ROUND("u"."x", $1)
```
**Result for SQLite:**
```sql
ROUND("u"."x", ?)
```

#### Sin
返回表达式的正弦，以弧度为单位。
```go
function := uast.Sin(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
SIN(`u`.`x`)
```
**Result for MsSQL:**
```sql
SIN([u].[x])
```
**Result for MySQL:**
```sql
SIN(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
SIN("u"."x")
```
**Result for SQLite:**
```sql
SIN("u"."x")
```

#### Sqrt
返回表达式的平方根。
```go
function := uast.Sqrt(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
SQRT(`u`.`x`)
```
**Result for MsSQL:**
```sql
SQRT([u].[x])
```
**Result for MySQL:**
```sql
SQRT(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
SQRT("u"."x")
```
**Result for SQLite:**
```sql
SQRT("u"."x")
```

#### Tan
返回表达式的正切，以弧度为单位。
```go
function := uast.Tan(uast.Field[int]("u", "x"))
```
**Result for MariaDB:**
```sql
TAN(`u`.`x`)
```
**Result for MsSQL:**
```sql
TAN([u].[x])
```
**Result for MySQL:**
```sql
TAN(`u`.`x`)
```
**Result for PostgreSQL:**
```sql
TAN("u"."x")
```
**Result for SQLite:**
```sql
TAN("u"."x")
```

#### Trunc
将数值表达式截断到指定的小数位数（不进行四舍五入）。
```go
function := uast.Trunc(uast.Field[int]("u", "x"), uast.Value(2))
```
**Result for MariaDB:**
```sql
TRUNCATE(`u`.`x`, ?)
```
**Result for MsSQL:**
```sql
ROUND([u].[x], @p1, 1)
```
**Result for MySQL:**
```sql
TRUNCATE(`u`.`x`, ?)
```
**Result for PostgreSQL:**
```sql
TRUNC("u"."x", $1)
```
**Result for SQLite:**
```sql
TRUNC("u"."x", ?)
```

### Ranking
#### CumeDist
返回分区内值的累积分布（在当前行之前或与当前行相等的行数比率）。必须与 `OVER` 子句一起使用。
```go
function := uast.CumeDist().Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Desc(uast.Field[int]("u", "number"))),
)
```
**Result for MariaDB:**
```sql
CUME_DIST() OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for MsSQL:**
```sql
CUME_DIST() OVER (PARTITION BY [u].[id] ORDER BY [u].[number] DESC)
```
**Result for MySQL:**
```sql
CUME_DIST() OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for PostgreSQL:**
```sql
CUME_DIST() OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```
**Result for SQLite:**
```sql
CUME_DIST() OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```

#### DenseRank
返回无间隙的行排名。相等值的行获得相同的排名，下一个排名是紧接着的下一个整数。需要 `OVER`。
```go
function := uast.DenseRank().Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Desc(uast.Field[int]("u", "number"))),
)
```
**Result for MariaDB:**
```sql
DENSE_RANK() OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for MsSQL:**
```sql
DENSE_RANK() OVER (PARTITION BY [u].[id] ORDER BY [u].[number] DESC)
```
**Result for MySQL:**
```sql
DENSE_RANK() OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for PostgreSQL:**
```sql
DENSE_RANK() OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```
**Result for SQLite:**
```sql
DENSE_RANK() OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```

#### NTile
将分区内的行划分为 `n` 个近似相等的组，并返回每行的组号（1 到 `n`）。
```go
function := uast.NTile(2).Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Desc(uast.Field[int]("u", "number"))),
)
```
**Result for MariaDB:**
```sql
NTILE(2) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for MsSQL:**
```sql
NTILE(2) OVER (PARTITION BY [u].[id] ORDER BY [u].[number] DESC)
```
**Result for MySQL:**
```sql
NTILE(2) OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for PostgreSQL:**
```sql
NTILE(2) OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```
**Result for SQLite:**
```sql
NTILE(2) OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```

#### PercentRank
返回分区内行的百分位排名（范围 0 到 1）。第一行的排名始终为 0。需要 `OVER`。
```go
function := uast.PercentRank().Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Desc(uast.Field[int]("u", "number"))),
)
```
**Result for MariaDB:**
```sql
PERCENT_RANK() OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for MsSQL:**
```sql
PERCENT_RANK() OVER (PARTITION BY [u].[id] ORDER BY [u].[number] DESC)
```
**Result for MySQL:**
```sql
PERCENT_RANK() OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for PostgreSQL:**
```sql
PERCENT_RANK() OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```
**Result for SQLite:**
```sql
PERCENT_RANK() OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```

#### Rank
返回有间隙的行排名。相等值获得相同排名，下一个不同值跳过排名。需要 `OVER`。
```go
function := uast.Rank().Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Desc(uast.Field[int]("u", "number"))),
)
```
**Result for MariaDB:**
```sql
RANK() OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for MsSQL:**
```sql
RANK() OVER (PARTITION BY [u].[id] ORDER BY [u].[number] DESC)
```
**Result for MySQL:**
```sql
RANK() OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for PostgreSQL:**
```sql
RANK() OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```
**Result for SQLite:**
```sql
RANK() OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```

#### RowNumber
为分区内的每一行分配一个唯一的序号，从 1 开始。顺序决定编号序列。
```go
function := uast.RowNumber().Over(
    uast.PartitionBy(uast.Field[int64]("u", "id")),
    uast.OrderBy(uast.Desc(uast.Field[int]("u", "number"))),
)
```
**Result for MariaDB:**
```sql
ROW_NUMBER() OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for MsSQL:**
```sql
ROW_NUMBER() OVER (PARTITION BY [u].[id] ORDER BY [u].[number] DESC)
```
**Result for MySQL:**
```sql
ROW_NUMBER() OVER (PARTITION BY `u`.`id` ORDER BY `u`.`number` DESC)
```
**Result for PostgreSQL:**
```sql
ROW_NUMBER() OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```
**Result for SQLite:**
```sql
ROW_NUMBER() OVER (PARTITION BY "u"."id" ORDER BY "u"."number" DESC)
```

### String
#### Concat
将两个或多个字符串表达式连接成一个字符串。`NULL` 参数在大多数方言中被视为空字符串。
```go
function := uast.Concat(uast.Field[string]("u", "string"), uast.Value("old"), uast.Value("new"))
```
**Result for MariaDB:**
```sql
CONCAT(`u`.`string`, ?, ?)
```
**Result for MsSQL:**
```sql
CONCAT([u].[string], @p1, @p2)
```
**Result for MySQL:**
```sql
CONCAT(`u`.`string`, ?, ?)
```
**Result for PostgreSQL:**
```sql
CONCAT("u"."string", $1, $2)
```
**Result for SQLite:**
```sql
CONCAT("u"."string", ?, ?)
```

#### ConcatWs
用指定的分隔符连接两个或多个字符串表达式。跳过 `NULL` 参数。
```go
function := uast.ConcatWs(uast.Value("_"), uast.Field[string]("u", "string"), uast.Value("old"),uast.Value("new"))
```
**Result for MariaDB:**
```sql
CONCAT_WS(?, `u`.`string`, ?, ?)
```
**Result for MsSQL:**
```sql
CONCAT_WS(@p1, [u].[string], @p2, @p3)
```
**Result for MySQL:**
```sql
CONCAT_WS(?, `u`.`string`, ?, ?)
```
**Result for PostgreSQL:**
```sql
CONCAT_WS($1, "u"."string", $2, $3)
```
**Result for SQLite:**
```sql
CONCAT_WS(?, "u"."string", ?, ?)
```

#### LeftString
返回字符串表达式最左边的 `count` 个字符。
```go
function := uast.LeftString(uast.Field[string]("u", "string"), uast.Value(2))
```
**Result for MariaDB:**
```sql
LEFT(`u`.`string`, ?)
```
**Result for MsSQL:**
```sql
LEFT([u].[string], @p1)
```
**Result for MySQL:**
```sql
LEFT(`u`.`string`, ?)
```
**Result for PostgreSQL:**
```sql
LEFT("u"."string", $1)
```
**Result for SQLite:**
```sql
LEFT("u"."string", ?)
```

#### Lower
将字符串表达式转换为小写。
```go
function := uast.Lower(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
LOWER(`u`.`string`)
```
**Result for MsSQL:**
```sql
LOWER([u].[string])
```
**Result for MySQL:**
```sql
LOWER(`u`.`string`)
```
**Result for PostgreSQL:**
```sql
LOWER("u"."string")
```
**Result for SQLite:**
```sql
LOWER("u"."string")
```

#### LPad
用指定的分隔符在左侧填充字符串表达式，使其总长度达到 `count` 个字符。
```go
function := uast.LPad(uast.Field[string]("u", "string"), uast.Value(2), uast.Value(","))
```
**Result for MariaDB:**
```sql
LPAD(`u`.`string`, ?, ?)
```
**Result for MsSQL:**
```sql
LPAD([u].[string], @p1, @p2)
```
**Result for MySQL:**
```sql
LPAD(`u`.`string`, ?, ?)
```
**Result for PostgreSQL:**
```sql
LPAD("u"."string", $1, $2)
```
**Result for SQLite:**
```sql
LPAD("u"."string", ?, ?)
```

#### LTrim
删除字符串表达式的前导空格。
```go
function := uast.LTrim(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
LTRIM(`u`.`string`)
```
**Result for MsSQL:**
```sql
LTRIM([u].[string])
```
**Result for MySQL:**
```sql
LTRIM(`u`.`string`)
```
**Result for PostgreSQL:**
```sql
LTRIM("u"."string")
```
**Result for SQLite:**
```sql
LTRIM("u"."string")
```

#### Repeat
将字符串表达式重复 `count` 次。
```go
function := uast.Repeat(uast.Field[string]("u", "string"), uast.Value(2))
```
**Result for MariaDB:**
```sql
REPEAT(`u`.`string`, ?)
```
**Result for MsSQL:**
```sql
REPEAT([u].[string], @p1)
```
**Result for MySQL:**
```sql
REPEAT(`u`.`string`, ?)
```
**Result for PostgreSQL:**
```sql
REPEAT("u"."string", $1)
```
**Result for SQLite:**
```sql
REPEAT("u"."string", ?)
```

#### Replace
将字符串中所有出现的子字符串替换为新的子字符串。
```go
function := uast.Replace(uast.Field[string]("u", "string"), uast.Value("old"), uast.Value("new"))
```
**Result for MariaDB:**
```sql
REPLACE(`u`.`string`, ?, ?)
```
**Result for MsSQL:**
```sql
REPLACE([u].[string], @p1, @p2)
```
**Result for MySQL:**
```sql
REPLACE(`u`.`string`, ?, ?)
```
**Result for PostgreSQL:**
```sql
REPLACE("u"."string", $1, $2)
```
**Result for SQLite:**
```sql
REPLACE("u"."string", ?, ?)
```

#### Reverse
反转字符串表达式中的字符。
```go
function := uast.Reverse(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
REVERSE(`u`.`string`)
```
**Result for MsSQL:**
```sql
REVERSE([u].[string])
```
**Result for MySQL:**
```sql
REVERSE(`u`.`string`)
```
**Result for PostgreSQL:**
```sql
REVERSE("u"."string")
```
**Result for SQLite:**
```sql
REVERSE("u"."string")
```

#### RightString
返回字符串表达式最右边的 `count` 个字符。
```go
function := uast.RightString(uast.Field[string]("u", "string"), uast.Value(2))
```
**Result for MariaDB:**
```sql
RIGHT(`u`.`string`, ?)
```
**Result for MsSQL:**
```sql
RIGHT([u].[string], @p1)
```
**Result for MySQL:**
```sql
RIGHT(`u`.`string`, ?)
```
**Result for PostgreSQL:**
```sql
RIGHT("u"."string", $1)
```
**Result for SQLite:**
```sql
RIGHT("u"."string", ?)
```

#### RPad
用指定的分隔符在右侧填充字符串表达式，使其总长度达到 `count` 个字符。
```go
function := uast.RPad(uast.Field[string]("u", "string"), uast.Value(2), uast.Value(","))
```
**Result for MariaDB:**
```sql
RPAD(`u`.`string`, ?, ?)
```
**Result for MsSQL:**
```sql
RPAD([u].[string], @p1, @p2)
```
**Result for MySQL:**
```sql
RPAD(`u`.`string`, ?, ?)
```
**Result for PostgreSQL:**
```sql
RPAD("u"."string", $1, $2)
```
**Result for SQLite:**
```sql
RPAD("u"."string", ?, ?)
```

#### RTrim
删除字符串表达式的尾部空格。
```go
function := uast.RTrim(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
RTRIM(`u`.`string`)
```
**Result for MsSQL:**
```sql
RTRIM([u].[string])
```
**Result for MySQL:**
```sql
RTRIM(`u`.`string`)
```
**Result for PostgreSQL:**
```sql
RTRIM("u"."string")
```
**Result for SQLite:**
```sql
RTRIM("u"."string")
```

#### SubString
从字符串表达式中提取子字符串，从 `startPos`（基于 1）开始，长度为 `lengthStr` 个字符。
```go
function := uast.SubString(uast.Field[string]("u", "string"), uast.Value(0), uast.Value(2))
```
**Result for MariaDB:**
```sql
SUBSTRING(`u`.`string`, ?, ?)
```
**Result for MsSQL:**
```sql
SUBSTRING([u].[string], @p1, @p2)
```
**Result for MySQL:**
```sql
SUBSTRING(`u`.`string`, ?, ?)
```
**Result for PostgreSQL:**
```sql
SUBSTRING("u"."string", $1, $2)
```
**Result for SQLite:**
```sql
SUBSTRING("u"."string", ?, ?)
```

#### Trim
删除字符串表达式的前导和尾部空格。
```go
function := uast.Trim(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
TRIM(`u`.`string`)
```
**Result for MsSQL:**
```sql
TRIM([u].[string])
```
**Result for MySQL:**
```sql
TRIM(`u`.`string`)
```
**Result for PostgreSQL:**
```sql
TRIM("u"."string")
```
**Result for SQLite:**
```sql
TRIM("u"."string")
```

#### Upper
将字符串表达式转换为大写。
```go
function := uast.Upper(uast.Field[string]("u", "string"))
```
**Result for MariaDB:**
```sql
UPPER(`u`.`string`)
```
**Result for MsSQL:**
```sql
UPPER([u].[string])
```
**Result for MySQL:**
```sql
UPPER(`u`.`string`)
```
**Result for PostgreSQL:**
```sql
UPPER("u"."string")
```
**Result for SQLite:**
```sql
UPPER("u"."string")
```

## exprLiteral
### Literal
将原始字面量值直接嵌入生成的 SQL 字符串（不参数化）。请谨慎使用 — 值按原样写入。对于用户提供的数据，请优先使用 `Value`。
```go
literal := uast.Literal("%Y-%m-%d")
```
**Result for SQL:**
```sql
'%Y-%m-%d'
```

## exprLogical
### And
通过逻辑 `AND` 组合多个条件。要使组合表达式为真，所有条件都必须为真。
```go
logical := uast.And(
    uast.Equal(uast.Field[string]("u", "string"), uast.Value("active")),
    uast.Greater(uast.Field[int]("u", "number"), uast.Value(2)),
)
```
**Result for MariaDB:**
```sql
(`u`.`string` = ? AND `u`.`number` > ?)
```
**Result for MsSQL:**
```sql
([u].[string] = @p1 AND [u].[number] > @p2)
```
**Result for MySQL:**
```sql
(`u`.`string` = ? AND `u`.`number` > ?)
```
**Result for PostgreSQL:**
```sql
("u"."string" = $1 AND "u"."number" > $2)
```
**Result for SQLite:**
```sql
("u"."string" = ? AND "u"."number" > ?)
```

### Or
通过逻辑 `OR` 组合多个条件。要使组合表达式为真，至少有一个条件为真。
```go
logical := uast.Or(
    uast.Equal(uast.Field[string]("u", "string"), uast.Value("active")),
    uast.Greater(uast.Field[int]("u", "number"), uast.Value(2)),
)
```
**Result for MariaDB:**
```sql
(`u`.`string` = ? OR `u`.`number` > ?)
```
**Result for MsSQL:**
```sql
([u].[string] = @p1 OR [u].[number] > @p2)
```
**Result for MySQL:**
```sql
(`u`.`string` = ? OR `u`.`number` > ?)
```
**Result for PostgreSQL:**
```sql
("u"."string" = $1 OR "u"."number" > $2)
```
**Result for SQLite:**
```sql
("u"."string" = ? OR "u"."number" > ?)
```

## exprSubquery
### Subquery
将 `SELECT` 语句包装为类型化表达式，可用于比较（`In`、`Exists`、`Equal` 等）或作为 `SELECT` 子句中的列。泛型参数 `u` 指定子查询返回的单个列的标量类型。
```go
subquery := uast.Subquery[int64](uast.NewSelect(uast.Field[int64]("u", "id")).From(uast.NewTable("users").As("u")))
```
**Result for MariaDB:**
```sql
(SELECT `u`.`id` FROM `users` AS `u`)
```
**Result for MsSQL:**
```sql
(SELECT [u].[id] FROM [users] AS [u])
```
**Result for MySQL:**
```sql
(SELECT `u`.`id` FROM `users` AS `u`)
```
**Result for PostgreSQL:**
```sql
(SELECT "u"."id" FROM "users" AS "u")
```
**Result for SQLite:**
```sql
(SELECT "u"."id" FROM "users" AS "u")
```

## exprValue
### Value
将 Go 值包装为参数化表达式。该值不会直接插入 SQL 字符串中 — 而是生成一个占位符（`?`、`$1` 等），并将该值附加到 `Build()` 返回的参数切片中。这是传递用户提供的数据并防止 SQL 注入的安全方式。
支持的类型：`bool`、`float32`、`float64`、`int`、`int8`、`int16`、`int32`、`int64`、`uint`、`uint8`、`uint16`、`uint32`、`uint64`、`string`、`time.Time`。
```go
var data string = "ivan"
value := uast.Value(data)
```
**Result for MariaDB:**
```sql
?
```
**Result for MsSQL:**
```sql
@p1
```
**Result for MySQL:**
```sql
?
```
**Result for PostgreSQL:**
```sql
$1
```
**Result for SQLite:**
```sql
?
```