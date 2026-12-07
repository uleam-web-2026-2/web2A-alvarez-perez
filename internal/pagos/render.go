package pagos

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// ConfigurarDespertar permite arrancar un procesador separado en Render Free.
// La respuesta del endpoint de salud no participa en la confirmación del pago.
func (s *Servicio) ConfigurarDespertar(destino string) error {
	if destino == "" {
		return nil
	}
	u, err := url.Parse(destino)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" ||
		!strings.HasSuffix(u.Hostname(), ".onrender.com") || u.Path != "/salud" ||
		u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("PAGOS_DESPERTAR_URL debe apuntar a /salud de un servicio HTTPS de Render")
	}
	cliente := &http.Client{
		Timeout:       65 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	var mu sync.Mutex
	var siguiente time.Time
	s.despertar = func() {
		mu.Lock()
		defer mu.Unlock()
		if time.Now().Before(siguiente) {
			return
		}
		siguiente = time.Now().Add(65 * time.Second)
		go func() {
			respuesta, err := cliente.Get(u.String())
			if err != nil {
				slog.Warn("no se pudo despertar el procesador de pagos")
				return
			}
			defer respuesta.Body.Close()
			if respuesta.StatusCode != http.StatusNoContent {
				slog.Warn("procesador de pagos aún no disponible", "codigo", respuesta.StatusCode)
			}
		}()
	}
	return nil
}

func (s *Servicio) despertarSiPendiente(r Respuesta) {
	if s.despertar != nil && r.Intento != nil && r.Intento.Estado == pendiente {
		s.despertar()
	}
}
