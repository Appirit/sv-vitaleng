//go:build windows

package pinentry

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// Fenêtre Win32 native, en Go pur (syscall, sans cgo).
// La fenêtre vit sur un thread OS dédié (boucle de messages) ; le code
// saisi ne quitte la fenêtre que pour être rendu à l'appelant.

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")

	procRegisterClassExW      = user32.NewProc("RegisterClassExW")
	procCreateWindowExW       = user32.NewProc("CreateWindowExW")
	procDefWindowProcW        = user32.NewProc("DefWindowProcW")
	procDestroyWindow         = user32.NewProc("DestroyWindow")
	procGetMessageW           = user32.NewProc("GetMessageW")
	procIsDialogMessageW      = user32.NewProc("IsDialogMessageW")
	procTranslateMessage      = user32.NewProc("TranslateMessage")
	procDispatchMessageW      = user32.NewProc("DispatchMessageW")
	procPostMessageW          = user32.NewProc("PostMessageW")
	procSendMessageW          = user32.NewProc("SendMessageW")
	procPostQuitMessage       = user32.NewProc("PostQuitMessage")
	procGetWindowTextW        = user32.NewProc("GetWindowTextW")
	procSetWindowTextW        = user32.NewProc("SetWindowTextW")
	procShowWindow            = user32.NewProc("ShowWindow")
	procSetFocus              = user32.NewProc("SetFocus")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	procGetForegroundWindow   = user32.NewProc("GetForegroundWindow")
	procBringWindowToTop      = user32.NewProc("BringWindowToTop")
	procGetWindowThreadProcId = user32.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput     = user32.NewProc("AttachThreadInput")
	procGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	procAdjustWindowRectEx    = user32.NewProc("AdjustWindowRectEx")
	procLoadCursorW           = user32.NewProc("LoadCursorW")
	procMessageBeep           = user32.NewProc("MessageBeep")
	procGetSysColorBrush      = user32.NewProc("GetSysColorBrush")
	procFlashWindow           = user32.NewProc("FlashWindow")
	procGetModuleHandleW      = kernel32.NewProc("GetModuleHandleW")
	procGetCurrentThreadId    = kernel32.NewProc("GetCurrentThreadId")
	procGetSystemDirectoryW   = kernel32.NewProc("GetSystemDirectoryW")
	procCreateActCtxW         = kernel32.NewProc("CreateActCtxW")
	procActivateActCtx        = kernel32.NewProc("ActivateActCtx")
	procDeactivateActCtx      = kernel32.NewProc("DeactivateActCtx")
	procCreateFontW           = gdi32.NewProc("CreateFontW")
	procDeleteObject          = gdi32.NewProc("DeleteObject")
	procSetTextColor          = gdi32.NewProc("SetTextColor")
	procSetBkMode             = gdi32.NewProc("SetBkMode")
	procInitCommonControlsEx  = comctl32.NewProc("InitCommonControlsEx")
)

const (
	wsCaption  = 0x00C00000
	wsSysMenu  = 0x00080000
	wsChild    = 0x40000000
	wsVisible  = 0x10000000
	wsTabStop  = 0x00010000
	wsExTop    = 0x00000008 // WS_EX_TOPMOST
	wsExModal  = 0x00000001 // WS_EX_DLGMODALFRAME
	wsExClient = 0x00000200 // WS_EX_CLIENTEDGE

	esCenter     = 0x0001
	esPassword   = 0x0020
	esAutoHScrol = 0x0080
	esNumber     = 0x2000
	bsDefPush    = 0x0001

	wmDestroy          = 0x0002
	wmClose            = 0x0010
	wmSetFont          = 0x0030
	wmCommand          = 0x0111
	wmCtlColorStatic   = 0x0138
	emSetSel           = 0x00B1
	emLimitText        = 0x00C5
	idOK               = 1
	idCancel           = 2
	swShow             = 5
	colorBtnFace       = 15
	idcArrow           = 32512
	mbIconWarning      = 0x30
	bkTransparent      = 1
	iccStandardClasses = 0x4000

	actctxAssemblyDirValid = 0x4
	actctxResourceValid    = 0x8
	invalidHandle          = ^uintptr(0)
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	PtX     int32
	PtY     int32
	Private uint32
}

