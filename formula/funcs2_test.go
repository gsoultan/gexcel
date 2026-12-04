// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>

package formula

import (
	"math"
	"strconv"
	"testing"
)

// The expected values are the ones Microsoft's function reference gives
// for the same arguments, unless a comment says otherwise.
func TestMoreFunctions(t *testing.T) {
	const db = `{"Tree","Height","Age","Yield","Profit";"Apple",18,20,14,105;"Pear",12,12,10,96;"Cherry",13,14,9,105;"Apple",14,15,10,75;"Pear",9,8,8,76.8;"Apple",8,9,6,45}`
	const xs, ys = `{2,3,9,1,8,7,5}`, `{6,5,11,7,5,4,4}`
	const flows, dates = `{-10000,2750,4250,3250,2750}`, `{39448,39508,39751,39859,39904}`
	for _, c := range []struct{ f, want string }{
		// Trigonometry
		{"COT(30)", "-0.156119952"}, {"SEC(45)", "1.903594407"}, {"CSC(15)", "1.537780562"},
		{"ACOT(2)", "0.463647609"}, {"ACOTH(6)", "0.168236118"}, {"ASINH(-2.5)", "-1.647231146"},
		{"ACOSH(10)", "2.993222846"}, {"ATANH(-0.1)", "-0.100335348"}, {"COTH(2)", "1.037314721"},
		{"SECH(45)", "5.72504E-20"}, {"CSCH(1.5)", "0.469642441"}, {"COT(0)", "#DIV/0!"},
		{"ACOSH(0.5)", "#NUM!"}, {"SUM(COT({1,2}))", "0.184434968"},
		// Arithmetic
		{"SQRTPI(2)", "2.506628275"}, {"FACTDOUBLE(6)", "48"}, {"FACTDOUBLE(7)", "105"},
		{"FACTDOUBLE(1E300)", "#NUM!"}, {"COMBIN(8,2)", "28"}, {"ROUND(COMBIN(100,50)/1E29,10)", "1.0089134455"},
		{"COMBIN(1E15,2)>0", "TRUE"}, {"COMBIN(2,3)", "#NUM!"}, {"COMBINA(4,3)", "20"},
		{"COMBINA(10,3)", "220"}, {"PERMUT(100,3)", "970200"}, {"PERMUT(3,2)", "6"},
		{"PERMUTATIONA(3,2)", "9"}, {"MULTINOMIAL(2,3,4)", "1260"},
		{"SUMX2MY2(" + xs + "," + ys + ")", "-55"}, {"SUMX2PY2(" + xs + "," + ys + ")", "521"},
		{"SUMXMY2(" + xs + "," + ys + ")", "79"},
		{"SERIESSUM(PI()/4,0,2,{1,-0.5,0.041666667,-0.001388889})", "0.707103215"},
		{"CEILING.PRECISE(4.3)", "5"}, {"CEILING.PRECISE(-4.3)", "-4"}, {"CEILING.PRECISE(4.3,2)", "6"},
		{"CEILING.PRECISE(4.3,-2)", "6"}, {"ISO.CEILING(-4.3,2)", "-4"}, {"FLOOR.PRECISE(-3.2,-1)", "-4"},
		{"FLOOR.PRECISE(3.2,1)", "3"}, {"FLOOR.PRECISE(-3.2,1)", "-4"}, {"FLOOR.PRECISE(3.2,0)", "0"},
		{"BASE(7,2)", "111"}, {"BASE(100,16)", "64"}, {"BASE(15,2,10)", "0000001111"},
		{"BASE(255,16)", "FF"}, {"BASE(1,1)", "#NUM!"}, {`DECIMAL("FF",16)`, "255"},
		{`DECIMAL("zap",36)`, "45745"}, {`DECIMAL("12",2)`, "#NUM!"}, {"ROMAN(499)", "CDXCIX"},
		{"ROMAN(2026)", "MMXXVI"}, {"ROMAN(4000)", "#VALUE!"}, {`ARABIC("mcmxii")`, "1912"},
		{`ARABIC("LVII")`, "57"}, {`ARABIC("-IX")`, "-9"}, {`ARABIC("abc")`, "#VALUE!"},
		{"SUBTOTAL(9,B2:B4)", "18"}, {"SUBTOTAL(109,B2:B4)", "18"}, {"SUBTOTAL(1,B2:B4)", "6"},
		{"SUBTOTAL(4,B2:B4,C2:C4)", "10"}, {"SUBTOTAL(2,A1:E5)", "11"}, {"SUBTOTAL(12,B2:B4)", "#VALUE!"},
		// Matrices
		{"SUM(MMULT({1,3;7,2},{2,0;0,2}))", "26"}, {"INDEX(MMULT({1,3;7,2},{2,0;0,2}),2,1)", "14"},
		{"ROWS(MMULT({1,2,3;4,5,6},{1;2;3}))", "2"}, {"INDEX(MMULT({1,2,3;4,5,6},{1;2;3}),2,1)", "32"},
		{"MMULT({1,2},{1,2})", "#VALUE!"}, {`MMULT({1,"a"},{1;2})`, "#VALUE!"},
		{"MDETERM({3,6,1;1,1,0;3,10,2})", "1"}, {"MDETERM({1,3,8,5;1,3,6,1;1,1,1,0;7,3,10,2})", "88"},
		{"MDETERM({1,2;2,4})", "0"}, {"MDETERM({1,2,3;4,5,6})", "#VALUE!"},
		{"INDEX(MINVERSE({4,-1;2,0}),1,2)", "0.5"}, {"INDEX(MINVERSE({4,-1;2,0}),2,1)", "-1"},
		{"INDEX(MINVERSE({4,-1;2,0}),2,2)", "2"}, {"MINVERSE({1,2;2,4})", "#NUM!"},
		{"SUM(MMULT({1,2,1;3,4,-1;0,2,0},MINVERSE({1,2,1;3,4,-1;0,2,0})))", "3"},
		{"SUM(MUNIT(3))", "3"}, {"COLUMNS(MUNIT(4))", "4"}, {"MUNIT(0)", "#VALUE!"}, {"MUNIT(1E9)", "#NUM!"},
		// Engineering
		{"BIN2DEC(1100100)", "100"}, {"BIN2DEC(1111111111)", "-1"}, {"BIN2DEC(12)", "#NUM!"},
		{"BIN2HEX(11111011,4)", "00FB"}, {"BIN2HEX(1110)", "E"}, {"BIN2HEX(1111111111)", "FFFFFFFFFF"},
		{"BIN2OCT(1001,3)", "011"}, {"BIN2OCT(1100100)", "144"}, {"BIN2OCT(1111111111)", "7777777777"},
		{"DEC2BIN(9,4)", "1001"}, {"DEC2BIN(-100)", "1110011100"}, {"DEC2BIN(512)", "#NUM!"},
		{"DEC2BIN(9,2)", "#NUM!"}, {"DEC2HEX(100,4)", "0064"}, {"DEC2HEX(-54)", "FFFFFFFFCA"},
		{"DEC2HEX(28)", "1C"}, {"DEC2OCT(58,3)", "072"}, {"DEC2OCT(-100)", "7777777634"},
		{`HEX2BIN("F",8)`, "00001111"}, {`HEX2BIN("B7")`, "10110111"}, {`HEX2BIN("FFFFFFFFFF")`, "1111111111"},
		{`HEX2DEC("A5")`, "165"}, {`HEX2DEC("FFFFFFFF5B")`, "-165"}, {`HEX2DEC("3DA408B9")`, "1034160313"},
		{`HEX2OCT("F",3)`, "017"}, {`HEX2OCT("3B4E")`, "35516"}, {`HEX2OCT("FFFFFFFF00")`, "7777777400"},
		{"OCT2BIN(3,3)", "011"}, {"OCT2BIN(7777777000)", "1000000000"}, {"OCT2DEC(54)", "44"},
		{"OCT2DEC(7777777533)", "-165"}, {"OCT2HEX(100,4)", "0040"}, {"OCT2HEX(7777777533)", "FFFFFFFF5B"},
		{"BITAND(13,25)", "9"}, {"BITOR(23,5)", "23"}, {"BITXOR(5,3)", "6"}, {"BITLSHIFT(4,2)", "16"},
		{"BITRSHIFT(13,2)", "3"}, {"BITLSHIFT(13,-2)", "3"}, {"BITAND(-1,1)", "#NUM!"},
		{"BITAND(1.5,1)", "#NUM!"}, {"BITLSHIFT(1,48)", "#NUM!"}, {"DELTA(5,4)", "0"}, {"DELTA(5,5)", "1"},
		{"DELTA(0.5)", "0"}, {"GESTEP(5,4)", "1"}, {"GESTEP(-4,-5)", "1"}, {"GESTEP(-1)", "0"},
		// Descriptive statistics
		{"AVEDEV(4,5,6,7,5,4,3)", "1.020408163"}, {"DEVSQ(4,5,8,7,11,4,3)", "48"},
		{"HARMEAN(4,5,8,7,11,4,3)", "5.028375962"}, {"HARMEAN(1,0)", "#NUM!"},
		{"KURT(3,4,5,2,3,4,5,6,4,7)", "-0.151799637"}, {"KURT(1,2,3)", "#DIV/0!"},
		{"SKEW(3,4,5,2,3,4,5,6,4,7)", "0.359543071"}, {"SKEW.P(3,4,5,2,3,4,5,6,4,7)", "0.303193339"},
		{"TRIMMEAN({4,5,6,7,2,3,4,5,1,2,3},0.2)", "3.777777778"}, {"TRIMMEAN({1,2,3},1)", "#NUM!"},
		{"RANK.AVG(94,{89,88,92,101,94,97,95})", "4"}, {"RANK.AVG(2,{1,2,2,3})", "2.5"},
		{"RANK.AVG(2,{1,2,2,3},1)", "2.5"}, {"RANK.AVG(9,{1,2})", "#N/A"},
		{"QUARTILE.EXC({6,7,15,36,39,40,41,42,43,47,49},1)", "15"},
		{"QUARTILE.EXC({6,7,15,36,39,40,41,42,43,47,49},3)", "43"}, {"QUARTILE.EXC({1,2,3},4)", "#NUM!"},
		{"PERCENTRANK.INC({13,12,11,8,4,3,2,1,1,1},2)", "0.333"}, {"PERCENTRANK({13,12,11,8,4,3,2,1,1,1},4)", "0.555"},
		{"PERCENTRANK.INC({13,12,11,8,4,3,2,1,1,1},8)", "0.666"}, {"PERCENTRANK.INC({13,12,11,8,4,3,2,1,1,1},5)", "0.583"},
		{"PERCENTRANK.INC({13,12,11,8,4,3,2,1,1,1},14)", "#N/A"},
		{"PERCENTRANK.EXC({1,2,3,6,6,6,7,8,9},7)", "0.7"}, {"PERCENTRANK.EXC({1,2,3,6,6,6,7,8,9},5.43)", "0.381"},
		{"PERCENTRANK.EXC({1,2,3,6,6,6,7,8,9},5.43,1)", "0.3"},
		{"ROWS(MODE.MULT({1,2,3,4,3,2,1,2,3,5,6,1}))", "3"}, {"SUM(MODE.MULT({1,2,3,4,3,2,1,2,3,5,6,1}))", "6"},
		{"MODE.MULT({1,2,3})", "#N/A"},
		{`TEXTJOIN(",",1,FREQUENCY({79,85,78,85,50,81,95,88,97},{70,79,89}))`, "1,2,4,2"},
		{`TEXTJOIN(",",1,FREQUENCY({79,85,78,85,50,81,95,88,97},{89,70,79}))`, "4,1,2,2"},
		{"ROWS(FREQUENCY({1,2},{1}))", "2"},
		// Two variables
		{"COVARIANCE.P({3,2,4,5,6},{9,7,12,15,17})", "5.2"}, {"COVAR({3,2,4,5,6},{9,7,12,15,17})", "5.2"},
		{"COVARIANCE.S({2,4,8},{5,11,12})", "9.666666667"}, {"RSQ(" + xs + "," + ys + ")", "0.057950192"},
		{"STEYX(" + xs + "," + ys + ")", "3.305718950"}, {"FORECAST(30,{6,7,9,15,21},{20,28,31,38,40})", "10.60725309"},
		{"FORECAST.LINEAR(30,{6,7,9,15,21},{20,28,31,38,40})", "10.60725309"},
		// Ranges of two columns pair cell by cell (they did not before).
		{"CORREL({1,2;3,4},{2,4;6,9})", "0.994376713"}, {"SUMXMY2({1,2;3,4},{0,0;0,0})", "30"},
		// Distributions
		{"STANDARDIZE(42,40,1.5)", "1.333333333"}, {"STANDARDIZE(42,40,0)", "#NUM!"},
		{"FISHER(0.75)", "0.972955075"}, {"FISHERINV(0.972955)", "0.75"}, {"PHI(0.75)", "0.301137432"},
		{"GAUSS(2)", "0.477249868"}, {"NORM.S.DIST(1.333333,TRUE)", "0.908788726"},
		{"NORM.S.DIST(1.333333,FALSE)", "0.164010148"}, {"NORMSDIST(1.333333)", "0.908788726"},
		{"NORM.DIST(42,40,1.5,TRUE)", "0.90878878"}, {"NORM.DIST(42,40,1.5,FALSE)", "0.10934005"},
		{"NORMDIST(42,40,1.5,TRUE)", "0.90878878"}, {"NORM.S.INV(0.908789)", "1.33333467"},
		{"NORMSINV(0.5)", "0"}, {"NORM.S.INV(0.975)", "1.959963985"}, {"NORM.S.INV(1E-10)", "-6.361340902"},
		{"NORM.S.INV(1)", "#NUM!"}, {"NORM.INV(0.908789,40,1.5)", "42.000002"},
		{"NORMINV(0.908789,40,1.5)", "42.000002"}, {"CONFIDENCE.NORM(0.05,2.5,50)", "0.692951912"},
		{"CONFIDENCE(0.05,2.5,50)", "0.692951912"}, {"GAMMA(2.5)", "1.329340388"},
		{"GAMMA(-3.75)", "0.267866129"}, {"GAMMA(0)", "#NUM!"}, {"GAMMA(-2)", "#NUM!"},
		{"GAMMALN(4)", "1.791759469"}, {"GAMMALN.PRECISE(4)", "1.791759469"}, {"GAMMALN(0)", "#NUM!"},
		{"ERF(0.745)", "0.707928920"}, {"ERF(1)", "0.842700793"}, {"ERF(0,1)", "0.842700793"},
		{"ERF.PRECISE(0.745)", "0.707928920"}, {"ERFC(1)", "0.157299207"}, {"ERFC.PRECISE(1)", "0.157299207"},
		{"EXPON.DIST(0.2,10,TRUE)", "0.864664717"}, {"EXPONDIST(0.2,10,FALSE)", "1.353352832"},
		{"POISSON.DIST(2,5,TRUE)", "0.124652019"}, {"POISSON(2,5,FALSE)", "0.084224337"},
		{"POISSON.DIST(0,0,TRUE)", "1"}, {"POISSON.DIST(1E9,5,TRUE)", "#NUM!"},
		{"BINOM.DIST(6,10,0.5,FALSE)", "0.205078125"}, {"BINOMDIST(6,10,0.5,TRUE)", "0.828125"},
		{"BINOM.DIST(3,3,1,TRUE)", "1"}, {"BINOM.DIST(4,3,0.5,TRUE)", "#NUM!"},
		// Database
		{"LET(d," + db + `,DSUM(d,"Profit",{"Tree";"Apple"}))`, "225"},
		{"LET(d," + db + `,DSUM(d,5,{"Tree";"Apple"}))`, "225"},
		{"LET(d," + db + `,DSUM(d,"profit",{"Tree","Height";"Apple",">10";"Pear",""}))`, "352.8"},
		{"LET(d," + db + `,DCOUNT(d,"Age",{"Tree","Height","Height";"Apple",">10","<16"}))`, "1"},
		{"LET(d," + db + `,DCOUNT(d,,{"Tree";"Pear"}))`, "2"},
		{"LET(d," + db + `,DCOUNTA(d,"Profit",{"Tree";"Apple"}))`, "3"},
		{"LET(d," + db + `,DMAX(d,"Profit",{"Tree";"Apple";"Pear"}))`, "105"},
		{"LET(d," + db + `,DMIN(d,"Profit",{"Tree";"Apple";"Pear"}))`, "45"},
		{"LET(d," + db + `,DAVERAGE(d,"Yield",{"Tree","Height";"Apple",">10"}))`, "12"},
		{"LET(d," + db + `,DAVERAGE(d,"Yield",{"Tree";"Plum"}))`, "#DIV/0!"},
		{"LET(d," + db + `,DGET(d,"Yield",{"Tree","Height";"Pear",">10"}))`, "10"},
		{"LET(d," + db + `,DGET(d,"Yield",{"Tree";"Pear"}))`, "#NUM!"},
		{"LET(d," + db + `,DGET(d,"Yield",{"Tree";"Plum"}))`, "#VALUE!"},
		{"LET(d," + db + `,DPRODUCT(d,"Yield",{"Tree","Height";"Apple",">10"}))`, "140"},
		{"LET(d," + db + `,DSTDEV(d,"Yield",{"Tree";"Apple";"Pear"}))`, "2.966479395"},
		{"LET(d," + db + `,DSTDEVP(d,"Yield",{"Tree";"Apple";"Pear"}))`, "2.653299832"},
		{"LET(d," + db + `,DVAR(d,"Yield",{"Tree";"Apple";"Pear"}))`, "8.8"},
		{"LET(d," + db + `,DVARP(d,"Yield",{"Tree";"Apple";"Pear"}))`, "7.04"},
		{"LET(d," + db + `,DSUM(d,"Yield",{"Tree";"App"}))`, "30"}, // text matches what begins with it
		{"LET(d," + db + `,DSUM(d,"Yield",{"Tree";"=App"}))`, "0"}, // an equals sign asks for the whole text
		{"LET(d," + db + `,DSUM(d,"Yield",{"Any";TRUE}))`, "57"},   // a computed criterion
		{"LET(d," + db + `,DSUM(d,"Nothing",{"Tree";"Apple"}))`, "#VALUE!"},
		{`DSUM(A1:E4,"Qty",{"Name";"b"})`, "5"}, {`DSUM(A1:E4,"Qty",{"Price";">1"})`, "13"},
		// Financial
		{"SLN(30000,7500,10)", "2250"}, {"SLN(1,1,0)", "#DIV/0!"}, {"SYD(30000,7500,10,1)", "4090.909091"},
		{"SYD(30000,7500,10,10)", "409.0909091"}, {"SYD(1,1,10,11)", "#NUM!"},
		{"DB(1000000,100000,6,1,7)", "186083.3333"}, {"DB(1000000,100000,6,2,7)", "259639.4167"},
		{"DB(1000000,100000,6,6,7)", "55841.75704"}, {"DB(1000000,100000,6,7,7)", "15845.09856"},
		{"DB(1000000,100000,6,8,7)", "#NUM!"}, {"DB(1,1,1E15,1E15)", "#NUM!"},
		{"DDB(2400,300,10*365,1)", "1.315068493"}, {"DDB(2400,300,10*12,1,2)", "40"},
		{"DDB(2400,300,10,1,2)", "480"}, {"DDB(2400,300,10,2,1.5)", "306"}, {"DDB(2400,300,10,10)", "22.1225472"},
		{"EFFECT(0.0525,4)", "0.053542667"}, {"NOMINAL(0.053543,4)", "0.05250032"}, {"EFFECT(0,4)", "#NUM!"},
		{"CUMIPMT(0.09/12,30*12,125000,13,24,0)", "-11135.23213"}, {"CUMIPMT(0.09/12,30*12,125000,1,1,0)", "-937.5"},
		{"CUMPRINC(0.09/12,30*12,125000,13,24,0)", "-934.1071234"},
		{"CUMPRINC(0.09/12,30*12,125000,1,1,0)", "-68.27827118"},
		{"CUMIPMT(0.09/12,360,125000,1,1,1)", "0"}, {"CUMIPMT(0.09/12,360,125000,2,1,0)", "#NUM!"},
		// With payments at the start of a period the two still add up to the payments made.
		{"ROUND(CUMIPMT(0.01,12,1000,1,12,1)+CUMPRINC(0.01,12,1000,1,12,1)-12*PMT(0.01,12,1000,0,1),6)", "0"},
		{"ROUND(CUMPRINC(0.01,12,1000,1,12,1),6)", "-1000"},
		{"ISPMT(0.1/12,1,3*12,8000000)", "-64814.81481"}, {"RRI(96,10000,11000)", "0.000993307"},
		{"PDURATION(2.5%,2000,2200)", "3.859866163"}, {"PDURATION(0,1,2)", "#NUM!"},
		{"MIRR({-120000,39000,30000,21000,37000,46000},0.1,0.12)", "0.126094130"},
		{"MIRR({-120000,39000,30000,21000},0.1,0.12)", "-0.048044655"}, {"MIRR({1,2,3},0.1,0.12)", "#DIV/0!"},
		{"XNPV(0.09," + flows + "," + dates + ")", "2086.647602"}, {"XIRR(" + flows + "," + dates + ")", "0.373362535"},
		{"XIRR(" + flows + "," + dates + ",-0.9)", "0.373362535"}, {"XIRR({1,2},{1,2})", "#NUM!"},
		{"XIRR({-1,2},{2,1})", "#NUM!"}, {"XNPV(0.09,{1,2},{1})", "#NUM!"},
		{"DOLLARDE(1.02,16)", "1.125"}, {"DOLLARDE(1.1,32)", "1.3125"}, {"DOLLARFR(1.125,16)", "1.02"},
		{"DOLLARFR(1.125,32)", "1.04"}, {"DOLLARDE(1.1,0)", "#DIV/0!"},
	} {
		got := NewCalculator(testWorkbook()).Evaluate("Data", c.f).ToModel().Text()
		if got == c.want {
			continue
		}
		g, gerr := strconv.ParseFloat(got, 64)
		w, werr := strconv.ParseFloat(c.want, 64)
		if gerr == nil && werr == nil && math.Abs(g-w) <= 5e-7*math.Max(1, math.Abs(w)) {
			continue
		}
		t.Errorf("%s = %s, want %s", c.f, got, c.want)
	}
}

