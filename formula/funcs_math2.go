// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>

package formula

import (
	"math"
	"strconv"
	"strings"
)

func init() {
	register(map[string]Func{
		// Trigonometry
		"ASINH": math1(math.Asinh),
		"ACOSH": math1Check(math.Acosh, func(x float64) bool { return x >= 1 }),
		"ATANH": math1Check(math.Atanh, func(x float64) bool { return x > -1 && x < 1 }),
		"COT":   math1Div(func(x float64) (float64, float64) { return math.Cos(x), math.Sin(x) }),
		"SEC":   math1Div(func(x float64) (float64, float64) { return 1, math.Cos(x) }),
		"CSC":   math1Div(func(x float64) (float64, float64) { return 1, math.Sin(x) }),
		"COTH":  math1Div(func(x float64) (float64, float64) { return math.Cosh(x), math.Sinh(x) }),
		"SECH":  math1Div(func(x float64) (float64, float64) { return 1, math.Cosh(x) }),
		"CSCH":  math1Div(func(x float64) (float64, float64) { return 1, math.Sinh(x) }),
		"ACOT":  math1(func(x float64) float64 { return math.Pi/2 - math.Atan(x) }),
		"ACOTH": math1Check(func(x float64) float64 { return math.Atanh(1 / x) }, func(x float64) bool { return math.Abs(x) > 1 }),
		// Arithmetic
		"SQRTPI":          math1Check(func(x float64) float64 { return math.Sqrt(x * math.Pi) }, func(x float64) bool { return x >= 0 }),
		"FACTDOUBLE":      fnFactDouble,
		"COMBIN":          fnCombin(false),
		"COMBINA":         fnCombin(true),
		"PERMUT":          fnPermut(false),
		"PERMUTATIONA":    fnPermut(true),
		"MULTINOMIAL":     fnMultinomial,
		"SUMX2MY2":        fnSumXY(func(x, y float64) float64 { return x*x - y*y }),
		"SUMX2PY2":        fnSumXY(func(x, y float64) float64 { return x*x + y*y }),
		"SUMXMY2":         fnSumXY(func(x, y float64) float64 { return (x - y) * (x - y) }),
		"SERIESSUM":       fnSeriesSum,
		"CEILING.PRECISE": fnPrecise(math.Ceil),
		"ISO.CEILING":     fnPrecise(math.Ceil),
		"FLOOR.PRECISE":   fnPrecise(math.Floor),
		"BASE":            fnBase,
		"DECIMAL":         fnDecimal,
		"ROMAN":           fnRoman,
		"ARABIC":          fnArabic,
		"SUBTOTAL":        fnSubtotal,
		// Matrices
		"MMULT":    fnMMult,
		"MDETERM":  fnMDeterm,
		"MINVERSE": fnMInverse,
		"MUNIT":    fnMUnit,
		// Engineering
		"BIN2DEC":   fnRadix(2, 10),
		"BIN2HEX":   fnRadix(2, 16),
		"BIN2OCT":   fnRadix(2, 8),
		"DEC2BIN":   fnRadix(10, 2),
		"DEC2HEX":   fnRadix(10, 16),
		"DEC2OCT":   fnRadix(10, 8),
		"HEX2BIN":   fnRadix(16, 2),
		"HEX2DEC":   fnRadix(16, 10),
		"HEX2OCT":   fnRadix(16, 8),
		"OCT2BIN":   fnRadix(8, 2),
		"OCT2DEC":   fnRadix(8, 10),
		"OCT2HEX":   fnRadix(8, 16),
		"BITAND":    fnBit(func(a, b uint64) uint64 { return a & b }),
		"BITOR":     fnBit(func(a, b uint64) uint64 { return a | b }),
		"BITXOR":    fnBit(func(a, b uint64) uint64 { return a ^ b }),
		"BITLSHIFT": fnBitShift(true),
		"BITRSHIFT": fnBitShift(false),
		"DELTA":     fnDelta,
		"GESTEP":    fnGeStep,
	})
}

