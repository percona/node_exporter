// Copyright 2015 The Prometheus Authors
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
	"log/slog"

	"github.com/alecthomas/kingpin/v2"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"

	cl "github.com/prometheus/node_exporter/collector"
)

const textFileScrapeErrorHelp = "1 if there was an error opening or reading a file, 0 otherwise"

var (
	textFileDirectoryLr = kingpin.Flag("collector.textfile.directory.lr", "Directory to read text files with low resolution metrics from.").String()
	textFileDirectoryMr = kingpin.Flag("collector.textfile.directory.mr", "Directory to read text files with medium resolution metrics from.").String()
	textFileDirectoryHr = kingpin.Flag("collector.textfile.directory.hr", "Directory to read text files with high resolution metrics from.").String()

	// textFileScrapeErrorDesc describes node_textfile_scrape_error as the
	// upstream textfile collector emits it: with no labels.
	textFileScrapeErrorDesc = prometheus.NewDesc("node_textfile_scrape_error", textFileScrapeErrorHelp, nil, nil).String()
	// resolutionScrapeErrorDesc is the same metric with a resolution label.
	resolutionScrapeErrorDesc = prometheus.NewDesc("node_textfile_scrape_error", textFileScrapeErrorHelp, []string{"resolution"}, nil)
)

func init() {
	cl.RegisterCollectorPublic("textfile.lr", false, NewTextFileCollectorLr)
	cl.RegisterCollectorPublic("textfile.mr", false, NewTextFileCollectorMr)
	cl.RegisterCollectorPublic("textfile.hr", false, NewTextFileCollectorHr)
}

// NewTextFileCollectorLr returns a new Collector exposing metrics read from files
// in the given textfile lr directory.
func NewTextFileCollectorLr(logger *slog.Logger) (cl.Collector, error) {
	return newResolutionTextFileCollector(logger, *textFileDirectoryLr, "lr"), nil
}

// NewTextFileCollectorMr returns a new Collector exposing metrics read from files
// in the given textfile mr directory.
func NewTextFileCollectorMr(logger *slog.Logger) (cl.Collector, error) {
	return newResolutionTextFileCollector(logger, *textFileDirectoryMr, "mr"), nil
}

// NewTextFileCollectorHr returns a new Collector exposing metrics read from files
// in the given textfile hr directory.
func NewTextFileCollectorHr(logger *slog.Logger) (cl.Collector, error) {
	return newResolutionTextFileCollector(logger, *textFileDirectoryHr, "hr"), nil
}

// resolutionTextFileCollector wraps a textfile collector and adds a resolution
// label to its node_textfile_scrape_error. The upstream textfile collector and
// the lr, mr and hr ones would otherwise each emit that metric with no labels,
// so a scrape that runs more than one of them would collect duplicates.
type resolutionTextFileCollector struct {
	origin     cl.Collector
	resolution string
}

func newResolutionTextFileCollector(logger *slog.Logger, directory, resolution string) cl.Collector {
	return &resolutionTextFileCollector{
		origin:     cl.NewTextFileCollectorWithPaths(logger, []string{directory}),
		resolution: resolution,
	}
}

func (c *resolutionTextFileCollector) Update(ch chan<- prometheus.Metric) error {
	metrics := make(chan prometheus.Metric)
	done := make(chan error, 1)
	go func() {
		defer close(metrics)
		done <- c.origin.Update(metrics)
	}()

	for m := range metrics {
		if m.Desc().String() == textFileScrapeErrorDesc {
			var pb dto.Metric
			if err := m.Write(&pb); err == nil {
				m = prometheus.MustNewConstMetric(resolutionScrapeErrorDesc, prometheus.GaugeValue, pb.GetGauge().GetValue(), c.resolution)
			}
		}
		ch <- m
	}
	return <-done
}
