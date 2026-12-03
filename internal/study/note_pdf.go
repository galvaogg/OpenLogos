package study

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"strings"

	"codeberg.org/go-pdf/fpdf"
)

//go:embed fonts/DejaVuSansCondensed.ttf
var notePDFRegular []byte

//go:embed fonts/DejaVuSansCondensed-Bold.ttf
var notePDFBold []byte

func ExportNotePDF(dir, lessonTitle, cardTitle, note string) (string, error) {
	return WriteExport(dir, "Nota", cardTitle, "pdf", func(w io.Writer) error {
		return writeNotePDF(w, lessonTitle, cardTitle, note)
	})
}

func writeNotePDF(w io.Writer, lessonTitle, cardTitle, note string) error {
	if strings.TrimSpace(note) == "" {
		return errors.New("Escreva uma nota antes de exportar.")
	}

	const margin = 24
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margin, 18, margin)
	pdf.SetAutoPageBreak(true, 23)
	pdf.SetTitle(cardTitle, true)
	pdf.SetSubject(lessonTitle, true)
	const family = "DejaVuSans"
	pdf.AddUTF8FontFromBytes(family, "", notePDFRegular)
	pdf.AddUTF8FontFromBytes(family, "B", notePDFBold)
	pdf.SetHeaderFunc(func() {
		pdf.SetFont(family, "B", 9)
		pdf.SetTextColor(57, 61, 117)
		pdf.CellFormat(0, 5, "OpenLogos  /  Nota de estudo", "", 1, "L", false, 0, "")
		pdf.SetDrawColor(214, 219, 234)
		pdf.Line(margin, 25, 210-margin, 25)
		pdf.SetY(33)
	})
	pdf.SetFooterFunc(func() {
		pdf.SetY(-17)
		pdf.SetDrawColor(214, 219, 234)
		pdf.Line(margin, pdf.GetY(), 210-margin, pdf.GetY())
		pdf.Ln(3)
		pdf.SetFont(family, "", 9)
		pdf.SetTextColor(86, 94, 115)
		pdf.CellFormat(0, 5, fmt.Sprintf("Página %d", pdf.PageNo()), "", 0, "R", false, 0, "")
	})
	pdf.AddPage()
	pdf.SetFont(family, "B", 23)
	pdf.SetTextColor(25, 32, 53)
	pdf.MultiCell(0, 10, cardTitle, "", "L", false)
	pdf.Ln(1)
	pdf.SetFont(family, "", 11)
	pdf.SetTextColor(74, 84, 110)
	pdf.MultiCell(0, 5.5, lessonTitle, "", "L", false)
	pdf.Ln(8)

	note = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ").Replace(note)
	// shortcut: format headings and unordered lists, add a Markdown renderer when richer formatting is needed.
	for line := range strings.SplitSeq(strings.TrimSpace(note), "\n") {
		if strings.TrimSpace(line) == "" {
			pdf.Ln(3)
			continue
		}
		trimmed := strings.TrimSpace(line)
		marker, value, ok := strings.Cut(trimmed, " ")
		if ok && len(marker) <= 6 && strings.Trim(marker, "#") == "" && strings.TrimSpace(value) != "" {
			if pdf.GetY() > 257 {
				pdf.AddPage()
			}
			pdf.SetFont(family, "B", 14)
			pdf.SetTextColor(57, 61, 117)
			pdf.MultiCell(0, 7.5, strings.TrimSpace(value), "", "L", false)
			continue
		}
		pdf.SetFont(family, "", 11.5)
		pdf.SetTextColor(25, 32, 53)
		if ok && (marker == "-" || marker == "*") && strings.TrimSpace(value) != "" {
			pdf.SetLeftMargin(margin + 4)
			pdf.SetX(margin + 4)
			pdf.MultiCell(0, 6, "• "+strings.TrimSpace(value), "", "L", false)
			pdf.SetLeftMargin(margin)
			pdf.SetX(margin)
		} else {
			pdf.MultiCell(0, 6, line, "", "L", false)
		}
	}
	return pdf.Output(w)
}
