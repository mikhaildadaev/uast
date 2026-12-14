---
outline: deep
---

# API / Core / Options

::: info **Info**
This page covers all configuration options: `clauseGroupBy`, `clauseHaving`, `clauseJoin`, `clauseOrderBy`, `clausePagination`, `clauseReturning`, `clauseSet`, `clauseUnions`, `clauseValues`, `clauseWhere`, `clauseWith`, `exprArray`, `exprBinary`, `exprComparison`, `exprConstant`, `exprField`, `exprFunction`, `exprLiteral`, `exprLogical`, `exprSubquery`, `exprValue`. Each option is shown with a working code example and expected SQL output.
:::

## clauseGroupBy
Adds a GROUP BY clause to group rows by specified columns or expressions.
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
Adds a HAVING clause to filter groups. Used with GROUP BY to filter aggregated results.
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
Adds a CROSS JOIN to the statement. Returns the Cartesian product of both tables.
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
Adds a FULL JOIN to the statement. Returns all rows from both tables, with NULLs where there is no match.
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
Adds a FULL OUTER JOIN to the statement. Returns all rows from both tables, with NULLs where there is no match.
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
Adds an INNER JOIN to the statement. Returns rows that have matching values in both tables.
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
Adds a LEFT JOIN to the statement. Returns all rows from the left table, and matching rows from the right table.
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
Adds a LEFT OUTER JOIN to the statement. Returns all rows from the left table, and matching rows from the right table.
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
Adds a RIGHT JOIN to the statement. Returns all rows from the right table, and matching rows from the left table. Not supported by SQLite.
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
Adds a RIGHT OUTER JOIN to the statement. Returns all rows from the right table, and matching rows from the left table. Not supported by SQLite.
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
Specifies ascending sort order (smallest first, A-to-Z). Used for sorting rows in a query or within a window function.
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
Specifies descending sort order (largest first, Z-to-A). Used for sorting rows in a query or within a window function.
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
Specifies pagination for a SELECT statement using `Pagination(limit, offset)`. The `limit` sets the maximum number of rows to return. The `offset` specifies the number of rows to skip before returning results. The rendering order and syntax adapts to each dialect automatically.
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
Adds a RETURNING clause to return modified rows. Supported by MariaDB, PostgreSQL, and SQLite. MySQL does not support this clause natively.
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
Specifies columns and their new values using `Assign` to associate columns with values. Supports multiple pairs for updating multiple columns.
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
Combines results from multiple SELECT statements. UNION returns distinct rows.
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
Combines results from multiple SELECT statements. UNION ALL returns all rows, including duplicates.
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
Combines results from multiple SELECT statements. EXCEPT returns distinct rows from the first query that are not in the second.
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
Combines results from multiple SELECT statements. INTERSECT returns distinct rows that are common to both queries.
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
Specifies values for insertion using `Pair` to associate columns with values. Columns are automatically inferred from the pairs.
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
Adds an upsert clause to INSERT ... VALUES using `Upsert`. Associates columns with values.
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
Adds a WHERE clause to filter rows before grouping or aggregation. Accepts comparison expressions, logical operators, and subqueries.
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
Adds a norecursive Common Table Expression (CTE) to the statement using `WithN`. Columns are aliased via the variadic string arguments.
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
Adds a recursive Common Table Expression (CTE) to the statement using `WithR`. Requires a `Unions` clause with `UnionAll` to define the recursive step.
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
Constructs an array expression for use in SQL queries.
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
Performs a bitwise AND operation between two expressions.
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
Performs a bitwise OR operation between two expressions.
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
Performs a bitwise XOR operation between two expressions.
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
Divides the left expression by the right expression.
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
Subtracts the right expression from the left expression.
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
Returns the remainder of dividing the left expression by the right expression.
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
Multiplies the left expression by the right expression.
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
Adds the left expression to the right expression.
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
Performs a bitwise left shift on the left expression by the number of bits specified in the right expression.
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
Performs a bitwise right shift on the left expression by the number of bits specified in the right expression.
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
Checks if the left expression falls within the range defined by `valueStart` and `valueEnd` (inclusive).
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
Compares two expressions for equality (`=`).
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
Checks if the subquery returns any rows. Returns `true` if at least one row exists.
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
Compares if the left expression is greater than the right expression (`>`).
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
Compares if the left expression is greater than or equal to the right expression (`>=`).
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
Performs a case-insensitive pattern matching comparison. The right expression should contain a pattern with `%` (any sequence) and `_` (single character) wildcards.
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
Checks if the left expression matches any value contained within the right expression (typically a subquery or array).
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
Checks if the expression is not `NULL`.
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
Checks if the expression is `NULL`.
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
Compares if the left expression is less than the right expression (`<`).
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
Compares if the left expression is less than or equal to the right expression (`<=`).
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
Performs a case-sensitive pattern matching comparison. The right expression should contain a pattern with `%` and `_` wildcards.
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
Checks if the left expression falls outside the range defined by `valueStart` and `valueEnd`.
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
Compares two expressions for inequality (`!=` or `<>`).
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
Checks if the subquery returns no rows. Returns `true` if the subquery result is empty.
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
Performs a negated case-insensitive pattern matching comparison.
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
Checks if the left expression does not match any value contained within the right expression.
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
Performs a negated case-sensitive pattern matching comparison.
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
Returns a constant boolean `FALSE` expression.
```go
constant := uast.ConstBoolFalse()
```
**Result for SQL:**
```sql
FALSE
```

