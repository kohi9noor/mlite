package mlite

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("mlite> ")

		if !scanner.Scan() {
			break
		}

		line := scanner.Text()

		length := len(line)

		if length == 0 {
			continue
		}

		if line == ".exit" {
			fmt.Println("Exiting...")
			os.Exit(0)
		}

		if line == "clear" {
			os.Stdout.WriteString("\033[3J\033[H\033[2J")
			continue
		}

		fmt.Printf("Unkown Command: %s\n", line)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}

}
