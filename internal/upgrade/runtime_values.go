package upgrade

import (
	"fmt"
	"slices"
	"strings"

	lifecyclev1alpha1 "github.com/suse/elemental-lifecycle-manager/api/v1alpha1"
)

// RuntimeValueSourceError reports invalid runtime value source wiring.
type RuntimeValueSourceError struct {
	Message string
}

func (e *RuntimeValueSourceError) Error() string {
	return e.Message
}

// ApplyRuntimeValueSources compiles Release runtime values into chart-keyed Helm upgrade config.
func ApplyRuntimeValueSources(config *HelmChartConfig, entries []lifecyclev1alpha1.ChartValuesFrom) error {
	if config == nil || len(entries) == 0 {
		return nil
	}

	available := make([]string, 0, len(config.Charts))
	known := make(map[string]struct{}, len(config.Charts))
	for _, chart := range config.Charts {
		name := chart.GetName()
		available = append(available, name)
		known[name] = struct{}{}
	}
	slices.Sort(available)

	if config.RuntimeValueSources == nil {
		config.RuntimeValueSources = map[string][]RuntimeValueSource{}
	}

	for _, entry := range entries {
		if _, ok := known[entry.Chart]; !ok {
			return &RuntimeValueSourceError{Message: fmt.Sprintf(
				"Runtime value source targets unknown chart %q; available charts: %s",
				entry.Chart,
				strings.Join(available, ", "),
			)}
		}

		for _, source := range entry.ValuesFrom {
			if source.SecretRef == nil {
				continue
			}
			config.RuntimeValueSources[entry.Chart] = append(config.RuntimeValueSources[entry.Chart], RuntimeValueSource{
				SecretRef: &SecretRuntimeValueSource{
					Name: source.SecretRef.Name,
					Keys: slices.Clone(source.SecretRef.Keys),
				},
			})
		}
	}

	return nil
}
