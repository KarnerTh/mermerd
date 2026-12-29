package database

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type columnTestResult struct {
	Name       string
	isPrimary  bool
	isForeign  bool
	isUnique   bool
	isNullable bool
}

type connectionParameter struct {
	connectionString string
	schema           string
}

var (
	testConnectionPostgres connectionParameter = connectionParameter{connectionString: "postgresql://user:password@localhost:5432/mermerd_test", schema: "public"}
	testConnectionMySql    connectionParameter = connectionParameter{connectionString: "mysql://root:password@tcp(127.0.0.1:3306)/mermerd_test", schema: "mermerd_test"}
	testConnectionMsSql    connectionParameter = connectionParameter{connectionString: "sqlserver://sa:securePassword1!@localhost:1433?database=mermerd_test", schema: "dbo"}
	testConnectionAzure    connectionParameter = connectionParameter{connectionString: "sqlserver://sa:securePassword1!@localhost:1434?database=mermerd_test", schema: "dbo"}
	testConnectionSqlite   connectionParameter = connectionParameter{connectionString: "sqlite3://../mermerd_test.db", schema: "mermerd_test"}
)

func TestDatabaseIntegrations(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	connectorFactory := NewConnectorFactory()
	testCases := []struct {
		dbType           DbType
		connectionString string
		schema           string
	}{
		{
			dbType:           Postgres,
			connectionString: testConnectionPostgres.connectionString,
			schema:           testConnectionPostgres.schema,
		},
		{
			dbType:           MySql,
			connectionString: testConnectionMySql.connectionString,
			schema:           testConnectionMySql.schema,
		},
		{
			dbType:           MsSql,
			connectionString: testConnectionMsSql.connectionString,
			schema:           testConnectionMsSql.schema,
		},
		{
			// Azure SQL is the same as MSSQL
			dbType:           MsSql,
			connectionString: testConnectionAzure.connectionString,
			schema:           testConnectionAzure.schema,
		},
		{
			dbType:           Sqlite3,
			connectionString: testConnectionSqlite.connectionString,
			schema:           testConnectionSqlite.schema,
		},
	}

	for _, testCase := range testCases {
		connector, _ := connectorFactory.NewConnector(testCase.connectionString)

		getConnectionAndConnect := func(t *testing.T) Connector {
			err := connector.Connect()
			if err != nil {
				logrus.Error(err)
				t.FailNow()
			}
			return connector
		}

		t.Run(testCase.dbType.String(), func(t *testing.T) {
			t.Run("Connect", func(t *testing.T) {
				// Arrange
				connector := connector

				// Act
				err := connector.Connect()

				// Assert
				assert.Nil(t, err)
			})

			t.Run("GetSchemas", func(t *testing.T) {
				// Arrange
				connector := getConnectionAndConnect(t)

				// Act
				schemas, err := connector.GetSchemas()

				// Assert
				assert.Nil(t, err)
				assert.NotEmpty(t, schemas)
			})

			t.Run("GetTables", func(t *testing.T) {
				// Arrange
				connector := getConnectionAndConnect(t)
				schema := testCase.schema

				// Act
				tables, err := connector.GetTables([]string{schema})

				// Assert
				expectedResult := []TableDetail{
					{Schema: schema, Name: "article"},
					{Schema: schema, Name: "article_detail"},
					{Schema: schema, Name: "article_comment"},
					{Schema: schema, Name: "label"},
					{Schema: schema, Name: "article_label"},
					{Schema: schema, Name: "test_1_a"},
					{Schema: schema, Name: "test_1_b"},
					{Schema: schema, Name: "test_nullable_fk"},
					{Schema: schema, Name: "test_nullable_composite_fk"},
					{Schema: schema, Name: "test_2_enum"},
					{Schema: schema, Name: "test_3_a"},
					{Schema: schema, Name: "test_4_unique_fk"},
				}
				if testCase.dbType == Postgres {
					expectedResult = append(expectedResult, []TableDetail{
						{Schema: schema, Name: "test_not_unique_constraint_name_a"},
						{Schema: schema, Name: "test_not_unique_constraint_name_b"},
						{Schema: schema, Name: "test_not_unique_constraint_name_c"},
					}...)
				}

				assert.Nil(t, err)
				assert.ElementsMatch(t, expectedResult, tables)
			})

			t.Run("GetColumns", func(t *testing.T) {
				connector := getConnectionAndConnect(t)
				subTestCases := []struct {
					tableName       string
					expectedColumns []columnTestResult
				}{
					{tableName: "article", expectedColumns: []columnTestResult{
						{Name: "id", isPrimary: true, isForeign: false, isUnique: false, isNullable: false},
						{Name: "title", isPrimary: false, isForeign: false, isUnique: false, isNullable: false},
						{Name: "subtitle", isPrimary: false, isForeign: false, isUnique: false, isNullable: true},
					}},
					{tableName: "article_detail", expectedColumns: []columnTestResult{
						{Name: "id", isPrimary: true, isForeign: true, isUnique: false, isNullable: false},
						{Name: "created_at", isPrimary: false, isForeign: false, isUnique: false, isNullable: false},
					}},
					{tableName: "article_comment", expectedColumns: []columnTestResult{
						{Name: "id", isPrimary: true, isForeign: false, isUnique: false, isNullable: false},
						{Name: "article_id", isPrimary: false, isForeign: true, isUnique: false, isNullable: false},
						{Name: "comment", isPrimary: false, isForeign: false, isUnique: false, isNullable: false},
					}},
					{tableName: "label", expectedColumns: []columnTestResult{
						{Name: "id", isPrimary: true, isForeign: false, isUnique: false, isNullable: false},
						{Name: "label", isPrimary: false, isForeign: false, isUnique: true, isNullable: false},
					}},
					{tableName: "article_label", expectedColumns: []columnTestResult{
						{Name: "article_id", isPrimary: true, isForeign: true, isUnique: false, isNullable: false},
						{Name: "label_id", isPrimary: true, isForeign: true, isUnique: false, isNullable: false},
					}},
					{tableName: "test_1_a", expectedColumns: []columnTestResult{
						{Name: "id", isPrimary: true, isForeign: false, isUnique: false, isNullable: false},
						{Name: "xid", isPrimary: true, isForeign: false, isUnique: false, isNullable: false},
					}},
					{tableName: "test_1_b", expectedColumns: []columnTestResult{
						{Name: "aid", isPrimary: true, isForeign: true, isUnique: false, isNullable: false},
						{Name: "bid", isPrimary: true, isForeign: true, isUnique: false, isNullable: false},
					}},
					{tableName: "test_nullable_fk", expectedColumns: []columnTestResult{
						{Name: "id", isPrimary: true, isForeign: false, isUnique: false, isNullable: false},
						{Name: "article_id", isPrimary: false, isForeign: true, isUnique: false, isNullable: false},
						{Name: "label_id", isPrimary: false, isForeign: true, isUnique: false, isNullable: true},
					}},
				}

				for index, subTestCase := range subTestCases {
					t.Run(fmt.Sprintf("run #%d", index), func(t *testing.T) {
						// Arrange
						tableName := TableDetail{Schema: testCase.schema, Name: subTestCase.tableName}
						var columnResult []columnTestResult

						// Act
						columns, err := connector.GetColumns(tableName)

						// Assert
						for _, column := range columns {
							columnResult = append(columnResult, columnTestResult{
								Name:       column.Name,
								isPrimary:  column.IsPrimary,
								isForeign:  column.IsForeign,
								isUnique:   column.IsUnique,
								isNullable: column.IsNullable,
							})
						}

						assert.Nil(t, err)
						assert.ElementsMatch(t, subTestCase.expectedColumns, columnResult)
					})
				}
			})

			t.Run("GetConstraints", func(t *testing.T) {
				connector := getConnectionAndConnect(t)

				t.Run("One-to-one relation", func(t *testing.T) {
					// Arrange
					tableName := TableDetail{Schema: testCase.schema, Name: "article_detail"}

					// Act
					constraintResults, err := connector.GetConstraints(tableName)

					// Assert
					assert.Nil(t, err)
					assert.Len(t, constraintResults, 1)
					if len(constraintResults) >= 1 {
						constraint := constraintResults[0]
						assert.True(t, constraint.IsPrimary)
						assert.False(t, constraint.HasMultiplePK)
					}
				})

				t.Run("Many-to-one relation #1", func(t *testing.T) {
					// Arrange
					tableName := TableDetail{Schema: testCase.schema, Name: "article_comment"}

					// Act
					constraintResults, err := connector.GetConstraints(tableName)

					// Assert
					assert.Nil(t, err)
					assert.Len(t, constraintResults, 1)
					if len(constraintResults) >= 1 {
						constraint := constraintResults[0]
						assert.False(t, constraint.IsPrimary)
						assert.False(t, constraint.HasMultiplePK)
					}
				})

				t.Run("Many-to-one relation #2", func(t *testing.T) {
					// Arrange
					pkTableName := TableDetail{Schema: testCase.schema, Name: "article"}
					fkTableName := TableDetail{Schema: testCase.schema, Name: "article_label"}

					// Act
					constraintResults, err := connector.GetConstraints(pkTableName)

					// Assert
					assert.Nil(t, err)
					var constraint *ConstraintResult
					for _, item := range constraintResults {
						if item.FkTable == fkTableName.Name {
							constraint = &item
							break
						}
					}
					assert.NotNil(t, constraint)
					if constraint != nil {
						assert.True(t, constraint.IsPrimary)
						assert.True(t, constraint.HasMultiplePK)
					}
				})

				// Multiple primary keys (https://github.com/KarnerTh/mermerd/issues/8)
				t.Run("Multiple primary keys (Issue #8)", func(t *testing.T) {
					// Arrange
					pkTableName := TableDetail{Schema: testCase.schema, Name: "test_1_b"}

					// Act
					constraintResults, err := connector.GetConstraints(pkTableName)

					// Assert
					assert.Nil(t, err)
					assert.NotNil(t, constraintResults)
					assert.Len(t, constraintResults, 2)
					if len(constraintResults) >= 2 {
						assert.True(t, constraintResults[0].IsPrimary)
						assert.True(t, constraintResults[0].HasMultiplePK)
						assert.Equal(t, constraintResults[0].ColumnName, "aid")
						assert.True(t, constraintResults[1].IsPrimary)
						assert.True(t, constraintResults[1].HasMultiplePK)
						assert.Equal(t, constraintResults[1].ColumnName, "bid")
					}
				})

				t.Run("Nullable foreign keys", func(t *testing.T) {
					subTestCases := []struct {
						tableName string
						expected  map[string]bool
					}{
						{"article_comment", map[string]bool{"article_id": false}},
						{"test_nullable_fk", map[string]bool{"article_id": false, "label_id": true}},
						// one nullable column makes the whole foreign key nullable
						{"test_nullable_composite_fk", map[string]bool{"id": true, "parent_xid": true}},
					}

					for _, subTestCase := range subTestCases {
						t.Run(subTestCase.tableName, func(t *testing.T) {
							// Arrange
							tableName := TableDetail{Schema: testCase.schema, Name: subTestCase.tableName}

							// Act
							constraintResults, err := connector.GetConstraints(tableName)

							// Assert
							assert.Nil(t, err)
							assert.Len(t, constraintResults, len(subTestCase.expected))
							result := map[string]bool{}
							for _, constraint := range constraintResults {
								result[constraint.ColumnName] = constraint.IsNullable
							}
							assert.Equal(t, subTestCase.expected, result)
						})
					}
				})

				t.Run("Unique foreign keys", func(t *testing.T) {
					// the result must not depend on the side of the relation that is requested
					for _, requestedTable := range []string{"test_4_unique_fk", "article"} {
						t.Run(requestedTable, func(t *testing.T) {
							// Arrange
							tableName := TableDetail{Schema: testCase.schema, Name: requestedTable}

							// Act
							constraintResults, err := connector.GetConstraints(tableName)

							// Assert
							assert.Nil(t, err)
							count := 0
							isUnique := make(map[string]bool)
							for _, constraint := range constraintResults {
								if constraint.FkTable == "test_4_unique_fk" {
									count++
									isUnique[constraint.ColumnName] = constraint.IsUnique
								}
							}
							assert.Equal(t, 8, count)
							assert.Equal(t, map[string]bool{
								"constraint_id": true,
								"index_id":      true,
								"first_id":      false,
								"second_id":     false,
								"plain_id":      false,
								"partial_id":    false,
								// the condition of a partial index is not evaluated for sqlite
								"not_null_id": testCase.dbType != Sqlite3,
								"include_id":  true,
							}, isUnique)
						})
					}
				})
			})

			t.Run("Multiple schemas (Issue #23)", func(t *testing.T) {
				if testCase.dbType == Sqlite3 {
					t.Skip("Sqlite does not support multiple schemas")
				}

				connector := getConnectionAndConnect(t)

				t.Run("GetTables", func(t *testing.T) {
					// Arrange
					secondSchema := "other_db"
					schemas := []string{testCase.schema, secondSchema}

					// Act
					tables, err := connector.GetTables(schemas)

					// Assert
					expectedResult := []TableDetail{
						{Schema: testCase.schema, Name: "article"},
						{Schema: testCase.schema, Name: "article_detail"},
						{Schema: testCase.schema, Name: "article_comment"},
						{Schema: testCase.schema, Name: "label"},
						{Schema: testCase.schema, Name: "article_label"},
						{Schema: testCase.schema, Name: "test_1_a"},
						{Schema: testCase.schema, Name: "test_1_b"},
						{Schema: testCase.schema, Name: "test_nullable_fk"},
						{Schema: testCase.schema, Name: "test_nullable_composite_fk"},
						{Schema: testCase.schema, Name: "test_2_enum"},
						{Schema: testCase.schema, Name: "test_3_a"},
						{Schema: testCase.schema, Name: "test_4_unique_fk"},
						{Schema: secondSchema, Name: "test_3_b"},
						{Schema: secondSchema, Name: "test_3_c"},
					}

					if testCase.dbType == Postgres {
						expectedResult = append(expectedResult, []TableDetail{
							{Schema: testCase.schema, Name: "test_not_unique_constraint_name_a"},
							{Schema: testCase.schema, Name: "test_not_unique_constraint_name_b"},
							{Schema: testCase.schema, Name: "test_not_unique_constraint_name_c"},
						}...)
					}

					assert.Nil(t, err)
					assert.ElementsMatch(t, expectedResult, tables)
				})

				t.Run("Get Cross-Schema-Constraints", func(t *testing.T) {
					// Arrange
					tableName := TableDetail{Schema: "other_db", Name: "test_3_b"}

					// Act
					constraintResults, err := connector.GetConstraints(tableName)

					// Assert
					assert.Nil(t, err)
					assert.Len(t, constraintResults, 1)

					if len(constraintResults) >= 1 {
						assert.False(t, constraintResults[0].IsPrimary)
						assert.False(t, constraintResults[0].HasMultiplePK)
						assert.Equal(t, constraintResults[0].ColumnName, "aid")
						assert.Equal(t, constraintResults[0].FkTable, "test_3_b")
						assert.Equal(t, constraintResults[0].PkTable, "test_3_a")
					}
				})

				t.Run("Get schema from FK and PK table", func(t *testing.T) {
					// Arrange
					tableName := TableDetail{Schema: "other_db", Name: "test_3_b"}

					// Act
					constraintResults, err := connector.GetConstraints(tableName)

					// Assert
					assert.Nil(t, err)
					assert.Len(t, constraintResults, 1)
					if len(constraintResults) >= 1 {
						assert.Equal(t, constraintResults[0].FkTable, "test_3_b")
						assert.Equal(t, constraintResults[0].FkSchema, "other_db")
						assert.Equal(t, constraintResults[0].PkTable, "test_3_a")
						assert.Equal(t, constraintResults[0].PkSchema, testCase.schema)
					}
				})
			})

			t.Run("Same constraint name in multiple schemas", func(t *testing.T) {
				if testCase.dbType == Sqlite3 {
					t.Skip("Sqlite3 does not support multiple schemas")
				}

				connector := getConnectionAndConnect(t)

				for schema, expected := range map[string]struct{ isNullable, isUnique bool }{
					"tenant_1": {isNullable: true, isUnique: false},
					"tenant_2": {isNullable: false, isUnique: true},
				} {
					t.Run(schema, func(t *testing.T) {
						// Act
						constraintResults, err := connector.GetConstraints(TableDetail{Schema: schema, Name: "comments"})

						// Assert
						assert.Nil(t, err)
						assert.Len(t, constraintResults, 1)
						if len(constraintResults) >= 1 {
							assert.Equal(t, schema, constraintResults[0].FkSchema)
							assert.Equal(t, schema, constraintResults[0].PkSchema)
							assert.False(t, constraintResults[0].HasMultiplePK)
							assert.Equal(t, expected.isNullable, constraintResults[0].IsNullable)
							assert.Equal(t, expected.isUnique, constraintResults[0].IsUnique)
						}
					})
				}
			})

			t.Run("Unique key and foreign key with the same name", func(t *testing.T) {
				if testCase.dbType != MySql {
					t.Skip("Test specific to MySQL")
				}

				// Arrange
				connector := getConnectionAndConnect(t)

				// Act
				constraintResults, err := connector.GetConstraints(TableDetail{Schema: "tenant_1", Name: "profiles"})

				// Assert
				assert.Nil(t, err)
				assert.Equal(t, []ConstraintResult{{
					FkTable:        "profiles",
					FkSchema:       "tenant_1",
					PkTable:        "users",
					PkSchema:       "tenant_1",
					ConstraintName: "profiles_user",
					ColumnName:     "user_id",
					IsNullable:     true,
					IsUnique:       true,
				}}, constraintResults)
			})

			t.Run("Cross-schema constraints with duplicate constraint names", func(t *testing.T) {
				if testCase.dbType != Postgres {
					t.Skip("Test specific to Postgres")
				}

				connector := getConnectionAndConnect(t)

				t.Run("GetConstraints cross-schema FK", func(t *testing.T) {
					// Arrange
					tableName := TableDetail{Schema: "tenant_2", Name: "posts"} // Act

					t.Run("GetColumns with duplicate table names", func(t *testing.T) {
						// Arrange - both tenant_1 and tenant_2 have a 'users' table with 'id' column
						tableName := TableDetail{Schema: "tenant_1", Name: "users"}

						// Act
						columns, err := connector.GetColumns(tableName)

						// Assert
						assert.Nil(t, err, "GetColumns should not fail with duplicate table names across schemas")
						assert.NotEmpty(t, columns)

						// Verify we got the columns for tenant_1.users, not duplicates from tenant_2.users
						if len(columns) > 0 {
							assert.Equal(t, "id", columns[0].Name)
							assert.True(t, columns[0].IsPrimary)
						}
					})

					constraintResults, err := connector.GetConstraints(tableName)

					// Assert
					assert.Nil(t, err)
					assert.NotEmpty(t, constraintResults)

					// Find all FK constraints
					var fkConstraints []ConstraintResult
					for i := range constraintResults {
						if !constraintResults[i].IsPrimary {
							fkConstraints = append(fkConstraints, constraintResults[i])
						}
					}

					assert.Len(t, fkConstraints, 1, "Should have exactly ONE FK constraint, not duplicates")

					if len(fkConstraints) > 0 {
						fk := fkConstraints[0]
						assert.Equal(t, "posts", fk.FkTable)
						assert.Equal(t, "tenant_2", fk.FkSchema)
						assert.Equal(t, "users", fk.PkTable)
						assert.Equal(t, "tenant_1", fk.PkSchema)
						assert.Equal(t, "author_id", fk.ColumnName)
					}
				})
			})
		})
	}
}

func TestMsSqlContainedDatabase(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// Arrange
	connectionString := strings.Replace(testConnectionMsSql.connectionString, "database=mermerd_test", "database=mermerd_contained_test", 1)
	connector, err := NewConnectorFactory().NewConnector(connectionString)
	require.NoError(t, err)
	require.NoError(t, connector.Connect())
	defer connector.Close()

	// Act
	constraintResults, err := connector.GetConstraints(TableDetail{Schema: testConnectionMsSql.schema, Name: "test_contained_b"})

	// Assert
	assert.Nil(t, err)
	assert.Len(t, constraintResults, 3)
	isUnique := make(map[string]bool)
	for _, constraint := range constraintResults {
		isUnique[constraint.ColumnName] = constraint.IsUnique
	}
	assert.Equal(t, map[string]bool{"unique_id": true, "not_null_id": true, "partial_id": false}, isUnique)
}
