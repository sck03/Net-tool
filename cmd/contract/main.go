// Generate the UI contract from the actual Wails method signatures and JSON tags.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"networkworkbench/internal/bridge"
)

type generator struct {
	types, shapes map[string]string
	enums         map[string][]string
}

func domainEnums() map[string][]string {
	file, err := parser.ParseFile(token.NewFileSet(), "internal/domain/statuses.go", nil, 0)
	if err != nil {
		panic(err)
	}
	enums := map[string][]string{}
	for _, decl := range file.Decls {
		constants, ok := decl.(*ast.GenDecl)
		if !ok || constants.Tok != token.CONST {
			continue
		}
		for _, spec := range constants.Specs {
			value := spec.(*ast.ValueSpec)
			typ := value.Type.(*ast.Ident).Name
			for _, expression := range value.Values {
				literal := expression.(*ast.BasicLit)
				text, err := strconv.Unquote(literal.Value)
				if err != nil {
					panic(err)
				}
				enums[typ] = append(enums[typ], strconv.Quote(text))
			}
		}
	}
	return enums
}

var names = map[string]string{"Interface": "Port", "Entry": "CommandReference"}

func typeName(t reflect.Type) string {
	if n := names[t.Name()]; n != "" {
		return n
	}
	if strings.HasPrefix(t.Name(), "Page[") {
		return "Page" + t.Field(0).Type.Elem().Name()
	}
	return t.Name()
}
func (g *generator) ts(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Pointer:
		return g.ts(t.Elem()) + " | null"
	case reflect.String:
		if values := g.enums[t.Name()]; len(values) > 0 {
			g.types[t.Name()] = "export type " + t.Name() + " = " + strings.Join(values, " | ") + ";\n"
			return t.Name()
		}
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int64, reflect.Uint64, reflect.Int32, reflect.Uint32, reflect.Float64:
		return "number"
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return "string"
		}
		return "(" + g.ts(t.Elem()) + ")[]"
	case reflect.Map:
		return "Record<string, " + g.ts(t.Elem()) + ">"
	case reflect.Struct:
		name := typeName(t)
		if _, ok := g.types[name]; !ok {
			g.types[name] = ""
			var b strings.Builder
			fmt.Fprintf(&b, "export interface %s {\n", name)
			for i := 0; i < t.NumField(); i++ {
				f := t.Field(i)
				if f.Anonymous { // JSON flattens the embedded route.
					for k := 0; k < f.Type.NumField(); k++ {
						b.WriteString(g.field(f.Type.Field(k)))
					}
				} else {
					b.WriteString(g.field(f))
				}
			}
			b.WriteString("}\n")
			g.types[name] = b.String()
		}
		return name
	default:
		panic("unsupported contract type: " + t.String())
	}
}
func (g *generator) field(f reflect.StructField) string {
	tag := strings.Split(f.Tag.Get("json"), ",")
	if tag[0] == "-" || tag[0] == "" {
		panic("missing JSON field tag: " + f.Name)
	}
	optional := len(tag) > 1 && tag[1] == "omitempty"
	typ := f.Type
	suffix := ""
	if optional {
		suffix = "?"
		if typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
	}
	return fmt.Sprintf("  %s%s: %s;\n", tag[0], suffix, g.ts(typ))
}

