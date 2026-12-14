---
outline: deep
---

# API / Core / Опции

::: info **Информация**
Эта страница охватывает все параметры конфигурации: `clauseGroupBy`, `clauseHaving`, `clauseJoin`, `clauseOrderBy`, `clausePagination`, `clauseReturning`, `clauseSet`, `clauseUnions`, `clauseValues`, `clauseWhere`, `clauseWith`, `exprArray`, `exprBinary`, `exprComparison`, `exprConstant`, `exprField`, `exprFunction`, `exprLiteral`, `exprLogical`, `exprSubquery`, `exprValue`. Каждый параметр показан с рабочим примером кода и ожидаемым выводом SQL.
:::

## clauseGroupBy
Добавляет оператор GROUP BY для группировки строк по указанным колонкам или выражениям.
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
Добавляет оператор HAVING для фильтрации групп. Используется с GROUP BY для фильтрации агрегированных результатов.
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
Добавляет CROSS JOIN к запросу. Возвращает декартово произведение обеих таблиц.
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
Добавляет FULL JOIN к запросу. Возвращает все строки из обеих таблиц, с NULL там, где нет совпадений.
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
Добавляет FULL OUTER JOIN к запросу. Возвращает все строки из обеих таблиц, с NULL там, где нет совпадений.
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
Добавляет INNER JOIN к запросу. Возвращает строки, имеющие совпадающие значения в обеих таблицах.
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
Добавляет LEFT JOIN к запросу. Возвращает все строки из левой таблицы и совпадающие строки из правой таблицы.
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
Добавляет LEFT OUTER JOIN к запросу. Возвращает все строки из левой таблицы и совпадающие строки из правой таблицы.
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
Добавляет RIGHT JOIN к запросу. Возвращает все строки из правой таблицы и совпадающие строки из левой таблицы. Не поддерживается SQLite.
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
Добавляет RIGHT OUTER JOIN к запросу. Возвращает все строки из правой таблицы и совпадающие строки из левой таблицы. Не поддерживается SQLite.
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
Указывает порядок сортировки по возрастанию (сначала наименьшие, от А до Я). Используется для сортировки строк в запросе или в рамках оконной функции.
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
Указывает порядок сортировки по убыванию (сначала наибольшие, от Я до А). Используется для сортировки строк в запросе или в рамках оконной функции.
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
Определяет пагинацию для оператора SELECT с помощью `Pagination(limit, offset)`. `limit` задаёт максимальное количество возвращаемых строк. `offset` указывает количество строк, которые нужно пропустить перед возвратом результатов. Порядок отрисовки и синтаксис автоматически адаптируются к каждому диалекту.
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
Добавляет оператор RETURNING для возврата изменённых строк. Поддерживается MariaDB, PostgreSQL и SQLite. MySQL не поддерживает этот оператор.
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
Указывает колонки и их новые значения с помощью `Assign` для связывания колонок со значениями. Поддерживает несколько пар для обновления нескольких колонок.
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
Объединяет результаты нескольких операторов SELECT. UNION возвращает уникальные строки.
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
Объединяет результаты нескольких операторов SELECT. UNION ALL возвращает все строки, включая дубликаты.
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
Объединяет результаты нескольких операторов SELECT. EXCEPT возвращает уникальные строки из первого запроса, которых нет во втором.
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
Объединяет результаты нескольких операторов SELECT. INTERSECT возвращает уникальные строки, общие для обоих запросов.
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
Указывает значения для вставки с помощью `Pair` для связывания колонок со значениями. Колонки автоматически определяются из пар.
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
Добавляет оператор upsert к INSERT ... VALUES с помощью `Upsert`. Связывает колонки со значениями.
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
Добавляет оператор WHERE для фильтрации строк перед группировкой или агрегацией. Принимает выражения сравнения, логические операторы и подзапросы.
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
Добавляет нерекурсивное общее табличное выражение (CTE) к запросу с помощью `WithN`. Колонки получают псевдонимы через вариативные строковые аргументы.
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
Добавляет рекурсивное общее табличное выражение (CTE) к запросу с помощью `WithR`. Требует оператор `Unions` с `UnionAll` для определения рекурсивного шага.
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
Создаёт выражение массива для использования в SQL-запросах.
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

