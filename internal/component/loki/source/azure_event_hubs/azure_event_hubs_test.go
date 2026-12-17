package azure_event_hubs

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/grafana/alloy/internal/component"
	"github.com/grafana/alloy/internal/component/common/loki"
	kt "github.com/grafana/alloy/internal/component/loki/source/internal/kafkatarget"
	"github.com/grafana/alloy/syntax"
)

func TestAlloyConfigOAuth(t *testing.T) {
	var exampleAlloyConfig = `

	fully_qualified_namespace = "my-ns.servicebus.windows.net:9093"
	event_hubs                = ["test"]
	forward_to                = []

	authentication {
		mechanism = "oauth"
	}
`

	var args Arguments
	err := syntax.Unmarshal([]byte(exampleAlloyConfig), &args)
	require.NoError(t, err)
}

func TestAlloyConfigConnectionString(t *testing.T) {
	var exampleAlloyConfig = `

	fully_qualified_namespace = "my-ns.servicebus.windows.net:9093"
	event_hubs                = ["test"]
	forward_to                = []

	authentication {
		mechanism         = "connection_string"
		connection_string = "my-conn-string"
	}
`

	var args Arguments
	err := syntax.Unmarshal([]byte(exampleAlloyConfig), &args)
	require.NoError(t, err)
}

func TestAlloyConfigValidateAssignor(t *testing.T) {
	var exampleAlloyConfig = `

	fully_qualified_namespace = "my-ns.servicebus.windows.net:9093"
	event_hubs                = ["test"]
	forward_to                = []
    assignor                  = "invalid-value"

	authentication {
		mechanism         = "connection_string"
		connection_string = "my-conn-string"
	}
`

	var args Arguments
	err := syntax.Unmarshal([]byte(exampleAlloyConfig), &args)
	require.EqualError(t, err, "assignor value invalid-value is invalid, must be one of: [sticky roundrobin range]")
}

type fakeSyncer struct {
	stopped int
}

func (f *fakeSyncer) Stop() error {
	f.stopped++
	return nil
}

func TestUpdateStopsPreviousTarget(t *testing.T) {
	var created []*fakeSyncer
	orig := newTargetSyncer
	newTargetSyncer = func(_ *slog.Logger, _ kt.Config, _ loki.EntryHandler, _ kt.MessageParser) (targetSyncer, error) {
		s := &fakeSyncer{}
		created = append(created, s)
		return s, nil
	}
	t.Cleanup(func() { newTargetSyncer = orig })

	args := getDefault()
	args.FullyQualifiedNamespace = "my-ns.servicebus.windows.net:9093"
	args.EventHubs = []string{"test"}
	args.Authentication = AzureEventHubsAuthentication{
		Mechanism:        AuthenticationMechanismConnectionString,
		ConnectionString: "my-conn-string",
	}

	c, err := New(component.Options{Logger: slog.New(slog.DiscardHandler)}, args)
	require.NoError(t, err)
	require.Len(t, created, 1)

	args.UseIncomingTimestamp = true
	require.NoError(t, c.Update(args))
	require.Len(t, created, 2)
	require.Equal(t, 1, created[0].stopped, "previous target must be stopped on update")
	require.Equal(t, 0, created[1].stopped)
}
