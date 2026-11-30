//go:build !unix && !windows

package run

func startManagedServer(server *serverProcess) error {
	return server.start()
}

func stopManagedServer(server *serverProcess) error {
	server.killChild()
	return nil
}
