// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>

package formula

import (
	"math"
	"sort"
	"strings"
)

func init() {
	register(map[string]Func{
		// Descriptive statistics
		"AVEDEV":          fnAveDev,
		"DEVSQ":           fnDevSq,
		"HARMEAN":         fnHarMean,
		"KURT":            fnKurt,
		"SKEW":            fnSkew(true),
		"SKEW.P":          fnSkew(false),
		"TRIMMEAN":        fnTrimMean,
		"RANK.AVG":        fnRankAvg,
		"QUARTILE.EXC":    fnQuartileExc,
		"PERCENTRANK":     fnPercentRank(true),
		"PERCENTRANK.INC": fnPercentRank(true),
		"PERCENTRANK.EXC": fnPercentRank(false),
		"MODE.MULT":       fnModeMult,
		"FREQUENCY":       fnFrequency,
		// Two variables
		"COVAR":           fnCovar(false),
		"COVARIANCE.P":    fnCovar(false),
		"COVARIANCE.S":    fnCovar(true),
		"RSQ":             fnRSq,
		"STEYX":           fnStEyx,
		"FORECAST":        fnForecast,
		"FORECAST.LINEAR": fnForecast,
		// Distributions
		"STANDARDIZE":     fnStandardize,
		"FISHER":          math1Check(math.Atanh, func(x float64) bool { return x > -1 && x < 1 }),
		"FISHERINV":       math1(math.Tanh),
		"PHI":             math1(normPDF),
		"GAUSS":           math1(func(x float64) float64 { return normCDF(x) - 0.5 }),
		"NORM.S.DIST":     fnNormSDist,
		"NORMSDIST":       math1(normCDF),
		"NORM.DIST":       fnNormDist,
		"NORMDIST":        fnNormDist,
		"NORM.S.INV":      fnNormSInv,
		"NORMSINV":        fnNormSInv,
		"NORM.INV":        fnNormInv,
		"NORMINV":         fnNormInv,
		"CONFIDENCE":      fnConfidence,
		"CONFIDENCE.NORM": fnConfidence,
		"GAMMA":           fnGamma,
		"GAMMALN":         fnGammaLn,
		"GAMMALN.PRECISE": fnGammaLn,
		"ERF":             fnErf,
		"ERF.PRECISE":     math1(math.Erf),
		"ERFC":            math1(math.Erfc),
		"ERFC.PRECISE":    math1(math.Erfc),
		"EXPON.DIST":      fnExponDist,
		"EXPONDIST":       fnExponDist,
		"POISSON":         fnPoisson,
		"POISSON.DIST":    fnPoisson,
		"BINOMDIST":       fnBinomDist,
		"BINOM.DIST":      fnBinomDist,
		// Database
		"DSUM":     fnDatabase(dSum),
		"DAVERAGE": fnDatabase(dAverage),
		"DCOUNT":   fnDatabase(dCount),
		"DCOUNTA":  fnDatabase(dCountA),
		"DMAX":     fnDatabase(dMax),
		"DMIN":     fnDatabase(dMin),
		"DPRODUCT": fnDatabase(dProduct),
		"DGET":     fnDatabase(dGet),
		"DSTDEV":   fnDatabase(dSpread(true, true)),
		"DSTDEVP":  fnDatabase(dSpread(true, false)),
		"DVAR":     fnDatabase(dSpread(false, true)),
		"DVARP":    fnDatabase(dSpread(false, false)),
	})
}

// moments returns the count, mean and sum of squared deviations.
func moments(nums []float64) (n, mean, ss float64) {
	n = float64(len(nums))
	if n == 0 {
		return 0, 0, 0
	}
	for _, x := range nums {
		mean += x
	}
	mean /= n
	for _, x := range nums {
		ss += (x - mean) * (x - mean)
	}
	return n, mean, ss
}

func fnAveDev(e *Evaluator, args []Node) Value {
	nums, err := e.numbersOf(args)
	if err.Kind == Error {
		return err
	}
	n, mean, _ := moments(nums)
	if n == 0 {
		return errNum
	}
	s := 0.0
	for _, x := range nums {
		s += math.Abs(x - mean)
	}
	return Num(s / n)
}

func fnDevSq(e *Evaluator, args []Node) Value {
	nums, err := e.numbersOf(args)
	if err.Kind == Error {
		return err
	}
	n, _, ss := moments(nums)
	if n == 0 {
		return errNum
	}
	return Num(ss)
}

