package wireguard

import (
	"encoding/json"
	"fmt"
)

// Displaying info and config templates via cli
func PrintDetails() (err error) {
	fmt.Printf("Transport Name: %q\n", "Wireguard")
	fmt.Println("  Example Configuration:")
	extConf := Definition{
		InterfaceName:   "hop1",
		ConfigDirectory: "/etc/wireguard",
		PeerAllowedIPs:  []string{"0.0.0.0/0"},
		MTU:             1420,
		KeepAlive:       30,
		Secrets: IdentitySecrets{
			PrivateKey: "xxxxx=",
			PublicKey:  "xxxxx=",
		},
	}

	exampleConf, err := json.MarshalIndent(extConf, "", "  ")
	if err != nil {
		return
	}

	fmt.Printf("%s\n", exampleConf)
	return
}
