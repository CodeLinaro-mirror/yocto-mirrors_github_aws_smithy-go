package httpbinding

import (
	"net/http"
	"strconv"
	"testing"
)

func TestEncoderHeaderSlotsIndependent(t *testing.T) {
	e, err := NewEncoder("/", "", http.Header{})
	if err != nil {
		t.Fatal(err)
	}
	const n = 50
	for i := 0; i < n; i++ {
		e.SetHeader("X-H-" + strconv.Itoa(i)).String(strconv.Itoa(i))
	}
	for i := 0; i < n; i += 2 {
		e.AddHeader("X-H-" + strconv.Itoa(i)).String("extra")
	}
	e.SetHeader("X-Orig").String("orig")

	h := e.header
	h["X-H-1"] = append(h["X-H-1"], "appended")
	h["X-H-3"][0] = "overwritten"

	for i := 0; i < n; i++ {
		k := "X-H-" + strconv.Itoa(i)
		var want []string
		switch {
		case i == 3:
			want = []string{"overwritten"}
		case i == 1:
			want = []string{"1", "appended"}
		case i%2 == 0:
			want = []string{strconv.Itoa(i), "extra"}
		default:
			want = []string{strconv.Itoa(i)}
		}
		got := h[k]
		if len(got) != len(want) {
			t.Fatalf("%s: got %v, want %v", k, got, want)
		}
		for j := range want {
			if got[j] != want[j] {
				t.Fatalf("%s: got %v, want %v", k, got, want)
			}
		}
	}
	if got := h.Get("X-Orig"); got != "orig" {
		t.Errorf("X-Orig: got %q", got)
	}
}

func TestZeroEncoderHeaderValue(t *testing.T) {
	h := http.Header{}
	hv := HeaderValue{header: h, key: "A"}
	hv.String("v")
	if got := h.Get("A"); got != "v" {
		t.Errorf("got %q", got)
	}
}

func benchmarkEncoderHeaders(b *testing.B, n int) {
	keys := make([]string, n)
	for i := range keys {
		keys[i] = http.CanonicalHeaderKey("X-Amz-Header-" + strconv.Itoa(i))
	}
	base := http.Header{"User-Agent": {"bench"}}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		e, _ := NewEncoder("/", "", base)
		for _, k := range keys {
			e.SetHeader(k).String("value")
		}
	}
}

func BenchmarkEncoderHeaders1(b *testing.B)  { benchmarkEncoderHeaders(b, 1) }
func BenchmarkEncoderHeaders3(b *testing.B)  { benchmarkEncoderHeaders(b, 3) }
func BenchmarkEncoderHeaders10(b *testing.B) { benchmarkEncoderHeaders(b, 10) }
func BenchmarkEncoderHeaders40(b *testing.B) { benchmarkEncoderHeaders(b, 40) }
