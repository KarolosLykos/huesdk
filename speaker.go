package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// SpeakerSoundState reports a speaker's current alarm/chime sound
// playback state.
type SpeakerSoundState struct {
	SoundValues []string `json:"sound_values,omitempty"`
	Status      *struct {
		Sound       string   `json:"sound,omitempty"`
		SoundValues []string `json:"sound_values,omitempty"`
	} `json:"status,omitempty"`
}

// Speaker represents a CLIP v2 "speaker" resource: a device with
// speaker capabilities (e.g. Hue Secure).
type Speaker struct {
	ID    string             `json:"id"`
	IDV1  string             `json:"id_v1,omitempty"`
	Owner ResourceRef        `json:"owner"`
	Alarm *SpeakerSoundState `json:"alarm,omitempty"`
	Chime *SpeakerSoundState `json:"chime,omitempty"`
	Type  string             `json:"type,omitempty"`
}

// SpeakerVolume sets a sound's playback volume as a percentage (0-100).
type SpeakerVolume struct {
	Level float64 `json:"level"`
}

// SpeakerAlarmUpdate plays an alarm sound.
type SpeakerAlarmUpdate struct {
	Sound  string         `json:"sound"`
	Volume *SpeakerVolume `json:"volume,omitempty"`
	// Duration is in milliseconds.
	Duration *float64 `json:"duration,omitempty"`
}

// SpeakerSoundUpdate plays a chime or alert sound.
type SpeakerSoundUpdate struct {
	Sound  string         `json:"sound"`
	Volume *SpeakerVolume `json:"volume,omitempty"`
}

// SpeakerMuteUpdate mutes or unmutes a speaker.
type SpeakerMuteUpdate struct {
	// Mute is "mute" or "unmute".
	Mute string `json:"mute"`
}

// SpeakerUpdate specifies changes to apply to a speaker via
// UpdateSpeaker. Only non-nil fields are sent to the bridge.
type SpeakerUpdate struct {
	Alarm *SpeakerAlarmUpdate `json:"alarm,omitempty"`
	Chime *SpeakerSoundUpdate `json:"chime,omitempty"`
	Alert *SpeakerSoundUpdate `json:"alert,omitempty"`
	Mute  *SpeakerMuteUpdate  `json:"mute,omitempty"`
}

// GetSpeakers returns all speaker resources on the bridge.
func (c *Client) GetSpeakers(ctx context.Context) ([]Speaker, error) {
	env, err := doJSON[Speaker](ctx, c, http.MethodGet, "/clip/v2/resource/speaker", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetSpeaker returns the speaker with the given resource ID. It returns
// ErrNotFound if no speaker with that ID exists.
func (c *Client) GetSpeaker(ctx context.Context, id string) (*Speaker, error) {
	env, err := doJSON[Speaker](ctx, c, http.MethodGet, "/clip/v2/resource/speaker/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: speaker %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateSpeaker applies update to the speaker with the given resource
// ID.
func (c *Client) UpdateSpeaker(ctx context.Context, id string, update SpeakerUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/speaker/"+id, update)
}
