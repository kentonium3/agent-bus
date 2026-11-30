//go:build !unix && !windows

package run

func startManagedServer(server *serverProcess) error {
	return server.start()
}

func stopManagedServer(server *serverProcess) {
	server.killChild()
}
