package receivers

import (
	"net/netip"
	"sort"
	"strings"

	"lumapod/core/engine/airplay/device"
)

// Target is one row the engine manages: the wire description the sender
// needs plus the registry configuration attached to it. Invalid marks a combo
// whose member now belongs to an official stereo pair: the official pair wins,
// so the combo cannot be connected or auto-connected. Seen reports a live
// advertisement this session — a discovered receiver, a manual row the engine
// has also seen, or a combo whose members are all seen. A manual address is
// Online by definition because it is attemptable without mDNS, so Seen, not
// Online, is what an online dot may claim.
type Target struct {
	Device  device.Device
	Entry   Entry
	Invalid bool
	Seen    bool
	// ClaimedID is the discovered advertisement's ID (MAC or stereo group key)
	// folded into a manual row, when matched this session.
	ClaimedID string
	// SuccessorKey and SuccessorName name the official stereo pair that took
	// the combo's members, when exactly one pair covers all of them. Empty
	// when the members are scattered or unknown. The pair is the row to play
	// through, so the mark can name it and the launch can hand over to it.
	SuccessorKey  string
	SuccessorName string
}

// DisplayName is the row's user-facing label: a manual row keeps any explicit
// user-entered name, otherwise adopts the live discovered name before falling
// back to the entry's cached name or host.
func (t Target) DisplayName() string {
	if t.Entry.IsManual() && strings.TrimSpace(t.Entry.Name) != "" {
		return strings.TrimSpace(t.Entry.Name)
	}
	if strings.TrimSpace(t.Device.Name) != "" {
		return t.Device.Name
	}
	return t.Entry.DisplayName()
}

// Merge joins the registry with discovery's current view. It returns every
// receiver the user can see or manage, sorted by display name then key:
//
//   - a remembered entry whose device is online takes the live advertisement;
//   - a remembered entry whose device is gone stays as an offline row, so its
//     settings and auto-connect flag survive a receiver that is powered off;
//   - a manual entry renders from its stored endpoint, always attemptable,
//     with the live advertisement's model and features when the same key is
//     seen (a manual row that was learned by the engine takes the
//     advertisement's identity fields);
//   - a first sighting is returned with a zero entry; the engine persists it;
//   - a combo renders as one synthesized stereo-group row built from its two
//     members' own merged rows.
//
// hasPassword reports whether a stored password exists for a key; it may be
// nil. Manual keys ("m:<uuid>") never collide with discovery keys (MACs),
// so one physical receiver shows as two rows only before the engine learns
// its manual row's deviceid. The member rows a combo replaces stay in the
// output: DropLinked removes them at the projection point, so lookups by a
// member key keep working while its combo exists.
func Merge(reg Registry, discovered []device.Device, hasPassword func(key string) bool) []Target {
	live := make(map[string]device.Device, len(discovered))
	for _, d := range discovered {
		live[d.ID] = d
	}
	// A speaker inside an official stereo pair advertises as the pair, not as
	// a standalone receiver. Grouping reads from this session's advertisements
	// only: the registry caches endpoints and preferences, it never asserts a
	// relationship, so a remembered pair whose members advertise standalone is
	// stale memory and neither invalidates a combo nor hides the members.
	official := make(map[string]device.Device)
	for _, d := range discovered {
		if !d.IsStereoGroup() {
			continue
		}
		for _, m := range d.Members {
			official[m.ID] = d
		}
	}
	out := make([]Target, 0, len(reg.Entries)+len(live))
	rows := make(map[string]Target, len(reg.Entries))
	// Process manual entries first so a manual row always claims any matching
	// live advertisement by key or endpoint even if a remembered discovered
	// entry for the same physical speaker appears earlier in reg.Entries.
	for _, e := range reg.Entries {
		if !e.IsManual() {
			continue
		}
		d := manualDevice(e, hasPassword != nil && hasPassword(e.Key))
		present := false
		claimedID := ""
		if adv, ok := claimLive(e, discovered, live); ok {
			d = claimedDevice(e, d, adv)
			delete(live, adv.ID)
			present = adv.Online
			claimedID = adv.ID
		}
		if d.Local {
			e = localEntry(e)
		}
		t := Target{Device: d, Entry: e, Seen: present, ClaimedID: claimedID}
		rows[e.Key] = t
		out = append(out, t)
	}
	for _, e := range reg.Entries {
		if e.IsManual() || e.IsCombo() {
			continue
		}
		var t Target
		if d, ok := live[e.Key]; ok {
			delete(live, d.ID)
			d = pinnedDevice(e, d)
			if d.Local {
				e = localEntry(e)
			}
			t = Target{Device: d, Entry: e, Seen: true}
		} else {
			t = Target{Device: offlineDevice(e, hasPassword), Entry: e}
		}
		rows[e.Key] = t
		out = append(out, t)
	}
	for _, e := range reg.Entries {
		if !e.IsCombo() {
			continue
		}
		out = append(out, ComboTarget(e, rows, official))
	}
	for id, d := range live {
		// A first sighting. The engine persists it as a remembered entry;
		// the zero entry here keeps the pure function side-effect free.
		entry := Entry{Key: id, Kind: KindDiscovered}
		if d.Local {
			entry = localEntry(entry)
		}
		out = append(out, Target{Device: d, Entry: entry, Seen: true})
	}
	sort.Slice(out, func(i, j int) bool {
		an, bn := out[i].DisplayName(), out[j].DisplayName()
		if an != bn {
			return an < bn
		}
		return out[i].Entry.Key < out[j].Entry.Key
	})
	return out
}

