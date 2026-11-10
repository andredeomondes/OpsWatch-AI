package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
)

func TestObservabilityCatalogWithPostgres(t *testing.T) {
	store := authDatabase(t)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/query":
			_, _ = io.WriteString(w, `{"status":"success","data":{"resultType":"vector"}}`)
		case "/api/v1/label/__name__/values":
			_, _ = io.WriteString(w, `{"status":"success","data":["up"]}`)
		case "/api/v1/query_range":
			if r.URL.Query().Get("query") != `avg(up{job="checkout"})` {
				t.Error("unexpected query")
			}
			_, _ = fmt.Fprintf(w, `{"status":"success","data":{"resultType":"matrix","result":[{"values":[[%s,"1"]]}]}}`, r.URL.Query().Get("end"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer provider.Close()
	client, err := telemetry.NewClient(fmt.Sprintf(`{%q:{}}`, provider.URL))
	if err != nil {
		t.Fatal(err)
	}
	handler := New(store, slog.New(slog.NewTextHandler(io.Discard, nil)), Config{Origin: testOrigin, BootstrapToken: testToken, Telemetry: client})
	boot, _ := json.Marshal(credentials{Name: "Admin", Email: "admin@example.test", Password: testPassword, BootstrapToken: testToken})
	response := perform(handler, "POST", "/api/setup/bootstrap", testOrigin, string(boot), nil)
	status(t, response, 201)
	admin := response.Result().Cookies()[0]

	write := func(method, path string, body any, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
		payload := ""
		if body != nil {
			encoded, _ := json.Marshal(body)
			payload = string(encoded)
		}
		res := perform(handler, method, path, testOrigin, payload, cookie)
		status(t, res, want)
		return res
	}
	get := func(path string, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
		res := perform(handler, "GET", path, "", "", cookie)
		status(t, res, want)
		return res
	}
	get("/api/sources", nil, 401)
	source := telemetry.Source{Name: "Prometheus", Kind: telemetry.Prometheus, Endpoint: provider.URL, TimeoutSeconds: 2, Enabled: true}
	status(t, perform(handler, "POST", "/api/sources", "https://wrong.example", `{}`, admin), 403)
	res := write("POST", "/api/sources", source, admin, 201)
	if err := json.Unmarshal(res.Body.Bytes(), &source); err != nil {
		t.Fatal(err)
	}
	sourcePath := fmt.Sprintf("/api/sources/%d", source.ID)
	write("POST", sourcePath+"/test", nil, admin, 200)
	preview := sourcePath + "/preview"
	filter := map[string]string{"labelName": "job", "labelValue": "checkout"}
	if res := write("POST", preview, map[string]string{}, admin, 200); !strings.Contains(res.Body.String(), `"names":["up"]`) {
		t.Fatal("missing metric preview")
	}
	write("POST", preview, filter, admin, 422)
	status(t, perform(handler, "POST", preview, "https://wrong.example", `{}`, admin), 403)
	get("/api/sources", admin, 200)

	service := telemetry.Service{Name: "Checkout", Environment: "Produção", Bindings: []telemetry.Binding{
		{SourceID: source.ID, Kind: telemetry.Loki, LabelName: "job", LabelValue: "checkout"},
	}}
	write("POST", "/api/services", service, admin, 422)
	service.Bindings[0].Kind = telemetry.Prometheus
	service.Bindings[0].MetricName = "up"
	res = write("POST", "/api/services", service, admin, 201)
	if err := json.Unmarshal(res.Body.Bytes(), &service); err != nil {
		t.Fatal(err)
	}
	servicePath := fmt.Sprintf("/api/services/%d", service.ID)
	query := servicePath + "/telemetry?kind=prometheus&range=15m"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var viewerID int64
	if err := store.QueryRow(ctx, `INSERT INTO local_users (name,email,password_hash,role)
  VALUES ('Viewer','viewer@example.test',$1,'Viewer') RETURNING id`, auth.HashPassword(testPassword)).Scan(&viewerID); err != nil {
		t.Fatal(err)
	}
	token, digest := auth.NewToken()
	if err := store.CreateSession(ctx, viewerID, digest, time.Now().Add(time.Hour), 0); err != nil {
		t.Fatal(err)
	}
	viewer := &http.Cookie{Name: admin.Name, Value: token}
	write("POST", "/api/sources", source, viewer, 403)
	write("POST", sourcePath+"/test", nil, viewer, 403)
	write("POST", preview, map[string]string{}, viewer, 403)
	write("PUT", servicePath, service, viewer, 403)
	if res := get(query, viewer, 200); !strings.Contains(res.Body.String(), `"value":1`) {
		t.Fatal("missing metrics")
	}
	get("/api/services/missing", admin, 404)
	get(servicePath+"/telemetry?kind=prometheus&range=7d", admin, 400)

	source.Enabled = false
	write("PUT", sourcePath, source, admin, 200)
	write("POST", preview, map[string]string{}, admin, 422)
	get(query, admin, 409)
	source.Enabled = true
	write("PUT", sourcePath, source, admin, 200)
	write("PUT", servicePath+"/archive", map[string]bool{"archived": true}, admin, 204)
	get(query, admin, 409)
	write("PUT", servicePath+"/archive", map[string]bool{"archived": false}, admin, 204)
	service.Description = "Atualizado"
	write("PUT", servicePath, service, admin, 200)
	if res := get(servicePath, admin, 200); !strings.Contains(res.Body.String(), "Atualizado") {
		t.Fatal("missing edit")
	}
	get(query, admin, 200)
}
