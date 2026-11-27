package me_geolocate

import (
	jsonv2 "encoding/json/v2"
	"testing"
)

// Geo JSON is decoded with encoding/json/v2 since v0.0.109, after a shadow
// trial (2026-11-11 to 2026-11-27, ~816k decodes) found no differences from
// v1 on real geoiplookup and Redis data. These pin the v2 behavior relied on.
func TestDecodeGeoV2(t *testing.T) {
	// Decoding merges into the existing value: the IP set before the lookup
	// survives a body that omits it, as it did with v1.
	geo := GeoIPData{IP: "1.2.3.4"}
	if err := jsonv2.Unmarshal([]byte(`{"isp":"Acme","country_code":"US","success":true}`), &geo); err != nil {
		t.Fatal(err)
	}
	if geo.IP != "1.2.3.4" || geo.ISP != "Acme" || !geo.Success {
		t.Errorf("decoded %+v", geo)
	}

	// v2's stricter defaults: these now fail instead of being accepted.
	for name, body := range map[string]string{
		"duplicate key": `{"isp":"A","isp":"B"}`,
		"invalid utf-8": "{\"isp\":\"Acme\xff\"}",
	} {
		var g GeoIPData
		if err := jsonv2.Unmarshal([]byte(body), &g); err == nil {
			t.Errorf("%s: want an error, got %+v", name, g)
		}
	}

	// Keys match case-sensitively: "ISP" no longer fills the isp field.
	var g GeoIPData
	if err := jsonv2.Unmarshal([]byte(`{"ISP":"Acme"}`), &g); err != nil || g.ISP != "" {
		t.Errorf("case-different key: ISP=%q err=%v, want empty and no error", g.ISP, err)
	}
}