// math1Div maps a number to num/den and gives #DIV/0! where den is zero.
func math1Div(f func(float64) (num, den float64)) Func {
	return func(e *Evaluator, args []Node) Value {
		return e.mapScalar(e.Arg(args, 0), func(v Value) Value {
			x, err := toNumber(v)
			if err.Kind == Error {
				return err
			}
			n, d := f(x)
			if d == 0 {
				return errDiv0
			}
			return Num(n / d)
		})
	}
}

// nums evaluates the first n arguments as scalar numbers.
func (e *Evaluator) nums(args []Node, n int) ([]float64, Value) {
	if len(args) < n {
		return nil, errValue
	}
	out := make([]float64, n)
	for i := range out {
		f, err := e.num(args, i)
		if err.Kind == Error {
			return nil, err
		}
		out[i] = f
	}
	return out, Value{}
}

func fnFactDouble(e *Evaluator, args []Node) Value {
	x, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	n := math.Trunc(x)
	if n < -1 || n > 300 {
		return errNum
	}
	r := 1.0
	for ; n > 1; n -= 2 {
		r *= n
	}
	return Num(r)
}

// choose returns n choose k for whole numbers, through the log gamma
// function so that a large n costs nothing.
func choose(n, k float64) float64 {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	if k <= 100_000 { // exact enough, and still cheap
		r := 1.0
		for i := 1.0; i <= k; i++ {
			r = r * (n - k + i) / i
		}
		return math.Round(r)
	}
	a, _ := math.Lgamma(n + 1)
	b, _ := math.Lgamma(k + 1)
	c, _ := math.Lgamma(n - k + 1)
	return math.Round(math.Exp(a - b - c))
}

func fnCombin(repeat bool) Func {
	return func(e *Evaluator, args []Node) Value {
		v, err := e.nums(args, 2)
		if err.Kind == Error {
			return err
		}
		n, k := math.Trunc(v[0]), math.Trunc(v[1])
		if n < 0 || k < 0 {
			return errNum
		}
		if repeat {
			if n == 0 && k == 0 {
				return Num(1)
			}
			if n == 0 {
				return errNum
			}
			return Num(choose(n+k-1, k))
		}
		if k > n {
			return errNum
		}
		return Num(choose(n, k))
	}
}

func fnPermut(repeat bool) Func {
	return func(e *Evaluator, args []Node) Value {
		v, err := e.nums(args, 2)
		if err.Kind == Error {
			return err
		}
		n, k := math.Trunc(v[0]), math.Trunc(v[1])
		if n < 0 || k < 0 {
			return errNum
		}
		if repeat {
			return Num(math.Pow(n, k))
		}
		if k > n {
			return errNum
		}
		a, _ := math.Lgamma(n + 1)
		b, _ := math.Lgamma(n - k + 1)
		return Num(math.Round(math.Exp(a - b)))
	}
}

func fnMultinomial(e *Evaluator, args []Node) Value {
	nums, err := e.numbersOf(args)
	if err.Kind == Error {
		return err
	}
	sum, den := 0.0, 0.0
	for _, x := range nums {
		x = math.Trunc(x)
		if x < 0 {
			return errNum
		}
		sum += x
		l, _ := math.Lgamma(x + 1)
		den += l
	}
	l, _ := math.Lgamma(sum + 1)
	return Num(math.Round(math.Exp(l - den)))
}

// fnSumXY sums f over the pairs of two ranges of the same size; a pair
// with a non-number on either side is skipped.
func fnSumXY(f func(x, y float64) float64) Func {
	return func(e *Evaluator, args []Node) Value {
		xs, ys, err := pairs(e, args)
		if err.Kind == Error {
			return err
		}
		s := 0.0
		for i := range xs {
			s += f(xs[i], ys[i])
		}
		return Num(s)
	}
}

func fnSeriesSum(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 3)
	if err.Kind == Error {
		return err
	}
	if len(args) < 4 {
		return errValue
	}
	coef, err := e.numbersOf(args[3:4])
	if err.Kind == Error {
		return err
	}
	s := 0.0
	for i, c := range coef {
		s += c * math.Pow(v[0], v[1]+float64(i)*v[2])
	}
	return Num(s)
}

