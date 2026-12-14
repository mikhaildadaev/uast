---
outline: deep
---

# API / Core / 类型

::: info **关于**
本页面涵盖了 `Binary`、`Datetime`、`Numeric`、`String`、`Special` 类别中的所有 21 种数据类型。每种类型都使用 `Cast` 进行演示，并包含带有方言特定 SQL 输出的代码示例。
:::

## Binary
### TypeBinary
定长二进制字符串。
```go
binary := uast.Cast(uast.Field[int]("u", "number"), uast.TypeBinary)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS BINARY)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS BINARY)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS BINARY)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS BYTEA)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS BLOB)
```

### TypeVarBinary
变长二进制字符串。
```go
binary := uast.Cast(uast.Field[int]("u", "number"), uast.TypeVarBinary)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS VARBINARY)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS VARBINARY)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS VARBINARY)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS BYTEA)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS BLOB)
```

## Datetime
### TypeDate
表示日期值（年、月、日）。
```go
datetime := uast.Cast(uast.Field[int]("u", "number"), uast.TypeDate)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS DATE)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS DATE)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS DATE)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS DATE)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

### TypeDateTime
表示组合的日期和时间值。
```go
datetime := uast.Cast(uast.Field[int]("u", "number"), uast.TypeDateTime)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS DATETIME)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS DATETIME2)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS DATETIME)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS TIMESTAMP)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

### TypeTime
表示时间值（时、分、秒）。
```go
datetime := uast.Cast(uast.Field[int]("u", "number"), uast.TypeTime)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS TIME)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS TIME)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS TIME)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS TIME)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

### TypeTimestamp
表示时间戳值。
```go
datetime := uast.Cast(uast.Field[int]("u", "number"), uast.TypeTimestamp)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS TIMESTAMP)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS DATETIME2)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS TIMESTAMP)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS TIMESTAMPTZ)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

## Numeric
### TypeBigInt
大整数类型。
```go
math := uast.Cast(uast.Field[int]("u", "number"), uast.TypeBigInt)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS SIGNED)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS BIGINT)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS SIGNED)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS BIGINT)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS INTEGER)
```

### TypeDecimal
定点十进制数。
```go
math := uast.Cast(uast.Field[int]("u", "number"), uast.TypeDecimal)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS DECIMAL)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS DECIMAL)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS DECIMAL)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS DECIMAL)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS REAL)
```

### TypeDouble
双精度浮点数。
```go
math := uast.Cast(uast.Field[int]("u", "number"), uast.TypeDouble)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS DECIMAL)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS FLOAT)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS DECIMAL)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS DOUBLE PRECISION)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS REAL)
```

### TypeFloat
单精度浮点数。
```go
math := uast.Cast(uast.Field[int]("u", "number"), uast.TypeFloat)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS DECIMAL)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS REAL)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS DECIMAL)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS REAL)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS REAL)
```

### TypeInt
整数类型。
```go
math := uast.Cast(uast.Field[int]("u", "number"), uast.TypeInt)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS SIGNED)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS INT)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS SIGNED)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS INTEGER)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS INTEGER)
```

### TypeSmallInt
小整数类型。
```go
math := uast.Cast(uast.Field[int]("u", "number"), uast.TypeSmallInt)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS SIGNED)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS SMALLINT)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS SIGNED)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS SMALLINT)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS INTEGER)
```

## String
### TypeChar 
定长字符串。
```go
str := uast.Cast(uast.Field[int]("u", "number"), uast.TypeChar)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS CHAR)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS CHAR)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS CHAR)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS CHAR)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

### TypeString
变长字符串。
```go
str := uast.Cast(uast.Field[int]("u", "number"), uast.TypeString)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS VARCHAR)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS NVARCHAR)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS VARCHAR)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS VARCHAR)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

### TypeText
变长文本字符串。
```go
str := uast.Cast(uast.Field[int]("u", "number"), uast.TypeText)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS TEXT)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS NVARCHAR(MAX))
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS TEXT)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS TEXT)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

### TypeVarChar
指定最大长度的变长字符串。
```go
str := uast.Cast(uast.Field[int]("u", "number"), uast.TypeVarChar)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS VARCHAR)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS NVARCHAR)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS VARCHAR)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS VARCHAR)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

## Special
### TypeArray
表示数组类型。
```go
special := uast.Cast(uast.Field[int]("u", "number"), uast.TypeArray)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS JSON)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS NVARCHAR(MAX))
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS JSON)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS ARRAY)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

### TypeBoolean
表示布尔类型（真/假）。
```go
special := uast.Cast(uast.Field[int]("u", "number"), uast.TypeBoolean)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS TINYINT(1))
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS BIT)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS TINYINT(1))
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS BOOLEAN)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS INTEGER)
```

### TypeJSON
表示 JSON 数据类型。
```go
special := uast.Cast(uast.Field[int]("u", "number"), uast.TypeJSON)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS JSON)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS NVARCHAR(MAX))
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS JSON)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS JSONB)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

### TypeUUID
表示通用唯一标识符（UUID）。
```go
special := uast.Cast(uast.Field[int]("u", "number"), uast.TypeUUID)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS UUID)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS UNIQUEIDENTIFIER)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS CHAR(36))
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS UUID)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```

### TypeXML
表示 XML 数据类型。
```go
special := uast.Cast(uast.Field[int]("u", "number"), uast.TypeXML)
```
**Result for MariaDB:**
```sql
CAST(`u`.`number` AS TEXT)
```
**Result for MsSQL:**
```sql
CAST([u].[number] AS XML)
```
**Result for MySQL:**
```sql
CAST(`u`.`number` AS TEXT)
```
**Result for PostgreSQL:**
```sql
CAST("u"."number" AS XML)
```
**Result for SQLite:**
```sql
CAST("u"."number" AS TEXT)
```
