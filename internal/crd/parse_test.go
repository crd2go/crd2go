// Copyright 2025 MongoDB Inc
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package crd

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apiextensions-api/pkg/apis/apiextensions/v1"
)

func TestParseCRD(t *testing.T) {
	var noErr error

	tests := map[string]struct {
		scanner     *bufio.Scanner
		expectedCrd *v1.CustomResourceDefinition
		expectedErr error
	}{
		"valid CRD": {
			scanner:     bufio.NewScanner(strings.NewReader(validCRDManifest(t))),
			expectedCrd: validCRDObject(t),
		},
		"not a CRD": {
			scanner:     bufio.NewScanner(strings.NewReader("apiVersion: autoscaling/__internal\nkind: Scale\nmetadata:\n  name: test-scale\n")),
			expectedErr: fmt.Errorf("unexpected kind %q: %w", "Scale", noErr),
		},
		"empty input": {
			scanner:     bufio.NewScanner(strings.NewReader("")),
			expectedErr: io.EOF,
		},
		"only comments": {
			scanner:     bufio.NewScanner(strings.NewReader("# This is a comment\n# Another comment line\n")),
			expectedErr: io.EOF,
		},
		"multiple CRDs, returns first": {
			scanner:     bufio.NewScanner(strings.NewReader(validCRDManifest(t) + "---\n" + validCRDManifest(t))),
			expectedCrd: validCRDObject(t),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := ParseCRD(tt.scanner)
			assert.Equal(t, tt.expectedErr, err)
			assert.Equal(t, tt.expectedCrd, got)
		})
	}
}

func validCRDManifest(t *testing.T) string {
	t.Helper()

	return `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: tests.example.com
spec:
  group: example.com
  names:
    kind: Test
    plural: tests
    singular: test
  scope: Namespaced
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                field1:
                  type: string
  storedVersions: ["v1"]
`
}

func validCRDObject(t *testing.T) *v1.CustomResourceDefinition {
	t.Helper()

	return &v1.CustomResourceDefinition{
		Name: "tests.example.com",
		Spec: v1.CustomResourceDefinitionSpec{
			Group: "example.com",
			Names: v1.CustomResourceDefinitionNames{
				Kind:     "Test",
				Plural:   "tests",
				Singular: "test",
			},
			Scope: "Namespaced",
			Versions: []v1.CustomResourceDefinitionVersion{
				{
					Name:    "v1",
					Served:  true,
					Storage: true,
					Schema: &v1.CustomResourceValidation{
						OpenAPIV3Schema: &v1.JSONSchemaProps{
							Type: "object",
							Properties: map[string]v1.JSONSchemaProps{
								"spec": {
									Type: "object",
									Properties: map[string]v1.JSONSchemaProps{
										"field1": {
											Type: "string",
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}
