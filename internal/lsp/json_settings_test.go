package lsp

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func assertSameJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatalf("unmarshal got %s: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("unmarshal want %s: %v", want, err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Fatalf("json mismatch:\n got: %s\nwant: %s", got, want)
	}
}

func TestDisableAnalyzersInInitialize(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"missing options", `{"processId":1}`, `{"processId":1,"initializationOptions":{"analyses":{"structtag":false}}}`},
		{"null options", `{"initializationOptions":null}`, `{"initializationOptions":{"analyses":{"structtag":false}}}`},
		{"options without analyses", `{"initializationOptions":{"buildFlags":["-tags=dev"]}}`, `{"initializationOptions":{"buildFlags":["-tags=dev"],"analyses":{"structtag":false}}}`},
		{"analyses merged", `{"initializationOptions":{"analyses":{"unusedparams":true}}}`, `{"initializationOptions":{"analyses":{"unusedparams":true,"structtag":false}}}`},
		{"explicit enable overridden", `{"initializationOptions":{"analyses":{"structtag":true}}}`, `{"initializationOptions":{"analyses":{"structtag":false}}}`},
		{"hierarchical key reused", `{"initializationOptions":{"ui.diagnostic.analyses":{"unusedparams":false}}}`, `{"initializationOptions":{"ui.diagnostic.analyses":{"unusedparams":false,"structtag":false}}}`},
		{"non-object options untouched", `{"initializationOptions":"x"}`, `{"initializationOptions":"x"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			j := mustJSONNode(t, tc.src)
			jsonSettings.disableAnalyzersInInitialize(j)
			got, err := j.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			assertSameJSON(t, got, tc.want)
		})
	}
}

func TestDisableAnalyzersInConfiguration(t *testing.T) {
	params := mustJSONNode(t, `{"items":[
		{"scopeUri":"file:///a","section":"gopls"},
		{"section":"other"},
		{"section":"gopls"},
		{"section":"gopls"}
	]}`)
	res := mustJSONNode(t, `[
		{"ui.diagnostic.analyses":{"unusedparams":true},"gofumpt":true},
		{"analyses":{"structtag":true}},
		null,
		{}
	]`)
	jsonSettings.disableAnalyzersInConfiguration(params, res)
	got, err := res.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	assertSameJSON(t, got, `[
		{"ui.diagnostic.analyses":{"unusedparams":true,"structtag":false},"gofumpt":true},
		{"analyses":{"structtag":true}},
		{"analyses":{"structtag":false}},
		{"analyses":{"structtag":false}}
	]`)
}

func TestInitializeForwardsDisabledAnalyzers(t *testing.T) {
	bridge := &asyncBridgeStub{callResp: Response{Result: json.RawMessage(`{"capabilities":{"completionProvider":{"triggerCharacters":["."]}}}`)}}
	router := NewRouter(bridge)
	t.Cleanup(router.Stop)

	params := `{"rootUri":"file:///a","capabilities":{},"initializationOptions":{"analyses":{"unusedparams":true}}}`
	done := make(chan Response, 1)
	router.Call(Client, Request{Method: string(initialize), Params: json.RawMessage(params)}, func(r Response) {
		done <- r
	})
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("initialize callback was not invoked")
	}
	if len(bridge.calls) != 1 || bridge.calls[0].role != Gopls || bridge.calls[0].req.Method != string(initialize) {
		t.Fatalf("proxied calls = %#v", bridge.calls)
	}
	forwarded := mustJSONNode(t, string(bridge.calls[0].req.Params))
	got, err := forwarded.Get("initializationOptions").MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	assertSameJSON(t, got, `{"analyses":{"unusedparams":true,"structtag":false}}`)
}

func TestConfigurationResponseDisablesAnalyzers(t *testing.T) {
	bridge := &asyncBridgeStub{callResp: Response{Result: json.RawMessage(`[{"analyses":{"unusedparams":true}}]`)}}
	router := NewRouter(bridge)
	t.Cleanup(router.Stop)

	done := make(chan Response, 1)
	router.Call(Gopls, Request{Method: string(configuration), Params: json.RawMessage(`{"items":[{"section":"gopls"}]}`)}, func(r Response) {
		done <- r
	})
	var resp Response
	select {
	case resp = <-done:
	case <-time.After(time.Second):
		t.Fatal("configuration callback was not invoked")
	}
	if len(bridge.calls) != 1 || bridge.calls[0].role != Client || bridge.calls[0].req.Method != string(configuration) {
		t.Fatalf("proxied calls = %#v", bridge.calls)
	}
	if resp.Err != nil {
		t.Fatalf("configuration response error: %v", resp.Err)
	}
	assertSameJSON(t, resp.Result, `[{"analyses":{"unusedparams":true,"structtag":false}}]`)
}
