package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vocat/internal/developer"
	"vocat/internal/device"
	"vocat/internal/store"
	"vocat/internal/vowifi"
)

func putSMSDestinationSetting(t *testing.T, s *Server, enabled bool) {
	t.Helper()
	r := httptest.NewRequest(http.MethodPut, "/api/settings/sms", strings.NewReader(fmt.Sprintf(`{"allow_china_destinations":%t}`, enabled)))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.handleSMSSettings(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), fmt.Sprintf(`"allow_china_destinations":%t`, enabled)) {
		t.Fatalf("PUT = %d %s", w.Code, w.Body.String())
	}
}

func TestSMSDestinationSettingRoundTrip(t *testing.T) {
	s := newSettingsTestServer(t)
	ctx := context.Background()
	get := httptest.NewRecorder()
	s.handleSMSSettings(get, httptest.NewRequest(http.MethodGet, "/api/settings/sms", nil))
	if get.Code != http.StatusOK || !strings.Contains(get.Body.String(), `"allow_china_destinations":false`) {
		t.Fatalf("default GET = %d %s", get.Code, get.Body.String())
	}
	for _, enabled := range []bool{true, false, true} {
		putSMSDestinationSetting(t, s, enabled)
		for _, phone := range []string{"+8613800138000", "8613800138000", "008613800138000", "+86 138-0013-8000"} {
			if blocked, _ := s.blockedSMSDestination(ctx, phone); blocked == enabled {
				t.Fatalf("enabled=%t phone=%s blocked=%t", enabled, phone, blocked)
			}
		}
		for _, phone := range []string{"+12025550177", "+85212345678", "+819012345678"} {
			if blocked, _ := s.blockedSMSDestination(ctx, phone); blocked {
				t.Fatalf("unrelated destination %s blocked", phone)
			}
		}
		if !developer.AutoClearModemStorage(ctx, s.store) {
			t.Fatal("destination update changed auto-clear")
		}
	}
	// An old client updating only auto-clear must not reset the new setting.
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPut, "/api/settings/sms", strings.NewReader(`{"auto_clear_modem_storage":false}`))
	s.handleSMSSettings(w, r)
	if w.Code != http.StatusOK || !s.allowChinaSMS(ctx) {
		t.Fatalf("old-client update reset destination setting: %d %s", w.Code, w.Body.String())
	}
	for _, body := range []string{`{}`, `{"allow_china_destinations":null}`, `{"allow_china_destinations":"true"}`} {
		w := httptest.NewRecorder()
		s.handleSMSSettings(w, httptest.NewRequest(http.MethodPut, "/api/settings/sms", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest || !s.allowChinaSMS(ctx) {
			t.Fatalf("invalid update %s: %d %s", body, w.Code, w.Body.String())
		}
	}
	for _, value := range []string{`{}`, `{"enabled":"true"}`, `null`} {
		if err := s.store.UpsertAppSetting(ctx, store.AppSetting{Key: allowChinaSMSSettingKey, Value: json.RawMessage(value)}); err != nil {
			t.Fatal(err)
		}
		if s.allowChinaSMS(ctx) {
			t.Fatalf("invalid stored setting enabled SMS: %s", value)
		}
	}
}

func TestSMSDestinationSettingSurvivesRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "vocat.db")
	db, err := store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{store: db, logger: regionTestLogger(), maxRequestBodyBytes: 4096}
	putSMSDestinationSetting(t, s, true)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	s = &Server{store: db}
	if !s.allowChinaSMS(ctx) {
		t.Fatal("setting lost after reopening database")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if s.allowChinaSMS(ctx) {
		t.Fatal("unreadable database allowed SMS")
	}
}

type destinationCellularSender struct {
	fakeDeviceController
	calls int
}

func (c *destinationCellularSender) SendSMS(_ context.Context, _, phone, _ string) (device.SMSSendResult, error) {
	c.calls++
	return device.SMSSendResult{To: phone, SubmittedAt: time.Now(), PartsTotal: 1, PartsAttempted: 1, PartsAccepted: 1, AllPartsAccepted: true, SubmissionStatus: "accepted"}, nil
}

