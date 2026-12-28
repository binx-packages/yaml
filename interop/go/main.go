// The Go side of the comparison with gopkg.in/yaml.v3 and goccy/go-yaml.
//
//	go run . make 3000 1 > cases.json     random values, as each library writes them
//	go run . read ours.json               reads what BinX wrote with both libraries
//	go run . suite ../../tests/data/yaml-test-suite/cases.json   the test suite's cases, with both
//	go run . damage cases.json 5 1 > d.json   the test suite's texts, damaged, and what yaml.v3 says of them
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	goccy "github.com/goccy/go-yaml"
	yaml "gopkg.in/yaml.v3"
)

type Case struct {
	Value string   `json:"value"`
	Texts []string `json:"texts"`
}

type Verdict struct {
	Text string `json:"text"`
	OK   bool   `json:"ok"`
	// The value as JSON, "" when it has no JSON form or a date in it.
	Value string `json:"value"`
	Error string `json:"error"`
}

var words = []string{"Montreal", "Laval", "no", "yes", "on", "Off", "y", "null", "~", "true", "False", "1.0", "0x1F", "0o17", "017", "1_000", "1e3", "1:30",
	"2026-12-27", "2026-12-27T09:30:00Z", "", " ", " a", "a ", "- a", "-", "?", ": ", "a: b", "a #b", "#", "a:", "é", "日本", "😀", "'", "\"", "\\", "\\n", "it's",
	"[", "]", "{a}", "a, b", "&a", "*a", "!a", "%a", "@a", "`", "|", ">", "=", "<<", "---", "--- a", "...", ".inf", ".nan", ".5", "+1", "-0", "a\nb", "a\nb\n", "a\n\n",
	"\n", "\na", "  a\nb", "a\n  b\n\nc", "\t", "a\tb", "\ta\nb", "a\r\nb", "\x01", "\x7f", "\u0085", "\u2028", "\ufeff", "\u00a0", "a \nb", "a\n \nb", " \n a", "0b1", "0", "-", "--", "a: ", "é\nb"}

func text(r *rand.Rand) string {
	n := 1 + r.Intn(2)
	s := ""
	for i := 0; i < n; i++ {
		s += words[r.Intn(len(words))]
	}
	return s
}

func value(r *rand.Rand, depth int) any {
	k := r.Intn(12)
	if depth > 3 && k > 8 {
		k = 0
	}
	switch {
	case k < 5:
		return text(r)
	case k == 5:
		return r.Intn(2000) - 1000
	case k == 6:
		return float64(r.Intn(100000)) / 64
	case k == 7:
		return r.Intn(2) == 0
	case k == 8:
		return nil
	case k == 9 || k == 10:
		m := map[string]any{}
		for i := r.Intn(4); i > 0; i-- {
			m[text(r)] = value(r, depth+1)
		}
		return m
	default:
		l := []any{}
		for i := r.Intn(4); i > 0; i-- {
			l = append(l, value(r, depth+1))
		}
		return l
	}
}

// A decoded value in the shape encoding/json gives; ok is false for what JSON lacks.
func plain(v any) (any, bool) {
	switch x := v.(type) {
	case nil, bool, string:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint64:
		return float64(x), true
	case float64:
		return x, !math.IsNaN(x) && !math.IsInf(x, 0)
	case time.Time:
		return nil, false
	case []any:
		out := []any{}
		for _, i := range x {
			p, ok := plain(i)
			if !ok {
				return nil, false
			}
			out = append(out, p)
		}
		return out, true
	case map[string]any:
		out := map[string]any{}
		for k, i := range x {
			p, ok := plain(i)
			if !ok {
				return nil, false
			}
			out[k] = p
		}
		return out, true
	}
	return nil, false
}

func safely(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return f()
}

// Whether a library reads a text as the value wanted. Both write some texts
// that they read as something else: those are left out of the comparison.
//
// yaml.v3 also breaks lines at U+0085, U+2028 and U+2029, as YAML 1.1 did;
// YAML 1.2 says they're characters like the others. Left out too.
func reads(name, text, want string) bool {
	if strings.ContainsAny(text, "\u0085\u2028\u2029") {
		return false
	}
	_, _, ok := look(name, text, want)
	return ok
}

func check(name, text, want string) bool {
	got, err, ok := look(name, text, want)
	if !ok {
		fmt.Printf("%s reads\n%s\nas %#v (%v)\nnot %s\n==========\n", name, strconv.Quote(text), got, err, want)
	}
	return ok
}

func look(name, text, want string) (any, error, bool) {
	var got any
	var err error
	if name == "yaml.v3" {
		err = safely(func() error { return yaml.Unmarshal([]byte(text), &got) })
	} else {
		err = safely(func() error { return goccy.Unmarshal([]byte(text), &got) })
	}
	var wanted any
	json.Unmarshal([]byte(want), &wanted)
	p, _ := plain(got)
	return got, err, err == nil && reflect.DeepEqual(p, wanted)
}

type SuiteCase struct {
	YAML  string  `json:"yaml"`
	Error bool    `json:"error"`
	JSON  *string `json:"json"`
}