### ConstBoolTrue
Returns a constant boolean `TRUE` expression.
```go
constant := uast.ConstBoolTrue()
```
**Result for SQL:**
```sql
TRUE
```

### ConstFloat32One
Returns a constant `float32` value of `1.0`. 
```go
constant := uast.ConstFloat32One()
```
**Result for SQL:**
```sql
1.0
```

### ConstFloat64One
Returns a constant `float64` value of `1.000000`.
```go
constant := uast.ConstFloat64One()
```
**Result for SQL:**
```sql
1.000000
```

### ConstIntOne
Returns a constant `int` value of `1`.
```go
constant := uast.ConstIntOne()
```
**Result for SQL:**
```sql
1
```

### ConstInt8One
Returns a constant `int8` value of `1`.
```go
constant := uast.ConstInt8One()
```
**Result for SQL:**
```sql
1
```

### ConstInt16One
Returns a constant `int16` value of `1`.
```go
constant := uast.ConstInt16One()
```
**Result for SQL:**
```sql
1
```

### ConstInt32One
Returns a constant `int32` value of `1`.
```go
constant := uast.ConstInt32One()
```
**Result for SQL:**
```sql
1
```

### ConstInt64One
Returns a constant `int64` value of `1`.
```go
constant := uast.ConstInt64One()
```
**Result for SQL:**
```sql
1
```

### ConstStringDefault
Returns a constant `string` value of `DEFAULT`.
```go
constant := uast.ConstStringDefault()
```
**Result for SQL:**
```sql
DEFAULT
```

### ConstStringNull
Returns a constant `string` value of `NULL`.
```go
constant := uast.ConstStringNull()
```
**Result for SQL:**
```sql
NULL
```

### ConstUintOne
Returns a constant `uint` value of `1`.
```go
constant := uast.ConstUintOne()
```
**Result for SQL:**
```sql
1
```

### ConstUint8One
Returns a constant `uint8` value of `1`.
```go
constant := uast.ConstUint8One()
```
**Result for SQL:**
```sql
1
```

### ConstUint16One
Returns a constant `uint16` value of `1`.
```go
constant := uast.ConstUint16One()
```
**Result for SQL:**
```sql
1
```

### ConstUint32One
Returns a constant `uint32` value of `1`.
```go
constant := uast.ConstUint32One()
```
**Result for SQL:**
```sql
1
```

### ConstUint64One
Returns a constant `uint64` value of `1`.
```go
constant := uast.ConstUint64One()
```
**Result for SQL:**
```sql
1
```

