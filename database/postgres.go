package database

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type postgresConnector baseConnector

func (c *postgresConnector) GetDbType() DbType {
	return c.dbType
}

func (c *postgresConnector) Connect() error {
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

func (c *postgresConnector) Close() {
	err := c.db.Close()
	if err != nil {
		fmt.Println("could not close database connection", err)
	}
}

func (c *postgresConnector) GetSchemas() ([]string, error) {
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

func (c *postgresConnector) GetTables(schemaNames []string) ([]TableDetail, error) {
	schemaSearch := "{" + strings.Join(schemaNames, ",") + "}"
	rows, err := c.db.Query(`
		select table_schema, table_name
		from information_schema.tables
		where table_type = 'BASE TABLE'
    and table_schema = ANY($1::varchar[])
		`, schemaSearch)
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

func (c *postgresConnector) GetColumns(tableName TableDetail) ([]ColumnResult, error) {
	rows, err := c.db.Query(`
        select c.column_name,
               (case
                    when c.data_type = 'USER-DEFINED'
                        then c.udt_name
                    else c.data_type
                   end)                                                        as data_type,
               (select count(*) > 0
                from information_schema.key_column_usage cu
                         left join information_schema.table_constraints tc on tc.constraint_name = cu.constraint_name
                           and tc.constraint_schema = cu.constraint_schema
                where cu.column_name = c.column_name
                  and cu.table_name = c.table_name
                  and cu.table_schema = $2
                  and tc.constraint_type = 'PRIMARY KEY')                      as is_primary,
               (select count(*) > 0
                from information_schema.key_column_usage cu
                         left join information_schema.table_constraints tc on tc.constraint_name = cu.constraint_name
                           and tc.constraint_schema = cu.constraint_schema
                where cu.column_name = c.column_name
                  and cu.table_name = c.table_name
                  and cu.table_schema = $2
                  and tc.constraint_type = 'FOREIGN KEY')                      as is_foreign,
				(select count(*) > 0
				from information_schema.key_column_usage cu
						 left join information_schema.table_constraints tc on tc.constraint_name = cu.constraint_name
						   and tc.constraint_schema = cu.constraint_schema
				where cu.column_name = c.column_name
				  and cu.table_name = c.table_name
				  and cu.table_schema = $2
				  and tc.constraint_type = 'UNIQUE')                           as is_unique,
               bool_or(c.is_nullable = 'YES')                                  as is_not_null,
               coalesce(string_agg(enumlabel, ',' order by enumsortorder), '') as enum_values,
               coalesce(pd.description, '')                   				   as comment
        from information_schema.columns c
                 left join pg_type typ on c.udt_name = typ.typname
                 left join pg_enum enu on typ.oid = enu.enumtypid
                 left join pg_class cls on c.table_name = cls.relname
				 left join pg_namespace ns on cls.relnamespace = ns.oid
				 left join pg_description pd on cls.oid = pd.objoid and c.ordinal_position = pd.objsubid
        where c.table_name = $1  and c.table_schema = $2
        group by c.column_name,
                 c.table_name,
                 c.data_type,
                 c.udt_name,
                 c.ordinal_position,
         		 pd.description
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

func (c *postgresConnector) GetConstraints(tableName TableDetail) ([]ConstraintResult, error) {
	rows, err := c.db.Query(`
	select fk.table_name,
       fk.table_schema,
		   pk.table_name,
       pk.table_schema,
		   c.constraint_name,
		   kcu.column_name,
		   coalesce(
				   (select tc.constraint_type is not null "isPrimary"
					from information_schema.key_column_usage kc
							 inner join information_schema.key_column_usage kc2
										ON kc2.column_name = kc.column_name and kc2.table_name = kc.table_name
										   and kc2.table_schema = kc.table_schema
							 inner join information_schema.table_constraints tc
										on kc2.constraint_name = tc.constraint_name
										   and kc2.constraint_schema = tc.constraint_schema
										   and tc.constraint_type = 'PRIMARY KEY'
					where kc.constraint_name = c.constraint_name
					  and kc.column_name = kcu.column_name
            and kc.table_name = fk.table_name
            and kc.table_schema = fk.table_schema)
			   , false) "isPrimary",
		   (select COUNT(*) > 1 "hasMultiplePk"
			from information_schema.table_constraints tc
					 -- one constraint can have multiple columns
					 inner join information_schema.key_column_usage kc
								on kc.constraint_name = tc.constraint_name
								   and kc.constraint_schema = tc.constraint_schema
			where tc.table_name = fk.table_name
			  and tc.table_schema = fk.table_schema
			  and tc.constraint_type = 'PRIMARY KEY'),
		   exists(select 1
			from information_schema.key_column_usage kc
					 inner join information_schema.columns col
								on col.table_schema = kc.table_schema
								   and col.table_name = kc.table_name
								   and col.column_name = kc.column_name
			where kc.constraint_name = c.constraint_name
			  and kc.constraint_schema = c.constraint_schema
			  and kc.table_name = fk.table_name
			  and col.is_nullable = 'YES') "isNullable",
		   exists(select 1
				  from pg_index i
						   inner join pg_class cls on cls.oid = i.indrelid
						   inner join pg_namespace ns on ns.oid = cls.relnamespace
						   inner join pg_attribute a on a.attrelid = i.indrelid and a.attnum = i.indkey[0]
				  where cls.relname = fk.table_name
					and ns.nspname = fk.table_schema
					and a.attname = kcu.column_name
					-- indnkeyatts excludes the columns of an "include" clause, but does not exist before postgres 11
					and coalesce((to_jsonb(i) ->> 'indnkeyatts')::int, i.indnatts) = 1
					and i.indisunique
					and i.indisvalid
					and not i.indisprimary
					-- rows without a reference are irrelevant, so "where <column> is not null" is still unique
					and (i.indpred is null
						or pg_get_expr(i.indpred, i.indrelid) = format('(%I IS NOT NULL)', a.attname))) "isUnique"
	from information_schema.referential_constraints c
			 inner join information_schema.table_constraints fk on c.constraint_name = fk.constraint_name
			   and c.constraint_schema = fk.constraint_schema
			 inner join information_schema.table_constraints pk on c.unique_constraint_name = pk.constraint_name
			   and c.unique_constraint_schema = pk.constraint_schema
			 inner join information_schema.key_column_usage kcu on c.constraint_name = kcu.constraint_name
			   and c.constraint_schema = kcu.constraint_schema
			   and fk.table_name = kcu.table_name
	where c.constraint_schema = $1 and (fk.table_name = $2 or pk.table_name = $2);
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
