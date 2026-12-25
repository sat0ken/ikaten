package golf

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"testing"
)

// distField is the tile distance to the cup through tiles the ball can
// rest on or roll through.
func distField(c *course) [rows][cols]int {
	var d [rows][cols]int
	for y := range rows {
		for x := range cols {
			d[y][x] = 1 << 20
		}
	}
	cx, cy := int(c.cup[0]>>8)/tileSize, int(c.cup[1]>>8)/tileSize
	d[cy][cx] = 0
	q := [][2]int{{cx, cy}}
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		for _, dd := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, y := p[0]+dd[0], p[1]+dd[1]
			if x < 0 || y < 0 || x >= cols || y >= rows {
				continue
			}
			ch := c.h.rows[y][x]
			if ch == ' ' || ch == '#' || ch == 'w' {
				continue
			}
			if d[y][x] > d[p[1]][p[0]]+1 {
				d[y][x] = d[p[1]][p[0]] + 1
				q = append(q, [2]int{x, y})
			}
		}
	}
	return d
}

type state struct {
	g     Game
	shots [][2]int
	score int
}

// trial plays a shot as the demo would, from a ball at rest.
func trial(base *Game, shots [][2]int, cand [2]int) (Game, bool) {
	g := *base
	all := append(append([][2]int{}, shots...), cand)
	demoShots[g.hole] = all
	for range 4000 {
		g.ticks++
		g.phaseTicks++
		prev := g.phase
		g.play(g.autopilot())
		if g.phase == phaseDone {
			return g, g.sunk()
		}
		if prev != phaseAim && g.phase == phaseAim && g.shots == len(all) {
			return g, false
		}
	}
	return g, false
}

// TestSolve searches for the demo's shots, which demo.go lists. After
// changing a hole or the physics, run
//
//	GOLF_SOLVE=1 go test -v -run TestSolve ./games/golf
//
// and copy what it prints into demo.go (GOLF_HOLE=n searches hole n+1 only). It tries each angle a few steps apart and each
// power, keeps the shots that leave the ball nearest the cup by the way
// round, and goes on from them, until one sinks.
func TestSolve(t *testing.T) {
	if os.Getenv("GOLF_SOLVE") == "" {
		t.Skip("set GOLF_SOLVE to search for the demo's shots")
	}
	saved := demoShots
	defer func() { demoShots = saved }()
	only := -1
	if s := os.Getenv("GOLF_HOLE"); s != "" {
		only, _ = strconv.Atoi(s)
	}
	g0 := NewGame()
	out := ""
	for h := range holeCount {
		if only >= 0 && h != only {
			continue
		}
		g0.load(h)
		g0.aim()
		field := distField(&g0.c)
		beam := []state{{g: *g0}}
		var found [][2]int
		for depth := 0; depth < holes[h].par && found == nil; depth++ {
			var next []state
			for _, s := range beam {
				for a := 0; a < angles && found == nil; a += 4 {
					for p := 12; p <= 100; p += 4 {
						g, ok := trial(&s.g, s.shots, [2]int{a, p})
						shots := append(append([][2]int{}, s.shots...), [2]int{a, p})
						if ok {
							found = shots
							break
						}
						if g.phase != phaseAim || g.shots != len(shots) || g.strokes[h] != len(shots) {
							continue // splashed
						}
						bx, by := int(g.b.x>>8), int(g.b.y>>8)
						d := field[by/tileSize][bx/tileSize]
						dx, dy := int(g.b.x-g.c.cup[0])>>8, int(g.b.y-g.c.cup[1])>>8
						next = append(next, state{g: g, shots: shots, score: d*100 + (dx*dx+dy*dy)/8})
					}
				}
			}
			sort.Slice(next, func(i, j int) bool { return next[i].score < next[j].score })
			// Keep the best, spread apart.
			beam = beam[:0]
			for _, s := range next {
				okk := true
				for _, b := range beam {
					dx, dy := (s.g.b.x-b.g.b.x)>>8, (s.g.b.y-b.g.b.y)>>8
					if dx*dx+dy*dy < 100 {
						okk = false
					}
				}
				if okk {
					beam = append(beam, s)
				}
				if len(beam) == 6 {
					break
				}
			}
			if len(beam) > 0 {
				t.Logf("hole %d depth %d best score %d", h+1, depth+1, beam[0].score)
			}
		}
		t.Logf("hole %d: %v", h+1, found)
		out += "\t{"
		for i, f := range found {
			if i > 0 {
				out += ", "
			}
			out += fmt.Sprintf("{%d, %d}", f[0], f[1])
		}
		out += fmt.Sprintf("}, // %d\n", h+1)
	}
	fmt.Print(out)
}
