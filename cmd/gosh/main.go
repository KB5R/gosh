package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	user := flag.String("user", "", "SSH userS")
	host := flag.String("host", "", "SSH host")
	port := flag.Int("port", 22, "SSH port")

	flag.Parse()

	if *user == "" || strings.HasPrefix(*user, "-") {
		fmt.Println(os.Stderr, "Error: user is undefined")
		os.Exit(1)
	}

	if *host == "" || strings.HasPrefix(*host, "-") {
		fmt.Fprintln(os.Stderr, "Error: host is undefined")
		os.Exit(1)
	}

	if *port < 1 || *port > 65535 {
		fmt.Println(os.Stderr, "Error: invalid ssh port")
		os.Exit(1)
	}

	cmd := exec.Command("ssh", "-p", strconv.Itoa(*port), *user+"@"+*host)

	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}

		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(*host, *port, *user)
}
