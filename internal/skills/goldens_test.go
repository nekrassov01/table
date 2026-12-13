package skills

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nekrassov01/table/internal/testutil"
)

func TestRunGoldens(t *testing.T) {
	type args struct {
		arguments []string
	}
	type want struct {
		code   int
		stdout bool
		stderr bool
		usage  bool
	}
	tests := []struct {
		name string
		args args
		want want
	}{
		{
			name: "invalid arguments",
			args: args{
				arguments: []string{"unknown"},
			},
			want: want{
				code:   2,
				stderr: true,
				usage:  true,
			},
		},
		{
			name: "help",
			args: args{
				arguments: []string{"--help"},
			},
			want: want{
				stdout: true,
				usage:  true,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			code := RunGoldens(t.Context(), test.args.arguments, &stdout, &stderr)
			got := want{
				code:   code,
				stdout: stdout.Len() > 0,
				stderr: stderr.Len() > 0,
				usage:  strings.Contains(stdout.String()+stderr.String(), "Usage of goldens:"),
			}
			testutil.AssertValue(t, got, test.want, "run")
		})
	}
}

func Test_runGoldens(t *testing.T) {
	type args struct {
		ctx         context.Context
		arguments   []string
		prepareRoot func(*testing.T) string
		rootFailure bool
	}
	type want struct {
		code   int
		stdout bool
		stderr bool
	}
	tests := []struct {
		name string
		args args
		want want
	}{
		{
			name: "successful audit",
			args: args{
				ctx:         context.Background(),
				arguments:   []string{"text"},
				prepareRoot: func(t *testing.T) string { return newAuditRoot(t, "text") },
			},
			want: want{
				stdout: true,
			},
		},
		{
			name: "default packages",
			args: args{
				ctx:         context.Background(),
				prepareRoot: func(t *testing.T) string { return newAuditRoot(t, defaultPackages[:]...) },
			},
			want: want{
				stdout: true,
			},
		},
		{
			name: "audit findings",
			args: args{
				ctx:       context.Background(),
				arguments: []string{"text"},
				prepareRoot: func(t *testing.T) string {
					root := newAuditRoot(t, "text")
					if err := os.Remove(filepath.Join(root, "text", "testdata", "common_value.txt")); err != nil {
						t.Fatal(err)
					}
					return root
				},
			},
			want: want{
				code:   1,
				stdout: true,
			},
		},
		{
			name: "failed audit",
			args: args{
				ctx:         context.Background(),
				arguments:   []string{"text"},
				prepareRoot: func(t *testing.T) string { return t.TempDir() },
			},
			want: want{
				code:   1,
				stderr: true,
			},
		},
		{
			name: "repository root failure",
			args: args{
				ctx:         context.Background(),
				arguments:   []string{"text"},
				rootFailure: true,
			},
			want: want{
				code:   1,
				stderr: true,
			},
		},
		{
			name: "canceled audit",
			args: args{
				ctx:         canceledContext(),
				arguments:   []string{"text"},
				prepareRoot: func(t *testing.T) string { return newAuditRoot(t, "text") },
			},
			want: want{
				code:   1,
				stderr: true,
			},
		},
		{
			name: "invalid arguments",
			args: args{
				ctx:       context.Background(),
				arguments: []string{"unknown"},
			},
			want: want{
				code:   2,
				stderr: true,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := ""
			if test.args.prepareRoot != nil {
				root = test.args.prepareRoot(t)
			}
			commands := commandExecutor(func(_ context.Context, input command) error {
				if test.args.rootFailure {
					return testutil.NewError()
				}
				_, err := fmt.Fprintln(input.stdout, root)
				return err
			})
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			code := runGoldens(test.args.ctx, commands, test.args.arguments, &stdout, &stderr)
			got := want{
				code:   code,
				stdout: stdout.Len() > 0,
				stderr: stderr.Len() > 0,
			}
			testutil.AssertValue(t, got, test.want, "run")
		})
	}
}

