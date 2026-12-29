package diagram

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/KarnerTh/mermerd/config"
	"github.com/KarnerTh/mermerd/database"
	"github.com/KarnerTh/mermerd/mocks"
)

func TestCreate(t *testing.T) {
	getConfigMock := func(showAllConstraints bool) *mocks.MermerdConfig {
		configMock := mocks.MermerdConfig{}
		configMock.On("EncloseWithMermaidBackticks").Return(false)
		configMock.On("OmitAttributeKeys").Return(false)
		configMock.On("OmitConstraintLabels").Return(false)
		configMock.On("RelationshipLabels").Return([]config.RelationshipLabel{})
		configMock.On("ShowAllConstraints").Return(showAllConstraints)
		configMock.On("ShowDescriptions").Return([]string{})
		configMock.On("ShowSchemaPrefix").Return(false)
		return &configMock
	}

	userTable := database.TableDetail{Schema: "public", Name: "user"}
	articleTable := database.TableDetail{Schema: "public", Name: "article"}

	t.Run("Relation depends on the nullability and uniqueness of the foreign key", func(t *testing.T) {
		// Arrange
		result := &database.Result{Tables: []database.TableResult{
			{
				Table: articleTable,
				Constraints: database.ConstraintResultList{
					{FkSchema: "public", FkTable: "article", PkSchema: "public", PkTable: "user", ColumnName: "author_id"},
					{FkSchema: "public", FkTable: "article", PkSchema: "public", PkTable: "user", ColumnName: "reviewer_id", IsNullable: true},
					{FkSchema: "public", FkTable: "article", PkSchema: "public", PkTable: "article", ColumnName: "parent_id", IsNullable: true},
					{FkSchema: "public", FkTable: "article", PkSchema: "public", PkTable: "user", ColumnName: "draft_id", IsUnique: true},
					{FkSchema: "public", FkTable: "article", PkSchema: "public", PkTable: "user", ColumnName: "teaser_id", IsNullable: true, IsUnique: true},
				},
			},
			{Table: userTable},
		}}
		var output bytes.Buffer

		// Act
		err := NewDiagram(getConfigMock(false)).Create(&output, result)

		// Assert
		assert.Nil(t, err)
		assert.Contains(t, output.String(), `article }o--|| user : "author_id"`)
		assert.Contains(t, output.String(), `article }o--o| user : "reviewer_id"`)
		assert.Contains(t, output.String(), `article }o--o| article : "parent_id"`)
		assert.Contains(t, output.String(), `article |o--|| user : "draft_id"`)
		assert.Contains(t, output.String(), `article |o--o| user : "teaser_id"`)
	})

	t.Run("Nullable foreign key of a table that is not selected", func(t *testing.T) {
		// Arrange
		result := &database.Result{Tables: []database.TableResult{
			{
				Table: userTable,
				Constraints: database.ConstraintResultList{
					{FkSchema: "public", FkTable: "article", PkSchema: "public", PkTable: "user", ColumnName: "reviewer_id", IsNullable: true},
				},
			},
		}}
		var output bytes.Buffer

		// Act
		err := NewDiagram(getConfigMock(true)).Create(&output, result)

		// Assert
		assert.Nil(t, err)
		assert.Contains(t, output.String(), `article }o--o| user : "reviewer_id"`)
	})
}
