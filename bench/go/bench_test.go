// The Go side of yaml_bench.bx, with gopkg.in/yaml.v3 and goccy/go-yaml.
//
//	go test -bench .
package yamlbench

import (
	"os"
	"testing"

	goccy "github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/parser"
	yaml "gopkg.in/yaml.v3"
)

type Item struct {
	Item  string `yaml:"item"`
	Cents int    `yaml:"cents"`
	Hot   bool   `yaml:"hot"`
}

type Cafe struct {
	ID     int       `yaml:"id"`
	Name   string    `yaml:"name"`
	Street string    `yaml:"street"`
	City   string    `yaml:"city"`
	Lat    float64   `yaml:"lat"`
	Seats  int       `yaml:"seats"`
	Open   bool      `yaml:"open"`
	Taxes  []float64 `yaml:"taxes"`
	Note   string    `yaml:"note"`
	Menu   []Item    `yaml:"menu"`
}

type Cafes struct {
	Cafes []Cafe `yaml:"cafes"`
}

func read(b *testing.B) []byte {
	data, err := os.ReadFile("../cafes.yaml")
	if err != nil {
		b.Fatal(err)
	}
	return data
}

func check(b *testing.B, err error, n int) {
	if err != nil || n != 700 {
		b.Fatal(err, n)
	}
}

func BenchmarkV3Decode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var all Cafes
		err := yaml.Unmarshal(read(b), &all)
		check(b, err, len(all.Cafes))
	}
}

func BenchmarkV3Parse(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var v map[string]any
		err := yaml.Unmarshal(read(b), &v)
		check(b, err, len(v["cafes"].([]any)))
	}
}

func BenchmarkV3DecodeEncode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var all Cafes
		err := yaml.Unmarshal(read(b), &all)
		check(b, err, len(all.Cafes))
		if _, err := yaml.Marshal(all); err != nil {
			b.Fatal(err)
		}
	}
}

// yaml.v3's way to keep comments: change a Node, then write them all.
func BenchmarkV3Change(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var doc yaml.Node
		if err := yaml.Unmarshal(read(b), &doc); err != nil {
			b.Fatal(err)
		}
		cafe := doc.Content[0].Content[3].Content[350]
		for k := 0; k < len(cafe.Content); k += 2 {
			if cafe.Content[k].Value == "seats" {
				cafe.Content[k+1].Value = "12"
			}
		}
		if _, err := yaml.Marshal(&doc); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGoccyDecode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var all Cafes
		err := goccy.Unmarshal(read(b), &all)
		check(b, err, len(all.Cafes))
	}
}

func BenchmarkGoccyParse(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var v map[string]any
		err := goccy.Unmarshal(read(b), &v)
		check(b, err, len(v["cafes"].([]any)))
	}
}

func BenchmarkGoccyDecodeEncode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var all Cafes
		err := goccy.Unmarshal(read(b), &all)
		check(b, err, len(all.Cafes))
		if _, err := goccy.Marshal(all); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGoccyChange(b *testing.B) {
	for i := 0; i < b.N; i++ {
		file, err := parser.ParseBytes(read(b), parser.ParseComments)
		if err != nil {
			b.Fatal(err)
		}
		path, err := goccy.PathString("$.cafes[350].seats")
		if err != nil {
			b.Fatal(err)
		}
		node, err := goccy.ValueToNode(12)
		if err != nil {
			b.Fatal(err)
		}
		if err := path.ReplaceWithNode(file, node); err != nil {
			b.Fatal(err)
		}
		if len(file.String()) == 0 {
			b.Fatal("empty")
		}
	}
}