func Test_parseGoldensOptions(t *testing.T) {
	type args struct {
		arguments []string
	}
	type want struct {
		packages []string
		failed   bool
		help     bool
	}
	tests := []struct {
		name string
		args args
		want want
	}{
		{
			name: "defaults",
			want: want{
				packages: defaultPackages[:],
			},
		},
		{
			name: "selected packages",
			args: args{
				arguments: []string{"text", "markdown"},
			},
			want: want{
				packages: []string{"text", "markdown"},
			},
		},
		{
			name: "unknown package",
			args: args{
				arguments: []string{"unknown"},
			},
			want: want{
				failed: true,
			},
		},
		{
			name: "invalid flag",
			args: args{
				arguments: []string{"--unknown"},
			},
			want: want{
				failed: true,
			},
		},
		{
			name: "help",
			args: args{
				arguments: []string{"--help"},
			},
			want: want{
				failed: true,
				help:   true,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			packages, err := parseGoldensOptions(test.args.arguments)
			got := want{
				packages: packages,
				failed:   err != nil,
				help:     errors.Is(err, flag.ErrHelp),
			}
			testutil.AssertValue(t, got, test.want, "parseGoldensOptions")
		})
	}
}

func TestRunGoldens_directory(t *testing.T) {
	root := t.TempDir()
	initRepository(t, root)
	pkg := filepath.Join(root, "text")
	if err := os.Mkdir(pkg, 0o700); err != nil {
		t.Fatal(err)
	}
	writeAuditPackage(t, pkg)
	type args struct {
		directory string
	}
	type want struct {
		code   int
		stdout string
		stderr string
	}
	tests := []struct {
		name string
		args args
		want want
	}{
		{
			name: "repository root",
			args: args{
				directory: root,
			},
			want: want{
				stdout: "text: tests=2 calls=2 files=1 options=2 uncovered_pairs=0\n",
			},
		},
		{
			name: "package directory",
			args: args{
				directory: pkg,
			},
			want: want{
				stdout: "text: tests=2 calls=2 files=1 options=2 uncovered_pairs=0\n",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Chdir(test.args.directory)
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			code := RunGoldens(t.Context(), []string{"text"}, &stdout, &stderr)
			got := want{
				code:   code,
				stdout: stdout.String(),
				stderr: stderr.String(),
			}
			testutil.AssertValue(t, got, test.want, "RunGoldens")
		})
	}
}

func TestAudit_reconcile(t *testing.T) {
	type fields struct {
		audit audit
	}
	type want struct {
		missingFiles  []string
		orphanedFiles []string
		badReferences []string
	}
	tests := []struct {
		name   string
		fields fields
		want   want
	}{
		{
			name: "reconciles files and references",
			fields: fields{
				audit: audit{
					tests: []goldenTest{
						{
							function: "TestGolden_TableCommon",
							name:     "common_value",
						},
						{
							function: "TestGolden_StreamCommon",
							name:     "common_value",
						},
						{
							function: "TestGolden_TableOnly",
							name:     "table_value",
						},
						{
							function: "TestGolden_StreamMissing",
							name:     "stream_missing",
						},
						{
							function: "TestGolden_CommonSingle",
							name:     "common_single",
						},
						{
							function: "TestGolden_Unknown",
							name:     "unknown_value",
						},
						{
							function: "TestGolden_Invalid",
						},
					},
					files: []string{"common_single", "common_value", "orphan", "table_value"},
				},
			},
			want: want{
				missingFiles:  []string{"stream_missing", "unknown_value"},
				orphanedFiles: []string{"orphan"},
				badReferences: []string{
					"TestGolden_Invalid: expected exactly one AssertGolden call",
					"common_single: references=1 want=2",
					"unknown_value: unknown prefix",
				},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			o := test.fields.audit
			o.reconcile()
			got := want{
				missingFiles:  o.missingFiles,
				orphanedFiles: o.orphanedFiles,
				badReferences: o.badReferences,
			}
			testutil.AssertValue(t, got, test.want, "reconcile")
		})
	}
}

