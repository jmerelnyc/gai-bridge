package schema_test

import (
	"os"
	"testing"

	"google.golang.org/genai"
	"maragu.dev/is"

	"maragu.dev/gai-bridge"
	"maragu.dev/gai-bridge/clients/google/internal/schema"
	"maragu.dev/gai-bridge/tools"
)

func TestConvertToolToFunction(t *testing.T) {
	t.Run("converts ReadFile tool", func(t *testing.T) {
		root, err := os.OpenRoot("../../testdata")
		is.NotError(t, err)

		tool := tools.NewReadFile(root)
		funcDecl, err := schema.ConvertToolToFunction(tool)
		is.NotError(t, err)

		is.Equal(t, "read_file", funcDecl.Name)
		is.Equal(t, "Read the contents of a given relative file path. Use this when you want to see what's inside a file. Do not use this with directory names.", funcDecl.Description)

		// Check parameters
		is.NotError(t, err)
		is.Equal(t, genai.TypeObject, funcDecl.Parameters.Type)
		is.Equal(t, 1, len(funcDecl.Parameters.Properties))

		pathProp, ok := funcDecl.Parameters.Properties["path"]
		is.True(t, ok, "expected path property")
		is.Equal(t, genai.TypeString, pathProp.Type)
		is.Equal(t, "The relative path of a file in the working directory.", pathProp.Description)
	})

	t.Run("converts ListDir tool", func(t *testing.T) {
		root, err := os.OpenRoot("../../testdata")
		is.NotError(t, err)

		tool := tools.NewListDir(root)
		funcDecl, err := schema.ConvertToolToFunction(tool)
		is.NotError(t, err)

		is.Equal(t, "list_dir", funcDecl.Name)
		is.Equal(t, "List files and directories at a given path recursively. If no path is provided, lists files and directories in the current directory.", funcDecl.Description)

		// ListDir has a path parameter
		is.Equal(t, genai.TypeObject, funcDecl.Parameters.Type)
		is.Equal(t, 1, len(funcDecl.Parameters.Properties))

		pathProp, ok := funcDecl.Parameters.Properties["path"]
		is.True(t, ok, "expected path property")
		is.Equal(t, genai.TypeString, pathProp.Type)
	})
}

func TestConvertTools(t *testing.T) {
	t.Run("converts multiple tools", func(t *testing.T) {
		root, err := os.OpenRoot("../../testdata")
		is.NotError(t, err)

		gai-bridgeTools := []gai-bridge.Tool{
			tools.NewReadFile(root),
			tools.NewListDir(root),
		}

		genaiTools, err := schema.ConvertTools(gai-bridgeTools)
		is.NotError(t, err)

		is.Equal(t, 1, len(genaiTools))
		is.Equal(t, 2, len(genaiTools[0].FunctionDeclarations))

		is.Equal(t, "read_file", genaiTools[0].FunctionDeclarations[0].Name)
		is.Equal(t, "list_dir", genaiTools[0].FunctionDeclarations[1].Name)
	})
}

