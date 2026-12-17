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

// Public constructors
func NewCreate(entity SourceBase) *stmtCreate {
	return &stmtCreate{
		command: uastManagementCreate,
		entity:  entity,
	}
}

// Public methods
func (stmt *stmtCreate) Columns(columns ...markSourceable) *stmtCreate {
	stmt.columns = columns
	for _, column := range columns {
		if col, ok := column.(registerStatement); ok {
			col.register(stmt)
		}
	}
	return stmt
}
func (stmt *stmtCreate) Constraints(constraints ...ConstraintBase) *stmtCreate {
	stmt.constraints = append(stmt.constraints, constraints...)
	return stmt
}
func (stmt *stmtCreate) IfNotExists() *stmtCreate {
	stmt.ifNotExists = true
	return stmt
}
func (stmt *stmtCreate) IsReplace() *stmtCreate {
	stmt.isReplace = true
	return stmt
}
func (stmt *stmtCreate) IsUnique() *stmtCreate {
	stmt.isUnique = true
	return stmt
}
func (stmt *stmtCreate) Source(source statement) *stmtCreate {
	stmt.source = source
	return stmt
}
func (stmt *stmtCreate) On(on SourceBase) *stmtCreate {
	stmt.on = on
	return stmt
}

// Private structures
type stmtCreate struct {
	command     managementService
	columns     []markSourceable
	constraints []ConstraintBase
	entity      SourceBase
	ifNotExists bool
	isReplace   bool
	isUnique    bool
	on          SourceBase
	source      statement
}

// Private methods
func (stmt *stmtCreate) clone() statement {
	copy := *stmt
	if stmt.entity != nil {
		copy.entity = stmt.entity.clone()
	}
	if stmt.on != nil {
		copy.on = stmt.on.clone()
	}
	if stmt.source != nil {
		copy.source = stmt.source.clone()
	}
	if len(stmt.columns) > 0 {
		copy.columns = make([]markSourceable, len(stmt.columns))
		for i, col := range stmt.columns {
			copy.columns[i] = col.clone().(markSourceable)
		}
	}
	if len(stmt.constraints) > 0 {
		copy.constraints = make([]ConstraintBase, len(stmt.constraints))
		for i, constraint := range stmt.constraints {
			copy.constraints[i] = constraint.clone()
		}
	}
	return &copy
}
func (stmt *stmtCreate) render(baseRenderer *baseRenderer) error {
	return baseRenderer.strateger.renderCreate(baseRenderer, stmt)
}
func (stmt *stmtCreate) transform(baseTransformer *baseTransformer) error {
	return baseTransformer.strateger.transformCreate(baseTransformer, stmt)
}
func (stmt *stmtCreate) validate(baseValidator *baseValidator) error {
	return baseValidator.strateger.validateCreate(baseValidator, stmt)
}
