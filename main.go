package main

import (
	"fmt"
	"io"
	"os"
	"sort"
)

type ObjectsByName []os.DirEntry

func (a ObjectsByName) Len() int           { return len(a) }
func (a ObjectsByName) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ObjectsByName) Less(i, j int) bool { return a[i].Name() < a[j].Name() }

func main() {
	out := os.Stdout
	if !(len(os.Args) == 2 || len(os.Args) == 3) {
		panic("usage go run main.go . [-f]")
	}
	path := os.Args[1]
	printFiles := len(os.Args) == 3 && os.Args[2] == "-f"
	err := dirTree(out, path, printFiles)
	if err != nil {
		panic(err.Error())
	}
}

func dirTree(out io.Writer, path string, printFiles bool) error {
	file, err := os.Stat(path)
	if err != nil {
		return err
	}

	if file.IsDir() {
		iterNextObjects(out, path, -1, make([]string, 0), printFiles)
	}
	return nil
}

func helper(out io.Writer, path string, level int, lastSibling bool, parentPrefix []string, printFiles bool) error {
	file, err := os.Stat(path)
	if err != nil {
		return err
	}

	//Если встретился файл и при этом файлы не печатаются - выходим из функции
	if !file.IsDir() && !printFiles {
		return nil
	}

	if level >= 1 {
		for i := 0; i < level; i++ {
			if parentPrefix[i] != "└" {
				fmt.Fprintf(out, "│	")
			} else {
				fmt.Fprintf(out, "	")
			}
		}
	}

	var currPrefix string
	if lastSibling {
		currPrefix = "└"
		fmt.Fprintf(out, "└")
	} else {
		currPrefix = "├"
		fmt.Fprintf(out, "├")
	}

	fmt.Fprintf(out, "───")

	if file.IsDir() {
		fmt.Fprint(out, file.Name())
		fmt.Fprintln(out)

		newPrefix := append(parentPrefix, currPrefix)
		iterNextObjects(out, path, level, newPrefix, printFiles)
	} else if !file.IsDir() && printFiles {
		var size int64 = file.Size()
		if size == 0 {
			fmt.Fprintf(out, "%s (empty)", file.Name())
		} else {
			fmt.Fprintf(out, "%s (%db)", file.Name(), size)
		}

		fmt.Fprintln(out)
	}

	return nil
}

// Возвращает количество поддиректорий - количество файлов - ошибку
func subObjectsCount(path string) (int, int, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0, 0, err
	}

	var subdirsCount int = 0
	for _, val := range entries {
		if val.IsDir() {
			subdirsCount++
		}
	}

	return subdirsCount, len(entries) - subdirsCount, nil
}

func iterNextObjects(out io.Writer, path string, level int, parentPrefix []string, printFiles bool) error {
	objects, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	sort.Sort(ObjectsByName(objects))

	dirCount, _, _ := subObjectsCount(path)
	cnt := 0
	for i, val := range objects {
		var isLastSibling bool
		if printFiles {
			isLastSibling = i == len(objects)-1
		} else {
			isLastSibling = cnt == dirCount-1
		}

		helper(out, path+string(os.PathSeparator)+val.Name(), level+1, isLastSibling, parentPrefix, printFiles)

		if val.IsDir() {
			cnt++
		}
	}

	return nil
}