func fnHarMean(e *Evaluator, args []Node) Value {
	nums, err := e.numbersOf(args)
	if err.Kind == Error {
		return err
	}
	if len(nums) == 0 {
		return errNA
	}
	s := 0.0
	for _, x := range nums {
		if x <= 0 {
			return errNum
		}
		s += 1 / x
	}
	return Num(float64(len(nums)) / s)
}

func fnKurt(e *Evaluator, args []Node) Value {
	nums, err := e.numbersOf(args)
	if err.Kind == Error {
		return err
	}
	n, mean, ss := moments(nums)
	if n < 4 || ss == 0 {
		return errDiv0
	}
	sd := math.Sqrt(ss / (n - 1))
	s := 0.0
	for _, x := range nums {
		s += math.Pow((x-mean)/sd, 4)
	}
	return Num(n*(n+1)/((n-1)*(n-2)*(n-3))*s - 3*(n-1)*(n-1)/((n-2)*(n-3)))
}

func fnSkew(sample bool) Func {
	return func(e *Evaluator, args []Node) Value {
		nums, err := e.numbersOf(args)
		if err.Kind == Error {
			return err
		}
		n, mean, ss := moments(nums)
		if n < 3 || ss == 0 {
			return errDiv0
		}
		div := n
		if sample {
			div = n - 1
		}
		sd := math.Sqrt(ss / div)
		s := 0.0
		for _, x := range nums {
			s += math.Pow((x-mean)/sd, 3)
		}
		if sample {
			return Num(n / ((n - 1) * (n - 2)) * s)
		}
		return Num(s / n)
	}
}

func fnTrimMean(e *Evaluator, args []Node) Value {
	if len(args) < 2 {
		return errValue
	}
	nums, err := e.numbersOf(args[:1])
	if err.Kind == Error {
		return err
	}
	pct, err := e.num(args, 1)
	if err.Kind == Error {
		return err
	}
	if pct < 0 || pct >= 1 || len(nums) == 0 {
		return errNum
	}
	sort.Float64s(nums)
	k := int(float64(len(nums)) * pct / 2)
	nums = nums[k : len(nums)-k]
	s := 0.0
	for _, x := range nums {
		s += x
	}
	return Num(s / float64(len(nums)))
}

func fnRankAvg(e *Evaluator, args []Node) Value {
	if len(args) < 2 {
		return errValue
	}
	x, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	nums, err := e.numbersOf(args[1:2])
	if err.Kind == Error {
		return err
	}
	asc, err := e.numDefault(args, 2, 0)
	if err.Kind == Error {
		return err
	}
	before, same := 0, 0
	for _, n := range nums {
		switch {
		case n == x:
			same++
		case asc == 0 && n > x || asc != 0 && n < x:
			before++
		}
	}
	if same == 0 {
		return errNA
	}
	return Num(float64(before) + float64(same+1)/2)
}

func fnQuartileExc(e *Evaluator, args []Node) Value {
	if len(args) < 2 {
		return errValue
	}
	nums, err := e.numbersOf(args[:1])
	if err.Kind == Error {
		return err
	}
	q, err := e.num(args, 1)
	if err.Kind == Error {
		return err
	}
	q = math.Trunc(q)
	if q < 1 || q > 3 {
		return errNum
	}
	r, ok := percentile(nums, q/4, false)
	if !ok {
		return errNum
	}
	return Num(r)
}

// PERCENTRANK: the rank of x among the values as a share, cut (not
// rounded) to the given number of significant digits.
func fnPercentRank(inclusive bool) Func {
	return func(e *Evaluator, args []Node) Value {
		if len(args) < 2 {
			return errValue
		}
		nums, err := e.numbersOf(args[:1])
		if err.Kind == Error {
			return err
		}
		x, err := e.num(args, 1)
		if err.Kind == Error {
			return err
		}
		sig, err := e.numDefault(args, 2, 3)
		if err.Kind == Error {
			return err
		}
		sig = math.Trunc(sig)
		if len(nums) == 0 || sig < 1 || sig > 15 {
			return errNum
		}
		sort.Float64s(nums)
		n := len(nums)
		if x < nums[0] || x > nums[n-1] {
			return errNA
		}
		// pos is the place of x on the scale 0 .. n-1, between two values
		// when x is not one of them.
		i := sort.SearchFloat64s(nums, x)
		pos := float64(i)
		if nums[i] != x {
			pos = float64(i-1) + (x-nums[i-1])/(nums[i]-nums[i-1])
		}
		var r float64
		switch {
		case !inclusive:
			r = (pos + 1) / float64(n+1)
		case n == 1:
			r = 1
		default:
			r = pos / float64(n-1)
		}
		scale := math.Pow(10, sig)
		return Num(math.Floor(r*scale+1e-9) / scale)
	}
}

