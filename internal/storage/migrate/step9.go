package migrate

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// The names format (D135). Its number is in three places: this file's name,
// the registration below and storage.CurrentFormat. namesSource names the
// format before it.
func init() {
	if err := Register(Step{From: 8, To: 9, Name: "format-9", Apply: applyNamesFormat}); err != nil {
		panic(err)
	}
}

var (
	namesSource = signalsFormat
	// The format adds the seat number of each project and role, and the index
	// of the seats a join created. Both families are additive: a store holds
	// them from the first numbered seat on.
	namesFormat = widen(namesSource, nil,
		storage.Family{Name: "membership/seat_numbers", Kind: storage.Record, Additive: true,
			Shape: storage.RecordShape(nil, req("project", slug), req("role", slug), req("highest", positive))},
		storage.Family{Name: "membership/join_seats", Kind: storage.Index, Additive: true, Shape: versioned()})
)

// applyNamesFormat rewrites no row and writes no join seat: no seat was
// created by a join before this format. It seeds the number of every known
// project and role from the seat ids that end in the pair and a number, so a
// number an operator already used is not given again. A pair is known from a
// seat record or a published role. The machine is never parsed out of an id:
// each pair is matched as a suffix, so an id that fits two pairs seeds both,
// which only skips numbers.
func applyNamesFormat(tx *storage.Tx) error {
	membership, err := tx.MigrationBucket("membership")
	if err != nil {
		return err
	}
	governance, err := tx.MigrationBucket("governance")
	if err != nil {
		return err
	}
	pairs := map[[2]string]int{}
	var seats []string
	if err := membership.Scan("seats", nil, func(key []any, raw []byte) error {
		value, refusal := contract.Decode(raw, familyShape(namesSource, "membership/seats"))
		if refusal != nil {
			return refusal
		}
		project, _ := value.(*contract.Object).Get("project")
		role, _ := value.(*contract.Object).Get("role")
		pairs[[2]string{project.(string), role.(string)}] = 0
		seats = append(seats, key[0].(string))
		return nil
	}); err != nil {
		return corruptRow("membership", "seats")
	}
	if err := governance.Scan("roles", nil, func(key []any, _ []byte) error {
		pairs[[2]string{key[0].(string), key[1].(string)}] = 0
		return nil
	}); err != nil {
		return corruptRow("governance", "roles")
	}
	for _, pair := range slices.SortedFunc(maps.Keys(pairs), func(a, b [2]string) int { return slices.Compare(a[:], b[:]) }) {
		highest := 0
		for _, id := range seats {
			highest = max(highest, seatNumber(id, pair[0], pair[1]))
		}
		if highest == 0 {
			continue
		}
		// A new row takes the step's stamp, as any record a command writes does.
		if err := membership.PutRecord("seat_numbers", []any{pair[0], pair[1]}, map[string]any{
			"id": pair[0] + "/" + pair[1], "project": pair[0], "role": pair[1], "highest": highest,
		}); err != nil {
			return err
		}
	}
	return tx.ValidateMigrationTarget(namesFormat)
}

// seatNumber returns n when id is <slug>-<project>-<role>-<n>, with n a
// positive decimal that has no leading zero, and 0 otherwise.
func seatNumber(id, project, role string) int {
	cut := strings.LastIndexByte(id, '-')
	machine, found := strings.CutSuffix(id[:max(cut, 0)], "-"+project+"-"+role)
	digits := id[cut+1:]
	if !found || !slug.Pattern.MatchString(machine) || digits == "" || digits[0] == '0' || strings.Trim(digits, "0123456789") != "" {
		return 0
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0 // A number too large for the counter seeds nothing.
	}
	return n
}
