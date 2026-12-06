package render

import (
	"fmt"
	"strings"

	"github.com/google/go-github/v93/github"
)

// SBOMPackageFieldGetter defines a function to get a field value from github.SBOMPackage
// This struct manages getter functions for each header
type SBOMPackageFieldGetter func(pkg *github.RepoDependencies) string
type SBOMPackageFieldGetters struct {
	Func map[string]SBOMPackageFieldGetter
}

func NewSBOMPackageFieldGetters() *SBOMPackageFieldGetters {
	return &SBOMPackageFieldGetters{
		Func: map[string]SBOMPackageFieldGetter{
			"PACKAGE": func(pkg *github.RepoDependencies) string {
				names := strings.Split(ToString(pkg.Name), ":")
				if len(names) > 1 {
					return names[0]
				}
				return ""
			},
			"NAME": func(pkg *github.RepoDependencies) string {
				name := ToString(pkg.Name)
				names := strings.Split(name, ":")
				if len(names) > 1 {
					return names[1]
				}
				return name
			},
			"VERSION": func(pkg *github.RepoDependencies) string {
				return ToString(pkg.VersionInfo)
			},
			"ID": func(pkg *github.RepoDependencies) string {
				return ToString(pkg.SPDXID)
			},
			"DOWNLOADLOCATION": func(pkg *github.RepoDependencies) string {
				return ToString(pkg.DownloadLocation)
			},
			// Add more fields as needed
		},
	}
}

func (g *SBOMPackageFieldGetters) GetField(pkg *github.RepoDependencies, field string) string {
	field = strings.ToUpper(field)
	if getter, ok := g.Func[field]; ok {
		return getter(pkg)
	}
	return ""
}

func (r *Renderer) RenderRepositoryDependencies(deps []*github.RepoDependencies, headers []string) error {
	if r.exporter != nil {
		return r.RenderExportedData(deps)
	}
	if deps == nil {
		return nil
	}

	if len(headers) == 0 {
		headers = []string{"Package", "Name", "Version"}
	}
	getter := NewSBOMPackageFieldGetters()
	table := r.newTableWriter(headers)
	for _, pkg := range deps {
		row := make([]string, len(headers))
		for i, header := range headers {
			row[i] = getter.GetField(pkg, header)
		}
		table.Append(row)
	}
	return table.Render()
}

// RenderSBOMPackages renders SBOM packages with custom headers
func (r *Renderer) RenderSBOMPackages(sbom *github.SBOM, headers []string) error {
	if r.exporter != nil {
		return r.RenderExportedData(sbom)
	}
	if sbom == nil {
		return nil
	}
	return r.RenderRepositoryDependencies(sbom.SBOM.Packages, headers)
}

// RenderSBOMPackagesVersionList renders SBOM packages with version list
func (r *Renderer) RenderSBOMPackagesVersionList(sbom *github.SBOM) error {
	if r.exporter != nil {
		return r.RenderExportedData(sbom)
	}

	if sbom == nil {
		return nil
	}
	packages := []string{}
	for _, pkg := range sbom.SBOM.Packages {
		name := ToString(pkg.Name)
		version := ToString(pkg.VersionInfo)
		// Skip packages with missing name or version
		if name == "" || version == "" {
			continue
		}

		// Use the part after ":" if present, otherwise fall back to the full name
		parts := strings.SplitN(name, ":", 2)
		pkgName := parts[len(parts)-1]

		packages = append(packages, fmt.Sprintf("%s@%s", pkgName, version))
	}
	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(strings.Join(packages, "\n"))
	})
}

type SBOMInfoFieldGetter func(pkg *github.SBOMInfo) string
type SBOMInfoFieldGetters struct {
	Func map[string]SBOMInfoFieldGetter
}

func NewSBOMInfoFieldGetters() *SBOMInfoFieldGetters {
	return &SBOMInfoFieldGetters{
		Func: map[string]SBOMInfoFieldGetter{
			"NAME": func(info *github.SBOMInfo) string {
				return ToString(info.Name)
			},
			"SPDXVERSION": func(info *github.SBOMInfo) string {
				return ToString(info.SPDXVersion)
			},
			"SPDXID": func(info *github.SBOMInfo) string {
				return ToString(info.SPDXID)
			},
			// Add more fields as needed
		},
	}
}

func (g *SBOMInfoFieldGetters) GetField(info *github.SBOMInfo, field string) string {
	field = strings.ToUpper(field)
	if getter, ok := g.Func[field]; ok {
		return getter(info)
	}
	return ""
}

func (r *Renderer) RenderSBOMInfo(sbomInfo *github.SBOMInfo, headers []string) error {
	if r.exporter != nil {
		return r.RenderExportedData(sbomInfo)
	}

	if sbomInfo == nil {
		return nil
	}

	if len(headers) == 0 {
		headers = []string{"Name", "SPDXVersion", "SPDXID"}
	}
	getter := NewSBOMInfoFieldGetters()
	table := r.newTableWriter(headers)
	row := make([]string, len(headers))
	for i, header := range headers {
		row[i] = getter.GetField(sbomInfo, header)
	}
	table.Append(row)
	return table.Render()
}

// RenderMultipleSBOMPackages renders packages from multiple SBOMs, displaying each SBOM's name followed by its packages
func (r *Renderer) RenderMultipleSBOMPackages(sboms []*github.SBOM, headers []string) error {
	if r.exporter != nil {
		return r.RenderExportedData(sboms)
	}
	var err error
	for _, sbom := range sboms {
		if sbom == nil || sbom.SBOM == nil {
			// skip SBOM entries that do not contain valid SBOM metadata
			continue
		}
		r.writeLine(ToString(sbom.SBOM.Name))
		if renderErr := r.RenderSBOMPackages(sbom, headers); renderErr != nil && err == nil {
			err = renderErr
		}
	}
	return err
}
