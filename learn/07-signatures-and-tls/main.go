// Chapter 7: sign and check. Give it a host name, and it also shows what TLS agreed with that host.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	update := []byte("app version 2.0")
	signature := ed25519.Sign(private, update)
	fmt.Printf("signature, %d bytes:       %x...\n", len(signature), signature[:12])
	fmt.Println("real update is accepted:  ", ed25519.Verify(public, update, signature))
	fmt.Println("changed update is accepted:", ed25519.Verify(public, []byte("app version 6.6"), signature))

	if len(os.Args) < 2 {
		return
	}
	host := os.Args[1]
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", net.JoinHostPort(host, "443"), nil)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer conn.Close()
	state := conn.ConnectionState()
	certificate := state.PeerCertificates[0]
	fmt.Printf("\n%s\n  version       %s\n  key exchange  %s\n  encryption    %s\n", host, tls.VersionName(state.Version), state.CurveID, tls.CipherSuiteName(state.CipherSuite))
	fmt.Printf("  certificate   signed by %s, with %s\n", certificate.Issuer.CommonName, certificate.SignatureAlgorithm)
}
