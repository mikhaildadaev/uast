---
outline: deep
---

# Benchmarks

::: info **Информация**
Лучший способ сравнить библиотеки - выполнить тесты в **вашей собственной среде** с **вашей собственной рабочей нагрузкой**. Каждый проект предъявляет уникальные требования — задержка, пропускная способность, объем памяти, сложность интеграции — и ни один тест не может учесть их все.

Рекомендую вам протестировать `uast` наряду с другими библиотеками и выбрать инструмент, который наилучшим образом соответствует вашим потребностям.
:::

## Core Performance
Эти бенчмарки измеряют стоимость построения SQL-запросов с неизменяемым AST, что гарантирует отсутствие мутаций и позволяет безопасно переиспользовать запросы для разных диалектов.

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

::: tip **Примечание** 
Mutable-бенчмарки переиспользуют один и тот же statement на каждой итерации; о компромиссе безопасности см. `WithMutate`. Разброс результатов между запусками на ноутбучных процессорах может превышать ±20% для коротких бенчмарков.

В режиме Multi `sync.Pool` переиспользует буферы `contexter`, снижая количество аллокаций и нагрузку на сборщик мусора.

*Benchmarked on Intel Core i9-9880H (2.30 GHz).*
:::