func TestWholeRowReferences(t *testing.T) {
	calc := NewCalculator(testWorkbook())
	for f, want := range map[string]string{
		"SUM(2:2)":               "46041.5",
		"SUM(2:3)":               "92119.75",
		"SUM($2:$3)":             "92119.75",
		"SUM(2:$3)":              "92119.75",
		"SUM(Data!2:2)":          "46041.5",
		"SUM('Other Sheet'!1:2)": "300",
		"COLUMNS(1:1)":           "16384",
		"ROWS(2:4)":              "3",
		"COUNTA(1:1)":            "5",
		"INDEX(1:1,1,2)":         "Qty",
		`MATCH("Price",1:1,0)`:   "3",
		`HLOOKUP("Qty",1:4,3,0)`: "5",
		`SUM(INDIRECT("3:3"))`:   "46078.25",
		"SUM(INDEX(2:3,2,0))":    "46078.25",
		"COUNT(1:1048576)":       "11",
		"SUM(1:1)+1":             "1",
		"1:1":                    "Name", // implicit intersection in column A
		"SUM(1:1048577)":         "#NAME?",
		"SUM(0:1)":               "#NAME?",
		"SUM(B2:B4)/2:2":         "#VALUE!",
		"SUM(B2:B4)*1.5":         "27",
	} {
		if got := calc.Evaluate("Data", f).ToModel().Text(); got != want {
			t.Errorf("%s = %q, want %q", f, got, want)
		}
	}
	for _, f := range []string{"SUM(2:2)", "SUM($2:$3)", "SUM(2:$3)", "SUM(Data!2:2)", "MATCH(1,1:1,0)+SUM(3:4)"} {
		n, err := Parse(f)
		if err != nil {
			t.Errorf("Parse(%s): %v", f, err)
			continue
		}
		if got := String(n); got != f {
			t.Errorf("String(Parse(%s)) = %s", f, got)
		}
	}
}

