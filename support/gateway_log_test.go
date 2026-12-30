package support

import (
	"strings"
	"testing"
)

func TestFormatGatewayFailure(t *testing.T) {
	got := FormatGatewayFailure("Asaas", "GET", "https://api.asaas.com/v3/customers?cpfCnpj=12345678909", 404,
		`{"name":"Fulana Teste","cpfCnpj":"98765432100","externalReference":"pedido-1"}`,
		"{\n \"error\": \"nao encontrado\", \"cpf\": \"123.456.789-09\", \"card\": \"4111 1111 1111 1111\", \"email\": \"a.b@c.com\"}")

	for _, want := range []string{"Asaas GET https://api.asaas.com/v3/customers status=404", "nao encontrado", `customer="Fulana Teste" reference="pedido-1"`} {
		if !strings.Contains(got, want) {
			t.Errorf("faltou %q em %q", want, got)
		}
	}
	for _, leak := range []string{"98765432100", "12345678909", "123.456.789-09", "4111", "a.b@c.com", "\n"} {
		if strings.Contains(got, leak) {
			t.Errorf("vazou %q em %q", leak, got)
		}
	}
	if got := FormatGatewayFailure("Asaas", "POST", "u", 404, "", ""); !strings.HasSuffix(got, "response=(vazio)") {
		t.Errorf("corpo vazio: %q", got)
	}
	if got := FormatGatewayFailure("Asaas", "POST", "u", 500, "", strings.Repeat("é", 5000)); !strings.HasSuffix(got, "...(truncado)") {
		t.Error("corpo longo deveria ser truncado")
	}
}

func TestGatewayRequestInfo(t *testing.T) {
	cases := []struct{ name, request, customer, reference string }{
		{"asaas pix", `{"customer":"cus_1","externalReference":"p1"}`, "cus_1", "p1"},
		{"asaas cartao", `{"customer":"cus_1","externalReference":"p1","creditCard":{"holderName":"X","number":"4111"},"creditCardHolderInfo":{"name":"Ana Lima"}}`, "Ana Lima", "p1"},
		{"payzen", `{"orderId":"p2","customer":{"reference":"REF-1","billingDetails":{"firstName":"Ana","lastName":"Lima"}}}`, "Ana Lima", "p2"},
		{"picpay", `{"referenceId":"p3","buyer":{"firstName":"Ana","lastName":"Lima"}}`, "Ana Lima", "p3"},
		{"pagarme", `{"code":"p4","customer":{"name":"Ana Lima","code":"c1"}}`, "Ana Lima", "p4"},
		{"plano nao e cliente", `{"name":"Plano Ouro"}`, "", ""},
		{"get sem corpo", "", "", ""},
		{"picpay get", "http get", "", ""},
	}
	for _, c := range cases {
		if customer, reference := gatewayRequestInfo(c.request); customer != c.customer || reference != c.reference {
			t.Errorf("%s: veio %q %q", c.name, customer, reference)
		}
	}
}
