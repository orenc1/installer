package kubevirt

import (
	"sigs.k8s.io/yaml"
)

func marshalYAML(obj interface{}) ([]byte, error) {
	return yaml.Marshal(obj)
}
