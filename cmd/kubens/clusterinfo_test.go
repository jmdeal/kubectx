// Copyright 2021 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import "testing"

func Test_formatNamespaceOption(t *testing.T) {
	tests := []struct {
		name string
		ns   string
		arn  string
		want string
	}{
		{name: "no arn", ns: "ns1", arn: "", want: "ns1"},
		{name: "with arn", ns: "ns1", arn: "arn:aws:eks:us-west-2:0:cluster/demo",
			want: "ns1 [arn:aws:eks:us-west-2:0:cluster/demo]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Colors are disabled by default in tests (no force-color env), so
			// the output is plain and comparable.
			if got := formatNamespaceOption(tt.ns, tt.arn); got != tt.want {
				t.Errorf("formatNamespaceOption(%q, %q) = %q, want %q", tt.ns, tt.arn, got, tt.want)
			}
		})
	}
}

func Test_nsFromOption(t *testing.T) {
	tests := []struct {
		option string
		want   string
	}{
		{option: "ns1", want: "ns1"},
		{option: "ns1 [arn:aws:eks:us-west-2:0:cluster/demo]", want: "ns1"},
		{option: "aa3f9325-caae-4899-9610-3a46336e6fc1 [arn:aws:eks:us-west-2:1:cluster/x]",
			want: "aa3f9325-caae-4899-9610-3a46336e6fc1"},
	}
	for _, tt := range tests {
		t.Run(tt.option, func(t *testing.T) {
			if got := nsFromOption(tt.option); got != tt.want {
				t.Errorf("nsFromOption(%q) = %q, want %q", tt.option, got, tt.want)
			}
		})
	}
}

func Test_nsFromOption_roundtrip(t *testing.T) {
	cases := []struct{ ns, arn string }{
		{"ns1", ""},
		{"ns1", "arn:aws:eks:us-west-2:0:cluster/demo"},
	}
	for _, c := range cases {
		if got := nsFromOption(formatNamespaceOption(c.ns, c.arn)); got != c.ns {
			t.Errorf("roundtrip ns=%q arn=%q = %q, want %q", c.ns, c.arn, got, c.ns)
		}
	}
}
