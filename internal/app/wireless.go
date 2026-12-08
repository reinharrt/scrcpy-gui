package app

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"
)

type WirelessRequest struct {
	Address string `json:"address"`
	Code    string `json:"code"`
}

func wirelessArgs(method string, request WirelessRequest) ([]string, error) {
	address := strings.TrimSpace(request.Address)
	host, port, err := net.SplitHostPort(address)
	if err != nil || net.ParseIP(host) == nil || len(address) > 256 {
		return nil, errors.New("Enter the phone's IP address and port, for example 192.168.1.10:37123. For IPv6, use [address]:port.")
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		return nil, errors.New("The port must be between 1 and 65535. Copy the address and port shown on the phone.")
	}
	switch method {
	case "wireless-pair":
		if len(request.Code) != 6 || strings.ContainsFunc(request.Code, func(r rune) bool { return r < '0' || r > '9' }) {
			return nil, errors.New("Enter the six-digit pairing code currently shown on the phone.")
		}
		return []string{"pair", address}, nil
	case "wireless-connect":
		if request.Code != "" {
			return nil, errors.New("A pairing code is only needed when pairing a new device.")
		}
		return []string{"connect", address}, nil
	case "wireless-disconnect":
		if request.Code != "" {
			return nil, errors.New("A pairing code is only needed when pairing a new device.")
		}
		return []string{"disconnect", address}, nil
	default:
		return nil, errors.New("Unknown wireless operation.")
	}
}

func (c *Controller) Wireless(ctx context.Context, method string, request WirelessRequest) (string, error) {
	args, err := wirelessArgs(method, request)
	if err != nil {
		return "", err
	}
	c.actionMu.Lock()
	defer c.actionMu.Unlock()
	if c.Snapshot().Running {
		return "", errors.New("Stop the mirroring session before changing wireless connections.")
	}
	tools, err := c.resolveTools()
	if err != nil {
		return "", err
	}
	operationCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	cmd := command(operationCtx, tools.ADB, args...)
	if method == "wireless-pair" {
		// Send the one-time code through stdin so it is absent from process arguments.
		cmd.Stdin = strings.NewReader(request.Code + "\n")
	}
	output, runErr := cmd.CombinedOutput()
	text := string(output)
	if request.Code != "" {
		text = strings.ReplaceAll(text, request.Code, "[redacted]")
	}
	success := false
	for _, line := range strings.Split(strings.ToLower(text), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "enter pairing code:"))
		switch method {
		case "wireless-pair":
			success = success || strings.HasPrefix(line, "successfully paired to ")
		case "wireless-connect":
			success = success || strings.HasPrefix(line, "connected to ") || strings.HasPrefix(line, "already connected to ")
		case "wireless-disconnect":
			success = success || strings.HasPrefix(line, "disconnected ")
		}
	}
	if operationCtx.Err() != nil {
		return "", errors.New("Wireless ADB did not finish. Check the Wi-Fi connection, current port, and phone pairing dialog, then try again.")
	}
	if runErr != nil || !success {
		if runErr != nil {
			text += " " + runErr.Error()
		}
		c.log.Add("error", "Wireless ADB "+args[0]+" failed: "+strings.TrimSpace(text))
		fallback := "Could not connect to the phone. Check the IP address and connection port on the main Wireless debugging screen. Pair first if this computer is new. See Session logs for details."
		if method == "wireless-pair" {
			fallback = "Could not pair with the phone. Keep Pair device with pairing code open, copy its current pairing address and code, and try again. See Session logs for details."
		}
		if method == "wireless-disconnect" {
			fallback = "Could not disconnect that address. Click Refresh to check the current device connection."
		}
		return "", errors.New(describeFailure(text, fallback))
	}
	messages := map[string]string{
		"wireless-pair":       "Pairing successful. Connect using the address on the main Wireless debugging screen. The connection port is different from the pairing port.",
		"wireless-connect":    "ADB connection established. Check the Device list for a ready phone before starting mirroring.",
		"wireless-disconnect": "The wireless ADB connection was disconnected.",
	}
	c.log.Add("info", messages[method])
	return messages[method], nil
}
