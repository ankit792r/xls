package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/user"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/term"
)

type SingleEntry struct {
	Name         string
	Size         int64
	FileInfo     os.FileInfo
	VisualLength int
	ActualLength int
}

type EntryReturn struct {
	Entries            []SingleEntry
	LongestEntryLenght int
	MaxSizeWidth       int
}

func stringGreen(val string) string {
	// colorGreen := "\033[32m"
	colorBlue := "\033[34m"
	colorReset := "\033[0m"
	return fmt.Sprintf("%s%s%s", colorBlue, val, colorReset)
}

func getUsername(id uint32) (string, error) {
	user, err := user.LookupId(strconv.FormatUint(uint64(id), 10))
	return user.Name, err
}

func Reader(path string) EntryReturn {
	entries, err := os.ReadDir(path)
	if err != nil {
		log.Fatalf("Failed to read path: %s %v\n", path, err)
	}

	longestEntryLenght, maxSizeWidth := 0, 4
	singleEntries := make([]SingleEntry, 0)

	for _, ent := range entries {
		fileInfo, err := ent.Info()
		if err != nil {
			log.Fatalf("Failed to read file info: %s %v\n", ent.Name(), err)
		}

		name := fileInfo.Name()
		visualLength := len(name)

		// if fileInfo.IsDir() {
		// 	name = stringGreen(name)
		// }

		actualLenght := len(name)
		if actualLenght > longestEntryLenght {
			longestEntryLenght = actualLenght
		}

		size := fileInfo.Size()

		if len(strconv.FormatInt(size, 10)) > maxSizeWidth {
			maxSizeWidth = len(strconv.FormatInt(size, 10))
		}

		s := SingleEntry{
			Name:         name,
			Size:         size,
			FileInfo:     fileInfo,
			VisualLength: visualLength,
			ActualLength: actualLenght,
		}
		singleEntries = append(singleEntries, s)
	}

	slices.SortFunc(singleEntries, func(a, b SingleEntry) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	return EntryReturn{
		Entries:            singleEntries,
		LongestEntryLenght: longestEntryLenght,
		MaxSizeWidth:       maxSizeWidth,
	}
}

func ListPrinter(singleEntries []SingleEntry, sizeWidth int) {
	for _, ent := range singleEntries {
		mode := ent.FileInfo.Mode()
		size := ent.FileInfo.Size()
		modTime := ent.FileInfo.ModTime().Format("Jan 02 15:04")

		stat, ok := ent.FileInfo.Sys().(*syscall.Stat_t)
		if !ok {
			log.Fatalf("Failed to get owner info\n")
		}

		fmt.Printf("%s %d %d %*d %12s %s\n", mode, stat.Gid, stat.Uid, sizeWidth, size, modTime, ent.Name)
	}
}

func DynamicPrinter(singleEntries []SingleEntry, termWidth int) {
	for numCols := len(singleEntries); numCols > 0; numCols-- {
		numRows := int(math.Ceil(float64(len(singleEntries)) / float64(numCols)))

		grid := make([][]string, numRows)

		for i := range numRows {
			grid[i] = make([]string, numCols)
			for j := range numCols {
				index := j*numRows + i

				if index < len(singleEntries) {
					grid[i][j] = singleEntries[index].Name
				} else {
					grid[i][j] = ""
				}
			}
		}

		colWidths := make([]int, numCols)
		totalWidth := 0
		for j := range numCols {
			maxLen := 0
			for i := range numRows {
				if len(grid[i][j]) > maxLen {

					maxLen = len(grid[i][j])
				}
			}
			colWidths[j] = maxLen + 2
			totalWidth += colWidths[j]
		}

		if totalWidth <= termWidth || numCols == 1 {
			for _, row := range grid {
				for j, val := range row {
					fmt.Printf("%-*s", colWidths[j], val)
				}
				fmt.Println()
			}
			return
		}

	}
}

func Printer(entryReturn EntryReturn, args *Args) {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		w = 80
	}

	if args.ShowAsList {
		ListPrinter(entryReturn.Entries, entryReturn.MaxSizeWidth)
	} else {
		DynamicPrinter(entryReturn.Entries, w)
	}

	// ListPrinter(entryReturn.Entries, entryReturn.MaxSizeWidth)
	// if w > entryReturn.TotalLength {
	// 	InlinePrinter(entryReturn.Entries)
	// } else {
	// 	GridPrinter(entryReturn.Entries, w)
	// }
}

type Args struct {
	ShowAsList bool
	ShowAll    bool
	Path       string
}

func parseFlags() *Args {
	var (
		showAll  = false
		showList = false
		path     = "."
	)
	flag.BoolVar(&showList, "l", false, "Show as list")
	flag.BoolVar(&showAll, "a", false, "Show hidden files")
	flag.StringVar(&path, "path", ".", "Path to list")

	flag.Parse()

	return &Args{
		ShowAsList: showList,
		ShowAll:    showAll,
		Path:       path,
	}
}

func main() {
	args := parseFlags()
	entryReturn := Reader(args.Path)
	Printer(entryReturn, args)
}
