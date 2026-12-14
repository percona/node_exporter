// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build !notextfile

package perconacollector

import (
	"io"
	"log/slog"
	"maps"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"

	cl "github.com/prometheus/node_exporter/collector"
)

// registryCollector adapts a node_exporter collector to prometheus.Collector.
// It describes nothing, so the registry treats it as unchecked, as node_exporter
// does with the metrics its collectors create while collecting.
type registryCollector struct {
	collector cl.Collector
}

func (c registryCollector) Describe(chan<- *prometheus.Desc) {}

func (c registryCollector) Collect(ch chan<- prometheus.Metric) {
	_ = c.collector.Update(ch)
}

func gather(t *testing.T, collectors ...cl.Collector) map[string]*dto.MetricFamily {
	t.Helper()
	reg := prometheus.NewRegistry()
	for _, c := range collectors {
		if err := reg.Register(registryCollector{c}); err != nil {
			t.Fatal(err)
		}
	}
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("gathering metrics failed: %v", err)
	}
	byName := make(map[string]*dto.MetricFamily, len(families))
	for _, mf := range families {
		byName[mf.GetName()] = mf
	}
	return byName
}

// scrapeErrors returns node_textfile_scrape_error values by their resolution
// label, with "" for a series that has no labels.
func scrapeErrors(t *testing.T, families map[string]*dto.MetricFamily) map[string]float64 {
	t.Helper()
	mf, ok := families["node_textfile_scrape_error"]
	if !ok {
		t.Fatal("node_textfile_scrape_error was not collected")
	}
	values := map[string]float64{}
	for _, m := range mf.GetMetric() {
		resolution := ""
		for _, l := range m.GetLabel() {
			if l.GetName() != "resolution" {
				t.Fatalf("unexpected label %q on node_textfile_scrape_error", l.GetName())
			}
			resolution = l.GetValue()
		}
		if _, dup := values[resolution]; dup {
			t.Fatalf("node_textfile_scrape_error collected twice for resolution %q", resolution)
		}
		values[resolution] = m.GetGauge().GetValue()
	}
	return values
}

func TestResolutionTextFileCollectorLabelsScrapeError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	families := gather(t, newResolutionTextFileCollector(logger, "fixtures/textfile/good", "hr"))
	if got, want := scrapeErrors(t, families), map[string]float64{"hr": 0}; !maps.Equal(got, want) {
		t.Errorf("node_textfile_scrape_error: got %v, want %v", got, want)
	}

	// Metrics read from text files pass through unchanged.
	mf, ok := families["percona_test_metric"]
	if !ok || len(mf.GetMetric()) != 1 {
		t.Fatalf("expected one percona_test_metric series, got %v", mf)
	}
	labels := mf.GetMetric()[0].GetLabel()
	if len(labels) != 1 || labels[0].GetName() != "origin" || labels[0].GetValue() != "fixture" {
		t.Errorf("percona_test_metric labels changed: %v", labels)
	}

	families = gather(t, newResolutionTextFileCollector(logger, "fixtures/textfile/bad", "lr"))
	if got, want := scrapeErrors(t, families), map[string]float64{"lr": 1}; !maps.Equal(got, want) {
		t.Errorf("node_textfile_scrape_error: got %v, want %v", got, want)
	}
}

// TestTextFileCollectorsHaveNoDuplicates runs the upstream textfile collector
// and the lr, mr and hr ones in one scrape, as an unfiltered /metrics scrape
// with PMM's flags does.
func TestTextFileCollectorsHaveNoDuplicates(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	families := gather(t,
		// The upstream collector, with --collector.textfile.directory unset as PMM leaves it.
		cl.NewTextFileCollectorWithPaths(logger, []string{""}),
		newResolutionTextFileCollector(logger, "fixtures/textfile/good", "lr"),
		newResolutionTextFileCollector(logger, "fixtures/textfile/bad", "mr"),
		newResolutionTextFileCollector(logger, "fixtures/textfile/missing", "hr"),
	)

	want := map[string]float64{"": 0, "lr": 0, "mr": 1, "hr": 1}
	if got := scrapeErrors(t, families); !maps.Equal(got, want) {
		t.Errorf("node_textfile_scrape_error: got %v, want %v", got, want)
	}
}
