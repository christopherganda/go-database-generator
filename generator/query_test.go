package generator_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/christopherganda/go-database-generator/config"
	"github.com/christopherganda/go-database-generator/generator"
	"github.com/stretchr/testify/assert"
)

func TestQueryGenerator_Generate(t *testing.T) {
	target := filepath.Join(t.TempDir(), "query/")

	functions := []*config.Function{
		{
			Name:      "FindUserById",
			Query:     `SELECT * FROM "user" WHERE (("id" = $1)`,
			TableName: "user",
			SqlcType:  ":one",
		},
		{
			Name:      "DestroyUser",
			Query:     `DELETE FROM "user" WHERE ("id" = $1)`,
			TableName: "user",
			SqlcType:  ":exec",
		},
		{
			Name:      "FindProductsByProductNo",
			Query:     `SELECT * FROM "products" WHERE ("product_no" = $1)`,
			TableName: "products",
			SqlcType:  ":one",
		},
		{
			Name:      "DestroyProducts",
			Query:     `DELETE FROM "products" WHERE ("product_no" = $1)`,
			TableName: "products",
			SqlcType:  ":exec",
		},
	}
	gen := generator.NewQueryGenerator(target, "public")
	err := gen.Generate(functions)
	assert.Nil(t, err)

	result, err := os.ReadFile(filepath.Join(target, "user.sql"))
	assert.Nil(t, err)
	expectedResult, err := os.ReadFile("./sample/queries/user.sql")
	assert.Nil(t, err)
	assert.Equal(t, string(expectedResult), string(result))

	result, err = os.ReadFile(filepath.Join(target, "products.sql"))
	assert.Nil(t, err)
	expectedResult, err = os.ReadFile("./sample/queries/products.sql")
	assert.Nil(t, err)
	assert.Equal(t, string(expectedResult), string(result))

	functions = []*config.Function{
		{
			Name:      "FindProductsByProductNo2",
			Query:     `SELECT * FROM "products" WHERE ("product_no2" = $1)`,
			TableName: "products",
			SqlcType:  ":one",
		},
	}
	gen = generator.NewQueryGenerator(target, "public")
	err = gen.Generate(functions)
	assert.Nil(t, err)
	result, err = os.ReadFile(filepath.Join(target, "products.sql"))
	assert.Nil(t, err)
	expectedResult, err = os.ReadFile("./sample/queries/products2.sql")
	assert.Nil(t, err)
	assert.Equal(t, string(expectedResult), string(result))
}