func fnModeMult(e *Evaluator, args []Node) Value {
	nums, err := e.numbersOf(args)
	if err.Kind == Error {
		return err
	}
	counts := map[float64]int{}
	best := 0
	for _, x := range nums {
		counts[x]++
		best = max(best, counts[x])
	}
	if best < 2 {
		return errNA
	}
	var rows [][]Value
	for _, x := range nums {
		if counts[x] == best {
			rows = append(rows, []Value{Num(x)})
			counts[x] = 0
		}
	}
	return Arr(rows)
}

// FREQUENCY(data, bins): how many values fall in each bin, as a column one
// longer than the bins; the last cell counts what is above every bin.
func fnFrequency(e *Evaluator, args []Node) Value {
	if len(args) < 2 {
		return errValue
	}
	data, err := e.numbersOf(args[:1])
	if err.Kind == Error {
		return err
	}
	bins, err := e.numbersOf(args[1:2])
	if err.Kind == Error {
		return err
	}
	if !e.spend(len(bins)+1, 1) {
		return errNum
	}
	// Counts are kept in the order the bins were given, as Excel does.
	order := make([]int, len(bins))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return bins[order[a]] < bins[order[b]] })
	sorted := make([]float64, len(bins))
	for i, o := range order {
		sorted[i] = bins[o]
	}
	counts := make([]float64, len(bins)+1)
	for _, x := range data {
		i := sort.SearchFloat64s(sorted, x) // first bin >= x
		if i == len(sorted) {
			counts[len(bins)]++
		} else {
			counts[order[i]]++
		}
	}
	rows := make([][]Value, len(counts))
	for i, c := range counts {
		rows[i] = []Value{Num(c)}
	}
	return Arr(rows)
}

// xySums returns the count, means and centred sums of paired numbers.
func xySums(xs, ys []float64) (n, mx, my, sxx, syy, sxy float64) {
	n = float64(len(xs))
	if n == 0 {
		return
	}
	for i := range xs {
		mx += xs[i]
		my += ys[i]
	}
	mx, my = mx/n, my/n
	for i := range xs {
		sxx += (xs[i] - mx) * (xs[i] - mx)
		syy += (ys[i] - my) * (ys[i] - my)
		sxy += (xs[i] - mx) * (ys[i] - my)
	}
	return
}

func fnCovar(sample bool) Func {
	return func(e *Evaluator, args []Node) Value {
		xs, ys, err := pairs(e, args)
		if err.Kind == Error {
			return err
		}
		n, _, _, _, _, sxy := xySums(xs, ys)
		if sample {
			n--
		}
		if n <= 0 {
			return errDiv0
		}
		return Num(sxy / n)
	}
}

func fnRSq(e *Evaluator, args []Node) Value {
	xs, ys, err := pairs(e, args)
	if err.Kind == Error {
		return err
	}
	_, _, _, sxx, syy, sxy := xySums(xs, ys)
	if sxx == 0 || syy == 0 {
		return errDiv0
	}
	return Num(sxy * sxy / (sxx * syy))
}

// STEYX(known_ys, known_xs): the standard error of y predicted from x.
func fnStEyx(e *Evaluator, args []Node) Value {
	ys, xs, err := pairs(e, args)
	if err.Kind == Error {
		return err
	}
	n, _, _, sxx, syy, sxy := xySums(xs, ys)
	if n < 3 || sxx == 0 {
		return errDiv0
	}
	return Num(math.Sqrt(math.Max(0, syy-sxy*sxy/sxx) / (n - 2)))
}

// FORECAST(x, known_ys, known_xs).
func fnForecast(e *Evaluator, args []Node) Value {
	if len(args) < 3 {
		return errValue
	}
	x, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	ys, xs, err := pairs(e, args[1:])
	if err.Kind == Error {
		return err
	}
	n, mx, my, sxx, _, sxy := xySums(xs, ys)
	if n == 0 {
		return errNA
	}
	if sxx == 0 {
		return errDiv0
	}
	slope := sxy / sxx
	return Num(my + slope*(x-mx))
}

