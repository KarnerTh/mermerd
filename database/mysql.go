package database

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

type mySqlConnector baseConnector

func (c *mySqlConnector) GetDbType() DbType {
	return c.dbType
}

func (c *mySqlConnector) Connect() error {
	db, err := sql.Open(c.dbType.String(), c.connectionString)
	if err != nil {
		return err
	}

	if err := db.Ping(); err != nil {
		return err
	}

	c.db = db
	return nil
}

func (c *mySqlConnector) Close() {
	err := c.db.Close()
	if err != nil {
		fmt.Println("could not close database connection", err)
	}
}

func (c *mySqlConnector) GetSchemas() ([]string, error) {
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

func (c *mySqlConnector) GetTables(schemaNames []string) ([]TableDetail, error) {
	args := make([]any, len(schemaNames))
	for i, schemaName := range schemaNames {
		args[i] = schemaName
	}
	rows, err := c.db.Query(`
		select table_schema, table_name
		from information_schema.tables
		where table_type = 'BASE TABLE'
		  and table_schema in (?`+strings.Repeat(",?", len(schemaNames)-1)+`)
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

func (c *mySqlConnector) GetColumns(tableName TableDetail) ([]ColumnResult, error) {
	rows, err := c.db.Query(`
		select c.column_name,
			   c.data_type,
			   (select count(*) > 0
				from information_schema.KEY_COLUMN_USAGE
				where table_name = c.table_name
				  and column_name = c.column_name
				  and constraint_name = 'PRIMARY')        as is_primary,
			   (select count(*) > 0
				from information_schema.key_column_usage cu
						 left join information_schema.table_constraints tc on tc.constraint_name = cu.constraint_name
				where cu.column_name = c.column_name
				  and cu.table_name = c.table_name
				  and tc.constraint_type = 'FOREIGN KEY') as is_foreign,
				(select count(*) > 0
				from information_schema.key_column_usage cu
						 left join information_schema.table_constraints tc on tc.constraint_name = cu.constraint_name
				where cu.column_name = c.column_name
				  and cu.table_name = c.table_name
				  and tc.constraint_type = 'UNIQUE') as is_unique,
		    	IF(c.is_nullable = 'YES', 1, 0) as is_nullable,
        case when c.data_type = 'enum' then REPLACE(REPLACE(REPLACE(REPLACE(c.column_type, 'enum', ''), '\'', ''), '(', ''), ')', '') else '' end as enum_values,
		c.column_comment as comment
		from information_schema.columns c
		where c.table_name = ? and c.TABLE_SCHEMA = ?
		order by c.ordinal_position;
		`, tableName.Name, tableName.Schema)
	if err != nil {
		return nil, err
	}

	var columns []ColumnResult
	for rows.Next() {
		var column ColumnResult
		if err = rows.Scan(&column.Name, &column.DataType, &column.IsPrimary, &column.IsForeign, &column.IsUnique, &column.IsNullable, &column.EnumValues, &column.Comment); err != nil {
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

func (c *mySqlConnector) GetConstraints(tableName TableDetail) ([]ConstraintResult, error) {
	rows, err := c.db.Query(`
		select c.TABLE_NAME,
         kcu.TABLE_SCHEMA,
			   c.REFERENCED_TABLE_NAME,
         kcu.REFERENCED_TABLE_SCHEMA,
			   c.CONSTRAINT_NAME,
       		   kcu.COLUMN_NAME,
			   exists(
				   select 1
				   from information_schema.KEY_COLUMN_USAGE kc
				   where kc.TABLE_SCHEMA = kcu.TABLE_SCHEMA
					 and kc.TABLE_NAME = kcu.TABLE_NAME
					 and kc.COLUMN_NAME = kcu.COLUMN_NAME
					 and kc.CONSTRAINT_NAME = 'PRIMARY'
			   ) "isPrimary",
			   (
				   select COUNT(*) > 1
				   from information_schema.KEY_COLUMN_USAGE kc
				   where kc.TABLE_SCHEMA = kcu.TABLE_SCHEMA
					 and kc.TABLE_NAME = kcu.TABLE_NAME
					 and kc.CONSTRAINT_NAME = 'PRIMARY'
			   ) "hasMultiplePk",
			   exists(
				   select 1
				   from information_schema.KEY_COLUMN_USAGE kc
							inner join information_schema.COLUMNS col
									   on col.TABLE_SCHEMA = kc.TABLE_SCHEMA and col.TABLE_NAME = kc.TABLE_NAME and
										  col.COLUMN_NAME = kc.COLUMN_NAME
				   where kc.CONSTRAINT_NAME = kcu.CONSTRAINT_NAME
					 and kc.CONSTRAINT_SCHEMA = kcu.CONSTRAINT_SCHEMA
					 and kc.TABLE_NAME = kcu.TABLE_NAME
					 and col.IS_NULLABLE = 'YES'
			   ) "isNullable",
			   exists(
				   select 1
				   from information_schema.STATISTICS s
				   where s.TABLE_SCHEMA = kcu.TABLE_SCHEMA
					 and s.TABLE_NAME = kcu.TABLE_NAME
					 and s.COLUMN_NAME = kcu.COLUMN_NAME
					 and s.NON_UNIQUE = 0
					 and s.INDEX_NAME <> 'PRIMARY'
					 and not exists(
						 select 1
						 from information_schema.STATISTICS other
						 where other.TABLE_SCHEMA = s.TABLE_SCHEMA
						   and other.TABLE_NAME = s.TABLE_NAME
						   and other.INDEX_NAME = s.INDEX_NAME
						   and other.SEQ_IN_INDEX <> s.SEQ_IN_INDEX
					 )
			   ) "isUnique"
		from information_schema.REFERENTIAL_CONSTRAINTS c
    		inner join information_schema.KEY_COLUMN_USAGE kcu on c.CONSTRAINT_NAME = kcu.CONSTRAINT_NAME
				and c.CONSTRAINT_SCHEMA = kcu.CONSTRAINT_SCHEMA
				and c.TABLE_NAME = kcu.TABLE_NAME
				-- a unique key can have the same name as the foreign key
				and kcu.REFERENCED_TABLE_NAME is not null
		where c.CONSTRAINT_SCHEMA = ? and (c.TABLE_NAME = ? or c.REFERENCED_TABLE_NAME = ?)
		`, tableName.Schema, tableName.Name, tableName.Name)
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
