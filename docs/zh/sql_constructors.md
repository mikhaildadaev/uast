---
outline: deep
---

# API / SQL / 构造函数

::: info **关于**
本页文档介绍如何创建遥测实例、配置所有设置以及了解每个数据类型和字段构造函数。
:::

## NewSQL
本页介绍如何创建 SQL 实例、配置所有设置，以及理解每种数据类型和字段构造函数。
```go
builder := uast.NewSQL(
    uast.WithDialect(uast.DialectMySQL),
    uast.WithMutate(false),
)
defer builder.Close()
stmt := uast.NewSelect(uast.NewTable("users", "u")).
    Fields(
        uast.Field[int64]("u", "id"),
        uast.Field[string]("u", "name"),
    ).
    Where(
        uast.Equal(uast.Field[string]("u", "status"), uast.Value("active")),
    )
query1, args1, err1 := builder.Build(stmt)
if err1 != nil {
    log.Fatal(err1)
}
builder.SetDialect(uast.DialectPostgreSQL)
query2, args2, err2 := builder.Build(stmt)
if err2 != nil {
    log.Fatal(err2)
}
```
**Result for MySQL:**
```sql
SELECT `u`.`id`, `u`.`name` FROM `users` AS `u` WHERE `u`.`status` = ?
```
**Result for PostgreSQL:**
```sql
SELECT "u"."id", "u"."name" FROM "users" AS "u" WHERE "u"."status" = $1
```

| Name                                                      | Description	                                                                                                                                                     | Values	                                                                    | Default                          |
|-----------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------|----------------------------------|
| [`WithDialect()`](/zh/sql_options#withdialect-setdialect) | Sets the SQL dialect for the builder                                                                                                                               | DialectMariaDB, DialectMsSQL, DialectMySQL, DialectPostgreSQL, DialectSQLite | DialectPostgreSQL                |
| [`WithLimits()`](/zh/sql_options#withlimits-setlimits)    | Sets limits on query construction (MaxComparison, MaxDepth, MaxField, MaxFunction, MaxLengthArray, MaxLengthData, MaxLengthLimit, MaxSubquery, MaxUnions, MaxWith) | Numbers > 0                                                                  | Built-in defaults for all fields |
| [`WithMutate()`](/zh/sql_options#withmutate-setmutate)    | Controls whether the builder modifies the AST in place or clones it before building                                                                                | true, false                                                                  | false                            |

| Name	                                   | Description	                                                                                                      | Returns                |
|------------------------------------------|----------------------------------------------------------------------------------------------------------------------|------------------------|
| [`Build()`](/zh/sql_methods#build)	   | Compiles a statement into a SQL string and a list of arguments                                                       | (string, []any, error) |
| [`Exec()`](/zh/sql_methods#exec)         | Builds and executes a statement that doesn't return rows (e.g., INSERT, UPDATE, DELETE). Uses `db.Exec()` internally | (sql.Result, error)    |
| [`Query()`](/zh/sql_methods#query)	   | Builds and executes a query that returns multiple rows (e.g., SELECT). Uses `db.Query()` internally                  | (*sql.Rows, error)     |
| [`QueryRow()`](/zh/sql_methods#queryrow) | Builds and executes a query that returns at most one row. Uses `db.QueryRow()` internally                            | (*sql.Row, error)      |