func fnStandardize(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 3)
	if err.Kind == Error {
		return err
	}
	if v[2] <= 0 {
		return errNum
	}
	return Num((v[0] - v[1]) / v[2])
}

func normPDF(z float64) float64 { return math.Exp(-z*z/2) / math.Sqrt(2*math.Pi) }
func normCDF(z float64) float64 { return 0.5 * math.Erfc(-z/math.Sqrt2) }

// normInv is the inverse of normCDF: Acklam's rational approximation,
// then one step of Halley's method, which brings it to full precision.
func normInv(p float64) float64 {
	a := [...]float64{-3.969683028665376e+01, 2.209460984245205e+02, -2.759285104469687e+02, 1.383577518672690e+02, -3.066479806614716e+01, 2.506628277459239e+00}
	b := [...]float64{-5.447609879822406e+01, 1.615858368580409e+02, -1.556989798598866e+02, 6.680131188771972e+01, -1.328068155288572e+01}
	c := [...]float64{-7.784894002430293e-03, -3.223964580411365e-01, -2.400758277161838e+00, -2.549732539343734e+00, 4.374664141464968e+00, 2.938163982698783e+00}
	d := [...]float64{7.784695709041462e-03, 3.224671290700398e-01, 2.445134137142996e+00, 3.754408661907416e+00}
	const low = 0.02425
	var x float64
	switch {
	case p < low:
		q := math.Sqrt(-2 * math.Log(p))
		x = (((((c[0]*q+c[1])*q+c[2])*q+c[3])*q+c[4])*q + c[5]) / ((((d[0]*q+d[1])*q+d[2])*q+d[3])*q + 1)
	case p > 1-low:
		q := math.Sqrt(-2 * math.Log(1-p))
		x = -(((((c[0]*q+c[1])*q+c[2])*q+c[3])*q+c[4])*q + c[5]) / ((((d[0]*q+d[1])*q+d[2])*q+d[3])*q + 1)
	default:
		q := p - 0.5
		r := q * q
		x = (((((a[0]*r+a[1])*r+a[2])*r+a[3])*r+a[4])*r + a[5]) * q / (((((b[0]*r+b[1])*r+b[2])*r+b[3])*r+b[4])*r + 1)
	}
	err := normCDF(x) - p
	u := err * math.Sqrt(2*math.Pi) * math.Exp(x*x/2)
	return x - u/(1+x*u/2)
}

func fnNormSDist(e *Evaluator, args []Node) Value {
	z, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	cum := true
	if len(args) > 1 {
		if cum, err = e.boolean(args, 1); err.Kind == Error {
			return err
		}
	}
	if cum {
		return Num(normCDF(z))
	}
	return Num(normPDF(z))
}

func fnNormDist(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 3)
	if err.Kind == Error {
		return err
	}
	cum := true
	if len(args) > 3 {
		if cum, err = e.boolean(args, 3); err.Kind == Error {
			return err
		}
	}
	if v[2] <= 0 {
		return errNum
	}
	z := (v[0] - v[1]) / v[2]
	if cum {
		return Num(normCDF(z))
	}
	return Num(normPDF(z) / v[2])
}

func fnNormSInv(e *Evaluator, args []Node) Value {
	p, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	if p <= 0 || p >= 1 {
		return errNum
	}
	return Num(normInv(p))
}

func fnNormInv(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 3)
	if err.Kind == Error {
		return err
	}
	if v[0] <= 0 || v[0] >= 1 || v[2] <= 0 {
		return errNum
	}
	return Num(v[1] + v[2]*normInv(v[0]))
}

// CONFIDENCE(alpha, standard_dev, size).
func fnConfidence(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 3)
	if err.Kind == Error {
		return err
	}
	n := math.Trunc(v[2])
	if v[0] <= 0 || v[0] >= 1 || v[1] <= 0 || n < 1 {
		return errNum
	}
	return Num(normInv(1-v[0]/2) * v[1] / math.Sqrt(n))
}

func fnGamma(e *Evaluator, args []Node) Value {
	x, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	if x == 0 || (x < 0 && x == math.Trunc(x)) {
		return errNum
	}
	return Num(math.Gamma(x))
}

