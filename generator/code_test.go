package generator_test

import (
	"testing"

	"github.com/christopherganda/go-database-generator/config"
	"github.com/christopherganda/go-database-generator/generator"
	"github.com/christopherganda/go-database-generator/types/field_option"
	"github.com/christopherganda/go-database-generator/types/field_type"
	"github.com/doug-martin/goqu/v9"
	"github.com/stretchr/testify/assert"
)

func TestGenerateSelectQuery(t *testing.T) {
	dialect := goqu.Dialect("postgres")
	element := &config.Schema{
		Name: "user",
	}
	idx := goqu.Ex{"id": "1"}
	ds := dialect.From(element.Name).Where(idx)
	sql, _, _ := ds.Prepared(true).ToSQL()

	res, err := generator.NewCodeGenerator().GenerateSelectQuery(element.Name, idx)
	assert.Nil(t, err)
	assert.Equal(t, res, sql)
}

func TestGenerateInsertQuery(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name: "name",
			},
			{
				Name:    "id",
				Type:    field_type.BigSerial,
				Options: []field_option.FieldOption{field_option.PrimaryKey},
			},
			{
				Name: "created_at",
			},
			{
				Name: "updated_at",
			},
		},
	}
	tc := &config.Function{
		Name:      "CreateUser",
		Query:     `INSERT INTO "user" ("name", "created_at", "updated_at") VALUES ($1, NOW(), NOW()) RETURNING *`,
		TableName: "user",
		SqlcType:  ":one",
	}
	res := generator.NewCodeGenerator().GenerateInsertQuery(element)
	assert.Equal(t, res, tc)
}

func TestGenerateInsertQuery_NoPrimary(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name: "name",
			},
			{
				Name: "email",
			},
			{
				Name: "created_at",
			},
			{
				Name: "updated_at",
			},
		},
	}
	tc := &config.Function{
		Name:      "CreateUser",
		Query:     `INSERT INTO "user" ("name", "email", "created_at", "updated_at") VALUES ($1, $2, NOW(), NOW()) RETURNING *`,
		TableName: "user",
		SqlcType:  ":one",
	}
	res := generator.NewCodeGenerator().GenerateInsertQuery(element)
	assert.Equal(t, tc, res)
}

func TestGenerateInsertQuery_NonNumberPK(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name: "name",
			}, {
				Name:    "username",
				Type:    field_type.Varchar,
				Options: []field_option.FieldOption{field_option.PrimaryKey},
			},
		},
	}
	tc := &config.Function{
		Name:      "CreateUser",
		Query:     `INSERT INTO "user" ("name", "username") VALUES ($1, $2) RETURNING *`,
		TableName: "user",
		SqlcType:  ":one",
	}
	res := generator.NewCodeGenerator().GenerateInsertQuery(element)
	assert.Equal(t, res, tc)
}

func TestGenerateUpdateQuery(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name:    "id",
				Options: []field_option.FieldOption{field_option.PrimaryKey},
			},
			{
				Name: "name",
			},
			{
				Name:     "identity_col",
				Identity: "ALWAYS",
			},
			{
				Name:      "generated_col",
				Generator: "(id+1)",
			},
			{
				Name: "created_at",
			},
			{
				Name: "updated_at",
			},
			{
				Name: "deleted_at",
			},
		},
	}
	tc := &config.Function{
		Name:      "UpdateUser",
		Query:     `UPDATE "user" SET "name"=$1,"updated_at"=NOW() WHERE (("id" = $2) AND ("deleted_at" IS NULL)) RETURNING *`,
		TableName: "user",
		SqlcType:  ":one",
	}
	res := generator.NewCodeGenerator().GenerateUpdateQuery(element)
	assert.Equal(t, res, tc)
}

func TestGenerateUpdateQuery_NoPrimary(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name: "name",
			},
			{
				Name: "country",
			},
			{
				Name: "created_at",
			},
		},
		SoftDelete: false,
	}
	res := generator.NewCodeGenerator().GenerateUpdateQuery(element)
	assert.Nil(t, res)
}

func TestGenerateDestroyQuery(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name:    "id",
				Options: []field_option.FieldOption{field_option.PrimaryKey},
			},
			{
				Name: "name",
			},
		},
	}
	tc := &config.Function{
		Name:      "DestroyUser",
		Query:     "DELETE FROM \"user\" WHERE (\"id\" = $1)",
		TableName: "user",
		SqlcType:  ":exec",
	}
	res, err := generator.NewCodeGenerator().GenerateDestroyQuery(element)
	assert.Nil(t, err)
	assert.Equal(t, res, tc)
}

