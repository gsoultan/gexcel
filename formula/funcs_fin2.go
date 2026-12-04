// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>

package formula

import "math"

func init() {
	register(map[string]Func{
		"SLN":       fnSLN,
		"SYD":       fnSYD,
		"DB":        fnDB,
		"DDB":       fnDDB,
		"EFFECT":    fnEffect,
		"NOMINAL":   fnNominal,
		"CUMIPMT":   fnCumulative(true),
		"CUMPRINC":  fnCumulative(false),
		"ISPMT":     fnISPMT,
		"RRI":       fnRRI,
		"PDURATION": fnPDuration,
		"MIRR":      fnMIRR,
		"XNPV":      fnXNPV,
		"XIRR":      fnXIRR,
		"DOLLARDE":  fnDollarFraction(true),
		"DOLLARFR":  fnDollarFraction(false),
	})
}

// maxPeriods bounds the periods a depreciation or loan schedule walks.
const maxPeriods = 100_000

func fnSLN(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 3)
	if err.Kind == Error {
		return err
	}
	if v[2] == 0 {
		return errDiv0
	}
	return Num((v[0] - v[1]) / v[2])
}

// SYD(cost, salvage, life, per).
func fnSYD(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 4)
	if err.Kind == Error {
		return err
	}
	life, per := v[2], v[3]
	if life <= 0 || per < 1 || per > life {
		return errNum
	}
	return Num((v[0] - v[1]) * (life - per + 1) * 2 / (life * (life + 1)))
}

// DB(cost, salvage, life, period, [month]): fixed declining balance. The
// rate is rounded to three decimals, as Excel does.
func fnDB(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 4)
	if err.Kind == Error {
		return err
	}
	month, err := e.numDefault(args, 4, 12)
	if err.Kind == Error {
		return err
	}
	cost, salvage, life, period := v[0], v[1], math.Trunc(v[2]), math.Trunc(v[3])
	month = math.Trunc(month)
	if cost < 0 || salvage < 0 || life < 1 || period < 1 || month < 1 || month > 12 || period > life+1 || period > maxPeriods {
		return errNum
	}
	if cost == 0 {
		return Num(0)
	}
	rate := math.Round((1-math.Pow(salvage/cost, 1/life))*1000) / 1000
	dep := cost * rate * month / 12
	total := dep
	for p := 2.0; p <= period; p++ {
		if p == life+1 {
			dep = (cost - total) * rate * (12 - month) / 12
		} else {
			dep = (cost - total) * rate
		}
		total += dep
	}
	return Num(dep)
}

// DDB(cost, salvage, life, period, [factor]): double declining balance,
// never depreciating below the salvage value.
func fnDDB(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 4)
	if err.Kind == Error {
		return err
	}
	factor, err := e.numDefault(args, 4, 2)
	if err.Kind == Error {
		return err
	}
	cost, salvage, life, period := v[0], v[1], v[2], v[3]
	if cost < 0 || salvage < 0 || life <= 0 || period < 1 || period > life || factor <= 0 || period > maxPeriods {
		return errNum
	}
	total, dep := 0.0, 0.0
	for p := 1.0; p <= period; p++ {
		dep = math.Min((cost-total)*math.Min(factor/life, 1), cost-salvage-total)
		dep = math.Max(dep, 0)
		total += dep
	}
	return Num(dep)
}

func fnEffect(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 2)
	if err.Kind == Error {
		return err
	}
	n := math.Trunc(v[1])
	if v[0] <= 0 || n < 1 {
		return errNum
	}
	return Num(math.Pow(1+v[0]/n, n) - 1)
}

func fnNominal(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 2)
	if err.Kind == Error {
		return err
	}
	n := math.Trunc(v[1])
	if v[0] <= 0 || n < 1 {
		return errNum
	}
	return Num(n * (math.Pow(1+v[0], 1/n) - 1))
}

// CUMIPMT and CUMPRINC(rate, nper, pv, start_period, end_period, type):
// the interest, or the principal, paid from one period to another.
func fnCumulative(interest bool) Func {
	return func(e *Evaluator, args []Node) Value {
		v, err := e.nums(args, 6)
		if err.Kind == Error {
			return err
		}
		rate, nper, pv := v[0], v[1], v[2]
		start, end, typ := math.Trunc(v[3]), math.Trunc(v[4]), v[5]
		if rate <= 0 || nper <= 0 || pv <= 0 || start < 1 || end < start || end > nper || (typ != 0 && typ != 1) || end > maxPeriods {
			return errNum
		}
		pay := pmt(rate, nper, pv, 0, typ == 1)
		bal, sum := pv, 0.0
		for p := 1.0; p <= end; p++ {
			// Paid at the start of a period, the first payment carries no
			// interest.
			in := -bal * rate
			if typ == 1 && p == 1 {
				in = 0
			}
			pr := pay - in
			bal += pr
			if p >= start {
				if interest {
					sum += in
				} else {
					sum += pr
				}
			}
		}
		return Num(sum)
	}
}

// ISPMT(rate, per, nper, pv): interest of a loan repaid in even amounts
// of principal.
func fnISPMT(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 4)
	if err.Kind == Error {
		return err
	}
	if v[2] == 0 {
		return errDiv0
	}
	return Num(v[3] * v[0] * (v[1]/v[2] - 1))
}

