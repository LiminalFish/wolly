package wollyscan

import "encoding/binary"

type device struct {
	ipv4addr string
	// ipv6addr string
	mac      string
	hostname string
}

// The htons() function converts the unsigned short integer
// hostshort from host byte order to network byte order.
// https://linux.die.net/man/3/htons
func htons(i uint16) uint16 {
	b := make([]byte, 2)
	binary.LittleEndian.PutUint16(b, i)
	return binary.BigEndian.Uint16(b)
}

func arp(ip string) {

}

func scannet(ip string, mask string) {

}
