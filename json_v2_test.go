package me_geolocate

import (
	jsonv2 "encoding/json/v2"
	"strings"
	"testing"
)

// Geo JSON is decoded with encoding/json/v2 since v0.0.109, after a shadow
// trial (2026-11-11 to 2026-11-27, ~816k decodes) found no differences from
// v1 on real geoiplookup and Redis data, and encoded with it since v0.0.110,
// after re-encoding all 392,523 cached values with both found only v1's HTML
// escaping of "&" differed. These pin the v2 behavior relied on.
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

// Redis values are written with v2, which doesn't HTML-escape: "AT&T" is
// stored as-is, not as AT\u0026T. Values v1 wrote with the escape still decode
// to the same struct, so a cache holding both kinds reads back the same.
func TestEncodeGeoV2(t *testing.T) {
	geo := GeoIPData{IP: "1.2.3.4", ISP: "AT&T Enterprises, LLC", Success: true}
	b, err := jsonv2.Marshal(geo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"isp":"AT&T Enterprises, LLC"`) {
		t.Errorf("encoded %s, want & unescaped", b)
	}
	var fromV2, fromV1 GeoIPData
	if err := jsonv2.Unmarshal(b, &fromV2); err != nil {
		t.Fatal(err)
	}
	v1Bytes := `{"ip":"1.2.3.4","isp":"AT\u0026T Enterprises, LLC","success":true}`
	if err := jsonv2.Unmarshal([]byte(v1Bytes), &fromV1); err != nil {
		t.Fatal(err)
	}
	if fromV2 != geo || fromV1 != geo {
		t.Errorf("round trip: v2=%+v v1=%+v, want %+v", fromV2, fromV1, geo)
	}
}