func TestConvertToolSchema(t *testing.T) {
	t.Run("converts empty schema", func(t *testing.T) {
		testSchema := gai-bridge.ToolSchema{}

		genaiSchema, err := schema.ConvertToolSchema(testSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeObject, genaiSchema.Type)
		is.Equal(t, 0, len(genaiSchema.Properties))
	})

	t.Run("converts simple properties", func(t *testing.T) {
		toolSchema := gai-bridge.ToolSchema{
			Properties: map[string]*gai-bridge.Schema{
				"name": {
					Type:        gai-bridge.SchemaTypeString,
					Description: "The name",
				},
				"age": {
					Type:        gai-bridge.SchemaTypeInteger,
					Description: "The age",
				},
			},
		}

		genaiSchema, err := schema.ConvertToolSchema(toolSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeObject, genaiSchema.Type)
		is.Equal(t, 2, len(genaiSchema.Properties))

		nameProp := genaiSchema.Properties["name"]
		is.Equal(t, genai.TypeString, nameProp.Type)
		is.Equal(t, "The name", nameProp.Description)

		ageProp := genaiSchema.Properties["age"]
		is.Equal(t, genai.TypeInteger, ageProp.Type)
		is.Equal(t, "The age", ageProp.Description)
	})

	t.Run("converts JSON Schema format with properties wrapper", func(t *testing.T) {
		toolSchema := gai-bridge.ToolSchema{
			Properties: map[string]*gai-bridge.Schema{
				"file": {
					Type:        gai-bridge.SchemaTypeString,
					Description: "File path",
					Required:    []string{"file"},
				},
			},
		}

		genaiSchema, err := schema.ConvertToolSchema(toolSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeObject, genaiSchema.Type)
		is.Equal(t, 1, len(genaiSchema.Properties))

		fileProp_v2 := genaiSchema.Properties["file"]
		is.Equal(t, genai.TypeString, fileProp_v2.Type)
		is.Equal(t, "File path", fileProp_v2.Description)
	})

	t.Run("converts array type", func(t *testing.T) {
		toolSchema := gai-bridge.ToolSchema{
			Properties: map[string]*gai-bridge.Schema{
				"tags": {
					Type:        gai-bridge.SchemaTypeArray,
					Description: "List of tags",
					Items: &gai-bridge.Schema{
						Type: gai-bridge.SchemaTypeString,
					},
				},
			},
		}

		genaiSchema, err := schema.ConvertToolSchema(toolSchema)
		is.NotError(t, err)

		tagsProp := genaiSchema.Properties["tags"]
		is.Equal(t, genai.TypeArray, tagsProp.Type)
		is.Equal(t, "List of tags", tagsProp.Description)
		is.Equal(t, genai.TypeString, tagsProp.Items.Type)
	})

	t.Run("converts nested object type", func(t *testing.T) {
		toolSchema := gai-bridge.ToolSchema{
			Properties: map[string]*gai-bridge.Schema{
				"person": {
					Type:        gai-bridge.SchemaTypeObject,
					Description: "Person details",
					Properties: map[string]*gai-bridge.Schema{
						"name": {
							Type: gai-bridge.SchemaTypeString,
						},
						"age": {
							Type: gai-bridge.SchemaTypeInteger,
						},
					},
				},
			},
		}

		genaiSchema, err := schema.ConvertToolSchema(toolSchema)
		is.NotError(t, err)

		personProp := genaiSchema.Properties["person"]
		is.Equal(t, genai.TypeObject, personProp.Type)
		is.Equal(t, "Person details", personProp.Description)
		is.Equal(t, 2, len(personProp.Properties))

		is.Equal(t, genai.TypeString, personProp.Properties["name"].Type)
		is.Equal(t, genai.TypeInteger, personProp.Properties["age"].Type)
	})

	t.Run("converts all basic types", func(t *testing.T) {
		toolSchema := gai-bridge.ToolSchema{
			Properties: map[string]*gai-bridge.Schema{
				"text":    {Type: gai-bridge.SchemaTypeString},
				"number":  {Type: gai-bridge.SchemaTypeNumber},
				"integer": {Type: gai-bridge.SchemaTypeInteger},
				"boolean": {Type: gai-bridge.SchemaTypeBoolean},
				"unknown": {}, // Should default to string
			},
		}

		genaiSchema, err := schema.ConvertToolSchema(toolSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeString, genaiSchema.Properties["text"].Type)
		is.Equal(t, genai.TypeNumber, genaiSchema.Properties["number"].Type)
		is.Equal(t, genai.TypeInteger, genaiSchema.Properties["integer"].Type)
		is.Equal(t, genai.TypeBoolean, genaiSchema.Properties["boolean"].Type)
		is.Equal(t, genai.TypeString, genaiSchema.Properties["unknown"].Type)
	})
}

