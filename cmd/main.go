package main

import (
	"fmt"
	"net"
)

func main() {
	hostname, err := net.LookupAddr("192.168.1.143")

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(hostname)
}
