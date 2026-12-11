// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tgp/internal/mcp/runtime"
)

func batchPost(body string) *http.Request {

	request := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader([]byte(body)))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	return request
}

// TestDecodeMessagesBatch — массив парсится как batch, объект как одиночное
// сообщение, пустой массив и чужая версия отклоняются.
func TestDecodeMessagesBatch(t *testing.T) {

	msgs, batch, err := runtime.DecodeMessages([]byte(`[{"jsonrpc":"2.0","id":1,"method":"ping"},{"jsonrpc":"2.0","id":2,"method":"ping"}]`))
	if err != nil || !batch || len(msgs) != 2 {
		t.Fatalf("batch должен парситься: batch=%v len=%d err=%v", batch, len(msgs), err)
	}
	msgs, batch, err = runtime.DecodeMessages([]byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	if err != nil || batch || len(msgs) != 1 {
		t.Fatalf("одиночное сообщение должно парситься: batch=%v len=%d err=%v", batch, len(msgs), err)
	}
	if _, _, err = runtime.DecodeMessages([]byte(`[]`)); err == nil {
		t.Fatal("пустой batch должен отклоняться")
	}
	if _, _, err = runtime.DecodeMessages([]byte(`[{"jsonrpc":"9.9","id":1,"method":"ping"}]`)); err == nil {
		t.Fatal("чужая версия в batch должна отклоняться")
	}
	if _, batch, err = runtime.DecodeMessages([]byte(`  `)); err == nil || batch {
		t.Fatal("пустое тело должно отклоняться")
	}
}

// TestHTTPBatchAnswersEachElement — batch обрабатывается поэлементно: ответы
// идут SSE-событиями, ошибка одного элемента не роняет остальные.
func TestHTTPBatchAnswersEachElement(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	handler := server.Handler()
	request := batchPost(`[{"jsonrpc":"2.0","id":1,"method":"ping"},{"jsonrpc":"2.0","id":2,"method":"no/such"},{"jsonrpc":"2.0","id":3,"method":"ping"}]`)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("ожидается 200, получено %d: %s", recorder.Code, recorder.Body.String())
	}
	if contentType := recorder.Header().Get("Content-Type"); !strings.Contains(contentType, "text/event-stream") {
		t.Fatalf("ответ batch должен быть SSE, получено %q", contentType)
	}
	var pingAnswers, methodErrors int
	for line := range strings.SplitSeq(recorder.Body.String(), "\n") {
		switch {
		case strings.HasPrefix(line, "data:") && strings.Contains(line, `"id":1`) && strings.Contains(line, `"result"`):
			pingAnswers++
		case strings.HasPrefix(line, "data:") && strings.Contains(line, `"id":2`) && strings.Contains(line, "-32601"):
			methodErrors++
		case strings.HasPrefix(line, "data:") && strings.Contains(line, `"id":3`) && strings.Contains(line, `"result"`):
			pingAnswers++
		}
	}
	if pingAnswers != 2 || methodErrors != 1 {
		t.Fatalf("ожидались 2 ping-ответа и 1 ошибка метода: ping=%d errors=%d body=%s", pingAnswers, methodErrors, recorder.Body.String())
	}
}

// TestHTTPBatchNotificationOnlyAccepted — batch из одних нотификаций
// отвечает 202 без тела.
func TestHTTPBatchNotificationOnlyAccepted(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	handler := server.Handler()
	request := batchPost(`[{"jsonrpc":"2.0","method":"notifications/initialized"},{"jsonrpc":"2.0","method":"notifications/roots/list_changed"}]`)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("ожидались 202, получено %d: %s", recorder.Code, recorder.Body.String())
	}
	if strings.TrimSpace(recorder.Body.String()) != "" {
		t.Fatalf("ответ на нотификации должен быть пустым: %s", recorder.Body.String())
	}
}

// TestStdioBatchAnswersPerElement — batch-строка stdio отвечает по строке на
// элемент, в порядке завершения, с matчингом по id.
func TestStdioBatchAnswersPerElement(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	input := `[{"jsonrpc":"2.0","id":1,"method":"ping"},{"jsonrpc":"2.0","id":2,"method":"no/such"}]` + "\n"
	var out bytes.Buffer
	if err := server.ServeStdio(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatalf("serve: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("ожидались 2 ответа, получено %d: %s", len(lines), out.String())
	}
	var pingAnswer, methodError int
	for _, line := range lines {
		switch {
		case strings.Contains(line, `"id":1`) && strings.Contains(line, `"result"`):
			pingAnswer++
		case strings.Contains(line, `"id":2`) && strings.Contains(line, "-32601"):
			methodError++
		default:
			t.Fatalf("неожиданный ответ: %s", line)
		}
	}
	if pingAnswer != 1 || methodError != 1 {
		t.Fatalf("ответы batch потеряны: ping=%d error=%d", pingAnswer, methodError)
	}
}

// TestStdioLineTooLongContinues — строка сверх лимита отвечает -32600 и не
// завершает сервер: следующая валидная строка обслуживается.
func TestStdioLineTooLongContinues(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	oversized := `{"jsonrpc":"2.0","id":9,"method":"ping","params":{"pad":"` + strings.Repeat("x", 2<<20) + `"}}`
	input := oversized + "\n" + `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n"
	var out bytes.Buffer
	if err := server.ServeStdio(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatalf("oversized-строка не должна завершать сервер: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("ожидались 2 исходящих сообщения, получено %d: %s", len(lines), out.String())
	}
	if !strings.Contains(lines[0], "line exceeds 1 MiB") || !strings.Contains(lines[0], "-32600") {
		t.Fatalf("первое сообщение должно быть -32600 по oversized-строке: %s", lines[0])
	}
	if !strings.Contains(lines[1], `"id":1`) || !strings.Contains(lines[1], `"result"`) {
		t.Fatalf("второй запрос должен обслуживаться: %s", lines[1])
	}
}

// TestParamHeadersIntPrecision — int-аргумент из arguments сравнивается с
// заголовком без искажения через float64.
func TestParamHeadersIntPrecision(t *testing.T) {

	arguments := []byte(`{"region":9007199254740993}`)
	values, err := runtime.ParamHeadersFromArguments(arguments, map[string]string{"region": "Mcp-Region"})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if values["Mcp-Region"] != "9007199254740993" {
		t.Fatalf("int-аргумент должен передаваться точно, получено %q", values["Mcp-Region"])
	}
}
