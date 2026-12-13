package skills

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

var defaultPackages = [...]string{"text", "html", "markdown", "backlog", "csv"}

// RunGoldens audits golden tests and their output files.
func RunGoldens(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return runGoldens(ctx, newCommandExecutor(), args, stdout, stderr)
}

type audit struct {
	pkg            string
	tests          []goldenTest
	files          []string
	missingFiles   []string
	orphanedFiles  []string
	badReferences  []string
	duplicates     []duplicate
	options        []string
	uncoveredPairs []string
}

func (o *audit) reconcile() {
	references := make(map[string]int, len(o.tests))
	for _, test := range o.tests {
		if test.name == "" {
			o.badReferences = append(o.badReferences, test.function+": expected exactly one AssertGolden call")
			continue
		}
		references[test.name]++
	}
	fileSet := make(map[string]struct{}, len(o.files))
	for _, name := range o.files {
		fileSet[name] = struct{}{}
		if references[name] == 0 {
			o.orphanedFiles = append(o.orphanedFiles, name)
		}
	}
	for name, count := range references {
		if _, ok := fileSet[name]; !ok {
			o.missingFiles = append(o.missingFiles, name)
		}
		want := 0
		switch {
		case strings.HasPrefix(name, "common_"):
			want = 2
		case strings.HasPrefix(name, "table_"), strings.HasPrefix(name, "stream_"):
			want = 1
		default:
			o.badReferences = append(o.badReferences, fmt.Sprintf("%s: unknown prefix", name))
		}
		if want != 0 && count != want {
			o.badReferences = append(o.badReferences, fmt.Sprintf("%s: references=%d want=%d", name, count, want))
		}
	}
	slices.Sort(o.missingFiles)
	slices.Sort(o.orphanedFiles)
	slices.Sort(o.badReferences)
}

func (o audit) write(w io.Writer) {
	_, _ = fmt.Fprintf(w, "%s: tests=%d calls=%d files=%d options=%d uncovered_pairs=%d\n", o.pkg, len(o.tests), countCalls(o.tests), len(o.files), len(o.options), len(o.uncoveredPairs))
	writeItems(w, "  missing files", o.missingFiles)
	writeItems(w, "  orphaned files", o.orphanedFiles)
	writeItems(w, "  invalid references", o.badReferences)
	for _, item := range o.duplicates {
		_, _ = fmt.Fprintf(w, "  identical bytes: %s\n", strings.Join(item.names, ", "))
	}
	writeItems(w, "  uncovered option pairs", o.uncoveredPairs)
}

type goldenTest struct {
	function string
	name     string
	options  []string
}

type duplicate struct {
	names []string
}

func runGoldens(ctx context.Context, commands commandExecutor, args []string, stdout, stderr io.Writer) int {
	pkgs, err := parseGoldensOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		newGoldensFlags(stdout).Usage()
		return 0
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		newGoldensFlags(stderr).Usage()
		return 2
	}
	root, err := commands.resolveRepositoryRoot(ctx)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	failed := false
	for _, pkg := range pkgs {
		if err := ctx.Err(); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
		result, err := auditPackage(root, pkg)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: %v\n", pkg, err)
			failed = true
			continue
		}
		result.write(stdout)
		if len(result.missingFiles) > 0 || len(result.orphanedFiles) > 0 || len(result.badReferences) > 0 {
			failed = true
		}
	}
	if failed {
		return 1
	}
	return 0
}

func parseGoldensOptions(args []string) ([]string, error) {
	flags := newGoldensFlags(io.Discard)
	if err := flags.Parse(args); err != nil {
		return nil, err
	}
	pkgs := flags.Args()
	if len(pkgs) == 0 {
		return defaultPackages[:], nil
	}
	for _, pkg := range pkgs {
		if !slices.Contains(defaultPackages[:], pkg) {
			return nil, fmt.Errorf("unknown package %q", pkg)
		}
	}
	return pkgs, nil
}

func newGoldensFlags(output io.Writer) *flag.FlagSet {
	flags := flag.NewFlagSet("goldens", flag.ContinueOnError)
	flags.SetOutput(output)
	flags.Usage = func() {
		_, _ = fmt.Fprintf(flags.Output(), "Usage of goldens:\n  goldens [%s]...\n", strings.Join(defaultPackages[:], "|"))
	}
	return flags
}

func auditPackage(root, pkg string) (audit, error) {
	directory := filepath.Join(root, pkg)
	tests, err := parseGoldenTests(filepath.Join(directory, "golden_test.go"))
	if err != nil {
		return audit{}, err
	}
	files, hashes, err := readGoldenFiles(filepath.Join(directory, "testdata"))
	if err != nil {
		return audit{}, err
	}
	options, err := parseOptionNames(filepath.Join(directory, "option.go"))
	if err != nil {
		return audit{}, err
	}
	result := audit{
		pkg:            pkg,
		tests:          tests,
		files:          files,
		duplicates:     resolveDuplicates(hashes),
		options:        options,
		uncoveredPairs: resolveUncoveredPairs(options, tests),
	}
	result.reconcile()
	return result, nil
}

