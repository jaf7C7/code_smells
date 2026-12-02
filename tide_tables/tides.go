package tides

type Win struct {
	A, B int
}

type Res struct {
	P []int
	W []Win
}

func Pk(h []float64) []int {
	var r []int
	for i := 1; i < len(h)-1; i++ {
		if h[i] > h[i-1] && h[i] >= h[i+1] {
			r = append(r, i)
		}
	}
	return r
}

func Ok(h []float64, d, c float64) []Win {
	var r []Win
	s := -1
	for i, x := range h {
		if x >= d+c {
			if s < 0 {
				s = i
			}
		} else if s >= 0 {
			r = append(r, Win{s, i - 1})
			s = -1
		}
	}
	if s >= 0 {
		r = append(r, Win{s, len(h) - 1})
	}
	return r
}

func Do(h []float64, d, c float64) Res {
	return Res{P: Pk(h), W: Ok(h, d, c)}
}
