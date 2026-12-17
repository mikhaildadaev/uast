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
func NewDrop(entity SourceBase) *stmtDrop {
	return &stmtDrop{
		command: uastManagementDrop,
		entity:  entity,
	}
}

// Public methods
func (stmt *stmtDrop) IfExists() *stmtDrop {
	stmt.ifExists = true
	return stmt
}
func (stmt *stmtDrop) IsCascade() *stmtDrop {
	stmt.isCascade = true
	return stmt
}

// Private structures
type stmtDrop struct {
	command   managementService
	entity    SourceBase
	ifExists  bool
	isCascade bool
}

// Private methods
func (stmt *stmtDrop) clone() statement {
	copy := *stmt
	if stmt.entity != nil {
		copy.entity = stmt.entity.clone()
	}
	return &copy
}
func (stmt *stmtDrop) render(baseRenderer *baseRenderer) error {
	return baseRenderer.strateger.renderDrop(baseRenderer, stmt)
}
func (stmt *stmtDrop) transform(baseTransformer *baseTransformer) error {
	return baseTransformer.strateger.transformDrop(baseTransformer, stmt)
}
func (stmt *stmtDrop) validate(baseValidator *baseValidator) error {
	return baseValidator.strateger.validateDrop(baseValidator, stmt)
}
