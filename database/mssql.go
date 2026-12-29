package database

import (
	"database/sql"
	"fmt"
	"net/url"
	"strings"

	// regular mssql driver
	_ "github.com/microsoft/go-mssqldb"
	// azuread driver provides azuresql driver name which integrates with azidentity
	"github.com/microsoft/go-mssqldb/azuread"
)

// chooseMSSQLDriver picks the driver name given a connection string and default driver.
// It prefers the azuresql driver when the connection string indicates AAD usage (azuresql scheme or fedauth parameter).
func chooseMSSQLDriver(connStr string, defaultDriver string) string {
	// prefer azuresql when scheme is azuresql
	if u, err := url.Parse(connStr); err == nil {
			if strings.EqualFold(u.Scheme, azuread.DriverName) {
				return azuread.DriverName
			}
	}

	// prefer azuresql when fedauth parameter present
	if strings.Contains(strings.ToLower(connStr), "fedauth=") {
		return azuread.DriverName
	}

	return defaultDriver
}

type mssqlConnector baseConnector

func (c *mssqlConnector) GetDbType() DbType {
	return c.dbType
}

func (c *mssqlConnector) Connect() error {
	driverName := chooseMSSQLDriver(c.connectionString, c.dbType.String())
	db, err := sql.Open(driverName, c.connectionString)
	if err != nil {
		return err
	}

	if err := db.Ping(); err != nil {
		return err
	}

	c.db = db
	return nil
}

func (c *mssqlConnector) Close() {
	err := c.db.Close()
	if err != nil {
		fmt.Println("could not close database connection", err)
	}
}

