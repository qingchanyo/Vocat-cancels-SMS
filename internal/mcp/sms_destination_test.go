package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"vocat/internal/device"
	"vocat/internal/smspolicy"
	"vocat/internal/store"
)

func TestSMSSendUsesPersistentChinaDestinationSwitch(t *testing.T) {
	ctx := context.Background()
	server, database := newTestServer(t, &fakeDevices{entries: []device.Device{onlineEntry()}}, nil)
	input := smsSendInput{DeviceID: configuredID, Phone: "+8613800138000", Message: "synthetic test"}
	for _, enabled := range []bool{false, true, false} {
		value, _ := json.Marshal(map[string]bool{"enabled": enabled})
		if err := database.UpsertAppSetting(ctx, store.AppSetting{Key: smspolicy.AllowChinaSettingKey, Value: value}); err != nil {
			t.Fatal(err)
		}
		_, result, err := server.smsSend(ctx, nil, input)
		if enabled {
			if err != nil || !result.AllPartsAccepted {
				t.Fatalf("enabled destination: %+v, %v", result, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "+86") {
			t.Fatalf("disabled destination: %+v, %v", result, err)
		}
	}
}