func fnGammaLn(e *Evaluator, args []Node) Value {
	x, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	if x <= 0 {
		return errNum
	}
	l, _ := math.Lgamma(x)
	return Num(l)
}

// ERF(lower, [upper]): the error function from 0 to lower, or between the
// two limits.
func fnErf(e *Evaluator, args []Node) Value {
	lo, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	if len(args) < 2 {
		return Num(math.Erf(lo))
	}
	hi, err := e.num(args, 1)
	if err.Kind == Error {
		return err
	}
	return Num(math.Erf(hi) - math.Erf(lo))
}

func fnExponDist(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 2)
	if err.Kind == Error {
		return err
	}
	cum, err := e.boolean(args, 2)
	if err.Kind == Error {
		return err
	}
	if v[0] < 0 || v[1] <= 0 {
		return errNum
	}
	if cum {
		return Num(-math.Expm1(-v[1] * v[0]))
	}
	return Num(v[1] * math.Exp(-v[1]*v[0]))
}

// maxTrials bounds the terms a cumulative discrete distribution may sum.
const maxTrials = 1_000_000

func fnPoisson(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 2)
	if err.Kind == Error {
		return err
	}
	cum, err := e.boolean(args, 2)
	if err.Kind == Error {
		return err
	}
	k, mean := math.Trunc(v[0]), v[1]
	if k < 0 || mean < 0 || k > maxTrials {
		return errNum
	}
	pmf := func(i float64) float64 {
		if mean == 0 {
			if i == 0 {
				return 1
			}
			return 0
		}
		l, _ := math.Lgamma(i + 1)
		return math.Exp(i*math.Log(mean) - mean - l)
	}
	if !cum {
		return Num(pmf(k))
	}
	s := 0.0
	for i := 0.0; i <= k; i++ {
		s += pmf(i)
	}
	return Num(math.Min(s, 1))
}

// BINOM.DIST(successes, trials, probability, cumulative).
func fnBinomDist(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 3)
	if err.Kind == Error {
		return err
	}
	cum, err := e.boolean(args, 3)
	if err.Kind == Error {
		return err
	}
	k, n, p := math.Trunc(v[0]), math.Trunc(v[1]), v[2]
	if k < 0 || k > n || p < 0 || p > 1 || n > maxTrials {
		return errNum
	}
	ln, _ := math.Lgamma(n + 1)
	pmf := func(i float64) float64 {
		switch {
		case p == 0:
			if i == 0 {
				return 1
			}
			return 0
		case p == 1:
			if i == n {
				return 1
			}
			return 0
		}
		a, _ := math.Lgamma(i + 1)
		b, _ := math.Lgamma(n - i + 1)
		return math.Exp(ln - a - b + i*math.Log(p) + (n-i)*math.Log1p(-p))
	}
	if !cum {
		return Num(pmf(k))
	}
	s := 0.0
	for i := 0.0; i <= k; i++ {
		s += pmf(i)
	}
	return Num(math.Min(s, 1))
}

