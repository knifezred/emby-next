package scanner

import (
	"fmt"
	"testing"
)

func filesFor(prefix string, suffixes ...string) []FileInput {
	out := make([]FileInput, 0, len(suffixes))
	for _, s := range suffixes {
		name := fmt.Sprintf("%s-%s.strm", prefix, s)
		out = append(out, FileInput{
			Name:    name,
			RelPath: prefix + "/" + name,
			Path:    "Z:/lib/" + prefix + "/" + name,
		})
	}
	return out
}

// TestGroupFilesPlanCases covers every row of the section 3 acceptance table.
func TestGroupFilesPlanCases(t *testing.T) {
	cases := []struct {
		name            string
		suffixes        []string
		wantVersions    int
		wantResources   int
		wantFiles       int
		wantSegmented   int
		wantAnomalies   int
		wantVersionName string // first version name
	}{
		{
			name:            "screenshot sample: ltx ltx-2 中文字幕",
			suffixes:        []string{"ltx", "ltx-2", "中文字幕"},
			wantVersions:    2,
			wantResources:   3,
			wantFiles:       3,
			wantSegmented:   0,
			wantAnomalies:   0,
			wantVersionName: "LTX",
		},
		{
			name:            "ltx ltx-2 ltx-3",
			suffixes:        []string{"ltx", "ltx-2", "ltx-3"},
			wantVersions:    1,
			wantResources:   3,
			wantFiles:       3,
			wantSegmented:   0,
			wantAnomalies:   0,
			wantVersionName: "LTX",
		},
		{
			name:            "cd out of order",
			suffixes:        []string{"ltx-CD2", "ltx-CD1"},
			wantVersions:    1,
			wantResources:   1,
			wantFiles:       2,
			wantSegmented:   1,
			wantAnomalies:   0,
			wantVersionName: "LTX",
		},
		{
			name:            "two cd groups",
			suffixes:        []string{"ltx-CD1", "ltx-CD2", "ltx-2-CD1", "ltx-2-CD2"},
			wantVersions:    1,
			wantResources:   2,
			wantFiles:       4,
			wantSegmented:   2,
			wantAnomalies:   0,
			wantVersionName: "LTX",
		},
		{
			name:            "complete plus cd group",
			suffixes:        []string{"ltx", "ltx-CD1", "ltx-CD2"},
			wantVersions:    1,
			wantResources:   2,
			wantFiles:       3,
			wantSegmented:   1,
			wantAnomalies:   0,
			wantVersionName: "LTX",
		},
		{
			name:            "missing CD2 flagged, ltx-2 independent",
			suffixes:        []string{"ltx-CD1", "ltx-CD3", "ltx-2"},
			wantVersions:    1,
			wantResources:   2,
			wantFiles:       3,
			wantSegmented:   1,
			wantAnomalies:   1,
			wantVersionName: "LTX",
		},
		{
			name:            "non numeric suffixes never segment",
			suffixes:        []string{"ltx-2", "ltx-Part2", "ltx-2nd"},
			wantVersions:    1,
			wantResources:   3,
			wantFiles:       3,
			wantSegmented:   0,
			wantAnomalies:   0,
			wantVersionName: "LTX",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := GroupFiles("IPX-967", filesFor("IPX-967", tc.suffixes...))
			if got := len(res.Versions); got != tc.wantVersions {
				t.Fatalf("versions = %d, want %d", got, tc.wantVersions)
			}
			if got := res.Files; got != tc.wantFiles {
				t.Fatalf("files = %d, want %d", got, tc.wantFiles)
			}
			resources, segmented, anomalies := 0, 0, 0
			for _, v := range res.Versions {
				for _, r := range v.Resources {
					resources++
					if r.Segmented {
						segmented++
					}
					if r.Status != "ok" {
						anomalies++
					}
				}
			}
			if resources != tc.wantResources {
				t.Errorf("resources = %d, want %d", resources, tc.wantResources)
			}
			if segmented != tc.wantSegmented {
				t.Errorf("segmented = %d, want %d", segmented, tc.wantSegmented)
			}
			if anomalies != tc.wantAnomalies {
				t.Errorf("anomalies = %d, want %d", anomalies, tc.wantAnomalies)
			}
			if res.Versions[0].Name != tc.wantVersionName {
				t.Errorf("first version = %q, want %q", res.Versions[0].Name, tc.wantVersionName)
			}
		})
	}
}

