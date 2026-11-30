// Copyright 2026 Splunk, Inc.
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

package syntheticsclientv2

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestHTTPCheckCaptureHeadersAndBodiesRequestSerialization(t *testing.T) {
	values := []struct {
		name    string
		value   *bool
		present bool
		want    string
	}{
		{name: "omitted"},
		{name: "enabled", value: captureHeadersAndBodiesBool(true), present: true, want: "true"},
		{name: "disabled", value: captureHeadersAndBodiesBool(false), present: true, want: "false"},
	}
	operations := []struct {
		name   string
		method string
		path   string
		call   func(*bool) error
	}{
		{
			name:   "create",
			method: http.MethodPost,
			path:   "/tests/http",
			call: func(value *bool) error {
				input := HttpCheckV2Input{}
				input.Test.CaptureHeadersAndBodies = value
				_, _, err := testClient.CreateHttpCheckV2(&input)
				return err
			},
		},
		{
			name:   "create nullable port",
			method: http.MethodPost,
			path:   "/tests/http",
			call: func(value *bool) error {
				input := HttpCheckV2InputWithNullablePort{}
				input.Test.CaptureHeadersAndBodies = value
				_, _, err := testClient.CreateHttpCheckV2WithNullablePort(&input)
				return err
			},
		},
		{
			name:   "update",
			method: http.MethodPut,
			path:   "/tests/http/41",
			call: func(value *bool) error {
				input := HttpCheckV2Input{}
				input.Test.CaptureHeadersAndBodies = value
				_, _, err := testClient.UpdateHttpCheckV2(41, &input)
				return err
			},
		},
		{
			name:   "update nullable port",
			method: http.MethodPut,
			path:   "/tests/http/41",
			call: func(value *bool) error {
				input := HttpCheckV2InputWithNullablePort{}
				input.Test.CaptureHeadersAndBodies = value
				_, _, err := testClient.UpdateHttpCheckV2WithNullablePort(41, &input)
				return err
			},
		},
	}

	for _, operation := range operations {
		for _, value := range values {
			t.Run(operation.name+"/"+value.name, func(t *testing.T) {
				setup()
				defer teardown()

				testMux.HandleFunc(operation.path, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != operation.method {
						t.Errorf("request method = %s, want %s", r.Method, operation.method)
					}
					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Fatal(err)
					}
					var request struct {
						Test map[string]json.RawMessage `json:"test"`
					}
					if err := json.Unmarshal(body, &request); err != nil {
						t.Fatalf("decode request body: %v", err)
					}
					raw, present := request.Test["captureHeadersAndBodies"]
					if present != value.present {
						t.Errorf("captureHeadersAndBodies present = %t, want %t (body %s)", present, value.present, body)
					}
					if present && string(raw) != value.want {
						t.Errorf("captureHeadersAndBodies = %s, want %s", raw, value.want)
					}
					_, _ = io.WriteString(w, `{"test":{}}`)
				})

				if err := operation.call(value.value); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestHTTPCheckCaptureHeadersAndBodiesResponsePresence(t *testing.T) {
	responses := []struct {
		name string
		body string
		want *bool
	}{
		{name: "omitted", body: `{"test":{}}`},
		{name: "enabled", body: `{"test":{"captureHeadersAndBodies":true}}`, want: captureHeadersAndBodiesBool(true)},
		{name: "disabled", body: `{"test":{"captureHeadersAndBodies":false}}`, want: captureHeadersAndBodiesBool(false)},
	}
	getters := []struct {
		name string
		call func() (*bool, error)
	}{
		{
			name: "standard port",
			call: func() (*bool, error) {
				response, _, err := testClient.GetHttpCheckV2(42)
				if err != nil {
					return nil, err
				}
				return response.Test.CaptureHeadersAndBodies, nil
			},
		},
		{
			name: "nullable port",
			call: func() (*bool, error) {
				response, _, err := testClient.GetHttpCheckV2WithNullablePort(42)
				if err != nil {
					return nil, err
				}
				return response.Test.CaptureHeadersAndBodies, nil
			},
		},
	}

	for _, getter := range getters {
		for _, response := range responses {
			t.Run(getter.name+"/"+response.name, func(t *testing.T) {
				setup()
				defer teardown()
				testMux.HandleFunc("/tests/http/42", func(w http.ResponseWriter, _ *http.Request) {
					_, _ = io.WriteString(w, response.body)
				})

				got, err := getter.call()
				if err != nil {
					t.Fatal(err)
				}
				if response.want == nil {
					if got != nil {
						t.Fatalf("captureHeadersAndBodies = %t, want absent", *got)
					}
					return
				}
				if got == nil || *got != *response.want {
					t.Fatalf("captureHeadersAndBodies = %v, want %t", got, *response.want)
				}
			})
		}
	}
}

func captureHeadersAndBodiesBool(value bool) *bool {
	return &value
}
