// A Dagger module to check and report the licenses of Go dependencies using the go-licenses tool

package main

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"dagger/go-licenses/internal/dagger"
)

var envKeyRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type GoLicenses struct {
	// +private
	Ctr *dagger.Container
}

func New(
	// GoLicenses to use.
	// +optional
	// renovate: datasource=github-tags depName=google/go-licenses versioning=semver
	// +default="2.0.1"
	goLicensesVersion string,
	// +optional
	// renovate image: datasource=docker depName=golang versioning=docker
	// +default="golang:1.27.5-alpine"
	goImage string,
	// +optional
	ctr *dagger.Container,
) *GoLicenses {
	if ctr != nil {
		return &GoLicenses{
			Ctr: ctr,
		}
	}
	return &GoLicenses{
		Ctr: dag.Container().From(goImage).
			WithExec([]string{"go", "install",
				fmt.Sprintf("github.com/google/go-licenses/v2@v%v", goLicensesVersion)}),
	}
}

// GoLicenses runs go-licenses on the source directory, returning the resulting
// container.
//
// Example usage: dagger call go-licenses --source /path/to/your/repo --args check,./... --env-vars GOOS=linux,GOARCH=arm64 stdout
func (m *GoLicenses) GoLicenses(
	ctx context.Context,
	// The directory of the repository.
	source *dagger.Directory,
	// +optional
	// A list of arguments to pass to go-licenses.
	args []string,
	// +optional
	// Environment variables for go-licenses, as KEY=VALUE. They are set after
	// go-licenses is installed, so GOOS and GOARCH only affect the analysis.
	envVars []string,
) (*dagger.Container, error) {
	ctr := m.Ctr.
		WithMountedDirectory("/src", source).
		WithWorkdir("/src")
	for _, e := range envVars {
		k, v, ok := strings.Cut(e, "=")
		if !ok || !envKeyRegexp.MatchString(k) {
			return nil, fmt.Errorf("invalid env %q, want KEY=VALUE", e)
		}
		ctr = ctr.WithEnvVariable(k, v)
	}
	return ctr.WithExec(append([]string{"go-licenses"}, args...)), nil
}
