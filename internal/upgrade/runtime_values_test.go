package upgrade

import (
	"testing"

	"github.com/onsi/gomega"
	lifecyclev1alpha1 "github.com/suse/elemental-lifecycle-manager/api/v1alpha1"
	"github.com/suse/elemental/v3/pkg/manifest/api"
)

func TestApplyRuntimeValueSourcesMapsReleaseSourcesByChart(t *testing.T) {
	g := gomega.NewWithT(t)
	config := &HelmChartConfig{Charts: []*api.HelmChart{{Chart: "rocket-chat"}}}

	err := ApplyRuntimeValueSources(config, []lifecyclev1alpha1.ChartValuesFrom{{
		Chart: "rocket-chat",
		ValuesFrom: []lifecyclev1alpha1.ValueFromSource{{
			SecretRef: &lifecyclev1alpha1.SecretValueSource{Name: "runtime-values", Keys: []string{"values.yaml"}},
		}},
	}})

	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(config.RuntimeValueSources).To(gomega.Equal(map[string][]RuntimeValueSource{
		"rocket-chat": {{SecretRef: &SecretRuntimeValueSource{Name: "runtime-values", Keys: []string{"values.yaml"}}}},
	}))
}

func TestApplyRuntimeValueSourcesConcatenatesRepeatedChartEntriesInSpecOrder(t *testing.T) {
	g := gomega.NewWithT(t)
	config := &HelmChartConfig{Charts: []*api.HelmChart{{Chart: "rocket-chat"}}}

	err := ApplyRuntimeValueSources(config, []lifecyclev1alpha1.ChartValuesFrom{
		{Chart: "rocket-chat", ValuesFrom: []lifecyclev1alpha1.ValueFromSource{{SecretRef: &lifecyclev1alpha1.SecretValueSource{Name: "base", Keys: []string{"base.yaml"}}}}},
		{Chart: "rocket-chat", ValuesFrom: []lifecyclev1alpha1.ValueFromSource{{SecretRef: &lifecyclev1alpha1.SecretValueSource{Name: "override", Keys: []string{"override.yaml"}}}}},
	})

	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(config.RuntimeValueSources["rocket-chat"]).To(gomega.Equal([]RuntimeValueSource{
		{SecretRef: &SecretRuntimeValueSource{Name: "base", Keys: []string{"base.yaml"}}},
		{SecretRef: &SecretRuntimeValueSource{Name: "override", Keys: []string{"override.yaml"}}},
	}))
}

func TestApplyRuntimeValueSourcesFailsUnknownChartWithDeterministicMessage(t *testing.T) {
	g := gomega.NewWithT(t)
	config := &HelmChartConfig{Charts: []*api.HelmChart{{Chart: "postgresql"}, {Chart: "rocket-chat"}}}

	err := ApplyRuntimeValueSources(config, []lifecyclev1alpha1.ChartValuesFrom{{
		Chart: "missing",
		ValuesFrom: []lifecyclev1alpha1.ValueFromSource{{
			SecretRef: &lifecyclev1alpha1.SecretValueSource{Name: "runtime-values", Keys: []string{"values.yaml"}},
		}},
	}})

	g.Expect(err).To(gomega.MatchError(`Runtime value source targets unknown chart "missing"; available charts: postgresql, rocket-chat`))
}

func TestApplyRuntimeValueSourcesCopiesKeysWithoutAliasingReleaseSpec(t *testing.T) {
	g := gomega.NewWithT(t)
	entries := []lifecyclev1alpha1.ChartValuesFrom{{
		Chart: "rocket-chat",
		ValuesFrom: []lifecyclev1alpha1.ValueFromSource{{
			SecretRef: &lifecyclev1alpha1.SecretValueSource{Name: "runtime-values", Keys: []string{"values.yaml"}},
		}},
	}}
	config := &HelmChartConfig{Charts: []*api.HelmChart{{Chart: "rocket-chat"}}}

	g.Expect(ApplyRuntimeValueSources(config, entries)).To(gomega.Succeed())
	config.RuntimeValueSources["rocket-chat"][0].SecretRef.Keys[0] = "changed.yaml"

	g.Expect(entries[0].ValuesFrom[0].SecretRef.Keys).To(gomega.Equal([]string{"values.yaml"}))
}
