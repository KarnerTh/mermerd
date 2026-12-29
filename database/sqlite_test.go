package database

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSqliteConstraintNullability(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open(Sqlite3.String(), path)
	require.NoError(t, err)
	_, err = db.Exec(`
		create table parent (id int not null primary key);
		-- sqlite reports both columns of the primary key as nullable
		create table pk_without_not_null (a int references parent (id), b int, primary key (a, b));
		create table separate_fks (
			required_id int not null references parent (id),
			"optional id" int references parent (id)
		);
	`)
	require.NoError(t, err)
	require.NoError(t, db.Close())

	connector, err := NewConnectorFactory().NewConnector("sqlite3://" + path)
	require.NoError(t, err)
	require.NoError(t, connector.Connect())
	defer connector.Close()

	testCases := []struct {
		tableName string
		expected  map[string]bool
	}{
		{"pk_without_not_null", map[string]bool{"a": false}},
		{"separate_fks", map[string]bool{"required_id": false, "optional id": true}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.tableName, func(t *testing.T) {
			// Act
			constraints, err := connector.GetConstraints(TableDetail{Schema: "test", Name: testCase.tableName})

			// Assert
			assert.Nil(t, err)
			result := map[string]bool{}
			for _, constraint := range constraints {
				result[constraint.ColumnName] = constraint.IsNullable
			}
			assert.Equal(t, testCase.expected, result)
		})
	}
}
