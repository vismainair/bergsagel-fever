package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/vismainair/bergsagel-fever/desmosfmt"
	"github.com/vismainair/bergsagel-fever/equations"

	"github.com/JoshVarga/svgparser"
	"github.com/JoshVarga/svgparser/utils"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "bsgl",
	Args:  cobra.ExactArgs(1),
	Short: "bergsagel-fever (bsgl) is a tool that converts an SVG image into a set of equations that can be pasted into a graphing calculator.",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if format != "equations" && format != "desmos" {
			return fmt.Errorf("unknown --format %q (want equations or desmos)", format)
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		data, err := os.ReadFile(args[0])
		if err != nil {
			slog.Error("reading SVG", "path", args[0], "error", err)
			os.Exit(1)
		}

		rawSVG := string(data)

		// execute usvg, which gives us simplified stuff from messy svg's
		svg, err := runUsvg(cmd.Context(), rawSVG)

		var pointFormSets [][]string
		reader := strings.NewReader(svg)
		element, invalid := svgparser.Parse(reader, true)

		if invalid != nil {
			slog.Error(
				fmt.Sprintf("svg string %s invalid", svg),
			)

			os.Exit(1)
		}

		curves := element.FindAll("path")

		for _, curve := range curves {

			pathString := curve.Attributes["d"]

			pathPointer, err := utils.PathParser(pathString)
			if err != nil {
				slog.Error(
					fmt.Sprintf("unable to parse path string %s", pathString),
				)

				os.Exit(1)
			}

			// p0 := make([]float64, 2)
			for _, subpath := range pathPointer.Subpaths {
				var pointForms []string
				var start, current [2]float64

				add := func(p [2]float64) {
					pointForms = append(pointForms, fmt.Sprintf(equations.PointForm, p[0], p[1]))
					current = p
				}

				cubicTo := func(c1, c2, end [2]float64) {
					add(c1)
					add(c2)
					add(end)
				}

				lerp := func(a, b [2]float64, t float64) [2]float64 {
					return [2]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t}
				}

				lineTo := func(end [2]float64) {
					cubicTo(lerp(current, end, 1.0/3), lerp(current, end, 2.0/3), end)
				}

				for _, cmd := range subpath.Commands {
					p := cmd.Params

					switch cmd.Symbol {
					case "M":
						start = [2]float64{p[0], p[1]}
						add(start)
					case "C":
						cubicTo([2]float64{p[0], p[1]}, [2]float64{p[2], p[3]}, [2]float64{p[4], p[5]})
					case "L":
						lineTo([2]float64{p[0], p[1]})
					case "Z":
						lineTo(start)
					case "Q":
						ctrl, end := [2]float64{p[0], p[1]}, [2]float64{p[2], p[3]}
						cubicTo(lerp(current, ctrl, 2.0/3), lerp(end, ctrl, 2.0/3), end)
					}

				}
				pointFormSets = append(pointFormSets, pointForms)

			}
		}
		var lines []string
		for _, pointValues := range pointFormSets {
			for i := 0; i+3 < len(pointValues); i += 3 {
				lines = append(lines, fmt.Sprintf(equations.CubicForm,
					pointValues[i], pointValues[i+1], pointValues[i+2], pointValues[i+3]))
			}
		}

		if format == "desmos" {
			if err := desmosfmt.Write(os.Stdout, lines); err != nil {
				slog.Error("encoding as json failed", "error", err)
				os.Exit(1)
			}
			return
		}
		for _, c := range lines {
			fmt.Println(c)
		}

	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

var format string

func init() {
	rootCmd.Flags().StringVar(&format, "format", "equations", "output format: equations or desmos")
}
