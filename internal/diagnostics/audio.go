package diagnostics

// LogAudioInfo logs ALSA audio configuration and status.
func (d *Diagnostics) LogAudioInfo() {
	d.logger.Info().Msg("--- Audio Info ---")

	// List ALSA playback devices
	d.runCmdLog("aplay -l", "aplay", "-l")

	// List ALSA capture devices
	d.runCmdLog("arecord -l", "arecord", "-l")

	// ALSA state for capture device (TC358743)
	d.runCmdLog("amixer -c 0 contents", "amixer", "-c", "0", "contents")

	// ALSA state for playback device (USB Gadget)
	d.runCmdLog("amixer -c 1 contents", "amixer", "-c", "1", "contents")

	// HDMI capture chip audio sample rate (via V4L2)
	// We use the same subdevice as in audio.c
	d.runShellLog("HDMI audio rate (v4l2-ctl)", "v4l2-ctl -d /dev/v4l-subdev2 -C audio_sampling_rate || true")
	d.runShellLog("HDMI audio presence (v4l2-ctl)", "v4l2-ctl -d /dev/v4l-subdev2 -C audio_present || true")
	d.runShellLog("HDMI status", "v4l2-ctl -d /dev/v4l-subdev2 --log-status || true")

	// Relevant audio dmesg entries
	d.runShellLog("dmesg audio", "dmesg | grep -iE 'audio|snd|pcm|alsa|hdmi' | tail -50 || true")

	// ALSA stats from /proc
	d.runShellLog("ls /proc/asound", "ls -R /proc/asound 2>/dev/null || echo '/proc/asound not found'")
	d.runShellLog("ALSA status", "cat /proc/asound/card*/pcm*c/sub*/status 2>/dev/null || true")
	d.runShellLog("ALSA hw_params", "cat /proc/asound/card*/pcm*c/sub*/hw_params 2>/dev/null || true")

	// Check for ALSA device files
	d.listDirLog("/dev/snd", "/dev/snd")
}