// ComboTarget synthesizes a combo's merged row: one stereo-group device over
// the two members' own rows, in the entry's member order (left, then right).
// A member that belongs to an official stereo pair invalidates the combo: the
// official pair wins, so the row is marked instead of being used. A member
// whose entry is gone renders from its cached name as an offline row, so the
// combo stays visible and unlinkable instead of vanishing.
func ComboTarget(e Entry, rows map[string]Target, official map[string]device.Device) Target {
	invalid := false
	seen := len(e.Members) > 0
	members := make([]device.Device, 0, len(e.Members))
	// successors remembers the official pair behind each member. A combo
	// hands over only when one pair covers every member: two members joining
	// different pairs leave no single row to play through.
	var successor device.Device
	successorOK := true
	for _, m := range e.Members {
		if g, ok := official[m.ID]; ok {
			invalid = true
			if successorOK {
				if successor.ID == "" {
					successor = g
				} else if g.ID != successor.ID {
					successorOK = false
				}
			}
		} else {
			successorOK = false
		}
		row, ok := rows[m.ID]
		if !ok {
			seen = false
			members = append(members, device.Device{ID: m.ID, Name: m.Name})
			continue
		}
		if !row.Seen {
			seen = false
		}
		members = append(members, row.Device)
	}
	t := Target{Device: ComboDevice(e, members), Entry: e, Invalid: invalid, Seen: seen}
	if successorOK && successor.ID != "" {
		t.SuccessorKey, t.SuccessorName = successor.ID, successor.Name
	}
	return t
}

// ComboDevice builds the wire description of a stereo combo: one synthesized
// stereo-group device over its two members. StereoID carries the combo key
// so IsStereoGroup gates the pair plumbing; the pair's own protocol fields
// (group UUID, timing peers) stay empty because a combo's members are
// independent receivers, not a native pair.
func ComboDevice(e Entry, members []device.Device) device.Device {
	online := len(members) > 0
	model := ""
	for _, m := range members {
		if !m.Online {
			online = false
		}
		if model == "" {
			model = m.Model
		}
	}
	d := device.Device{
		ID:       e.Key,
		Name:     e.DisplayName(),
		Model:    model,
		Family:   device.FamilyFor(model, ""),
		AirPlay2: true,
		StereoID: e.Key,
		Members:  members,
		Online:   online,
	}
	if len(members) > 0 {
		d.Host, d.Port = members[0].Host, members[0].Port
	}
	return d
}

// localEntry is the row a receiver on this host gets: the hidden group and
// no auto-connect. The sender cannot target its own host, so the row exists
// only to show that the receiver was seen and is not usable.
func localEntry(e Entry) Entry {
	e.Hidden = true
	e.AutoConnect = false
	return e
}

// manualDevice builds the wire description of a typed-in receiver. The
// address is attemptable without mDNS, so the row is Online by definition;
// a failed dial surfaces as a session error.
func manualDevice(e Entry, hasPassword bool) device.Device {
	name := e.DisplayName()
	model := e.Model
	if model == "" {
		model = manualModel(e.Type)
	}
	var features device.Features
	if e.Model != "" && (e.Features != 0 || e.FeaturesUnknown) {
		features = device.FeaturesFrom(e.Features, e.FeaturesUnknown)
	}
	return device.Device{
		ID:        e.Key,
		Name:      name,
		Host:      e.Host,
		Port:      e.Port,
		Model:     model,
		OSVersion: e.OSVersion,
		Features:  features,
		SF:        e.SF,
		Auth:      ManualAuth(e.Type, hasPassword),
		Family:    device.FamilyFor(model, ""),
		AirPlay2:  e.Type == TypeAirPlay2 || e.AirPlay2,
		Online:    true,
	}
}