// fnDatabase implements the D functions: D...(database, field, criteria).
// The database and the criteria are ranges whose first row holds the field
// names. A record is taken when it satisfies every filled cell of some
// criteria row; agg then works on the field's values of the records taken.
func fnDatabase(agg func(vals []Value) Value) Func {
	return func(e *Evaluator, args []Node) Value {
		if len(args) < 3 {
			return errValue
		}
		db, _ := e.rangeOf(args, 0)
		if db.Kind == Error {
			return db
		}
		crit, _ := e.rangeOf(args, 2)
		if crit.Kind == Error {
			return crit
		}
		rows, cols := db.Dims()
		crows, ccols := crit.Dims()
		if rows < 1 || cols < 1 || crows < 2 {
			return errValue
		}
		column := func(name Value) int {
			want := strings.ToLower(toText(name))
			for c := 0; c < cols; c++ {
				if strings.ToLower(toText(db.At(0, c))) == want {
					return c
				}
			}
			return -1
		}
		// The field: a name, a position counted from 1, or left out to
		// take whole records (DCOUNT and DCOUNTA allow that).
		field := -1
		whole := false
		switch f := e.Arg(args, 1); f.Kind {
		case Error:
			return f
		case Empty:
			whole = true
		case Number:
			field = int(f.Num) - 1
			if field < 0 || field >= cols {
				return errValue
			}
		default:
			if field = column(f); field < 0 {
				return errValue
			}
		}
		// Each criteria column is tied to a database column once.
		type test struct {
			col  int // database column, or -1 for a computed criterion
			crit criterion
			flag Value
		}
		tests := make([][]test, 0, crows-1)
		for r := 1; r < crows; r++ {
			var row []test
			for c := 0; c < ccols; c++ {
				cell := crit.At(r, c)
				if cell.Kind == Empty || (cell.Kind == Text && cell.Str == "") {
					continue
				}
				t := test{col: column(crit.At(0, c)), flag: cell}
				if cell.Kind == Text && !strings.ContainsAny(cell.Str[:1], "=<>") && !strings.ContainsAny(cell.Str, "*?") {
					// Plain text matches what begins with it.
					cell = Str(cell.Str + "*")
				}
				t.crit = parseCriterion(cell)
				row = append(row, t)
			}
			tests = append(tests, row)
		}
		var vals []Value
		for r := 1; r < rows; r++ {
			taken := false
			for _, row := range tests {
				ok := true
				for _, t := range row {
					if t.col < 0 {
						// A criterion under a heading that is no field is
						// a computed one: it holds TRUE or FALSE.
						b, berr := toBool(t.flag)
						ok = berr.Kind != Error && b
					} else {
						ok = t.crit.match(db.At(r, t.col))
					}
					if !ok {
						break
					}
				}
				if ok {
					taken = true
					break
				}
			}
			if !taken {
				continue
			}
			if whole {
				vals = append(vals, Num(1))
			} else {
				vals = append(vals, db.At(r, field))
			}
		}
		return agg(vals)
	}
}

func dNumbers(vals []Value) ([]float64, Value) {
	var out []float64
	for _, v := range vals {
		switch v.Kind {
		case Error:
			return nil, v
		case Number:
			out = append(out, v.Num)
		}
	}
	return out, Value{}
}

func dSum(vals []Value) Value {
	nums, err := dNumbers(vals)
	if err.Kind == Error {
		return err
	}
	s := 0.0
	for _, x := range nums {
		s += x
	}
	return Num(s)
}

func dAverage(vals []Value) Value {
	nums, err := dNumbers(vals)
	if err.Kind == Error {
		return err
	}
	if len(nums) == 0 {
		return errDiv0
	}
	s := 0.0
	for _, x := range nums {
		s += x
	}
	return Num(s / float64(len(nums)))
}

func dCount(vals []Value) Value {
	n := 0
	for _, v := range vals {
		if v.Kind == Number {
			n++
		}
	}
	return Num(float64(n))
}

func dCountA(vals []Value) Value {
	n := 0
	for _, v := range vals {
		if v.Kind != Empty {
			n++
		}
	}
	return Num(float64(n))
}

func dMax(vals []Value) Value {
	nums, err := dNumbers(vals)
	if err.Kind == Error {
		return err
	}
	if len(nums) == 0 {
		return Num(0)
	}
	m := nums[0]
	for _, x := range nums {
		m = math.Max(m, x)
	}
	return Num(m)
}

func dMin(vals []Value) Value {
	nums, err := dNumbers(vals)
	if err.Kind == Error {
		return err
	}
	if len(nums) == 0 {
		return Num(0)
	}
	m := nums[0]
	for _, x := range nums {
		m = math.Min(m, x)
	}
	return Num(m)
}

func dProduct(vals []Value) Value {
	nums, err := dNumbers(vals)
	if err.Kind == Error {
		return err
	}
	if len(nums) == 0 {
		return Num(0)
	}
	p := 1.0
	for _, x := range nums {
		p *= x
	}
	return Num(p)
}

// DGET returns the one value taken: none is #VALUE!, several are #NUM!.
func dGet(vals []Value) Value {
	switch len(vals) {
	case 0:
		return errValue
	case 1:
		return vals[0]
	}
	return errNum
}

func dSpread(stdev, sample bool) func([]Value) Value {
	return func(vals []Value) Value {
		nums, err := dNumbers(vals)
		if err.Kind == Error {
			return err
		}
		n, _, ss := moments(nums)
		if sample {
			n--
		}
		if n <= 0 {
			return errDiv0
		}
		if stdev {
			return Num(math.Sqrt(ss / n))
		}
		return Num(ss / n)
	}
}
