package vapp

import "github.com/vivaui/viva/gfx"

// The picker's wider set: everyday symbols next to the file kinds, so a node
// can carry a picture that says what it is about. Simple 24x24 strokes keep
// them readable at 15 pixels.
var (
	icoUser = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 8.6),
			gfx.CubicTo(13.9, 8.6, 15.4, 10.1, 15.4, 12),
			gfx.CubicTo(15.4, 13.9, 13.9, 15.4, 12, 15.4),
			gfx.CubicTo(10.1, 15.4, 8.6, 13.9, 8.6, 12),
			gfx.CubicTo(8.6, 10.1, 10.1, 8.6, 12, 8.6),
			gfx.MoveTo(5, 20),
			gfx.CubicTo(5, 16.7, 8.1, 15, 12, 15),
			gfx.CubicTo(15.9, 15, 19, 16.7, 19, 20),
		}}

	icoMail = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4.5, 6.5), gfx.LineTo(19.5, 6.5),
			gfx.LineTo(19.5, 17.5), gfx.LineTo(4.5, 17.5), gfx.ClosePath(),
			gfx.MoveTo(4.5, 6.5), gfx.LineTo(12, 12.7), gfx.LineTo(19.5, 6.5),
		}}

	icoBookmark = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(7, 4), gfx.LineTo(17, 4), gfx.LineTo(17, 20),
			gfx.LineTo(12, 16), gfx.LineTo(7, 20), gfx.ClosePath(),
		}}

	icoClock = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3.8),
			gfx.CubicTo(16.5, 3.8, 20.2, 7.5, 20.2, 12),
			gfx.CubicTo(20.2, 16.5, 16.5, 20.2, 12, 20.2),
			gfx.CubicTo(7.5, 20.2, 3.8, 16.5, 3.8, 12),
			gfx.CubicTo(3.8, 7.5, 7.5, 3.8, 12, 3.8),
			gfx.MoveTo(12, 7.5), gfx.LineTo(12, 12.3), gfx.LineTo(15.6, 14.2),
		}}

	icoPin = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 21),
			gfx.CubicTo(12, 21, 5.6, 14.4, 5.6, 9.9),
			gfx.CubicTo(5.6, 6.3, 8.4, 3.5, 12, 3.5),
			gfx.CubicTo(15.6, 3.5, 18.4, 6.3, 18.4, 9.9),
			gfx.CubicTo(18.4, 14.4, 12, 21, 12, 21),
			gfx.MoveTo(12, 7.8),
			gfx.CubicTo(13.2, 7.8, 14.1, 8.7, 14.1, 9.9),
			gfx.CubicTo(14.1, 11.1, 13.2, 12, 12, 12),
			gfx.CubicTo(10.8, 12, 9.9, 11.1, 9.9, 9.9),
			gfx.CubicTo(9.9, 8.7, 10.8, 7.8, 12, 7.8),
		}}

	icoHeart = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 20),
			gfx.CubicTo(4.2, 14.6, 3.6, 9.4, 6.6, 6.9),
			gfx.CubicTo(9, 5, 11.4, 6.1, 12, 8.2),
			gfx.CubicTo(12.6, 6.1, 15, 5, 17.4, 6.9),
			gfx.CubicTo(20.4, 9.4, 19.8, 14.6, 12, 20),
		}}

	icoBolt = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(13, 3), gfx.LineTo(6, 13.2), gfx.LineTo(11.2, 13.2),
			gfx.LineTo(10, 21), gfx.LineTo(18, 10.6), gfx.LineTo(12.8, 10.6), gfx.ClosePath(),
		}}

	icoEye = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(3.5, 12),
			gfx.CubicTo(6, 7.2, 9, 5.6, 12, 5.6),
			gfx.CubicTo(15, 5.6, 18, 7.2, 20.5, 12),
			gfx.CubicTo(18, 16.8, 15, 18.4, 12, 18.4),
			gfx.CubicTo(9, 18.4, 6, 16.8, 3.5, 12),
			gfx.MoveTo(12, 9),
			gfx.CubicTo(13.7, 9, 15, 10.3, 15, 12),
			gfx.CubicTo(15, 13.7, 13.7, 15, 12, 15),
			gfx.CubicTo(10.3, 15, 9, 13.7, 9, 12),
			gfx.CubicTo(9, 10.3, 10.3, 9, 12, 9),
		}}

	icoPen = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(5, 19), gfx.LineTo(6.4, 13.6), gfx.LineTo(16, 4),
			gfx.LineTo(20, 8), gfx.LineTo(10.4, 17.6), gfx.ClosePath(),
		}}

	icoScissors = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(7, 4.6),
			gfx.CubicTo(8.4, 4.6, 9.5, 5.7, 9.5, 7.1),
			gfx.CubicTo(9.5, 8.5, 8.4, 9.6, 7, 9.6),
			gfx.CubicTo(5.6, 9.6, 4.5, 8.5, 4.5, 7.1),
			gfx.CubicTo(4.5, 5.7, 5.6, 4.6, 7, 4.6),
			gfx.MoveTo(8.9, 9), gfx.LineTo(19.5, 19.4),
			gfx.MoveTo(7, 14.4),
			gfx.CubicTo(8.4, 14.4, 9.5, 15.5, 9.5, 16.9),
			gfx.CubicTo(9.5, 18.3, 8.4, 19.4, 7, 19.4),
			gfx.CubicTo(5.6, 19.4, 4.5, 18.3, 4.5, 16.9),
			gfx.CubicTo(4.5, 15.5, 5.6, 14.4, 7, 14.4),
			gfx.MoveTo(8.9, 15), gfx.LineTo(19.5, 4.6),
		}}

	icoMusic = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(9.6, 17.4),
			gfx.CubicTo(9.6, 18.8, 8.5, 19.9, 7.1, 19.9),
			gfx.CubicTo(5.7, 19.9, 4.6, 18.8, 4.6, 17.4),
			gfx.CubicTo(4.6, 16, 5.7, 14.9, 7.1, 14.9),
			gfx.CubicTo(8.5, 14.9, 9.6, 16, 9.6, 17.4),
			gfx.MoveTo(9.6, 17.4), gfx.LineTo(9.6, 5), gfx.LineTo(19.4, 6.8),
			gfx.LineTo(19.4, 15.6),
		}}

	icoVideo = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(3.5, 6.5), gfx.LineTo(20.5, 6.5),
			gfx.LineTo(20.5, 17.5), gfx.LineTo(3.5, 17.5), gfx.ClosePath(),
			gfx.MoveTo(10, 9.4), gfx.LineTo(15.6, 12), gfx.LineTo(10, 14.6), gfx.ClosePath(),
		}}

	icoCode = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(9, 7), gfx.LineTo(4, 12), gfx.LineTo(9, 17),
			gfx.MoveTo(15, 7), gfx.LineTo(20, 12), gfx.LineTo(15, 17),
		}}

	icoTerminal = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4, 16.6), gfx.LineTo(9, 11.6), gfx.LineTo(4, 6.6),
			gfx.MoveTo(11.5, 18), gfx.LineTo(20, 18),
		}}

	icoDatabase = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4.5, 6.5),
			gfx.CubicTo(4.5, 4.7, 7.9, 3.4, 12, 3.4),
			gfx.CubicTo(16.1, 3.4, 19.5, 4.7, 19.5, 6.5),
			gfx.CubicTo(19.5, 8.3, 16.1, 9.6, 12, 9.6),
			gfx.CubicTo(7.9, 9.6, 4.5, 8.3, 4.5, 6.5),
			gfx.MoveTo(4.5, 6.5), gfx.LineTo(4.5, 17),
			gfx.CubicTo(4.5, 18.8, 7.9, 20.1, 12, 20.1),
			gfx.CubicTo(16.1, 20.1, 19.5, 18.8, 19.5, 17),
			gfx.LineTo(19.5, 6.5),
			gfx.MoveTo(4.5, 11.7),
			gfx.CubicTo(4.5, 13.5, 7.9, 14.8, 12, 14.8),
			gfx.CubicTo(16.1, 14.8, 19.5, 13.5, 19.5, 11.7),
		}}

	icoCloud = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(7.2, 17.8),
			gfx.CubicTo(4.8, 17.8, 3.2, 16.2, 3.2, 14.3),
			gfx.CubicTo(3.2, 12.3, 4.9, 10.9, 6.8, 11),
			gfx.CubicTo(7.2, 7.9, 9.9, 5.7, 13, 5.9),
			gfx.CubicTo(15.8, 6.1, 17.9, 8.3, 18, 11.1),
			gfx.CubicTo(20.1, 11.4, 21.7, 13.3, 21.5, 15.3),
			gfx.CubicTo(21.3, 17, 19.9, 18, 18.2, 18),
			gfx.LineTo(7.2, 17.8),
		}}

	icoGlobe = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3.6),
			gfx.CubicTo(16.6, 3.6, 20.4, 7.4, 20.4, 12),
			gfx.CubicTo(20.4, 16.6, 16.6, 20.4, 12, 20.4),
			gfx.CubicTo(7.4, 20.4, 3.6, 16.6, 3.6, 12),
			gfx.CubicTo(3.6, 7.4, 7.4, 3.6, 12, 3.6),
			gfx.MoveTo(3.6, 12), gfx.LineTo(20.4, 12),
			gfx.MoveTo(12, 3.6),
			gfx.CubicTo(8.6, 7.2, 8.6, 16.8, 12, 20.4),
			gfx.CubicTo(15.4, 16.8, 15.4, 7.2, 12, 3.6),
		}}

	icoDownload = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3.8), gfx.LineTo(12, 15),
			gfx.MoveTo(7.4, 10.4), gfx.LineTo(12, 15), gfx.LineTo(16.6, 10.4),
			gfx.MoveTo(4, 18), gfx.LineTo(4, 20), gfx.LineTo(20, 20), gfx.LineTo(20, 18),
		}}

	icoUpload = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 15), gfx.LineTo(12, 3.8),
			gfx.MoveTo(7.4, 8.4), gfx.LineTo(12, 3.8), gfx.LineTo(16.6, 8.4),
			gfx.MoveTo(4, 18), gfx.LineTo(4, 20), gfx.LineTo(20, 20), gfx.LineTo(20, 18),
		}}

	icoCheckCircle = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3.8),
			gfx.CubicTo(16.5, 3.8, 20.2, 7.5, 20.2, 12),
			gfx.CubicTo(20.2, 16.5, 16.5, 20.2, 12, 20.2),
			gfx.CubicTo(7.5, 20.2, 3.8, 16.5, 3.8, 12),
			gfx.CubicTo(3.8, 7.5, 7.5, 3.8, 12, 3.8),
			gfx.MoveTo(8.2, 12.3), gfx.LineTo(11, 15.1), gfx.LineTo(16, 9.4),
		}}

	icoCrossCircle = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3.8),
			gfx.CubicTo(16.5, 3.8, 20.2, 7.5, 20.2, 12),
			gfx.CubicTo(20.2, 16.5, 16.5, 20.2, 12, 20.2),
			gfx.CubicTo(7.5, 20.2, 3.8, 16.5, 3.8, 12),
			gfx.CubicTo(3.8, 7.5, 7.5, 3.8, 12, 3.8),
			gfx.MoveTo(9, 9), gfx.LineTo(15, 15),
			gfx.MoveTo(15, 9), gfx.LineTo(9, 15),
		}}

	icoGrid = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4, 4), gfx.LineTo(10.5, 4), gfx.LineTo(10.5, 10.5), gfx.LineTo(4, 10.5), gfx.ClosePath(),
			gfx.MoveTo(13.5, 4), gfx.LineTo(20, 4), gfx.LineTo(20, 10.5), gfx.LineTo(13.5, 10.5), gfx.ClosePath(),
			gfx.MoveTo(4, 13.5), gfx.LineTo(10.5, 13.5), gfx.LineTo(10.5, 20), gfx.LineTo(4, 20), gfx.ClosePath(),
			gfx.MoveTo(13.5, 13.5), gfx.LineTo(20, 13.5), gfx.LineTo(20, 20), gfx.LineTo(13.5, 20), gfx.ClosePath(),
		}}

	icoList = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(9, 6), gfx.LineTo(20, 6),
			gfx.MoveTo(9, 12), gfx.LineTo(20, 12),
			gfx.MoveTo(9, 18), gfx.LineTo(20, 18),
			gfx.MoveTo(4.6, 6), gfx.LineTo(4.7, 6),
			gfx.MoveTo(4.6, 12), gfx.LineTo(4.7, 12),
			gfx.MoveTo(4.6, 18), gfx.LineTo(4.7, 18),
		}}

	icoTarget = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 4),
			gfx.CubicTo(16.4, 4, 20, 7.6, 20, 12),
			gfx.CubicTo(20, 16.4, 16.4, 20, 12, 20),
			gfx.CubicTo(7.6, 20, 4, 16.4, 4, 12),
			gfx.CubicTo(4, 7.6, 7.6, 4, 12, 4),
			gfx.MoveTo(12, 8.2),
			gfx.CubicTo(14.1, 8.2, 15.8, 9.9, 15.8, 12),
			gfx.CubicTo(15.8, 14.1, 14.1, 15.8, 12, 15.8),
			gfx.CubicTo(9.9, 15.8, 8.2, 14.1, 8.2, 12),
			gfx.CubicTo(8.2, 9.9, 9.9, 8.2, 12, 8.2),
			gfx.MoveTo(12, 11.2),
			gfx.CubicTo(12.4, 11.2, 12.8, 11.6, 12.8, 12),
			gfx.CubicTo(12.8, 12.4, 12.4, 12.8, 12, 12.8),
			gfx.CubicTo(11.6, 12.8, 11.2, 12.4, 11.2, 12),
			gfx.CubicTo(11.2, 11.6, 11.6, 11.2, 12, 11.2),
		}}

	icoGift = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4, 9), gfx.LineTo(20, 9), gfx.LineTo(20, 20), gfx.LineTo(4, 20), gfx.ClosePath(),
			gfx.MoveTo(12, 9), gfx.LineTo(12, 20),
			gfx.MoveTo(4, 13.5), gfx.LineTo(20, 13.5),
			gfx.MoveTo(12, 9),
			gfx.CubicTo(12, 9, 8.4, 8.8, 7.4, 7.2),
			gfx.CubicTo(6.6, 5.9, 7.6, 4.4, 9, 4.6),
			gfx.CubicTo(10.9, 4.9, 12, 9, 12, 9),
			gfx.MoveTo(12, 9),
			gfx.CubicTo(12, 9, 15.6, 8.8, 16.6, 7.2),
			gfx.CubicTo(17.4, 5.9, 16.4, 4.4, 15, 4.6),
			gfx.CubicTo(13.1, 4.9, 12, 9, 12, 9),
		}}

	icoLeaf = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(5, 19),
			gfx.CubicTo(4.6, 10.6, 10.6, 4.6, 19, 5),
			gfx.CubicTo(19.4, 13.4, 13.4, 19.4, 5, 19),
			gfx.MoveTo(5.4, 18.6), gfx.LineTo(13, 11),
		}}

	icoShield = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3), gfx.LineTo(19, 6), gfx.LineTo(19, 12),
			gfx.CubicTo(19, 16.4, 15.9, 19.6, 12, 21),
			gfx.CubicTo(8.1, 19.6, 5, 16.4, 5, 12), gfx.LineTo(5, 6), gfx.ClosePath(),
		}}

	icoHome = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4, 11), gfx.LineTo(12, 4), gfx.LineTo(20, 11),
			gfx.MoveTo(6.4, 9.6), gfx.LineTo(6.4, 20), gfx.LineTo(17.6, 20), gfx.LineTo(17.6, 9.6),
		}}

	icoPlane = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(3.5, 13), gfx.LineTo(20.5, 4.5), gfx.LineTo(13.5, 20.5),
			gfx.LineTo(10.6, 13.6), gfx.ClosePath(),
		}}
)
