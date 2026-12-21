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
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestAPISetupConcealValueWirePresence(t *testing.T) {
	enabled, disabled := true, false
	values := []struct {
		name   string
		value  *bool
		member string
		wire   string
	}{
		{name: "omitted"},
		{name: "enabled", value: &enabled, member: `,"concealValue":true`, wire: "true"},
		{name: "disabled", value: &disabled, member: `,"concealValue":false`, wire: "false"},
	}
	operations := []struct {
		name   string
		method string
		path   string
		call   func(*ApiCheckV2Input) (*ApiCheckV2Response, *RequestDetails, error)
	}{
		{name: "create", method: http.MethodPost, path: "/v2/tests/api", call: func(input *ApiCheckV2Input) (*ApiCheckV2Response, *RequestDetails, error) {
			return testClient.CreateApiCheckV2(input)
		}},
		{name: "update", method: http.MethodPut, path: "/v2/tests/api/41", call: func(input *ApiCheckV2Input) (*ApiCheckV2Response, *RequestDetails, error) {
			return testClient.UpdateApiCheckV2(41, input)
		}},
		{name: "get", method: http.MethodGet, path: "/v2/tests/api/41", call: func(_ *ApiCheckV2Input) (*ApiCheckV2Response, *RequestDetails, error) {
			return testClient.GetApiCheckV2(41)
		}},
	}

	for _, operation := range operations {
		for _, value := range values {
			t.Run(operation.name+"/"+value.name, func(t *testing.T) {
				setup()
				defer teardown()
				testMux.HandleFunc(operation.path, func(w http.ResponseWriter, r *http.Request) {
					testMethod(t, r, operation.method)
					if operation.method != http.MethodGet {
						body, err := io.ReadAll(r.Body)
						if err != nil {
							t.Fatal(err)
						}
						var request struct {
							Test struct {
								Requests []struct {
									Setup []map[string]json.RawMessage `json:"setup"`
								} `json:"requests"`
							} `json:"test"`
						}
						if err := json.Unmarshal(body, &request); err != nil {
							t.Fatal(err)
						}
						if len(request.Test.Requests) != 1 || len(request.Test.Requests[0].Setup) != 1 {
							t.Fatal("expected one request with one setup step")
						}
						raw, present := request.Test.Requests[0].Setup[0]["concealValue"]
						if present != (value.value != nil) || string(raw) != value.wire {
							t.Errorf("concealValue present=%t value=%s, want present=%t value=%s", present, raw, value.value != nil, value.wire)
						}
					}
					_, _ = fmt.Fprintf(w, `{"test":{"requests":[{"setup":[{"type":"save","variable":"example","value":"sample"%s}]}]}}`, value.member)
				})

				input := &ApiCheckV2Input{}
				input.Test.Requests = []Requests{{Setup: []Setup{{Type: "save", Variable: "example", Value: "sample", ConcealValue: value.value}}}}
				response, _, err := operation.call(input)
				if err != nil {
					t.Fatal(err)
				}
				if response == nil || len(response.Test.Requests) != 1 || len(response.Test.Requests[0].Setup) != 1 {
					t.Fatal("expected one response request with one setup step")
				}
				got := response.Test.Requests[0].Setup[0].ConcealValue
				if value.value == nil {
					if got != nil {
						t.Fatal("concealValue must remain nil when absent")
					}
				} else if got == nil || *got != *value.value {
					t.Fatalf("concealValue = %v, want present %t", got, *value.value)
				}
			})
		}
	}
}