type rect struct{ Left, Top, Right, Bottom int32 }

type actCtx struct {
	Size                  uint32
	Flags                 uint32
	Source                *uint16
	ProcessorArchitecture uint16
	LangID                uint16
	AssemblyDirectory     *uint16
	ResourceName          uintptr
	ApplicationName       *uint16
	Module                uintptr
}

type initCommonControls struct{ Size, ICC uint32 }

const className = "VitalengPinEntry"

var (
	// une seule fenêtre de saisie à la fois : protège aussi `current`
	mu sync.Mutex

	// état de la fenêtre ouverte, lu par wndProc (même thread OS)
	current *dialogState

	setupOnce sync.Once
	setupErr  error
	actCtxH   uintptr // contexte d'activation des styles visuels (0 si indisponible)
)

type dialogState struct {
	req      Request
	hwnd     uintptr
	edit     uintptr
	errLabel uintptr
	pin      []byte
	ok       bool
}

// Demande le code porteur dans une fenêtre native, au premier plan.
// Bloque jusqu'à validation, annulation ou fin du contexte ; dans ces deux
// derniers cas renvoie ErrCanceled ou ctx.Err().
// Le code renvoyé appartient à l'appelant, qui doit l'effacer (Wipe).
func (d *Dialog) AskPIN(ctx context.Context, req Request) ([]byte, error) {
	req = req.withDefaults()

	mu.Lock()
	defer mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	type result struct {
		pin []byte
		err error
	}
	created := make(chan uintptr, 1)
	done := make(chan result, 1)
	go func() {
		// la fenêtre et sa boucle de messages restent sur le même thread OS
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		pin, err := runDialog(req, created)
		done <- result{pin, err}
	}()

	var hwnd uintptr
	select {
	case hwnd = <-created:
	case r := <-done: // échec avant création de la fenêtre
		return r.pin, r.err
	}

	select {
	case r := <-done:
		return r.pin, r.err
	case <-ctx.Done():
		// requête abandonnée (navigateur fermé, délai...) : on ferme la fenêtre
		procPostMessageW.Call(hwnd, wmClose, 0, 0)
		r := <-done
		Wipe(r.pin)
		return nil, ctx.Err()
	}
}

// Enregistrement de la classe et des styles visuels, une fois par processus
func setup() error {
	setupOnce.Do(func() {
		actCtxH = visualStylesContext()

		inst, _, _ := procGetModuleHandleW.Call(0)
		cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
		name, _ := syscall.UTF16PtrFromString(className)
		wc := wndClassEx{
			WndProc:    syscall.NewCallback(wndProc),
			Instance:   inst,
			Cursor:     cursor,
			Background: colorBtnFace + 1,
			ClassName:  name,
		}
		wc.Size = uint32(unsafe.Sizeof(wc))
		if r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			setupErr = fmt.Errorf("pinentry : RegisterClassEx : %w", err)
		}
	})
	return setupErr
}

// Contexte d'activation comctl32 v6 (manifeste de shell32, ressource 124) :
// donne aux contrôles l'apparence Windows actuelle. Facultatif.
func visualStylesContext() uintptr {
	buf := make([]uint16, 260)
	n, _, _ := procGetSystemDirectoryW.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || int(n) >= len(buf) {
		return 0
	}
	dir := syscall.UTF16ToString(buf[:n])
	src, _ := syscall.UTF16PtrFromString(dir + `\shell32.dll`)
	dirp, _ := syscall.UTF16PtrFromString(dir)
	ac := actCtx{
		Flags:             actctxResourceValid | actctxAssemblyDirValid,
		Source:            src,
		AssemblyDirectory: dirp,
		ResourceName:      124,
	}
	ac.Size = uint32(unsafe.Sizeof(ac))
	h, _, _ := procCreateActCtxW.Call(uintptr(unsafe.Pointer(&ac)))
	if h == invalidHandle {
		return 0
	}
	return h
}