func TestConvertResponseSchema(t *testing.T) {
	t.Run("converts simple object schema", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{
			Type: gai-bridge.SchemaTypeObject,
			Properties: map[string]*gai-bridge.Schema{
				"title": {
					Type:        gai-bridge.SchemaTypeString,
					Description: "Book title",
				},
				"author": {
					Type:        gai-bridge.SchemaTypeString,
					Description: "Book author",
				},
				"year": {
					Type:        gai-bridge.SchemaTypeInteger,
					Description: "Publication year",
				},
			},
			Required: []string{"title", "author", "year"},
		}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeObject, genaiSchema.Type)
		is.Equal(t, 3, len(genaiSchema.Properties))
		is.EqualSlice(t, []string{"title", "author", "year"}, genaiSchema.Required)

		titleProp := genaiSchema.Properties["title"]
		is.Equal(t, genai.TypeString, titleProp.Type)
		is.Equal(t, "Book title", titleProp.Description)

		authorProp := genaiSchema.Properties["author"]
		is.Equal(t, genai.TypeString, authorProp.Type)
		is.Equal(t, "Book author", authorProp.Description)

		yearProp := genaiSchema.Properties["year"]
		is.Equal(t, genai.TypeInteger, yearProp.Type)
		is.Equal(t, "Publication year", yearProp.Description)
	})

	t.Run("converts array schema", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{
			Type: gai-bridge.SchemaTypeArray,
			Items: &gai-bridge.Schema{
				Type: gai-bridge.SchemaTypeString,
			},
			Description: "List of tags",
		}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeArray, genaiSchema.Type)
		is.Equal(t, "List of tags", genaiSchema.Description)
		is.Equal(t, genai.TypeString, genaiSchema.Items.Type)
	})

	t.Run("converts nested object schema", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{
			Type: gai-bridge.SchemaTypeObject,
			Properties: map[string]*gai-bridge.Schema{
				"person": {
					Type: gai-bridge.SchemaTypeObject,
					Properties: map[string]*gai-bridge.Schema{
						"name": {
							Type: gai-bridge.SchemaTypeString,
						},
						"age": {
							Type: gai-bridge.SchemaTypeInteger,
						},
					},
					Required: []string{"name"},
				},
			},
		}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeObject, genaiSchema.Type)

		personProp := genaiSchema.Properties["person"]
		is.Equal(t, genai.TypeObject, personProp.Type)
		is.Equal(t, 2, len(personProp.Properties))
		is.EqualSlice(t, []string{"name"}, personProp.Required)

		is.Equal(t, genai.TypeString, personProp.Properties["name"].Type)
		is.Equal(t, genai.TypeInteger, personProp.Properties["age"].Type)
	})

	t.Run("converts array of objects schema", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{
			Type: gai-bridge.SchemaTypeArray,
			Items: &gai-bridge.Schema{
				Type: gai-bridge.SchemaTypeObject,
				Properties: map[string]*gai-bridge.Schema{
					"id": {
						Type: gai-bridge.SchemaTypeInteger,
					},
					"name": {
						Type: gai-bridge.SchemaTypeString,
					},
				},
			},
		}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeArray, genaiSchema.Type)
		is.Equal(t, genai.TypeObject, genaiSchema.Items.Type)
		is.Equal(t, 2, len(genaiSchema.Items.Properties))
		is.Equal(t, genai.TypeInteger, genaiSchema.Items.Properties["id"].Type)
		is.Equal(t, genai.TypeString, genaiSchema.Items.Properties["name"].Type)
	})

	t.Run("converts all basic types", func(t *testing.T) {
		testCases := []struct {
			name     string
			input    gai-bridge.SchemaType
			expected genai.Type
		}{
			{"string", gai-bridge.SchemaTypeString, genai.TypeString},
			{"number", gai-bridge.SchemaTypeNumber, genai.TypeNumber},
			{"integer", gai-bridge.SchemaTypeInteger, genai.TypeInteger},
			{"boolean", gai-bridge.SchemaTypeBoolean, genai.TypeBoolean},
			{"array", gai-bridge.SchemaTypeArray, genai.TypeArray},
			{"object", gai-bridge.SchemaTypeObject, genai.TypeObject},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				inputSchema := gai-bridge.Schema{Type: tc.input}
				genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
				is.NotError(t, err)
				is.Equal(t, tc.expected, genaiSchema.Type)
			})
		}
	})

	t.Run("defaults to string for unspecified type", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{
			Description: "Some field",
		}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeString, genaiSchema.Type)
		is.Equal(t, "Some field", genaiSchema.Description)
	})

	t.Run("handles empty schema", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeString, genaiSchema.Type) // Defaults to string
	})

	t.Run("copies all fields", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{
			Type:        gai-bridge.SchemaTypeString,
			Description: "Test description",
			Default:     "default value",
			Enum:        []string{"option1", "option2"},
			Example:     "example value",
			Format:      "email",
			Title:       "Test Title",
		}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeString, genaiSchema.Type)
		is.Equal(t, "Test description", genaiSchema.Description)
		is.Equal(t, "default value", genaiSchema.Default)
		is.EqualSlice(t, []string{"option1", "option2"}, genaiSchema.Enum)
		is.Equal(t, "example value", genaiSchema.Example)
		is.Equal(t, "email", genaiSchema.Format)
		is.Equal(t, "Test Title", genaiSchema.Title)
	})

	t.Run("copies numeric constraints", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{
			Type:    gai-bridge.SchemaTypeNumber,
			Maximum: gai-bridge.Ptr(float64(100.5)),
			Minimum: gai-bridge.Ptr(float64(10.5)),
		}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeNumber, genaiSchema.Type)
		is.Equal(t, float64(100.5), *genaiSchema.Maximum)
		is.Equal(t, float64(10.5), *genaiSchema.Minimum)
	})

	t.Run("copies array constraints", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{
			Type:     gai-bridge.SchemaTypeArray,
			MaxItems: gai-bridge.Ptr(int64(50)),
			MinItems: gai-bridge.Ptr(int64(5)),
			Items: &gai-bridge.Schema{
				Type: gai-bridge.SchemaTypeString,
			},
		}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeArray, genaiSchema.Type)
		is.Equal(t, int64(50), *genaiSchema.MaxItems)
		is.Equal(t, int64(5), *genaiSchema.MinItems)
		is.Equal(t, genai.TypeString, genaiSchema.Items.Type)
	})

	t.Run("copies object constraints", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{
			Type:             gai-bridge.SchemaTypeObject,
			PropertyOrdering: []string{"first", "second", "third"},
			Properties: map[string]*gai-bridge.Schema{
				"first": {Type: gai-bridge.SchemaTypeString},
			},
		}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeObject, genaiSchema.Type)
		is.EqualSlice(t, []string{"first", "second", "third"}, genaiSchema.PropertyOrdering)
	})

	t.Run("converts anyOf schemas", func(t *testing.T) {
		inputSchema := gai-bridge.Schema{
			Type: gai-bridge.SchemaTypeString,
			AnyOf: []*gai-bridge.Schema{
				{
					Type:        gai-bridge.SchemaTypeString,
					Description: "String option",
				},
				{
					Type:        gai-bridge.SchemaTypeInteger,
					Description: "Integer option",
				},
			},
		}

		genaiSchema, err := schema.ConvertResponseSchema(inputSchema)
		is.NotError(t, err)

		is.Equal(t, genai.TypeString, genaiSchema.Type)
		is.Equal(t, 2, len(genaiSchema.AnyOf))
		is.Equal(t, genai.TypeString, genaiSchema.AnyOf[0].Type)
		is.Equal(t, "String option", genaiSchema.AnyOf[0].Description)
		is.Equal(t, genai.TypeInteger, genaiSchema.AnyOf[1].Type)
		is.Equal(t, "Integer option", genaiSchema.AnyOf[1].Description)
	})
}
// chore: note