func TestGroupFilesDetails(t *testing.T) {
	t.Run("ltx has two independent resources and 中文字幕 one", func(t *testing.T) {
		res := GroupFiles("IPX-967", filesFor("IPX-967", "ltx", "ltx-2", "中文字幕"))
		ltx := res.Versions[0]
		if ltx.Name != "LTX" || len(ltx.Resources) != 2 {
			t.Fatalf("LTX version = %+v", ltx)
		}
		labels := []string{ltx.Resources[0].Label, ltx.Resources[1].Label}
		if labels[0] != "IPX-967-ltx" || labels[1] != "IPX-967-ltx-2" {
			t.Errorf("ltx labels = %v", labels)
		}
		zh := res.Versions[1]
		if zh.Name != "中文字幕" || len(zh.Resources) != 1 {
			t.Fatalf("中文字幕 version = %+v", zh)
		}
	})

	t.Run("cd order sorted by number", func(t *testing.T) {
		res := GroupFiles("IPX-967", filesFor("IPX-967", "ltx-CD2", "ltx-CD1"))
		r := res.Versions[0].Resources[0]
		if !r.Segmented || r.Status != "ok" {
			t.Fatalf("resource = %+v", r)
		}
		if len(r.Files) != 2 || r.Files[0].Segment != 1 || r.Files[1].Segment != 2 {
			t.Errorf("segment order = %+v", r.Files)
		}
	})

	t.Run("cd grouping keeps ltx-2 separate", func(t *testing.T) {
		res := GroupFiles("IPX-967", filesFor("IPX-967", "ltx-CD1", "ltx-CD3", "ltx-2"))
		v := res.Versions[0]
		if len(v.Resources) != 2 {
			t.Fatalf("resources = %d", len(v.Resources))
		}
		cd := v.Resources[0]
		if cd.Label != "IPX-967-ltx" || !cd.Segmented || cd.Status != "needs_review" {
			t.Errorf("cd resource = %+v", cd)
		}
		if cd.AnomalyReason != "missing CD2" {
			t.Errorf("anomaly reason = %q", cd.AnomalyReason)
		}
		if len(cd.Files) != 2 || cd.Files[0].Segment != 1 || cd.Files[1].Segment != 3 {
			t.Errorf("files = %+v", cd.Files)
		}
		other := v.Resources[1]
		if other.Label != "IPX-967-ltx-2" || other.Segmented || other.Status != "ok" {
			t.Errorf("independent resource = %+v", other)
		}
	})

	t.Run("complete file and cd group are separate resources", func(t *testing.T) {
		res := GroupFiles("IPX-967", filesFor("IPX-967", "ltx", "ltx-CD1", "ltx-CD2"))
		v := res.Versions[0]
		if len(v.Resources) != 2 {
			t.Fatalf("resources = %d", len(v.Resources))
		}
		if v.Resources[0].Segmented || !v.Resources[1].Segmented {
			t.Errorf("order/flags = %+v / %+v", v.Resources[0], v.Resources[1])
		}
		if len(v.Resources[0].Files) != 1 || len(v.Resources[1].Files) != 2 {
			t.Errorf("file counts = %d / %d", len(v.Resources[0].Files), len(v.Resources[1].Files))
		}
	})

	t.Run("only CD2 flagged missing CD1", func(t *testing.T) {
		res := GroupFiles("IPX-967", filesFor("IPX-967", "ltx-CD2"))
		r := res.Versions[0].Resources[0]
		if r.Status != "needs_review" || r.AnomalyReason == "" {
			t.Errorf("resource = %+v", r)
		}
	})

	t.Run("non numeric suffixes stay independent", func(t *testing.T) {
		res := GroupFiles("IPX-967", filesFor("IPX-967", "ltx-2", "ltx-Part2", "ltx-2nd"))
		v := res.Versions[0]
		if v.Name != "LTX" || len(v.Resources) != 3 {
			t.Fatalf("version = %+v", v)
		}
		for _, r := range v.Resources {
			if r.Segmented || r.Status != "ok" {
				t.Errorf("resource should be plain: %+v", r)
			}
		}
	})

	t.Run("case insensitive cd", func(t *testing.T) {
		res := GroupFiles("IPX-967", filesFor("IPX-967", "ltx-cd1", "ltx-cd2"))
		r := res.Versions[0].Resources[0]
		if !r.Segmented || len(r.Files) != 2 || r.Status != "ok" {
			t.Errorf("resource = %+v", r)
		}
	})

	t.Run("non terminal cd token is ambiguous and kept", func(t *testing.T) {
		res := GroupFiles("IPX-967", filesFor("IPX-967", "ltx-CD1-extra"))
		r := res.Versions[0].Resources[0]
		if r.Segmented || r.Status != "needs_review" {
			t.Errorf("resource = %+v", r)
		}
		if len(r.Files) != 1 {
			t.Errorf("files = %d", len(r.Files))
		}
	})
}

func TestNormalizeCode(t *testing.T) {
	cases := map[string]string{
		"IPX-967":     "IPX-967",
		"ipx_967":     "IPX-967",
		"ABF-403":     "ABF-403",
		"ipx00967":    "IPX-00967",
		"300MIUM-123": "300MIUM-123",
		"SSIS001":     "SSIS-001",
		"":            "",
	}
	for in, want := range cases {
		if got := NormalizeCode(in); got != want {
			t.Errorf("NormalizeCode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseFileName(t *testing.T) {
	p := ParseFileName("IPX-967-ltx-2.strm", "IPX-967")
	if p.VersionName != "LTX" || p.Segment != 0 || p.Segmented {
		t.Errorf("parsed = %+v", p)
	}
	if p.ResourceLabel != "IPX-967-ltx-2" {
		t.Errorf("label = %q", p.ResourceLabel)
	}
	p = ParseFileName("IPX-967-中文字幕.strm", "IPX-967")
	if p.VersionName != "中文字幕" {
		t.Errorf("version = %q", p.VersionName)
	}
	p = ParseFileName("IPX-967-ltx-CD2.strm", "IPX-967")
	if p.Segment != 2 || !p.Segmented || p.BaseStem != "IPX-967-ltx" {
		t.Errorf("parsed = %+v", p)
	}
}
