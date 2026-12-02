package sub

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
)

func TestBalancerJSONPreservesClientRouting(t *testing.T) {
	for _, app := range []string{"Happ", "INCY"} {
		t.Run(app, func(t *testing.T) {
			seedSubDB(t)
			a := seedSubInbound(t, "s1", "a", 4991, 1, wsTLSStream)
			b := seedSubInbound(t, "s1", "b", 4992, 2, wsTLSStream)
			seedSubBalancer(t, &model.SubBalancer{
				Remark: "automatic", Strategy: "random", InboundIds: []int{a.Id, b.Id}, Enabled: true, AutoJson: true,
			})
			profile := strings.ToLower(app) + "://routing/onadd/" + base64.StdEncoding.EncodeToString([]byte(`{"Name":"client","DirectSites":["domain:routing-regression.example"]}`))
			router := gin.New()
			NewSUBController(router.Group("/"), WithSUBJsonEnabled(true), WithSUBJsonUserAgentRegex("(?i)happ|incy"),
				WithSUBEnableRouting(true), WithSUBRoutingRules(profile),
				WithSUBIncyEnableRouting(true), WithSUBIncyRoutingRules(profile))
			for _, path := range []string{"/sub/s1", "/json/s1"} {
				req := httptest.NewRequest(http.MethodGet, path, nil)
				req.Header.Set("User-Agent", app+"/1.0")
				resp := httptest.NewRecorder()
				router.ServeHTTP(resp, req)
				if resp.Code != http.StatusOK || (path == "/sub/s1" && !strings.Contains(resp.Header().Get("Content-Type"), "application/json")) {
					t.Fatalf("%s: expected JSON, got %d %s", path, resp.Code, resp.Body.String())
				}
				if resp.Header().Get("Routing") != profile {
					t.Errorf("%s: client routing header lost", path)
				}
				for _, doc := range parseSubJsonDocs(t, resp.Body.String()) {
					routing := doc["routing"].(map[string]any)
					found := false
					for _, raw := range routing["rules"].([]any) {
						rule := raw.(map[string]any)
						if domains, ok := rule["domain"].([]any); ok && len(domains) == 1 && domains[0] == "domain:routing-regression.example" && rule["outboundTag"] == "direct" {
							found = true
						}
					}
					if !found {
						t.Errorf("%s: routing missing from document %v", path, doc["remarks"])
					}
				}
			}
		})
	}
}
