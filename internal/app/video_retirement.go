package app

// 所有操作由 UI 线程串行调用。
type videoRetirement struct {
	closing int
	waiters []func()
}

func (g *videoRetirement) begin() func() {
	g.closing++
	finished := false
	return func() {
		if finished {
			return
		}
		finished = true
		g.closing--
		if g.closing != 0 {
			return
		}
		waiting := g.waiters
		g.waiters = nil
		for _, open := range waiting {
			open()
		}
	}
}

func (g *videoRetirement) whenIdle(open func()) {
	if g.closing == 0 {
		open()
		return
	}
	g.waiters = append(g.waiters, open)
}
