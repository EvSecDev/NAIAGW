package log

const (
	LoggingSocket string = "/dev/log"

	// Descriptive Names for available verbosity levels
	VerbosityNone     Verbosity = 0
	VerbosityStandard Verbosity = 1
	VerbosityProgress Verbosity = 2
	VerbosityData     Verbosity = 3
	VerbosityFullData Verbosity = 4
	VerbosityDebug    Verbosity = 5

	// Descriptive names for available severity levels
	Error   Severity = "Error"
	Success Severity = "Success"
	Info    Severity = "Info"

	errPrefix  string = "[-] "
	infoPrefix string = "[*] "
	sucPrefix  string = "[+] "

	// Namespaces
	NSorch      string = "Orchestration"
	NSclean     string = "Cleanup"
	NSsys       string = "System"
	NStransport string = "Transport"
	NSwireguard string = "Wireguard"
	NSprovider  string = "Provider"
	NSos        string = "OS"
	NSrouting   string = "Routing"
	NSfirewall  string = "Firewall"
	NSdns       string = "DNS"
	NSpShpSl    string = "SharpSoul"
	NSpBlrMrk   string = "BlurredMark"
)
