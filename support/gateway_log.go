package support

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/beego/beego/v2/core/logs"
)

const gatewayLogMaxBody = 2000

var (
	// CPF, CNPJ, telefone e cartão, com ou sem pontuação
	gatewayLogNumber = regexp.MustCompile(`\d(?:[ .\-/]?\d){9,18}`)
	gatewayLogEmail  = regexp.MustCompile(`[\w.+\-]+@[\w\-]+\.[\w.\-]+`)
)

// FormatGatewayFailure monta a linha de log de uma falha do gateway. O corpo sai em
// uma linha só, limitado e com dados pessoais mascarados. A query string é
// removida da URL, porque pode conter documento ou chave. Do request (JSON enviado ao
// gateway) só saem o nome do cliente e a referência do pedido, nunca o conteúdo.
func FormatGatewayFailure(gateway, method, url string, statusCode int, request, body string) string {
	url, _, _ = strings.Cut(url, "?")
	body = strings.Join(strings.Fields(body), " ")
	body = gatewayLogEmail.ReplaceAllString(body, "***@***")
	body = gatewayLogNumber.ReplaceAllString(body, "***")

	if runes := []rune(body); len(runes) > gatewayLogMaxBody {
		body = string(runes[:gatewayLogMaxBody]) + "...(truncado)"
	}
	if body == "" {
		body = "(vazio)"
	}

	customer, reference := gatewayRequestInfo(request)

	return strings.Join([]string{
		"GATEWAY FAILURE", gateway, method, url,
		"status=" + strconv.Itoa(statusCode),
		fmt.Sprintf("customer=%q reference=%q", customer, reference),
		"response=" + body}, " ")
}

// LogGatewayFailure grava a falha sempre, independente do modo debug.
func LogGatewayFailure(gateway, method, url string, statusCode int, request, body string) {
	logs.Error("%s", FormatGatewayFailure(gateway, method, url, statusCode, request, body))
}

// gatewayRequestInfo lê o nome do cliente e a referência do pedido do JSON enviado.
// Cada gateway usa campos diferentes; o que não existir volta vazio.
func gatewayRequestInfo(request string) (customer, reference string) {
	var root map[string]any
	if json.Unmarshal([]byte(request), &root) != nil {
		return "", ""
	}

	text := func(m map[string]any, keys ...string) string {
		for _, key := range keys {
			if v, _ := m[key].(string); strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
		return ""
	}
	object := func(m map[string]any, key string) map[string]any {
		v, _ := m[key].(map[string]any)
		return v
	}
	fullName := func(m map[string]any) string {
		return strings.TrimSpace(text(m, "firstName") + " " + text(m, "lastName"))
	}

	// Asaas, PayZen, PicPay e Pagarme, nessa ordem
	reference = text(root, "externalReference", "orderId", "referenceId", "code")

	names := []string{
		text(object(root, "customer"), "name"),                       // Pagarme
		fullName(object(object(root, "customer"), "billingDetails")), // PayZen
		fullName(object(root, "buyer")),                              // PicPay
		text(object(root, "creditCardHolderInfo"), "name"),           // Asaas, cartão
	}
	// Cadastro de cliente: o nome fica na raiz. Outros objetos (ex: plano) também têm
	// name, então só vale quando há documento.
	if text(root, "cpfCnpj", "document") != "" {
		names = append(names, text(root, "name"))
	}
	names = append(names, text(root, "customer")) // Asaas, Pix e boleto: id do cliente

	for _, name := range names {
		if name != "" {
			return name, reference
		}
	}
	return "", reference
}
