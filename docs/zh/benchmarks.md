---
outline: deep
---

# Benchmarks

::: info **关于**
比较库的最佳方式是在**您自己的环境**中使用**您自己的工作负载**运行基准测试。每个项目都有独特的需求——延迟、吞吐量、内存使用和集成复杂性——没有任何单一的测试能够覆盖所有情况。

我建议您将 `uast` 与其他库一起测试，并选择最适合您需求的工具。
:::

## Core Performance
这些基准测试衡量了使用不可变 AST 构建 SQL 查询的成本，这保证了零突变，并允许跨多种方言安全地重用。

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

::: tip **注** 
Mutable 基准测试在每次迭代中复用同一条语句；有关安全性权衡请参见 `WithMutate`。在笔记本电脑 CPU 上，短基准测试的多次运行间波动可能超过 ±20%。

Multi 模式下的 `sync.Pool` 重用 `contexter` 缓冲区，减少内存分配并降低 GC 压力。

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::
