// Copyright 2019 Altinity Ltd and/or its affiliates. All rights reserved.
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

package clickhouse

import (
	"testing"

	"github.com/altinity/clickhouse-operator/pkg/metrics/clickhouse/filters"
)

func TestAppendMetricRowDropsExcludedNames(t *testing.T) {
	f := &MetricsFetcher{
		metricsFilter: filters.NewRegexp([]string{
			`^metric\.(OS.*CPU[0-9]+|CPUFrequencyMHz_[0-9]+)$`,
		}),
	}
	var data Table

	f.appendMetricRow(&data, "metric.OSUserTimeCPU12", "1", "", "gauge")
	f.appendMetricRow(&data, "metric.CPUFrequencyMHz_0", "2400", "", "gauge")
	f.appendMetricRow(&data, "metric.Query", "3", "", "gauge")
	f.appendMetricRow(&data, "event.Query", "10", "", "counter")

	if len(data) != 2 {
		t.Fatalf("kept %d rows, want 2 (excluded per-CPU OS metrics)", len(data))
	}
	if data[0][0] != "metric.Query" || data[1][0] != "event.Query" {
		t.Fatalf("unexpected kept rows: %v", data)
	}
}

func TestAppendMetricRowKeepsAllWhenFilterNil(t *testing.T) {
	f := &MetricsFetcher{}
	var data Table

	f.appendMetricRow(&data, "metric.OSUserTimeCPU12", "1", "", "gauge")
	f.appendMetricRow(&data, "metric.Query", "3", "", "gauge")

	if len(data) != 2 {
		t.Fatalf("kept %d rows, want 2 when filter is nil", len(data))
	}
}
