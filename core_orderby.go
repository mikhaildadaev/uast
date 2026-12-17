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

// Private interfaces
type markOrderable interface {
	ExpressionBase
	isOrderable()
}

// Private structures
type clauseOrderBy struct {
	direction  bool
	expression ExpressionBase
}

// Private methods
func (clause *clauseOrderBy) clone() ExpressionBase {
	copy := *clause
	return &copy
}
func (clause *clauseOrderBy) isExpressionBase() {}
func (clause *clauseOrderBy) isOrderable()      {}
func (clause *clauseOrderBy) render(baseRenderer *baseRenderer) error {
	if err := clause.expression.render(baseRenderer); err != nil {
		return err
	}
	baseRenderer.renderOperator(uastCompositeSingleSpace)
	if clause.direction {
		baseRenderer.renderOperator(uastOrderDesc)
	} else {
		baseRenderer.renderOperator(uastOrderAsc)
	}
	return nil
}
func (clause *clauseOrderBy) validate(baseValidator *baseValidator) error {
	if clause == nil {
		return ErrInvalidStatementOrderBy
	}
	return nil
}
