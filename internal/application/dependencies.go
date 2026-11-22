package application

import (
	"fmt"
	stdhttp "net/http"
	"pilot/internal/infrastructure/http"
	"pilot/internal/infrastructure/linux"
	"pilot/internal/shared"
)

func ResolveDependencies() (*linux.Mouse, *linux.Keyboard, *stdhttp.Server, error) {
	mouse, err := linux.NewMouse("pilot-mouse")
	if err != nil {
		return nil, nil, nil, err
	}
	keyboard, err := linux.NewKeyboard("pilot-keyboard")
	if err != nil {
		return mouse, nil, nil, err
	}
	mouseAdapter := http.NewMouseAdapter(mouse)
	keyboardAdapter := http.NewKeyboardAdapter(keyboard)
	webSocketController := http.NewWebSocketController(mouseAdapter, keyboardAdapter)
	mainController, err := http.NewMainController()
	if err != nil {
		return mouse, keyboard, nil, err
	}
	resourceController := http.NewResourceController()
	httpHandler := http.NewHandler(webSocketController, mainController, resourceController)
	httpPort := shared.GetStringEnvVarOr("PORT", "8080")
	httpServer := &stdhttp.Server{
		Addr:    fmt.Sprintf(":%s", httpPort),
		Handler: httpHandler,
	}
	return mouse, keyboard, httpServer, nil
}