// fnPrecise rounds to a multiple of the significance whatever its sign.
func fnPrecise(round func(float64) float64) Func {
	return func(e *Evaluator, args []Node) Value {
		x, err := e.num(args, 0)
		if err.Kind == Error {
			return err
		}
		sig, err := e.numDefault(args, 1, 1)
		if err.Kind == Error {
			return err
		}
		sig = math.Abs(sig)
		if sig == 0 || x == 0 {
			return Num(0)
		}
		return Num(round(x/sig) * sig)
	}
}

func fnBase(e *Evaluator, args []Node) Value {
	v, err := e.nums(args, 2)
	if err.Kind == Error {
		return err
	}
	minLen, err := e.numDefault(args, 2, 0)
	if err.Kind == Error {
		return err
	}
	n, radix := math.Trunc(v[0]), math.Trunc(v[1])
	if n < 0 || n >= 1<<53 || radix < 2 || radix > 36 || minLen < 0 || minLen > 255 {
		return errNum
	}
	s := strings.ToUpper(strconv.FormatInt(int64(n), int(radix)))
	if pad := int(minLen) - len(s); pad > 0 {
		s = strings.Repeat("0", pad) + s
	}
	return Str(s)
}

func fnDecimal(e *Evaluator, args []Node) Value {
	s, err := e.text(args, 0)
	if err.Kind == Error {
		return err
	}
	radix, err := e.num(args, 1)
	if err.Kind == Error {
		return err
	}
	radix = math.Trunc(radix)
	s = strings.TrimSpace(s)
	if radix < 2 || radix > 36 || len(s) > 255 {
		return errNum
	}
	r := 0.0
	for _, c := range strings.ToUpper(s) {
		d := -1
		switch {
		case c >= '0' && c <= '9':
			d = int(c - '0')
		case c >= 'A' && c <= 'Z':
			d = int(c-'A') + 10
		}
		if d < 0 || d >= int(radix) {
			return errNum
		}
		r = r*radix + float64(d)
	}
	return Num(r)
}

