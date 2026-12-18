package main

import (
	"errors"
	"io"
	"net"

	"github.com/direct-connect/go-dc/adc"
)

type timeoutErr interface {
	Timeout() bool
}

type resultClass int

const (
	classOnline resultClass = iota
	classHubError
	classOffline
	classError
)

type pingResult struct {
	class   resultClass
	errCode int
}

func classifyPingErr(err error) pingResult {
	if err == nil {
		return pingResult{class: classOnline}
	}
	if isOfflineErr(err) {
		return pingResult{class: classOffline}
	}
	if code, ok := hubErrCode(err); ok {
		return pingResult{class: classHubError, errCode: code}
	}
	return pingResult{class: classError}
}

func isOfflineErr(err error) bool {
	if err == nil {
		return false
	}
	var te timeoutErr
	if errors.As(err, &te) && te.Timeout() {
		return true
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	return isDialOffline(err)
}

func hubErrCode(err error) (int, bool) {
	var ae adc.Error
	if errors.As(err, &ae) {
		if code := int(ae.Sev)*100 + ae.Code; code != 0 {
			return code, true
		}
		return 0, false
	}
	var aep *adc.Error
	if errors.As(err, &aep) && aep != nil {
		if code := int(aep.Sev)*100 + aep.Code; code != 0 {
			return code, true
		}
	}
	return 0, false
}

func (r pingResult) xmlStatus() string {
	switch r.class {
	case classOnline:
		return "Online"
	case classOffline:
		return "Offline"
	default:
		return "Error"
	}
}

func (r pingResult) jsonStatus() string {
	switch r.class {
	case classOnline:
		return ""
	case classOffline:
		return "offline"
	default:
		return "error"
	}
}

func exitCodeFor(hasHubErr, hasHardErr bool) int {
	if hasHardErr {
		return 1
	}
	if hasHubErr {
		return 2
	}
	return 0
}
