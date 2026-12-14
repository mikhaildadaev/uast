---
outline: deep
---

# API / Core / Типы

::: info **Информация**
Эта страница охватывает все 21 тип данных в категориях `Binary`, `Datetime`, `Numeric`, `String`, `Special` Каждый тип демонстрируется с помощью `Cast` и включает пример кода с диалектно-специфичным выводом SQL.
:::

## Binary
### TypeBinary
Бинарная строка фиксированной длины.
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
Бинарная строка переменной длины.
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
Представляет значение даты (год, месяц, день).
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
Представляет комбинированное значение даты и времени.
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
Представляет значение времени (час, минута, секунда).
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
Представляет значение временной метки.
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
Большой целочисленный тип.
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
Десятичное число с фиксированной запятой.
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
Число с плавающей запятой двойной точности.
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
Число с плавающей запятой одинарной точности.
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
Целочисленный тип.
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
Малый целочисленный тип.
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
Символьная строка фиксированной длины.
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
Символьная строка переменной длины.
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
Текстовая строка переменной длины.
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
Символьная строка переменной длины с указанным максимумом.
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
Представляет тип массива.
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
Представляет булевый тип (истина/ложь).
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
Представляет тип данных JSON.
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
Представляет универсальный уникальный идентификатор (UUID).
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
Представляет тип данных XML.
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