func TestGenerateDestroyQuery_NoPrimary(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name: "name",
			},
		},
	}
	res, err := generator.NewCodeGenerator().GenerateDestroyQuery(element)
	assert.Nil(t, err)
	assert.Nil(t, res)
}

func TestGenerateDeleteQuery(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name:    "id",
				Options: []field_option.FieldOption{field_option.PrimaryKey},
			},
			{
				Name: "name",
			},
			{
				Name: "deleted_at",
			},
		},
	}
	tc := &config.Function{
		Name:      "DeleteUser",
		Query:     "UPDATE \"user\" SET \"deleted_at\"=NOW() WHERE ((\"id\" = $1) AND (\"deleted_at\" IS NULL))",
		TableName: "user",
		SqlcType:  ":exec",
	}
	res := generator.NewCodeGenerator().GenerateDeleteQuery(element)
	assert.Equal(t, res, tc)
}

func TestGenerateDeleteQuery_NoPrimary(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name: "name",
			},
			{
				Name: "deleted_at",
			},
		},
	}
	res := generator.NewCodeGenerator().GenerateDeleteQuery(element)
	assert.Nil(t, res)
}

func TestGenerateDeleteQuery_ReturnNil(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name:    "id",
				Options: []field_option.FieldOption{field_option.PrimaryKey},
			},
			{
				Name: "name",
			},
		},
	}
	res := generator.NewCodeGenerator().GenerateDeleteQuery(element)
	assert.Nil(t, res)
}

func TestGenerateSelectQueryByIndexes(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name:    "id",
				Options: []field_option.FieldOption{field_option.PrimaryKey},
			},
			{
				Name: "name",
			},
			{
				Name: "email",
			},
			{
				Name: "deleted_at",
			},
		},
		Index: []*config.Index{
			{
				Name: "idx_name_and_email",
				Fields: []*config.IndexField{
					{
						Column: "name",
						Order:  "ASC",
					},
					{
						Column: "email",
						Order:  "ASC",
					},
					{
						Column: "deleted_at",
						Order:  "ASC",
					},
				},
			},
		},
	}
	tc := []*config.Function{
		{
			Name:      "FindUserById",
			Query:     `SELECT * FROM "user" WHERE (("id" = $1) AND ("deleted_at" IS NULL))`,
			TableName: "user",
			SqlcType:  ":one",
		},
		{
			Name:      "FindUserByNameAndEmail",
			Query:     `SELECT * FROM "user" WHERE ((("email" = $1) AND ("name" = $2)) AND ("deleted_at" IS NULL))`,
			TableName: "user",
			SqlcType:  ":many",
		},
	}
	res := generator.NewCodeGenerator().GenerateSelectQueryByIndexes(element)
	assert.Equal(t, tc, res)
}

func TestGenerateSelectQueryByIndexes_NoPrimary(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name: "name",
			},
		},
		Index: []*config.Index{
			{
				Name: "idx_name",
				Fields: []*config.IndexField{
					{
						Column: "name",
						Order:  "ASC",
					},
				},
			},
		},
	}
	tc := []*config.Function{
		{
			Name:      "FindUserByName",
			Query:     "SELECT * FROM \"user\" WHERE (\"name\" = $1)",
			TableName: "user",
			SqlcType:  ":many",
		},
	}
	res := generator.NewCodeGenerator().GenerateSelectQueryByIndexes(element)
	assert.Equal(t, tc, res)
}

func TestGenerateFunctionName(t *testing.T) {
	tc := "FindById"
	res := generator.GenerateFunctionName("find", "_id")
	assert.Equal(t, res, tc)
}

