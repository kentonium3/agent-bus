package status

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const countersFamily = "counters"

type counterRecord struct {
	storage.RecordMeta
	Value uint64 `json:"value"`
}

type counterFlush struct {
	generation uint64
	pending    map[string]uint64
}

type carryFile struct {
	Version int               `json:"schema_version"`
	Batch   string            `json:"batch"`
	Counts  map[string]uint64 `json:"counts"`
}

var carryID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func registeredCounter(name string) bool {
	switch name {
	case "server.starts", "snapshots.taken", "requests.ok", "requests.refused", "requests.uncertain":
		return true
	}
	for _, component := range beatComponents {
		if name == "beats."+component.name+".failures" {
			return true
		}
	}
	for _, rule := range RetentionRules {
		if name == "retention."+rule.Name {
			return true
		}
	}
	prefix, code, _ := strings.Cut(name, ".")
	if prefix != "codes" {
		return false
	}
	switch contract.Code(code) {
	case contract.CodeOK, contract.CodeUnchanged, contract.CodeUsageInvalid, contract.CodeRequestInvalid,
		contract.CodeRequestTooLarge, contract.CodeVersionUnsupported, contract.CodeMethodNotAllowed,
		contract.CodeUnsupported, contract.CodeConfirmationRequired, contract.CodeInterrupted,
		contract.CodeCredentialMissing, contract.CodeInsecureEndpoint, contract.CodeUnauthenticated,
		contract.CodeSessionExpired, contract.CodeForbidden, contract.CodeNotMember, contract.CodeRootNotFound,
		contract.CodeNotFound, contract.CodeStateConflict, contract.CodeRetryKeyReused, contract.CodeBusy,
		contract.CodeRecipientUnknown, contract.CodeRoleVacant, contract.CodeReplyTargetInvalid,
		contract.CodeApprovalStale, contract.CodePrerequisiteMissing, contract.CodeDisabled, contract.CodeUnsafeLocation,
		contract.CodeRecordCorrupt, contract.CodeMigrationRequired, contract.CodeChoiceRequired,
		contract.CodeLeaseNotHeld, contract.CodeOutcomeUnknown, contract.CodeBusUnreachable, contract.CodeResponseInvalid,
		contract.CodeRedirectRefused, contract.CodeResponseTooLarge, contract.CodeCouldNotCheck, contract.CodeInternalError,
		contract.CodeAdminSettingInExport, contract.CodeRoleOwnerAmbiguous:
		return true
	}
	return false
}

func addCount(value, delta uint64) uint64 {
	// The frozen record decoder accepts signed 64-bit integers.
	value = min(value, math.MaxInt64)
	return value + min(delta, math.MaxInt64-value)
}

func (s *Service) Count(name string, delta uint64) {
	if delta == 0 || !registeredCounter(name) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending[name] = addCount(s.pending[name], delta)
}

func (s *Service) carryPath() string {
	return filepath.Join(s.deps.Root, "counters.carry.json")
}

func (s *Service) LoadCounters(tx *storage.Tx) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := platform.ReadFile(s.carryPath())
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return errors.New("cannot read counter carry file")
	default:
		var file carryFile
		if err := jsonv2.Unmarshal(raw, &file, jsonv2.RejectUnknownMembers(true)); err != nil ||
			file.Version != 1 || !carryID.MatchString(file.Batch) || file.Counts == nil {
			return errors.New("invalid counter carry file")
		}
		var unknown int64
		for name, count := range file.Counts {
			if !registeredCounter(name) {
				delete(file.Counts, name)
				unknown++
				continue
			}
			if count == 0 || count > math.MaxInt64 {
				return errors.New("invalid counter carry count")
			}
		}
		_, applied, err := s.owned.In(tx).Get(countersFamily, []any{"carry." + file.Batch})
		if err != nil {
			return err
		}
		if applied {
			if err := os.Remove(s.carryPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
				return errors.New("cannot remove applied counter carry file")
			}
		} else {
			s.carry = &carryBatch{ID: file.Batch, Counts: file.Counts}
			if unknown > 0 {
				s.deps.Logger.Log("warn", "status", "carry_unknown_counters", platform.Fields{Count: unknown})
			}
		}
	}
	s.pending["server.starts"] = addCount(s.pending["server.starts"], 1)
	return nil
}