func TestAudit_write(t *testing.T) {
	type fields struct {
		audit audit
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			name: "writes summary and findings",
			fields: fields{
				audit: audit{
					pkg: "text",
					tests: []goldenTest{
						{
							name: "common_value",
						},
						{},
					},
					files:          []string{"common_value", "orphan"},
					missingFiles:   []string{"table_missing"},
					orphanedFiles:  []string{"orphan"},
					badReferences:  []string{"invalid"},
					duplicates:     []duplicate{{names: []string{"a", "b"}}},
					options:        []string{"WithHeader"},
					uncoveredPairs: []string{"WithA + WithB"},
				},
			},
			want: "text: tests=2 calls=1 files=2 options=1 uncovered_pairs=1\n" +
				"  missing files: table_missing\n" +
				"  orphaned files: orphan\n" +
				"  invalid references: invalid\n" +
				"  identical bytes: a, b\n" +
				"  uncovered option pairs: WithA + WithB\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var w bytes.Buffer
			test.fields.audit.write(&w)
			testutil.AssertValue(t, w.String(), test.want, "write")
		})
	}
}

func Test_auditPackage(t *testing.T) {
	type args struct {
		pkg func(*testing.T) string
	}
	type want struct {
		tests          []goldenTest
		files          []string
		duplicates     []duplicate
		options        []string
		uncoveredPairs []string
		failed         bool
	}
	tests := []struct {
		name string
		args args
		want want
	}{
		{
			name: "audits package",
			args: args{
				pkg: newAuditPackage,
			},
			want: want{
				tests: []goldenTest{
					{
						function: "TestGolden_TableValue",
						name:     "common_value",
						options:  []string{"WithAlpha", "WithBeta"},
					},
					{
						function: "TestGolden_StreamValue",
						name:     "common_value",
						options:  []string{"WithAlpha", "WithBeta"},
					},
				},
				files:          []string{"common_value"},
				duplicates:     []duplicate{},
				options:        []string{"WithAlpha", "WithBeta"},
				uncoveredPairs: []string{},
			},
		},
		{
			name: "invalid golden tests",
			args: args{
				pkg: func(t *testing.T) string {
					pkg := newAuditPackage(t)
					writeFile(t, filepath.Join(pkg, "golden_test.go"), "package")
					return pkg
				},
			},
			want: want{
				failed: true,
			},
		},
		{
			name: "invalid golden directory pattern",
			args: args{
				pkg: func(t *testing.T) string {
					pkg := filepath.Join(t.TempDir(), "[")
					if err := os.Mkdir(pkg, 0o700); err != nil {
						t.Fatal(err)
					}
					writeAuditPackage(t, pkg)
					return pkg
				},
			},
			want: want{
				failed: true,
			},
		},
		{
			name: "invalid options",
			args: args{
				pkg: func(t *testing.T) string {
					pkg := newAuditPackage(t)
					writeFile(t, filepath.Join(pkg, "option.go"), "package")
					return pkg
				},
			},
			want: want{
				failed: true,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := test.args.pkg(t)
			result, err := auditPackage(filepath.Dir(directory), filepath.Base(directory))
			got := want{
				tests:          result.tests,
				files:          result.files,
				duplicates:     result.duplicates,
				options:        result.options,
				uncoveredPairs: result.uncoveredPairs,
				failed:         err != nil,
			}
			testutil.AssertValue(t, got, test.want, "auditPackage")
		})
	}
}

func Test_parseGoldenTests(t *testing.T) {
	type args struct {
		contents string
	}
	type want struct {
		tests  []goldenTest
		failed bool
	}
	tests := []struct {
		name string
		args args
		want want
	}{
		{
			name: "parses tests and options",
			args: args{
				contents: `package fixture

func TestGolden_Table(t *testing.T) {
	WithBeta()
	pkg.WithAlpha()
	testutil.AssertGolden(t, "table_value", goldenValue().renderTable(t))
}

func TestGolden_Invalid(t *testing.T) {
	testutil.AssertGolden(t, "table_first", nil)
	testutil.AssertGolden(t, "table_second", nil)
}

func TestGolden_NonString(t *testing.T) {
	testutil.AssertGolden(t, name, nil)
}

func goldenValue() input {
	return newInput(WithGamma(), WithBeta())
}

func goldenUnused() input {
	return newInput(WithUnused())
}

func helper() {}

type suite struct{}

func (suite) TestGolden_Method(t *testing.T) {}
`,
			},
			want: want{
				tests: []goldenTest{
					{
						function: "TestGolden_Table",
						name:     "table_value",
						options:  []string{"WithAlpha", "WithBeta", "WithGamma"},
					},
					{
						function: "TestGolden_Invalid",
					},
					{
						function: "TestGolden_NonString",
					},
				},
			},
		},
		{
			name: "invalid source",
			args: args{
				contents: "package",
			},
			want: want{
				failed: true,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeTestFile(t, "golden_test.go", test.args.contents)
			tests, err := parseGoldenTests(path)
			got := want{
				tests:  tests,
				failed: err != nil,
			}
			testutil.AssertValue(t, got, test.want, "parseGoldenTests")
		})
	}
}

