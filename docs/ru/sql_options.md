---
outline: deep
---

# API / SQL / Опции

::: info **Информация**
На этой странице описаны параметры конфигурации SQL-построителя: `WithDialect` и `WithMutate` для настройки при создании, а также `SetDialect` и `SetMutate` для изменения во время выполнения. Каждый параметр показан с рабочим примером кода и ожидаемым выводом SQL.
:::

## WithDialect/SetDialect
`WithDialect` устанавливает диалект при создании экземпляра. `SetDialect` переключает диалект существующего экземпляра во время выполнения без пересоздания пула соединений.
```go
stmt := uast.NewSelect(uast.Field[string]("u", "string")).
    From(
        uast.NewTable("users").As("u"),
    ).
    Where(
        uast.Equal(uast.Field[int]("u", "id"), uast.Value(1)),
    )
builder := uast.NewSQL(
    uast.WithDialect(uast.DialectMariaDB)
)
defer builder.Close()
mariadbQuery, mariadbArgs, _ := builder.Build(stmt)
builder.SetDialect(uast.DialectMsSQL)
mssqlQuery, mssqlArgs, _ := builder.Build(stmt)
builder.SetDialect(uast.DialectMySQL)
mysqlQuery, mysqlArgs, _ := builder.Build(stmt)
builder.SetDialect(uast.DialectPostgreSQL)
postgresqlQuery, postgresqlArgs, _ := builder.Build(stmt)
builder.SetDialect(uast.DialectSQLite)
sqliteQuery, sqliteArgs, _ := builder.Build(stmt)
```
**Result for MariaDB:**
```sql
SELECT `u`.`string` FROM `users` AS `u` WHERE `u`.`id` = ?
```
**Result for MsSQL:**
```sql
SELECT [u].[string] FROM [users] AS [u] WHERE [u].[id] = @p1
```
**Result for MySQL:**
```sql
SELECT `u`.`string` FROM `users` AS `u` WHERE `u`.`id` = ?
```
**Result for PostgreSQL:**
```sql
SELECT "u"."string" FROM "users" AS "u" WHERE "u"."id" = $1
```
**Result for SQLite:**
```sql
SELECT "u"."string" FROM "users" AS "u" WHERE "u"."id" = ?
```

## WithLimits/SetLimits
`WithLimits` задаёт лимиты сложности запросов при создании. `SetLimits` меняет лимиты у существующего экземпляра во время выполнения. Лимиты защищают билдер от избыточно больших запросов: при `Build()` каждая подсчитываемая структура проверяется на соответствие своему лимиту, и превышение любого из них возвращает ошибку вместо запроса. Поля, оставленные нулевыми, заменяются встроенными значениями по умолчанию, поэтому частично заполненный `SupportLimits` валиден и означает «здесь — свои значения, везде остальном — по умолчанию».
```go
stmt := uast.NewSelect(uast.Field[string]("u", "string")).
    From(
        uast.NewTable("users").As("u"),
    ).
    Where(
        uast.And(
            uast.Equal(uast.Field[int]("u", "id"), uast.Value(1)),
            uast.Equal(uast.Field[string]("u", "string"), uast.Value("a")),
            uast.Equal(uast.Field[string]("u", "string"), uast.Value("b")),
        ),
    )
builder := uast.NewSQL(
    uast.WithLimits(uast.SupportLimits{
        MaxComparison: 2,
    }),
)
defer builder.Close()
query1, _, _ := builder.Build(stmt)
builder.SetLimits(uast.SupportLimits{
    MaxComparison: 8,
})
query2, _, _ := builder.Build(stmt)
```
**Result for Query1:**
```text
The statement exceeds MaxComparison
```
**Result for Query2:**
```sql
SELECT "u"."string" FROM "users" AS "u" WHERE (("u"."id" = $1) AND ("u"."string" = $2) AND ("u"."string" = $3))
```

## WithMutate/SetMutate
`WithMutate`  помечает построитель как мутабельный при создании. `SetMutate` переключает режим мутации включён или выключен во время выполнения. Когда мутация включена, `Build()` изменяет исходный оператор вместо клонирования, повышая производительность для одноразовых запросов. Когда мутация отключена, `Build()` клонирует оператор перед сборкой, сохраняя оригинал для повторного использования. `SetDialect` заблокирован, пока мутация включена.
```go
stmt1 := uast.NewSelect(uast.NewTable("users").As("u")).
    Field(
        uast.Field[string]("u", "string"),
    ).
    Where(
        uast.Equal(uast.Field[int]("u", "id"), uast.Value(1)),
    )
immutableBuilder := uast.NewSQL(
    uast.WithDialect(uast.DialectPostgreSQL),
)
defer immutableBuilder.Close()
query1, _, _ := immutableBuilder.Build(stmt1)
query2, _, _ := immutableBuilder.Build(stmt1)
immutableBuilder.SetMutate(true)
query3, _, _ := immutableBuilder.Build(stmt1)
query4, _, _ := immutableBuilder.Build(stmt1)
stmt2 := uast.NewSelect(uast.NewTable("users").As("u")).
    Field(
        uast.Field[string]("u", "string"),
    ).
    Where(
        uast.Equal(uast.Field[int]("u", "id"), uast.Value(1)),
    )
stmt3 := uast.NewSelect(uast.NewTable("users").As("u")).
    Field(
        uast.Field[string]("u", "string"),
    ).
    Where(
        uast.Equal(uast.Field[int]("u", "id"), uast.Value(1)),
    )
mutableBuilder := uast.NewSQL(
    uast.WithDialect(uast.DialectPostgreSQL),
    uast.WithMutate(true),
)
defer mutableBuilder.Close()
query5, _, _ := mutableBuilder.Build(stmt2)
query6, _, _ := mutableBuilder.Build(stmt2)
mutableBuilder.SetMutate(false)
query7, _, _ := mutableBuilder.Build(stmt2)
query8, _, _ := mutableBuilder.Build(stmt3)
```
**Result for Query1:**
```sql
SELECT "u"."string" FROM "users" AS "u" WHERE "u"."id" = $1
```
**Result for Query2:**
```sql
SELECT "u"."string" FROM "users" AS "u" WHERE "u"."id" = $1
```
**Result for Query3:**
```sql
SELECT "u"."string" FROM "users" AS "u" WHERE "u"."id" = $1
```
**Result for Query4:**
```text
Undefined result — stmt was mutated
```
**Result for Query5:**
```sql
SELECT "u"."string" FROM "users" AS "u" WHERE "u"."id" = $1
```
**Result for Query6:**
```text
Undefined result — stmt was mutated
```
**Result for Query7:**
```text
Undefined result — stmt was mutated
```
**Result for Query8:**
```sql
SELECT "u"."string" FROM "users" AS "u" WHERE "u"."id" = $1
```

::: tip Примечание
Если оператор был собран с включённой мутацией, он изменён и не может быть безопасно переиспользован — последующие сборки дают неопределённый результат. Для безопасного повторного использования оператора после режима мутации создайте новый экземпляр оператора.
:::