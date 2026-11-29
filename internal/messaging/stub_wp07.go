package messaging

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (*Service) PublishAlert(tx *storage.Tx, project, to string, event core.AlertEvent, at time.Time) (string, error) {
	return "", contract.ErrNotBuilt
}
func (*Notifier) Broadcast() { panic(contract.ErrNotBuilt) }
func (n *Notifier) Subscribe() (generation uint64, changed <-chan struct{}) {
	panic(contract.ErrNotBuilt)
}
func (s *Service) publish(tx *storage.Tx, m core.NewMessage) (core.Published, error) {
	return core.Published{}, contract.ErrNotBuilt
}

// messageOps registers message.send, message.reply, message.read, message.ack, message.plan, message.delivery and message.reconcile.
func (s *Service) messageOps() []op.Op    { panic(contract.ErrNotBuilt) }
func messagingFamilies() []storage.Family { panic(contract.ErrNotBuilt) }
func (s *Service) loadMessage(tx *storage.Tx, sequence uint64) (messageRecord, bool, error) {
	return messageRecord{}, false, contract.ErrNotBuilt
}
func (s *Service) loadMessageByID(tx *storage.Tx, id string) (messageRecord, bool, error) {
	return messageRecord{}, false, contract.ErrNotBuilt
}
func (s *Service) saveMessage(tx *storage.Tx, m *messageRecord) error { return contract.ErrNotBuilt }
func (s *Service) loadDelivery(tx *storage.Tx, id string) (deliveryRecord, bool, error) {
	return deliveryRecord{}, false, contract.ErrNotBuilt
}
func (s *Service) saveDelivery(tx *storage.Tx, d *deliveryRecord) error { return contract.ErrNotBuilt }
func (s *Service) putInbox(tx *storage.Tx, d *deliveryRecord) error     { return contract.ErrNotBuilt }
func (s *Service) deleteInbox(tx *storage.Tx, d *deliveryRecord) error  { return contract.ErrNotBuilt }
func (s *Service) loadCursor(tx *storage.Tx, sessionID string) (cursorRecord, bool, error) {
	return cursorRecord{}, false, contract.ErrNotBuilt
}
func (s *Service) saveCursor(tx *storage.Tx, cursor *cursorRecord) error { return contract.ErrNotBuilt }
func messageView(messageRecord) messageProjection                        { panic(contract.ErrNotBuilt) }
func deliveryView(deliveryRecord) deliveryProjection                     { panic(contract.ErrNotBuilt) }
