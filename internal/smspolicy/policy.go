// Package smspolicy applies the administrator's destination preference to all
// SMS entry points without changing number validation or carrier submission.
package smspolicy

import (
	"context"
	"encoding/json"

	"vocat/internal/device"
	"vocat/internal/store"
)

// AllowChinaSettingKey is unchanged from the v0.3.31 custom release so existing
// installations retain their saved preference when upgrading.
const AllowChinaSettingKey = "sms.allow_china_destinations"

// AllowChina reads on demand so changes also affect queued sends. Missing,
// malformed, or unreadable settings retain the default destination restriction.
func AllowChina(ctx context.Context, database *store.Store) bool {
	if database == nil {
		return false
	}
	setting, err := database.AppSetting(ctx, AllowChinaSettingKey)
	if err != nil {
		return false
	}
	var document struct {
		Enabled bool `json:"enabled"`
	}
	return json.Unmarshal(setting.Value, &document) == nil && document.Enabled
}

func BlockedDestination(ctx context.Context, database *store.Store, phone string) (bool, string) {
	blocked, reason := device.BlockedSMSDestination(phone)
	if blocked && AllowChina(ctx, database) {
		return false, ""
	}
	return blocked, reason
}