// FlushCounters registers a flush at the start of a writable transaction.
// Call it once, before any writes. Pending counts are persisted only if work
// in the transaction advances its generation, and are consumed after commit.
func (s *Service) FlushCounters(tx *storage.Tx) error {
	start := tx.Generation()
	tx.OnCommitting(func(tx *storage.Tx) error {
		if tx.Generation() == start {
			return nil
		}
		return s.flushCounters(tx)
	})
	return nil
}

func (s *Service) flushCounters(tx *storage.Tx) error {
	s.mu.Lock()
	pending, carry := maps.Clone(s.pending), s.carry
	s.mu.Unlock()

	counts := pending
	if carry != nil {
		counts = maps.Clone(pending)
		for name, delta := range carry.Counts {
			counts[name] = addCount(counts[name], delta)
		}
	}
	if len(counts) == 0 && carry == nil {
		return nil
	}
	if previous := tx.CurrentChange(); previous == (storage.Change{}) {
		// Rule helpers can restore an empty stamp. Reuse the first write's
		// attribution, which is already recorded for this generation.
		meta, err := tx.Meta()
		if err != nil {
			return err
		}
		tx.Change(meta.LastChange)
		defer tx.Change(previous)
	}
	bucket := s.owned.In(tx)
	for name, delta := range counts {
		if err := addStoredCounter(bucket, name, delta); err != nil {
			return err
		}
	}
	if carry != nil {
		if err := replaceCarryMarker(bucket, "carry."+carry.ID); err != nil {
			return err
		}
	}
	generation := tx.Generation()
	s.mu.Lock()
	s.flushing = counterFlush{generation, pending}
	s.mu.Unlock()
	tx.OnCommitted(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.flushGeneration = generation
		s.flushing = counterFlush{}
		for name, delta := range pending {
			s.pending[name] -= delta
			if s.pending[name] == 0 {
				delete(s.pending, name)
			}
		}
		if carry != nil {
			// The marker makes a surviving file safe to read after a restart.
			_ = os.Remove(s.carryPath())
			s.carry = nil
		}
	})
	return nil
}

func addStoredCounter(bucket *storage.Bucket, name string, delta uint64) error {
	key := []any{name}
	raw, found, err := bucket.Get(countersFamily, key)
	if err != nil {
		return err
	}
	record := counterRecord{RecordMeta: storage.RecordMeta{ID: name}}
	if found {
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
	}
	record.Value = addCount(record.Value, delta)
	return bucket.PutRecord(countersFamily, key, record)
}

func replaceCarryMarker(bucket *storage.Bucket, name string) error {
	var old []string
	if err := bucket.Scan(countersFamily, nil, func(key []any, _ []byte) error {
		marker := key[0].(string)
		if strings.HasPrefix(marker, "carry.") && marker != name {
			old = append(old, marker)
		}
		return nil
	}); err != nil {
		return err
	}
	if err := bucket.PutRecord(countersFamily, []any{name}, counterRecord{RecordMeta: storage.RecordMeta{ID: name}, Value: 1}); err != nil {
		return err
	}
	for _, marker := range old {
		if err := bucket.Delete(countersFamily, []any{marker}); err != nil {
			return err
		}
	}
	return nil
}

// WriteCarry publishes pending counts at graceful shutdown after the last write.
func (s *Service) WriteCarry() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	counts := maps.Clone(s.pending)
	if s.carry != nil {
		for name, delta := range s.carry.Counts {
			counts[name] = addCount(counts[name], delta)
		}
	}
	if len(counts) == 0 {
		return nil
	}
	var id [16]byte
	rand.Read(id[:])
	raw, err := json.Marshal(carryFile{Version: 1, Batch: hex.EncodeToString(id[:]), Counts: counts})
	if err != nil {
		return err
	}
	if err := platform.WriteAtomic(s.carryPath(), raw, 0o600); err != nil {
		return errors.New("cannot write counter carry file")
	}
	return nil
}
