package main

import (
	"testing"

	"github.com/redstone-md/Gale"
	"github.com/redstone-md/Gale/pkg/render"
)

func TestShowcaseBodyDoesNotCollapse(t *testing.T) {
	lt := showcase(920, 700, gale.ThemeDark, 19, 38, 0, 0).ToLayout()
	var eng gale.LayoutEngine
	eng.Layout(lt, gale.LayoutSize{Width: 920, Height: 700})

	if len(lt.Children) < 2 {
		t.Fatalf("showcase root children = %d, want header and body", len(lt.Children))
	}
	body := lt.Children[1]
	if body.Layout.Height <= 0 {
		t.Fatalf("showcase body collapsed: %+v", body.Layout)
	}
	for i, section := range body.Children {
		if section.Layout.Height <= 0 {
			t.Fatalf("showcase section %d collapsed: %+v", i, section.Layout)
		}
	}

	var dl render.DrawList
	render.Build(lt, &dl)
	if dl.Len() < 20 {
		t.Fatalf("showcase draw list too small: got %d commands", dl.Len())
	}
}

func TestShowcaseDrawCommandSanity(t *testing.T) {
	lt := showcase(920, 700, gale.ThemeDark, 19, 38, 0, 0).ToLayout()
	var eng gale.LayoutEngine
	eng.Layout(lt, gale.LayoutSize{Width: 920, Height: 700})

	var dl render.DrawList
	render.Build(lt, &dl)
	if dl.Len() == 0 {
		t.Fatal("empty draw list")
	}
	for i, cmd := range dl.Commands {
		if cmd.Box.Width < 0 || cmd.Box.Height < 0 {
			t.Fatalf("command %d has negative box: %+v", i, cmd.Box)
		}
		if cmd.Box.Width > 920 || cmd.Box.Height > 700 || cmd.Box.X+cmd.Box.Width > 920 || cmd.Box.Y+cmd.Box.Height > 700 {
			t.Fatalf("command %d exceeds viewport: kind=%v box=%+v text=%q", i, cmd.Kind, cmd.Box, cmd.Text)
		}
	}
}

func TestAppViewDrawCommandsStayInsideViewport(t *testing.T) {
	lt := appView(1160, 720, gale.ThemeDark, 100, 200, 0, 12).ToLayout()
	var eng gale.LayoutEngine
	eng.Layout(lt, gale.LayoutSize{Width: 1160, Height: 720})

	var dl render.DrawList
	render.Build(lt, &dl)
	for i, cmd := range dl.Commands {
		if cmd.Box.X < 0 || cmd.Box.Y < 0 || cmd.Box.X+cmd.Box.Width > 1160 || cmd.Box.Y+cmd.Box.Height > 720 {
			t.Fatalf("command %d outside app viewport: kind=%v box=%+v text=%q", i, cmd.Kind, cmd.Box, cmd.Text)
		}
	}
}

func TestControlPanelSectionsDoNotCollapse(t *testing.T) {
	lt := controlPanel(380, 480, gale.ThemeDark, 19, 38).ToLayout()
	var eng gale.LayoutEngine
	eng.Layout(lt, gale.LayoutSize{Width: 380, Height: 480})

	if len(lt.Children) < 2 {
		t.Fatalf("control panel root children = %d, want header and body", len(lt.Children))
	}
	body := lt.Children[1]
	if body.Layout.Height <= 0 {
		t.Fatalf("control panel body collapsed: %+v", body.Layout)
	}
	if len(body.Children) < 5 {
		t.Fatalf("control panel body children = %d, want at least 5 sections", len(body.Children))
	}
	for i, section := range body.Children[:5] {
		if section.Layout.Height <= 0 {
			t.Fatalf("control panel section %d collapsed: %+v", i, section.Layout)
		}
	}
}
