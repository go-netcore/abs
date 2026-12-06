package features

import (
	"bufio"
	"net"
)

// IHttpHijackFeature used to take over the connection.
type IHttpHijackFeature interface {
	Abort()
	Hijack() (net.Conn, *bufio.ReadWriter, error)
}
