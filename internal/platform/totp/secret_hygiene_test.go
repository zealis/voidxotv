package totp

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var totpSecretLiteralPattern = regexp.MustCompile(`^[A-Za-z2-7]{32}$`)

type secretLocation struct {
	path string
	line int
}

func TestNoHardcodedTOTPSecrets(t *testing.T) {
	root := filepath.Join("..", "..", "..", "internal")
	findings, err := findHardcodedTOTPSecrets(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) > 0 {
		locations := make([]string, 0, len(findings))
		for _, finding := range findings {
			locations = append(locations, fmt.Sprintf("%s:%d", filepath.ToSlash(finding.path), finding.line))
		}
		t.Fatalf("hardcoded TOTP secret literals found: %s", strings.Join(locations, ", "))
	}
}

func TestFindHardcodedTOTPSecrets(t *testing.T) {
	root := t.TempDir()
	source := `package fixture

func first() {
	secret := "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
}

func second() {
	var secret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
}

func safe() {
	secret := "MFRGGZDFMZTWQ2LK"
	token := "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
}
`
	if err := os.WriteFile(filepath.Join(root, "renamed.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	findings, err := findHardcodedTOTPSecrets(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 2 {
		t.Fatalf("findings=%d expected=2", len(findings))
	}
	if findings[0].line != 4 || findings[1].line != 8 {
		t.Fatalf("finding lines=%d,%d expected=4,8", findings[0].line, findings[1].line)
	}
}

func findHardcodedTOTPSecrets(root string) ([]secretLocation, error) {
	var findings []secretLocation
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch statement := node.(type) {
			case *ast.AssignStmt:
				if statement.Tok != token.DEFINE && statement.Tok != token.ASSIGN {
					return true
				}
				for index, lhs := range statement.Lhs {
					identifier, ok := lhs.(*ast.Ident)
					if !ok || identifier.Name != "secret" || index >= len(statement.Rhs) {
						continue
					}
					if isTOTPSecretLiteral(statement.Rhs[index]) {
						findings = append(findings, secretLocation{path: path, line: fset.Position(statement.Pos()).Line})
					}
				}
			case *ast.ValueSpec:
				for index, name := range statement.Names {
					if name.Name != "secret" || index >= len(statement.Values) {
						continue
					}
					if isTOTPSecretLiteral(statement.Values[index]) {
						findings = append(findings, secretLocation{path: path, line: fset.Position(statement.Pos()).Line})
					}
				}
			}
			return true
		})
		return nil
	})
	return findings, err
}

func isTOTPSecretLiteral(expression ast.Expr) bool {
	literal, ok := ast.Unparen(expression).(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return false
	}
	value, err := strconv.Unquote(literal.Value)
	return err == nil && totpSecretLiteralPattern.MatchString(value)
}
