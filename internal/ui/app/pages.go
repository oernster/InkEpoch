package app

import (
	"context"
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/reader"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/paint"
)

// Pages draws the pages beside the map, each with what answers a tap on it.
type Pages interface {
	Figures(f application.Figures, page int, note string) paint.Drawn
	FiguresPages(n int) int
	Layers(l application.LayersPage) paint.Drawn
	Voyages(rows []application.VoyageRow) paint.Drawn
	Voyage(j application.Journey, note string) paint.Drawn
	OldMaps(maps []domain.OldMap, under string, page int) paint.Drawn
	OldMap(m application.OldMap, i, count int, note string) paint.Drawn
	Closer(m application.OldMap, l application.Look, sharper image.Image, note string) paint.Drawn
}

// paged is where the pages beside the map stand: drawn is the one on the
// screen, voyage with its stop and oldMap the ones last opened, look the part
// of that looked at closer.
type paged struct {
	drawn        paint.Drawn
	voyage, stop int
	oldMap       int
	look         application.Look
}

// back is where a page was opened from.
var back = map[kind]kind{onLayers: onMap, onFigures: onMap, onVoyages: onLayers, onVoyage: onVoyages, onOldMaps: onLayers, onOldMap: onOldMaps, onCloser: onOldMap}

// beside reports whether a page beside the map is showing.
func (a *App) beside() bool { return a.over >= onLayers }

// drawPage draws the page beside the map that is showing.
func (a *App) drawPage(p Painter) *image.RGBA {
	desk, at := a.d.Desk, &a.paged
	switch a.over {
	case onFigures:
		f := desk.Figures()
		a.page = min(a.page, p.FiguresPages(len(f.Rows))-1)
		at.drawn = p.Figures(f, a.page, a.fetcher.Says(f.Article))
	case onLayers:
		at.drawn = p.Layers(desk.LayersPage())
	case onVoyages:
		at.drawn = p.Voyages(desk.VoyageRows())
	case onVoyage:
		j := desk.Journey(at.voyage, at.stop)
		at.drawn = p.Voyage(j, a.fetcher.Says(j.Article))
	case onOldMaps:
		at.drawn = p.OldMaps(desk.Layers.OldMaps, desk.OldMapsUnder(), a.page)
	case onOldMap:
		m := desk.OldMap(at.oldMap)
		at.drawn = p.OldMap(m, at.oldMap, len(desk.Layers.OldMaps), a.fetcher.Says(m.Article))
	case onCloser:
		m := desk.OldMap(at.oldMap)
		sharper, tried := a.pictures.At(sharp(m))
		at.drawn = p.Closer(m, at.look, sharper, application.Sharper(m, sharper != nil, tried))
		at.look = at.drawn.Seen.Look
	}
	return at.drawn.Frame
}

// sharp names the larger copy of an old map.
func sharp(m application.OldMap) reader.Want { return reader.Want{Link: m.Sharper} }

// about titles the article the page showing leads to; empty for none.
func (a *App) about() string {
	desk := a.d.Desk
	switch a.over {
	case onFigures:
		return desk.Figures().Article
	case onVoyage:
		return desk.Journey(a.paged.voyage, a.paged.stop).Article
	case onOldMap:
		return desk.OldMap(a.paged.oldMap).Article
	}
	return ""
}

// tapPage answers a tap on a page beside the map; false when it was on nothing.
func (a *App) tapPage(ctx context.Context, at image.Point) bool {
	spot, on := a.paged.drawn.Hit(at)
	if !on {
		return false
	}
	desk, pg, seen := a.d.Desk, &a.paged, a.paged.drawn.Seen
	const step = 0.5 // of what is seen, for an arrow
	switch spot.Act {
	case paint.Back:
		a.back()
	case paint.ToMap:
		a.show(onMap)
	case paint.Switch:
		desk.Set(paint.Switched(spot.At))
	case paint.Year:
		desk.Go(domain.Year(spot.At))
	case paint.World:
		a.show(onMap)
		desk.ShowYear(domain.Year(spot.At))
	case paint.Voyages:
		a.show(onVoyages)
	case paint.Voyage:
		a.show(onVoyage)
		pg.voyage, pg.stop = spot.At, 0
	case paint.Stop:
		pg.stop = spot.At
	case paint.OldMaps:
		a.show(onOldMaps)
	case paint.OldMap:
		a.show(onOldMap)
		pg.oldMap = spot.At
	case paint.Closer:
		a.closer(ctx)
	case paint.Read:
		a.read(ctx, a.about())
	case paint.Turn:
		a.page = spot.At
	case paint.In:
		pg.look = seen.Zoomed(1)
	case paint.Out:
		pg.look = seen.Zoomed(-1)
	case paint.Whole:
		pg.look = application.Look{}
	case paint.Left:
		pg.look = seen.Moved(-step, 0)
	case paint.Right:
		pg.look = seen.Moved(step, 0)
	case paint.Up:
		pg.look = seen.Moved(0, -step)
	case paint.Down:
		pg.look = seen.Moved(0, step)
	}
	return true
}

// back leaves the page showing for the one it was opened from: the list of old
// maps opens where the map looked at stands.
func (a *App) back() {
	a.show(back[a.over])
	if a.over == onOldMaps {
		a.page = a.paged.oldMap / paint.PerPage
	}
}

// closer opens the closer look at the old map showing and has its sharper copy
// read, fetched the first time (FR-065, FR-066).
func (a *App) closer(ctx context.Context) {
	a.show(onCloser)
	a.paged.look = application.Closer
	if w := sharp(a.d.Desk.OldMap(a.paged.oldMap)); w.Link != "" {
		a.pictures.Load(ctx, nil, []reader.Want{w})
	}
}

// pan moves the part of an old map looked at with the finger.
func (a *App) pan(by image.Point) {
	seen := a.paged.drawn.Seen
	if seen.Drawn.X > 0 {
		a.paged.look = seen.Moved(-float64(by.X)/float64(seen.Drawn.X), -float64(by.Y)/float64(seen.Drawn.Y))
	}
}

// panned pulls the old map looked at closer; false when a drag is not one on
// it.
func (a *App) panned(p Painter, d surface.Drag) bool {
	if a.over != onCloser || !d.From.In(p.CloserRoom()) {
		return false
	}
	if _, on := a.paged.drawn.Hit(d.From); on {
		return false
	}
	a.pan(d.By())
	return true
}
