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

// Private types
type comparisonTransform func(*baseTransformer, transformComparison) error
type functionTransform func(*baseTransformer, transformFunction) error

// Private structures
type baseTransformer struct {
	config    *config
	contexter *contexter
	strateger strateger
}

// Private constructors
func newTransformer(config *config, contexter *contexter, strateger strateger) *baseTransformer {
	return &baseTransformer{
		config:    config,
		contexter: contexter,
		strateger: strateger,
	}
}

// Private methods
func (transformer *baseTransformer) transformComparison() error {
	for _, expr := range transformer.contexter.collectionComparison {
		if dialectComparison, exists := transformer.config.listComparisons[expr.getOperator()]; exists {
			if err := dialectComparison(transformer, expr); err != nil {
				return err
			}
		}
	}
	return nil
}
func (transformer *baseTransformer) transformFunction() error {
	for _, expr := range transformer.contexter.collectionFunction {
		if dialectFunction, exists := transformer.config.listFunctions[expr.getService()]; exists {
			if err := dialectFunction(transformer, expr); err != nil {
				return err
			}
		}
	}
	return nil
}
