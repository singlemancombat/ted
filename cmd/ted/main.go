package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/singlemancombat/ted/internal/buffer"
)

func mustReadFile(path string) []byte {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}
	return b
}

func main() {
	var initial []byte
	var path string
	if len(os.Args) > 1 {
		path = os.Args[1]
		initial = mustReadFile(path)
	}

	doc := buffer.NewPieceTableFromBytes(initial)
	fmt.Printf("ted: opened %q, %d bytes\n", path, doc.Len())
	fmt.Println("Commands: :q (quit), :w <path> (write), :a <text> (append), :p (print length), :r <pos> <n> (read)")

	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !in.Scan() {
			break
		}
		line := strings.TrimSpace(in.Text())
		if line == "" {
			continue
		}
		if line == ":q" {
			break
		}
		if strings.HasPrefix(line, ":w") {
			outPath := strings.TrimSpace(strings.TrimPrefix(line, ":w"))
			if outPath == "" {
				outPath = path
			}
			if outPath == "" {
				fmt.Println("no path; usage: :w <path>")
				continue
			}
			if err := os.WriteFile(outPath, []byte(doc.Read(0, doc.Len())), 0644); err != nil {
				fmt.Println("write error:", err)
			} else {
				fmt.Printf("wrote %d bytes to %q\n", doc.Len(), outPath)
			}
			continue
		}
		if strings.HasPrefix(line, ":a") {
			txt := strings.TrimPrefix(line, ":a")
			doc.Insert(doc.Len(), txt)
			fmt.Printf("appended %d bytes, len=%d\n", len(txt), doc.Len())
			continue
		}
		if line == ":p" {
			fmt.Printf("len=%d snapshot=%d\n", doc.Len(), doc.SnapshotID())
			continue
		}
		if strings.HasPrefix(line, ":r ") {
			var pos, n int
			fmt.Sscanf(line, ":r %d %d", &pos, &n)
			if pos < 0 || n < 0 || pos+n > doc.Len() {
				fmt.Println("out of bounds")
				continue
			}
			fmt.Printf("%q\n", doc.Read(pos, n))
			continue
		}
		fmt.Println("unknown command")
	}
}