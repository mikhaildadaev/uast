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

// Private structures
type clauseWhere struct {
	expression ExpressionBase
}

// Private methods
func (clause *clauseWhere) clone() ExpressionBase {
	copy := *clause
	copy.expression = clause.expression.clone()
	return &copy
}
func (clause *clauseWhere) isExpressionBase() {}
func (clause *clauseWhere) isPredicable()     {}
func (clause *clauseWhere) render(baseRenderer *baseRenderer) error {
	return clause.expression.render(baseRenderer)
}
func (clause *clauseWhere) validate(baseValidator *baseValidator) error {
	return clause.expression.validate(baseValidator)
}
