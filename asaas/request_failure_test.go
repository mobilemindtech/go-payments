package asaas

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/beego/beego/v2/core/logs"
	"github.com/mobilemindtech/go-payments/api"
)

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Sem debug, uma resposta de erro precisa aparecer no log.
func TestRequestLogsFailureWithoutDebug(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()

	for _, status := range []int{400, 404, 200} {
		http.DefaultTransport = fakeTransport(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: status, Header: http.Header{}, Request: r,
				Body: io.NopCloser(strings.NewReader(`{"id":"motivo-asaas"}`))}, nil
		})

		file := t.TempDir() + "/out.log"
		if err := logs.SetLogger(logs.AdapterFile, `{"filename":"`+file+`"}`); err != nil {
			t.Fatal(err)
		}
		NewAsaas("pt-BR", "segredo", api.AsaasModeTest).post(map[string]string{"a": "b"}, "customers")
		logs.GetBeeLogger().Flush()
		out := readFile(t, file)
		logs.GetBeeLogger().DelLogger(logs.AdapterFile)

		if logged := strings.Contains(out, "motivo-asaas"); logged != (status != 200) {
			t.Errorf("status %d: logged=%v, log=%q", status, logged, out)
		}
		if strings.Contains(out, "segredo") {
			t.Error("access token vazou no log")
		}
	}
}

func readFile(t *testing.T, name string) string {
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
