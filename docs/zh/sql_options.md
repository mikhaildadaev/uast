---
outline: deep
---

# API / SQL / 选项

::: info **关于**
本页面涵盖 SQL 构建器的配置选项：用于创建时设置的 `WithDialect` 和 `WithMutate`，以及用于运行时修改的 `SetDialect` 和 `SetMutate`。每个选项都配有可运行的代码示例和预期输出。
:::

## WithDialect/SetDialect
`WithDialect` 在创建实例时设置方言。 `SetDialect` 在运行时切换现有实例的方言，无需重新创建连接池。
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
`WithLimits` 在创建时设置查询复杂度限制。`SetLimits` 在运行时修改现有实例的限制。这些限制用于防止生成过大的查询语句：在 `Build()` 过程中，每个被计数的结构都会与其对应的限制进行比较，超出任何一个限制都会返回错误而不是查询语句。留为零的字段会回退到内置默认值，因此部分填写的 `SupportLimits` 是合法的，含义为「此处使用自定义值，其余字段使用默认值」。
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
`WithMutate` 在创建时将构建器标记为可变。`SetMutate` 在运行时打开或关闭可变模式。启用可变模式时，`Build()` 直接修改原始语句而不是克隆它，从而提高一次性查询的性能。禁用可变模式时，`Build()` 在构建之前克隆语句，保留原始语句以供重用。可变模式启用时，`SetDialect` 被阻止。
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

::: tip 注
一旦在可变模式下构建了语句，该语句已被修改，无法安全重用 — 后续构建会产生未定义的结果。要在可变模式后安全重用语句，请创建一个新的语句实例。
:::