func TestGenerateQueries(t *testing.T) {
	element := []*config.Schema{
		{
			Name: "user",
			Fields: []*config.Field{
				{
					Name:    "id",
					Options: []field_option.FieldOption{field_option.PrimaryKey},
				},
				{
					Name: "name",
				},
				{
					Name: "email",
				},
				{
					Name: "deleted_at",
				},
			},
			Index: []*config.Index{
				{
					Name: "idx_name_and_email",
					Fields: []*config.IndexField{
						{
							Column: "name",
							Order:  "ASC",
						},
						{
							Column: "email",
							Order:  "ASC",
						},
						{
							Column: "deleted_at",
							Order:  "ASC",
						},
					},
				},
			},
			SoftDelete: true,
		},
	}
	tc := []*config.Function{
		{
			Name:      "FindUserById",
			Query:     "SELECT * FROM \"user\" WHERE ((\"id\" = $1) AND (\"deleted_at\" IS NULL))",
			TableName: "user",
			SqlcType:  ":one",
		},
		{
			Name:      "FindUserByNameAndEmail",
			Query:     "SELECT * FROM \"user\" WHERE (((\"email\" = $1) AND (\"name\" = $2)) AND (\"deleted_at\" IS NULL))",
			TableName: "user",
			SqlcType:  ":many",
		},
		{
			Name:      "CreateUser",
			Query:     "INSERT INTO \"user\" (\"name\", \"email\") VALUES ($1, $2) RETURNING *",
			TableName: "user",
			SqlcType:  ":one",
		},
		{
			Name:      "UpdateUser",
			Query:     "UPDATE \"user\" SET \"email\"=$1,\"name\"=$2 WHERE ((\"id\" = $3) AND (\"deleted_at\" IS NULL)) RETURNING *",
			TableName: "user",
			SqlcType:  ":one",
		},
		{
			Name:      "DeleteUser",
			Query:     "UPDATE \"user\" SET \"deleted_at\"=NOW() WHERE ((\"id\" = $1) AND (\"deleted_at\" IS NULL))",
			TableName: "user",
			SqlcType:  ":exec",
		},
		{
			Name:      "RestoreUser",
			Query:     "UPDATE \"user\" SET \"deleted_at\"=NULL WHERE ((\"id\" = $1) AND (\"deleted_at\" IS NOT NULL))",
			TableName: "user",
			SqlcType:  ":exec",
		},
		{
			Name:      "DestroyUser",
			Query:     "DELETE FROM \"user\" WHERE (\"id\" = $1)",
			TableName: "user",
			SqlcType:  ":exec",
		},
	}
	res := generator.NewCodeGenerator().GenerateQueries(element)
	assert.Equal(t, res, tc)
}

func TestGenerateQueries_NoPrimary(t *testing.T) {
	element := []*config.Schema{
		{
			Name: "user",
			Fields: []*config.Field{
				{
					Name: "name",
				},
				{
					Name: "email",
				},
				{
					Name: "deleted_at",
				},
			},
			Timestamps: false,
			SoftDelete: false,
			Index: []*config.Index{
				{
					Name: "idx_name_and_email",
					Fields: []*config.IndexField{
						{
							Column: "name",
							Order:  "ASC",
						},
						{
							Column: "email",
							Order:  "ASC",
						},
						{
							Column: "deleted_at",
							Order:  "ASC",
						},
					},
				},
			},
		},
	}
	tc := []*config.Function{
		{
			Name:      "FindUserByNameAndEmail",
			Query:     "SELECT * FROM \"user\" WHERE (((\"email\" = $1) AND (\"name\" = $2)) AND (\"deleted_at\" IS NULL))",
			TableName: "user",
			SqlcType:  ":many",
		},
		{
			Name:      "CreateUser",
			Query:     "INSERT INTO \"user\" (\"name\", \"email\") VALUES ($1, $2) RETURNING *",
			TableName: "user",
			SqlcType:  ":one",
		},
	}
	res := generator.NewCodeGenerator().GenerateQueries(element)
	assert.Equal(t, tc, res)
}

func TestGenerateRestoreQuery(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name:    "id",
				Options: []field_option.FieldOption{field_option.PrimaryKey},
			},
			{
				Name: "name",
			},
			{
				Name: "deleted_at",
			},
		},
	}
	tc := &config.Function{
		Name:      "RestoreUser",
		Query:     "UPDATE \"user\" SET \"deleted_at\"=NULL WHERE ((\"id\" = $1) AND (\"deleted_at\" IS NOT NULL))",
		TableName: "user",
		SqlcType:  ":exec",
	}
	res := generator.NewCodeGenerator().GenerateRestoreQuery(element)
	assert.Equal(t, res, tc)
}

func TestGenerateRestoreQuery_NoPrimary(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name: "name",
			},
			{
				Name: "deleted_at",
			},
		},
	}
	res := generator.NewCodeGenerator().GenerateRestoreQuery(element)
	assert.Nil(t, res)
}

func TestGenerateRestoreQuery_ReturnNil(t *testing.T) {
	element := &config.Schema{
		Name: "user",
		Fields: []*config.Field{
			{
				Name:    "id",
				Options: []field_option.FieldOption{field_option.PrimaryKey},
			},
			{
				Name: "name",
			},
		},
	}
	res := generator.NewCodeGenerator().GenerateRestoreQuery(element)
	assert.Nil(t, res)
}
