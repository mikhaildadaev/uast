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
func NewAlter(entity SourceBase) *stmtAlter {
	return &stmtAlter{
		command: uastManagementAlter,
		entity:  entity,
	}
}

// Public methods
func (stmt *stmtAlter) AddColumns(columns ...markSourceable) *stmtAlter {
	stmt.addColumns = columns
	for _, column := range columns {
		if col, ok := column.(registerStatement); ok {
			col.register(stmt)
		}
	}
	return stmt
}
func (stmt *stmtAlter) AddConstraints(constraints ...ConstraintBase) *stmtAlter {
	stmt.addConstraints = append(stmt.addConstraints, constraints...)
	return stmt
}
func (stmt *stmtAlter) DropColumns(columns ...markSourceable) *stmtAlter {
	stmt.dropColumns = append(stmt.dropColumns, columns...)
	return stmt
}
func (stmt *stmtAlter) DropConstraints(constraints ...ConstraintBase) *stmtAlter {
	stmt.dropConstraints = append(stmt.dropConstraints, constraints...)
	return stmt
}
func (stmt *stmtAlter) RenameColumn(column SourceBase, name string) *stmtAlter {
	stmt.renameColumn = &columnRename{
		column: column,
		name:   name,
	}
	return stmt
}
func (stmt *stmtAlter) RenameConstraint(constraint ConstraintBase, name string) *stmtAlter {
	stmt.renameConstraint = &constraintRename{
		constraint: constraint,
		name:       name,
	}
	return stmt
}
func (stmt *stmtAlter) RenameTo(name string) *stmtAlter {
	stmt.renameTo = name
	return stmt
}
func (stmt *stmtAlter) SetColumns(oprations ...*columnSet) *stmtAlter {
	stmt.setColumns = append(stmt.setColumns, oprations...)
	return stmt
}

// Private structures
type stmtAlter struct {
	command          managementService
	addColumns       []markSourceable
	addConstraints   []ConstraintBase
	dropColumns      []markSourceable
	dropConstraints  []ConstraintBase
	entity           SourceBase
	ifExists         bool
	ifNotExists      bool
	on               SourceBase
	renameColumn     *columnRename
	renameConstraint *constraintRename
	renameTo         string
	setColumns       []*columnSet
}

// Private methods
func (stmt *stmtAlter) clone() statement {
	copy := *stmt
	if len(stmt.addColumns) > 0 {
		copy.addColumns = make([]markSourceable, len(stmt.addColumns))
		for i, col := range stmt.addColumns {
			copy.addColumns[i] = col.clone().(markSourceable)
		}
	}
	if len(stmt.addConstraints) > 0 {
		copy.addConstraints = make([]ConstraintBase, len(stmt.addConstraints))
		for i, constraint := range stmt.addConstraints {
			copy.addConstraints[i] = constraint.clone()
		}
	}
	if len(stmt.dropColumns) > 0 {
		copy.dropColumns = make([]markSourceable, len(stmt.dropColumns))
		for i, col := range stmt.dropColumns {
			copy.dropColumns[i] = col.clone().(markSourceable)
		}
	}
	if len(stmt.dropConstraints) > 0 {
		copy.dropConstraints = make([]ConstraintBase, len(stmt.dropConstraints))
		for i, constraint := range stmt.dropConstraints {
			copy.dropConstraints[i] = constraint.clone()
		}
	}
	if stmt.entity != nil {
		copy.entity = stmt.entity.clone()
	}
	if stmt.on != nil {
		copy.on = stmt.on.clone()
	}
	if stmt.renameColumn != nil {
		copy.renameColumn = &columnRename{
			column: stmt.renameColumn.column.clone(),
			name:   stmt.renameColumn.name,
		}
	}
	if stmt.renameConstraint != nil {
		copy.renameConstraint = &constraintRename{
			constraint: stmt.renameConstraint.constraint.clone(),
			name:       stmt.renameConstraint.name,
		}
	}
	if len(stmt.setColumns) > 0 {
		copy.setColumns = make([]*columnSet, len(stmt.setColumns))
		for i, operation := range stmt.setColumns {
			var clonedColumn SourceBase
			if operation.column != nil {
				clonedColumn = operation.column.clone()
			}
			var clonedValue ExpressionBase
			if operation.value != nil {
				clonedValue = operation.value.clone()
			}
			copy.setColumns[i] = &columnSet{
				column:    clonedColumn,
				operation: operation.operation,
				value:     clonedValue,
				valueType: operation.valueType,
			}
		}
	}
	return &copy
}
func (stmt *stmtAlter) render(baseRenderer *baseRenderer) error {
	return baseRenderer.strateger.renderAlter(baseRenderer, stmt)
}
func (stmt *stmtAlter) transform(baseTransformer *baseTransformer) error {
	return baseTransformer.strateger.transformAlter(baseTransformer, stmt)
}
func (stmt *stmtAlter) validate(baseValidator *baseValidator) error {
	return baseValidator.strateger.validateAlter(baseValidator, stmt)
}
