package model

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/bjarneo/cliamp/config"
	"github.com/bjarneo/cliamp/internal/playback"
	"github.com/bjarneo/cliamp/ipc"
)

func TestVolumeControlsSurviveConfigReload(t *testing.T) {
	for _, source := range []string{"keyboard", "media-control", "ipc"} {
		t.Run(source, func(t *testing.T) {
			t.Setenv("CLIAMP_CONFIG_DIR", t.TempDir())
			m := newPlaybackChange().m
			m.configSaver = config.SaveFunc{}
			m.player.SetVolume(-16.5)
			switch source {
			case "keyboard":
				m.handleKey(tea.KeyPressMsg{Code: '-', Text: "-"})
			case "media-control":
				updated, _ := m.Update(playback.SetVolumeMsg{VolumeDB: -17.5})
				m = updated.(Model)
			case "ipc":
				runV2(t, &m, "volume", ipc.Request{Value: -17.5})
			}
			if m.player.Volume() != -17.5 {
				t.Fatalf("live volume = %v", m.player.Volume())
			}
			m.tickPendingVolumeSave(400 * time.Millisecond)
			m.adjustVolume(-1)
			m.tickPendingVolumeSave(600 * time.Millisecond)
			cfg, err := config.Load()
			if err != nil || cfg.Volume != 0 {
				t.Fatalf("saved before adjustment settled: volume=%v err=%v", cfg.Volume, err)
			}
			m.tickPendingVolumeSave(400 * time.Millisecond)
			cfg, err = config.Load()
			if err != nil || cfg.Volume != -18.5 {
				t.Fatalf("reloaded volume=%v err=%v", cfg.Volume, err)
			}
		})
	}
}

func TestQuitFlushesVolumeBeforeDebounce(t *testing.T) {
	t.Setenv("CLIAMP_CONFIG_DIR", t.TempDir())
	m := newPlaybackChange().m
	m.configSaver = config.SaveFunc{}
	m.setVolume(-12.75)
	m.quit()
	cfg, err := config.Load()
	if err != nil || cfg.Volume != -12.75 {
		t.Fatalf("quit lost volume: %v err=%v", cfg.Volume, err)
	}
}

func TestPendingVolumeSaveKeepsIdlePlayerTicking(t *testing.T) {
	m := Model{player: &playbackFakeEngine{}}
	if !m.isFullyIdle() {
		t.Fatal("test player must start fully idle")
	}
	m.setVolume(-20)
	if m.isFullyIdle() {
		t.Fatal("idle player would stop ticking before saving its volume")
	}
}
