package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestSeedTokenName(t *testing.T) {
	s := types.StringValue
	cases := []struct {
		name                       string
		planToken, stateToken      types.String
		planName, configName, want types.String
	}{
		{"unchanged token keeps plan name", s("tok-a"), s("tok-a"), s("rotated-1"), s("seed-a"), s("rotated-1")},
		{"unchanged token, unknown plan name", s("tok-a"), s("tok-a"), types.StringUnknown(), types.StringNull(), types.StringUnknown()},
		{"reseed takes config name", s("tok-b"), s("tok-a"), s("rotated-1"), s("seed-b"), s("seed-b")},
		{"reseed without config name sends none", s("tok-b"), s("tok-a"), s("rotated-1"), types.StringNull(), types.StringNull()},
	}
	for _, c := range cases {
		got := seedTokenName(c.planToken, c.stateToken, c.planName, c.configName)
		if !got.Equal(c.want) {
			t.Errorf("%s: seedTokenName = %s, want %s", c.name, got, c.want)
		}
	}
}
