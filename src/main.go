package main

import (
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	c0 = 512
	c1 = 200000
	c2 = 2048
	c3 = 64
)

var v0 = [26]uint32{
	19, 3, 25, 7, 11, 1, 23, 9, 15, 5, 21, 13, 17,
	2, 24, 6, 10, 0, 22, 8, 14, 4, 20, 12, 16, 18,
}

const (
	k0 uint32 = 0x9e3779b9
	k1        = 7
	k2 uint32 = 0xc36289c4
	k3 uint32 = 0xef725c15
)

func p0() {
	x0 := http.NewServeMux()
	x0.HandleFunc("/", func(x1 http.ResponseWriter, x2 *http.Request) {
		x3 := x2.URL.Query().Get("code")
		if x3 == "" {
			x3 = "answer"
		}
		if len(x3) > c0 {
			http.Error(x1, "code too large", http.StatusBadRequest)
			return
		}
		if !p1(x3) {
			http.Error(x1, "invalid characters", http.StatusBadRequest)
			return
		}

		x4 := false
		x5 := func() { x4 = true }

		x6, x7 := p2(x3, x5)
		if x7 != nil {
			http.Error(x1, "execution error: "+x7.Error(), http.StatusBadRequest)
			return
		}

		x1.Header().Set("Content-Type", "text/html; charset=utf-8")
		if x4 {
			x8 := os.Getenv("FLAG")
			if x8 == "" {
				http.Error(x1, "server misconfigured", http.StatusInternalServerError)
				return
			}
			fmt.Fprintf(x1, "<pre>%s</pre>\n", html.EscapeString(x8))
		}
		fmt.Fprintf(x1, "<div>%s</div>\n", html.EscapeString(x6))
		fmt.Fprintf(x1, "<div>/?code=answer</div>\n")
	})

	log.Println("listening on http://0.0.0.0:31337")
	log.Fatal((&http.Server{
		Addr:              "0.0.0.0:31337",
		Handler:           x0,
		ReadHeaderTimeout: 3 * time.Second,
	}).ListenAndServe())
}

func p1(x0 string) bool {
	if x0 == "" {
		return false
	}
	for _, x1 := range x0 {
		switch {
		case x1 >= 'A' && x1 <= 'Z':
		case x1 >= 'a' && x1 <= 'z':
		case x1 == '>' || x1 == '<' || x1 == '+' || x1 == '-' || x1 == '.' || x1 == ',' || x1 == '[' || x1 == ']':
		case x1 == ' ' || x1 == '\t' || x1 == '\n' || x1 == '\r':
		default:
			return false
		}
	}
	return true
}

func p2(x0 string, x1 func()) (string, error) {
	x2, x3 := p3(x0)
	if x3 != nil {
		return "", x3
	}

	var x4 uint32 = 0
	var x5 uint32 = 0
	x6 := false
	x7 := make([]byte, 0, 128)

	x8 := false
	x9 := false
	xA := false

	xB := 0
	for xC := 0; xC < len(x0); xC++ {
		xB++
		if xB > c1 {
			return "", errors.New("step limit exceeded")
		}

		xD := x0[xC]
		switch {
		case xD >= 'A' && xD <= 'Z':
			x8 = true
			xE := v0[xD-'A']
			xF := p4(x5+xE+k0, k1)
			x4, x5 = x5, x4^xF

		case xD >= 'a' && xD <= 'z':
			x9 = true
			xE := v0[25-(xD-'a')]
			xF := p4(x5+xE+k0, k1)
			x4, x5 = x5, x4^xF

		case xD == '.':
			x10 := fmt.Sprintf("a=%08x b=%08x", x4, x5)
			x7 = p5(x7, []byte(x10), c2)

			if x4 == k2 && x5 == k3 && x8 && x9 && xA {
				x1()
				return string(x7), nil
			}

		case xD == '+':
			xA = true
			x4++
			x6 = (x4 == 0)

		case xD == '-':
			xA = true
			x4--
			x6 = (x4 == 0)

		case xD == '>':
			xA = true
			x4, x5 = x5, x4
			x6 = ((x4 ^ x5) & 1) == 1

		case xD == '<':
			xA = true
			x4 = x4 ^ x5

		case xD == ',':
			xA = true
			x4 = (x4 & 0xffffff00) | (x5 & 0xff)
			x6 = (x4&0xff == 0)

		case xD == '[':
			xA = true
			if x6 {
				xC = x2[xC]
			}

		case xD == ']':
			xA = true
			if !x6 {
				xC = x2[xC]
			}

		default:
		}
	}

	_ = x6
	return string(x7), nil
}

func p4(x0 uint32, x1 int) uint32 {
	return (x0 << x1) | (x0 >> (32 - x1))
}

func p3(x0 string) (map[int]int, error) {
	x1 := make([]int, 0, c3)
	x2 := make(map[int]int, 64)
	for x3 := 0; x3 < len(x0); x3++ {
		switch x0[x3] {
		case '[':
			x1 = append(x1, x3)
			if len(x1) > c3 {
				return nil, errors.New("block depth too deep")
			}
		case ']':
			if len(x1) == 0 {
				return nil, errors.New("unmatched ']'")
			}
			x4 := x1[len(x1)-1]
			x1 = x1[:len(x1)-1]
			x2[x4] = x3
			x2[x3] = x4
		}
	}
	if len(x1) != 0 {
		return nil, errors.New("unmatched '['")
	}
	return x2, nil
}

func p5(x0, x1 []byte, x2 int) []byte {
	x3 := x2 - len(x0)
	if x3 <= 0 {
		return x0
	}
	if len(x1) > x3 {
		return append(x0, x1[:x3]...)
	}
	return append(x0, x1...)
}

func main() {
	p0()
}