// claimedDevice folds a live advertisement into a manual row: the manual
// identity stays, an explicit user-entered name wins (otherwise the discovered
// name is adopted automatically), and everything the sender needs comes from
// the advertisement. It learns nothing on its own; the engine decides what to
// persist from the pair.
func claimedDevice(e Entry, manual, seen device.Device) device.Device {
	d := seen
	d.ID = manual.ID
	if custom := strings.TrimSpace(e.Name); custom != "" {
		d.Name = custom
	} else if strings.TrimSpace(seen.Name) != "" {
		d.Name = seen.Name
	} else {
		d.Name = manual.Name
	}
	if d.Host == "" {
		d.Host = manual.Host
	}
	if d.Port == 0 {
		d.Port = manual.Port
	}
	d.Online = true
	return d
}

// MatchManual reports whether a live advertisement corresponds to a manual
// entry (by exact key, same IP/host, stereo member host, or learned device ID
// for a hostname-based manual entry).
func MatchManual(e Entry, d device.Device) bool {
	if !e.IsManual() {
		return false
	}
	if d.ID != "" && d.ID == e.Key {
		return true
	}
	if SameHost(e.Host, d.Host) {
		return true
	}
	if d.IsStereoGroup() {
		for _, m := range d.Members {
			if SameHost(e.Host, m.Host) {
				return true
			}
		}
	}
	if e.DeviceID != "" && d.ID == e.DeviceID && !isIPHost(e.Host) {
		return true
	}
	return false
}

// claimLive picks the best unclaimed live advertisement for a manual entry,
// iterating discovered in slice order for deterministic tie-breaking.
func claimLive(e Entry, discovered []device.Device, live map[string]device.Device) (device.Device, bool) {
	if adv, ok := live[e.Key]; ok {
		return adv, true
	}
	pick := func(onlineOnly bool, match func(device.Device) bool) (device.Device, bool) {
		for _, d := range discovered {
			adv, ok := live[d.ID]
			if !ok {
				continue
			}
			if onlineOnly && !adv.Online {
				continue
			}
			if match(adv) {
				return adv, true
			}
		}
		return device.Device{}, false
	}
	for _, onlineOnly := range []bool{true, false} {
		// 1. Exact host + port.
		if adv, ok := pick(onlineOnly, func(d device.Device) bool {
			return SameHost(e.Host, d.Host) && e.Port != 0 && d.Port == e.Port
		}); ok {
			return adv, true
		}
		// 2. Same host (any port, e.g. RAOP 5000 before AirPlay 7000 arrives).
		if adv, ok := pick(onlineOnly, func(d device.Device) bool {
			return SameHost(e.Host, d.Host)
		}); ok {
			return adv, true
		}
		// 3. Stereo pair member host (leader or follower IP).
		if adv, ok := pick(onlineOnly, func(d device.Device) bool {
			if !d.IsStereoGroup() {
				return false
			}
			for _, m := range d.Members {
				if SameHost(e.Host, m.Host) {
					return true
				}
			}
			return false
		}); ok {
			return adv, true
		}
		// 4. Learned device ID for a hostname-based manual entry.
		if e.DeviceID != "" && !isIPHost(e.Host) {
			if adv, ok := live[e.DeviceID]; ok && (!onlineOnly || adv.Online) {
				return adv, true
			}
		}
	}
	return device.Device{}, false
}

// SameHost reports whether two host strings refer to the same normalized host
// or IP address (including IPv4-mapped IPv6 literals).
func SameHost(a, b string) bool {
	na, nb := NormalizeHost(a), NormalizeHost(b)
	if na == "" || nb == "" {
		return false
	}
	if na == nb {
		return true
	}
	ia, errA := netip.ParseAddr(na)
	ib, errB := netip.ParseAddr(nb)
	return errA == nil && errB == nil && ia.Unmap() == ib.Unmap()
}

func isIPHost(host string) bool {
	_, err := netip.ParseAddr(NormalizeHost(host))
	return err == nil
}

// pinnedDevice keeps a paired receiver at the endpoint it was paired with.
// The rest of the advertisement still updates: name, model, feature bits.
func pinnedDevice(e Entry, d device.Device) device.Device {
	if e.PairedHost == "" || e.PairedPort == 0 {
		return d
	}
	d.Host, d.Port = e.PairedHost, e.PairedPort
	return d
}

