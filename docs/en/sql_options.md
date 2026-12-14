---
outline: deep
---

# API / SQL / Options

::: info **Info**
This page covers SQL builder configuration options: `WithDialect` and `WithMutate` for constructor-time setup, and `SetDialect` and `SetMutate` for runtime modification. Each option is shown with a working code example and expected SQL output.
:::

## WithDialect/SetDialect
`WithDialect` sets the dialect at creation time. `SetDialect` switches the dialect of an existing instance at runtime without recreating the connection pool.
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
`WithLimits` sets the statement complexity limits at creation time. `SetLimits` changes the limits of an existing instance at runtime. Limits protect the builder from oversized statements: during `Build()` each counted structure is validated against its limit, and exceeding any of them returns an error instead of a query. Fields left at zero fall back to built-in defaults, so a partially filled `SupportLimits` is valid and means "custom values here, defaults everywhere else".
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
`WithMutate` marks the builder as mutable at creation time. `SetMutate` switches mutation mode on or off at runtime. When mutation is enabled, `Build()` mutates the original statement instead of cloning it, improving performance for single-use statements. When mutation is disabled, `Build()` clones the statement before building, preserving the original for reuse. `SetDialect` is blocked while mutation is enabled.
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

::: tip Note
Once a statement is built with mutation enabled, it is modified and cannot be safely reused — subsequent builds produce undefined results. To safely reuse a statement after mutation mode, create a new statement instance.
:::