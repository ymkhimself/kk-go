package DS

type DSU struct {
	parent []int
	rank   []int
}

func (d *DSU) Find(x int) int {
	if d.parent[x] != x {
		d.parent[x] = d.Find(d.parent[x])
	}
	return d.parent[x]
}

func (d *DSU) Union(x, y int) {
	xr := d.Find(x)
	yr := d.Find(y)
	if xr == yr {
		return
	}
	if d.rank[xr] < d.rank[yr] {
		d.parent[xr] = yr
	} else {
		d.parent[yr] = xr
		if d.rank[yr] == d.rank[xr] {
			d.rank[xr]++
		}
	}
}

func (d *DSU) IsConnected(x, y int) bool {
	return d.Find(x) == d.Find(y)
}

func NewDSU(n int) *DSU {
	dsu := &DSU{}
	dsu.parent = make([]int, n)
	dsu.rank = make([]int, n)
	for i := range dsu.parent {
		dsu.parent[i] = i
	}
	return dsu
}
