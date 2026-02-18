package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"time"
)

func main() {
	go func() {
		fmt.Println("pprof: http://localhost:6061/debug/pprof/")
		_ = http.ListenAndServe("localhost:6061", nil)
	}()

	fmt.Println("tenés 10s para dumpear antes del deadlock total...")
	time.Sleep(10 * time.Second)

	ch := make(chan int)
	fmt.Println("ahora main intenta recibir de un channel sin sender -> deadlock total")
	<-ch
}
