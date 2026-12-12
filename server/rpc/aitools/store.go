package aitools

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/server/db"
	"github.com/bishopfox/sliver/server/db/models"
	serverloot "github.com/bishopfox/sliver/server/loot"
)

// serverStore implements agenttools.Store against the server database.
type serverStore struct{}

func (serverStore) LootList(_ context.Context) ([]*clientpb.Loot, error) {
	allLoot := serverloot.GetLootStore().All()
	if allLoot == nil {
		return nil, fmt.Errorf("failed to load loot store")
	}
	return allLoot.GetLoot(), nil
}

func (serverStore) LootContent(_ context.Context, requestedID string, full bool) (*clientpb.Loot, error) {
	record, err := resolveLootRecord(requestedID)
	if err != nil {
		return nil, err
	}
	return serverloot.GetLootStore().GetContent(record.ID.String(), full)
}

func (serverStore) LootAdd(_ context.Context, loot *clientpb.Loot) (*clientpb.Loot, error) {
	return serverloot.GetLootStore().Add(loot)
}

func (serverStore) LootRm(_ context.Context, requestedID string) error {
	record, err := resolveLootRecord(requestedID)
	if err != nil {
		return err
	}
	if err := serverloot.GetLootStore().Rm(record.ID.String()); err != nil {
		return err
	}
	return nil
}

func (serverStore) CredentialsList(_ context.Context) ([]*clientpb.Credential, error) {
	dbCreds := []*models.Credential{}
	if err := db.Session().Where(&models.Credential{}).Find(&dbCreds).Error; err != nil {
		return nil, err
	}
	credentials := make([]*clientpb.Credential, 0, len(dbCreds))
	for _, cred := range dbCreds {
		if cred == nil {
			continue
		}
		credentials = append(credentials, cred.ToProtobuf())
	}
	return credentials, nil
}

func (serverStore) Credential(_ context.Context, requestedID string) (*clientpb.Credential, error) {
	record, err := resolveCredentialRecord(requestedID)
	if err != nil {
		return nil, err
	}
	return record.ToProtobuf(), nil
}

func (serverStore) CredentialAdd(_ context.Context, credential *clientpb.Credential) (*clientpb.Credential, error) {
	record := &models.Credential{
		Collection:     credential.GetCollection(),
		Username:       credential.GetUsername(),
		Plaintext:      credential.GetPlaintext(),
		Hash:           credential.GetHash(),
		HashType:       int32(credential.GetHashType()),
		IsCracked:      credential.GetIsCracked(),
		OriginHostUUID: models.ParseUUIDOrNil(strings.TrimSpace(credential.GetOriginHostUUID())),
	}
	if err := db.Session().Create(record).Error; err != nil {
		return nil, err
	}
	return record.ToProtobuf(), nil
}

func (serverStore) CredentialRm(_ context.Context, requestedID string) error {
	record, err := resolveCredentialRecord(requestedID)
	if err != nil {
		return err
	}
	return db.Session().Delete(record).Error
}

func resolveLootRecord(id string) (*models.Loot, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("loot_id is required")
	}

	if lootID := models.ParseUUIDOrNil(id); lootID != models.NilUUID() {
		record := &models.Loot{}
		err := db.Session().Where(&models.Loot{ID: lootID}).First(record).Error
		if err == nil {
			return record, nil
		}
		if !errors.Is(err, db.ErrRecordNotFound) {
			return nil, err
		}
	}

	records := []*models.Loot{}
	if err := db.Session().Where(&models.Loot{}).Find(&records).Error; err != nil {
		return nil, err
	}

	matches := make([]*models.Loot, 0, 1)
	for _, record := range records {
		if record != nil && strings.HasPrefix(record.ID.String(), id) {
			matches = append(matches, record)
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("loot %q not found", id)
	case 1:
		return matches[0], nil
	default:
		return nil, fmt.Errorf("loot ID prefix %q is ambiguous", id)
	}
}

func resolveCredentialRecord(id string) (*models.Credential, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("credential_id is required")
	}

	if credentialID := models.ParseUUIDOrNil(id); credentialID != models.NilUUID() {
		record := &models.Credential{}
		err := db.Session().Where(&models.Credential{ID: credentialID}).First(record).Error
		if err == nil {
			return record, nil
		}
		if !errors.Is(err, db.ErrRecordNotFound) {
			return nil, err
		}
	}

	records := []*models.Credential{}
	if err := db.Session().Where(&models.Credential{}).Find(&records).Error; err != nil {
		return nil, err
	}

	matches := make([]*models.Credential, 0, 1)
	for _, record := range records {
		if record != nil && strings.HasPrefix(record.ID.String(), id) {
			matches = append(matches, record)
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("credential %q not found", id)
	case 1:
		return matches[0], nil
	default:
		return nil, fmt.Errorf("credential ID prefix %q is ambiguous", id)
	}
}