type decoder interface{ Decode(v any) error }

// What's wrong with a library's reading of a case, "" for nothing: it must
// refuse what the suite refuses, read the rest, and give the values of the
// JSON when the case has some.
func suiteCase(name string, c SuiteCase) string {
	got := []any{}
	err := safely(func() error {
		var d decoder = goccy.NewDecoder(strings.NewReader(c.YAML))
		if name == "yaml.v3" {
			d = yaml.NewDecoder(strings.NewReader(c.YAML))
		}
		for {
			var v any
			if err := d.Decode(&v); err == io.EOF {
				return nil
			} else if err != nil {
				return err
			}
			got = append(got, v)
		}
	})
	if c.Error {
		if err == nil {
			return "read, and must be refused"
		}
		return ""
	}
	if err != nil {
		return "refused, and must be read"
	}
	if c.JSON == nil {
		return ""
	}
	wanted := []any{}
	d := json.NewDecoder(strings.NewReader(*c.JSON))
	for {
		var v any
		if d.Decode(&v) != nil {
			break
		}
		wanted = append(wanted, v)
	}
	if len(got) != len(wanted) {
		return "other values"
	}
	for i := range got {
		p, _ := plain(got[i])
		if !reflect.DeepEqual(p, wanted[i]) {
			return "other values"
		}
	}
	return ""
}

func main() {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	switch os.Args[1] {
	case "make":
		n, _ := strconv.Atoi(os.Args[2])
		seed, _ := strconv.Atoi(os.Args[3])
		r := rand.New(rand.NewSource(int64(seed)))
		var out []Case
		for i := 0; i < n; i++ {
			v := value(r, 0)
			j, _ := json.Marshal(v)
			c := Case{Value: string(j), Texts: []string{}}
			if b, err := yaml.Marshal(v); err == nil && reads("yaml.v3", string(b), c.Value) {
				c.Texts = append(c.Texts, string(b))
			}
			for _, o := range [][]goccy.EncodeOption{{}, {goccy.Flow(true)}, {goccy.UseLiteralStyleIfMultiline(true), goccy.IndentSequence(true)}} {
				if b, err := goccy.MarshalWithOptions(v, o...); err == nil && reads("goccy", string(b), c.Value) && reads("yaml.v3", string(b), c.Value) {
					c.Texts = append(c.Texts, string(b))
				}
			}
			out = append(out, c)
		}
		enc.Encode(out)
	case "read":
		b, _ := os.ReadFile(os.Args[2])
		var cases []Case
		json.Unmarshal(b, &cases)
		bad := map[string]int{}
		total := 0
		for _, c := range cases {
			for _, t := range c.Texts {
				total++
				for _, name := range []string{"yaml.v3", "goccy"} {
					if !check(name, t, c.Value) {
						bad[name]++
					}
				}
			}
		}
		fmt.Println(total, "texts, wrong:", bad)
	case "suite":
		b, _ := os.ReadFile(os.Args[2])
		var cases []SuiteCase
		json.Unmarshal(b, &cases)
		for _, name := range []string{"yaml.v3", "goccy"} {
			good, wrong := 0, map[string]int{}
			for _, c := range cases {
				if why := suiteCase(name, c); why == "" {
					good++
				} else {
					wrong[why]++
				}
			}
			fmt.Println(name, good, "of", len(cases), wrong)
		}
	case "damage":
		b, _ := os.ReadFile(os.Args[2])
		rounds, _ := strconv.Atoi(os.Args[3])
		seed, _ := strconv.Atoi(os.Args[4])
		var cases []struct {
			YAML string `json:"yaml"`
		}
		json.Unmarshal(b, &cases)
		r := rand.New(rand.NewSource(int64(seed)))
		pieces := []string{"\n", " ", "  ", "- ", ": ", "? ", " #", "&a ", "*a", "!!str ", "|", ">", "\"", "'", "[", "]", "{", "}", ",", "---\n", "\n  ", "a", "1", "<<: "}
		var out []Verdict
		for round := 0; round < rounds; round++ {
			for _, c := range cases {
				t := c.YAML
				for i := r.Intn(3); i >= 0 && round > 0; i-- {
					at := r.Intn(len(t) + 1)
					if r.Intn(3) == 0 {
						to := min(len(t), at+1+r.Intn(4))
						t = t[:at] + t[to:]
					} else {
						t = t[:at] + pieces[r.Intn(len(pieces))] + t[at:]
					}
				}
				if strings.ToValidUTF8(t, "") != t {
					continue
				}
				v := Verdict{Text: t}
				var got any
				// Every document must be right; the first one is compared.
				err := safely(func() error {
					d := yaml.NewDecoder(strings.NewReader(t))
					err := d.Decode(&got)
					for err == nil {
						var next any
						err = d.Decode(&next)
					}
					if err == io.EOF {
						return nil
					}
					return err
				})
				v.OK = err == nil
				if err != nil {
					v.Error = err.Error()
				} else if p, ok := plain(got); ok {
					j, _ := json.Marshal(p)
					v.Value = string(j)
				}
				out = append(out, v)
			}
		}
		enc.Encode(out)
	}
}