// Shapes normalize only nil collections at the transport boundary. Optional
// object fields stay absent; scalar values are never coerced.
func (g *generator) shape(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Pointer:
		return g.shape(t.Elem())
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return `["bytes"]`
		}
		return `["array", ` + g.shape(t.Elem()) + "]"
	case reflect.Map:
		return `["map", ` + g.shape(t.Elem()) + "]"
	case reflect.Struct:
		name := typeName(t)
		if value, ok := g.shapes[name]; ok {
			if value == "null" {
				return "null"
			}
			return fmt.Sprintf("%q", name)
		}
		g.shapes[name] = ""
		var fields []string
		var add func(reflect.Type)
		add = func(t reflect.Type) {
			for i := 0; i < t.NumField(); i++ {
				f := t.Field(i)
				if f.Anonymous {
					add(f.Type)
					continue
				}
				child := g.shape(f.Type)
				if child != "null" {
					fields = append(fields, fmt.Sprintf("%q: %s", strings.Split(f.Tag.Get("json"), ",")[0], child))
				}
			}
		}
		add(t)
		if len(fields) == 0 {
			g.shapes[name] = "null"
			return "null"
		}
		g.shapes[name] = `["object", {` + strings.Join(fields, ",") + "}]"
		return fmt.Sprintf("%q", name)
	default:
		return "null"
	}
}
func generate() []byte {
	g := generator{types: map[string]string{}, shapes: map[string]string{}, enums: domainEnums()}
	var methods, shapes strings.Builder
	app := reflect.TypeFor[*bridge.App]()
	for i := 0; i < app.NumMethod(); i++ {
		m := app.Method(i)
		var args []string
		for k := 1; k < m.Type.NumIn(); k++ {
			args = append(args, fmt.Sprintf("arg%d: %s", k, g.ts(m.Type.In(k))))
		}
		result := "void"
		form := "null"
		if m.Type.NumOut() > 0 && !m.Type.Out(0).Implements(reflect.TypeFor[error]()) {
			result = g.ts(m.Type.Out(0))
			form = g.shape(m.Type.Out(0))
		}
		fmt.Fprintf(&methods, "  %s(%s): Promise<%s>;\n", m.Name, strings.Join(args, ", "), result)
		fmt.Fprintf(&shapes, "  %s: %s,\n", m.Name, form)
	}
	var out bytes.Buffer
	out.WriteString("// Generated by go run ./cmd/contract. Do not edit by hand.\n")
	var keys []string
	for key := range g.types {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		out.WriteString(g.types[key])
	}
	out.WriteString("export interface BridgeContract {\n" + methods.String() + "}\n")
	out.WriteString(`type Shape = null | string | ["bytes"] | ["array" | "map", Shape] | ["object", Record<string, Shape>];
const models: Record<string, Shape> = {
`)
	for _, key := range keys {
		if value, ok := g.shapes[key]; ok && value != "null" {
			fmt.Fprintf(&out, "%q: %s,\n", key, value)
		}
	}
	out.WriteString(`};
const shapes: Record<keyof BridgeContract, Shape> = {
` + shapes.String() + `};
export function normalizeResult(method: keyof BridgeContract, value: unknown): unknown {
 const visit = (shape: Shape, value: any): any => {
  if (typeof shape === "string") return visit(models[shape]!, value);
  if (!shape) return value;
  switch (shape[0]) {
   case "bytes": return value ?? "";
   case "array":
    if (value == null) return [];
    for (let i=0;i<value.length;i++) value[i] = visit(shape[1], value[i]);
    return value;
   case "map":
    if (value == null) return {};
    for (const key of Object.keys(value)) value[key] = visit(shape[1], value[key]);
    return value;
   case "object":
    if (value == null) return value;
    for (const [key, child] of Object.entries(shape[1])) if (key in value) value[key] = visit(child, value[key]);
    return value;
  }
 };
 return visit(shapes[method], value);
}
`)
	return out.Bytes()
}
func main() {
	check := flag.Bool("check", false, "check generated contract")
	flag.Parse()
	path := "frontend/src/shared/generated-contract.ts"
	content := generate()
	formatter := exec.Command("node", "frontend/node_modules/prettier/bin/prettier.cjs", "--parser", "typescript")
	formatter.Stdin = bytes.NewReader(content)
	formatted, err := formatter.Output()
	if err != nil {
		panic("run npm ci in frontend before generating/checking the contract: " + err.Error())
	}
	content = formatted
	if *check {
		existing, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		if !bytes.Equal(bytes.ReplaceAll(existing, []byte("\r\n"), []byte("\n")), content) {
			panic("frontend contract is stale: go run ./cmd/contract")
		}
	} else if err := os.WriteFile(path, content, 0644); err != nil {
		panic(err)
	}
}
