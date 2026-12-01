package load

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const packageFile = "package.json"

type packageDeclaration struct {
	Base       string   `json:"base"`
	Extensions []string `json:"extends_schemas"`
}

func loadPackage(dir string, active map[string]bool) (*model.Package, []model.Finding) {
	pkg, findings := loadLocal(dir)
	if len(findings) != 0 && findings[0].File == "." {
		return pkg, findings
	}
	problem := func(file, message string) {
		findings = append(findings, model.Finding{File: file, Check: "load", Message: message})
	}
	manifest, err := os.ReadFile(filepath.Join(dir, packageFile))
	switch {
	case err == nil:
		pkg.Files = append(pkg.Files, packageFile)
		slices.Sort(pkg.Files)
		var declaration packageDeclaration
		if !decodePackageDeclaration(manifest, &declaration) {
			problem(packageFile, "expected a sibling base package path")
			break
		}
		source, err := filepath.EvalSymlinks(dir)
		if err != nil {
			problem(packageFile, "cannot resolve package directory")
			break
		}
		source, err = filepath.Abs(source)
		if err != nil {
			problem(packageFile, "cannot resolve package directory")
			break
		}
		if active[source] {
			problem(packageFile, "base package inheritance cycle")
			break
		}
		active[source] = true
		base, baseFindings := loadPackage(filepath.Join(dir, filepath.FromSlash(declaration.Base)), active)
		delete(active, source)
		for _, finding := range baseFindings {
			finding.File = inheritedPath(declaration.Base, finding.File)
			findings = append(findings, finding)
		}
		if len(baseFindings) == 0 {
			inherit(pkg, base, declaration, problem)
		}
	case !errors.Is(err, os.ErrNotExist):
		problem(packageFile, fileProblem(err, "package declaration"))
	}
	checkFixtures(pkg.Fixtures, problem)
	return pkg, findings
}

// BasePackageID returns the directory name of the declared sibling base, or
// an empty string when the package has no base declaration.
func BasePackageID(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, packageFile))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", errors.New(fileProblem(err, "package declaration"))
	}
	var declaration packageDeclaration
	if !decodePackageDeclaration(data, &declaration) {
		return "", errors.New("expected a sibling base package path")
	}
	return filepath.Base(filepath.FromSlash(declaration.Base)), nil
}

func decodePackageDeclaration(data []byte, declaration *packageDeclaration) bool {
	return json.Unmarshal(data, declaration) == nil && validBasePath(declaration.Base)
}

func validBasePath(path string) bool {
	parent, sibling := filepath.Split(filepath.FromSlash(path))
	return parent == ".."+string(filepath.Separator) && sibling != "." && filepath.IsLocal(sibling)
}

func inheritedPath(base, file string) string {
	return filepath.ToSlash(filepath.Join(base, file))
}

func inherit(pkg, base *model.Package, declaration packageDeclaration, problem func(string, string)) {
	extensions := make(map[string]bool, len(declaration.Extensions))
	for _, id := range declaration.Extensions {
		switch {
		case id != "urn:agent-bus:contract:vector:1":
			problem(packageFile, "only the vector schema can be extended")
		case extensions[id]:
			problem(packageFile, "duplicate schema extension declaration")
		case pkg.Schemas[id] == nil || base.Schemas[id] == nil:
			problem(packageFile, "schema extension requires both a local and a base definition")
		default:
			extensions[id] = true
		}
	}
	for id, schema := range base.Schemas {
		switch local := pkg.Schemas[id]; {
		case local == nil:
			inherited := *schema
			inherited.File = inheritedPath(declaration.Base, schema.File)
			pkg.Schemas[id] = &inherited
		case !extensions[id]:
			problem(local.File, fmt.Sprintf("duplicate inherited schema $id %q", id))
		}
	}
	for name, fixture := range base.Fixtures {
		if local := pkg.Fixtures[name]; local != nil {
			problem(local.File, fmt.Sprintf("duplicate inherited fixture %q", name))
			continue
		}
		inherited := *fixture
		inherited.File = inheritedPath(declaration.Base, fixture.File)
		pkg.Fixtures[name] = &inherited
		pkg.VectorDocs[inherited.File] = base.VectorDocs[fixture.File]
	}
	inheritCatalogue(pkg, base, problem)
}

func inheritCatalogue(pkg, base *model.Package, problem func(string, string)) {
	if pkg.Catalogue == nil || base.Catalogue == nil {
		return
	}
	for _, entry := range base.Catalogue.Codes {
		if _, exists := pkg.Catalogue.Code(entry.Code); exists {
			problem("catalogue.json", fmt.Sprintf("duplicate inherited catalogue code %q", entry.Code))
			continue
		}
		pkg.Catalogue.Codes = append(pkg.Catalogue.Codes, entry)
	}
	pkg.Catalogue.IndexCodes()

	warnings := make(map[string]bool, len(pkg.Catalogue.Warnings))
	for _, warning := range pkg.Catalogue.Warnings {
		warnings[warning.Code] = true
	}
	for _, warning := range base.Catalogue.Warnings {
		if warnings[warning.Code] {
			problem("catalogue.json", fmt.Sprintf("duplicate inherited catalogue warning %q", warning.Code))
			continue
		}
		pkg.Catalogue.Warnings = append(pkg.Catalogue.Warnings, warning)
	}
}

// DeclaredCodes returns the catalogue entries this package owns for coverage.
func DeclaredCodes(pkg *model.Package) ([]model.CodeEntry, error) {
	if pkg.Catalogue == nil {
		return nil, nil
	}
	if !slices.Contains(pkg.Files, packageFile) {
		return pkg.Catalogue.Codes, nil
	}
	data, err := os.ReadFile(filepath.Join(pkg.Root, "catalogue.json"))
	if err != nil {
		return nil, errors.New(fileProblem(err, "catalogue"))
	}
	var catalogue model.Catalogue
	if json.Unmarshal(data, &catalogue) != nil {
		return nil, errors.New("invalid catalogue")
	}
	return catalogue.Codes, nil
}