// RRI(nper, pv, fv).
func fnRRI(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 3)
	if err.Kind == Error {
		return err
	}
	if v[0] <= 0 || v[1] == 0 || v[2]/v[1] < 0 {
		return errNum
	}
	return Num(math.Pow(v[2]/v[1], 1/v[0]) - 1)
}

// PDURATION(rate, pv, fv).
func fnPDuration(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 3)
	if err.Kind == Error {
		return err
	}
	if v[0] <= 0 || v[1] <= 0 || v[2] <= 0 {
		return errNum
	}
	return Num((math.Log(v[2]) - math.Log(v[1])) / math.Log1p(v[0]))
}

// MIRR(values, finance_rate, reinvest_rate).
func fnMIRR(e *Evaluator, args []Node) Value {
	if len(args) < 3 {
		return errValue
	}
	vals, err := e.numbersOf(args[:1])
	if err.Kind == Error {
		return err
	}
	fr, err := e.num(args, 1)
	if err.Kind == Error {
		return err
	}
	rr, err := e.num(args, 2)
	if err.Kind == Error {
		return err
	}
	n := float64(len(vals))
	pos, neg := 0.0, 0.0
	for i, x := range vals {
		if x > 0 {
			pos += x / math.Pow(1+rr, float64(i+1))
		} else {
			neg += x / math.Pow(1+fr, float64(i+1))
		}
	}
	if pos == 0 || neg == 0 || n < 2 {
		return errDiv0
	}
	return Num(math.Pow(-pos*math.Pow(1+rr, n)/(neg*(1+fr)), 1/(n-1)) - 1)
}

// cashFlows reads the values and dates of XNPV and XIRR. Dates are cut to
// whole days and none may come before the first.
func (e *Evaluator) cashFlows(args []Node, vi, di int) (vals, days []float64, err Value) {
	if len(args) <= max(vi, di) {
		return nil, nil, errValue
	}
	if vals, err = e.numbersOf(args[vi : vi+1]); err.Kind == Error {
		return nil, nil, err
	}
	dates, err := e.numbersOf(args[di : di+1])
	if err.Kind == Error {
		return nil, nil, err
	}
	if len(vals) != len(dates) || len(vals) == 0 {
		return nil, nil, errNum
	}
	days = make([]float64, len(dates))
	for i, d := range dates {
		if !validSerial(d) {
			return nil, nil, errNum
		}
		days[i] = math.Trunc(d) - math.Trunc(dates[0])
		if days[i] < 0 {
			return nil, nil, errNum
		}
	}
	return vals, days, Value{}
}

func xnpv(rate float64, vals, days []float64) float64 {
	s := 0.0
	for i, v := range vals {
		s += v / math.Pow(1+rate, days[i]/365)
	}
	return s
}

// XNPV(rate, values, dates).
func fnXNPV(e *Evaluator, args []Node) Value {
	rate, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	vals, days, err := e.cashFlows(args, 1, 2)
	if err.Kind == Error {
		return err
	}
	if rate <= -1 {
		return errNum
	}
	return Num(xnpv(rate, vals, days))
}

// XIRR(values, dates, [guess]): Newton's method from the guess, then
// bisection over a bracket when Newton leaves the domain or stalls.
func fnXIRR(e *Evaluator, args []Node) Value {
	vals, days, err := e.cashFlows(args, 0, 1)
	if err.Kind == Error {
		return err
	}
	guess, err := e.numDefault(args, 2, 0.1)
	if err.Kind == Error {
		return err
	}
	pos, neg := false, false
	for _, v := range vals {
		pos = pos || v > 0
		neg = neg || v < 0
	}
	if !pos || !neg || guess <= -1 {
		return errNum
	}
	f := func(r float64) float64 { return xnpv(r, vals, days) }
	r := guess
	for i := 0; i < 100; i++ {
		y := f(r)
		d := 0.0
		for j, v := range vals {
			t := days[j] / 365
			d -= t * v / math.Pow(1+r, t+1)
		}
		if d == 0 || math.IsNaN(y) || math.IsInf(y, 0) {
			break
		}
		next := r - y/d
		if next <= -1 || math.IsNaN(next) {
			break
		}
		if math.Abs(next-r) < 1e-10 {
			return Num(next)
		}
		r = next
	}
	lo, hi := -0.999999, 1.0
	for i := 0; i < 60 && f(lo)*f(hi) > 0; i++ {
		hi *= 2
	}
	flo := f(lo)
	if flo*f(hi) > 0 || math.IsNaN(flo) {
		return errNum
	}
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		fm := f(mid)
		if fm == 0 || hi-lo < 1e-12 {
			return Num(mid)
		}
		if flo*fm < 0 {
			hi = mid
		} else {
			lo, flo = mid, fm
		}
	}
	return Num((lo + hi) / 2)
}

// DOLLARDE turns a price written as a fraction (1.02 meaning 1 and 2/16)
// into a decimal; DOLLARFR does the reverse.
func fnDollarFraction(toDecimal bool) Func {
	return func(e *Evaluator, args []Node) Value {
		v, err := e.nums(args, 2)
		if err.Kind == Error {
			return err
		}
		frac := math.Trunc(v[1])
		if frac < 0 {
			return errNum
		}
		if frac == 0 {
			return errDiv0
		}
		whole := math.Trunc(v[0])
		part := v[0] - whole
		scale := math.Pow(10, math.Ceil(math.Log10(frac)))
		if toDecimal {
			return Num(whole + part*scale/frac)
		}
		return Num(whole + part*frac/scale)
	}
}
