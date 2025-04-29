package main

import (
	"fmt"
	"os"
	"strings"

	asciiart "asciiart/funcs"
)

func main() {
	args := os.Args[1:]
	if len(args) < 1 || len(args) > 3 {
		asciiart.ErrorMsg()
		return
	} else if len(args) == 3 && !(asciiart.IsAscii(args[1])) || !(asciiart.IsAscii(args[0])) {
		fmt.Println("Only ASCII characters 32 to 126 are allowed.")
		return
	}
	// Reading files
	banner := ""
	option := ""
	// Validate adequate string input in len == 1 or len == 2
	if len(args) == 1 {
		if strings.HasPrefix(args[0], "--output=") {
			asciiart.ErrorMsg()
			return
		}
		banner = "standard.txt"
	} else if len(args) == 2 {
		if strings.HasPrefix(args[0], "--output=") {
			asciiart.ErrorMsg()
			return
		}
		banner = args[1]
		switch banner {
		case "standard":
			banner = "standard.txt"
		case "shadow":
			banner = "shadow.txt"
		case "thinkertoy":
			banner = "thinkertoy.txt"
		default:
			asciiart.ErrorMsg()
			return
		}
	} else if len(args) == 3 {
		banner = args[2]
		switch banner {
		case "standard":
			banner = "standard.txt"
		case "shadow":
			banner = "shadow.txt"
		case "thinkertoy":
			banner = "thinkertoy.txt"
		default:
			asciiart.ErrorMsg()
			return
		}

		// Validate option Input
		op := args[0]
		if strings.HasPrefix(op, "--output=") {
			if len(op) > 9 {
				for i := 9; i < len(op); i++ {
					option += string(op[i])
				}
				if !strings.HasSuffix(option, ".txt") {
					asciiart.ErrorMsg()
					return
				}
			} else {
				asciiart.ErrorMsg()
				return
			}
		} else {
			asciiart.ErrorMsg()
			return
		}
	}

	artS := ""
	art, err := os.ReadFile(banner)
	if err != nil {
		err1 := asciiart.DownloadFile("https://gitea.com/alialsaffar/Downloadable_files/raw/branch/main/ascii-art-files/"+banner, banner)
		if err1 != nil {
			fmt.Println("File not found")
			return
		}
		art2, err2 := os.ReadFile(banner)
		if err2 != nil {
			fmt.Println("File not found")
			return
		}
		artS = string(art2)
	} else {
		artS = string(art)
	}

	// Print the output in the output files
	if len(args) == 3 {
		output := []byte(asciiart.DrawStr(args[1], artS))
		os.WriteFile(option, output, 0777)
	} else {
		fmt.Println(asciiart.DrawStr(args[0], artS))
	}
}