type destinationIMSSender struct {
	fakeVoWiFiController
	calls int
}

func (c *destinationIMSSender) SendSMS(_ context.Context, _ string, r vowifi.SMSSubmitRequest) (vowifi.SMSSubmitResult, error) {
	c.calls++
	return vowifi.SMSSubmitResult{To: r.Recipient, SubmittedAt: time.Now(), PartsTotal: 1, PartsAttempted: 1, PartsAccepted: 1, AllPartsAccepted: true, SubmissionStatus: "accepted"}, nil
}

func TestSMSDestinationToggleGatesBothTransportsAndQueuedSends(t *testing.T) {
	for _, ims := range []bool{false, true} {
		t.Run(fmt.Sprintf("IMS=%t", ims), func(t *testing.T) {
			s := newSettingsTestServer(t)
			ctx := context.Background()
			if err := s.store.UpsertDevice(ctx, store.Device{ID: "ec20_1", Name: "EC20", VoWiFiEnabled: ims}); err != nil {
				t.Fatal(err)
			}
			cellular := &destinationCellularSender{fakeDeviceController: fakeDeviceController{entry: device.Device{
				ID: "ec20_1", Discovered: true, Snapshot: &device.Snapshot{DeviceID: "ec20_1"},
			}}}
			vowifiSender := &destinationIMSSender{fakeVoWiFiController: fakeVoWiFiController{state: vowifi.State{IMSReady: true, SMSReady: true}}}
			s.devices, s.vowifi = cellular, vowifiSender
			send := func(phone string) *httptest.ResponseRecorder {
				w := httptest.NewRecorder()
				r := httptest.NewRequest(http.MethodPost, "/api/sms/send", strings.NewReader(fmt.Sprintf(`{"device_id":"ec20_1","phone":%q,"message":"hello"}`, phone)))
				s.handleSMSSend(w, r)
				return w
			}
			for _, enabled := range []bool{false, true, false} {
				putSMSDestinationSetting(t, s, enabled)
				w := send("+8613800138000")
				if enabled {
					transport := "cellular_at"
					if ims {
						transport = "ims"
					}
					if w.Code != http.StatusAccepted || !strings.Contains(w.Body.String(), `"transport":"`+transport+`"`) {
						t.Fatalf("enabled send = %d %s", w.Code, w.Body.String())
					}
				} else if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "blocked_destination") {
					t.Fatalf("disabled send = %d %s", w.Code, w.Body.String())
				}
			}
			// Pending Telegram confirmations and scheduled tasks must recheck at execution.
			bot := &telegramBot{server: s}
			if _, err := bot.executeSMS(ctx, telegramPendingAction{DeviceID: "ec20_1", Argument: "+8613800138000", Text: "hello"}); err == nil {
				t.Fatal("pending Telegram send bypassed disabled setting")
			}
			if _, err := s.executeAutomaticSMS(ctx, store.AutomaticTask{DeviceID: "ec20_1"}, automaticTaskPayload{Phone: "+8613800138000", Message: "hello"}); err == nil {
				t.Fatal("scheduled send bypassed disabled setting")
			}
			if w := send("+12025550177"); w.Code != http.StatusAccepted {
				t.Fatalf("US send = %d %s", w.Code, w.Body.String())
			}
			if ims && (vowifiSender.calls != 2 || cellular.calls != 0) || !ims && (cellular.calls != 2 || vowifiSender.calls != 0) {
				t.Fatalf("unexpected transport calls: IMS=%d cellular=%d", vowifiSender.calls, cellular.calls)
			}
		})
	}
}

func TestSMSDestinationSettingsRequiresLogin(t *testing.T) {
	app := newTestApplication(t)
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		r, err := http.NewRequest(method, app.server.URL+"/api/settings/sms", strings.NewReader(`{"allow_china_destinations":true}`))
		if err != nil {
			t.Fatal(err)
		}
		response, err := app.client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("unauthenticated %s = %d", method, response.StatusCode)
		}
	}
}
