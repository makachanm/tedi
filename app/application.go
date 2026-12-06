package app

import (
	"fmt"
	"os"
	"strings"
	utils "tedi/utils"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

type TerminalMainApp struct {
	screen        tcell.Screen
	scenes        map[string]ApplicationScene
	currunt_scene string
	appctx        *MainAppContexts
	footer        string
	pressed       bool

	termination_signal chan int
	transision_signal  chan string
}

func NewTerminalScreen() *TerminalMainApp {
	app := new(TerminalMainApp)

	app.currunt_scene = "main"
	app.scenes = make(map[string]ApplicationScene)
	app.termination_signal = make(chan int, 1)
	app.transision_signal = make(chan string, 1)

	app.appctx = NewMainAppCtx(app.termination_signal, app.transision_signal, app.DrawStatusBar, &app.currunt_scene)
	return app
}

func (t *TerminalMainApp) InitTerminalScreen() error {
	var e error
	t.screen, e = tcell.NewScreen()

	if e != nil {
		return fmt.Errorf("Failed to create new screen: %v", e)
	}

	e = t.screen.Init()
	if e != nil {
		return fmt.Errorf("Failed to init screen: %v", e)
	}

	t.screen.SetStyle(utils.TextStyle())
	t.screen.EnableMouse(tcell.MouseButtonEvents)

	return nil
}

func (t *TerminalMainApp) RegisterScene(name string, scene ApplicationScene) {
	t.scenes[name] = scene
}

// TODO: add global event handling
func (t *TerminalMainApp) DrawStatusBar(input string) {
	_, h := t.screen.Size()
	t.footer = input
	utils.FillLine(t.screen, h-1, input, utils.BarStyle())
}

func (t *TerminalMainApp) Mainloop() {
	t.scenes[t.currunt_scene].InitScene(t.screen, t.appctx)

	for {
		select {
		case exitCode := <-t.termination_signal:
			close(t.termination_signal)
			close(t.transision_signal)
			t.screen.Fini()
			os.Exit(exitCode)

		case target := <-t.transision_signal:
			if _, ok := t.scenes[target]; ok {
				t.currunt_scene = target
			} else {
			}

			t.screen.Clear()
			t.screen.Show()

			t.scenes[t.currunt_scene].InitScene(t.screen, t.appctx)
			t.screen.Show()
			continue

		default:
		}

		event := t.screen.PollEvent()

		if _, ok := event.(*tcell.EventResize); ok {
			t.scenes[t.currunt_scene].WindowChangedScene(t.screen, t.appctx)
			t.screen.Clear()
			t.screen.Sync()
		}

		if ev, ok := event.(*tcell.EventMouse); ok {
			event = t.mouseEvent(ev)
			if event == nil {
				continue
			}
		}

		t.scenes[t.currunt_scene].DoScene(t.screen, event, t.appctx)
		t.screen.Show()
	}
}

func (t *TerminalMainApp) mouseEvent(ev *tcell.EventMouse) tcell.Event {
	buttons := ev.Buttons()
	if buttons&tcell.WheelUp != 0 {
		return tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
	}
	if buttons&tcell.WheelDown != 0 {
		return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
	}

	click := buttons&tcell.Button1 != 0 && !t.pressed
	t.pressed = buttons&tcell.Button1 != 0
	if !click {
		return nil
	}

	x, y := ev.Position()
	_, h := t.screen.Size()
	if y != h-1 {
		return nil
	}
	return t.footerClick(x)
}

func (t *TerminalMainApp) footerClick(x int) tcell.Event {
	info, keys, found := strings.Cut(t.footer, " | ")
	if !found {
		return nil
	}
	if x < runewidth.StringWidth(info) {
		if t.currunt_scene != "menu" && t.currunt_scene != "compose" {
			t.appctx.Forward("menu", nil)
		}
		return nil
	}

	if i := strings.LastIndex(keys, " | "); i >= 0 {
		keys = keys[i+3:]
	}
	col := runewidth.StringWidth(t.footer) - runewidth.StringWidth(keys)
	for _, button := range strings.Split(keys, "  ") {
		w := runewidth.StringWidth(button)
		if x >= col && x < col+w {
			return footerKey(button)
		}
		col += w + 2
	}
	return nil
}

func footerKey(button string) tcell.Event {
	name, _, _ := strings.Cut(strings.TrimPrefix(button, "["), "]")
	if name == "Esc" {
		return tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)
	}
	if len(name) == 1 {
		return tcell.NewEventKey(tcell.KeyRune, rune(strings.ToLower(name)[0]), tcell.ModNone)
	}
	return nil
}

type MainAppContexts struct {
	termination_signal chan int
	transision_signal  chan string
	scene              *string
	history            History

	FooterFunc func(string)
}

func NewMainAppCtx(termsig chan int, transsig chan string, footerfunc func(string), scene *string) *MainAppContexts {
	Ctx := new(MainAppContexts)

	Ctx.termination_signal = termsig
	Ctx.transision_signal = transsig
	Ctx.FooterFunc = footerfunc
	Ctx.scene = scene

	return Ctx
}

func (m *MainAppContexts) Exit(exitcode int) {
	m.termination_signal <- exitcode
}

func (m *MainAppContexts) DrawFooterbar(content string) {
	m.FooterFunc(content)
}

func (m *MainAppContexts) GetCurruntScene() string {
	return *m.scene
}
