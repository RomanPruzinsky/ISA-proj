package limits

const (
	// TcpIdleTimeoutSeconds: MUST close a connection after this idle
	TcpIdleTimeoutSeconds = 10

	// TcpIdleToleranceSeconds: tolerance on top of TcpIdleTimeoutSeconds
	TcpIdleToleranceSeconds = 5

	// ShutdownTimeoutSeconds: SIGINT/SIGTERM MUST exit 0 within this
	ShutdownTimeoutSeconds = 2

	// UdpMessageLen: How many bytes UDP can load
	UdpMessageLen = 65535
)
