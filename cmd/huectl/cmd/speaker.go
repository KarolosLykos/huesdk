package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var speakerCmd = &cobra.Command{
	Use:   "speaker",
	Short: "Manage speakers (alarm, chime, alert, mute)",
}

func init() {
	rootCmd.AddCommand(speakerCmd)

	speakerCmd.AddCommand(resourceListCmd("list", "List speakers", []string{"ID", "OWNER"}, speakerRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Speaker, error) { return c.GetSpeakers(ctx) }))

	speakerCmd.AddCommand(resourceGetCmd("get", "Get a speaker", speakerText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Speaker, error) {
			return c.GetSpeaker(ctx, id)
		}))

	updateCmd := resourceUpdateCmd(UpdateConfig[huesdk.SpeakerUpdate]{
		Use:          "update",
		Short:        "Mute/unmute a speaker, or play an alarm/chime/alert sound",
		ResourceName: "speaker",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.SpeakerUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateSpeaker(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.Bool("mute", false, "mute the speaker")
			fs.Bool("unmute", false, "unmute the speaker")
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.SpeakerUpdate) {
			if cmd.Flags().Changed("mute") {
				body.Mute = &huesdk.SpeakerMuteUpdate{Mute: "mute"}
			} else if cmd.Flags().Changed("unmute") {
				body.Mute = &huesdk.SpeakerMuteUpdate{Mute: "unmute"}
			}
		},
	})
	updateCmd.Long = `Mute/unmute a speaker, or play an alarm/chime/alert sound.

--mute/--unmute cover the common case. Playing a sound needs a sound
name (and optionally volume/duration), which only --data/--file can
express, e.g.:

  huectl speaker update <id> --data '{"alarm": {"sound": "siren", "volume": {"level": 80}, "duration": 5000}}'`
	speakerCmd.AddCommand(updateCmd)
}

func speakerRow(s huesdk.Speaker) []string {
	return []string{s.ID, s.Owner.RID}
}

func speakerText(s huesdk.Speaker) string {
	str := fmt.Sprintf("ID:    %s\nOwner: %s (%s)", s.ID, s.Owner.RID, s.Owner.RType)
	if s.Alarm != nil && s.Alarm.Status != nil {
		str += fmt.Sprintf("\nAlarm: %s", s.Alarm.Status.Sound)
	}
	if s.Chime != nil && s.Chime.Status != nil {
		str += fmt.Sprintf("\nChime: %s", s.Chime.Status.Sound)
	}
	return str
}