// offlineDevice keeps a remembered receiver manageable while it is gone. The
// cached endpoint, auth path, and feature bits travel with it: a connect that
// lands on this row must not fall back to AP1 or NTP, and the row still shows
// the address the next launch probes.
func offlineDevice(e Entry, hasPassword func(string) bool) device.Device {
	// The registry projection and the cold-start connect must describe the
	// same receiver: an offline pair keeps its cached members and their
	// software versions, or the ambient-light capability gate fails closed
	// while the session itself already has both members.
	if d, ok := CachedDevice(e, hasPassword != nil && hasPassword(e.Key)); ok {
		d.Online = false
		return d
	}
	model := e.Model
	if model == "" {
		model = manualModel(TypeAirPlay2)
	}
	host, port := e.Endpoint()
	return device.Device{
		ID:       e.Key,
		Name:     e.DisplayName(),
		Host:     host,
		Port:     port,
		Model:    model,
		Features: device.FeaturesFrom(e.Features, e.FeaturesUnknown),
		SF:       e.SF,
		AirPlay2: e.AirPlay2,
		Auth:     e.Auth,
		Family:   device.FamilyFor(model, ""),
		Online:   false,
	}
}

func manualModel(t Type) string {
	switch t {
	case TypeAirPortExpress:
		return "AirPort Express"
	case TypeAirPlay1:
		return "AirPlay 1"
	default:
		return "AirPlay 2"
	}
}

// Manageable is the list both surfaces show: manual entries and combos
// always (both are user-created configuration), online receivers, and every
// active target even when it just went offline so its controls stay
// reachable. A remembered receiver that is offline has nothing to configure
// or connect to; its entry stays in the registry and returns to the list
// when the device is seen again.
func Manageable(targets []Target, active map[string]bool) []Target {
	var activeHosts []string
	for _, t := range targets {
		if !active[t.Entry.Key] || t.Entry.IsManual() {
			continue
		}
		if h := NormalizeHost(t.Device.Host); h != "" {
			activeHosts = append(activeHosts, h)
		}
		for _, m := range t.Device.Members {
			if h := NormalizeHost(m.Host); h != "" {
				activeHosts = append(activeHosts, h)
			}
		}
	}
	coversManual := func(t Target) bool {
		for _, ah := range activeHosts {
			if SameHost(t.Entry.Host, ah) || SameHost(t.Device.Host, ah) {
				return true
			}
		}
		return false
	}
	out := targets[:0]
	for _, t := range targets {
		if t.Entry.IsManual() && !active[t.Entry.Key] && len(activeHosts) > 0 && coversManual(t) {
			continue
		}
		if t.Entry.IsManual() || t.Entry.IsCombo() || t.Device.Online || active[t.Entry.Key] {
			out = append(out, t)
		}
	}
	return out
}

// DropLinked removes the member rows a combo replaces. While the combo
// exists its members play through the combo row; their own rows return when
// the combo is unlinked. An invalid combo plays nothing, so it releases its
// members: a member that is online on its own becomes a row again, while the
// one the official pair took stays behind the pair's row. The engine keeps
// the unfiltered merge for lookups by member key, so this runs at the
// projection point, not inside Merge.
func DropLinked(targets []Target) []Target {
	linked := make(map[string]bool)
	for _, t := range targets {
		if t.Entry.IsCombo() && !t.Invalid {
			for _, m := range t.Entry.Members {
				linked[m.ID] = true
			}
		}
	}
	if len(linked) == 0 {
		return targets
	}
	out := targets[:0]
	for _, t := range targets {
		if !linked[t.Entry.Key] {
			out = append(out, t)
		}
	}
	return out
}

// Visible is the flyout list: every target the user can connect to, minus
// the hidden and the unavailable. An invalid combo stays out; the official
// pair that took its members is the row to play through. An active target
// always stays, even hidden or invalid, so a session that started before the
// pair appeared keeps its row, volume, and disconnect.
func Visible(targets []Target, active map[string]bool) []device.Device {
	out := make([]device.Device, 0, len(targets))
	for _, t := range targets {
		if !active[t.Entry.Key] && (t.Entry.Hidden || t.Invalid) {
			continue
		}
		out = append(out, t.Device)
	}
	return out
}

// AutoTargets lists the flagged launch set in registry order: every entry
// carrying the auto-connect flag, minus any receiver linked into a combo. A
// linked member's row is hidden, and the combo carries the launch intent, so
// a stale member flag never launches that receiver on its own.
func AutoTargets(reg Registry) []string {
	linked := make(map[string]bool)
	for _, e := range reg.Entries {
		if !e.IsCombo() {
			continue
		}
		for _, m := range e.Members {
			linked[m.ID] = true
		}
	}
	var keys []string
	for _, e := range reg.Entries {
		if e.AutoConnect && !linked[e.Key] {
			keys = append(keys, e.Key)
		}
	}
	return keys
}

// NormalizeHost lowercases and trims a manual host so "LivingRoom.local "
// and "livingroom.local" are one address.
func NormalizeHost(host string) string {
	return strings.ToLower(strings.TrimSpace(host))
}
