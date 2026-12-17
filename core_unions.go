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

// Public functions
func Union(statement statement) *clauseUnions {
	return &clauseUnions{
		operator:  uastUnion,
		statement: statement,
	}
}
func UnionAll(statement statement) *clauseUnions {
	return &clauseUnions{
		operator:  uastUnionAll,
		statement: statement,
	}
}
func UnionExcept(statement statement) *clauseUnions {
	return &clauseUnions{
		operator:  uastUnionExcept,
		statement: statement,
	}
}
func UnionIntersect(statement statement) *clauseUnions {
	return &clauseUnions{
		operator:  uastUnionIntersect,
		statement: statement,
	}
}

// Private structures
type clauseUnions struct {
	operator  unionOperator
	statement statement
}

// Private methods
func (clause *clauseUnions) clone() *clauseUnions {
	copy := *clause
	copy.statement = clause.statement.clone()
	return &copy
}
func (clause *clauseUnions) render(baseRenderer *baseRenderer) error {
	baseRenderer.renderOperator(clause.operator)
	baseRenderer.renderOperator(uastCompositeSingleSpace)
	if err := clause.statement.render(baseRenderer); err != nil {
		return err
	}
	return nil
}
func (clause *clauseUnions) validate(baseValidator *baseValidator) error {
	if clause.statement == nil {
		return ErrInvalidStatementUnions
	}
	if err := clause.statement.validate(baseValidator); err != nil {
		return err
	}
	return nil
}