## exprBinary
### BitwiseAnd
Выполняет побитовую операцию И между двумя выражениями.
```go
binary := uast.BitwiseAnd(uast.Field[int]("u", "number"), uast.Value(0b0010))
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

### BitwiseOr
Выполняет побитовую операцию ИЛИ между двумя выражениями.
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
Выполняет побитовую операцию исключающего ИЛИ между двумя выражениями.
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
Делит левое выражение на правое.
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
Вычитает правое выражение из левого.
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
Возвращает остаток от деления левого выражения на правое.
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
Умножает левое выражение на правое.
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
Складывает левое выражение с правым.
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
Выполняет побитовый сдвиг влево левого выражения на количество бит, указанное в правом выражении.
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
Выполняет побитовый сдвиг вправо левого выражения на количество бит, указанное в правом выражении.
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
Проверяет, попадает ли левое выражение в диапазон, заданный valueStart и valueEnd (включительно).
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
Сравнивает два выражения на равенство (`=`).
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
Проверяет, возвращает ли подзапрос какие-либо строки. Возвращает `true` если существует хотя бы одна строка.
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
Сравнивает, больше ли левое выражение правого (`>`).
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
Сравнивает, больше или равно ли левое выражение правому (`>=`).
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
Выполняет регистронезависимое сравнение с шаблоном. Правое выражение должно содержать шаблон с `%` (любая последовательность) и `_` (один символ).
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
Проверяет, соответствует ли левое выражение любому значению, содержащемуся в правом выражении (обычно подзапрос или массив).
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
Проверяет, что выражение не `NULL`.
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
Проверяет, что выражение является `NULL`.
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
Сравнивает, меньше ли левое выражение правого (`<`).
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
Сравнивает, меньше или равно ли левое выражение правому (`<=`).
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
Выполняет регистрозависимое сравнение с шаблоном. Правое выражение должно содержать шаблон с `%` и `_`.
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
Проверяет, находится ли левое выражение вне диапазона, заданного `valueStart` и `valueEnd`.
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
Сравнивает два выражения на неравенство (`!=` or `<>`).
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
Проверяет, что подзапрос не возвращает строк. Возвращает `true` если результат подзапроса пуст.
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
Выполняет отрицательное регистронезависимое сравнение с шаблоном.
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
Проверяет, что левое выражение не соответствует ни одному значению, содержащемуся в правом выражении.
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
Выполняет отрицательное регистрозависимое сравнение с шаблоном.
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
Возвращает константное булево выражение `FALSE`.
```go
constant := uast.ConstBoolFalse()
```
**Result for SQL:**
```sql
FALSE
```

### ConstBoolTrue
Возвращает константное булево выражение `TRUE`.
```go
constant := uast.ConstBoolTrue()
```
**Result for SQL:**
```sql
TRUE
```

### ConstFloat32One
Возвращает константное значение `float32` равное `1.0`. 
```go
constant := uast.ConstFloat32One()
```
**Result for SQL:**
```sql
1.0
```

### ConstFloat64One
Возвращает константное значение `float64` равное `1.000000`.
```go
constant := uast.ConstFloat64One()
```
**Result for SQL:**
```sql
1.000000
```

### ConstIntOne
Возвращает константное значение `int` равное `1`.
```go
constant := uast.ConstIntOne()
```
**Result for SQL:**
```sql
1
```

### ConstInt8One
Возвращает константное значение `int8` равное `1`.
```go
constant := uast.ConstInt8One()
```
**Result for SQL:**
```sql
1
```

### ConstInt16One
Возвращает константное значение `int16` равное `1`.
```go
constant := uast.ConstInt16One()
```
**Result for SQL:**
```sql
1
```

### ConstInt32One
Возвращает константное значение `int32` равное `1`.
```go
constant := uast.ConstInt32One()
```
**Result for SQL:**
```sql
1
```

### ConstInt64One
Возвращает константное значение `int64` равное `1`.
```go
constant := uast.ConstInt64One()
```
**Result for SQL:**
```sql
1
```

### ConstStringDefault
Возвращает константное значение `string` равное `DEFAULT`.
```go
constant := uast.ConstStringDefault()
```
**Result for SQL:**
```sql
DEFAULT
```

### ConstStringNull
Возвращает константное значение `string` равное `NULL`.
```go
constant := uast.ConstStringNull()
```
**Result for SQL:**
```sql
NULL
```

### ConstUintOne
Возвращает константное значение `uint` равное `1`.
```go
constant := uast.ConstUintOne()
```
**Result for SQL:**
```sql
1
```

### ConstUint8One
Возвращает константное значение `uint8` равное `1`.
```go
constant := uast.ConstUint8One()
```
**Result for SQL:**
```sql
1
```

### ConstUint16One
Возвращает константное значение `uint16` равное `1`.
```go
constant := uast.ConstUint16One()
```
**Result for SQL:**
```sql
1
```

### ConstUint32One
Возвращает константное значение `uint32` равное `1`.
```go
constant := uast.ConstUint32One()
```
**Result for SQL:**
```sql
1
```

### ConstUint64One
Возвращает константное значение `uint64` равное `1`.
```go
constant := uast.ConstUint64One()
```
**Result for SQL:**
```sql
1
```

## exprField
### Field
Создаёт ссылку на колонку таблицы, опционально квалифицированную псевдонимом таблицы. Это основной способ ссылаться на колонки базы данных в выражениях.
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
Возвращает среднее арифметическое всех не-NULL значений в выражении. Если `distinct` равен `true`, среднее вычисляется только по уникальным значениям.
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
Возвращает побитовое И всех битов в выражении. Имеет смысл только для целочисленных типов.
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
Возвращает побитовое ИЛИ всех битов в выражении.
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
Возвращает побитовое исключающее ИЛИ всех битов в выражении.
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
Возвращает количество строк, соответствующих запросу, или количество не-NULL значений, если указано выражение. Когда `distinct` равен `true`, подсчитываются только уникальные значения.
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
Объединяет значения из группы в одну строку, разделённую стандартным разделителем (обычно запятая). Флаг `distinct` удаляет дубликаты перед объединением.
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
Возвращает максимальное значение выражения по всем строкам в группе.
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
Возвращает минимальное значение выражения по всем строкам в группе.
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
Возвращает популяционное стандартное отклонение выражения.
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
Возвращает сумму всех значений в выражении. Если `distinct` равен `true`, суммируются только уникальные значения.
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
Возвращает популяционную дисперсию выражения.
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
Возвращает значение выражения из первой строки оконного фрейма. Требует оператор `OVER` с оконной спецификацией.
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
Возвращает значение выражения из строки, смещённой на `offset` строк назад от текущей строки в рамках раздела.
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
Возвращает значение выражения из последней строки оконного фрейма.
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
Возвращает значение выражения из строки, смещённой на `offset` строк вперёд от текущей строки в рамках раздела.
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
Возвращает значение выражения из `n-й` строки оконного фрейма.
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
Вычисляет список пар `WHEN`-`THEN` и возвращает выражение `THEN` для первого истинного WHEN. Если ни одно условие не истинно, возвращает выражение  `ELSE` если оно указано, иначе `NULL`.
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
Возвращает первое не-NULL выражение из предоставленного списка. Полезно для указания запасных значений.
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
Возвращает наибольшее значение из предоставленного списка выражений.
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
Возвращает наименьшее значение из предоставленного списка выражений.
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
Возвращает `NULL` если два выражения равны; иначе возвращает первое выражение.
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
Преобразует выражение к указанному типу данных.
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
Возвращает количество символов в строковом выражении.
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
Форматирует выражение даты/времени в соответствии с указанной маской формата.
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
Преобразует угол из радиан в градусы.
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
Возвращает длину строкового выражения в байтах.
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
Возвращает начальную позицию первого вхождения подстроки в строку.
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
Преобразует угол из градусов в радианы.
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
Возвращает текущую дату (без времени).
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
Возвращает текущее время (без даты).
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
Добавляет интервал даты/времени к выражению даты/времени и возвращает результирующую дату/время.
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
Возвращает разницу в днях между двумя выражениями даты/времени (`datetimeEnd` - `datetimeStart`).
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
Вычитает интервал даты/времени из выражения даты/времени и возвращает результирующую дату/время.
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
Извлекает день месяца (1–31) из выражения даты/времени.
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
Возвращает название дня недели (например, 'Понедельник', 'Вторник') для заданного выражения даты/времени.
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
Извлекает час (0–23) из выражения даты/времени.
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
Извлекает минуту (0–59) из выражения даты/времени.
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
Извлекает месяц (1–12) из выражения даты/времени.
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
Возвращает название месяца (например, 'Январь', 'Февраль') для заданного выражения даты/времени.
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
Возвращает текущую дату и время.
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
Извлекает квартал (1–4) из выражения даты/времени.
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
Извлекает секунду (0–59) из выражения даты/времени.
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
Добавляет интервал времени к выражению времени/даты/времени и возвращает результирующее время.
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
Возвращает разницу между двумя выражениями времени/даты/времени (`timeEnd` - `timeStart`).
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
Вычитает интервал времени из выражения времени/даты/времени и возвращает результирующее время.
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
Извлекает номер недели (1–53) из выражения даты/времени.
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
Извлекает год из выражения даты/времени.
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
Создаёт JSON-массив из заданного выражения и опциональных дополнительных значений.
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
Агрегирует значения из группы в JSON-массив.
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
Проверяет, содержит ли JSON-документ указанное значение.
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
Извлекает значение из JSON-документа по указанному пути. Параметр `json` строится с помощью `JsonPath` и опциональных `JsonKey`/`JsonIndex`.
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
Создаёт JSON-объект из пар ключ-значение.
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
Агрегирует пары ключ-значение из группы в один JSON-объект.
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
Удаляет значение из JSON-документа по указанному пути(ям).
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
Устанавливает значение в JSON-документе по указанному пути(ям). Создаёт путь, если он не существует.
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
Возвращает тип JSON-значения (например, 'OBJECT', 'ARRAY', 'STRING', 'INTEGER', 'NULL').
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
Возвращает абсолютное (неотрицательное) значение числового выражения.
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
Возвращает арккосинус (обратный косинус) выражения в радианах.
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
Возвращает арксинус (обратный синус) выражения в радианах.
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
Возвращает арктангенс (обратный тангенс) выражения в радианах.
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
Возвращает арктангенс частного двух аргументов (`y`/`x`), используя их знаки для определения квадранта.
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
Возвращает кубический корень числового выражения.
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
Возвращает наименьшее целое значение, не меньшее аргумента (округление вверх).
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
Возвращает косинус выражения в радианах.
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
Возвращает число Эйлера `e` (~2.71828) возведённое в степень выражения.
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
Возвращает наибольшее целое значение, не большее аргумента (округление вниз).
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
Возвращает натуральный логарифм (по основанию `e`) выражения.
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
Возвращает логарифм выражения по указанному основанию.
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
Возвращает остаток (модуль) от деления первого выражения на второе.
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
Возвращает математическую константу `π` (~3.14159).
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
Возвращает выражение, возведённое в степень экспоненты.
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
Возвращает случайное значение с плавающей запятой в диапазоне [0, 1].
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
Округляет выражение до указанного количества знаков после запятой.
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
Возвращает синус выражения в радианах.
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
Возвращает квадратный корень выражения.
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
Возвращает тангенс выражения в радианах.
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
Усекает числовое выражение до указанного количества знаков после запятой (без округления).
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
Возвращает кумулятивное распределение значения в рамках раздела (отношение строк, которые идут до или равны текущей строке). Должна использоваться с оператором `OVER`.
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
Возвращает ранг строки без пропусков. Строки с равными значениями получают одинаковый ранг, а следующий ранг является непосредственно следующим целым числом. Требует `OVER`.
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
Делит строки в рамках раздела на `n` приблизительно равных групп и возвращает номер группы (от 1 до `n`) для каждой строки.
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
Возвращает процентильный ранг строки в рамках раздела (диапазон от 0 до 1). Ранг первой строки всегда равен 0. Требует `OVER`.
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
Возвращает ранг строки с пропусками. Равные значения получают одинаковый ранг, а следующее отличное значение пропускает ранги. Требует `OVER`.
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
Присваивает уникальный последовательный номер каждой строке в рамках раздела, начиная с 1. Порядок определяет последовательность нумерации.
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
Объединяет два или более строковых выражения в одну строку. Аргументы `NULL` рассматриваются как пустые строки в большинстве диалектов.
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
Объединяет два или более строковых выражения с указанным разделителем между ними. Пропускает аргументы `NULL`.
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
Возвращает крайние слева `count` символов из строкового выражения.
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
Преобразует строковое выражение в нижний регистр.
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
Дополняет строковое выражение слева указанным разделителем до общей длины `count` символов.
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
Удаляет начальные пробелы из строкового выражения.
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
Повторяет строковое выражение `count` раз.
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
Заменяет все вхождения подстроки в строке на новую подстроку.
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
Переворачивает символы в строковом выражении.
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
Возвращает крайние справа `count` символов из строкового выражения.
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
Дополняет строковое выражение справа указанным разделителем до общей длины `count` символов.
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
Удаляет конечные пробелы из строкового выражения.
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
Извлекает подстроку из строкового выражения, начиная с `startPos` (начиная с 1) длиной `lengthStr` символов.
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
Удаляет как начальные, так и конечные пробелы из строкового выражения.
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
Преобразует строковое выражение в верхний регистр.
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
Встраивает необработанное литеральное значение непосредственно в сгенерированную SQL-строку (не параметризуется). Используйте с осторожностью — значения записываются как есть. Предпочитайте `Value` для пользовательских данных.
```go
literal := uast.Literal("%Y-%m-%d")
```
**Result for SQL:**
```sql
'%Y-%m-%d'
```

## exprLogical
### And
Комбинирует несколько условий логическим `AND`. Все условия должны быть истинными для истинности комбинированного выражения.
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
Комбинирует несколько условий логическим `OR`. Хотя бы одно условие должно быть истинным для истинности комбинированного выражения.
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
Оборачивает оператор `SELECT` как типизированное выражение, которое может использоваться в сравнениях (`In`, `Exists`, `Equal` и т.д.) или как колонка в операторе `SELECT`. Обобщённый параметр `u` указывает скалярный тип единственной колонки, возвращаемой подзапросом.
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
Оборачивает Go-значение как параметризованное выражение. Значение НЕ вставляется в SQL-строку напрямую — вместо этого генерируется плейсхолдер (`?`, `$1`, и т.д.), а значение добавляется в слайс аргументов, возвращаемый `Build()`. Это безопасный способ передачи пользовательских данных, предотвращающий SQL-инъекции. Поддерживаемые типы: `bool`, `float32`, `float64`, `int`, `int8`, `int16`, `int32`, `int64`, `uint`, `uint8`, `uint16`, `uint32`, `uint64`, `string`, `time.Time`.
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