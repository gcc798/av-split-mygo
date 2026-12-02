package ui

import mygoUI "github.com/egoist/mygo/ui"

func drawDots(p *mygoUI.Painter, r mygoUI.Rect) {
	dot := mygoUI.RGBA(126, 145, 169, 0.18)
	for y := r.Y + 8; y < r.Y+r.H; y += 18 {
		for x := r.X + 8; x < r.X+r.W; x += 18 {
			p.Fill(mygoUI.Rect{X: x, Y: y, W: 2, H: 2}, dot, 1)
		}
	}
}

func drawConnections(p *mygoUI.Painter, r mygoUI.Rect, videoSelected, audioSelected bool) {
	const (
		pad  = float32(28)
		gap  = float32(24)
		body = float32(75)
	)
	available := max(float32(0), r.W-2*pad-2*gap)
	unit := available / 3.85
	leftWidth := unit * 1.25
	middleWidth := unit * 1.6
	outputWidth := unit
	inputCard := min(float32(340), leftWidth)
	middleCard := min(float32(460), middleWidth)
	outputCard := min(float32(300), outputWidth)

	startX := r.X + pad + (leftWidth-inputCard)/2 + inputCard
	videoX := r.X + pad + leftWidth + gap + (middleWidth-middleCard)/2
	audioX := videoX
	outputX := r.X + pad + leftWidth + gap + middleWidth + gap + (outputWidth-outputCard)/2
	centerY := r.Y + r.H/2
	videoY := centerY - body
	audioY := centerY + body
	joinX := outputX - 28
	joinY := centerY
	videoColor := blueColor
	audioColor := greenColor
	if !videoSelected {
		videoColor = mygoUI.Hex("#C7CED8")
	}
	if !audioSelected {
		audioColor = mygoUI.Hex("#C7CED8")
	}

	var videoPath, audioPath, outputVideoPath, outputAudioPath mygoUI.Path
	videoPath.MoveTo(startX, centerY).CubeTo(startX+32, centerY, videoX-32, videoY, videoX, videoY)
	audioPath.MoveTo(startX, centerY).CubeTo(startX+32, centerY, audioX-32, audioY, audioX, audioY)
	outputVideoPath.MoveTo(videoX+middleCard, videoY).CubeTo(videoX+middleCard+34, videoY, joinX-34, joinY, joinX, joinY)
	outputAudioPath.MoveTo(audioX+middleCard, audioY).CubeTo(audioX+middleCard+34, audioY, joinX-34, joinY, joinX, joinY)
	var outputTrunk mygoUI.Path
	outputTrunk.MoveTo(joinX, joinY).LineTo(outputX, joinY)
	p.StrokePath(videoPath.Dash(0, 8, 6), 2, videoColor)
	p.StrokePath(audioPath.Dash(0, 8, 6), 2, audioColor)
	p.StrokePath(outputVideoPath.Dash(0, 8, 6), 2, purpleColor)
	p.StrokePath(outputAudioPath.Dash(0, 8, 6), 2, purpleColor)
	p.StrokePath(&outputTrunk, 2, purpleColor)
	for _, point := range []struct {
		x, y float32
		c    mygoUI.Color
	}{{startX, centerY, blueColor}, {videoX, videoY, blueColor}, {audioX, audioY, greenColor}, {videoX + middleCard, videoY, purpleColor}, {audioX + middleCard, audioY, purpleColor}, {outputX, joinY, purpleColor}} {
		p.Fill(mygoUI.Rect{X: point.x - 5, Y: point.y - 5, W: 10, H: 10}, point.c, 5)
		p.Stroke(mygoUI.Rect{X: point.x - 5, Y: point.y - 5, W: 10, H: 10}, cardColor, 5, 2)
	}
}
