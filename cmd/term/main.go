package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"

	"github.com/supercaracal/scram-sha-256/pkg/pgpasswd"
	"golang.org/x/term"
)

func readViaTerminal(fd int) ([]byte, error) {
	fmt.Print("Raw password: ")
	passwd, err := term.ReadPassword(fd)
	fmt.Println()
	if err != nil {
		return nil, err
	}
	return passwd, nil
}

// readViaPipeline reads the first line from r and strips a single line
// terminator ("\n" or "\r\n"). A trailing "\r" without "\n" (input ends at
// EOF) is kept as part of the password, as is any other whitespace.
func readViaPipeline(r io.Reader) ([]byte, error) {
	passwd, err := bufio.NewReader(r).ReadBytes('\n')
	if err == io.EOF {
		return passwd, nil
	}
	if err != nil {
		return nil, err
	}
	passwd = bytes.TrimSuffix(passwd, []byte("\n"))
	passwd = bytes.TrimSuffix(passwd, []byte("\r"))
	return passwd, nil
}

var errTooManyArgs = errors.New("too many arguments: quote the password if it contains spaces")

func getRawPassword(args []string) ([]byte, error) {
	if len(args) > 2 {
		return nil, errTooManyArgs
	}
	if len(args) == 2 {
		return []byte(args[1]), nil
	}
	fd := int(syscall.Stdin)
	if term.IsTerminal(fd) {
		return readViaTerminal(fd)
	}
	return readViaPipeline(os.Stdin)
}

func main() {
	raw, err := getRawPassword(os.Args)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if len(raw) == 0 {
		fmt.Println("empty password")
		os.Exit(1)
	}

	encrypted, err := pgpasswd.Encrypt(raw)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Printf("%s\n", encrypted)
	os.Exit(0)
}
