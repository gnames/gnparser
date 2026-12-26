package gnparser_test

import (
	"testing"

	"github.com/gnames/gnlib/ent/nomcode"
	"github.com/gnames/gnparser"
	"github.com/gnames/gnparser/ent/parsed"
	"github.com/stretchr/testify/require"
)

func TestIncertaeSedisSubgenus(t *testing.T) {
	cases := []struct {
		input, plain string
	}{
		{"Abacetus (Incertae sedis) artus Andrewes, 1942", "Abacetus artus Andrewes, 1942"},
		{"Aus (incertae sedis) bus", "Aus bus"},
		{"Aus (Incertae Sedis) bus cus", "Aus bus cus"},
		{"Aus (INCERTAE SEDIS) bus (Alpha, 1900)", "Aus bus (Alpha, 1900)"},
		{"Aus ( Incertae   sedis ) bus", "Aus bus"},
		{"Aus(Incertae sedis) bus", "Aus bus"},
		{"Aus (Incertae sedis) bus Müller, 1900", "Aus bus Müller, 1900"},
	}
	for _, code := range []nomcode.Code{nomcode.Unknown, nomcode.Zoological} {
		gnp := gnparser.New(gnparser.NewConfig(
			gnparser.OptWithDetails(true), gnparser.OptCode(code),
		))
		for _, tc := range cases {
			t.Run(tc.input, func(t *testing.T) {
				plain := gnp.ParseName(tc.plain)
				require.True(t, plain.Parsed)
				got := gnp.ParseName(tc.input)
				require.True(t, got.Parsed)
				require.Equal(t, tc.input, got.Verbatim)
				require.Equal(t, plain.Canonical, got.Canonical)
				require.Equal(t, plain.Normalized, got.Normalized)
				require.Equal(t, plain.Cardinality, got.Cardinality)
				require.Equal(t, plain.Details, got.Details)
				require.Equal(t, plain.Authorship, got.Authorship)
				require.Equal(t, "", got.Tail)
				require.Equal(t, 2, got.ParseQuality)
				require.Len(t, got.QualityWarnings, 1)
				require.Equal(t, "Ignored incertae sedis subgenus annotation", got.QualityWarnings[0].Warning.String())
				require.Equal(t, 2, got.QualityWarnings[0].Quality)
				require.Len(t, got.Words, len(plain.Words))
				for i, w := range got.Words {
					require.NotEqual(t, parsed.SubgenusType, w.Type)
					require.Equal(t, plain.Words[i].Type, w.Type)
					require.Equal(t, plain.Words[i].Verbatim, w.Verbatim)
					require.Equal(t, w.Verbatim, string([]rune(tc.input)[w.Start:w.End]))
				}
				require.Equal(t, plain, gnp.ParseName(tc.plain))
			})
		}
	}
}

func TestIncertaeSedisOutsideSubgenus(t *testing.T) {
	gnp := gnparser.New(gnparser.NewConfig(gnparser.OptWithDetails(true)))
	for _, input := range []string{
		"Incertae sedis",
		"Aus incertae sedis",
		"Aus (Incertae sedis)",
		"Aus bus (Incertae sedis)",
		"Aus (Incertae sedis) Unknown",
		"Aus (Incertae sedis) sp.",
		"Aus (Incertae sedis) bus incertae sedis",
	} {
		t.Run(input, func(t *testing.T) {
			got := gnp.ParseName(input)
			require.False(t, got.Parsed)
			require.Equal(t, 0, got.ParseQuality)
			require.Equal(t, input, got.Verbatim)
		})
	}
	for _, input := range []string{
		"Aus (Bus) cus",
		"Aus (bus) cus",
		"Aus bus (Alpha, 1900)",
	} {
		t.Run(input, func(t *testing.T) {
			got := gnp.ParseName(input)
			require.True(t, got.Parsed)
			for _, warning := range got.QualityWarnings {
				require.NotEqual(t, parsed.IncertaeSedisSubgenusWarn, warning.Warning)
			}
		})
	}
	got := gnp.ParseName("Aus (Bus) cus")
	require.Equal(t, "Bus", got.Details.(parsed.DetailsSpecies).Species.Subgenus)
	got = gnp.ParseName("Aus (bus) cus")
	require.Equal(t, "bus", got.Details.(parsed.DetailsSpecies).Species.SpeciesGroup)
}

func TestIncertaeSedisQualityComposition(t *testing.T) {
	gnp := gnparser.New(gnparser.NewConfig())
	got := gnp.ParseName("Aus (Incertae sedis) bus ; note")
	require.True(t, got.Parsed)
	require.Equal(t, "Aus bus", got.Canonical.Simple)
	require.Equal(t, 4, got.ParseQuality)
	require.Contains(t, got.QualityWarnings, parsed.IncertaeSedisSubgenusWarn.NewQualityWarning())
	require.Contains(t, got.QualityWarnings, parsed.TailWarn.NewQualityWarning())
}
