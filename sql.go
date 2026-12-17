// UAST (Universal Abstract Syntax Tree)
// Copyright (C) 2026 Mikhail Dadaev
//
// SPDX-License-Identifier: AGPL-3.0-only
//
// This program is dual-licensed: you may redistribute it and/or modify
// it under the terms of the GNU Affero General Public License, version 3
// only, as published by the Free Software Foundation, or obtain a separate
// commercial license — see the LICENSE and README files for details.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package uast

import (
	"database/sql"
	"sync"
)

// Public structures
type SupportLimits struct {
	MaxComparison  int
	MaxDepth       int
	MaxField       int
	MaxFunction    int
	MaxLengthArray int
	MaxLengthData  int
	MaxLengthLimit int
	MaxSubquery    int
	MaxUnions      int
	MaxWith        int
}
type SQLBuilder struct {
	config    *config
	limits    SupportLimits
	mutate    bool
	pool      *sync.Pool
	processor processor
	strateger strateger
}
type SQLOption func(*SQLBuilder)

// Public constructors
func NewSQL(options ...SQLOption) *SQLBuilder {
	sqlBuilder := &SQLBuilder{
		config: DialectDefault.config,
		limits: defaultLimits,
		mutate: false,
		pool: &sync.Pool{
			New: func() any {
				return newContext()
			},
		},
		processor: DialectDefault.processor,
		strateger: DialectDefault.strateger,
	}
	for _, opt := range options {
		opt(sqlBuilder)
	}
	return sqlBuilder
}

// Public functions
func WithDialect(dialect *SupportDialect) SQLOption {
	return func(sqlBuilder *SQLBuilder) {
		if dialect != nil {
			sqlBuilder.config = dialect.config
			sqlBuilder.processor = dialect.processor
			sqlBuilder.strateger = dialect.strateger
		}
	}
}
func WithLimits(limits SupportLimits) SQLOption {
	limits = normalizeLimits(limits)
	return func(sqlBuilder *SQLBuilder) {
		sqlBuilder.limits = limits
	}
}
func WithMutate(mutate bool) SQLOption {
	return func(sqlBuilder *SQLBuilder) {
		sqlBuilder.mutate = mutate
	}
}

// Public methods
func (sqlBuilder *SQLBuilder) Build(statement statement) (string, []any, error) {
	if statement == nil {
		return "", nil, ErrInvalidStatement
	}
	contexter := sqlBuilder.pool.Get().(*contexter)
	contexter.limits = sqlBuilder.limits
	defer func() {
		contexter.resetAll()
		sqlBuilder.pool.Put(contexter)
	}()
	stmt := statement
	if !sqlBuilder.mutate {
		stmt = statement.clone()
	}
	baseRenderer := sqlBuilder.processor.createRenderer(sqlBuilder.config, contexter, sqlBuilder.strateger)
	baseTransformer := sqlBuilder.processor.createTransformer(sqlBuilder.config, contexter, sqlBuilder.strateger)
	baseValidator := sqlBuilder.processor.createValidator(sqlBuilder.config, contexter, sqlBuilder.strateger)
	if err := stmt.validate(baseValidator); err != nil {
		return "", nil, err
	}
	if err := stmt.transform(baseTransformer); err != nil {
		return "", nil, err
	}
	if err := stmt.render(baseRenderer); err != nil {
		return "", nil, err
	}
	return contexter.bufferQuery.String(), contexter.bufferValue, nil
}
func (sqlBuilder *SQLBuilder) Close() {
	sqlBuilder.pool = nil
}
func (sqlBuilder *SQLBuilder) Exec(stmt statement, db *sql.DB) (sql.Result, error) {
	query, args, err := sqlBuilder.Build(stmt)
	if err != nil {
		return nil, err
	}
	return db.Exec(query, args...)
}
func (sqlBuilder *SQLBuilder) SetDialect(dialect *SupportDialect) {
	if sqlBuilder.mutate {
		return
	}
	if dialect != nil {
		sqlBuilder.config = dialect.config
		sqlBuilder.processor = dialect.processor
		sqlBuilder.strateger = dialect.strateger
	}
}
func (sqlBuilder *SQLBuilder) SetLimits(limits SupportLimits) {
	limits = normalizeLimits(limits)
	sqlBuilder.limits = limits
}
func (sqlBuilder *SQLBuilder) SetMutate(mutate bool) {
	sqlBuilder.mutate = mutate
}
func (sqlBuilder *SQLBuilder) Query(stmt statement, db *sql.DB) (*sql.Rows, error) {
	query, args, err := sqlBuilder.Build(stmt)
	if err != nil {
		return nil, err
	}
	return db.Query(query, args...)
}
func (sqlBuilder *SQLBuilder) QueryRow(stmt statement, db *sql.DB) (*sql.Row, error) {
	query, args, err := sqlBuilder.Build(stmt)
	if err != nil {
		return nil, err
	}
	return db.QueryRow(query, args...), nil
}

// Private variables
var defaultLimits = SupportLimits{
	MaxComparison:  48,
	MaxDepth:       16,
	MaxField:       128,
	MaxFunction:    128,
	MaxLengthArray: 256,
	MaxLengthData:  256,
	MaxLengthLimit: 512,
	MaxSubquery:    32,
	MaxUnions:      16,
	MaxWith:        8,
}

// Private interfaces
type statement interface {
	clone() statement
	render(baseRenderer *baseRenderer) error
	transform(baseTransformer *baseTransformer) error
	validate(baseValidator *baseValidator) error
}

// Private functions
func normalizeLimits(limits SupportLimits) SupportLimits {
	for _, f := range []struct {
		ptr *int
		def int
	}{
		{&limits.MaxComparison, defaultLimits.MaxComparison},
		{&limits.MaxDepth, defaultLimits.MaxDepth},
		{&limits.MaxField, defaultLimits.MaxField},
		{&limits.MaxFunction, defaultLimits.MaxFunction},
		{&limits.MaxLengthArray, defaultLimits.MaxLengthArray},
		{&limits.MaxLengthData, defaultLimits.MaxLengthData},
		{&limits.MaxLengthLimit, defaultLimits.MaxLengthLimit},
		{&limits.MaxSubquery, defaultLimits.MaxSubquery},
		{&limits.MaxUnions, defaultLimits.MaxUnions},
		{&limits.MaxWith, defaultLimits.MaxWith},
	} {
		if *f.ptr <= 0 {
			*f.ptr = f.def
		}
	}
	return limits
}
