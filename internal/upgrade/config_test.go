package upgrade

import (
	"testing"

	"github.com/onsi/gomega"
	"github.com/suse/elemental/v3/pkg/manifest/api"
	"github.com/suse/elemental/v3/pkg/manifest/api/core"
	"github.com/suse/elemental/v3/pkg/manifest/api/solution"
	"github.com/suse/elemental/v3/pkg/manifest/resolver"
	"k8s.io/apimachinery/pkg/types"
)

func TestNewConfigMarksCoreChartsAsNotInstallableWhenSolutionExtensionExists(t *testing.T) {
	g := gomega.NewWithT(t)

	config, err := NewConfig(resolvedManifestWithCharts(
		[]*api.HelmChart{{Chart: "metallb", Version: "1.0.0", Namespace: "metallb-system"}},
		[]*api.HelmChart{{Chart: "docs", Version: "5.1.0", Namespace: "docs"}},
	), "5.1.0", types.NamespacedName{Name: "release", Namespace: "elm-system"}, nil, nil)

	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(config.HelmCharts.CanInstallAbsentChart("metallb")).To(gomega.BeFalse())
	g.Expect(config.HelmCharts.CanInstallAbsentChart("docs")).To(gomega.BeTrue())
}

func TestNewConfigMarksCoreOnlyChartsAsNotInstallable(t *testing.T) {
	g := gomega.NewWithT(t)

	config, err := NewConfig(resolvedManifestWithCharts(
		[]*api.HelmChart{{Chart: "metallb", Version: "1.0.0", Namespace: "metallb-system"}},
		nil,
	), "1.0.0", types.NamespacedName{Name: "release", Namespace: "elm-system"}, nil, nil)

	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(config.HelmCharts.CanInstallAbsentChart("metallb")).To(gomega.BeFalse())
}

func TestHelmChartConfigDefaultsUnknownInstallPolicyToInstallable(t *testing.T) {
	g := gomega.NewWithT(t)

	config := &HelmChartConfig{}

	g.Expect(config.CanInstallAbsentChart("docs")).To(gomega.BeTrue())
}

func resolvedManifestWithCharts(coreCharts, solutionCharts []*api.HelmChart) *resolver.ResolvedManifest {
	manifest := &resolver.ResolvedManifest{
		CorePlatform: &core.ReleaseManifest{
			Components: core.Components{
				OperatingSystem: &core.OperatingSystem{Image: core.Image{Base: "registry.example.com/os:1.0.0", ISO: "registry.example.com/os.iso"}},
				Kubernetes:      &core.Kubernetes{Image: "registry.example.com/rke2:1.0.0", Version: "1.0.0"},
				Helm:            &api.Helm{Charts: coreCharts},
			},
		},
	}
	if solutionCharts != nil {
		manifest.SolutionExtension = &solution.ReleaseManifest{
			CorePlatform: &solution.CorePlatform{Image: "registry.example.com/core:1.0.0"},
			Components: solution.Components{
				Helm: &api.Helm{Charts: solutionCharts},
			},
		}
	}
	return manifest
}
