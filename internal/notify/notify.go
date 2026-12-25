package notify

import (
	"fmt"
	"os/exec"
)

// Send dispatches a desktop notification via notify-send when available.
func Send(title, body string) error {
	return SendUrgent(title, body, false)
}

// SendUrgent dispatches a desktop notification and optionally plays an alert sound.
func SendUrgent(title, body string, withSound bool) error {
	var notifyErr error
	if bin, err := exec.LookPath("notify-send"); err == nil {
		args := []string{"--app-name=torem"}
		if withSound {
			args = append(args, "--urgency=critical")
		}
		args = append(args, title, body)
		notifyErr = exec.Command(bin, args...).Run()
	} else {
		notifyErr = fmt.Errorf("notify-send not found: %w", err)
	}

	if withSound {
		playSound()
	}
	return notifyErr
}

func playSound() {
	// Try common Linux sound players with standard freedesktop alarm sound
	candidates := [][]string{
		{"paplay", "/usr/share/sounds/freedesktop/stereo/alarm-clock-elapsed.oga"},
		{"paplay", "/usr/share/sounds/freedesktop/stereo/complete.oga"},
		{"pw-play", "/usr/share/sounds/freedesktop/stereo/alarm-clock-elapsed.oga"},
		{"aplay", "/usr/share/sounds/alsa/Front_Center.wav"},
	}
	for _, c := range candidates {
		if bin, err := exec.LookPath(c[0]); err == nil {
			_ = exec.Command(bin, c[1:]...).Start()
			return
		}
	}
	// Fallback terminal bell
	fmt.Print("\a")
}
