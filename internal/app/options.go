package app

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type Options struct {
	MaxSize     int    `json:"maxSize"`
	MaxFPS      int    `json:"maxFps"`
	BitRate     int    `json:"bitRate"`
	Codec       string `json:"codec"`
	InputMode   string `json:"inputMode"`
	Control     bool   `json:"control"`
	Audio       bool   `json:"audio"`
	ScreenOff   bool   `json:"screenOff"`
	StayAwake   bool   `json:"stayAwake"`
	AlwaysOnTop bool   `json:"alwaysOnTop"`
	Fullscreen  bool   `json:"fullscreen"`
}

func DefaultOptions() Options {
	return Options{MaxSize: 1024, MaxFPS: 30, BitRate: 4, Codec: "h264", InputMode: "sdk", Control: true, Audio: true}
}

func (o Options) Validate() error {
	switch o.InputMode {
	case "", "sdk", "uhid":
	default:
		return errors.New("Choose Standard (SDK) or Physical keyboard and mouse (UHID) for input mode.")
	}
	if !o.Control && (o.ScreenOff || o.StayAwake) {
		return errors.New("Screen-off and stay-awake require Control from PC.")
	}
	if o.MaxSize != 0 && (o.MaxSize < 256 || o.MaxSize > 8192) {
		return errors.New("The resolution limit must be 0 (native) or between 256 and 8192 px.")
	}
	if o.MaxFPS < 1 || o.MaxFPS > 240 {
		return errors.New("FPS must be between 1 and 240.")
	}
	if o.BitRate < 1 || o.BitRate > 100 {
		return errors.New("Bitrate must be between 1 and 100 Mbps.")
	}
	switch o.Codec {
	case "h264", "h265", "av1":
	default:
		return errors.New("Unknown codec.")
	}
	return nil
}

func (o Options) Args(serial string) ([]string, error) {
	if err := o.Validate(); err != nil {
		return nil, err
	}
	if serial == "" || len(serial) > 512 || strings.HasPrefix(serial, "-") || strings.ContainsFunc(serial, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) {
		return nil, errors.New("Select an available device.")
	}
	args := []string{"--serial=" + serial, "--max-size=" + strconv.Itoa(o.MaxSize), "--max-fps=" + strconv.Itoa(o.MaxFPS), fmt.Sprintf("--video-bit-rate=%dM", o.BitRate), "--video-codec=" + o.Codec, "--window-title=scrcpy GUI"}
	if o.Control && o.InputMode == "uhid" {
		args = append(args, "--keyboard=uhid", "--mouse=uhid")
	}
	for _, flag := range []struct {
		enabled bool
		name    string
	}{
		{!o.Control, "--no-control"}, {!o.Audio, "--no-audio"}, {o.ScreenOff, "--turn-screen-off"}, {o.StayAwake, "--stay-awake"}, {o.AlwaysOnTop, "--always-on-top"}, {o.Fullscreen, "--fullscreen"},
	} {
		if flag.enabled {
			args = append(args, flag.name)
		}
	}
	return args, nil
}
