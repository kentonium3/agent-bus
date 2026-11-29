//go:build unix && !linux

package run

func startServerProcess(server *serverProcess) error {
	return server.start()
}
