// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>

package formula

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Formulas that used to run for minutes or allocate without bound (found
// by FuzzParse and by probing its neighbours) now answer at once.
func TestHostileFormulasAreBounded(t *testing.T) {
	wb := testWorkbook()
	for f, want := range map[string]string{
		`NETWORKDAYS(1,1E12)`:      "#NUM!",
		`NETWORKDAYS(-5,10)`:       "#NUM!",
		`WORKDAY(1,1E12)`:          "#NUM!",
		`WORKDAY(1,-1E12)`:         "#NUM!",
		`WORKDAY(2958460,10)`:      "#NUM!",
		`WORKDAY(3,-10)`:           "#NUM!",
		`FIXED(1,1E9)`:             "#VALUE!",
		`DOLLAR(1,128)`:            "#VALUE!",
		`FIXED(1.5,3)`:             "1.500",
		`DOLLAR(1234.5,1)`:         "$1,234.5",
		`NETWORKDAYS(45292,45298)`: "5", // Mon 1 Jan 2024 .. Sun 7 Jan 2024
		`WORKDAY(45296,1)`:         "45299",
	} {
		done := make(chan string, 1)
		go func() { done <- NewCalculator(wb).Evaluate("Data", f).ToModel().Text() }()
		select {
		case got := <-done:
			if got != want {
				t.Errorf("%s = %q, want %q", f, got, want)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("%s did not finish", f)
		}
	}
}

// A date serial past the year 9999 is #NUM! for every date function.
func TestDateSerialRange(t *testing.T) {
	calc := NewCalculator(testWorkbook())
	for f, want := range map[string]string{
		"YEARFRAC(5E17,,1)":              "#NUM!",
		"YEARFRAC(1,5E17,1)":             "#NUM!",
		"YEAR(2958466)":                  "#NUM!",
		"YEAR(2958465)":                  "9999",
		"DAYS360(1E300,1)":               "#NUM!",
		"EDATE(4E15,1)":                  "#NUM!",
		"WEEKDAY(-1)":                    "#NUM!",
		"ROUND(YEARFRAC(1,2958465,1),2)": "8100",
	} {
		start := time.Now()
		if got := calc.Evaluate("Data", f).ToModel().Text(); got != want {
			t.Errorf("%s = %q, want %q", f, got, want)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("%s took %v", f, d)
		}
	}
}

func TestFormulaLengthLimit(t *testing.T) {
	ok := "1" + strings.Repeat("+1", (MaxLength-1)/2)
	if _, err := Parse(ok); err != nil {
		t.Errorf("a %d character formula: %v", len(ok), err)
	}
	for name, f := range map[string]string{
		"parens": strings.Repeat("(", 100000) + "1" + strings.Repeat(")", 100000),
		"unary":  strings.Repeat("-", 500000) + "1",
		"chain":  "1" + strings.Repeat("+1", MaxLength),
		"pct":    "1" + strings.Repeat("%", MaxLength),
	} {
		if _, err := Parse(f); !errors.Is(err, ErrSyntax) {
			t.Errorf("%s: err = %v, want ErrSyntax", name, err)
		}
	}
	// The limit counts characters, not bytes.
	if _, err := Parse(`"` + strings.Repeat("é", MaxLength-2) + `"`); err != nil {
		t.Errorf("%d two-byte characters: %v", MaxLength-2, err)
	}
}

// A reference that reaches past the data is read only up to the last used
// cell: whole columns must cost what the data costs (FuzzParse found
// XLOOKUP(,AF:X,A2:A7) building nine million cells).
func TestWholeColumnReferencesAreClipped(t *testing.T) {
	wb := testWorkbook()
	calc := NewCalculator(wb)
	start := time.Now()
	for f, want := range map[string]string{
		"XLOOKUP(,AF:X,A2:A7)":         "",
		"SUM(A:A)=SUM(A1:A1048576)":    "TRUE",
		"COUNTBLANK(X:AF)":             "9437184",
		"ROWS(A:A)":                    "1048576",
		"COLUMNS(A:XFD)":               "16384",
		"COUNTA(A:XFD)=COUNTA(A1:Z99)": "TRUE",
		"SUM(AA:AF)":                   "0",
	} {
		got := calc.Evaluate("Data", f).ToModel().Text()
		if want != "" && got != want {
			t.Errorf("%s = %q, want %q", f, got, want)
		}
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("whole-column formulas took %v", d)
	}
}

// Each formula may build maxArrayCells array cells in total. The nightly
// FuzzParse run killed its worker a second time on arrays that are computed
// rather than read: ROW(A:A)*COLUMN(A:XFD) asks for seventeen billion cells,
// and a chain of operations on a million rows repeats the cost at each step.
func TestArrayBudget(t *testing.T) {
	wb := testWorkbook()
	chain := "ROW(A:A)" + strings.Repeat("+1", 200)
	nested := strings.Repeat("TRANSPOSE(", 200) + "ROW(A:A)" + strings.Repeat(")", 200)
	for name, f := range map[string]string{
		"product":   "ROW(A:A)*COLUMN(A:XFD)",
		"sum":       "SUM(ROW(A:A)*COLUMN(A:XFD))",
		"concat":    "ROW(A:A)&COLUMN(A:XFD)",
		"chain":     chain,
		"nested":    nested,
		"unary":     strings.Repeat("-", 200) + "ROW(A:A)",
		"percent":   "ROW(A:A)" + strings.Repeat("%", 200),
		"if":        "IF(ROW(A:A)*COLUMN(A:Z)>0,1,2)",
		"sequences": "SEQUENCE(1000,1000)" + strings.Repeat("*SEQUENCE(1000,1000)", 20),
	} {
		start := time.Now()
		done := make(chan string, 1)
		go func() { done <- NewCalculator(wb).Evaluate("Data", f).ToModel().Text() }()
		select {
		case got := <-done:
			if got != "#NUM!" {
				t.Errorf("%s = %.40q, want #NUM!", name, got)
			}
			if d := time.Since(start); d > 20*time.Second { // generous: the race detector is slow
				t.Errorf("%s took %v", name, d)
			}
		case <-time.After(30 * time.Second):
			t.Fatalf("%s did not finish", name)
		}
	}
	// Within the budget nothing changes, and each formula starts afresh.
	calc := NewCalculator(wb)
	for f, want := range map[string]string{
		"SUM(ROW(A:A))=549756338176":            "TRUE",
		"SUM(ROW(A1:A1000)*COLUMN(A1:J1))":      "27527500",
		"ROWS(ROW(A:A)*2)":                      "1048576",
		"SUM(SEQUENCE(1000,1000))=500000500000": "TRUE",
		"SUM(ROW(A:A)+1)=549757386752":          "TRUE",
	} {
		if got := calc.Evaluate("Data", f).ToModel().Text(); got != want {
			t.Errorf("%s = %q, want %q", f, got, want)
		}
	}
}

// A text longer than a cell can hold is #VALUE!, as in Excel, and a formula
// may not fill an array with more text than its budget.
func TestTextLimits(t *testing.T) {
	calc := NewCalculator(testWorkbook())
	for f, want := range map[string]string{
		// Excel's limit of 32767 characters for one text.
		`LEN(REPT("a",32766)&"b")`:                             "32767",
		`LEN(REPT("a",32767)&"b")`:                             "#VALUE!",
		`LEN(REPT("é",16000)&REPT("é",16000))`:                 "32000", // characters, not bytes
		`LEN(CONCAT(REPT("a",32767),"b"))`:                     "#VALUE!",
		`LEN(CONCAT(REPT("a",32000),REPT("b",767)))`:           "32767",
		`LEN(TEXTJOIN(REPT("a",32767),FALSE,ROW(A:A)))`:        "#VALUE!",
		`LEN(TEXTJOIN(",",TRUE,ROW(A1:A5000)))`:                "23892",
		`LEN(SUBSTITUTE(REPT("a",32767),"a",REPT("b",32767)))`: "#VALUE!",
		`LEN(SUBSTITUTE(REPT("a",32767),"a","b"))`:             "32767",
		`LEN(SUBSTITUTE(REPT("a",32767),"a","bb",1))`:          "#VALUE!",
		`LEN(REPLACE(REPT("a",32767),1,1,"bb"))`:               "#VALUE!",
		`LEN(REPLACE(REPT("a",32767),1,2,"bb"))`:               "32767",
		// The budget for text held in arrays.
		`SUM(LEN(ROW(A1:A2000)&REPT("a",32000)))`: "64006893",
		`SUM(LEN(ROW(A1:A3000)&REPT("a",32000)))`: "#NUM!",
		`SUM(LEN(ROW(A:A)&REPT("a",32767)))`:      "#NUM!", // a million refused texts
		`SUM(LEN(REPT("é",16383)&ROW(A:A)&"x"))`:  "#NUM!",
		`SUM(LEN(ROW(A:A)&"abc"))=9374656`:        "TRUE",
		`SUM(LEN(ROW(A1:A9)&"abc"))`:              "36", // a fresh budget for each formula
	} {
		start := time.Now()
		if got := calc.Evaluate("Data", f).ToModel().Text(); got != want {
			t.Errorf("%s = %.40q, want %q", f, got, want)
		}
		if d := time.Since(start); d > 20*time.Second { // generous: the race detector is slow
			t.Errorf("%s took %v", f, d)
		}
	}
}

// searchWild must agree with the plain definition: the first start from
// which the pattern matches some prefix of the rest.
func TestSearchWild(t *testing.T) {
	slow := func(pat, s string) int {
		rs := []rune(s)
		for i := 0; i <= len(rs); i++ {
			for j := i; j <= len(rs); j++ {
				if wildcardMatch(pat, string(rs[i:j])) {
					return i
				}
			}
		}
		return -1
	}
	const alphabet = "ab?*~"
	next := uint32(1)
	pick := func(n int) int {
		next = next*1664525 + 1013904223
		return int(next>>16) % n
	}
	word := func(letters string, max int) string {
		b := make([]byte, pick(max+1))
		for i := range b {
			b[i] = letters[pick(len(letters))]
		}
		return string(b)
	}
	for i := 0; i < 20000; i++ {
		pat, s := word(alphabet, 5), word("ab?*", 7)
		if strings.HasSuffix(pat, "~") && !strings.HasSuffix(pat, "~~") {
			continue // a lone trailing tilde: the two disagree, and Excel takes it literally
		}
		if got, want := searchWild([]rune(pat), []rune(s)), slow(pat, s); got != want {
			t.Fatalf("searchWild(%q, %q) = %d, want %d", pat, s, got, want)
		}
	}

	calc := NewCalculator(testWorkbook())
	for f, want := range map[string]string{
		`SEARCH("?b",REPT("a",32766)&"b")`:     "32766",
		`SEARCH("a*a*a*b",REPT("a",32767))`:    "#VALUE!",
		`SEARCH("b",REPT("a",32767))`:          "#VALUE!",
		`SEARCH("É?c","xxéBC")`:                "3",
		`SEARCH("~*","a*b")`:                   "2",
		`SEARCH("b*",  "abc")`:                 "2",
		`SEARCH("",  "abc")`:                   "1",
		`SEARCH("c","abcabc",4)`:               "6",
		`SUM(SEARCH("?b",REPT("a",3000)&"b"))`: "3000",
	} {
		start := time.Now()
		if got := calc.Evaluate("Data", f).ToModel().Text(); got != want {
			t.Errorf("%s = %q, want %q", f, got, want)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("%s took %v", f, d)
		}
	}
}
