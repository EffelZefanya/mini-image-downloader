package channel

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func downloadImageOld(url string) {
    resp, err := http.Get(url)
    if err != nil {
        fmt.Println("Failed:", url, err)
        return
    }
    defer resp.Body.Close()

	fmt.Printf("Starting on %s now...\n", url)

    parts := strings.Split(url, "/")
    filename := parts[len(parts)-1]

    file, _ := os.Create(filename)
    defer file.Close()

    io.Copy(file, resp.Body)
    fmt.Println("Downloaded:", url)
}

func MainBufferedChannelOld() {
    urls := []string{
        "https://picsum.photos/200",
        "https://picsum.photos/300",
        "https://picsum.photos/400",
    }

    for _, url := range urls {
        go downloadImageOld(url)
    }

	time.Sleep(10*time.Second)
    fmt.Println("Done (maybe).")
}
