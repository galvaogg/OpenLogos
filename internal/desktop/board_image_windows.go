package desktop

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"math"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"

	"github.com/openlogos-local/openlogos/internal/study"
)

func exportBoardImage(dir string, b study.Board, extension string) (string, error) {
	img, err := renderBoardImage(b)
	if err != nil {
		return "", err
	}
	return study.WriteExport(dir, "Quadro", b.Title, extension, func(w io.Writer) error {
		if extension == "pdf" {
			return writeBoardPDF(w, img)
		}
		return png.Encode(w, img)
	})
}

func renderBoardImage(b study.Board) (*image.RGBA, error) {
	if err := study.ValidateBoard(b); err != nil {
		return nil, err
	}
	c := boardCanvas{shaper: newBoardShaper()}
	c.scene(&b)
	title := measureBoardText(c.shaper, b.Title, max(boardNodeWidth, int(c.bounds.size().X)), 24, 30, font.Bold)
	titleOrigin := c.bounds.min.Sub(f32.Pt(0, float32(title.height+24)))
	bounds := c.bounds.union(boardRect{titleOrigin, titleOrigin.Add(f32.Pt(float32(title.width+2), float32(title.height)))}).outset(32)
	extent := bounds.size()

	// shortcut: cap raster output at 24 MP and 8192 px per side, revisit for poster exports.
	scale := min(3, 8192/float64(max(extent.X, extent.Y)), math.Sqrt(24_000_000/(float64(extent.X)*float64(extent.Y))))
	c.scale, c.dpi = float32(scale), float32(scale)
	img := image.NewRGBA(image.Rect(0, 0, int(math.Ceil(float64(extent.X)*scale)), int(math.Ceil(float64(extent.Y)*scale))))

	// D3D11 devices at feature level 9.1 support textures up to 2048 px.
	tileSize := image.Pt(min(2048, img.Rect.Dx()), min(2048, img.Rect.Dy()))
	window, err := headless.NewWindow(tileSize.X, tileSize.Y)
	if err != nil {
		return nil, fmt.Errorf("Não foi possível iniciar a renderização do quadro: %w", err)
	}
	defer window.Release()
	tile := image.NewRGBA(image.Rectangle{Max: tileSize})
	var ops op.Ops
	g := ctx{Ops: &ops, Constraints: layout.Exact(tileSize)}
	for y := 0; y < img.Rect.Dy(); y += tileSize.Y {
		for x := 0; x < img.Rect.Dx(); x += tileSize.X {
			start := image.Pt(x, y)
			c.origin = bounds.min.Mul(-c.scale).Sub(f32.Pt(float32(x), float32(y)))
			ops.Reset()
			paint.Fill(g.Ops, boardPaper)
			c.drawText(g, title, c.screen(titleOrigin), ink, text.Start)
			c.drawGraph(g, &b, tile.Rect)
			if err := window.Frame(&ops); err != nil {
				return nil, fmt.Errorf("Não foi possível renderizar o quadro: %w", err)
			}
			if err := window.Screenshot(tile); err != nil {
				return nil, fmt.Errorf("Não foi possível capturar o quadro: %w", err)
			}
			draw.Draw(img, tile.Rect.Add(start).Intersect(img.Rect), tile, image.Point{}, draw.Src)
		}
	}
	return img, nil
}

// The export canvas paints an opaque background, so each pixel has three RGB components.
func writeBoardPDF(w io.Writer, img *image.RGBA) error {
	size := img.Rect.Size()
	var imageData bytes.Buffer
	compress := zlib.NewWriter(&imageData)
	row := make([]byte, size.X*3)
	for y := 0; y < size.Y; y++ {
		pixels := img.Pix[y*img.Stride:]
		for x := 0; x < size.X; x++ {
			copy(row[x*3:x*3+3], pixels[x*4:x*4+3])
		}
		if _, err := compress.Write(row); err != nil {
			return err
		}
	}
	if err := compress.Close(); err != nil {
		return err
	}

	// Four export pixels per PDF point give a print density of 288 DPI.
	width, height := float64(size.X)/4, float64(size.Y)/4
	content := fmt.Sprintf("q %.2f 0 0 %.2f 0 0 cm /Board Do Q\n", width, height)
	var header, trailer bytes.Buffer
	header.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /XObject << /Board 5 0 R >> >> /Contents 4 0 R >>", width, height),
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content),
	}
	var offsets [5]int
	for i, body := range objects {
		offsets[i] = header.Len()
		fmt.Fprintf(&header, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	offsets[4] = header.Len()
	fmt.Fprintf(&header, "5 0 obj\n<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>\nstream\n", size.X, size.Y, imageData.Len())
	trailer.WriteString("\nendstream\nendobj\n")
	xref := header.Len() + imageData.Len() + trailer.Len()
	trailer.WriteString("xref\n0 6\n0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&trailer, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&trailer, "trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
	_, err := io.Copy(w, io.MultiReader(&header, &imageData, &trailer))
	return err
}
