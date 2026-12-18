package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"

	"github.com/direct-connect/go-dc/adc"
)

func TestClassifyPingErr(t *testing.T) {
	// obtain a real connection refused error from the OS (portable unix/windows)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedAddr := ln.Addr().String()
	_ = ln.Close()
	_, refused := net.Dial("tcp", closedAddr)
	if refused == nil {
		t.Fatal("expected dial to a closed port to fail")
	}

	cases := []struct {
		name  string
		err   error
		class resultClass
		code  int
	}{
		{name: "nil", err: nil, class: classOnline},
		{name: "timeout", err: context.DeadlineExceeded, class: classOffline},
		{name: "dns", err: &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: "invalid.invalid"}}, class: classOffline},
		{name: "eof", err: io.EOF, class: classOffline},
		{name: "unexpected eof", err: io.ErrUnexpectedEOF, class: classOffline},
		{name: "wrapped eof", err: fmt.Errorf("read: %w", io.EOF), class: classOffline},
		{name: "connection refused", err: refused, class: classOffline},
		{name: "joined dns", err: errors.Join(errors.New("probe failed"), &net.OpError{Op: "dial", Err: &net.DNSError{Err: "no such host"}}), class: classOffline},
		{name: "adc 226", err: adc.Error{Status: adc.Status{Sev: adc.Fatal, Code: 26}}, class: classHubError, code: 226},
		{name: "adc 200", err: adc.Error{Status: adc.Status{Sev: adc.Fatal}}, class: classHubError, code: 200},
		{name: "adc 230", err: adc.Error{Status: adc.Status{Sev: adc.Fatal, Code: 30}}, class: classHubError, code: 230},
		{name: "wrapped adc 226", err: fmt.Errorf("ping: %w", adc.Error{Status: adc.Status{Sev: adc.Fatal, Code: 26}}), class: classHubError, code: 226},
		{name: "pointer adc 226", err: &adc.Error{Status: adc.Status{Sev: adc.Fatal, Code: 26}}, class: classHubError, code: 226},
		{name: "tls mismatch", err: fmt.Errorf("TLS handshake failed: %w", errors.New("tls: first record does not look like a TLS handshake")), class: classError},
		{name: "generic", err: errors.New("boom"), class: classError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := classifyPingErr(c.err)
			if got.class != c.class || got.errCode != c.code {
				t.Fatalf("got class=%d code=%d, want class=%d code=%d", got.class, got.errCode, c.class, c.code)
			}
		})
	}
}

func TestPingResultStatus(t *testing.T) {
	cases := []struct {
		class resultClass
		xml   string
		json  string
	}{
		{classOnline, "Online", ""},
		{classHubError, "Error", "error"},
		{classOffline, "Offline", "offline"},
		{classError, "Error", "error"},
	}
	for _, c := range cases {
		r := pingResult{class: c.class}
		if got := r.xmlStatus(); got != c.xml {
			t.Errorf("class %d: xmlStatus=%q, want %q", c.class, got, c.xml)
		}
		if got := r.jsonStatus(); got != c.json {
			t.Errorf("class %d: jsonStatus=%q, want %q", c.class, got, c.json)
		}
	}
}

func TestExitCodeFor(t *testing.T) {
	cases := []struct {
		hubErr, hardErr bool
		want            int
	}{
		{false, false, 0},
		{true, false, 2},
		{false, true, 1},
		{true, true, 1},
	}
	for _, c := range cases {
		if got := exitCodeFor(c.hubErr, c.hardErr); got != c.want {
			t.Errorf("exitCodeFor(%v,%v)=%d, want %d", c.hubErr, c.hardErr, got, c.want)
		}
	}
}
