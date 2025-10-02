package main

import "modernc.org/libc"

func main() {
	tls := libc.NewTLS()
	Ymandelbrot(tls)
}