func Test_callName(t *testing.T) {
	type args struct {
		expression ast.Expr
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "identifier",
			args: args{
				expression: &ast.Ident{Name: "WithHeader"},
			},
			want: "WithHeader",
		},
		{
			name: "selector",
			args: args{
				expression: &ast.SelectorExpr{
					Sel: &ast.Ident{Name: "WithFooter"},
				},
			},
			want: "WithFooter",
		},
		{
			name: "other expression",
			args: args{
				expression: &ast.BasicLit{
					Kind:  token.STRING,
					Value: `"value"`,
				},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := callName(test.args.expression)
			testutil.AssertValue(t, got, test.want, "callName")
		})
	}
}

func Test_goldenName(t *testing.T) {
	type args struct {
		expression ast.Expr
	}
	type want struct {
		name string
		ok   bool
	}
	tests := []struct {
		name string
		args args
		want want
	}{
		{
			name: "string literal",
			args: args{
				expression: &ast.BasicLit{
					Kind:  token.STRING,
					Value: `"value"`,
				},
			},
			want: want{
				name: "value",
				ok:   true,
			},
		},
		{
			name: "other expression",
			args: args{
				expression: &ast.Ident{Name: "name"},
			},
		},
		{
			name: "invalid string literal",
			args: args{
				expression: &ast.BasicLit{
					Kind:  token.STRING,
					Value: `"\x"`,
				},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			name, ok := goldenName(test.args.expression)
			got := want{
				name: name,
				ok:   ok,
			}
			testutil.AssertValue(t, got, test.want, "goldenName")
		})
	}
}

func Test_readGoldenFiles(t *testing.T) {
	type args struct {
		directory func(*testing.T) string
	}
	type want struct {
		names      []string
		duplicates []duplicate
		failed     bool
	}
	tests := []struct {
		name string
		args args
		want want
	}{
		{
			name: "reads text files",
			args: args{
				directory: func(t *testing.T) string {
					directory := t.TempDir()
					files := map[string]string{
						"b.txt":     "same",
						"a.txt":     "same",
						"style.css": "ignored",
					}
					for name, contents := range files {
						writeFile(t, filepath.Join(directory, name), contents)
					}
					return directory
				},
			},
			want: want{
				names:      []string{"a", "b"},
				duplicates: []duplicate{{names: []string{"a", "b"}}},
			},
		},
		{
			name: "invalid pattern",
			args: args{
				directory: func(t *testing.T) string {
					return filepath.Join(t.TempDir(), "[")
				},
			},
			want: want{
				duplicates: []duplicate{},
				failed:     true,
			},
		},
		{
			name: "unreadable text file",
			args: args{
				directory: func(t *testing.T) string {
					directory := t.TempDir()
					if err := os.Mkdir(filepath.Join(directory, "value.txt"), 0o700); err != nil {
						t.Fatal(err)
					}
					return directory
				},
			},
			want: want{
				duplicates: []duplicate{},
				failed:     true,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			names, hashes, err := readGoldenFiles(test.args.directory(t))
			got := want{
				names:      names,
				duplicates: resolveDuplicates(hashes),
				failed:     err != nil,
			}
			testutil.AssertValue(t, got, test.want, "readGoldenFiles")
		})
	}
}

