package root

// Options are the command-line options of the configuration file mode.
// They are not stored in the configuration, so they are not saved in the configuration backup.
type Options struct {
	// DeployForce runs the deploy hooks of the certificates that are not due for renewal.
	DeployForce bool
}
