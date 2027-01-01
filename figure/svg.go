// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package figure

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	svgWidth  = 640
	svgHeight = 360
	plotLeft  = 70
	plotTop   = 56
	plotW     = 520
	plotH     = 220
)

// RenderSVG produces deterministic pure-Go SVG markup for spec, including
// accessible <title> and <desc> elements and the backing claim IDs in
// <metadata>.
func RenderSVG(spec Spec) ([]byte, error) {
	if err := validateHeader(spec); err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", svgWidth, svgHeight, svgWidth, svgHeight)
	fmt.Fprintf(&b, "  <title>%s</title>\n", xmlEscape(spec.Title))
	desc := spec.Description
	if desc == "" {
		desc = fmt.Sprintf("%s chart against baseline %s", spec.Type, spec.Baseline)
	}
	fmt.Fprintf(&b, "  <desc>%s</desc>\n", xmlEscape(desc))
	writeMetadata(&b, spec.Series)
	fmt.Fprintf(&b, "  <text x=\"%d\" y=\"32\" font-size=\"16\" font-weight=\"bold\">%s</text>\n", plotLeft, xmlEscape(spec.Title))
	fmt.Fprintf(&b, "  <line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#333\"/>\n", plotLeft, plotTop+plotH, plotLeft+plotW, plotTop+plotH)
	fmt.Fprintf(&b, "  <line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#333\"/>\n", plotLeft, plotTop, plotLeft, plotTop+plotH)
	if spec.Type == ChartBar {
		writeBars(&b, spec)
	} else {
		writeLine(&b, spec)
	}
	b.WriteString("</svg>\n")
	return []byte(b.String()), nil
}

func writeMetadata(b *strings.Builder, series []Point) {
	var ids []string
	for _, pt := range series {
		if pt.ClaimID != "" && !slices.Contains(ids, pt.ClaimID) {
			ids = append(ids, pt.ClaimID)
		}
	}
	slices.Sort(ids)
	fmt.Fprintf(b, "  <metadata><claims>%s</claims></metadata>\n", xmlEscape(strings.Join(ids, ",")))
}

func valueCeiling(series []Point) float64 {
	ceiling := 1.0
	for _, pt := range series {
		if pt.Value > ceiling {
			ceiling = pt.Value
		}
	}
	return ceiling
}

func writeBars(b *strings.Builder, spec Spec) {
	ceiling := valueCeiling(spec.Series)
	step := plotW / len(spec.Series)
	barW := max(12, step*6/10)
	for i, pt := range spec.Series {
		h := int(float64(plotH) * pt.Value / ceiling)
		if h < 0 {
			h = 0
		}
		x := plotLeft + i*step + (step-barW)/2
		y := plotTop + plotH - h
		fmt.Fprintf(b, "  <rect x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" fill=\"#2563eb\"/>\n", x, y, barW, h)
		fmt.Fprintf(b, "  <text x=\"%d\" y=\"%d\" text-anchor=\"middle\" font-size=\"12\">%s</text>\n", x+barW/2, plotTop+plotH+18, xmlEscape(pt.Label))
		val := strconv.FormatFloat(pt.Value, 'f', -1, 64) + spec.Unit
		fmt.Fprintf(b, "  <text x=\"%d\" y=\"%d\" text-anchor=\"middle\" font-size=\"11\">%s</text>\n", x+barW/2, y-6, xmlEscape(val))
	}
}

func writeLine(b *strings.Builder, spec Spec) {
	ceiling := valueCeiling(spec.Series)
	var pts []string
	for i, pt := range spec.Series {
		x := plotLeft + plotW/2
		if len(spec.Series) > 1 {
			x = plotLeft + i*plotW/(len(spec.Series)-1)
		}
		y := plotTop + plotH - int(float64(plotH)*(pt.Value-spec.AxisMin)/(ceiling-spec.AxisMin))
		pts = append(pts, fmt.Sprintf("%d,%d", x, y))
		fmt.Fprintf(b, "  <circle cx=\"%d\" cy=\"%d\" r=\"4\" fill=\"#2563eb\"/>\n", x, y)
		fmt.Fprintf(b, "  <text x=\"%d\" y=\"%d\" text-anchor=\"middle\" font-size=\"12\">%s</text>\n", x, plotTop+plotH+18, xmlEscape(pt.Label))
	}
	fmt.Fprintf(b, "  <polyline fill=\"none\" stroke=\"#2563eb\" stroke-width=\"2\" points=\"%s\"/>\n", strings.Join(pts, " "))
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;").Replace(s)
}