// Crée la fenêtre, exécute la boucle de messages, renvoie le code saisi
func runDialog(req Request, created chan<- uintptr) ([]byte, error) {
	if err := setup(); err != nil {
		return nil, err
	}

	// styles visuels sur ce thread pendant la vie de la fenêtre
	if actCtxH != 0 {
		var cookie uintptr
		if r, _, _ := procActivateActCtx.Call(actCtxH, uintptr(unsafe.Pointer(&cookie))); r != 0 {
			defer procDeactivateActCtx.Call(0, cookie)
		}
		icc := initCommonControls{ICC: iccStandardClasses}
		icc.Size = uint32(unsafe.Sizeof(icc))
		if comctl32.Load() == nil {
			procInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))
		}
	}

	st := &dialogState{req: req}
	current = st
	defer func() { current = nil }()

	inst, _, _ := procGetModuleHandleW.Call(0)
	font := createFont()
	if font != 0 {
		defer procDeleteObject.Call(font)
	}

	// taille de la zone cliente -> taille de la fenêtre
	const cw, ch = 360, 170
	style := uintptr(wsCaption | wsSysMenu)
	exStyle := uintptr(wsExTop | wsExModal)
	rc := rect{0, 0, cw, ch}
	procAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&rc)), style, 0, exStyle)
	w, h := rc.Right-rc.Left, rc.Bottom-rc.Top
	sx, _, _ := procGetSystemMetrics.Call(0)
	sy, _, _ := procGetSystemMetrics.Call(1)
	x, y := (int32(sx)-w)/2, (int32(sy)-h)/3

	st.hwnd = createWindow(exStyle, className, req.Title, style, x, y, w, h, 0, 0, inst)
	if st.hwnd == 0 {
		return nil, fmt.Errorf("pinentry : création de la fenêtre impossible")
	}

	prompt := req.Prompt
	if req.Retries > 0 {
		prompt += fmt.Sprintf("\nAttention : %d essai(s) restant(s) avant blocage de la carte.", req.Retries)
	}
	label := createWindow(0, "STATIC", prompt, wsChild|wsVisible, 16, 14, cw-32, 40, st.hwnd, 0, inst)
	st.edit = createWindow(wsExClient, "EDIT", "",
		wsChild|wsVisible|wsTabStop|esPassword|esNumber|esCenter|esAutoHScrol,
		16, 66, 120, 26, st.hwnd, 0, inst)
	st.errLabel = createWindow(0, "STATIC", "", wsChild|wsVisible, 148, 70, cw-164, 22, st.hwnd, 0, inst)
	okBtn := createWindow(0, "BUTTON", "Valider", wsChild|wsVisible|wsTabStop|bsDefPush,
		cw-196, ch-46, 86, 30, st.hwnd, idOK, inst)
	cancelBtn := createWindow(0, "BUTTON", "Annuler", wsChild|wsVisible|wsTabStop,
		cw-102, ch-46, 86, 30, st.hwnd, idCancel, inst)

	for _, c := range []uintptr{label, st.edit, st.errLabel, okBtn, cancelBtn} {
		procSendMessageW.Call(c, wmSetFont, font, 1)
	}
	procSendMessageW.Call(st.edit, emLimitText, uintptr(req.MaxLen), 0)

	procShowWindow.Call(st.hwnd, swShow)
	bringToFront(st.hwnd)
	procSetFocus.Call(st.edit)
	created <- st.hwnd

	// boucle de messages ; IsDialogMessage gère Tab, Entrée (IDOK) et Échap (IDCANCEL)
	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if r, _, _ := procIsDialogMessageW.Call(st.hwnd, uintptr(unsafe.Pointer(&m))); r == 0 {
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}

	if !st.ok {
		return nil, ErrCanceled
	}
	return st.pin, nil
}

