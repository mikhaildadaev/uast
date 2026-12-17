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

// Public structures
type WindowFrame struct {
	Type  string
	Start string
	End   string
}
type WindowSpec struct {
	partition []ExpressionBase
	order     []*clauseOrderBy
	frame     *WindowFrame
}
type WindowOption func(*WindowSpec)

// Public methods
func GroupsBetween(start, end string) WindowOption {
	return func(windowSpec *WindowSpec) {
		windowSpec.frame = &WindowFrame{
			Type:  "GROUPS",
			Start: start,
			End:   end,
		}
	}
}
func OrderBy(orders ...*clauseOrderBy) WindowOption {
	return func(windowSpec *WindowSpec) {
		windowSpec.order = orders
	}
}
func PartitionBy(exprs ...ExpressionBase) WindowOption {
	return func(windowSpec *WindowSpec) {
		windowSpec.partition = exprs
	}
}
func RangeBetween(start, end string) WindowOption {
	return func(windowSpec *WindowSpec) {
		windowSpec.frame = &WindowFrame{
			Type:  "RANGE",
			Start: start,
			End:   end,
		}
	}
}
func RowsBetween(start, end string) WindowOption {
	return func(windowSpec *WindowSpec) {
		windowSpec.frame = &WindowFrame{
			Type:  "ROWS",
			Start: start,
			End:   end,
		}
	}
}