var romanDigits = []struct {
	v int
	s string
}{
	{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"}, {100, "C"}, {90, "XC"},
	{50, "L"}, {40, "XL"}, {10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

// ROMAN gives the classic form; the more concise forms Excel offers
// through its second argument are not produced.
func fnRoman(e *Evaluator, args []Node) Value {
	x, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	n := int(math.Trunc(x))
	if x < 0 || x > 3999 {
		return errValue
	}
	var b strings.Builder
	for _, d := range romanDigits {
		for n >= d.v {
			b.WriteString(d.s)
			n -= d.v
		}
	}
	return Str(b.String())
}

func fnArabic(e *Evaluator, args []Node) Value {
	s, err := e.text(args, 0)
	if err.Kind == Error {
		return err
	}
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) > 255 {
		return errValue
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	val := map[byte]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}
	total := 0
	for i := 0; i < len(s); i++ {
		v, ok := val[s[i]]
		if !ok {
			return errValue
		}
		if i+1 < len(s) && val[s[i+1]] > v {
			total -= v
		} else {
			total += v
		}
	}
	if neg {
		total = -total
	}
	return Num(float64(total))
}

// SUBTOTAL(function, ref, ...). The 101 to 111 forms, which leave out rows
// hidden by hand, are computed like 1 to 11: the engine does not see row
// visibility.
func fnSubtotal(e *Evaluator, args []Node) Value {
	if len(args) < 2 {
		return errValue
	}
	code, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	n := int(code)
	if n > 100 {
		n -= 100
	}
	var f Func
	switch n {
	case 1:
		f = fnAverage
	case 2:
		f = fnCount
	case 3:
		f = fnCountA
	case 4:
		f = fnMinMax(false)
	case 5:
		f = fnMinMax(true)
	case 6:
		f = fnProduct
	case 7:
		f = fnStdVar(true, true)
	case 8:
		f = fnStdVar(true, false)
	case 9:
		f = fnSum
	case 10:
		f = fnStdVar(false, true)
	case 11:
		f = fnStdVar(false, false)
	default:
		return errValue
	}
	return f(e, args[1:])
}

// maxMatrix is the largest matrix MDETERM and MINVERSE take, and
// maxMatrixWork the multiplications MMULT may do.
const (
	maxMatrix     = 256
	maxMatrixWork = 20_000_000
)

// matrix reads an argument as a rectangle of numbers.
func (e *Evaluator) matrix(args []Node, i int) ([][]float64, Value) {
	if i >= len(args) {
		return nil, errValue
	}
	v, _ := e.rangeOf(args, i)
	if v.Kind == Error {
		return nil, v
	}
	r, c := v.Dims()
	if r == 0 || c == 0 {
		return nil, errValue
	}
	out := make([][]float64, r)
	for y := range out {
		out[y] = make([]float64, c)
		for x := range out[y] {
			cell := v.At(y, x)
			if cell.Kind == Error {
				return nil, cell
			}
			if cell.Kind != Number {
				return nil, errValue
			}
			out[y][x] = cell.Num
		}
	}
	return out, Value{}
}

func matrixValue(m [][]float64) Value {
	rows := make([][]Value, len(m))
	for y, row := range m {
		rows[y] = make([]Value, len(row))
		for x, f := range row {
			rows[y][x] = Num(f)
		}
	}
	return Arr(rows)
}

func fnMMult(e *Evaluator, args []Node) Value {
	a, err := e.matrix(args, 0)
	if err.Kind == Error {
		return err
	}
	b, err := e.matrix(args, 1)
	if err.Kind == Error {
		return err
	}
	n, k, m := len(a), len(b), len(b[0])
	if len(a[0]) != k {
		return errValue
	}
	if n*m > maxMatrixWork/k || !e.spend(n, m) {
		return errNum
	}
	out := make([][]float64, n)
	for i := range out {
		out[i] = make([]float64, m)
		for j := 0; j < m; j++ {
			s := 0.0
			for x := 0; x < k; x++ {
				s += a[i][x] * b[x][j]
			}
			out[i][j] = s
		}
	}
	return matrixValue(out)
}

// eliminate reduces the square matrix a to the identity by Gauss-Jordan
// elimination with partial pivoting, applying the same steps to b when it
// is given, and returns the determinant of a. A zero determinant means a
// is singular and b is not its inverse.
func eliminate(a, b [][]float64) float64 {
	n := len(a)
	det := 1.0
	for col := 0; col < n; col++ {
		p := col
		for r := col + 1; r < n; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[p][col]) {
				p = r
			}
		}
		if a[p][col] == 0 {
			return 0
		}
		if p != col {
			a[p], a[col] = a[col], a[p]
			if b != nil {
				b[p], b[col] = b[col], b[p]
			}
			det = -det
		}
		pivot := a[col][col]
		det *= pivot
		for x := 0; x < n; x++ {
			a[col][x] /= pivot
			if b != nil {
				b[col][x] /= pivot
			}
		}
		for r := 0; r < n; r++ {
			f := a[r][col]
			if r == col || f == 0 {
				continue
			}
			for x := 0; x < n; x++ {
				a[r][x] -= f * a[col][x]
				if b != nil {
					b[r][x] -= f * b[col][x]
				}
			}
		}
	}
	return det
}

func (e *Evaluator) squareMatrix(args []Node) ([][]float64, Value) {
	a, err := e.matrix(args, 0)
	if err.Kind == Error {
		return nil, err
	}
	if len(a) != len(a[0]) || len(a) > maxMatrix {
		return nil, errValue
	}
	return a, Value{}
}

func fnMDeterm(e *Evaluator, args []Node) Value {
	a, err := e.squareMatrix(args)
	if err.Kind == Error {
		return err
	}
	return Num(eliminate(a, nil))
}

func fnMInverse(e *Evaluator, args []Node) Value {
	a, err := e.squareMatrix(args)
	if err.Kind == Error {
		return err
	}
	inv := identity(len(a))
	if eliminate(a, inv) == 0 {
		return errNum
	}
	return matrixValue(inv)
}

func identity(n int) [][]float64 {
	m := make([][]float64, n)
	for i := range m {
		m[i] = make([]float64, n)
		m[i][i] = 1
	}
	return m
}

