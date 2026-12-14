---
outline: deep
---

# API / Core / Types

::: info **Info**
This page covers all 21 data types in `Binary`, `Datetime`, `Numeric`, `String`, `Special` categories. Each type is demonstrated using `Cast` and includes a code example with dialect-specific SQL output.
:::

## Binary
### TypeBinary
Fixed-length binary string.
```go
binary := uast.Cast(uast.Field[int]("t", "number"), uast.TypeBinary)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS BINARY)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS BINARY)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS BINARY)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS BYTEA)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS BLOB)
```

### TypeVarBinary
Variable-length binary string.
```go
binary := uast.Cast(uast.Field[int]("t", "number"), uast.TypeVarBinary)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS VARBINARY)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS VARBINARY)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS VARBINARY)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS BYTEA)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS BLOB)
```

## Datetime
### TypeDate
Represents a date value (year, month, day).
```go
datetime := uast.Cast(uast.Field[int]("t", "number"), uast.TypeDate)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS DATE)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS DATE)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS DATE)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS DATE)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

### TypeDateTime
Represents a combined date and time value.
```go
datetime := uast.Cast(uast.Field[int]("t", "number"), uast.TypeDateTime)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS DATETIME)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS DATETIME2)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS DATETIME)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS TIMESTAMP)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

### TypeTime
Represents a time value (hour, minute, second).
```go
datetime := uast.Cast(uast.Field[int]("t", "number"), uast.TypeTime)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS TIME)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS TIME)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS TIME)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS TIME)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

### TypeTimestamp
Represents a timestamp value.
```go
datetime := uast.Cast(uast.Field[int]("t", "number"), uast.TypeTimestamp)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS TIMESTAMP)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS DATETIME2)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS TIMESTAMP)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS TIMESTAMPTZ)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

## Numeric
### TypeBigInt
Large integer type.
```go
math := uast.Cast(uast.Field[int]("t", "number"), uast.TypeBigInt)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS SIGNED)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS BIGINT)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS SIGNED)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS BIGINT)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS INTEGER)
```

### TypeDecimal
Fixed-point decimal number.
```go
math := uast.Cast(uast.Field[int]("t", "number"), uast.TypeDecimal)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS DECIMAL)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS DECIMAL)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS DECIMAL)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS DECIMAL)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS REAL)
```

### TypeDouble
Double-precision floating-point number.
```go
math := uast.Cast(uast.Field[int]("t", "number"), uast.TypeDouble)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS DECIMAL)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS FLOAT)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS DECIMAL)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS DOUBLE PRECISION)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS REAL)
```

### TypeFloat
Single-precision floating-point number.
```go
math := uast.Cast(uast.Field[int]("t", "number"), uast.TypeFloat)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS DECIMAL)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS REAL)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS DECIMAL)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS REAL)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS REAL)
```

### TypeInt
Integer type.
```go
math := uast.Cast(uast.Field[int]("t", "number"), uast.TypeInt)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS SIGNED)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS INT)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS SIGNED)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS INTEGER)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS INTEGER)
```

### TypeSmallInt
Small integer type.
```go
math := uast.Cast(uast.Field[int]("t", "number"), uast.TypeSmallInt)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS SIGNED)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS SMALLINT)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS SIGNED)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS SMALLINT)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS INTEGER)
```

## String
### TypeChar 
Fixed-length character string.
```go
str := uast.Cast(uast.Field[int]("t", "number"), uast.TypeChar)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS CHAR)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS CHAR)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS CHAR)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS CHAR)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

### TypeString
Variable-length character string.
```go
str := uast.Cast(uast.Field[int]("t", "number"), uast.TypeString)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS VARCHAR)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS NVARCHAR)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS VARCHAR)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS VARCHAR)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

### TypeText
Variable-length text string.
```go
str := uast.Cast(uast.Field[int]("t", "number"), uast.TypeText)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS TEXT)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS NVARCHAR(MAX))
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS TEXT)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS TEXT)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

### TypeVarChar
Variable-length character string with specified maximum.
```go
str := uast.Cast(uast.Field[int]("t", "number"), uast.TypeVarChar)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS VARCHAR)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS NVARCHAR)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS VARCHAR)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS VARCHAR)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

## Special
### TypeArray
Represents an array type.
```go
special := uast.Cast(uast.Field[int]("t", "number"), uast.TypeArray)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS JSON)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS NVARCHAR(MAX))
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS JSON)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS ARRAY)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

### TypeBoolean
Represents a boolean (true/false) type.
```go
special := uast.Cast(uast.Field[int]("t", "number"), uast.TypeBoolean)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS TINYINT(1))
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS BIT)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS TINYINT(1))
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS BOOLEAN)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS INTEGER)
```

### TypeJSON
Represents a JSON data type.
```go
special := uast.Cast(uast.Field[int]("t", "number"), uast.TypeJSON)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS JSON)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS NVARCHAR(MAX))
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS JSON)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS JSONB)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

### TypeUUID
Represents a universally unique identifier (UUID).
```go
special := uast.Cast(uast.Field[int]("t", "number"), uast.TypeUUID)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS UUID)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS UNIQUEIDENTIFIER)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS CHAR(36))
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS UUID)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```

### TypeXML
Represents an XML data type.
```go
special := uast.Cast(uast.Field[int]("t", "number"), uast.TypeXML)
```
**Result for MariaDB:**
```sql
CAST(`t`.`number` AS TEXT)
```
**Result for MsSQL:**
```sql
CAST([t].[number] AS XML)
```
**Result for MySQL:**
```sql
CAST(`t`.`number` AS TEXT)
```
**Result for PostgreSQL:**
```sql
CAST("t"."number" AS XML)
```
**Result for SQLite:**
```sql
CAST("t"."number" AS TEXT)
```