func parseGoldenTests(path string) ([]goldenTest, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, path, nil, 0)
	if err != nil {
		return nil, err
	}
	// A Table and Stream pair may share its options through a local fixture.
	fixtures := make(map[string]*ast.BlockStmt)
	for _, declaration := range file.Decls {
		fn, ok := declaration.(*ast.FuncDecl)
		if ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "golden") {
			fixtures[fn.Name.Name] = fn.Body
		}
	}
	tests := make([]goldenTest, 0)
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv != nil || !strings.HasPrefix(function.Name.Name, "TestGolden_") {
			continue
		}
		test := goldenTest{
			function: function.Name.Name,
		}
		calls := 0
		optionSet := make(map[string]struct{})
		collectOption := func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok {
				if name := callName(call.Fun); strings.HasPrefix(name, "With") {
					optionSet[name] = struct{}{}
				}
			}
			return true
		}
		ast.Inspect(function.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			collectOption(call)
			if id, ok := call.Fun.(*ast.Ident); ok && fixtures[id.Name] != nil {
				ast.Inspect(fixtures[id.Name], collectOption)
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != "AssertGolden" || len(call.Args) < 2 {
				return true
			}
			name, ok := goldenName(call.Args[1])
			if !ok {
				return true
			}
			calls++
			test.name = name
			return true
		})
		if calls != 1 {
			test.name = ""
		}
		for option := range optionSet {
			test.options = append(test.options, option)
		}
		slices.Sort(test.options)
		tests = append(tests, test)
	}
	return tests, nil
}

func callName(expression ast.Expr) string {
	switch value := expression.(type) {
	case *ast.Ident:
		return value.Name
	case *ast.SelectorExpr:
		return value.Sel.Name
	default:
		return ""
	}
}

func goldenName(expression ast.Expr) (string, bool) {
	literal, ok := expression.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}
	name, err := strconv.Unquote(literal.Value)
	return name, err == nil
}

func readGoldenFiles(directory string) ([]string, map[[sha256.Size]byte][]string, error) {
	paths, err := filepath.Glob(filepath.Join(directory, "*.txt"))
	if err != nil {
		return nil, nil, err
	}
	names := make([]string, 0, len(paths))
	hashes := make(map[[sha256.Size]byte][]string)
	for _, path := range paths {
		// #nosec G304,G703 -- paths come from the requested package's testdata glob.
		contents, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, err
		}
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		names = append(names, name)
		hash := sha256.Sum256(contents)
		hashes[hash] = append(hashes[hash], name)
	}
	slices.Sort(names)
	return names, hashes, nil
}

func parseOptionNames(path string) ([]string, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, path, nil, 0)
	if err != nil {
		return nil, err
	}
	options := make([]string, 0)
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && function.Recv == nil && strings.HasPrefix(function.Name.Name, "With") {
			options = append(options, function.Name.Name)
		}
	}
	slices.Sort(options)
	return options, nil
}

func resolveDuplicates(hashes map[[sha256.Size]byte][]string) []duplicate {
	result := make([]duplicate, 0)
	for _, names := range hashes {
		if len(names) < 2 {
			continue
		}
		slices.Sort(names)
		result = append(result, duplicate{names: names})
	}
	sort.Slice(result, func(i, j int) bool {
		return strings.Join(result[i].names, "\x00") < strings.Join(result[j].names, "\x00")
	})
	return result
}

func resolveUncoveredPairs(options []string, tests []goldenTest) []string {
	covered := make(map[string]struct{})
	for _, test := range tests {
		for left := 0; left < len(test.options); left++ {
			for right := left + 1; right < len(test.options); right++ {
				covered[test.options[left]+" + "+test.options[right]] = struct{}{}
			}
		}
	}
	uncovered := make([]string, 0)
	for left := range options {
		for right := left + 1; right < len(options); right++ {
			pair := options[left] + " + " + options[right]
			if _, ok := covered[pair]; !ok {
				uncovered = append(uncovered, pair)
			}
		}
	}
	return uncovered
}

func countCalls(tests []goldenTest) int {
	count := 0
	for _, test := range tests {
		if test.name != "" {
			count++
		}
	}
	return count
}

func writeItems(w io.Writer, label string, items []string) {
	for _, item := range items {
		_, _ = fmt.Fprintf(w, "%s: %s\n", label, item)
	}
}
