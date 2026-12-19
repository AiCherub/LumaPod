// SPDX-License-Identifier: GPL-3.0-only
package main

import "log"

type propOverride struct {
	key      string
	desired  string
	previous string
	applied  bool
}

// nuplayerLoopbackOverrides disables hardware tunneled playback (HW_AV_SYNC)
// and compressed audio offload while r_submix AudioPolicy loopback is active.
//
// MediaTek's NuPlayer otherwise routes HW_AV_SYNC tracks onto r_submix, which
// neither strips the 16-byte binary AvSyncHeader (producing loud static noise
// on HomePod) nor exposes a hardware audio clock (stalling tunneled video).
func nuplayerLoopbackOverrides() []propOverride {
	return []propOverride{
		{key: "media.nuplayer.tunneling", desired: "false"},
		{key: "media.nuplayer.offload.disable", desired: "true"},
	}
}

type propOps struct {
	get func(key string) (string, error)
	set func(key, value string) error
}

func applyLoopbackPropOverrides(ops propOps) func() {
	overrides := nuplayerLoopbackOverrides()
	for i := range overrides {
		prev, err := ops.get(overrides[i].key)
		if err != nil {
			log.Printf("prop get %s: %v", overrides[i].key, err)
			continue
		}
		overrides[i].previous = prev
		if prev == overrides[i].desired {
			continue
		}
		if err := ops.set(overrides[i].key, overrides[i].desired); err != nil {
			log.Printf("prop set %s=%s: %v", overrides[i].key, overrides[i].desired, err)
			continue
		}
		overrides[i].applied = true
		log.Printf("set %s=%s (was %q)", overrides[i].key, overrides[i].desired, prev)
	}
	return func() {
		for i := len(overrides) - 1; i >= 0; i-- {
			if !overrides[i].applied {
				continue
			}
			if err := ops.set(overrides[i].key, overrides[i].previous); err != nil {
				log.Printf("prop restore %s=%q: %v", overrides[i].key, overrides[i].previous, err)
			} else {
				log.Printf("restored %s=%q", overrides[i].key, overrides[i].previous)
			}
		}
	}
}