## exprField
### Field
Creates a reference to a table column, optionally qualified with a table alias. This is the primary way to reference database columns in expressions.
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
Returns the average (arithmetic mean) of all non-NULL values in the expression. If `distinct` is `true`, the average is calculated over distinct values only.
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
Returns the bitwise AND of all bits in the expression. Only meaningful for integer types.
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
Returns the bitwise OR of all bits in the expression. Only meaningful for integer types.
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
Returns the bitwise XOR of all bits in the expression. Only meaningful for integer types.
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
Returns the number of rows matching the query, or the number of non-NULL values if an expression is provided. When `distinct` is `true`, counts only distinct values.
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
Concatenates values from a group into a single string, separated by a default delimiter (typically a comma). The `distinct` flag removes duplicates before concatenation.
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
Returns the maximum value of the expression across all rows in the group.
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
Returns the minimum value of the expression across all rows in the group.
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
Returns the population standard deviation of the expression.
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
Returns the sum of all values in the expression. If `distinct` is `true`, sums only distinct values.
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
Returns the population variance of the expression.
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
VARIANCE(DISTINCT `u`.`number`)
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
Returns the value of the expression from the first row of the window frame. Requires an `OVER` clause with window specification.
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
Returns the value of the expression from a row that is `offset` rows before the current row within the partition.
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
Returns the value of the expression from the last row of the window frame.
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
Returns the value of the expression from a row that is `offset` rows after the current row within the partition.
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
Returns the value of the expression from the `n-th` row of the window frame.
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
Evaluates a list of `WHEN`-`THEN` pairs and returns the `THEN` expression for the first true WHEN. If no condition is true, returns the `ELSE` expression if provided, or `NULL`.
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
Returns the first non-NULL expression from the provided list. Useful for providing fallback values.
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
Returns the largest value from the provided list of expressions.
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
Returns the smallest value from the provided list of expressions.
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
Returns `NULL` if the two expressions are equal; otherwise returns the first expression.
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
Converts an expression to a specified data type.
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
Returns the number of characters in a string expression.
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
Formats a datetime expression according to a specified format mask.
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
Converts an angle from radians to degrees.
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
Returns the byte length of a string expression.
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
Returns the starting position of the first occurrence of a substring within a string.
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
Converts an angle from degrees to radians.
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
Returns the current date (without time).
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
Returns the current time (without date).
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
Adds a time/date interval to a datetime expression and returns the resulting datetime.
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
Returns the difference in days between two datetime expressions (`datetimeEnd` - `datetimeStart`).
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
Subtracts a time/date interval from a datetime expression and returns the resulting datetime.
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
Extracts the day of the month (1–31) from a datetime expression.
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
Returns the name of the weekday (e.g., 'Monday', 'Tuesday') for a given datetime expression.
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
Extracts the hour (0–23) from a datetime expression.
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
Extracts the minute (0–59) from a datetime expression.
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
Extracts the month (1–12) from a datetime expression.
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
Returns the name of the month (e.g., 'January', 'February') for a given datetime expression.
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
Returns the current date and time.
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
Extracts the quarter (1–4) from a datetime expression.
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
Extracts the second (0–59) from a datetime expression.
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
Adds a time interval to a time/datetime expression and returns the resulting time.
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
Returns the difference between two time/datetime expressions (`timeEnd` - `timeStart`).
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
Subtracts a time interval from a time/datetime expression and returns the resulting time.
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
Extracts the week number (1–53) from a datetime expression.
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
Extracts the year from a datetime expression.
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
Creates a JSON array from the given expression and optional additional values.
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
Aggregates values from a group into a JSON array.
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
Checks whether a JSON document contains a specified value.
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
Extracts a value from a JSON document at the specified path. The `json` parameter is built with `JsonPath` and optional `JsonKey`/`JsonIndex`.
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
Builds a JSON object from key-value pairs.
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
Aggregates key-value pairs from a group into a single JSON object.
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
Removes a value from a JSON document at the specified path(s).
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
Sets a value in a JSON document at the specified path(s). Creates the path if it does not exist.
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
Returns the JSON type of a JSON value (e.g., 'OBJECT', 'ARRAY', 'STRING', 'INTEGER', 'NULL').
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
Returns the absolute (non-negative) value of a numeric expression.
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
Returns the arc cosine (inverse cosine) of the expression, in radians.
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
Returns the arc sine (inverse sine) of the expression, in radians.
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
Returns the arc tangent (inverse tangent) of the expression, in radians.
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
Returns the arc tangent of the quotient of its two arguments (`y`/`x`), using their signs to determine the quadrant.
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
Returns the cube root of a numeric expression.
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
Returns the smallest integer value not less than the argument (rounds up).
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
Returns the cosine of the expression, where the expression is in radians.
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
Returns `e` (Euler's number, ~2.71828) raised to the power of the expression.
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
Returns the largest integer value not greater than the argument (rounds down).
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
Returns the natural logarithm (base `e`) of the expression.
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
Returns the logarithm of the expression to the specified base.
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
Returns the remainder (modulo) of the division of the first expression by the second.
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
Returns the mathematical constant `π` (~3.14159).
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
Returns the expression raised to the power of the exponent.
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
Returns a random floating-point value in the range [0, 1].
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
Rounds the expression to the specified number of decimal places.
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
Returns the sine of the expression, where the expression is in radians.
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
Returns the square root of the expression.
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
Returns the tangent of the expression, where the expression is in radians.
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
Truncates the numeric expression to the specified number of decimal places (without rounding).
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
Returns the cumulative distribution of a value within a partition (the ratio of rows that come before or are peers with the current row). Must be used with an `OVER` clause.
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
Returns the rank of a row without gaps. Rows with equal values receive the same rank, and the next rank is the immediate next integer. Requires `OVER`.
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
Divides the rows within a partition into `n` approximately equal groups and returns the group number (1 through `n`) for each row.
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
Returns the percentile rank of a row within a partition (range 0 to 1). Rank of first row is always 0. Requires `OVER`.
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
Returns the rank of a row with gaps. Equal values receive the same rank, and the next distinct value skips ahead. Requires `OVER`.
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
Assigns a unique sequential integer to each row within the partition, starting from 1. Order determines the numbering sequence.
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
Concatenates two or more string expressions into a single string. `NULL` arguments are treated as empty strings in most dialects.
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
Concatenates two or more string expressions with a specified separator between them. Skips `NULL` arguments.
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
Returns the leftmost `count` characters from a string expression.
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
Converts a string expression to lowercase.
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
Left-pads a string expression with the specified separator to a total length of `count` characters.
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
Removes leading spaces from a string expression.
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
Repeats a string expression `count` times.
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
Replaces all occurrences of a substring in a string with a new substring.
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
Reverses the characters in a string expression.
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
Returns the rightmost `count` characters from a string expression.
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
Right-pads a string expression with the specified separator to a total length of `count` characters.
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
Removes trailing spaces from a string expression.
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
Extracts a substring from a string expression starting at `startPos` (1-based) for `lengthStr` characters.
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
Removes both leading and trailing spaces from a string expression.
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
Converts a string expression to uppercase.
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
Embeds a raw literal value directly into the generated SQL string (not parameterized). Use with caution — values are written as-is. Prefer `Value` for user-supplied data.
```go
literal := uast.Literal("%Y-%m-%d")
```
**Result for SQL:**
```sql
'%Y-%m-%d'
```

## exprLogical
### And
Combines multiple conditions with a logical `AND`. All conditions must be true for the combined expression to be true.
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
Combines multiple conditions with a logical `OR`. At least one condition must be true for the combined expression to be true.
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
Wraps a `SELECT` statement as a typed expression that can be used in comparisons (`In`, `Exists`, `Equal`, etc.) or as a column in a `SELECT` clause. The generic parameter `u` specifies the scalar type of the single column returned by the subquery.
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
Wraps a Go value as a parameterized expression. The value is NOT inserted into the SQL string directly — instead, a placeholder (`?`, `$1`, etc.) is generated and the value is appended to the arguments slice returned by `Build()`. This is the safe way to pass user-supplied data and prevents SQL injection. 
Supported types: `bool`, `float32`, `float64`, `int`, `int8`, `int16`, `int32`, `int64`, `uint`, `uint8`, `uint16`, `uint32`, `uint64`, `string`, `time.Time`.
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