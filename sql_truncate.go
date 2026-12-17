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
func NewTruncate(table *TableSource) *stmtTruncate {
	copy := *table
	copy.withAlias = false
	return &stmtTruncate{
		command: uastManagementTruncate,
		table:   &copy,
	}
}

// Public methods
func (stmt *stmtTruncate) IsCascade() *stmtTruncate {
	stmt.isCascade = true
	return stmt
}
func (stmt *stmtTruncate) IsRestartIdentity() *stmtTruncate {
	stmt.isRestartIdentity = true
	return stmt
}

// Private structures
type stmtTruncate struct {
	command           managementService
	table             *TableSource
	isCascade         bool
	isRestartIdentity bool
}

// Private methods
func (stmt *stmtTruncate) clone() statement {
	copy := *stmt
	if stmt.table != nil {
		copy.table = stmt.table.clone().(*TableSource)
	}
	return &copy
}
func (stmt *stmtTruncate) render(baseRenderer *baseRenderer) error {
	return baseRenderer.strateger.renderTruncate(baseRenderer, stmt)
}
func (stmt *stmtTruncate) transform(baseTransformer *baseTransformer) error {
	return baseTransformer.strateger.transformTruncate(baseTransformer, stmt)
}
func (stmt *stmtTruncate) validate(baseValidator *baseValidator) error {
	return baseValidator.strateger.validateTruncate(baseValidator, stmt)
}
