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
func NewComment(onTable SourceBase) *stmtComment {
	return &stmtComment{
		command: uastManagementComment,
		onTable: onTable,
	}
}

// Public methods
func (stmt *stmtComment) OnColumn(onColumn SourceBase) *stmtComment {
	stmt.onColumn = onColumn
	return stmt
}
func (stmt *stmtComment) Is(comment string) *stmtComment {
	stmt.comment = comment
	return stmt
}

// Private structures
type stmtComment struct {
	command  managementService
	comment  string
	onColumn SourceBase
	onTable  SourceBase
}

// Private methods
func (stmt *stmtComment) clone() statement {
	copy := *stmt
	if stmt.onColumn != nil {
		copy.onColumn = stmt.onColumn.clone()
	}
	if stmt.onTable != nil {
		copy.onTable = stmt.onTable.clone()
	}
	return &copy
}
func (stmt *stmtComment) render(baseRenderer *baseRenderer) error {
	return baseRenderer.strateger.renderComment(baseRenderer, stmt)
}
func (stmt *stmtComment) transform(baseTransformer *baseTransformer) error {
	return baseTransformer.strateger.transformComment(baseTransformer, stmt)
}
func (stmt *stmtComment) validate(baseValidator *baseValidator) error {
	return baseValidator.strateger.validateComment(baseValidator, stmt)
}
