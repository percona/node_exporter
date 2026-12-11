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

	cl "github.com/prometheus/node_exporter/collector"
)

var (
	textFileDirectoryLr = kingpin.Flag("collector.textfile.directory.lr", "Directory to read text files with low resolution metrics from.").String()
	textFileDirectoryMr = kingpin.Flag("collector.textfile.directory.mr", "Directory to read text files with medium resolution metrics from.").String()
	textFileDirectoryHr = kingpin.Flag("collector.textfile.directory.hr", "Directory to read text files with high resolution metrics from.").String()
)

func init() {
	cl.RegisterCollectorPublic("textfile.lr", false, NewTextFileCollectorLr)
	cl.RegisterCollectorPublic("textfile.mr", false, NewTextFileCollectorMr)
	cl.RegisterCollectorPublic("textfile.hr", false, NewTextFileCollectorHr)
}

// NewTextFileCollectorLr returns a new Collector exposing metrics read from files
// in the given textfile lr directory.
func NewTextFileCollectorLr(logger *slog.Logger) (cl.Collector, error) {
	return cl.NewTextFileCollectorWithPaths(logger, []string{*textFileDirectoryLr}), nil
}

// NewTextFileCollectorMr returns a new Collector exposing metrics read from files
// in the given textfile mr directory.
func NewTextFileCollectorMr(logger *slog.Logger) (cl.Collector, error) {
	return cl.NewTextFileCollectorWithPaths(logger, []string{*textFileDirectoryMr}), nil
}

// NewTextFileCollectorHr returns a new Collector exposing metrics read from files
// in the given textfile hr directory.
func NewTextFileCollectorHr(logger *slog.Logger) (cl.Collector, error) {
	return cl.NewTextFileCollectorWithPaths(logger, []string{*textFileDirectoryHr}), nil
}
