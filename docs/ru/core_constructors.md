---
outline: deep
---

# API / Core / Конструкторы

::: info **Информация**
Эта страница охватывает следующие конструкторы операторов: `NewAlter`, `NewComment`, `NewCreate`, `NewDelete`, `NewDrop`, `NewInsert`, `NewSelect`, `NewTruncate`, `NewUpdate`. Каждый конструктор создаёт новый экземпляр оператора, который может быть настроен с помощью методов и скомпилирован в SQL с помощью `Build()`.
:::

## NewAlter
Создает новый экземпляр запроса ALTER. Принимает источник типа `Index/Schema/Table/View` и возвращает запрос, который можно настроить с помощью методов `AddColumns`, `AddConstraints`, `DropColumns`, `DropConstraints`, `RenameTo`, `RenameColumn`, `RenameConstraint`, `SetColumns`.
```go
stmtAlterIndex := uast.NewAlter(uast.NewIndex("users_id", uast.NewTable("users", "u"))).
	RenameTo("new_name")
stmtAlterSchema := uast.NewAlter(uast.NewTable("test")).
	RenameTo("new_name")
stmtAlterTableAddAndDrop := uast.NewAlter(uast.NewTable("users", "u")).
	AddColumns(
		Test.Table.Users.String,
		Test.Table.Users.Date,
	).
	AddConstraints(
		Test.Check.OrdersNumber,
		Test.Primary.OrdersID,
		Test.Unique.OrdersName,
	).
	DropColumns(
		Test.Table.Users.ID,
		Test.Table.Users.Name,
	).
	DropConstraints(
		Test.Check.UsersNumber,
		Test.Foreign.UsersOrders,
		Test.Primary.UsersID,
		Test.Unique.UsersName,
	)
stmtAlterTableRenameColumn := uast.NewAlter(uast.NewTable("users", "u")).
    RenameColumn(uast.Field[int64]("u", "id"), "user_id")
stmtAlterTableRenameConstraint := uast.NewAlter(uast.NewTable("users", "u")).
    RenameConstraint(uast.NewCheck("ck_users_number", uast.Greater(uast.Field[int]("u", "number"), uast.Value(0))), "ck_user_number")
stmtAlterTableRenameTo := uast.NewAlter(uast.NewTable("users", "u")).
    RenameTo("new_users")
stmtAlterTableSet := uast.NewAlter(uast.NewTable("users", "u")).
    SetColumns(
        uast.Field[int64]("u", "id").SetType(uast.TypeUUID),
        uast.Field[string]("u", "string").SetDefault("_"),
        uast.Field[time.Time]("u", "date").SetNotNull(),
    )
stmtAlterView := uast.NewAlter(uast.NewView("users_general", "ug", uast.NewTable("users", "u"))).
	RenameTo("new_name")
```
**Result for MariaDB:**
```text
Not supported
```
```text
Not supported
```
```sql
ALTER TABLE `users` ADD COLUMN `string` VARCHAR, ADD COLUMN `date` DATE, ADD CONSTRAINT `ck_orders_number` CHECK(`o`.`number` > ?), ADD CONSTRAINT `pk_orders_id` PRIMARY KEY(`id`), ADD CONSTRAINT `un_orders_name` UNIQUE(`string`), DROP COLUMN `id`, DROP COLUMN `name`, DROP CONSTRAINT `ck_users_number`, DROP CONSTRAINT `fk_users_orders`, DROP CONSTRAINT `pk_users_id`, DROP CONSTRAINT `un_users_name`
```
```sql
ALTER TABLE `users` RENAME COLUMN `id` TO `user_id`
```
```sql
ALTER TABLE `users` RENAME CONSTRAINT `ck_users_number` TO `ck_user_number`
```
```sql
ALTER TABLE `users` RENAME TO `new_users`
```
```sql
ALTER TABLE `users` MODIFY COLUMN `id` UUID, ALTER COLUMN `string` SET DEFAULT '_', MODIFY COLUMN `date` NOT NULL
```
```text
Not supported
```
**Result for MsSQL:**
```text
Not supported
```
```text
Not supported
```
```sql
ALTER TABLE [users] ADD COLUMN [string] NVARCHAR, ADD COLUMN [date] DATE, ADD CONSTRAINT [ck_orders_number] CHECK([o].[number] > @p1), ADD CONSTRAINT [pk_orders_id] PRIMARY KEY([id]), ADD CONSTRAINT [un_orders_name] UNIQUE([string]), DROP COLUMN [id], DROP COLUMN [name], DROP CONSTRAINT [ck_users_number], DROP CONSTRAINT [fk_users_orders], DROP CONSTRAINT [pk_users_id], DROP CONSTRAINT [un_users_name]
```
```text
Not supported
```
```text
Not supported
```
```text
Not supported
```
```sql
ALTER TABLE [users] ALTER COLUMN [id] UNIQUEIDENTIFIER, ADD DEFAULT '_' FOR [string], ALTER COLUMN [date] NOT NULL
```
```text
Not supported
```
**Result for MySQL:**
```text
Not supported
```
```text
Not supported
```
```sql
ALTER TABLE `users` ADD COLUMN `string` VARCHAR, ADD COLUMN `date` DATE, ADD CONSTRAINT `ck_orders_number` CHECK(`o`.`number` > ?), ADD CONSTRAINT `pk_orders_id` PRIMARY KEY(`id`), ADD CONSTRAINT `un_orders_name` UNIQUE(`string`), DROP COLUMN `id`, DROP COLUMN `name`, DROP CONSTRAINT `ck_users_number`, DROP CONSTRAINT `fk_users_orders`, DROP CONSTRAINT `pk_users_id`, DROP CONSTRAINT `un_users_name`
```
```sql
ALTER TABLE `users` RENAME COLUMN `id` TO `user_id`
```
```sql
ALTER TABLE `users` RENAME CONSTRAINT `ck_users_number` TO `ck_user_number`
```
```sql
ALTER TABLE `users` RENAME TO `new_users`
```
```sql
ALTER TABLE `users` MODIFY COLUMN `id` CHAR(36), ALTER COLUMN `string` SET DEFAULT '_', MODIFY COLUMN `date` NOT NULL
```
```text
Not supported
```
**Result for PostgreSQL:**
```sql
ALTER INDEX "users_id" RENAME TO "new_name"
```
```sql
ALTER SCHEMA "test" RENAME TO "new_name"
```
```sql
ALTER TABLE "users" ADD COLUMN "string" VARCHAR, ADD COLUMN "date" DATE, ADD CONSTRAINT "ck_orders_number" CHECK("o"."number" > $1), ADD CONSTRAINT "pk_orders_id" PRIMARY KEY("id"), ADD CONSTRAINT "un_orders_name" UNIQUE("string"), DROP COLUMN "id", DROP COLUMN "name", DROP CONSTRAINT "ck_users_number", DROP CONSTRAINT "fk_users_orders", DROP CONSTRAINT "pk_users_id", DROP CONSTRAINT "un_users_name"
```
```sql
ALTER TABLE "users" RENAME COLUMN "id" TO "user_id"
```
```sql
ALTER TABLE "users" RENAME CONSTRAINT "ck_users_number" TO "ck_user_number"
```
```sql
ALTER TABLE "users" RENAME TO "new_users"
```
```sql
ALTER TABLE "users" ALTER COLUMN "id" TYPE UUID, ALTER COLUMN "string" SET DEFAULT '_', ALTER COLUMN "date" SET NOT NULL
```
```sql
ALTER VIEW "users_general" RENAME TO "new_name"
```
**Result for SQLite:**
```text
Not supported
```
```text
Not supported
```
```sql
ALTER TABLE "users" ADD COLUMN "string" TEXT, ADD COLUMN "date" TEXT
```
```text
Not supported
```
```text
Not supported
```
```sql
ALTER TABLE "users" RENAME TO "new_users"
```
```sql
ALTER TABLE "users" ALTER COLUMN "date" NOT NULL
```
```text
Not supported
```

