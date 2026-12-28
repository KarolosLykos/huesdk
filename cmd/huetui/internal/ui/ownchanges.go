package ui

import (
	"math"
	"slices"
	"sync"
	"time"

	"github.com/karoloslykos/huesdk"
)

// ownChangeWindow is how long after sending a change its echo is still
// expected on the eventstream.
const ownChangeWindow = 3 * time.Second

// ownChange is a change huetui sent to the bridge: to a light, to a
// room's or zone's grouped_light, or (with no update) a recalled scene.
type ownChange struct {
	client *huesdk.Client
	at     time.Time
	target huesdk.ResourceRef
	update huesdk.LightUpdate
}

// ownChangeLog remembers what huetui changed recently. The eventstream
// reports every change, huetui's own included, without saying who made
// it, so this is how the activity log avoids listing the user's own
// changes a second time as external ones. Commands record a change
// before sending it, from their own goroutines: the echo can arrive
// before the response does.
type ownChangeLog struct {
	mu      sync.Mutex
	changes []ownChange
}

var ownChanges ownChangeLog

func (o *ownChangeLog) record(client *huesdk.Client, rtype, id string, update huesdk.LightUpdate) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.changes = append(o.dropExpired(), ownChange{
		client: client,
		at:     time.Now(),
		target: huesdk.ResourceRef{RID: id, RType: rtype},
		update: update,
	})
}

func (o *ownChangeLog) dropExpired() []ownChange {
	return slices.DeleteFunc(o.changes, func(c ownChange) bool { return time.Since(c.at) > ownChangeWindow })
}

// strip returns delta without the fields that are echoes of a recent
// change made through client, leaving what somebody else changed.
func (o *ownChangeLog) strip(client *huesdk.Client, snap snapshot, lightID string, delta huesdk.LightEvent) huesdk.LightEvent {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.changes = o.dropExpired()
	for _, c := range o.changes {
		if c.client != client {
			continue
		}
		want, ok := c.updateFor(snap, lightID)
		if !ok {
			continue
		}
		if want.On != nil && delta.On != nil && want.On.On == delta.On.On {
			delta.On = nil
		}
		// The bridge rounds brightness to what the light can do.
		if want.Dimming != nil && delta.Dimming != nil && math.Abs(want.Dimming.Brightness-delta.Dimming.Brightness) <= 1 {
			delta.Dimming = nil
		}
		// Setting either of color and color temperature changes both, and
		// the bridge moves a color the light can't show to one it can, so
		// these match whatever the values are.
		if want.Color != nil || want.ColorTemperature != nil {
			delta.Color, delta.ColorTemperature = nil, nil
		}
	}
	return delta
}

// updateFor returns what the change does to one light, and false if it
// doesn't touch that light.
func (c ownChange) updateFor(snap snapshot, lightID string) (huesdk.LightUpdate, bool) {
	switch c.target.RType {
	case "light":
		return c.update, c.target.RID == lightID
	case "grouped_light":
		return c.update, groupedLightCovers(snap, c.target.RID, lightID)
	case "scene":
		for _, s := range snap.scenes {
			if s.ID != c.target.RID {
				continue
			}
			for _, a := range s.Actions {
				if a.Target.RID == lightID {
					return huesdk.LightUpdate{
						On: a.Action.On, Dimming: a.Action.Dimming,
						Color: a.Action.Color, ColorTemperature: a.Action.ColorTemperature,
					}, true
				}
			}
		}
	}
	return huesdk.LightUpdate{}, false
}

// groupedLightCovers reports whether a room's or zone's grouped_light
// controls a light.
func groupedLightCovers(snap snapshot, groupedLightID, lightID string) bool {
	var owner string
	for _, l := range snap.lights {
		if l.ID == lightID {
			owner = l.Owner.RID
		}
	}
	covers := func(services, children []huesdk.ResourceRef) bool {
		return slices.ContainsFunc(services, func(r huesdk.ResourceRef) bool { return r.RID == groupedLightID }) &&
			slices.ContainsFunc(children, func(r huesdk.ResourceRef) bool {
				return r.RID == lightID || (owner != "" && r.RID == owner)
			})
	}
	for _, r := range snap.rooms {
		if covers(r.Services, r.Children) {
			return true
		}
	}
	for _, z := range snap.zones {
		if covers(z.Services, z.Children) {
			return true
		}
	}
	return false
}