func createWindow(exStyle uintptr, class, text string, style uintptr,
	x, y, w, h int32, parent, id, inst uintptr) uintptr {
	c, _ := syscall.UTF16PtrFromString(class)
	t, _ := syscall.UTF16PtrFromString(text)
	hwnd, _, _ := procCreateWindowExW.Call(exStyle,
		uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, id, inst, 0)
	return hwnd
}

func createFont() uintptr {
	face, _ := syscall.UTF16PtrFromString("Segoe UI")
	f, _, _ := procCreateFontW.Call(negative(17), 0, 0, 0, 400, 0, 0, 0,
		1 /*DEFAULT_CHARSET*/, 0, 0, 5 /*CLEARTYPE_QUALITY*/, 0, uintptr(unsafe.Pointer(face)))
	return f
}

// Entier négatif passé en paramètre int Win32 (hauteur de police en pixels)
func negative(v int32) uintptr { return uintptr(-v) & 0xFFFFFFFF }

// Le serveur tourne en arrière-plan et le navigateur détient le premier plan :
// on rattache brièvement notre thread à celui du premier plan pour avoir le
// droit de prendre le focus. À défaut, la fenêtre reste au-dessus et clignote.
func bringToFront(hwnd uintptr) {
	fg, _, _ := procGetForegroundWindow.Call()
	cur, _, _ := procGetCurrentThreadId.Call()
	var fgThread uintptr
	if fg != 0 {
		fgThread, _, _ = procGetWindowThreadProcId.Call(fg, 0)
	}
	if fgThread != 0 && fgThread != cur {
		procAttachThreadInput.Call(cur, fgThread, 1)
		defer procAttachThreadInput.Call(cur, fgThread, 0)
	}
	procBringWindowToTop.Call(hwnd)
	if r, _, _ := procSetForegroundWindow.Call(hwnd); r == 0 {
		procFlashWindow.Call(hwnd, 1)
	}
}

func wndProc(hwnd, message, wParam, lParam uintptr) uintptr {
	st := current
	switch uint32(message) {
	case wmCommand:
		// IDOK / IDCANCEL : boutons, Entrée, Échap (le champ a l'identifiant 0)
		if st != nil {
			switch wParam & 0xFFFF {
			case idOK:
				st.submit()
				return 0
			case idCancel:
				procDestroyWindow.Call(hwnd)
				return 0
			}
		}
	case wmCtlColorStatic:
		if st != nil && lParam == st.errLabel {
			procSetTextColor.Call(wParam, 0x0000C0) // rouge (BGR)
			procSetBkMode.Call(wParam, bkTransparent)
			b, _, _ := procGetSysColorBrush.Call(colorBtnFace)
			return b
		}
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
	return r
}

// Bouton Valider / Entrée : contrôle la saisie, la garde et ferme la fenêtre
func (st *dialogState) submit() {
	buf := make([]uint16, st.req.MaxLen+2)
	defer func() {
		for i := range buf {
			buf[i] = 0
		}
	}()
	n, _, _ := procGetWindowTextW.Call(st.edit, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))

	if !st.req.valid(int(n), func(i int) bool { return buf[i] >= '0' && buf[i] <= '9' }) {
		msg := fmt.Sprintf("Le code comporte %d chiffres.", st.req.MinLen)
		if st.req.MinLen != st.req.MaxLen {
			msg = fmt.Sprintf("Le code comporte %d à %d chiffres.", st.req.MinLen, st.req.MaxLen)
		}
		setText(st.errLabel, msg)
		procMessageBeep.Call(mbIconWarning)
		procSendMessageW.Call(st.edit, emSetSel, 0, negative(1))
		procSetFocus.Call(st.edit)
		return
	}

	st.pin = make([]byte, n)
	for i := range st.pin {
		st.pin[i] = byte(buf[i])
	}
	st.ok = true
	setText(st.edit, "") // vide le tampon du contrôle avant destruction
	procDestroyWindow.Call(st.hwnd)
}

func setText(hwnd uintptr, s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(p)))
}
