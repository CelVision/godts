package engine

// SpatialGrid implements an O(1) cell-lookup Uniform Grid across the 90m x 90m torus.
type SpatialGrid struct {
	cells [GridCols * GridCols][]uint64
}

func (g *SpatialGrid) Clear() {
	for i := range g.cells {
		g.cells[i] = g.cells[i][:0]
	}
}

func cellIndex(x, y float64) (int, int) {
	wx := WrapCoord(x, MapSize)
	wy := WrapCoord(y, MapSize)
	cx := int(wx / GridCellSize)
	cy := int(wy / GridCellSize)
	if cx < 0 {
		cx = 0
	} else if cx >= GridCols {
		cx = GridCols - 1
	}
	if cy < 0 {
		cy = 0
	} else if cy >= GridCols {
		cy = GridCols - 1
	}
	return cx, cy
}

// Insert registers an entity ID at its wrapped (x, y) position.
func (g *SpatialGrid) Insert(id uint64, x, y float64) {
	cx, cy := cellIndex(x, y)
	idx := cy*GridCols + cx
	g.cells[idx] = append(g.cells[idx], id)
}

// Remove deletes an entity ID from its wrapped (x, y) cell if present.
func (g *SpatialGrid) Remove(id uint64, x, y float64) {
	cx, cy := cellIndex(x, y)
	idx := cy*GridCols + cx
	slice := g.cells[idx]
	for i, v := range slice {
		if v == id {
			slice[i] = slice[len(slice)-1]
			g.cells[idx] = slice[:len(slice)-1]
			return
		}
	}
}

// QueryRadius returns candidate entity IDs from all grid cells within Manhattan cell steps
// covering radius on the torus. Callers still perform exact TorusDistSq checks.
func (g *SpatialGrid) QueryRadius(x, y, radius float64) []uint64 {
	return g.QueryRadiusInto(x, y, radius, nil)
}

// QueryRadiusInto appends candidate entity IDs into dst (typically a stack-backed slice)
// to avoid heap allocations on 30Hz combat hot paths.
func (g *SpatialGrid) QueryRadiusInto(x, y, radius float64, dst []uint64) []uint64 {
	out := dst[:0]
	if radius >= MapSize*0.5 {
		for i := range g.cells {
			out = append(out, g.cells[i]...)
		}
		return out
	}
	cx, cy := cellIndex(x, y)
	span := int(radius/GridCellSize) + 1
	if span*2+1 >= GridCols {
		for i := range g.cells {
			out = append(out, g.cells[i]...)
		}
		return out
	}

	var seen [GridCols * GridCols]bool
	for dy := -span; dy <= span; dy++ {
		ny := ((cy+dy)%GridCols + GridCols) % GridCols
		for dx := -span; dx <= span; dx++ {
			nx := ((cx+dx)%GridCols + GridCols) % GridCols
			idx := ny*GridCols + nx
			if seen[idx] {
				continue
			}
			seen[idx] = true
			out = append(out, g.cells[idx]...)
		}
	}
	return out
}
