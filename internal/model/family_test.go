// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package model

import (
	"testing"

	"tgp/internal/tags"
)

func TestContractMarks(t *testing.T) {

	project := &Project{}

	httpFamily, kafka, mcp := ContractMarks(project, nil)
	if httpFamily || kafka || mcp {
		t.Fatal("nil contract")
	}

	httpContract := &Contract{Name: "Http", Annotations: tags.DocTags{TagServerHTTP: ""}}
	httpFamily, kafka, mcp = ContractMarks(project, httpContract)
	if !httpFamily || kafka || mcp {
		t.Fatalf("http: httpFamily=%v kafka=%v mcp=%v", httpFamily, kafka, mcp)
	}

	rpcContract := &Contract{Name: "Rpc", Annotations: tags.DocTags{TagServerJSONRPC: ""}}
	if !ContractIsHTTPFamily(project, rpcContract) {
		t.Fatal("jsonRPC-server is HTTP family")
	}

	wsContract := &Contract{Name: "Live", Annotations: tags.DocTags{TagServerWS: ""}}
	if !ContractIsHTTPFamily(project, wsContract) {
		t.Fatal("ws-server is HTTP family")
	}

	sseContract := &Contract{Name: "LiveSSE", Annotations: tags.DocTags{TagServerSSE: ""}}
	if !ContractIsHTTPFamily(project, sseContract) {
		t.Fatal("sse-server is HTTP family")
	}

	kafkaContract := &Contract{Name: "Orders", Annotations: tags.DocTags{TagKafka: ""}}
	httpFamily, kafka, mcp = ContractMarks(project, kafkaContract)
	if httpFamily || !kafka || mcp {
		t.Fatalf("kafka: httpFamily=%v kafka=%v mcp=%v", httpFamily, kafka, mcp)
	}

	mcpContract := &Contract{Name: "Weather", Annotations: tags.DocTags{TagServerMCP: ""}}
	httpFamily, kafka, mcp = ContractMarks(project, mcpContract)
	if httpFamily || kafka || !mcp {
		t.Fatalf("mcp: httpFamily=%v kafka=%v mcp=%v", httpFamily, kafka, mcp)
	}

	plain := &Contract{Name: "Plain"}
	httpFamily, kafka, mcp = ContractMarks(project, plain)
	if httpFamily || kafka || mcp {
		t.Fatal("plain contract has no family")
	}
}

func TestContractIsKafkaIgnoresLegacy(t *testing.T) {

	project := &Project{}
	legacy := &Contract{Name: "Legacy", Annotations: tags.DocTags{TagKafkaConsumer: ""}}
	if ContractIsKafka(project, legacy) {
		t.Fatal("legacy role must not be ContractIsKafka")
	}
	if !ContractHasLegacyKafkaRole(project, legacy) {
		t.Fatal("legacy role expected")
	}
}

func TestContractMCPTransportsDefaultBoth(t *testing.T) {

	project := &Project{}
	contract := &Contract{Name: "Weather", Annotations: tags.DocTags{TagServerMCP: ""}}
	if !ContractMCPHTTP(project, contract) || !ContractMCPStdio(project, contract) {
		t.Fatal("default both transports")
	}
	httpOnly := &Contract{Name: "HTTP", Annotations: tags.DocTags{TagServerMCP: "", TagMCPHTTP: ""}}
	if !ContractMCPHTTP(project, httpOnly) || ContractMCPStdio(project, httpOnly) {
		t.Fatal("mcp-http only")
	}
	stdioOnly := &Contract{Name: "Stdio", Annotations: tags.DocTags{TagServerMCP: "", TagMCPStdio: ""}}
	if ContractMCPHTTP(project, stdioOnly) || !ContractMCPStdio(project, stdioOnly) {
		t.Fatal("mcp-stdio only")
	}
}
