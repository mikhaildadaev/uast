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

// Public variables
var (
	// Default
	DialectDefault = DialectPostgreSQL
	// Compatible with MariaDB
	DialectDoltDB      = DialectMariaDB
	DialectSingleStore = DialectMariaDB
	// Compatible with MsSQL
	DialectAmazonRDS = DialectMsSQL
	DialectAzureSQL  = DialectMsSQL
	DialectSynapse   = DialectMsSQL
	// Compatible with MySQL
	DialectAuroraMySQL = DialectMySQL
	DialectAzureMySQL  = DialectMySQL
	DialectGoogleMySQL = DialectMySQL
	DialectOceanBase   = DialectMySQL
	DialectPlanetScale = DialectMySQL
	DialectTDSQL       = DialectMySQL
	DialectTiDB        = DialectMySQL
	// Compatible with PostgreSQL
	DialectAlloyDB          = DialectPostgreSQL
	DialectArenadataDB      = DialectPostgreSQL
	DialectAuroraPostgreSQL = DialectPostgreSQL
	DialectAzurePostgreSQL  = DialectPostgreSQL
	DialectCitus            = DialectPostgreSQL
	DialectCockroachDB      = DialectPostgreSQL
	DialectGooglePostgreSQL = DialectPostgreSQL
	DialectGreenplum        = DialectPostgreSQL
	DialectKingbaseES       = DialectPostgreSQL
	DialectNeon             = DialectPostgreSQL
	DialectOpenGauss        = DialectPostgreSQL
	DialectSupabase         = DialectPostgreSQL
	DialectTimescaleDB      = DialectPostgreSQL
	DialectYandexDB         = DialectPostgreSQL
	DialectYugabyteDB       = DialectPostgreSQL
	// Compatible with SQLite
	DialectCloudflareD1 = DialectSQLite
	DialectLiteFS       = DialectSQLite
	DialectTurso        = DialectSQLite
)

// Public structures
type SupportDialect struct {
	config    *config
	name      string
	processor processor
	strateger strateger
}
