package mcp

import (
	"context"
	"fmt"
	"strings"

	clientassets "github.com/bishopfox/sliver/client/assets"
	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
)

// rpcBackend adapts the generated gRPC client (variadic call options) to the
// agenttools.Backend interface used by the shared tool implementations.
type rpcBackend struct {
	rpc rpcpb.SliverRPCClient
}

func (b rpcBackend) GetSessions(ctx context.Context, in *commonpb.Empty) (*clientpb.Sessions, error) {
	return b.rpc.GetSessions(ctx, in)
}

func (b rpcBackend) GetBeacons(ctx context.Context, in *commonpb.Empty) (*clientpb.Beacons, error) {
	return b.rpc.GetBeacons(ctx, in)
}

func (b rpcBackend) GetBeaconTaskContent(ctx context.Context, in *clientpb.BeaconTask) (*clientpb.BeaconTask, error) {
	return b.rpc.GetBeaconTaskContent(ctx, in)
}

func (b rpcBackend) Ls(ctx context.Context, in *sliverpb.LsReq) (*sliverpb.Ls, error) {
	return b.rpc.Ls(ctx, in)
}

func (b rpcBackend) Mv(ctx context.Context, in *sliverpb.MvReq) (*sliverpb.Mv, error) {
	return b.rpc.Mv(ctx, in)
}

func (b rpcBackend) Cp(ctx context.Context, in *sliverpb.CpReq) (*sliverpb.Cp, error) {
	return b.rpc.Cp(ctx, in)
}

func (b rpcBackend) Rm(ctx context.Context, in *sliverpb.RmReq) (*sliverpb.Rm, error) {
	return b.rpc.Rm(ctx, in)
}

func (b rpcBackend) Mkdir(ctx context.Context, in *sliverpb.MkdirReq) (*sliverpb.Mkdir, error) {
	return b.rpc.Mkdir(ctx, in)
}

func (b rpcBackend) Cd(ctx context.Context, in *sliverpb.CdReq) (*sliverpb.Pwd, error) {
	return b.rpc.Cd(ctx, in)
}

func (b rpcBackend) Download(ctx context.Context, in *sliverpb.DownloadReq) (*sliverpb.Download, error) {
	return b.rpc.Download(ctx, in)
}

func (b rpcBackend) Pwd(ctx context.Context, in *sliverpb.PwdReq) (*sliverpb.Pwd, error) {
	return b.rpc.Pwd(ctx, in)
}

func (b rpcBackend) Chmod(ctx context.Context, in *sliverpb.ChmodReq) (*sliverpb.Chmod, error) {
	return b.rpc.Chmod(ctx, in)
}

func (b rpcBackend) Chown(ctx context.Context, in *sliverpb.ChownReq) (*sliverpb.Chown, error) {
	return b.rpc.Chown(ctx, in)
}

func (b rpcBackend) Chtimes(ctx context.Context, in *sliverpb.ChtimesReq) (*sliverpb.Chtimes, error) {
	return b.rpc.Chtimes(ctx, in)
}

func (b rpcBackend) Mount(ctx context.Context, in *sliverpb.MountReq) (*sliverpb.Mount, error) {
	return b.rpc.Mount(ctx, in)
}

func (b rpcBackend) Ifconfig(ctx context.Context, in *sliverpb.IfconfigReq) (*sliverpb.Ifconfig, error) {
	return b.rpc.Ifconfig(ctx, in)
}

func (b rpcBackend) Netstat(ctx context.Context, in *sliverpb.NetstatReq) (*sliverpb.Netstat, error) {
	return b.rpc.Netstat(ctx, in)
}

func (b rpcBackend) Ps(ctx context.Context, in *sliverpb.PsReq) (*sliverpb.Ps, error) {
	return b.rpc.Ps(ctx, in)
}

func (b rpcBackend) GetEnv(ctx context.Context, in *sliverpb.EnvReq) (*sliverpb.EnvInfo, error) {
	return b.rpc.GetEnv(ctx, in)
}

func (b rpcBackend) Ping(ctx context.Context, in *sliverpb.Ping) (*sliverpb.Ping, error) {
	return b.rpc.Ping(ctx, in)
}

func (b rpcBackend) Screenshot(ctx context.Context, in *sliverpb.ScreenshotReq) (*sliverpb.Screenshot, error) {
	return b.rpc.Screenshot(ctx, in)
}

func (b rpcBackend) Execute(ctx context.Context, in *sliverpb.ExecuteReq) (*sliverpb.Execute, error) {
	return b.rpc.Execute(ctx, in)
}

func (b rpcBackend) ExecuteWindows(ctx context.Context, in *sliverpb.ExecuteWindowsReq) (*sliverpb.Execute, error) {
	return b.rpc.ExecuteWindows(ctx, in)
}

func (b rpcBackend) ExecuteAssembly(ctx context.Context, in *sliverpb.ExecuteAssemblyReq) (*sliverpb.ExecuteAssembly, error) {
	return b.rpc.ExecuteAssembly(ctx, in)
}

func (b rpcBackend) Sideload(ctx context.Context, in *sliverpb.SideloadReq) (*sliverpb.Sideload, error) {
	return b.rpc.Sideload(ctx, in)
}

func (b rpcBackend) SpawnDll(ctx context.Context, in *sliverpb.InvokeSpawnDllReq) (*sliverpb.SpawnDll, error) {
	return b.rpc.SpawnDll(ctx, in)
}