// OFFSET moves from where the reference is, whether or not it is written
// with dollar signs.
func TestOffsetOfAbsoluteReferences(t *testing.T) {
	calc := NewCalculator(testWorkbook())
	for f, want := range map[string]string{
		"OFFSET($A$1,1,1)":          "3",
		"OFFSET(A1,1,1)":            "3",
		"OFFSET($A1,1,1)":           "3",
		"SUM(OFFSET($B$2,0,0,3,2))": "23.75",
		"SUM(OFFSET(B2,0,0,3,2))":   "23.75",
		"SUM(OFFSET(B:B,0,1))":      "5.75",
		"SUM(OFFSET($B:$B,0,1))":    "5.75",
		"ROWS(OFFSET(B:B,0,1))":     "1048576",
		"SUM(OFFSET(2:2,1,0))":      "46078.25",
		"COLUMNS(OFFSET(2:2,1,0))":  "16384",
		"OFFSET($A$1,-1,0)":         "#REF!",
		"OFFSET(A1,1E300,0)":        "#REF!",
		"OFFSET(A1,0,0,1E300)":      "#REF!",
		"OFFSET(XFD1,0,1)":          "#REF!",
		"SUM(OFFSET(B:B,0,16383))":  "#REF!",
	} {
		if got := calc.Evaluate("Data", f).ToModel().Text(); got != want {
			t.Errorf("%s = %q, want %q", f, got, want)
		}
	}
}
