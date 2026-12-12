package agenttools

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
)

// fakeStore is an in-memory agenttools.Store used by the store tool tests.
type fakeStore struct {
	loot      map[string]*clientpb.Loot
	creds     map[string]*clientpb.Credential
	credOrder []string
	lootOrder []string
	seq       int
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		loot:  map[string]*clientpb.Loot{},
		creds: map[string]*clientpb.Credential{},
	}
}

func (s *fakeStore) nextID() string {
	s.seq++
	return fmt.Sprintf("%08d-1111-2222-3333-444455556666", s.seq)
}

func (s *fakeStore) LootList(context.Context) ([]*clientpb.Loot, error) {
	result := make([]*clientpb.Loot, 0, len(s.lootOrder))
	for _, id := range s.lootOrder {
		entry := s.loot[id]
		result = append(result, &clientpb.Loot{ID: entry.ID, Name: entry.Name, FileType: entry.FileType, OriginHostUUID: entry.OriginHostUUID, Size: int64(len(entry.GetFile().GetData()))})
	}
	return result, nil
}

func (s *fakeStore) LootContent(_ context.Context, requestedID string, full bool) (*clientpb.Loot, error) {
	id, err := matchID(requestedID, s.lootOrder, "loot")
	if err != nil {
		return nil, err
	}
	entry := s.loot[id]
	copied := &clientpb.Loot{ID: entry.ID, Name: entry.Name, FileType: entry.FileType, OriginHostUUID: entry.OriginHostUUID, Size: int64(len(entry.GetFile().GetData()))}
	if full {
		copied.File = &commonpb.File{Name: entry.GetFile().GetName(), Data: append([]byte(nil), entry.GetFile().GetData()...)}
	}
	return copied, nil
}

func (s *fakeStore) LootAdd(_ context.Context, loot *clientpb.Loot) (*clientpb.Loot, error) {
	entry := &clientpb.Loot{
		ID:             s.nextID(),
		Name:           loot.Name,
		FileType:       loot.FileType,
		OriginHostUUID: loot.OriginHostUUID,
		Size:           int64(len(loot.GetFile().GetData())),
		File:           &commonpb.File{Name: loot.GetFile().GetName(), Data: append([]byte(nil), loot.GetFile().GetData()...)},
	}
	s.loot[entry.ID] = entry
	s.lootOrder = append(s.lootOrder, entry.ID)
	return entry, nil
}

func (s *fakeStore) LootRm(_ context.Context, requestedID string) error {
	id, err := matchID(requestedID, s.lootOrder, "loot")
	if err != nil {
		return err
	}
	delete(s.loot, id)
	s.lootOrder = without(s.lootOrder, id)
	return nil
}

func (s *fakeStore) CredentialsList(context.Context) ([]*clientpb.Credential, error) {
	result := make([]*clientpb.Credential, 0, len(s.credOrder))
	for _, id := range s.credOrder {
		result = append(result, s.creds[id])
	}
	return result, nil
}

func (s *fakeStore) Credential(_ context.Context, requestedID string) (*clientpb.Credential, error) {
	id, err := matchID(requestedID, s.credOrder, "credential")
	if err != nil {
		return nil, err
	}
	return s.creds[id], nil
}

func (s *fakeStore) CredentialAdd(_ context.Context, credential *clientpb.Credential) (*clientpb.Credential, error) {
	stored := &clientpb.Credential{
		ID:             s.nextID(),
		Collection:     credential.Collection,
		Username:       credential.Username,
		Plaintext:      credential.Plaintext,
		Hash:           credential.Hash,
		HashType:       credential.HashType,
		IsCracked:      credential.IsCracked,
		OriginHostUUID: credential.OriginHostUUID,
	}
	s.creds[stored.ID] = stored
	s.credOrder = append(s.credOrder, stored.ID)
	return stored, nil
}

func (s *fakeStore) CredentialRm(_ context.Context, requestedID string) error {
	id, err := matchID(requestedID, s.credOrder, "credential")
	if err != nil {
		return err
	}
	delete(s.creds, id)
	s.credOrder = without(s.credOrder, id)
	return nil
}

func matchID(requestedID string, ids []string, kind string) (string, error) {
	requestedID = strings.TrimSpace(requestedID)
	if requestedID == "" {
		return "", fmt.Errorf("%s id is required", kind)
	}
	sorted := append([]string(nil), ids...)
	sort.Strings(sorted)
	matches := make([]string, 0, 1)
	for _, id := range sorted {
		if id == requestedID || strings.HasPrefix(id, requestedID) {
			matches = append(matches, id)
		}
	}
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("%s %q not found", kind, requestedID)
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf("%s ID prefix %q is ambiguous", kind, requestedID)
	}
}

func without(ids []string, id string) []string {
	result := make([]string, 0, len(ids))
	for _, candidate := range ids {
		if candidate != id {
			result = append(result, candidate)
		}
	}
	return result
}
