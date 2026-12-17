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
type clausePagination struct {
	reverse       bool
	serviceLimit  modifierService
	serviceOffset modifierService
	suffixLimit   modifierService
	suffixOffset  modifierService
	valueLimit    int
	valueOffset   int
}

// Private methods
func (clause *clausePagination) clone() *clausePagination {
	copy := *clause
	return &copy
}
func (clause *clausePagination) render(baseRenderer *baseRenderer) error {
	baseRenderer.renderPagination(clause)
	return nil
}
func (clause *clausePagination) validate(baseValidator *baseValidator) error {
	baseValidator.validatePagination(clause)
	return nil
}
