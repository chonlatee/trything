package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/chonlatee/payment/internal/lib/typemapper"
	"golang.org/x/tools/imports"
)

var fset = token.NewFileSet()

var domainPath = "internal/domain/"

type entityFields struct {
	name  string
	ftype string
}

func main() {
	basePath := "internal/infra/storage/sqlc"
	filepath.Walk(basePath, func(path string, info fs.FileInfo, err error) error {
		if !info.IsDir() && info.Name() == "models.go" {
			err := processFile(path)
			if err != nil {
				return err
			}

		}

		return nil

	})
}

func processFile(path string) error {
	node, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		log.Printf("parse file path %s err: %v\n", path, err.Error())
		return err
	}

	var ef []entityFields

	ast.Inspect(node, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return true // keep looking at other node
		}

		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return true
		}

		structName := ts.Name.Name

		folderName := strings.ToLower(structName)

		v, ok := domainFolder[folderName]
		if ok {
			folderName = v
		}

		domainFolderName := fmt.Sprintf("%s%s", domainPath, folderName)

		_, err := os.Stat(domainFolderName)
		if err != nil && !os.IsNotExist(err) {
			log.Fatalf("Something went wrong with path %s%s", domainPath, folderName)
			return false
		}

		if os.IsNotExist(err) {
			err = os.MkdirAll(domainFolderName, 0755)
			if err != nil {
				log.Fatalf("Create folder %s err: %v", folderName, err.Error())
			}
		}

		for k := range st.Fields.List {
			name := st.Fields.List[k].Names[0].Name
			fType := st.Fields.List[k].Type

			ef = append(ef, entityFields{
				name:  name,
				ftype: typemapper.PgxTypeMapper(typemapper.AstExprToString(fType)),
			})
		}

		fnc := template.FuncMap{
			"getEntityName": func() string {
				return structName
			},

			"getEntityFields": func() []entityFields {
				return ef
			},

			"getEntityFieldName": func(e entityFields) string {
				return e.name
			},

			"getEntityFieldType": func(e entityFields) string {
				return e.ftype
			},

			"getPkgName": func() string {
				return folderName
			},
		}

		t, err := os.ReadFile("internal/tpl/entity.tpl")
		if err != nil {
			log.Fatal(err)
		}

		tpl := template.Must(template.New("entity_gen").Funcs(fnc).Parse(string(t)))

		var buf bytes.Buffer

		err = tpl.Execute(&buf, ef)
		if err != nil {
			log.Fatal(err)
		}

		r, err := format.Source(buf.Bytes())
		if err != nil {
			log.Fatal(err)
		}

		out, err := imports.Process("entity_gen.go", r, &imports.Options{
			Comments:  true,
			TabWidth:  4,
			TabIndent: true,
		})

		if err != nil {
			log.Fatal(err)
		}

		filepath := filepath.Join(domainFolderName, "entity_gen.go")

		err = os.WriteFile(filepath, out, 0644)
		if err != nil {
			log.Fatal(err)
		}

		log.Printf("generate %s success\n", filepath)

		return false
	})

	return nil
}
