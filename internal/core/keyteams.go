package core

import (
	"crypto/ed25519"
	"slices"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/store"
	"github.com/golbinski/kalka/internal/teamlog"
)

// KeyTeam is a team that knows a person by a key.
type KeyTeam struct {
	Name string `json:"name"`
	// Owners are the other owners: they can remove the person and invite
	// them again. Without one nobody can.
	Owners []string `json:"owners"`
	key    string
}

// KeyTeams are the teams in folder that email is a member of.
func KeyTeams(folder, email string) []KeyTeam {
	out := []KeyTeam{}
	st, err := store.OpenAway(folder)
	if err != nil {
		return out
	}
	d := &Node{Store: st}
	for _, t := range d.teamDirs() {
		roster, _, _, _, err := d.load(t)
		if err != nil {
			continue
		}
		if me, ok := memberOf(roster, email); ok {
			k := KeyTeam{Name: t.Name, Owners: []string{}, key: me.PubKey}
			for _, o := range roster.Owners {
				if !bp.SameEmail(o, email) {
					k.Owners = append(k.Owners, o)
				}
			}
			out = append(out, k)
		}
	}
	return out
}

// OtherKey names the teams in folder that know email by another key than
// pub.
func OtherKey(folder, email string, pub ed25519.PublicKey) []string {
	var out []string
	own := teamlog.EncodeKey(pub)
	for _, t := range KeyTeams(folder, email) {
		if t.key != own && !slices.Contains(out, t.Name) {
			out = append(out, t.Name)
		}
	}
	return out
}
