package ui

import mygoUI "github.com/egoist/mygo/ui"

func icon(c *mygoUI.Context, size float32, color mygoUI.Color, draw func(*mygoUI.Painter, mygoUI.Rect, mygoUI.Color)) {
	mygoUI.Box(c).Size(size, size).Draw(func(p *mygoUI.Painter, r mygoUI.Rect) {
		draw(p, r, color)
	})
}

func drawBrandIcon(p *mygoUI.Painter, r mygoUI.Rect, color mygoUI.Color) {
	x, y := r.X+r.W/2-13, r.Y+r.H/2-13
	var a, v, play mygoUI.Path
	a.MoveTo(x+1, y+22).LineTo(x+7, y+4).LineTo(x+10, y+4).LineTo(x+16, y+22).LineTo(x+12, y+22).LineTo(x+10.5, y+17).LineTo(x+5.5, y+17).LineTo(x+4, y+22).Close()
	v.MoveTo(x+11, y+4).LineTo(x+15, y+4).LineTo(x+18.5, y+17).LineTo(x+22, y+4).LineTo(x+25, y+4).LineTo(x+20, y+22).LineTo(x+17, y+22).Close()
	play.MoveTo(x+6.5, y+9).LineTo(x+10.5, y+12).LineTo(x+6.5, y+15).Close()
	p.FillPath(&a, color)
	p.FillPath(&v, color)
	p.FillPath(&play, cardColor)
	p.Fill(mygoUI.Rect{X: x + 14, Y: y + 5, W: 2.5, H: 5}, purpleColor, 1.25)
	p.Fill(mygoUI.Rect{X: x + 17, Y: y + 3, W: 2.5, H: 8}, greenColor, 1.25)
}

func drawVideoFileIcon(p *mygoUI.Painter, r mygoUI.Rect, color mygoUI.Color) {
	x, y := r.X+r.W/2-10, r.Y+r.H/2-11
	var file, fold, play mygoUI.Path
	file.MoveTo(x+4, y+1).LineTo(x+13, y+1).LineTo(x+20, y+8).LineTo(x+20, y+21).LineTo(x+4, y+21).Close()
	fold.MoveTo(x+13, y+1).LineTo(x+13, y+8).LineTo(x+20, y+8)
	play.MoveTo(x+9, y+11).LineTo(x+15, y+14).LineTo(x+9, y+17).Close()
	p.StrokePath(&file, 2, color)
	p.StrokePath(&fold, 2, color)
	p.FillPath(&play, color)
}

func drawFilmIcon(p *mygoUI.Painter, r mygoUI.Rect, color mygoUI.Color) {
	x, y := r.X+r.W/2-11, r.Y+r.H/2-9
	p.Stroke(mygoUI.Rect{X: x, Y: y, W: 22, H: 18}, color, 3, 2)
	for _, offset := range []float32{4, 12} {
		p.Fill(mygoUI.Rect{X: x + 3, Y: y + offset, W: 2, H: 2}, color, 1)
		p.Fill(mygoUI.Rect{X: x + 17, Y: y + offset, W: 2, H: 2}, color, 1)
	}
	var play mygoUI.Path
	play.MoveTo(x+9, y+6).LineTo(x+15, y+9).LineTo(x+9, y+12).Close()
	p.FillPath(&play, color)
}

func drawFolderIcon(p *mygoUI.Painter, r mygoUI.Rect, color mygoUI.Color) {
	x, y := r.X+r.W/2-11, r.Y+r.H/2-9
	var folder mygoUI.Path
	folder.MoveTo(x+1, y+5).LineTo(x+8, y+5).LineTo(x+11, y+2).LineTo(x+21, y+2).LineTo(x+21, y+17).LineTo(x+1, y+17).Close()
	p.StrokePath(&folder, 2, color)
}
