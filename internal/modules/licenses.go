package modules

import (
	"context"
	"maps"
	"slices"

	"github.com/git-pkgs/licenses"
)

var (
	// licenseRegexp = regexp.MustCompile(`^(?i)(LICEN(S|C)E|COPYING|README|NOTICE)(\..+)?$`)
	// classifier    *licenseclassifier.Classifier
	matcher     *licenses.Matcher
	scanOptions *licenses.ScanOptions
)

func init() {
	// classifier, _ = assets.DefaultClassifier()
	matcher, _ = licenses.New()
	scanOptions = newScanOptions()
}

func newScanOptions() *licenses.ScanOptions {
	options := licenses.DefaultScanOptions()
	options.SkipDirs = map[string]bool{".git": true, ".github": true, "vendor": true}
	return &options
}

// FindLicense returns a detected license. A nil context does not support cancellation.
func FindLicense(ctx context.Context, dir string) string {
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return ""
	}
	// Scan the repository for licenses
	report, err := licenses.ScanRepository(ctx, matcher, dir, *scanOptions)
	if err != nil || ctx.Err() != nil {
		return ""
	}
	found := map[string]bool{}
	for _, file := range report.Files {
		if _, ok := slices.BinarySearch(file.Roles, "license"); ok { // Only consider files with the "license" role
			for _, d := range file.Detections {
				found[d.Expression] = true
			}
		}
	}
	if len(found) == 0 {
		return ""
	}
	licenses := slices.Collect(maps.Keys(found))
	if len(licenses) == 1 {
		return licenses[0]
	}
	slices.Sort(licenses) // Sort the licenses alphabetically
	return licenses[0]
}

/* Copyright 2021-2026 Spiegel
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * 	http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
