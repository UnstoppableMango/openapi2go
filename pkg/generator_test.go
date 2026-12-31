package openapi2go_test

import (
	"bytes"
	"fmt"
	"go/format"
	"go/token"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	openapi2go "github.com/unstoppablemango/openapi2go/pkg"
	"github.com/unstoppablemango/openapi2go/pkg/config"
	"github.com/unstoppablemango/openapi2go/pkg/openapi"
)

// generate parses spec and returns formatted Go source, or "" when no schemas.
func generate(fset *token.FileSet, spec string, conf config.Config) (string, error) {
	doc, err := openapi.ParseDocument([]byte(spec))
	if err != nil {
		return "", err
	}

	files, err := openapi2go.Generate(fset, doc, conf)
	if err != nil {
		return "", err
	}

	if len(files) == 0 {
		return "", nil
	}

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, files[0]); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func fieldSpec(title, fieldName, fieldType string) string {
	return fmt.Sprintf(`openapi: "3.1.0"
info:
  title: %s
  version: "1.0.0"
components:
  schemas:
    TestType:
      type: object
      properties:
        %s:
          type: %s
`, title, fieldName, fieldType)
}

var _ = Describe("Generate", func() {
	var fset *token.FileSet

	BeforeEach(func() {
		fset = token.NewFileSet()
	})

	Context("when spec has no components", func() {
		It("returns nil", func() {
			spec := `openapi: "3.1.0"
info:
  title: testpkg
  version: "1.0.0"
`
			src, err := generate(fset, spec, config.Config{
				PackageName:    "testpkg",
				FileNameSuffix: ".go",
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(src).To(BeEmpty())
		})
	})

	Context("when spec has empty schemas", func() {
		It("returns a file with only the package declaration", func() {
			spec := `openapi: "3.1.0"
info:
  title: testpkg
  version: "1.0.0"
components:
  schemas: {}
`
			src, err := generate(fset, spec, config.Config{
				PackageName:    "testpkg",
				FileNameSuffix: ".go",
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(src).To(HavePrefix("package testpkg"))
		})
	})

	Describe("field types", func() {
		DescribeTable("maps OpenAPI primitive types to Go identifiers",
			func(openAPIType, expectedGoType string) {
				src, err := generate(fset, fieldSpec("testpkg", "value", openAPIType), config.Config{
					PackageName:    "testpkg",
					FileNameSuffix: ".go",
				})

				Expect(err).NotTo(HaveOccurred())
				Expect(src).To(ContainSubstring(fmt.Sprintf("Value %s", expectedGoType)))
			},
			Entry("boolean maps to bool", "boolean", "bool"),
			Entry("integer maps to int", "integer", "int"),
			Entry("string maps to string", "string", "string"),
			Entry("object maps to any", "object", "any"),
		)

		Context("array field", func() {
			It("maps array of string items to []string", func() {
				spec := `openapi: "3.1.0"
info:
  title: testpkg
  version: "1.0.0"
components:
  schemas:
    TestType:
      type: object
      properties:
        items:
          type: array
          items:
            type: string
`
				src, err := generate(fset, spec, config.Config{
					PackageName:    "testpkg",
					FileNameSuffix: ".go",
				})

				Expect(err).NotTo(HaveOccurred())
				Expect(src).To(ContainSubstring("Items []string"))
			})

			It("maps array of integer items to []int", func() {
				spec := `openapi: "3.1.0"
info:
  title: testpkg
  version: "1.0.0"
components:
  schemas:
    TestType:
      type: object
      properties:
        counts:
          type: array
          items:
            type: integer
`
				src, err := generate(fset, spec, config.Config{
					PackageName:    "testpkg",
					FileNameSuffix: ".go",
				})

				Expect(err).NotTo(HaveOccurred())
				Expect(src).To(ContainSubstring("Counts []int"))
			})
		})
	})

	Describe("struct generation", func() {
		It("generates a type declaration for each schema", func() {
			spec := `openapi: "3.1.0"
info:
  title: testpkg
  version: "1.0.0"
components:
  schemas:
    Foo:
      type: object
      properties:
        name:
          type: string
    Bar:
      type: object
      properties:
        count:
          type: integer
`
			src, err := generate(fset, spec, config.Config{
				PackageName:    "testpkg",
				FileNameSuffix: ".go",
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(src).To(ContainSubstring("type Foo struct"))
			Expect(src).To(ContainSubstring("type Bar struct"))
		})

		It("generates all fields in a schema", func() {
			spec := `openapi: "3.1.0"
info:
  title: testpkg
  version: "1.0.0"
components:
  schemas:
    Person:
      type: object
      properties:
        name:
          type: string
        age:
          type: integer
        active:
          type: boolean
`
			src, err := generate(fset, spec, config.Config{
				PackageName:    "testpkg",
				FileNameSuffix: ".go",
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(src).To(MatchRegexp(`Name\s+string`))
			Expect(src).To(MatchRegexp(`Age\s+int`))
			Expect(src).To(MatchRegexp(`Active\s+bool`))
		})

		It("title-cases field names", func() {
			src, err := generate(fset, fieldSpec("testpkg", "firstname", "string"), config.Config{
				PackageName:    "testpkg",
				FileNameSuffix: ".go",
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(src).To(ContainSubstring("Firstname string"))
		})
	})

	Describe("package name", func() {
		DescribeTable("picks the config's name, then the title, then the default",
			func(title, configured, expected string) {
				src, err := generate(fset, fieldSpec(title, "name", "string"), config.Config{
					PackageName: configured,
				})

				Expect(err).NotTo(HaveOccurred())
				Expect(src).To(HavePrefix("package " + expected + "\n"))
			},
			Entry("config name over a valid title", "mypkg", "override", "override"),
			Entry("valid title without a config name", "mypkg", "", "mypkg"),
			Entry("config name when the title has spaces", "My API", "myapi", "myapi"),
			Entry("default when the title has spaces", "My API", "", config.DefaultPackageName),
			Entry("default when the title has a dash", "my-api", "", config.DefaultPackageName),
			Entry("default when the title has a tab", "My\tAPI", "", config.DefaultPackageName),
			Entry("default when the title is init", "init", "", config.DefaultPackageName),
			Entry("default when the title starts with an underscore", "_client", "", config.DefaultPackageName),
		)
	})

	It("names the file after the package and the default suffix", func() {
		doc, err := openapi.ParseDocument([]byte(fieldSpec("mypkg", "name", "string")))
		Expect(err).NotTo(HaveOccurred())

		files, err := openapi2go.Generate(fset, doc, config.Config{})

		Expect(err).NotTo(HaveOccurred())
		Expect(fset.Position(files[0].Package).Filename).To(Equal("mypkg.zz_generated.go"))
	})

	Describe("config", func() {
		Context("with a custom PackageName", func() {
			It("reflects PackageName in the generated file", func() {
				src, err := generate(fset, fieldSpec("My Spec", "name", "string"), config.Config{
					PackageName:    "customname",
					FileNameSuffix: ".go",
				})

				Expect(err).NotTo(HaveOccurred())
				Expect(src).To(HavePrefix("package customname"))
			})
		})

		Context("with per-type and per-field entries present", func() {
			It("generates without error", func() {
				spec := fieldSpec("testpkg", "name", "string")
				conf := config.Config{
					PackageName:    "testpkg",
					FileNameSuffix: ".go",
					Types: map[string]config.Type{
						"TestType": {
							Fields: map[string]config.Field{
								"name": {Type: "int64"},
							},
						},
					},
				}

				_, err := generate(fset, spec, conf)

				Expect(err).NotTo(HaveOccurred())
			})
		})
	})
})