## NewComment
Создаёт новый экземпляр оператора COMMENT. Принимает текст комментария и возвращает оператор, который можно настроить с помощью `OnColumn` или `Is`.
```go
stmtCommentColumn := uast.NewComment(uast.NewTable("users", "u")).OnColumn(uast.Field[int64]("u", "id")).
    Is("text")
stmtCommentTable := uast.NewComment(uast.NewTable("users", "u")).
    Is("text")
```
**Result for MariaDB:**
```sql
COMMENT ON COLUMN `users`.`id` IS 'text'
```
```sql
COMMENT ON TABLE `users` AS `u` IS 'text'
```
**Result for MsSQL:**
```text
Not supported
```
```text
Not supported
```
**Result for MySQL:**
```sql
COMMENT ON COLUMN `users`.`id` IS 'text'
```
```sql
COMMENT ON TABLE `users` AS `u` IS 'text'
```
**Result for PostgreSQL:**
```sql
COMMENT ON COLUMN "users"."id" IS 'text'
```
```sql
COMMENT ON TABLE "users" AS "u" IS 'text'
```
**Result for SQLite:**
```sql
COMMENT ON COLUMN "users"."id" IS 'text'
```
```sql
COMMENT ON TABLE "users" AS "u" IS 'text'
```

## NewCreate
Создаёт новый экземпляр оператора CREATE. Принимает источник `Index/Schema/Table/View` и возвращает оператор, который можно настроить с помощью методов `Columns`, `Constraints`, `IfNotExists`, `IsReplace`, `IsUnique`, `On`, `Source`.
```go
stmtCreateIndex := uast.NewCreate(uast.NewIndex("users_id", uast.NewTable("users", "u"))).
	IfNotExists().
	IsUnique().
	On(uast.NewTable("users", "u")).
	Columns(
		uast.Field[string]("u", "string"),
		uast.Field[int]("u", "number"),
	)
stmtCreateScheme := uast.NewCreate(uast.NewSchema("test")).
	IfNotExists()
stmtCreateTable := uast.NewCreate(uast.NewTable("users", "u")).
	Constraints(
		uast.NewCheck("ck_users_number", uast.Greater(uast.Field[int]("u", "number"), uast.Value(0))),
    	uast.NewForeignKey("fk_users_orders", uast.NewTable("orders", "o"), uast.Cascade(), uast.Restrict(),
        	uast.Relation(uast.Field[int64]("u", "order_id"), uast.Field[int64]("o", "id")),
        	uast.Relation(uast.Field[string]("u", "name"), uast.Field[string]("o", "string")),
    	),
    	uast.NewPrimaryKey("pk_users_id", uast.Field[int64]("u", "id")),
    	uast.NewUnique("un_users_name", uast.Field[string]("u", "name")),
	).
	IfNotExists().
	Columns(
		uast.Field[int64]("u", "id").AutoIncrement(),
		uast.Field[string]("u", "name").NotNull(),
	)
stmtCreateView := uast.NewCreate(uast.NewView("users_general", "ug", uast.NewTable("users", "u"))).
	IsReplace().
	Source(uast.NewSelect(uast.NewTable("users", "u")).
		Fields(
			uast.Field[int64]("u", "id"),
			uast.Field[string]("u", "string"),
		),
	)
```
**Result for MariaDB:**
```sql
CREATE UNIQUE INDEX IF NOT EXISTS `users_id` ON `users` (`string`, `number`)
```
```sql
CREATE SCHEMA IF NOT EXISTS `test`
```
```sql
CREATE TABLE IF NOT EXISTS `users` (`id` SIGNED AUTO_INCREMENT, `name` VARCHAR NOT NULL, CONSTRAINT `ck_users_number` CHECK(`u`.`number` > ?), CONSTRAINT `fk_users_orders` FOREIGN KEY(`order_id`, `name`) REFERENCES `orders`(`id`, `string`) ON DELETE CASCADE ON UPDATE RESTRICT, CONSTRAINT `pk_users_id` PRIMARY KEY(`id`), CONSTRAINT `un_users_name` UNIQUE(`name`))
```
```sql
CREATE OR REPLACE VIEW `users_general` AS SELECT `u`.`id`, `u`.`string` FROM `users` AS `u`
```
**Result for MsSQL:**
```sql
CREATE UNIQUE INDEX [users_id] ON [users] ([string], [number])
```
```sql
CREATE SCHEMA IF NOT EXISTS [test]
```
```sql
CREATE TABLE [users] ([id] BIGINT IDENTITY(1,1), [name] NVARCHAR NOT NULL, CONSTRAINT [ck_users_number] CHECK([u].[number] > @p1), CONSTRAINT [fk_users_orders] FOREIGN KEY([order_id], [name]) REFERENCES [orders]([id], [string]) ON DELETE CASCADE ON UPDATE RESTRICT, CONSTRAINT [pk_users_id] PRIMARY KEY([id]), CONSTRAINT [un_users_name] UNIQUE([name]))
```
```sql
CREATE OR REPLACE VIEW [users_general] AS SELECT [u].[id], [u].[string] FROM [users] AS [u]
```
**Result for MySQL:**
```sql
CREATE UNIQUE INDEX `users_id` ON `users` (`string`, `number`)
```
```sql
CREATE SCHEMA `test`
```
```sql
CREATE TABLE IF NOT EXISTS `users` (`id` SIGNED AUTO_INCREMENT, `name` VARCHAR NOT NULL, CONSTRAINT `ck_users_number` CHECK(`u`.`number` > ?), CONSTRAINT `fk_users_orders` FOREIGN KEY(`order_id`, `name`) REFERENCES `orders`(`id`, `string`) ON DELETE CASCADE ON UPDATE RESTRICT, CONSTRAINT `pk_users_id` PRIMARY KEY(`id`), CONSTRAINT `un_users_name` UNIQUE(`name`))
```
```sql
CREATE OR REPLACE VIEW `users_general` AS SELECT `u`.`id`, `u`.`string` FROM `users` AS `u`
```
**Result for PostgreSQL:**
```sql
CREATE UNIQUE INDEX IF NOT EXISTS "users_id" ON "users" ("string", "number")
```
```sql
CREATE SCHEMA IF NOT EXISTS "test"
```
```sql
CREATE TABLE IF NOT EXISTS "users" ("id" BIGINT GENERATED BY DEFAULT AS IDENTITY, "name" VARCHAR NOT NULL, CONSTRAINT "ck_users_number" CHECK("u"."number" > $1), CONSTRAINT "fk_users_orders" FOREIGN KEY("order_id", "name") REFERENCES "orders"("id", "string") ON DELETE CASCADE ON UPDATE RESTRICT, CONSTRAINT "pk_users_id" PRIMARY KEY("id"), CONSTRAINT "un_users_name" UNIQUE("name"))
```
```sql
CREATE OR REPLACE VIEW "users_general" AS SELECT "u"."id", "u"."string" FROM "users" AS "u"
```
**Result for SQLite:**
```sql
CREATE UNIQUE INDEX IF NOT EXISTS "users_id" ON "users" ("string", "number")
```
```text
Not supported
```
```sql
CREATE TABLE IF NOT EXISTS "users" ("id" INTEGER AUTOINCREMENT, "name" TEXT NOT NULL, CONSTRAINT "ck_users_number" CHECK("u"."number" > ?), CONSTRAINT "fk_users_orders" FOREIGN KEY("order_id", "name") REFERENCES "orders"("id", "string") ON DELETE CASCADE ON UPDATE RESTRICT, CONSTRAINT "pk_users_id" PRIMARY KEY("id"), CONSTRAINT "un_users_name" UNIQUE("name"))
```
```sql
CREATE OR REPLACE VIEW "users_general" AS SELECT "u"."id", "u"."string" FROM "users" AS "u"
```

