//go:build unix && !linux && !darwin

package platform

func (d *PublicationDir) publishNew(from, to string) error {
	return d.Link(from, to)
}