func (c *mssqlConnector) GetSchemas() ([]string, error) {
	rows, err := c.db.Query("select schema_name from information_schema.schemata")
	if err != nil {
		return nil, err
	}

	var schemas []string
	for rows.Next() {
		var schema string
		if err = rows.Scan(&schema); err != nil {
			return nil, err
		}

		schemas = append(schemas, schema)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return schemas, nil
}

func (c *mssqlConnector) GetTables(schemaNames []string) ([]TableDetail, error) {
	args := make([]any, len(schemaNames))
	searchPlaceholder := make([]string, len(schemaNames))
	for i, schemaName := range schemaNames {
		args[i] = schemaName
		searchPlaceholder[i] = fmt.Sprintf("@p%d", i+1)
	}
	rows, err := c.db.Query(`
		select table_schema, table_name
		from information_schema.tables
		where table_type = 'BASE TABLE'
		  and table_schema in(`+strings.Join(searchPlaceholder, ",")+`) 
		`, args...)
	if err != nil {
		return nil, err
	}

	var tables []TableDetail
	for rows.Next() {
		var table TableDetail
		if err = rows.Scan(&table.Schema, &table.Name); err != nil {
			return nil, err
		}

		table.Name = SanitizeValue(table.Name)

		tables = append(tables, table)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tables, nil
}

func (c *mssqlConnector) GetColumns(tableName TableDetail) ([]ColumnResult, error) {
	rows, err := c.db.Query(`
		select c.column_name,
			   c.data_type,
			   (select IIF(count(*) > 0, 1, 0)
				from information_schema.key_column_usage cu
						 left join information_schema.table_constraints tc on tc.constraint_name = cu.constraint_name
				where cu.column_name = c.column_name
				  and cu.table_name = c.table_name
				  and tc.constraint_type = 'PRIMARY KEY') as is_primary,
			   (select IIF(count(*) > 0, 1, 0)
				from information_schema.key_column_usage cu
						 left join information_schema.table_constraints tc on tc.constraint_name = cu.constraint_name
				where cu.column_name = c.column_name
				  and cu.table_name = c.table_name
				  and tc.constraint_type = 'FOREIGN KEY') as is_foreign,
			   (select IIF(count(*) > 0, 1, 0)
				from information_schema.key_column_usage cu
						 left join information_schema.table_constraints tc on tc.constraint_name = cu.constraint_name
				where cu.column_name = c.column_name
				  and cu.table_name = c.table_name
				  and tc.constraint_type = 'UNIQUE') as is_unique,
		    	case when c.is_nullable = 'YES' then 1 else 0 end as is_nullable,
			   (select ISNULL(ep.value, '') from sys.tables t
			      inner join sys.columns col on col.object_id = t.object_id and col.name = c.column_name
				  left join sys.extended_properties ep on ep.major_id = t.object_id and ep.minor_id = col.column_id
				  where t.name = c.table_name and SCHEMA_NAME(t.schema_id) = c.TABLE_SCHEMA) as comment
		from information_schema.columns c
		where c.table_name = @p1 and c.TABLE_SCHEMA = @p2
		order by c.ordinal_position;
		`, tableName.Name, tableName.Schema)
	if err != nil {
		return nil, err
	}

	var columns []ColumnResult
	for rows.Next() {
		var column ColumnResult
		if err = rows.Scan(&column.Name, &column.DataType, &column.IsPrimary, &column.IsForeign, &column.IsUnique, &column.IsNullable, &column.Comment); err != nil {
			return nil, err
		}

		column.Name = SanitizeValue(column.Name)
		column.DataType = SanitizeValue(column.DataType)

		columns = append(columns, column)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return columns, nil
}

func (c *mssqlConnector) GetConstraints(tableName TableDetail) ([]ConstraintResult, error) {
	rows, err := c.db.Query(`
select fk.table_name,
       fk.table_schema,
       pk.table_name,
       pk.table_schema,
       c.constraint_name,
       kcu.column_name,
       coalesce(
               (select IIF(tc.constraint_type is not null, 'true', 'false')
                from information_schema.key_column_usage kc
                         inner join information_schema.key_column_usage kc2
                                    ON kc2.column_name = kc.column_name and kc2.table_name = kc.table_name and
                                       kc2.table_schema = kc.table_schema
                         inner join information_schema.table_constraints tc
                                    on kc2.constraint_name = tc.constraint_name and
                                       kc2.constraint_schema = tc.constraint_schema and
                                       tc.constraint_type = 'PRIMARY KEY'
                where kc.constraint_name = c.constraint_name
                  and kc.constraint_schema = c.constraint_schema
                  and kc.column_name = kcu.column_name), 'false') "isPrimary",
       (select IIF(COUNT(*) > 1, 'true', 'false')
        from information_schema.table_constraints tc
                 -- one constraint can have multiple columns
                 inner join information_schema.key_column_usage kc
                            on kc.constraint_name = tc.constraint_name and
                               kc.constraint_schema = tc.constraint_schema
        where tc.table_name = fk.table_name
          and tc.table_schema = fk.table_schema
          and tc.constraint_type = 'PRIMARY KEY') "hasMultiplePk",
       IIF(exists(select 1
                  from information_schema.key_column_usage kc
                           inner join information_schema.columns col
                                      on col.table_schema = kc.table_schema and
                                         col.table_name = kc.table_name and
                                         col.column_name = kc.column_name
                  where kc.constraint_name = c.constraint_name
                    and kc.constraint_schema = c.constraint_schema
                    and col.is_nullable = 'YES'), 'true', 'false') "isNullable",
       IIF(exists(select 1
                  from sys.indexes i
                           inner join sys.index_columns ic
                                      on ic.object_id = i.object_id and ic.index_id = i.index_id and ic.key_ordinal > 0
                  where i.object_id = OBJECT_ID(QUOTENAME(fk.table_schema) + '.' + QUOTENAME(fk.table_name))
                    and i.is_unique = 1
                    and i.is_primary_key = 0
                    and i.is_disabled = 0
                    -- rows without a reference are irrelevant, so "where <column> is not null" is still unique
                    -- the collations differ in contained databases, so an explicit one is needed
                    and (i.has_filter = 0 or i.filter_definition collate catalog_default =
                                             '(' + QUOTENAME(kcu.column_name) + ' IS NOT NULL)' collate catalog_default)
                  group by i.index_id
                  having COUNT(*) = 1
                     and MAX(COL_NAME(ic.object_id, ic.column_id)) = kcu.column_name), 'true', 'false') "isUnique"
from information_schema.referential_constraints c
         inner join information_schema.table_constraints fk on c.constraint_name = fk.constraint_name
             and c.constraint_schema = fk.constraint_schema
         inner join information_schema.table_constraints pk on c.unique_constraint_name = pk.constraint_name
             and c.unique_constraint_schema = pk.constraint_schema
         inner join information_schema.key_column_usage kcu on c.constraint_name = kcu.constraint_name
             and c.constraint_schema = kcu.constraint_schema
where c.CONSTRAINT_SCHEMA = @p1 and (fk.table_name = @p2 or pk.table_name = @p2);
		`, tableName.Schema, tableName.Name)
	if err != nil {
		return nil, err
	}

	var constraints []ConstraintResult
	for rows.Next() {
		var constraint ConstraintResult
		err = rows.Scan(
			&constraint.FkTable,
			&constraint.FkSchema,
			&constraint.PkTable,
			&constraint.PkSchema,
			&constraint.ConstraintName,
			&constraint.ColumnName,
			&constraint.IsPrimary,
			&constraint.HasMultiplePK,
			&constraint.IsNullable,
			&constraint.IsUnique,
		)

		if err != nil {
			return nil, err
		}

		constraints = append(constraints, constraint)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return constraints, nil
}
