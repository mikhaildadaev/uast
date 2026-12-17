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
func Assign[T typeScalar](field *exprField[T], value ExpressionSafe[T]) *clauseSet {
	return &clauseSet{
		field: field,
		value: value,
	}
}

// Private structures
type clauseSet struct {
	field markExpressable
	value ExpressionBase
}

// Private methods
func (clause *clauseSet) clone() *clauseSet {
	copy := *clause
	return &copy
}
func (clause *clauseSet) render(baseRenderer *baseRenderer) error {
	if err := clause.field.render(baseRenderer); err != nil {
		return err
	}
	baseRenderer.renderOperator(uastCompositeSingleSpace)
	baseRenderer.renderOperator(uastComparisonEqual)
	baseRenderer.renderOperator(uastCompositeSingleSpace)
	if err := clause.value.render(baseRenderer); err != nil {
		return err
	}
	return nil
}
func (clause *clauseSet) validate(baseValidator *baseValidator) error {
	if clause.field == nil || clause.value == nil {
		return ErrInvalidStatementSet
	}
	if err := clause.field.validate(baseValidator); err != nil {
		return err
	}
	if err := clause.value.validate(baseValidator); err != nil {
		return err
	}
	return nil
}
