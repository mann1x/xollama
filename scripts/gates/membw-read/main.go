// membw-read prints what /api/xollama/system would report from the RAM
// bandwidth service's block (internal/membw), and checks that the block is
// read-only to its caller: a gate helper for the opencoti service and its
// stand-in (scripts/gates/membw-stub).
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/ollama/ollama/internal/membw"
)

func main() {
	var r membw.Reader
	defer r.Close()
	for range 3 {
		b, now, err := r.Read()
		if err != nil {
			fmt.Println("read:", err)
			os.Exit(1)
		}
		out, _ := json.Marshal(membw.Report(b, now))
		fmt.Printf("seq=%d %s\n", b.Seq, out)
		time.Sleep(300 * time.Millisecond)
	}
	if denied, err := membw.WriteDenied(); err != nil {
		fmt.Println("write check:", err)
	} else {
		fmt.Println("open for write denied:", denied)
	}
}