## NewDelete
Создаёт новый экземпляр оператора DELETE. Принимает источник таблицы и возвращает оператор, который может быть настроен с помощью `Join`, `Returning`, `Where`, `With`.
```go
stmtDeleteJoin := uast.NewDelete(uast.NewTable("users", "u")).
    Join(
		uast.Inner(uast.NewTable("orders", "o"), uast.Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("o", "id"))),
    ).
    Where(
        uast.Equal(uast.Field[string]("u", "string"), uast.Value("active")),
    )
stmtDeleteReturning := uast.NewDelete(uast.NewTable("users", "u")).
    Where(
        uast.Equal(uast.Field[string]("u", "string"), uast.Value("active")),
    ).
    Returning(
		uast.Field[int64]("u", "id"),
		uast.Field[string]("u", "string"),
	)
stmtDeleteWhere := uast.NewDelete(uast.NewTable("users", "u")).
    Where(
        uast.Equal(uast.Field[string]("u", "string"), uast.Value("active")),
    )
stmtDeleteWith := NewDelete(uast.NewTable("users", "u")).
	With(
		uast.WithN("old_users", uast.NewSelect(uast.NewTable("users", "u")).
			Field(
                uast.Field[int64]("u", "id"),
            ).
			Where(
                Less(uast.Field[int]("u", "number"), Value(2)),
            ),
		),
	)
```
**Result for MariaDB:**
```sql
DELETE `u` FROM `users` AS `u` INNER JOIN `orders` AS `o` ON `u`.`id` = `o`.`id` WHERE `u`.`string` = ?
```
```sql
DELETE `u` FROM `users` AS `u` WHERE `u`.`string` = ? RETURNING `u`.`id`, `u`.`string`
```
```sql
DELETE `u` FROM `users` AS `u` WHERE `u`.`string` = ?
```
```sql
WITH `old_users` AS (SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` < ?) DELETE `u` FROM `users` AS `u`
```
**Result for MsSQL:**
```sql
DELETE [u] FROM [users] AS [u] INNER JOIN [orders] AS [o] ON [u].[id] = [o].[id] WHERE [u].[string] = @p1
```
```sql
DELETE [u] FROM [users] AS [u] OUTPUT [u].[id], [u].[string] WHERE [u].[string] = @p1
```
```sql
DELETE [u] FROM [users] AS [u] WHERE [u].[string] = @p1
```
```sql
WITH [old_users] AS (SELECT [u].[id] FROM [users] AS [u] WHERE [u].[number] < @p1) DELETE [u] FROM [users] AS [u]
```
**Result for MySQL:**
```sql
DELETE `u` FROM `users` AS `u` INNER JOIN `orders` AS `o` ON `u`.`id` = `o`.`id` WHERE `u`.`string` = ?
```
```sql
DELETE `u` FROM `users` AS `u` WHERE `u`.`string` = ?
```
```sql
DELETE `u` FROM `users` AS `u` WHERE `u`.`string` = ?
```
```sql
WITH `old_users` AS (SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` < ?) DELETE `u` FROM `users` AS `u`
```
**Result for PostgreSQL:**
```sql
DELETE FROM "users" AS "u" USING "orders" AS "o" WHERE ("u"."id" = "o"."id" AND "u"."string" = $1)
```
```sql
DELETE FROM "users" AS "u" WHERE "u"."string" = $1 RETURNING "u"."id", "u"."string"
```
```sql
DELETE FROM "users" AS "u" WHERE "u"."string" = $1
```
```sql
WITH "old_users" AS (SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" < $1) DELETE FROM "users" AS "u"
```
**Result for SQLite:**
```sql
DELETE FROM "users" AS "u" INNER JOIN "orders" AS "o" ON "u"."id" = "o"."id" WHERE "u"."string" = ?
```
```sql
DELETE FROM "users" AS "u" WHERE "u"."string" = ? RETURNING "u"."id", "u"."string"
```
```sql
DELETE FROM "users" AS "u" WHERE "u"."string" = ?
```
```sql
WITH "old_users" AS (SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" < ?) DELETE FROM "users" AS "u"
```

## NewDrop
Создаёт новый экземпляр оператора DROP. Принимает источник `Index/Schema/Table/View` и возвращает оператор, который может быть настроен с помощью `Cascade()` или `IfExists()`.
```go
stmtDropCascadeIndex := uast.NewDrop(uast.NewIndex("users_id", uast.NewTable("users", "u"))).
    Cascade()
stmtDropCascadeSchema := uast.NewDrop(uast.NewSchema("test")).
    Cascade()
stmtDropCascadeTable := uast.NewDrop(uast.NewTable("users", "u")).
    Cascade()
stmtDropCascadeView := uast.NewDrop(uast.NewView("users_general", "ug", uast.NewTable("users", "u"))).
    Cascade()
stmtDropIfExistsIndex := uast.NewDrop(uast.NewIndex("users_id", uast.NewTable("users", "u"))).
    IfExists()
stmtDropIfExistsSchema := uast.NewDrop(uast.NewSchema("test")).
    IfExists()
stmtDropIfExistsTable := uast.NewDrop(uast.NewTable("users", "u")).
    IfExists()
stmtDropIfExistsView := uast.NewDrop(uast.NewView("users_general", "ug", uast.NewTable("users", "u"))).
    IfExists()
```
**Result for MariaDB:**
```sql
DROP INDEX `users_id` CASCADE
```
```sql
DROP SCHEMA `test` CASCADE
```
```sql
DROP TABLE `users`
```
```sql
DROP VIEW `users_general` CASCADE
```
```sql
DROP INDEX IF EXISTS `users_id`
```
```sql
DROP SCHEMA IF EXISTS `test`
```
```sql
DROP TABLE IF EXISTS `users`
```
```sql
DROP VIEW IF EXISTS `users_general`
```
**Result for MsSQL:**
```sql
DROP INDEX [users_id]
```
```sql
DROP SCHEMA [test]
```
```sql
DROP TABLE [users]
```
```sql
DROP VIEW [users_general]
```
```sql
DROP INDEX [users_id]
```
```sql
DROP SCHEMA IF EXISTS [test]
```
```sql
DROP TABLE IF EXISTS [users]
```
```sql
DROP VIEW IF EXISTS [users_general]
```
**Result for MySQL:**
```sql
DROP INDEX `users_id`
```
```sql
DROP SCHEMA `test`
```
```sql
DROP TABLE `users`
```
```sql
DROP VIEW `users_general`
```
```sql
DROP INDEX IF EXISTS `users_id`
```
```sql
DROP SCHEMA `test`
```
```sql
DROP TABLE IF EXISTS `users`
```
```sql
DROP VIEW IF EXISTS `users_general`
```
**Result for PostgreSQL:**
```sql
DROP INDEX "users_id" CASCADE
```
```sql
DROP SCHEMA "test" CASCADE
```
```sql
DROP TABLE "users" CASCADE
```
```sql
DROP VIEW "users_general" CASCADE
```
```sql
DROP INDEX IF EXISTS "users_id"
```
```sql
DROP SCHEMA IF EXISTS "test"
```
```sql
DROP TABLE IF EXISTS "users"
```
```sql
DROP VIEW IF EXISTS "users_general"
```
**Result for SQLite:**
```sql
DROP INDEX "users_id"
```
```sql
DROP SCHEMA "test"
```
```sql
DROP TABLE "users"
```
```sql
DROP VIEW "users_general"
```
```sql
DROP INDEX IF EXISTS "users_id"
```
```sql
DROP SCHEMA "test"
```
```sql
DROP TABLE IF EXISTS "users"
```
```sql
DROP VIEW IF EXISTS "users_general"
```

## NewInsert
Создаёт новый экземпляр оператора INSERT. Принимает источник таблицы и возвращает оператор, который может быть настроен с помощью `Returning`, `Source/Values`, `With`.
```go
stmtInsertReturning := uast.NewInsert(uast.NewTable("users", "u")).
    Values(
		uast.Pair(uast.Field[string]("u", "string"), uast.Value("ivan")),
		uast.Pair(uast.Field[int]("u", "number"), uast.Value(2)),
	).
	Returning(
		uast.Field[int64]("u", "id"),
		uast.Field[string]("u", "string"),
	)
stmtInsertSource := uast.NewInsert(uast.NewTable("users", "u")).
	Source(NewSelect(uast.NewTable("users", "u")).
		Field(
			uast.Field[string]("u", "string"),
			uast.Field[int]("u", "number"),
		).
		Where(
			uast.Equal(uast.Field[string]("u", "string"), uast.Value("active")),
		),
	)
stmtInsertValues := uast.NewInsert(uast.NewTable("users", "u")).
    Values(
		uast.Pair(uast.Field[string]("u", "string"), uast.Value("ivan")),
		uast.Pair(uast.Field[int]("u", "number"), uast.Value(2)),
	).
    Upsert(
		uast.Pair(uast.Field[string]("u", "string"), uast.Value("updated")),
	)
stmtInsertWith := NewInsert(uast.NewTable("users", "u")).
	Values(
		uast.Pair(uast.Field[string]("u", "string"), uast.Value("ivan")),
		uast.Pair(uast.Field[int]("u", "number"), uast.Value(2)),
	).
	With(
		uast.WithN("old_users", uast.NewSelect(uast.NewTable("users", "u")).
			Field(
                uast.Field[int64]("u", "id"),
		    ).
			Where(
				uast.Less(uast.Field[int]("u", "number"), uast.Value(2)),
			),
		),
	)
```
**Result for MariaDB:**
```sql
INSERT INTO `users` AS `u` (`string`, `number`) VALUES (?, ?) RETURNING `u`.`id`, `u`.`string`
```
```sql
INSERT INTO `users` AS `u` (`string`, `number`) SELECT `u`.`string`, `u`.`number` FROM `users` AS `u` WHERE `u`.`string` = ?
```
```sql
INSERT INTO `users` AS `u` (`string`, `number`) VALUES (?, ?) ON DUPLICATE KEY UPDATE `string` = ?
```
```sql
WITH `old_users` AS (SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` < ?) INSERT INTO `users` AS `u` (`string`, `number`) VALUES (?, ?)
```
**Result for MsSQL:**
```sql
INSERT INTO [users] AS [u] ([string], [number]) OUTPUT [u].[id], [u].[string] VALUES (@p1, @p2)
```
```sql
INSERT INTO [users] AS [u] ([string], [number]) SELECT [u].[string], [u].[number] FROM [users] AS [u] WHERE [u].[string] = @p1
```
```sql
INSERT INTO [users] AS [u] ([string], [number]) VALUES (@p1, @p2)
```
```sql
WITH [old_users] AS (SELECT [u].[id] FROM [users] AS [u] WHERE [u].[number] < @p1) INSERT INTO [users] AS [u] ([string], [number]) VALUES (@p2, @p3)
```
**Result for MySQL:**
```sql
INSERT INTO `users` AS `u` (`string`, `number`) VALUES (?, ?)
```
```sql
INSERT INTO `users` AS `u` (`string`, `number`) SELECT `u`.`string`, `u`.`number` FROM `users` AS `u` WHERE `u`.`string` = ?
```
```sql
INSERT INTO `users` AS `u` (`string`, `number`) VALUES (?, ?) ON DUPLICATE KEY UPDATE `string` = ?
```
```sql
WITH `old_users` AS (SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` < ?) INSERT INTO `users` AS `u` (`string`, `number`) VALUES (?, ?)
```
**Result for PostgreSQL:**
```sql
INSERT INTO "users" AS "u" ("string", "number") VALUES ($1, $2) RETURNING "u"."id", "u"."string"
```
```sql
INSERT INTO "users" AS "u" ("string", "number") SELECT "u"."string", "u"."number" FROM "users" AS "u" WHERE "u"."string" = $1
```
```sql
INSERT INTO "users" AS "u" ("string", "number") VALUES ($1, $2) ON CONFLICT DO UPDATE SET "string" = $3
```
```sql
WITH "old_users" AS (SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" < $1) INSERT INTO "users" AS "u" ("string", "number") VALUES ($2, $3)
```
**Result for SQLite:**
```sql
INSERT INTO "users" AS "u" ("string", "number") VALUES (?, ?) RETURNING "u"."id", "u"."string"
```
```sql
INSERT INTO "users" AS "u" ("string", "number") SELECT "u"."string", "u"."number" FROM "users" AS "u" WHERE "u"."string" = ?
```
```sql
INSERT INTO "users" AS "u" ("string", "number") VALUES (?, ?) ON CONFLICT DO UPDATE SET "string" = ?
```
```sql
WITH "old_users" AS (SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" < ?) INSERT INTO "users" AS "u" ("string", "number") VALUES (?, ?)
```

## NewSelect
Создаёт новый экземпляр оператора SELECT. Принимает источник таблицы и возвращает оператор, который может быть настроен с помощью `Distinct`, `Field`, `GroupBy`, `Having`, `Join`, `OrderBy`, `Pagination`, `Unions`, `Where`, `With`.
```go
stmtSelectDistinct := uast.NewSelect(uast.NewTable("users", "u")).
    Distinct().
    Field(
        uast.Field[int64]("u", "id"),
    ).
    Where(
		uast.Equal(uast.Field[int]("u", "number"), uast.Value(2)),
	)
stmtSelectField := uast.NewSelect(uast.NewTable("users", "u")).
    Field(
        uast.Field[int64]("u", "id"),
    ).
    Where(
		uast.Equal(uast.Field[int]("u", "number"), uast.Value(2)),
	)
stmtSelectGroupBy := uast.NewSelect(uast.NewTable("users", "u")).
	Field(
		uast.Field[string]("u", "string"),
		uast.Count(uast.Field[int64]("u", "id"), false).As("cnt"),
	).
	GroupBy(
		uast.Field[string]("u", "string"),
	)
stmtSelectHaving := uast.NewSelect(uast.NewTable("users", "u")).
	Field(
		uast.Field[string]("u", "string"),
		uast.Count(uast.Field[int64]("u", "id"), false).As("cnt"),
	).
	GroupBy(
        uast.Field[string]("u", "string"),
    ).
	Having(
		uast.Greater(uast.Count(uast.Field[int64]("u", "id"), false), uast.Value[int64](2)),
	)
stmtSelectJoin := uast.NewSelect(uast.NewTable("users", "u")).
	Field(
		uast.Field[int64]("u", "id"),
		uast.Field[string]("o", "string"),
	).
	Join(
		uast.Inner(uast.NewTable("orders", "o"), Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("o", "id"))),
	)
stmtSelectOrderBy := uast.NewSelect(uast.NewTable("users", "u")).
	Field(
		uast.Field[int64]("u", "id"),
	).
	OrderBy(
		uast.Desc(uast.Field[int]("u", "number")),
		uast.Asc(uast.Field[string]("u", "string")),
	)
stmtSelectPagination := uast.NewSelect(uast.NewTable("users", "u")).
	Field(
		uast.Field[int64]("u", "id"),
	).
	Pagination(10, 20)
stmtSelectUnions := uast.NewSelect(uast.NewTable("users", "u")).
	Field(
		uast.Field[string]("u", "string"),
	).
	Unions(
		uast.UnionAll(uast.NewSelect(uast.NewTable("orders", "o")).
			Field(
				uast.Field[string]("o", "string"),
			),
		),
	)
stmtSelectWhere := uast.NewSelect(uast.NewTable("users", "u")).
	Field(
		uast.Field[int64]("u", "id"),
	).
	Where(
		uast.Equal(uast.Field[int]("u", "number"), uast.Value(2)),
	)
stmtSelectWith := uast.NewSelect(uast.NewCTE("cte_test", "ct")).
	Field(
		uast.Field[int64]("ct", "id"),
	).
	With(
		uast.WithN("cte_test", uast.NewSelect(uast.NewTable("users", "u")).
			Field(
                uast.Field[int64]("u", "id"),
            ).
			Where(
                uast.Greater(uast.Field[int]("u", "number"), uast.Value(2)),
            ),
		),
	)
```
**Result for MariaDB:**
```sql
SELECT DISTINCT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` = ?
```
```sql
SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` = ?
```
```sql
SELECT `u`.`string`, COUNT(`u`.`id`) AS `cnt` FROM `users` AS `u` GROUP BY `u`.`string`
```
```sql
SELECT `u`.`string`, COUNT(`u`.`id`) AS `cnt` FROM `users` AS `u` GROUP BY `u`.`string` HAVING COUNT(`u`.`id`) > ?
```
```sql
SELECT `u`.`id`, `o`.`string` FROM `users` AS `u` INNER JOIN `orders` AS `o` ON `u`.`id` = `o`.`id`
```
```sql
SELECT `u`.`id` FROM `users` AS `u` ORDER BY `u`.`number` DESC, `u`.`string` ASC
```
```sql
SELECT `u`.`id` FROM `users` AS `u` LIMIT ? OFFSET ?
```
```sql
SELECT `u`.`string` FROM `users` AS `u` UNION ALL SELECT `o`.`string` FROM `orders` AS `o`
```
```sql
SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` = ?
```
```sql
WITH `cte_test` AS (SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` > ?) SELECT `ct`.`id` FROM `cte_test` AS `ct`
```
**Result for MsSQL:**
```sql
SELECT DISTINCT [u].[id] FROM [users] AS [u] WHERE [u].[number] = @p1
```
```sql
SELECT [u].[id] FROM [users] AS [u] WHERE [u].[number] = @p1
```
```sql
SELECT [u].[string], COUNT([u].[id]) AS [cnt] FROM [users] AS [u] GROUP BY [u].[string]
```
```sql
SELECT [u].[string], COUNT([u].[id]) AS [cnt] FROM [users] AS [u] GROUP BY [u].[string] HAVING COUNT([u].[id]) > @p1
```
```sql
SELECT [u].[id], [o].[string] FROM [users] AS [u] INNER JOIN [orders] AS [o] ON [u].[id] = [o].[id]
```
```sql
SELECT [u].[id] FROM [users] AS [u] ORDER BY [u].[number] DESC, [u].[string] ASC
```
```sql
SELECT [u].[id] FROM [users] AS [u] ORDER BY 1 ASC OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY
```
```sql
SELECT [u].[string] FROM [users] AS [u] UNION ALL SELECT [o].[string] FROM [orders] AS [o]
```
```sql
SELECT [u].[id] FROM [users] AS [u] WHERE [u].[number] = @p1
```
```sql
WITH [cte_test] AS (SELECT [u].[id] FROM [users] AS [u] WHERE [u].[number] > @p1) SELECT [ct].[id] FROM [cte_test] AS [ct]
```
**Result for MySQL:**
```sql
SELECT DISTINCT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` = ?
```
```sql
SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` = ?
```
```sql
SELECT `u`.`string`, COUNT(`u`.`id`) AS `cnt` FROM `users` AS `u` GROUP BY `u`.`string`
```
```sql
SELECT `u`.`string`, COUNT(`u`.`id`) AS `cnt` FROM `users` AS `u` GROUP BY `u`.`string` HAVING COUNT(`u`.`id`) > ?
```
```sql
SELECT `u`.`id`, `o`.`string` FROM `users` AS `u` INNER JOIN `orders` AS `o` ON `u`.`id` = `o`.`id`
```
```sql
SELECT `u`.`id` FROM `users` AS `u` ORDER BY `u`.`number` DESC, `u`.`string` ASC
```
```sql
SELECT `u`.`id` FROM `users` AS `u` LIMIT ? OFFSET ?
```
```sql
SELECT `u`.`string` FROM `users` AS `u` UNION ALL SELECT `o`.`string` FROM `orders` AS `o`
```
```sql
SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` = ?
```
```sql
WITH `cte_test` AS (SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` > ?) SELECT `ct`.`id` FROM `cte_test` AS `ct`
```
**Result for PostgreSQL:**
```sql
SELECT DISTINCT "u"."id" FROM "users" AS "u" WHERE "u"."number" = $1
```
```sql
SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" = $1
```
```sql
SELECT "u"."string", COUNT("u"."id") AS "cnt" FROM "users" AS "u" GROUP BY "u"."string"
```
```sql
SELECT "u"."string", COUNT("u"."id") AS "cnt" FROM "users" AS "u" GROUP BY "u"."string" HAVING COUNT("u"."id") > $1
```
```sql
SELECT "u"."id", "o"."string" FROM "users" AS "u" INNER JOIN "orders" AS "o" ON "u"."id" = "o"."id"
```
```sql
SELECT "u"."id" FROM "users" AS "u" ORDER BY "u"."number" DESC, "u"."string" ASC
```
```sql
SELECT "u"."id" FROM "users" AS "u" LIMIT $1 OFFSET $2
```
```sql
SELECT "u"."string" FROM "users" AS "u" UNION ALL SELECT "o"."string" FROM "orders" AS "o"
```
```sql
SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" = $1
```
```sql
WITH "cte_test" AS (SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" > $1) SELECT "ct"."id" FROM "cte_test" AS "ct"
```
**Result for SQLite:**
```sql
SELECT DISTINCT "u"."id" FROM "users" AS "u" WHERE "u"."number" = ?
```
```sql
SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" = ?
```
```sql
SELECT "u"."string", COUNT("u"."id") AS "cnt" FROM "users" AS "u" GROUP BY "u"."string"
```
```sql
SELECT "u"."string", COUNT("u"."id") AS "cnt" FROM "users" AS "u" GROUP BY "u"."string" HAVING COUNT("u"."id") > ?
```
```sql
SELECT "u"."id", "o"."string" FROM "users" AS "u" INNER JOIN "orders" AS "o" ON "u"."id" = "o"."id"
```
```sql
SELECT "u"."id" FROM "users" AS "u" ORDER BY "u"."number" DESC, "u"."string" ASC
```
```sql
SELECT "u"."id" FROM "users" AS "u" LIMIT ? OFFSET ?
```
```sql
SELECT "u"."string" FROM "users" AS "u" UNION ALL SELECT "o"."string" FROM "orders" AS "o"
```
```sql
SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" = ?
```
```sql
WITH "cte_test" AS (SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" > ?) SELECT "ct"."id" FROM "cte_test" AS "ct"
```

## NewTruncate
Создаёт новый экземпляр оператора TRUNCATE. Принимает источник таблицы и возвращает оператор, который можно настроить с помощью `Cascade()` или `RestartIdentity()`.
```go
stmtTruncateDefault := uast.NewTruncate(uast.NewTable("users", "u"))
stmtTruncateCascade := uast.NewTruncate(uast.NewTable("users", "u")).
    Cascade()
stmtTruncateRestartIdentity := uast.NewTruncate(uast.NewTable("users", "u")).
    RestartIdentity()
```
**Result for MariaDB:**
```sql
TRUNCATE TABLE `users`
```
```sql
TRUNCATE TABLE `users` CASCADE
```
```sql
TRUNCATE TABLE `users` RESTART IDENTITY
```
**Result for MsSQL:**
```sql
TRUNCATE TABLE [users]
```
```text
Not supported
```
```text
Not supported
```
**Result for MySQL:**
```sql
TRUNCATE TABLE `users`
```
```text
Not supported
```
```text
Not supported
```
**Result for PostgreSQL:**
```sql
TRUNCATE TABLE "users"
```
```sql
TRUNCATE TABLE "users" CASCADE
```
```sql
TRUNCATE TABLE "users" RESTART IDENTITY
```
**Result for SQLite:**
```sql
TRUNCATE TABLE "users"
```
```text
Not supported
```
```text
Not supported
```

## NewUpdate
Создаёт новый экземпляр оператора UPDATE. Принимает источник таблицы и возвращает оператор, который может быть настроен с помощью `Join`, `Returning`, `Set`, `Where`, `With`.
```go
stmtUpdateJoin := uast.NewUpdate(uast.NewTable("users", "u")).
    Join(
		uast.Inner(uast.NewTable("orders", "o"), Equal(uast.Field[int64]("u", "id"), uast.Field[int64]("o", "id"))),
    ).
    Set(
        uast.Assign(uast.Field[string]("u", "string"), uast.Value("active")),
    ).
    Where(
        uast.Equal(uast.Field[int]("u", "number"), uast.Value(2)),
    ).
stmtUpdateReturning := uast.NewUpdate(uast.NewTable("users", "u")).
    Set(
        uast.Assign(uast.Field[string]("u", "string"), uast.Value("active")),
    ).
    Where(
        uast.Equal(uast.Field[int]("u", "number"), uast.Value(2)),
    ).
    Returning(
        uast.Field[int64]("u", "id"),
        uast.Field[string]("u", "string")
    )
stmtUpdateSet := uast.NewUpdate(uast.NewTable("users", "u")).
    Set(
        uast.Assign(uast.Field[string]("u", "string"), uast.Value("active")),
    ).
    Where(
        uast.Equal(uast.Field[int]("u", "number"), uast.Value(2)),
    )
stmtUpdateWhere := uast.NewUpdate(uast.NewTable("users", "u")).
    Set(
        uast.Assign(uast.Field[string]("u", "string"), uast.Value("active")),
    ).
    Where(
        uast.Equal(uast.Field[int]("u", "number"), uast.Value(2)),
    )
stmtUpdateWith := NewUpdate(uast.NewTable("users", "u")).
	Set(
		uast.Assign(uast.Field[string]("u", "string"), uast.Value("active")),
	).
	With(
		uast.WithN("old_users", uast.NewSelect(uast.NewTable("users", "u")).
			Field(
                uast.Field[int64]("u", "id"),
            ).
			Where(
                uast.Less(uast.Field[int]("u", "number"), uast.Value(2)),
            ),
		),
	)
```
**Result for MariaDB:**
```sql
UPDATE `users` AS `u` INNER JOIN `orders` AS `o` ON `u`.`id` = `o`.`id` SET `u`.`string` = ? WHERE `o`.`string` = ?
```
```sql
UPDATE `users` AS `u` SET `u`.`string` = ? WHERE `u`.`number` = ? RETURNING `u`.`id`, `u`.`string`
```
```sql
UPDATE `users` AS `u` SET `u`.`string` = ? WHERE `u`.`number` = ?
```
```sql
UPDATE `users` AS `u` SET `u`.`string` = ? WHERE `u`.`number` = ?
```
```sql
WITH `old_users` AS (SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` < ?) UPDATE `users` AS `u` SET `u`.`string` = ?
```
**Result for MsSQL:**
```sql
UPDATE [users] AS [u] INNER JOIN [orders] AS [o] ON [u].[id] = [o].[id] SET [u].[string] = @p1 WHERE [o].[string] = @p2
```
```sql
UPDATE [users] AS [u] OUTPUT [u].[id], [u].[string] SET [u].[string] = @p1 WHERE [u].[number] = @p2
```
```sql
UPDATE [users] AS [u] SET [u].[string] = @p1 WHERE [u].[number] = @p2
```
```sql
UPDATE [users] AS [u] SET [u].[string] = @p1 WHERE [u].[number] = @p2
```
```sql
WITH [old_users] AS (SELECT [u].[id] FROM [users] AS [u] WHERE [u].[number] < @p1) UPDATE [users] AS [u] SET [u].[string] = @p2
```
**Result for MySQL:**
```sql
UPDATE `users` AS `u` INNER JOIN `orders` AS `o` ON `u`.`id` = `o`.`id` SET `u`.`string` = ? WHERE `o`.`string` = ?
```
```sql
UPDATE `users` AS `u` SET `u`.`string` = ? WHERE `u`.`number` = ?
```
```sql
UPDATE `users` AS `u` SET `u`.`string` = ? WHERE `u`.`number` = ?
```
```sql
UPDATE `users` AS `u` SET `u`.`string` = ? WHERE `u`.`number` = ?
```
```sql
WITH `old_users` AS (SELECT `u`.`id` FROM `users` AS `u` WHERE `u`.`number` < ?) UPDATE `users` AS `u` SET `u`.`string` = ?
```
**Result for PostgreSQL:**
```sql
UPDATE "users" AS "u" INNER JOIN "orders" AS "o" ON "u"."id" = "o"."id" SET "u"."string" = $1 WHERE "o"."string" = $2
```
```sql
UPDATE "users" AS "u" SET "u"."string" = $1 WHERE "u"."number" = $2 RETURNING "u"."id", "u"."string"
```
```sql
UPDATE "users" AS "u" SET "u"."string" = $1 WHERE "u"."number" = $2
```
```sql
UPDATE "users" AS "u" SET "u"."string" = $1 WHERE "u"."number" = $2
```
```sql
WITH "old_users" AS (SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" < $1) UPDATE "users" AS "u" SET "u"."string" = $2
```
**Result for SQLite:**
```sql
UPDATE "users" AS "u" INNER JOIN "orders" AS "o" ON "u"."id" = "o"."id" SET "u"."string" = ? WHERE "o"."string" = ?
```
```sql
UPDATE "users" AS "u" SET "u"."string" = ? WHERE "u"."number" = ? RETURNING "u"."id", "u"."string"
```
```sql
UPDATE "users" AS "u" SET "u"."string" = ? WHERE "u"."number" = ?
```
```sql
UPDATE "users" AS "u" SET "u"."string" = ? WHERE "u"."number" = ?
```
```sql
WITH "old_users" AS (SELECT "u"."id" FROM "users" AS "u" WHERE "u"."number" < ?) UPDATE "users" AS "u" SET "u"."string" = ?
```