package main

import (
	"context"
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
	"github.com/sirupsen/logrus/hooks/test"

	"github.com/quay/quay-builder/rpc"
)

type fakeClient struct {
	registeredToken string
}

func (f *fakeClient) Ping() (bool, error) { return true, nil }

func (f *fakeClient) RegisterBuildJob(token string) (*rpc.BuildArgs, error) {
	f.registeredToken = token
	return &rpc.BuildArgs{}, nil
}

func (f *fakeClient) Heartbeat(context.Context) {}

func (f *fakeClient) SetPhase(rpc.Phase, *rpc.PullMetadata) error { return nil }

func (f *fakeClient) FindMostSimilarTag(rpc.TagMetadata) (string, error) { return "", nil }

func (f *fakeClient) PublishBuildLogEntry(string) error { return nil }

func TestRegisterBuildJobDoesNotLogToken(t *testing.T) {
	const token = "eyJhbGciOiJSUzI1NiJ9.secret-registration-payload.signature"

	tests := []struct {
		name      string
		buildUUID string
	}{
		{name: "with build uuid", buildUUID: "0b6f2f7e-1234-4cde-9abc-def012345678"},
		{name: "without build uuid", buildUUID: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hook := test.NewGlobal()
			defer hook.Reset()
			log.SetLevel(log.TraceLevel)

			client := &fakeClient{}
			if _, err := registerBuildJob(client, token, tt.buildUUID); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if client.registeredToken != token {
				t.Fatalf("token not passed to build manager: got %q", client.registeredToken)
			}

			entries := hook.AllEntries()
			if len(entries) == 0 {
				t.Fatal("expected a registration log entry")
			}
			for _, e := range entries {
				msg, err := e.String()
				if err != nil {
					t.Fatalf("failed to format log entry: %v", err)
				}
				if strings.Contains(msg, token) {
					t.Errorf("registration token leaked into log: %q", msg)
				}
				if tt.buildUUID != "" && !strings.Contains(msg, tt.buildUUID) {
					t.Errorf("expected build uuid in log, got %q", msg)
				}
			}
		})
	}
}
