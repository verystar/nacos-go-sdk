package nacos

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// 服务端长轮询返回的 dataId 会经过 URL 编码（如 ":" 编码为 "%3A"），
// 校验 Listen 能正确解码并匹配含特殊字符的 dataId
func TestNacosConfig_Listen_DataIdMatch(t *testing.T) {
	cases := []struct {
		name   string
		dataId string
		body   string
		want   bool
	}{
		{"plain dataId", "demo.yml", "demo.yml%02DEFAULT_GROUP%02pay-dev%01\n", true},
		{"dataId with colon", "demo:api.yml", "demo%3Aapi.yml%02DEFAULT_GROUP%02pay-dev%01\n", true},
		{"dataId with colon and multiple items", "demo:api.yml", "other.yml%02DEFAULT_GROUP%02pay-dev%01demo%3Aapi.yml%02DEFAULT_GROUP%02pay-dev%01", true},
		{"other dataId changed", "other.yml", "demo%3Aapi.yml%02DEFAULT_GROUP%02pay-dev%01\n", false},
		{"empty response", "demo:api.yml", "", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(c.body))
			}))
			defer srv.Close()

			conf := &NacosConfig{
				HttpClient: srv.Client(),
				ServerAddr: srv.URL,
				Username:   "test",
				Logger:     &defualtLogger{},
				api:        &api{listenApi: "/nacos/v1/cs/configs/listener"},
			}

			got, err := conf.Listen("pay-dev", "DEFAULT_GROUP", c.dataId, "md5")
			if err != nil {
				t.Fatal(err)
			}

			if got != c.want {
				t.Fatalf("dataId:%s response:%q got:%v want:%v", c.dataId, c.body, got, c.want)
			}
		})
	}
}