func fnMUnit(e *Evaluator, args []Node) Value {
	x, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	n := int(x)
	if x < 1 {
		return errValue
	}
	if x > maxArrayCells || !e.spend(n, n) {
		return errNum
	}
	return matrixValue(identity(n))
}

// fnRadix converts between the bases Excel's engineering functions know.
// Binary, octal and hexadecimal numbers have ten digits and are two's
// complement: the top bit of the ten digits is the sign.
func fnRadix(from, to int) Func {
	digits := func(base int) (bits uint, max float64) {
		switch base {
		case 2:
			return 10, 1 << 9
		case 8:
			return 30, 1 << 29
		}
		return 40, 1 << 39
	}
	return func(e *Evaluator, args []Node) Value {
		v := e.Arg(args, 0)
		if v.Kind == Error {
			return v
		}
		var n float64
		if from == 10 {
			f, err := toNumber(v)
			if err.Kind == Error {
				return err
			}
			n = math.Trunc(f)
		} else {
			s := strings.TrimSpace(toText(v))
			if len(s) > 10 {
				return errNum
			}
			if s == "" {
				s = "0"
			}
			u, perr := strconv.ParseUint(s, from, 64)
			if perr != nil {
				return errNum
			}
			bits, _ := digits(from)
			n = float64(u)
			if len(s) == 10 && u>>(bits-1) == 1 {
				n -= math.Pow(2, float64(bits))
			}
		}
		if to == 10 {
			return Num(n)
		}
		bits, max := digits(to)
		if n < -max || n >= max {
			return errNum
		}
		places, err := e.numDefault(args, 1, 0)
		if err.Kind == Error {
			return err
		}
		if len(args) > 1 && (places < 1 || places > 10) {
			return errNum
		}
		if n < 0 {
			// Negative numbers take all ten digits; places is ignored.
			u := uint64(n + math.Pow(2, float64(bits)))
			return Str(strings.ToUpper(strconv.FormatUint(u, to)))
		}
		s := strings.ToUpper(strconv.FormatUint(uint64(n), to))
		if len(args) > 1 {
			if len(s) > int(places) {
				return errNum
			}
			s = strings.Repeat("0", int(places)-len(s)) + s
		}
		return Str(s)
	}
}

// maxBits is the largest number the BIT functions take: 2^48 - 1.
const maxBits = 1<<48 - 1

func bitArg(f float64) (uint64, bool) {
	if f < 0 || f > maxBits || f != math.Trunc(f) {
		return 0, false
	}
	return uint64(f), true
}

func fnBit(op func(a, b uint64) uint64) Func {
	return func(e *Evaluator, args []Node) Value {
		v, err := e.nums(args, 2)
		if err.Kind == Error {
			return err
		}
		a, ok1 := bitArg(v[0])
		b, ok2 := bitArg(v[1])
		if !ok1 || !ok2 {
			return errNum
		}
		return Num(float64(op(a, b)))
	}
}

func fnBitShift(left bool) Func {
	return func(e *Evaluator, args []Node) Value {
		v, err := e.nums(args, 2)
		if err.Kind == Error {
			return err
		}
		a, ok := bitArg(v[0])
		shift := math.Trunc(v[1])
		if !ok || math.Abs(shift) > 53 {
			return errNum
		}
		if !left {
			shift = -shift
		}
		var r uint64
		if shift >= 0 {
			r = a << uint(shift)
		} else {
			r = a >> uint(-shift)
		}
		if r > maxBits {
			return errNum
		}
		return Num(float64(r))
	}
}

func fnDelta(e *Evaluator, args []Node) Value {
	a, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	b, err := e.numDefault(args, 1, 0)
	if err.Kind == Error {
		return err
	}
	if a == b {
		return Num(1)
	}
	return Num(0)
}

func fnGeStep(e *Evaluator, args []Node) Value {
	a, err := e.num(args, 0)
	if err.Kind == Error {
		return err
	}
	b, err := e.numDefault(args, 1, 0)
	if err.Kind == Error {
		return err
	}
	if a >= b {
		return Num(1)
	}
	return Num(0)
}
