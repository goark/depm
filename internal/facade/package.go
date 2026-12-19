package facade

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/goark/depm/internal/dependency"
	"github.com/goark/depm/internal/facade/pkgjson"
	"github.com/goark/depm/internal/golist"
	"github.com/goark/depm/internal/packages"
	"github.com/goark/errs"
	"github.com/goark/gocli/rwi"
	"github.com/spf13/cobra"
)

// newPackageCmd returns cobra.Command instance for show sub-command
func newPackageCmd(ui *rwi.RWI) *cobra.Command {
	packageCmd := &cobra.Command{
		Use:     "package [flags] [package import path]",
		Aliases: []string{"pkg", "p"},
		Short:   "analyze dependency packages",
		Long:    "analyze dependency packages.",
		RunE: func(cmd *cobra.Command, args []string) error {
			//Options
			dotFlag, err := cmd.Flags().GetBool("dot")
			if err != nil {
				return debugPrint(ui, errs.New("Error in --dot option", errs.WithCause(err)))
			}
			dotConfFile, err := cmd.Flags().GetString("dot-config")
			if err != nil {
				return debugPrint(ui, errs.New("Error in --dot-config option", errs.WithCause(err)))
			}
			includeInternal, err := cmd.Flags().GetBool("include-internal")
			if err != nil {
				return debugPrint(ui, errs.New("Error in --include-internal option", errs.WithCause(err)))
			}
			includeStd, err := cmd.Flags().GetBool("include-standard")
			if err != nil {
				return debugPrint(ui, errs.New("Error in --include-standard option", errs.WithCause(err)))
			}

			//package path
			path := "all" //local all packages
			if len(args) > 0 {
				path = args[0]
			}

			// Prepare context for signal handling
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			//Run command
			ps, err := packages.ImportPackages(
				ctx,
				golist.New(
					golist.WithGOARCH(goarchString),
					golist.WithGOOS(goosString),
					golist.WithCGOENABLED(cgoenabledString),
					golist.WithErrorWriter(ui.ErrorWriter()),
					golist.EnableHideWindow(), //Windows only
				),
				path,
			)
			if err != nil {
				return debugPrint(ui, errs.Wrap(
					err,
					errs.WithContext("path", path),
					errs.WithContext("dotFlag", dotFlag),
					errs.WithContext("dotConfFile", dotConfFile),
					errs.WithContext("includeInternal", includeInternal),
					errs.WithContext("includeStd", includeStd),
				))
			}
			ds := dependency.NewPackages(ps, includeStd, includeInternal)

			//Output
			if dotFlag {
				s, err := pkgjson.EncodeDot(ctx, ds, dotConfFile)
				if err != nil {
					return debugPrint(ui, errs.Wrap(
						err,
						errs.WithContext("path", path),
						errs.WithContext("dotFlag", dotFlag),
						errs.WithContext("dotConfFile", dotConfFile),
						errs.WithContext("includeInternal", includeInternal),
						errs.WithContext("includeStd", includeStd),
					))
				}
				return ui.Outputln(s)
			} else {
				b, err := pkgjson.Encode(ctx, ds)
				if err != nil {
					return debugPrint(ui, errs.Wrap(
						err,
						errs.WithContext("path", path),
						errs.WithContext("dotFlag", dotFlag),
						errs.WithContext("dotConfFile", dotConfFile),
						errs.WithContext("includeInternal", includeInternal),
						errs.WithContext("includeStd", includeStd),
					))
				}
				if err := ui.OutputBytes(b); err != nil {
					return err
				}
				return ui.Outputln()
			}
		},
	}
	packageCmd.Flags().BoolP("dot", "", false, "output by DOT language")
	packageCmd.Flags().StringP("dot-config", "", "", "config file for DOT language")
	packageCmd.Flags().BoolP("include-internal", "i", false, "include internal packages")
	packageCmd.Flags().BoolP("include-standard", "s", false, "include standard Go library")

	return packageCmd
}

/* Copyright 2020-2026 Spiegel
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
