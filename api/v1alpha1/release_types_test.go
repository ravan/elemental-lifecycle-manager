package v1alpha1

import (
	"os"
	"testing"

	"github.com/onsi/gomega"
	"gopkg.in/yaml.v3"
)

func TestReleaseChartValuesFromDeepCopy(t *testing.T) {
	g := gomega.NewWithT(t)

	in := &Release{
		Spec: ReleaseSpec{
			ChartValuesFrom: []ChartValuesFrom{{
				Chart: "rocket-chat",
				ValuesFrom: []ValueFromSource{{
					SecretRef: &SecretValueSource{
						Name: "runtime-values",
						Keys: []string{"values.yaml"},
					},
				}},
			}},
		},
	}

	out := in.DeepCopy()
	out.Spec.ChartValuesFrom[0].ValuesFrom[0].SecretRef.Keys[0] = "override.yaml"

	g.Expect(in.Spec.ChartValuesFrom[0].ValuesFrom[0].SecretRef.Keys).To(gomega.Equal([]string{"values.yaml"}))
	g.Expect(out.Spec.ChartValuesFrom[0].ValuesFrom[0].SecretRef.Keys).To(gomega.Equal([]string{"override.yaml"}))
}

func TestReleaseCRDSchemaContainsChartValuesFromValidation(t *testing.T) {
	g := gomega.NewWithT(t)

	raw, err := os.ReadFile("../../config/crd/bases/lifecycle.suse.com_releases.yaml")
	g.Expect(err).NotTo(gomega.HaveOccurred())

	var crd map[string]any
	g.Expect(yaml.Unmarshal(raw, &crd)).To(gomega.Succeed())

	spec := crd["spec"].(map[string]any)
	versions := spec["versions"].([]any)
	schema := versions[0].(map[string]any)["schema"].(map[string]any)
	openapi := schema["openAPIV3Schema"].(map[string]any)
	properties := openapi["properties"].(map[string]any)
	releaseSpec := properties["spec"].(map[string]any)["properties"].(map[string]any)
	chartValuesFrom := releaseSpec["chartValuesFrom"].(map[string]any)
	entry := chartValuesFrom["items"].(map[string]any)
	entryProps := entry["properties"].(map[string]any)
	valuesFrom := entryProps["valuesFrom"].(map[string]any)
	source := valuesFrom["items"].(map[string]any)
	secretRef := source["properties"].(map[string]any)["secretRef"].(map[string]any)
	secretProps := secretRef["properties"].(map[string]any)

	g.Expect(entry["required"]).To(gomega.ContainElements("chart", "valuesFrom"))
	g.Expect(entryProps["chart"].(map[string]any)["minLength"]).To(gomega.Equal(1))
	g.Expect(valuesFrom["minItems"]).To(gomega.Equal(1))
	g.Expect(source["x-kubernetes-validations"]).NotTo(gomega.BeEmpty())
	g.Expect(secretRef["required"]).To(gomega.ContainElements("name", "keys"))
	g.Expect(secretProps["name"].(map[string]any)["minLength"]).To(gomega.Equal(1))
	g.Expect(secretProps["keys"].(map[string]any)["minItems"]).To(gomega.Equal(1))
}
