[![License](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](https://github.com/mikhaildadaev/uast/blob/main/LICENSE.md)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mikhaildadaev/uast)](https://github.com/mikhaildadaev/uast)
[![Go Reference](https://pkg.go.dev/badge/github.com/mikhaildadaev/uast/v2.svg)](https://pkg.go.dev/github.com/mikhaildadaev/uast/v2)
[![CI](https://github.com/mikhaildadaev/uast/actions/workflows/ci.yml/badge.svg)](https://github.com/mikhaildadaev/uast/actions/workflows/ci.yml)
[![Ask DeepWiki](https://img.shields.io/badge/Ask-DeepWiki-6E56CF)](https://deepwiki.com/mikhaildadaev/uast)

# UAST
Universal Abstract Syntax Tree - a high-performance, zero-dependency type‑safe query builder.

# License

UAST is dual-licensed, at your option:

- **Open Source**: [AGPL-3.0-only](https://github.com/mikhaildadaev/uast/blob/main/LICENSE.md) —
 free of charge, subject to the obligations of that license, including the
 requirement to release the source code of derivative works and of modified
 versions deployed as a network service. See the
 [LICENSE](https://github.com/mikhaildadaev/uast/blob/main/LICENSE.md) file.
- **Commercial**: a separate license for proprietary and closed-source use,
 distribution as part of commercial products, professional support with SLA,
 and legal warranty and indemnification. The commercial license is granted
 only by a signed agreement. See
 [LICENSE-COMMERCIAL](https://github.com/mikhaildadaev/uast/blob/main/LICENSE-COMMERCIAL.md)
 or contact the author.

## Go
```bash
go get github.com/mikhaildadaev/uast/v2
```

> **Info**
>
> The latest stable version of uast is v2.0.1

### Run Tests
```bash
go test ./...
go test -bench=. ./...
go test -cover ./...
go test -race ./...
```

### Key Features
- **Type-safe** — Full generics support, compile-time type checking for columns and values.
- **Multi-dialect** — MariaDB, MsSQL, MySQL, PostgreSQL, SQLite from a single AST.
- **Secure by design** — Three-level `Constant` / `Literal` / `Value` system prevents SQL injection.
- **High performance** — `sync.Pool` for context reuse, ~220–240 ns/op for simple queries in mutable mode (up to 2x faster than immutable). Immutable mode runs at ~460–530 ns/op multi-threaded and ~1,100 ns/op single-threaded.
- **Zero dependencies** — Only Go standard library.
- **Cross-dialect docs** — Every function documented with SQL output for each supported dialect.
- **Hot dialect switch** — `SetDialect()` changes dialect at runtime without recreating the pool.
- **Complete DDL** — ALTER, COMMENT, CREATE, DROP, TRUNCATE.
- **Complete DML** — SELECT, INSERT, UPDATE, DELETE with all standard clauses (JOIN, CTE, UPSERT, window functions, JSON).
- **150+ functions** — Aggregate, analytical, conditional, conversion, date/time, JSON, math, ranking, string.

### Limits
- **MsSQL**: `JSON CONTAINS` / `JSON TYPE` function not supported (MsSQL limitation).
- **MySQL**: `RETURNING` clause not supported (MySQL limitation).
- **SQLite**: `RIGHT JOIN` / `RIGHT OUTER JOIN` not supported (SQLite limitation).

## Supported Databases
| Database       | Version | Compatible                                                                                                                                                                         |
|----------------|---------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **MariaDB**    | 10.7.0+ | DoltDB, SingleStore                                                                                                                                                                |
| **MsSQL**      | 16.0.0+ | AmazonRDS, AzureSQL, Synapse                                                                                                                                                       |
| **MySQL**      | 8.0.31+ | AuroraMySQL, AzureMySQL, GoogleMySQL, OceanBase, PlanetScale, TDSQL                                                                                                                |
| **PostgreSQL** | 9.5.0+  | AlloyDB, ArenadataDB, AuroraPostgreSQL, AzurePostgreSQL, Citus, CockroachDB, GooglePostgreSQL, Greenplum, KingbaseES, Neon, OpenGauss, Supabase, TimescaleDB, YandexDB, YugabyteDB |
| **SQLite**     | 3.35.0+ | CloudflareD1, LiteFS, Turso                                                                                                                                                        |

> **Note** 
> 
> The library does not verify the database version at runtime. Using features on older versions will result in SQL errors from the database. Ensure your database meets the minimum version requirements.

## Benchmarks
> **Info**
>
> The best way to compare libraries is to run benchmarks in **your own environment** with **your own workload**. Each project has unique requirements — latency, throughput, memory usage, and integration complexity — and no single test can cover them all.
>
> I recommend that you test `uast` alongside other libraries and choose the tool that best suits your needs.

### Core Performance
These benchmarks measure the cost of building SQL queries with an immutable AST, which guarantees zero mutations and allows safe reuse across multiple dialects. 

#### Immutable MultiThread
| Query   | Dialect    | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|---------|------------|-----------:|-------------:|--------------:|-------:|
| Simple  | MariaDB    | 2.6M       | 531.9        | 824           | 12     |
| Simple  | MsSQL      | 2.4M       | 530.3        | 825           | 12     |
| Simple  | MySQL      | 2.0M       | 513.1        | 824           | 12     |
| Simple  | PostgreSQL | 2.6M       | 454.4        | 825           | 12     |
| Simple  | SQLite     | 2.6M       | 459.1        | 824           | 12     |
| Complex | MariaDB    | 321K       | 4,463        | 4,502         | 66     |
| Complex | MsSQL      | 298K       | 4,770        | 4,502         | 66     |
| Complex | MySQL      | 355K       | 3,593        | 4,502         | 66     |
| Complex | PostgreSQL | 355K       | 3,411        | 4,502         | 66     |
| Complex | SQLite     | 361K       | 3,479        | 4,518         | 67     |

#### Immutable SingleThread
| Query   | Dialect    | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|---------|------------|-----------:|-------------:|--------------:|-------:|
| Simple  | MariaDB    | 991K       | 1,134        | 824           | 12     |
| Simple  | MsSQL      | 1.0M       | 1,140        | 824           | 12     |
| Simple  | MySQL      | 986K       | 1,104        | 824           | 12     |
| Simple  | PostgreSQL | 1.0M       | 1,092        | 824           | 12     |
| Simple  | SQLite     | 1.1M       | 1,119        | 824           | 12     |
| Complex | MariaDB    | 122K       | 8,233        | 4,499         | 66     |
| Complex | MsSQL      | 120K       | 8,390        | 4,499         | 66     |
| Complex | MySQL      | 148K       | 8,230        | 4,499         | 66     |
| Complex | PostgreSQL | 121K       | 8,369        | 4,499         | 66     |
| Complex | SQLite     | 138K       | 8,301        | 4,515         | 67     |

#### Mutable MultiThread
| Query   | Dialect    | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|---------|------------|------------|--------------|---------------|--------|
| Simple  | MariaDB    | 4.8M       | 219.5        | 368           | 5      |
| Simple  | MsSQL      | 4.8M       | 226.1        | 368           | 5      |
| Simple  | MySQL      | 5.1M       | 235.5        | 368           | 5      |
| Simple  | PostgreSQL | 5.1M       | 235.0        | 368           | 5      |
| Simple  | SQLite     | 4.4M       | 237.7        | 368           | 5      |
| Complex | MariaDB    | 758K       | 1,917        | 2,226         | 20     |
| Complex | MsSQL      | 628K       | 1,803        | 2,226         | 20     |
| Complex | MySQL      | 715K       | 2,116        | 2,226         | 20     |
| Complex | PostgreSQL | 755K       | 2,174        | 2,226         | 20     |
| Complex | SQLite     | 627K       | 1,882        | 2,242         | 21     |


#### Mutable SingleThread
| Query   | Dialect    | Operations | Time (ns/op) | Memory (B/op) | Allocs |
|---------|------------|------------|--------------|---------------|--------|
| Simple  | MariaDB    | 1.4M       | 722.8        | 368           | 5      |
| Simple  | MsSQL      | 1.7M       | 646.1        | 368           | 5      |
| Simple  | MySQL      | 1.9M       | 644.5        | 368           | 5      |
| Simple  | PostgreSQL | 1.9M       | 640.5        | 368           | 5      |
| Simple  | SQLite     | 1.9M       | 642.1        | 368           | 5      |
| Complex | MariaDB    | 217K       | 5,884        | 2,225         | 20     |
| Complex | MsSQL      | 222K       | 4,911        | 2,225         | 20     |
| Complex | MySQL      | 237K       | 4,737        | 2,225         | 20     |
| Complex | PostgreSQL | 234K       | 4,658        | 2,225         | 20     |
| Complex | SQLite     | 251K       | 4,751        | 2,241         | 21     |

> **Note**
>
> Mutable benchmarks reuse the same statement per iteration; see WithMutate for the safety trade-off. Run-to-run variance on laptop CPUs can exceed ±20% for short benchmarks.
>
> Simple queries select one column with a basic WHERE clause. Complex queries include 2 JOINs, 3 subqueries, GROUP BY, HAVING, ORDER BY, and LIMIT. `sync.Pool` in Multi mode reuses `contexter` buffers, reducing allocations and GC pressure.
>
>*Benchmarked on Intel Core i9-9880H (2.30 GHz).*

## Usage
```go
import (
    "fmt"
    "log"
    "github.com/mikhaildadaev/uast/v2"
)
func main() {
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
    queryMySQL, argsMySQL, errMySQL := builder.Build(stmt)
    if errMySQL != nil {
        log.Fatal(errMySQL)
    }
    fmt.Printf("MySQL: %s | %v\n", queryMySQL, argsMySQL)
    builder.SetDialect(uast.DialectPostgreSQL)
    queryPostgreSQL, argsPostgreSQL, errPostgreSQL := builder.Build(stmt)
    if errPostgreSQL != nil {
        log.Fatal(errPostgreSQL)
    }
    fmt.Printf("PostgreSQL: %s | %v\n", queryPostgreSQL, argsPostgreSQL)
}
```

## Roadmap
- **Code generation** — Planned for future releases. Currently, schemas are defined manually.
- **Dialects** — `ClickHouse`, `Oracle` support.