func Test_parseOptionNames(t *testing.T) {
	type args struct {
		contents string
	}
	type want struct {
		options []string
		failed  bool
	}
	tests := []struct {
		name string
		args args
		want want
	}{
		{
			name: "parses option functions",
			args: args{
				contents: `package fixture

func WithBeta() {}
func NewTable() {}
func WithAlpha() {}

type option struct{}

func (option) WithMethod() {}
`,
			},
			want: want{
				options: []string{"WithAlpha", "WithBeta"},
			},
		},
		{
			name: "invalid source",
			args: args{
				contents: "package",
			},
			want: want{
				failed: true,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeTestFile(t, "option.go", test.args.contents)
			options, err := parseOptionNames(path)
			got := want{
				options: options,
				failed:  err != nil,
			}
			testutil.AssertValue(t, got, test.want, "parseOptionNames")
		})
	}
}

func Test_resolveDuplicates(t *testing.T) {
	type args struct {
		hashes func() map[[sha256.Size]byte][]string
	}
	tests := []struct {
		name string
		args args
		want []duplicate
	}{
		{
			name: "sorts duplicate groups",
			args: args{
				hashes: func() map[[sha256.Size]byte][]string {
					first := [sha256.Size]byte{1}
					second := [sha256.Size]byte{2}
					third := [sha256.Size]byte{3}
					return map[[sha256.Size]byte][]string{
						first:  {"d", "c"},
						second: {"b", "a"},
						third:  {"single"},
					}
				},
			},
			want: []duplicate{
				{names: []string{"a", "b"}},
				{names: []string{"c", "d"}},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := resolveDuplicates(test.args.hashes())
			testutil.AssertValue(t, got, test.want, "resolveDuplicates")
		})
	}
}

func Test_resolveUncoveredPairs(t *testing.T) {
	type args struct {
		options []string
		tests   []goldenTest
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{
			name: "returns pairs absent from tests",
			args: args{
				options: []string{"WithA", "WithB", "WithC"},
				tests: []goldenTest{
					{
						options: []string{"WithA", "WithC"},
					},
				},
			},
			want: []string{"WithA + WithB", "WithB + WithC"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := resolveUncoveredPairs(test.args.options, test.args.tests)
			testutil.AssertValue(t, got, test.want, "resolveUncoveredPairs")
		})
	}
}

func Test_countCalls(t *testing.T) {
	type args struct {
		tests []goldenTest
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: "counts resolved names",
			args: args{
				tests: []goldenTest{
					{
						name: "common_value",
					},
					{},
				},
			},
			want: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := countCalls(test.args.tests)
			testutil.AssertValue(t, got, test.want, "countCalls")
		})
	}
}

func Test_writeItems(t *testing.T) {
	type args struct {
		label string
		items []string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "writes each item",
			args: args{
				label: "items",
				items: []string{"a", "b"},
			},
			want: "items: a\nitems: b\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var w bytes.Buffer
			writeItems(&w, test.args.label, test.args.items)
			testutil.AssertValue(t, w.String(), test.want, "writeItems")
		})
	}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func initRepository(t *testing.T, directory string) {
	t.Helper()
	// #nosec G204 -- directory is an isolated test path created by t.TempDir.
	command := exec.Command("git", "init", "--quiet", directory)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("init repository: %v: %s", err, output)
	}
}

func newAuditRoot(t *testing.T, packages ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range packages {
		directory := filepath.Join(root, name)
		if err := os.Mkdir(directory, 0o700); err != nil {
			t.Fatal(err)
		}
		writeAuditPackage(t, directory)
	}
	return root
}

func newAuditPackage(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	writeAuditPackage(t, directory)
	return directory
}

func writeAuditPackage(t *testing.T, directory string) {
	t.Helper()
	writeFile(t, filepath.Join(directory, "golden_test.go"), `package fixture

func TestGolden_TableValue(t *testing.T) {
	WithBeta()
	WithAlpha()
	testutil.AssertGolden(t, "common_value", nil)
}

func TestGolden_StreamValue(t *testing.T) {
	WithAlpha()
	WithBeta()
	testutil.AssertGolden(t, "common_value", nil)
}
`)
	writeFile(t, filepath.Join(directory, "option.go"), `package fixture

func WithBeta() {}
func WithAlpha() {}
`)
	testdata := filepath.Join(directory, "testdata")
	if err := os.Mkdir(testdata, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(testdata, "common_value.txt"), "value")
}

func writeTestFile(t *testing.T, name, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	writeFile(t, path, contents)
	return path
}

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}
