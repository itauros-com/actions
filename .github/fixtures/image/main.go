// The image fixture's program: cross-compiled for each platform outside the image, copied in.
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Printf("%s/%s\n", runtime.GOOS, runtime.GOARCH)
}