func (b rpcBackend) RegisterExtension(ctx context.Context, in *sliverpb.RegisterExtensionReq) (*sliverpb.RegisterExtension, error) {
	return b.rpc.RegisterExtension(ctx, in)
}

func (b rpcBackend) ListExtensions(ctx context.Context, in *sliverpb.ListExtensionsReq) (*sliverpb.ListExtensions, error) {
	return b.rpc.ListExtensions(ctx, in)
}

func (b rpcBackend) CallExtension(ctx context.Context, in *sliverpb.CallExtensionReq) (*sliverpb.CallExtension, error) {
	return b.rpc.CallExtension(ctx, in)
}

// clientBackend also satisfies the gRPC client surface for the store adapter.
func (b rpcBackend) client() rpcpb.SliverRPCClient { return b.rpc }

// clientStore implements agenttools.Store over the multiplayer gRPC API so a
// remote operator can read and write loot/credentials just like the server.
type clientStore struct {
	rpc rpcpb.SliverRPCClient
}

func (s clientStore) LootList(ctx context.Context) ([]*clientpb.Loot, error) {
	all, err := s.rpc.LootAll(ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	return all.GetLoot(), nil
}

func (s clientStore) LootContent(ctx context.Context, requestedID string, full bool) (*clientpb.Loot, error) {
	loot, err := s.resolveLoot(ctx, requestedID)
	if err != nil {
		return nil, err
	}
	entry, err := s.rpc.LootContent(ctx, &clientpb.Loot{ID: loot.GetID()})
	if err != nil {
		return nil, err
	}
	if !full {
		entry.File = nil
	}
	return entry, nil
}

func (s clientStore) LootAdd(ctx context.Context, loot *clientpb.Loot) (*clientpb.Loot, error) {
	return s.rpc.LootAdd(ctx, loot)
}

func (s clientStore) LootRm(ctx context.Context, requestedID string) error {
	loot, err := s.resolveLoot(ctx, requestedID)
	if err != nil {
		return err
	}
	_, err = s.rpc.LootRm(ctx, &clientpb.Loot{ID: loot.GetID()})
	return err
}

func (s clientStore) CredentialsList(ctx context.Context) ([]*clientpb.Credential, error) {
	credentials, err := s.rpc.Creds(ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	return credentials.GetCredentials(), nil
}

func (s clientStore) Credential(ctx context.Context, requestedID string) (*clientpb.Credential, error) {
	return s.resolveCredential(ctx, requestedID)
}

func (s clientStore) CredentialAdd(ctx context.Context, credential *clientpb.Credential) (*clientpb.Credential, error) {
	_, err := s.rpc.CredsAdd(ctx, &clientpb.Credentials{Credentials: []*clientpb.Credential{credential}})
	if err != nil {
		return nil, err
	}
	// The RPC returns an empty response, so look the row back up to get its ID.
	credentials, err := s.CredentialsList(ctx)
	if err != nil {
		return credential, nil
	}
	for _, candidate := range credentials {
		if candidate.GetCollection() == credential.GetCollection() &&
			candidate.GetUsername() == credential.GetUsername() &&
			candidate.GetHash() == credential.GetHash() &&
			candidate.GetPlaintext() == credential.GetPlaintext() {
			return candidate, nil
		}
	}
	return credential, nil
}

func (s clientStore) CredentialRm(ctx context.Context, requestedID string) error {
	credential, err := s.resolveCredential(ctx, requestedID)
	if err != nil {
		return err
	}
	_, err = s.rpc.CredsRm(ctx, &clientpb.Credentials{Credentials: []*clientpb.Credential{credential}})
	return err
}

func (s clientStore) resolveLoot(ctx context.Context, requestedID string) (*clientpb.Loot, error) {
	requestedID = strings.TrimSpace(requestedID)
	if requestedID == "" {
		return nil, fmt.Errorf("loot_id is required")
	}
	entries, err := s.LootList(ctx)
	if err != nil {
		return nil, err
	}
	matches := make([]*clientpb.Loot, 0, 1)
	for _, entry := range entries {
		if entry != nil && (entry.GetID() == requestedID || strings.HasPrefix(entry.GetID(), requestedID)) {
			matches = append(matches, entry)
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("loot %q not found", requestedID)
	case 1:
		return matches[0], nil
	default:
		return nil, fmt.Errorf("loot ID prefix %q is ambiguous", requestedID)
	}
}

func (s clientStore) resolveCredential(ctx context.Context, requestedID string) (*clientpb.Credential, error) {
	requestedID = strings.TrimSpace(requestedID)
	if requestedID == "" {
		return nil, fmt.Errorf("credential_id is required")
	}
	credentials, err := s.CredentialsList(ctx)
	if err != nil {
		return nil, err
	}
	matches := make([]*clientpb.Credential, 0, 1)
	for _, credential := range credentials {
		if credential != nil && (credential.GetID() == requestedID || strings.HasPrefix(credential.GetID(), requestedID)) {
			matches = append(matches, credential)
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("credential %q not found", requestedID)
	case 1:
		return matches[0], nil
	default:
		return nil, fmt.Errorf("credential ID prefix %q is ambiguous", requestedID)
	}
}

// clientPackages points the package tools at the operator's local AI store.
type clientPackages struct{}

func (clientPackages) AliasesDir() string    { return clientassets.GetAIAliasesDir() }
func (clientPackages) ExtensionsDir() string { return clientassets.GetAIExtensionsDir() }
